package server

import (
	"errors"
	"hash/maphash"
	"os"
	"sync/atomic"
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
	insert(subject string)
	remove(subject string)
	// match calls fn for every indexed subject that pattern matches. fn may
	// remove the subject it is called with.
	match(pattern string, fn func(subject string))
	size() int
	reset()
}

// dropFromCache deletes a cached subject. Assumes write lock is held.
func (s *Sublist) dropFromCache(subject string) {
	delete(s.cache, subject)
	if s.cidx != nil {
		s.cidx.remove(subject)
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
	candidatesChecked uint64 // cached entries examined by wildcard maintenance
	lockedMatches     uint64 // matchNoLock calls
	lockedHits        uint64 // matchNoLock calls answered from the cache
}

func (s *Sublist) cacheMode() matchCacheMode {
	if s.cache != nil {
		return matchCacheOnScan
	}
	return matchCacheOff
}

func (s *Sublist) snapshotMatchCache() matchCacheSnapshot {
	s.RLock()
	defer s.RUnlock()
	c := &s.cstats
	return matchCacheSnapshot{
		Mode:        s.cacheMode(),
		ModeVersion: s.modeVersion,
		Entries:     len(s.cache),
		Counters: matchCacheCounters{
			Lookups:           atomic.LoadUint64(&s.matches) - c.lockedMatches,
			Hits:              atomic.LoadUint64(&s.matchHits) - c.lockedHits,
			Stores:            c.stores,
			WildcardUpdates:   c.wildcardUpdates,
			CandidatesChecked: c.candidatesChecked,
			Evictions:         c.evictions,
		},
	}
}

// applyMatchCacheMode switches the cache mode. Switching off drops the cache
// and switching on starts an empty one. Subscriptions are unchanged, so genid
// is not advanced; a lookup or sweep that spans the switch is discarded by its
// mode version check.
func (s *Sublist) applyMatchCacheMode(next matchCacheMode) error {
	s.Lock()
	defer s.Unlock()
	switch {
	case next == s.cacheMode():
		return nil
	case !s.adaptive:
		return errMatchCacheOptOut
	case next == matchCacheOff:
		s.cache = nil
	case next == matchCacheOnScan:
		s.cache = make(map[string]*SublistResult)
	default:
		return errMatchCacheMode
	}
	s.resetCacheIndex()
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
	if os.Getenv("NATS_SLC_INDEX") == "dense" {
		s.cidx = &denseIndex{pos: make(map[string]int)}
	}
}

// denseIndex keeps the cached subjects in a slice, so a wildcard change scans
// the slice instead of iterating the map. pos maps each subject to its slot
// for swap-delete.
type denseIndex struct {
	keys []string
	pos  map[string]int
}

func (d *denseIndex) insert(subject string) {
	d.pos[subject] = len(d.keys)
	d.keys = append(d.keys, subject)
}

func (d *denseIndex) remove(subject string) {
	i, ok := d.pos[subject]
	if !ok {
		return
	}
	last := len(d.keys) - 1
	d.keys[i] = d.keys[last]
	d.pos[d.keys[i]] = i
	d.keys[last] = ""
	d.keys = d.keys[:last]
	delete(d.pos, subject)
}

// match walks the slice from the end, so fn removing the current subject only
// moves an already visited one into its slot.
func (d *denseIndex) match(pattern string, fn func(string)) {
	for i := len(d.keys) - 1; i >= 0; i-- {
		if matchLiteral(d.keys[i], pattern) {
			fn(d.keys[i])
		}
	}
}

func (d *denseIndex) size() int { return len(d.keys) }

// reset reuses the slice but not the map, which would keep its peak size.
func (d *denseIndex) reset() {
	clear(d.keys)
	d.keys = d.keys[:0]
	d.pos = make(map[string]int)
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
