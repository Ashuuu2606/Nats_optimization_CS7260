package server

import (
	"hash/maphash"
	"sync"
	"sync/atomic"
)

// shadowRate is the share of subjects, one in shadowRate chosen by hash, that
// a shadow cache follows.
const shadowRate = 8

// shadowCache estimates, while the cache is off, the misses the cache would
// have on the lookups the sublist sees, so that a policy can tell what turning
// the cache on would store without trying it. It follows the subjects whose
// hash falls in a fixed one in shadowRate through a cache scaled down by the
// same rate (spatial sampling, as in SHARDS), which sweeps the same way the
// real one does. It models neither admission nor frequency-based eviction,
// nor the entries that unsubscribing would invalidate, so it overstates the
// hit rate under unsubscribe churn.
//
// The hottest subjects carry much of the traffic, so whether they fall in the
// sample decides the shadow's hit rate. Its misses come from colder subjects
// and scale well, so the estimate of the hit rate a policy should use, over
// an interval spent entirely with the cache off, is
// 1 - shadowRate * (shadow lookups - shadow hits) / lookups, clamped at zero.
type shadowCache struct {
	seed maphash.Seed
	keep int // entries a sweep leaves
	on   atomic.Bool

	mu            sync.Mutex
	subjects      map[uint64]struct{}
	lookups, hits uint64
}

func newShadowCache(sweepTo int) *shadowCache {
	return &shadowCache{seed: maphash.MakeSeed(), keep: sweepTo / shadowRate, subjects: make(map[uint64]struct{})}
}

func (c *shadowCache) lookup(subject string) {
	h := maphash.String(c.seed, subject)
	if h%shadowRate != 0 {
		return
	}
	c.mu.Lock()
	c.lookups++
	if _, ok := c.subjects[h]; ok {
		c.hits++
	} else {
		c.subjects[h] = struct{}{}
		if len(c.subjects) > slCacheMax/shadowRate {
			for k := range c.subjects {
				delete(c.subjects, k)
				if len(c.subjects) <= c.keep {
					break
				}
			}
		}
	}
	c.mu.Unlock()
}

// setMatchCacheShadow starts or stops the shadow cache, so that a policy can
// run it only part of the time. Its counts stay cumulative and stop moving
// once lookups in flight at a stop finish, so an estimate needs an interval
// during which it ran throughout. Starting it empties it, so lookups right
// after a start miss until it has refilled; a policy should skip the first
// interval after starting it, and restart it when it switches the cache off,
// so that the sample does not hold subjects from an earlier time off. It
// needs neither the sublist lock nor its absence, and does nothing on a
// sublist created without a cache, which cannot switch modes.
func (s *Sublist) setMatchCacheShadow(on bool) {
	if !s.adaptive {
		return
	}
	sh := s.shadow.Load()
	if !on {
		if sh != nil {
			sh.on.Store(false)
		}
		return
	}
	if sh == nil {
		sh = newShadowCache(s.sweepTo)
		if !s.shadow.CompareAndSwap(nil, sh) {
			sh = s.shadow.Load()
		}
	}
	sh.mu.Lock()
	clear(sh.subjects)
	sh.mu.Unlock()
	sh.on.Store(true)
}

func (c *shadowCache) counts() (lookups, hits uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lookups, c.hits
}
