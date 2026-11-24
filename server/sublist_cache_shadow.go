package server

import (
	"hash/maphash"
	"sync"
)

// shadowRate is the share of subjects, one in shadowRate chosen by hash, that
// a shadow cache follows.
const shadowRate = 8

// shadowCache estimates, while the cache is off, the misses a cache with the
// default limit and sweep target would have on the lookups the sublist sees,
// so that a policy can tell what turning the cache on would store without
// trying it. It follows the subjects whose hash falls in a fixed one
// in shadowRate through a cache scaled down by the same rate (spatial
// sampling, as in SHARDS), which sweeps the same way the real one does.
//
// The hottest subjects carry much of the traffic, so whether they fall in the
// sample decides the shadow's hit rate. Its misses come from colder subjects
// and scale well, so the estimate of the hit rate a policy should use is
// 1 - shadowRate * (shadow lookups - shadow hits) / lookups.
type shadowCache struct {
	seed maphash.Seed

	mu            sync.Mutex
	subjects      map[uint64]struct{}
	lookups, hits uint64
}

func newShadowCache() *shadowCache {
	return &shadowCache{seed: maphash.MakeSeed(), subjects: make(map[uint64]struct{})}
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
				if len(c.subjects) <= slCacheSweep/shadowRate {
					break
				}
			}
		}
	}
	c.mu.Unlock()
}

func (c *shadowCache) counts() (lookups, hits uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lookups, c.hits
}
