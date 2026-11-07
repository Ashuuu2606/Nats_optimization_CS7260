package server

import (
	"hash/maphash"
	"os"
	"sync/atomic"
)

// cacheIndex indexes the literal subjects held in Sublist.cache so that a
// wildcard insert or remove can find the affected entries without scanning
// the whole cache. Implementations are accessed under the sublist write lock.
//
//nolint:unused // Agreed interface; implemented by the cache indexes.
type cacheIndex interface {
	insert(subject string)
	remove(subject string)
	// match calls fn for every indexed subject that pattern matches.
	match(pattern string, fn func(subject string))
	size() int
}

// cacheStats are cumulative cache maintenance counters, sampled by the cache
// policy at each epoch. Plain fields are written under the sublist write lock.
type cacheStats struct {
	stores          uint64        // results stored in the cache, including overwrites
	evictions       uint64        // entries dropped by reduceCacheCount
	wildcardUpdates uint64        // wildcard inserts and removes applied to the cache
	entriesScanned  uint64        // cache size summed over wildcard updates, i.e. the cost of a full scan
	admitRejects    atomic.Uint64 // misses not admitted to the cache
}

// initCacheMechanisms enables the experimental cache mechanisms selected by
// environment variables. Each one is off unless its variable is set.
func (s *Sublist) initCacheMechanisms() {
	if os.Getenv("NATS_SLC_ADMIT") == "1" {
		s.admit = &admitFilter{seed: maphash.MakeSeed()}
	}
	s.rebuild = os.Getenv("NATS_SLC_REBUILD") == "1"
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
	seed maphash.Seed
	n    atomic.Uint32
	bits [admitBits / 64]atomic.Uint64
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
	wi.Or(bi)
	wj.Or(bj)
	if f.n.Add(1)%admitWindow == 0 {
		for k := range f.bits {
			f.bits[k].Store(0)
		}
	}
	return false
}
