package server

import (
	"hash/maphash"
	"slices"
	"strconv"
	"sync/atomic"
	"time"
)

// matchCacheModeCosts are the costs, in nanoseconds, that a cost model needs
// for one mode, matching what the policy snapshot counts.
type matchCacheModeCosts struct {
	Hit    float64 // lookup answered from the cache; under Off, any lookup
	Store  float64 // miss stored in the cache, with its share of sweeps and index upkeep
	Reject float64 // miss not stored, as under admission; under Off, any lookup

	// A wildcard subscribe or unsubscribe on a full cache costs WildcardBase
	// plus WildcardPerMatch for each cached subject it matches, averaged over
	// subscribes and unsubscribes. For scans the base grows with the number of
	// cached subjects. An unsubscribe also invalidates the subjects it matches,
	// which then cost Store each when looked up again.
	WildcardBase     float64
	WildcardPerMatch float64

	// Enter is switching a full cache into this mode from OnScan, which for
	// the indexes means building one under the sublist write lock. It is
	// measured as a round trip; dropping the index again is cheap.
	Enter float64
}

// matchCacheCosts holds the costs of each mode, indexed by matchCacheMode.
type matchCacheCosts [matchCacheOnTrie + 1]matchCacheModeCosts

// calibrateMatchCache measures matchCacheCosts on private sublists with the
// mechanisms selected by the environment. It runs one untimed pass, then
// interleaves the modes in each round and takes the median of three rounds,
// so that warming up the process and the processor favors no mode.
//
// The sublists are small and used by one goroutine, so the costs are mode
// overheads to compare with each other; they include neither lock contention
// between cores nor the matching cost of a large account.
func calibrateMatchCache() matchCacheCosts {
	const rounds = 3
	subjects := make([]string, 4*slCacheMax)
	for i := range subjects {
		subjects[i] = "c." + strconv.Itoa(i)
	}
	var samples [matchCacheOnTrie + 1][rounds]matchCacheModeCosts
	for r := -1; r < rounds; r++ {
		for mode := matchCacheOff; mode <= matchCacheOnTrie; mode++ {
			if c := calibrateMode(mode, subjects); r >= 0 {
				samples[mode][r] = c
			}
		}
	}
	var costs matchCacheCosts
	for mode := range costs {
		median := func(f func(matchCacheModeCosts) float64) float64 {
			var v [rounds]float64
			for r, c := range samples[mode] {
				v[r] = f(c)
			}
			slices.Sort(v[:])
			return v[rounds/2]
		}
		costs[mode] = matchCacheModeCosts{
			Hit:              median(func(c matchCacheModeCosts) float64 { return c.Hit }),
			Store:            median(func(c matchCacheModeCosts) float64 { return c.Store }),
			Reject:           median(func(c matchCacheModeCosts) float64 { return c.Reject }),
			WildcardBase:     median(func(c matchCacheModeCosts) float64 { return c.WildcardBase }),
			WildcardPerMatch: median(func(c matchCacheModeCosts) float64 { return c.WildcardPerMatch }),
			Enter:            median(func(c matchCacheModeCosts) float64 { return c.Enter }),
		}
	}
	return costs
}

// calibrationSublist returns a sublist in the given mode whose lookups of the
// calibration subjects all match one subscription. Admission is left out, so
// that every miss in a caching mode is stored, and ccSweep is held so that
// sweeps run in line, in the timed loops.
func calibrationSublist(mode matchCacheMode) *Sublist {
	s := NewSublistWithCache()
	s.admit = nil
	s.applyMatchCacheMode(mode)
	s.Insert(&subscription{subject: []byte("c.>")})
	atomic.StoreInt32(&s.ccSweep, 1)
	return s
}

func perOp(start time.Time, n int) float64 {
	return float64(time.Since(start).Nanoseconds()) / float64(n)
}

func calibrateMode(mode matchCacheMode, subjects []string) matchCacheModeCosts {
	var c matchCacheModeCosts
	full := subjects[:slCacheMax]

	// Reject: misses that are not stored. Under Off that is every lookup;
	// in a caching mode admission rejects them.
	s := calibrationSublist(mode)
	if mode != matchCacheOff {
		s.admit = &admitFilter{seed: maphash.MakeSeed()}
	}
	start := time.Now()
	for _, subj := range subjects {
		s.Match(subj)
	}
	c.Reject = perOp(start, len(subjects))
	if mode == matchCacheOff {
		c.Hit, c.Store = c.Reject, c.Reject
		c.WildcardBase = calibrateWildcard(s)
		return c
	}

	// Store: fill to the sweep target, then store fresh subjects, sweeping
	// whenever the cache passes its limit, as the server would.
	s = calibrationSublist(mode)
	for _, subj := range subjects[:s.sweepTo] {
		s.Match(subj)
	}
	stored := subjects[s.sweepTo:]
	start = time.Now()
	for _, subj := range stored {
		s.Match(subj)
		if len(s.cache) > slCacheMax {
			s.reduceCacheCount(s.modeVersion)
			atomic.StoreInt32(&s.ccSweep, 1)
		}
	}
	c.Store = perOp(start, len(stored))

	// Hit, wildcard and enter costs on a full cache.
	s = calibrationSublist(mode)
	for _, subj := range full {
		s.Match(subj)
	}
	start = time.Now()
	for range 4 {
		for _, subj := range full {
			s.Match(subj)
		}
	}
	c.Hit = perOp(start, 4*len(full))
	c.WildcardBase = calibrateWildcard(s)

	// "c.*" matches every cached subject: the insert updates them all and the
	// remove invalidates them. Each is timed on its own, and the subjects are
	// stored again between pairs, untimed.
	const pairs = 16
	sub := &subscription{subject: []byte("c.*")}
	var changes time.Duration
	for range pairs {
		start = time.Now()
		s.Insert(sub)
		s.Remove(sub)
		changes += time.Since(start)
		for _, subj := range full {
			s.Match(subj)
		}
	}
	perChange := float64(changes.Nanoseconds()) / (2 * pairs)
	c.WildcardPerMatch = max(0, perChange-c.WildcardBase) / float64(len(full))

	if mode != matchCacheOnScan {
		start = time.Now()
		for range pairs {
			s.applyMatchCacheMode(matchCacheOnScan)
			s.applyMatchCacheMode(mode)
		}
		c.Enter = perOp(start, pairs)
	}
	return c
}

// calibrateWildcard returns the cost of a wildcard subscribe or unsubscribe
// on s that matches nothing it caches. Its first token matches the cached
// subjects, so scans cannot reject them on the first byte.
func calibrateWildcard(s *Sublist) float64 {
	const pairs = 256
	sub := &subscription{subject: []byte("c.*.none")}
	start := time.Now()
	for range pairs {
		s.Insert(sub)
		s.Remove(sub)
	}
	return perOp(start, 2*pairs)
}
