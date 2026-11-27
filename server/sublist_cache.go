package server

import (
	"errors"
	"hash/maphash"
	"math/rand/v2"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

var _ matchCachePolicyTarget = (*Sublist)(nil)

var (
	errMatchCacheOptOut = errors.New("sublist: cache disabled by configuration")
	errMatchCacheMode   = errors.New("sublist: unknown cache mode")
)

// cacheIndex holds the subjects in Sublist.cache so that a wildcard insert or
// remove can find the affected entries without iterating the map.
// Implementations are accessed under the sublist write lock.
type cacheIndex interface {
	insert(subject string) // subject is not already indexed
	remove(subject string)
	// match returns the indexed subjects that pattern matches, in a slice
	// that is valid until the next call to match.
	match(pattern string) []string
	size() int
	reset()
}

// cacheSet stores a result for a cached subject. Assumes write lock is held.
func (s *Sublist) cacheSet(subject string, r *SublistResult) {
	s.cache[subject] = r
	if s.lfc != nil {
		s.lfc.set(subject, r)
	}
}

// dropFromCache deletes a cached subject. Assumes write lock is held.
func (s *Sublist) dropFromCache(subject string) {
	delete(s.cache, subject)
	if s.cidx != nil {
		s.cidx.remove(subject)
	}
	if s.lfc != nil {
		s.lfc.del(subject)
	}
}

func (s *Sublist) resetCacheIndex() {
	if s.cidx != nil {
		s.cidx.reset()
	}
}

// cacheCounters back matchCacheCounters and are written under the sublist
// write lock. Lookups and Hits are derived from the matches and matchHits
// counters, which also count matchNoLock calls. Those always run under the
// write lock, so subtracting them under the read lock is exact and the match
// path needs no further atomic increments.
type cacheCounters struct {
	stores            uint64 // new keys stored by lookups
	evictions         uint64 // entries dropped by reduceCacheCount
	wildcardUpdates   uint64 // wildcard subscriptions inserted or removed
	candidatesChecked uint64 // cached entries a full scan examines per wildcard update, even with an index
	wildcardMatches   uint64 // cached entries wildcard updates updated or invalidated
	writeLocks        uint64 // write locks taken through wlock
	writeLockWait     uint64 // nanoseconds those waited for the lock
	writeLockHeld     uint64 // nanoseconds the timed ones held it
	untimedLocks      uint64 // write locks to take before timing the next
	lockedMatches     uint64 // matchNoLock calls
	lockedHits        uint64 // matchNoLock calls answered from the cache
}

func (s *Sublist) cacheMode() matchCacheMode {
	if s.cache == nil {
		return matchCacheOff
	}
	switch s.cidx.(type) {
	case *denseIndex:
		return matchCacheOnDense
	case *trieIndex:
		return matchCacheOnTrie
	}
	return matchCacheOnScan
}

// newCacheIndex returns an empty index for a caching mode, or nil for scans.
func newCacheIndex(mode matchCacheMode) cacheIndex {
	switch mode {
	case matchCacheOnDense:
		return newDenseIndex()
	case matchCacheOnTrie:
		return newTrieIndex()
	}
	return nil
}

func (s *Sublist) snapshotMatchCache() matchCacheSnapshot {
	s.RLock()
	defer s.RUnlock()
	c := &s.cstats
	// Hits are loaded before matches, which are counted first, so a snapshot
	// never shows more hits than lookups. Lock-free hits count as both.
	hits := atomic.LoadUint64(&s.matchHits) - c.lockedHits
	lookups := atomic.LoadUint64(&s.matches) - c.lockedMatches
	if s.lfc != nil {
		h := s.lfc.hits.load()
		hits += h
		lookups += h
	}
	var shadowLookups, shadowHits uint64
	if sh := s.shadow.Load(); sh != nil {
		shadowLookups, shadowHits = sh.counts()
	}
	return matchCacheSnapshot{
		Mode:        s.cacheMode(),
		ModeVersion: s.modeVersion,
		Entries:     len(s.cache),
		Counters: matchCacheCounters{
			Lookups:           lookups,
			Hits:              hits,
			Stores:            c.stores,
			WildcardUpdates:   c.wildcardUpdates,
			CandidatesChecked: c.candidatesChecked,
			WildcardMatches:   c.wildcardMatches,
			Evictions:         c.evictions,
			WriteLocks:        c.writeLocks,
			WriteLockWait:     c.writeLockWait,
			WriteLockHeld:     c.writeLockHeld * writeLockSample,
			ShadowLookups:     shadowLookups,
			ShadowHits:        shadowHits,
		},
	}
}

// Reading the clock costs about as much as storing a miss, so only one write
// lock in writeLockSample, on average, is timed while held, and the snapshot
// scales up the total. The gaps between timed locks are random, so that a
// workload's own period, such as a sweep every few hundred stores, cannot
// bias the sample. Waiting is timed only when the lock is contended.
const writeLockSample = 64

// wlock takes the write lock and, if this lock is timed, returns when it did,
// for wunlock.
func (s *Sublist) wlock() time.Time {
	var start time.Time
	if !s.TryLock() {
		start = time.Now()
		s.Lock()
	}
	s.cstats.writeLocks++
	timed := s.cstats.untimedLocks == 0
	if timed {
		s.cstats.untimedLocks = rand.Uint64N(2*writeLockSample - 1)
	} else {
		s.cstats.untimedLocks--
	}
	if !start.IsZero() || timed {
		now := time.Now()
		if !start.IsZero() {
			s.cstats.writeLockWait += uint64(now.Sub(start))
		}
		if timed {
			return now
		}
	}
	return time.Time{}
}

func (s *Sublist) wunlock(locked time.Time) {
	if !locked.IsZero() {
		s.cstats.writeLockHeld += uint64(time.Since(locked))
	}
	s.Unlock()
}

// applyMatchCacheMode switches the cache mode. Switching off drops the cache
// and switching on starts an empty one; switching between caching modes keeps
// the cached results and only builds or drops the index. Subscriptions are
// unchanged, so genid is not advanced; a lookup or sweep that spans the switch
// is discarded by its mode version check.
func (s *Sublist) applyMatchCacheMode(next matchCacheMode) error {
	defer s.wunlock(s.wlock())
	switch cur := s.cacheMode(); {
	case next == cur:
		return nil
	case !s.adaptive:
		return errMatchCacheOptOut
	case next > matchCacheOnTrie:
		return errMatchCacheMode
	case next == matchCacheOff:
		s.cache, s.cidx = nil, nil
		if s.lfc != nil {
			s.lfc.off()
		}
	default:
		if cur == matchCacheOff {
			s.cache = make(map[string]*SublistResult)
			if s.lfc != nil {
				s.lfc.reset()
			}
		}
		if s.cidx = newCacheIndex(next); s.cidx != nil {
			for key := range s.cache {
				s.cidx.insert(key)
			}
		}
	}
	s.modeVersion++
	return nil
}

// initCacheMechanisms enables the experimental cache mechanisms selected by
// environment variables. Each one is off unless its variable is set.
func (s *Sublist) initCacheMechanisms() {
	if os.Getenv("NATS_SLC_ADMIT") == "1" {
		s.admit = &admitFilter{seed: maphash.MakeSeed()}
	}
	s.rebuild = os.Getenv("NATS_SLC_REBUILD") == "1"
	s.selectiveRemove = os.Getenv("NATS_SLC_SELRB") == "1"
	s.optStore = os.Getenv("NATS_SLC_OPTSTORE") == "1"
	// Frequency-based eviction keeps its counts in the lock-free mirror.
	lfu := os.Getenv("NATS_SLC_EVICT") == "lfu"
	if os.Getenv("NATS_SLC_LOCKFREE") == "1" || lfu {
		s.lfc = newLFCache()
		s.lfc.lfu = lfu
	}
	s.sweepTo = slCacheSweep
	if n, err := strconv.Atoi(os.Getenv("NATS_SLC_SWEEP")); err == nil && n >= 0 && n < slCacheMax {
		s.sweepTo = n
	}
	if os.Getenv("NATS_SLC_SHADOW") == "1" {
		s.setMatchCacheShadow(true)
	}
	switch os.Getenv("NATS_SLC_INDEX") {
	case "dense":
		s.cidx = newCacheIndex(matchCacheOnDense)
	case "trie":
		s.cidx = newCacheIndex(matchCacheOnTrie)
	}
}

// l1SettleMsgs is how many messages a client matches against a lock-free
// sublist after the account's subscriptions change before it rebuilds its
// private result cache. It has not been tuned.
const l1SettleMsgs = 1024

// lockFreeOn reports whether lookups currently use the lock-free mirror,
// which NATS_SLC_LOCKFREE and NATS_SLC_EVICT=lfu enable and which is removed
// while the cache is off.
func (s *Sublist) lockFreeOn() bool {
	return s.lfc != nil && s.lfc.tab.Load() != nil
}

// settling reports whether a client should match against a lock-free sublist
// directly rather than through its private result cache. The private cache is
// rebuilt on every subscription change in the account, so while changes keep
// coming the client drops it and waits for l1SettleMsgs messages without one.
func (rc *readCache) settling(genid uint64) bool {
	if genid != rc.genid {
		rc.genid, rc.results, rc.settled = genid, nil, 0
	}
	if rc.results != nil || rc.settled >= l1SettleMsgs {
		return false
	}
	rc.settled++
	return true
}

// slSelectiveRemoveMax is the largest RemoveBatch that NATS_SLC_SELRB
// invalidates entry by entry instead of dropping the cache.
const slSelectiveRemoveMax = 16

// selectiveRemoveOK reports whether RemoveBatch should invalidate subs entry
// by entry. A literal subscription invalidates one entry directly, but without
// an index each wildcard scans the whole cache, which costs far more than
// dropping it. Assumes write lock is held.
func (s *Sublist) selectiveRemoveOK(subs []*subscription) bool {
	if !s.selectiveRemove || len(subs) > slSelectiveRemoveMax {
		return false
	}
	if s.cidx != nil {
		return true
	}
	for _, sub := range subs {
		if subjectHasWildcard(bytesToString(sub.subject)) {
			return false
		}
	}
	return true
}

// rebuiltCache copies the entries of m into a map with room for slCacheMax
// entries. Go maps never shrink, so a cache that overflowed well past the
// limit before its sweep ran keeps that storage, and every full scan pays for
// it. Sizing for the limit rather than the survivors avoids regrowing the map
// as the cache refills.
func rebuiltCache(m map[string]*SublistResult) map[string]*SublistResult {
	r := make(map[string]*SublistResult, slCacheMax)
	for k, v := range m {
		r[k] = v
	}
	return r
}

const (
	admitBits   = 1 << 16 // filter size in bits
	admitWindow = 1 << 13 // first misses recorded before the filter is cleared
)

// admitFilter is a TinyLFU-style doorkeeper. A subject is admitted to the
// cache on its second miss within a window; one-time subjects such as reply
// inboxes are matched under the read lock and never stored. The filter is
// approximate and lock-free: a false positive only admits a subject early,
// and concurrent updates at worst lose a bit or clear a window early.
type admitFilter struct {
	seed    maphash.Seed
	n       atomic.Uint32
	rejects atomic.Uint64 // misses not admitted
	bits    [admitBits / 64]atomic.Uint64
}

// admit reports whether subject has missed before in the current window,
// and records the miss if it has not.
func (f *admitFilter) admit(subject string) bool {
	h := maphash.String(f.seed, subject)
	i, j := h%admitBits, (h>>32)%admitBits
	wi, bi := &f.bits[i/64], uint64(1)<<(i%64)
	wj, bj := &f.bits[j/64], uint64(1)<<(j%64)
	if wi.Load()&bi != 0 && wj.Load()&bj != 0 {
		return true
	}
	f.rejects.Add(1)
	wi.Or(bi)
	wj.Or(bj)
	if f.n.Add(1)%admitWindow == 0 {
		for k := range f.bits {
			f.bits[k].Store(0)
		}
	}
	return false
}
