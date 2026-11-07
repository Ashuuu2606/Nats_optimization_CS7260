package server

import (
	"fmt"
	"testing"
	"time"
)

func TestCacheStats(t *testing.T) {
	s := NewSublistWithCache()
	check := func(stores, evictions, wildcardUpdates, entriesScanned uint64) {
		t.Helper()
		s.RLock()
		got := [4]uint64{s.cstats.stores, s.cstats.evictions, s.cstats.wildcardUpdates, s.cstats.entriesScanned}
		s.RUnlock()
		if want := [4]uint64{stores, evictions, wildcardUpdates, entriesScanned}; got != want {
			t.Fatalf("stores, evictions, wildcardUpdates, entriesScanned = %v, want %v", got, want)
		}
		// Without admission control every miss is stored.
		if n := s.cstats.admitRejects.Load(); n != 0 {
			t.Fatalf("admitRejects = %d, want 0", n)
		}
	}

	for _, subj := range []string{"foo.bar", "foo.baz", "bar.baz", "foo.bar"} {
		s.Match(subj)
	}
	check(3, 0, 0, 0)

	// A wildcard insert and remove each scan the full cache. The remove also
	// invalidates foo.bar and foo.baz, which is not an eviction.
	wc := newSub("foo.*")
	s.Insert(wc)
	s.Remove(wc)
	check(3, 0, 2, 6)

	// Literal changes go straight to their own entry.
	lit := newSub("bar.baz")
	s.Insert(lit)
	s.Remove(lit)
	check(3, 0, 2, 6)

	// The literal remove emptied the cache, so this overflows it by one entry
	// and every entry the sweep drops is one of these.
	const fill = slCacheMax + 1
	for i := range fill {
		s.Match(fmt.Sprintf("evict.%d", i))
	}
	checkFor(t, 2*time.Second, 10*time.Millisecond, func() error {
		if n := s.CacheCount(); n > slCacheSweep {
			return fmt.Errorf("cache count %d, want at most %d", n, slCacheSweep)
		}
		return nil
	})
	check(3+fill, fill-uint64(s.CacheCount()), 2, 6)
}
