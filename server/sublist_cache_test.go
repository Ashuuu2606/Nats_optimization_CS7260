package server

import (
	"fmt"
	"hash/maphash"
	"maps"
	"math"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// cacheSwitches are the environment variables that select cache mechanisms,
// each with its settings. The empty setting is off.
var cacheSwitches = []struct {
	env    string
	values []string
}{
	{"NATS_SLC_ADMIT", []string{"", "1"}},
	{"NATS_SLC_REBUILD", []string{"", "1"}},
	{"NATS_SLC_INDEX", []string{"", "dense", "trie"}},
	{"NATS_SLC_SELRB", []string{"", "1"}},
	{"NATS_SLC_LOCKFREE", []string{"", "1"}},
	{"NATS_SLC_EVICT", []string{"", "lfu"}},
	{"NATS_SLC_OPTSTORE", []string{"", "1"}},
	{"NATS_SLC_SHADOW", []string{"", "1"}},
}

// cacheSettings are environment variables that tune a mechanism rather than
// select one. setCacheConfig clears them too, but they are not combined.
var cacheSettings = []string{"NATS_SLC_SWEEP"}

type cacheConfig struct {
	name string
	env  map[string]string
}

// cacheConfigs covers every pair of settings of any two switches, starting
// from stock, every switch on, and each switch on alone. Every combination
// would grow too fast to run; most interactions between mechanisms involve
// two of them. A configuration is named by its enabled switches, e.g.
// "admit+rebuild".
var cacheConfigs = func() []cacheConfig {
	// All combinations, as indexes into each switch's values.
	all := [][]int{{}}
	for _, sw := range cacheSwitches {
		var next [][]int
		for _, c := range all {
			for v := range sw.values {
				next = append(next, append(slices.Clone(c), v))
			}
		}
		all = next
	}
	type pair struct{ i, vi, j, vj int }
	uncovered := map[pair]bool{}
	for _, c := range all {
		for i := range c {
			for j := i + 1; j < len(c); j++ {
				uncovered[pair{i, c[i], j, c[j]}] = true
			}
		}
	}
	gain := func(c []int) int {
		n := 0
		for i := range c {
			for j := i + 1; j < len(c); j++ {
				if uncovered[pair{i, c[i], j, c[j]}] {
					n++
				}
			}
		}
		return n
	}
	var chosen [][]int
	take := func(c []int) {
		for i := range c {
			for j := i + 1; j < len(c); j++ {
				delete(uncovered, pair{i, c[i], j, c[j]})
			}
		}
		chosen = append(chosen, c)
	}
	take(all[0])
	take(all[len(all)-1])
	for i, sw := range cacheSwitches {
		for v := 1; v < len(sw.values); v++ {
			c := make([]int, len(cacheSwitches))
			c[i] = v
			take(c)
		}
	}
	for len(uncovered) > 0 {
		best := all[0]
		for _, c := range all {
			if gain(c) > gain(best) {
				best = c
			}
		}
		take(best)
	}

	configs := make([]cacheConfig, len(chosen))
	for k, c := range chosen {
		env, names := map[string]string{}, []string{}
		for i, v := range c {
			sw := cacheSwitches[i]
			env[sw.env] = sw.values[v]
			if name := strings.ToLower(strings.TrimPrefix(sw.env, "NATS_SLC_")); sw.values[v] == "1" {
				names = append(names, name)
			} else if sw.values[v] != "" {
				names = append(names, name+"="+sw.values[v])
			}
		}
		configs[k] = cacheConfig{strings.Join(names, "+"), env}
		if configs[k].name == "" {
			configs[k].name = "stock"
		}
	}
	return configs
}()

// setCacheConfig sets the switches in env and clears all others, so a test
// is unaffected by switches set in the calling environment.
func setCacheConfig(t testing.TB, env map[string]string) {
	t.Helper()
	for _, sw := range cacheSwitches {
		t.Setenv(sw.env, env[sw.env])
	}
	for _, k := range cacheSettings {
		t.Setenv(k, env[k])
	}
}

func forEachCacheConfig(t *testing.T, f func(*testing.T)) {
	for _, c := range cacheConfigs {
		t.Run(c.name, func(t *testing.T) {
			setCacheConfig(t, c.env)
			f(t)
		})
	}
}

// switchModes starts a goroutine that switches the cache of s off and on every
// interval until done is set. It calls started.Done once it is running.
func switchModes(t *testing.T, s *Sublist, interval time.Duration, done *atomic.Bool, wg, started *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		started.Done()
		for i := 0; !done.Load(); i++ {
			if err := s.applyMatchCacheMode(matchCacheMode(i % 4)); err != nil {
				t.Error(err)
				return
			}
			time.Sleep(interval)
		}
	}()
}

// cacheMatchSet is an order-independent form of a SublistResult. Queue
// subscriptions are keyed by the queue of their group, so a sub placed in the
// wrong group shows up as a difference.
type cacheMatchSet struct {
	psubs map[*subscription]int
	qsubs map[string]map[*subscription]int
}

func newCacheMatchSet(r *SublistResult) cacheMatchSet {
	m := cacheMatchSet{psubs: map[*subscription]int{}, qsubs: map[string]map[*subscription]int{}}
	for _, sub := range r.psubs {
		m.psubs[sub]++
	}
	for _, group := range r.qsubs {
		q := string(group[0].queue)
		if m.qsubs[q] == nil {
			m.qsubs[q] = map[*subscription]int{}
		}
		for _, sub := range group {
			m.qsubs[q][sub]++
		}
	}
	return m
}

func TestCacheCounters(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	var want matchCacheCounters
	check := func() {
		t.Helper()
		got := s.snapshotMatchCache().Counters
		got.WriteLockWait, got.WriteLockHeld = 0, 0
		if got != want {
			t.Fatalf("counters = %+v, want %+v", got, want)
		}
	}

	// Each stored miss takes the write lock; the hit does not.
	for _, subj := range []string{"foo.bar", "foo.baz", "bar.baz", "foo.bar"} {
		s.Match(subj)
	}
	want.Lookups, want.Hits, want.Stores, want.WriteLocks = 4, 1, 3, 3
	check()

	// Interest checks are not lookups, even when answered from the cache.
	s.HasInterest("foo.bar")
	s.NumInterest("foo.baz")
	check()

	// A wildcard insert and remove each scan the full cache and match foo.bar
	// and foo.baz. The remove invalidates them, which is not an eviction.
	wc := newSub("foo.*")
	s.Insert(wc)
	s.Remove(wc)
	want.WildcardUpdates, want.CandidatesChecked, want.WildcardMatches = 2, 6, 4
	want.WriteLocks += 2
	check()

	// Literal changes go straight to their own entry.
	lit := newSub("bar.baz")
	s.Insert(lit)
	s.Remove(lit)
	want.WriteLocks += 2
	check()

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
	want.Lookups += fill
	want.Stores += fill
	want.Evictions = fill - uint64(s.CacheCount())
	want.WriteLocks += fill + 1
	check()

	// Wildcard changes are counted with the cache off; nothing is scanned.
	if err := s.applyMatchCacheMode(matchCacheOff); err != nil {
		t.Fatal(err)
	}
	s.Match("foo.bar")
	s.Insert(wc)
	s.Remove(wc)
	want.Lookups++
	want.WildcardUpdates += 2
	want.WriteLocks += 3
	check()

	// Lookups made internally under the lock, here by interest notification,
	// are not counted.
	if err := s.applyMatchCacheMode(matchCacheOnScan); err != nil {
		t.Fatal(err)
	}
	ch := make(chan bool, 2)
	for range 2 {
		s.RegisterNotification("foo.qux", ch)
		s.ClearNotification("foo.qux", ch)
	}
	want.WriteLocks++
	check()
}

// TestCacheWriteLockTimes checks that a write lock blocked by a reader counts
// its wait, and that a timed write lock counts the time it was held, scaled
// by the sampling rate.
func TestCacheWriteLockTimes(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	const blocked = 20 * time.Millisecond

	s.RLock()
	done := make(chan struct{})
	go func() {
		s.Insert(newSub("foo.bar"))
		close(done)
	}()
	// Once the insert waits in Lock, new readers are refused.
	for s.TryRLock() {
		s.RUnlock()
		runtime.Gosched()
	}
	time.Sleep(blocked)
	s.RUnlock()
	<-done
	if c := s.snapshotMatchCache().Counters; c.WriteLocks != 1 || c.WriteLockWait < uint64(blocked) {
		t.Fatalf("after a blocked insert: %+v", c)
	}

	before := s.snapshotMatchCache().Counters.WriteLockHeld
	s.Lock()
	s.cstats.untimedLocks = 0
	s.Unlock()
	locked := s.wlock()
	time.Sleep(blocked)
	s.wunlock(locked)
	if held := s.snapshotMatchCache().Counters.WriteLockHeld - before; held < writeLockSample*uint64(blocked) {
		t.Fatalf("held %v, want at least %v", time.Duration(held), writeLockSample*blocked)
	}
}

// TestCacheOptimisticStore stores misses while a covering wildcard is
// subscribed and unsubscribed, and requires every cached result to include
// the wildcard exactly while it is subscribed, so that no store raced past a
// change.
func TestCacheOptimisticStore(t *testing.T) {
	for _, env := range []map[string]string{
		{"NATS_SLC_OPTSTORE": "1"},
		{"NATS_SLC_OPTSTORE": "1", "NATS_SLC_INDEX": "trie"},
		{"NATS_SLC_OPTSTORE": "1", "NATS_SLC_LOCKFREE": "1"},
		{"NATS_SLC_OPTSTORE": "1", "NATS_SLC_ADMIT": "1"},
	} {
		setCacheConfig(t, env)
		testCacheOptimisticStore(t)
	}
}

func testCacheOptimisticStore(t *testing.T) {
	s := NewSublistWithCache()
	s.sweepTo = slCacheMax
	wc := newSub("o.>")

	// Invalid subjects return early and must release the read lock.
	for _, subj := range []string{"o..x", "o."} {
		s.Match(subj)
		if !s.TryLock() {
			t.Fatalf("lock still held after matching %q", subj)
		}
		s.Unlock()
	}

	var done atomic.Bool
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; !done.Load(); i++ {
				s.Match(fmt.Sprintf("o.%d.%d", g, i%(slCacheMax/4)))
			}
		}()
	}
	defer func() {
		done.Store(true)
		wg.Wait()
	}()
	check := func(subscribed bool) {
		t.Helper()
		s.RLock()
		defer s.RUnlock()
		for key, r := range s.cache {
			if slices.Contains(r.psubs, wc) != subscribed {
				t.Fatalf("cached %q includes the wildcard: %v, subscribed: %v", key, !subscribed, subscribed)
			}
		}
	}
	for range 5_000 {
		s.Insert(wc)
		check(true)
		s.Remove(wc)
		check(false)
	}
}

// TestCacheShadow feeds the same lookups to sublists with the cache off and
// the shadow cache on, and to one with the cache on, and compares the mean
// estimated hit rate of four independent samples with the real one. The
// workloads stay away from the cache's limit, where the size of the sample
// decides whether its subjects fit.
func TestCacheShadow(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_SHADOW": "1"})
	r := rand.New(rand.NewPCG(7260, 5))
	z := rand.NewZipf(rand.New(rand.NewPCG(7260, 6)), 1.1, 1, 4095)
	oneTime := 0
	for _, tc := range []struct {
		name string
		next func() string
	}{
		{"zipf", func() string { return "svc.s" + strconv.FormatUint(z.Uint64(), 10) }},
		{"fits", func() string { return "svc.s" + strconv.Itoa(r.IntN(512)) }},
		{"thrashes", func() string { return "svc.s" + strconv.Itoa(r.IntN(8192)) }},
		{"one-time", func() string {
			if r.IntN(2) == 0 {
				oneTime++
				return "_INBOX.x." + strconv.Itoa(oneTime)
			}
			return "svc.s" + strconv.Itoa(r.IntN(512))
		}},
	} {
		on := NewSublistWithCache()
		on.Insert(newSub("svc.>"))
		off := make([]*Sublist, 4)
		for i := range off {
			off[i] = NewSublistWithCache()
			if err := off[i].applyMatchCacheMode(matchCacheOff); err != nil {
				t.Fatal(err)
			}
			off[i].Insert(newSub("svc.>"))
		}
		match := func() {
			subj := tc.next()
			on.Match(subj)
			for _, s := range off {
				s.Match(subj)
			}
		}
		for range 100_000 {
			match()
		}
		ra := on.snapshotMatchCache().Counters
		before := make([]matchCacheCounters, len(off))
		for i, s := range off {
			before[i] = s.snapshotMatchCache().Counters
		}
		for range 400_000 {
			match()
		}
		rb := on.snapshotMatchCache().Counters
		real := float64(rb.Hits-ra.Hits) / float64(rb.Lookups-ra.Lookups)
		var est float64
		for i, s := range off {
			a, b := before[i], s.snapshotMatchCache().Counters
			misses := (b.ShadowLookups - a.ShadowLookups) - (b.ShadowHits - a.ShadowHits)
			est += (1 - shadowRate*float64(misses)/float64(b.Lookups-a.Lookups)) / float64(len(off))
		}
		if math.Abs(est-real) > 0.1 {
			t.Errorf("%s: estimated hit rate %.3f, cache %.3f", tc.name, est, real)
		}
	}

	// The shadow cache only runs while the cache is off.
	s := NewSublistWithCache()
	for i := range 1000 {
		s.Match("svc.s" + strconv.Itoa(i))
	}
	if c := s.snapshotMatchCache().Counters; c.ShadowLookups != 0 {
		t.Fatalf("shadow cache counted %d lookups with the cache on", c.ShadowLookups)
	}
}

// TestCacheShadowSwitch starts and stops the shadow cache at runtime, while
// lookups run, and checks that it counts only while started and starts empty.
func TestCacheShadowSwitch(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	if err := s.applyMatchCacheMode(matchCacheOff); err != nil {
		t.Fatal(err)
	}
	s.Insert(newSub("svc.>"))
	subjects := make([]string, 256)
	for i := range subjects {
		subjects[i] = "svc.s" + strconv.Itoa(i)
	}
	lookups := func() (uint64, uint64) {
		for _, subj := range subjects {
			s.Match(subj)
		}
		c := s.snapshotMatchCache().Counters
		return c.ShadowLookups, c.ShadowHits
	}
	if n, _ := lookups(); n != 0 {
		t.Fatalf("shadow counted %d lookups before it was started", n)
	}

	var _ matchCacheShadowTarget = s
	s.setMatchCacheShadow(true)
	n1, h1 := lookups()
	n2, h2 := lookups()
	if n1 == 0 || h1 != 0 || n2-n1 != n1 || h2-h1 != n1 {
		t.Fatalf("started: %d lookups and %d hits, then %d and %d; want misses, then hits", n1, h1, n2, h2)
	}

	s.setMatchCacheShadow(false)
	if n3, _ := lookups(); n3 != n2 {
		t.Fatalf("stopped shadow counted %d more lookups", n3-n2)
	}

	// Restarting empties it, so the same subjects miss again.
	s.setMatchCacheShadow(true)
	if n4, h4 := lookups(); n4-n2 != n1 || h4 != h2 {
		t.Fatalf("restarted: %d lookups, %d hits, want %d misses", n4-n2, h4-h2, n1)
	}

	// A sublist without a cache cannot switch modes and has no shadow.
	nc := NewSublistNoCache()
	nc.setMatchCacheShadow(true)
	if nc.shadow.Load() != nil {
		t.Fatal("shadow started on a sublist without a cache")
	}

	// Switching it while lookups run is safe.
	var done atomic.Bool
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; !done.Load(); i++ {
				s.Match(subjects[i%len(subjects)])
			}
		}()
	}
	for i := range 1000 {
		s.setMatchCacheShadow(i%2 == 0)
	}
	done.Store(true)
	wg.Wait()
}

// TestCacheDifferential applies the same random operations to a cached sublist
// and to an uncached reference, and requires every match to agree.
func TestCacheDifferential(t *testing.T) {
	forEachCacheConfig(t, testCacheDifferential)
}

func testCacheDifferential(t *testing.T) {
	const ops = 200_000
	r := rand.New(rand.NewPCG(7260, 1))
	s, ref := NewSublistWithCache(), NewSublistNoCache()

	// Four tokens and at most four levels give 340 literal subjects, so
	// matches hit the cache and wildcards overlap often.
	subject := func(wildcards bool) string {
		toks := make([]string, 1+r.IntN(4))
		for i := range toks {
			if wildcards && r.IntN(5) == 0 {
				toks[i] = pwcs
			} else {
				toks[i] = "t" + strconv.Itoa(r.IntN(4))
			}
		}
		if wildcards && r.IntN(4) == 0 {
			toks[len(toks)-1] = fwcs
		}
		return strings.Join(toks, tsep)
	}
	apply := func(op int, f func(*Sublist) error) {
		t.Helper()
		if err, rerr := f(s), f(ref); err != rerr {
			t.Fatalf("op %d: error %v, reference %v", op, err, rerr)
		}
	}
	var buf []byte
	match := func(op int, subj string) {
		t.Helper()
		// MatchBytes with a reused buffer catches cache keys that alias
		// caller memory.
		var got *SublistResult
		if r.IntN(2) == 0 {
			buf = append(buf[:0], subj...)
			got = s.MatchBytes(buf)
		} else {
			got = s.Match(subj)
		}
		if g, w := newCacheMatchSet(got), newCacheMatchSet(ref.Match(subj)); !reflect.DeepEqual(g, w) {
			t.Fatalf("op %d: Match(%q) = %v, want %v", op, subj, g, w)
		}
		// NumInterest is not compared: on a miss it stops at the first
		// matching level, so stock counts already depend on cache state.
		if g, w := s.HasInterest(subj), ref.HasInterest(subj); g != w {
			t.Fatalf("op %d: HasInterest(%q) = %v, want %v", op, subj, g, w)
		}
	}

	// The index must hold exactly the cached subjects. The size is checked
	// after every operation and the contents every 100.
	checkIndex := func(op int, full bool) {
		t.Helper()
		s.RLock()
		defer s.RUnlock()
		if s.lfc != nil && full {
			checkLFCache(t, op, s)
		}
		if s.cidx == nil {
			return
		}
		if s.cidx.size() != len(s.cache) {
			t.Fatalf("op %d: index holds %d subjects, cache %d", op, s.cidx.size(), len(s.cache))
		}
		if !full {
			return
		}
		// With equal sizes, finding every cached subject means the index
		// holds exactly the cached subjects.
		for k := range s.cache {
			if hits := s.cidx.match(k); len(hits) != 1 || hits[0] != k {
				t.Fatalf("op %d: index lookup of cached subject %q returned %q", op, k, hits)
			}
		}
		// Wildcard lookups must return what a scan of the cache would.
		for range 4 {
			pattern := subject(true)
			var want []string
			for k := range s.cache {
				if matchLiteral(k, pattern) {
					want = append(want, k)
				}
			}
			got := slices.Clone(s.cidx.match(pattern))
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("op %d: index match of %q returned %q, want %q", op, pattern, got, want)
			}
		}
		if d, ok := s.cidx.(*denseIndex); ok {
			for i, k := range d.keys {
				if d.pos[k] != i {
					t.Fatalf("op %d: dense index position of %q is %d, want %d", op, k, d.pos[k], i)
				}
			}
		}
	}

	var live []*subscription
	for op := range ops {
		checkIndex(op, op%100 == 0)
		// Inserts outpace removes until about 100 subscriptions are live.
		switch k := r.IntN(10); {
		case k < 3 && len(live) < 100:
			sub := newSub(subject(r.IntN(2) == 0))
			if r.IntN(5) == 0 {
				sub.queue = []byte("q" + strconv.Itoa(r.IntN(2)))
			}
			apply(op, func(sl *Sublist) error { return sl.Insert(sub) })
			live = append(live, sub)

		case k < 4 && len(live) > 0:
			// Mostly small batches, as from a client disconnecting, and some
			// past the selective invalidation limit.
			n := 1 + r.IntN(3)
			if r.IntN(20) == 0 {
				n = 1 + r.IntN(2*slSelectiveRemoveMax)
			}
			batch := make([]*subscription, min(n, len(live)))
			for i := range batch {
				j := r.IntN(len(live))
				batch[i] = live[j]
				live[j] = live[len(live)-1]
				live = live[:len(live)-1]
			}
			if len(batch) == 1 && r.IntN(2) == 0 {
				apply(op, func(sl *Sublist) error { return sl.Remove(batch[0]) })
			} else {
				apply(op, func(sl *Sublist) error { return sl.RemoveBatch(batch) })
			}

		case r.IntN(2000) == 0:
			// Switch the cache off or back on; results must not change.
			mode := matchCacheMode(r.IntN(4))
			if err := s.applyMatchCacheMode(mode); err != nil {
				t.Fatalf("op %d: %v", op, err)
			}
			if snap := s.snapshotMatchCache(); snap.Mode != mode || (mode == matchCacheOff && snap.Entries != 0) {
				t.Fatalf("op %d: snapshot %+v after switching to mode %d", op, snap, mode)
			}

		case r.IntN(4000) == 0:
			// Batch removes often clear the cache before it fills, so
			// occasionally match a burst of fresh subjects twice each. This
			// overflows the cache with or without admission, and the sweep
			// then runs concurrently with the following operations.
			for range 2 {
				for i := range slCacheMax + 64 {
					match(op, fmt.Sprintf("u.%d.%d", op, i))
				}
			}

		default:
			match(op, subject(false))
		}
	}
	checkIndex(ops, true)
	snap := s.snapshotMatchCache()
	if c := snap.Counters; c.Evictions == 0 || c.CandidatesChecked == 0 || snap.ModeVersion == 0 {
		t.Fatalf("cache maintenance not exercised: %+v", snap)
	}
}

// TestCacheIndexMatch drives each index directly with random inserts, removes
// and resets over a few tokens, so subjects are often prefixes of each other,
// and requires every match to equal a scan of the subjects it holds.
func TestCacheIndexMatch(t *testing.T) {
	tokens := []string{"a", "b", "ab"}
	subject := func(r *rand.Rand, wildcards bool) string {
		toks := make([]string, 1+r.IntN(4))
		for i := range toks {
			if wildcards && r.IntN(3) == 0 {
				toks[i] = pwcs
			} else {
				toks[i] = tokens[r.IntN(len(tokens))]
			}
		}
		if wildcards && r.IntN(3) == 0 {
			toks[len(toks)-1] = fwcs
		}
		return strings.Join(toks, tsep)
	}
	indexes := map[string]func() cacheIndex{
		"dense": func() cacheIndex { return newDenseIndex() },
		"trie":  func() cacheIndex { return newTrieIndex() },
	}
	for name, newIndex := range indexes {
		t.Run(name, func(t *testing.T) {
			r := rand.New(rand.NewPCG(7260, 3))
			idx, held := newIndex(), map[string]bool{}
			for op := range 50_000 {
				switch subj := subject(r, false); r.IntN(10) {
				case 0, 1, 2:
					if !held[subj] {
						idx.insert(subj)
						held[subj] = true
					}
				case 3, 4:
					idx.remove(subj)
					delete(held, subj)
				case 5:
					if r.IntN(50) == 0 {
						idx.reset()
						clear(held)
					}
				default:
					pattern := subject(r, true)
					var want []string
					for k := range held {
						if matchLiteral(k, pattern) {
							want = append(want, k)
						}
					}
					got := slices.Clone(idx.match(pattern))
					slices.Sort(got)
					slices.Sort(want)
					if !slices.Equal(got, want) {
						t.Fatalf("op %d: match(%q) = %q, want %q", op, pattern, got, want)
					}
				}
				if idx.size() != len(held) {
					t.Fatalf("op %d: size %d, want %d", op, idx.size(), len(held))
				}
				if n := indexedSubjects(t, idx); n != len(held) {
					t.Fatalf("op %d: index stores %d subjects, want %d", op, n, len(held))
				}
			}
		})
	}
}

// checkLFCache requires the lock-free mirror to hold exactly the cached
// subjects with the same results. Assumes the sublist lock is held.
func checkLFCache(t *testing.T, op int, s *Sublist) {
	t.Helper()
	tab := s.lfc.tab.Load()
	if (tab == nil) != (s.cache == nil) {
		t.Fatalf("op %d: mirror on %v, cache on %v", op, tab != nil, s.cache != nil)
	}
	if tab == nil {
		return
	}
	n := 0
	for i := range tab.slots {
		if e := tab.slots[i].Load(); e != nil && e != lfTomb {
			if r, ok := s.cache[e.key]; !ok || r != e.r.Load() {
				t.Fatalf("op %d: mirror entry %q does not match the cache", op, e.key)
			}
			n++
		}
	}
	if n != len(s.cache) || s.lfc.n != n {
		t.Fatalf("op %d: mirror holds %d entries (counted %d), cache %d", op, n, s.lfc.n, len(s.cache))
	}
}

// indexedSubjects counts the subjects an index actually stores, failing on
// empty trie nodes and on tokens held in more than one way.
func indexedSubjects(t *testing.T, idx cacheIndex) int {
	t.Helper()
	switch idx := idx.(type) {
	case *trieIndex:
		var count func(n *trieNode, root bool) int
		count = func(n *trieNode, root bool) int {
			c := len(n.ends) + len(n.tails)
			if n.key != "" {
				c++
			}
			if !root && c == 0 && len(n.kids) == 0 {
				t.Fatal("empty trie node not pruned")
			}
			for tok := range n.ends {
				if _, ok := n.tails[tok]; ok {
					t.Fatalf("token %q is both an end and a tail", tok)
				}
			}
			for tok, k := range n.kids {
				_, end := n.ends[tok]
				_, tail := n.tails[tok]
				if end || tail {
					t.Fatalf("token %q is both a node and an end or tail", tok)
				}
				c += count(k, false)
			}
			return c
		}
		return count(idx.root, true)
	}
	return idx.size()
}

// TestCacheConcurrentStability matches a fixed set of subjects from several
// goroutines while another goroutine churns wildcard subscriptions in a
// disjoint namespace. No result may differ from the one computed up front.
func TestCacheConcurrentStability(t *testing.T) {
	forEachCacheConfig(t, testCacheConcurrentStability)
}

func testCacheConcurrentStability(t *testing.T) {
	const readers, churn = 4, 20_000
	s := NewSublistWithCache()
	subjects := make([]string, 64)
	for i := range subjects {
		subjects[i] = fmt.Sprintf("st.a%d.b%d", i%8, i)
		s.Insert(newSub(subjects[i]))
	}
	for i := range 8 {
		s.Insert(newSub(fmt.Sprintf("st.a%d.*", i)))
	}
	s.Insert(newQSub("st.>", "q"))
	want := make(map[string]cacheMatchSet, len(subjects))
	for _, subj := range subjects {
		want[subj] = newCacheMatchSet(s.Match(subj))
	}

	var done atomic.Bool
	var wg, started sync.WaitGroup
	started.Add(readers)
	for g := range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(g), 0))
			for i := 0; !done.Load(); i++ {
				if i == 1 {
					started.Done()
				}
				// One-time subjects keep the cache sweeping.
				if i%4 == 0 {
					s.Match(fmt.Sprintf("uniq.%d.%d", g, i))
				}
				subj := subjects[r.IntN(len(subjects))]
				if got := newCacheMatchSet(s.Match(subj)); !reflect.DeepEqual(got, want[subj]) {
					t.Errorf("Match(%q) = %v, want %v", subj, got, want[subj])
					return
				}
			}
		}()
	}

	started.Wait()
	r := rand.New(rand.NewPCG(uint64(readers), 0))
	for range churn {
		sub := newSub(fmt.Sprintf("ch.x%d.*", r.IntN(100)))
		s.Insert(sub)
		s.Remove(sub)
	}
	done.Store(true)
	wg.Wait()
}

// TestCacheConcurrentInvalidation checks that no result goes stale under
// concurrency. Readers keep the cache populated for a small set of subjects
// and another goroutine switches the cache off and on, while a writer changes
// subscriptions that match them. After each change the writer requires every
// subject to match as on an uncached reference, so a result computed before
// the change and stored after it is detected.
func TestCacheConcurrentInvalidation(t *testing.T) {
	forEachCacheConfig(t, testCacheConcurrentInvalidation)
}

func testCacheConcurrentInvalidation(t *testing.T) {
	const readers, changes = 4, 5_000
	s, ref := NewSublistWithCache(), NewSublistNoCache()
	subjects := make([]string, 8)
	for i := range subjects {
		subjects[i] = "inv.s" + strconv.Itoa(i)
	}
	patterns := append([]string{"inv.*", "inv.>", "*.s0", ">"}, subjects...)

	var done atomic.Bool
	var wg, started sync.WaitGroup
	started.Add(readers + 1)
	for g := range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; !done.Load(); i++ {
				if i == 1 {
					started.Done()
				}
				s.Match(subjects[(g+i)%len(subjects)])
			}
		}()
	}
	switchModes(t, s, 50*time.Microsecond, &done, &wg, &started)
	defer func() {
		done.Store(true)
		wg.Wait()
	}()

	started.Wait()
	r := rand.New(rand.NewPCG(7260, 2))
	var live []*subscription
	for op := range changes {
		if len(live) > 1 && r.IntN(8) == 0 {
			batch := []*subscription{live[len(live)-1], live[len(live)-2]}
			live = live[:len(live)-2]
			s.RemoveBatch(batch)
			ref.RemoveBatch(batch)
		} else if len(live) > 0 && r.IntN(2) == 0 {
			i := r.IntN(len(live))
			s.Remove(live[i])
			ref.Remove(live[i])
			live[i] = live[len(live)-1]
			live = live[:len(live)-1]
		} else {
			sub := newSub(patterns[r.IntN(len(patterns))])
			s.Insert(sub)
			ref.Insert(sub)
			live = append(live, sub)
		}
		for _, subj := range subjects {
			if g, w := newCacheMatchSet(s.Match(subj)), newCacheMatchSet(ref.Match(subj)); !reflect.DeepEqual(g, w) {
				t.Fatalf("change %d: Match(%q) = %v, want %v", op, subj, g, w)
			}
		}
	}
}

// TestCacheStatsCounters checks that Stats reports the cache counters of the
// policy snapshot and that aggregating stats sums them.
func TestCacheStatsCounters(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	wc := newSub("foo.*")
	s.Insert(wc)
	for _, subj := range []string{"foo.bar", "foo.baz", "foo.bar"} {
		s.Match(subj)
	}
	s.HasInterest("foo.bar")
	s.Remove(wc)

	c := s.snapshotMatchCache().Counters
	st := s.Stats()
	got := matchCacheCounters{
		Lookups: st.NumLookups, Hits: st.NumHits, Stores: st.NumStores,
		WildcardUpdates: st.NumWildcardUpdates, CandidatesChecked: st.NumCandidatesChecked,
		WildcardMatches: st.NumWildcardMatches, Evictions: st.NumEvictions,
		WriteLocks: st.NumWriteLocks, WriteLockWait: st.WriteLockWaitNanos, WriteLockHeld: st.WriteLockHeldNanos,
	}
	if got != c || c.Lookups != 3 || c.Hits != 1 {
		t.Fatalf("stats counters %+v, snapshot %+v", got, c)
	}
	total := &SublistStats{}
	total.add(st)
	total.add(st)
	if total.NumLookups != 2*c.Lookups || total.NumCandidatesChecked != 2*c.CandidatesChecked {
		t.Fatalf("aggregated stats %+v, want twice %+v", total, c)
	}
}

func TestCacheCalibrate(t *testing.T) {
	forEachCacheConfig(t, func(t *testing.T) {
		start := time.Now()
		costs := calibrateMatchCache()
		if d := time.Since(start); d > 10*time.Second {
			t.Fatalf("calibration took %v", d)
		}
		for mode, c := range costs {
			if c.Hit <= 0 || c.Store <= 0 || c.Reject <= 0 || c.WildcardBase <= 0 {
				t.Fatalf("mode %d: invalid costs %+v", mode, c)
			}
			if mode != int(matchCacheOff) && c.WildcardPerMatch <= 0 {
				t.Fatalf("mode %d: no cost per matched subject: %+v", mode, c)
			}
		}
		for _, mode := range []matchCacheMode{matchCacheOnDense, matchCacheOnTrie} {
			if costs[mode].Enter <= 0 {
				t.Fatalf("mode %d: no cost for building the index: %+v", mode, costs[mode])
			}
		}
		// The trie skips the full cache scan, which costs over ten times more.
		if costs[matchCacheOnTrie].WildcardBase >= costs[matchCacheOnScan].WildcardBase {
			t.Fatalf("trie wildcard change not cheaper than a scan: %+v", costs)
		}
	})
	// A high sweep target makes stores costlier, which must not leak into
	// the cost per matched subject.
	setCacheConfig(t, map[string]string{"NATS_SLC_SWEEP": "900"})
	for mode, c := range calibrateMatchCache() {
		if mode != int(matchCacheOff) && c.WildcardPerMatch <= 0 {
			t.Fatalf("sweep 900, mode %d: no cost per matched subject: %+v", mode, c)
		}
	}
}

// TestCacheWildcardMatches checks that every caching mode counts the cached
// subjects wildcard changes match, whether it scans or uses an index.
func TestCacheWildcardMatches(t *testing.T) {
	setCacheConfig(t, nil)
	for _, mode := range []matchCacheMode{matchCacheOnScan, matchCacheOnDense, matchCacheOnTrie} {
		s := NewSublistWithCache()
		s.applyMatchCacheMode(mode)
		for _, subj := range []string{"foo.bar", "foo.baz", "bar.baz"} {
			s.Match(subj)
		}
		wc := newSub("foo.*")
		s.Insert(wc)
		s.Remove(wc)
		if n := s.snapshotMatchCache().Counters.WildcardMatches; n != 4 {
			t.Fatalf("mode %d: %d wildcard matches, want 4", mode, n)
		}
	}
}

func TestCacheModeSwitch(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	sub := newSub("foo.*")
	s.Insert(sub)
	s.Match("foo.bar")

	steps := []struct {
		mode    matchCacheMode
		version uint64
		entries int
	}{
		{matchCacheOnScan, 0, 1},  // already on: no change
		{matchCacheOnDense, 1, 1}, // the cache is kept and indexed
		{matchCacheOnTrie, 2, 1},
		{matchCacheOnScan, 3, 1},
		{matchCacheOff, 4, 0}, // the cache is dropped
		{matchCacheOff, 4, 0},
		{matchCacheOnTrie, 5, 0}, // a new, empty cache
		{matchCacheOnDense, 6, 1},
	}
	for i, st := range steps {
		if err := s.applyMatchCacheMode(st.mode); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		snap := s.snapshotMatchCache()
		if snap.Mode != st.mode || snap.ModeVersion != st.version || snap.Entries != st.entries {
			t.Fatalf("step %d: snapshot %+v, want mode %d, version %d, %d entries", i, snap, st.mode, st.version, st.entries)
		}
		s.RLock()
		if s.cidx != nil && s.cidx.size() != len(s.cache) {
			t.Fatalf("step %d: index holds %d subjects, cache %d", i, s.cidx.size(), len(s.cache))
		}
		s.RUnlock()
		if r := s.Match("foo.bar"); len(r.psubs) != 1 || r.psubs[0] != sub {
			t.Fatalf("step %d: wrong result %+v", i, r)
		}
	}

	// A rejected request leaves the state intact, apart from the write lock
	// it took.
	before := s.snapshotMatchCache()
	if err := s.applyMatchCacheMode(matchCacheOnTrie + 1); err != errMatchCacheMode {
		t.Fatalf("unknown mode: error %v, want %v", err, errMatchCacheMode)
	}
	after := s.snapshotMatchCache()
	before.Counters.WriteLocks++
	before.Counters.WriteLockWait, before.Counters.WriteLockHeld = after.Counters.WriteLockWait, after.Counters.WriteLockHeld
	if after != before {
		t.Fatalf("snapshot %+v after rejected switch, want %+v", after, before)
	}

	// A sublist created without a cache cannot be switched on.
	nc := NewSublistNoCache()
	if err := nc.applyMatchCacheMode(matchCacheOnScan); err != errMatchCacheOptOut {
		t.Fatalf("opt-out sublist: error %v, want %v", err, errMatchCacheOptOut)
	}
	if err := nc.applyMatchCacheMode(matchCacheOff); err != nil {
		t.Fatalf("opt-out sublist, switch to current mode: %v", err)
	}
	if snap := nc.snapshotMatchCache(); snap.Mode != matchCacheOff || snap.ModeVersion != 0 {
		t.Fatalf("opt-out sublist: snapshot %+v", snap)
	}
}

// TestCachePendingSweep checks that a sweep scheduled before a mode switch
// does not act on the cache that replaced the one it was scheduled for.
func TestCachePendingSweep(t *testing.T) {
	setCacheConfig(t, nil)
	s := NewSublistWithCache()
	ver := s.snapshotMatchCache().ModeVersion
	s.applyMatchCacheMode(matchCacheOff)
	s.applyMatchCacheMode(matchCacheOnScan)
	for i := range slCacheSweep + 1 {
		s.Match("p." + strconv.Itoa(i))
	}
	s.reduceCacheCount(ver)
	if snap := s.snapshotMatchCache(); snap.Entries != slCacheSweep+1 || snap.Counters.Evictions != 0 {
		t.Fatalf("stale sweep changed the cache: %+v", snap)
	}

	// While the stale sweep is pending, the new cache cannot schedule its own,
	// so the stale one must sweep it if it has grown past the limit.
	atomic.StoreInt32(&s.ccSweep, 1)
	for i := range slCacheMax {
		s.Match("q." + strconv.Itoa(i))
	}
	if n := s.CacheCount(); n <= slCacheMax {
		t.Fatalf("cache count %d, want over %d", n, slCacheMax)
	}
	s.reduceCacheCount(ver)
	if n := s.CacheCount(); n != slCacheSweep {
		t.Fatalf("cache count %d after stale sweep of an overfull cache, want %d", n, slCacheSweep)
	}
}

// TestCacheConcurrentSwitches switches the cache off and on while lookups
// that overflow and sweep it, interest checks and subscription changes run
// concurrently. Every match must stay correct, and since counters are
// cumulative, none may decrease between snapshots taken meanwhile.
func TestCacheConcurrentSwitches(t *testing.T) {
	forEachCacheConfig(t, testCacheConcurrentSwitches)
}

func testCacheConcurrentSwitches(t *testing.T) {
	s := NewSublistWithCache()
	sub := newSub("mono.*")
	s.Insert(sub)
	var done atomic.Bool
	var wg, started sync.WaitGroup
	started.Add(3)
	switchModes(t, s, 20*time.Millisecond, &done, &wg, &started)
	for g := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			started.Done()
			for i := 0; !done.Load(); i++ {
				subj := "mono." + strconv.Itoa(i%2048)
				if r := s.Match(subj); len(r.psubs) != 1 || r.psubs[0] != sub || !s.HasInterest(subj) {
					t.Errorf("Match(%q) = %+v", subj, r)
					return
				}
				if g == 0 && i%64 == 0 {
					wc := newSub("mono.x.>")
					s.Insert(wc)
					s.Remove(wc)
				}
			}
		}()
	}
	defer func() {
		done.Store(true)
		wg.Wait()
	}()

	// Take snapshots until the workload has produced hits, sweeps and
	// switches, which takes longer than any fixed count on a fast machine.
	started.Wait()
	var prev matchCacheCounters
	for deadline := time.Now().Add(10 * time.Second); ; {
		snap := s.snapshotMatchCache()
		c := snap.Counters
		if c.Lookups < prev.Lookups || c.Hits < prev.Hits || c.Stores < prev.Stores ||
			c.WildcardUpdates < prev.WildcardUpdates || c.CandidatesChecked < prev.CandidatesChecked ||
			c.Evictions < prev.Evictions || c.Hits > c.Lookups {
			t.Fatalf("counters went from %+v to %+v", prev, c)
		}
		prev = c
		if c.Hits > 0 && c.Evictions > 0 && snap.ModeVersion >= 2 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("workload did not exercise hits, sweeps and switches: %+v", snap)
		}
	}
}

func TestCacheAdmission(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_ADMIT": "1"})
	s := NewSublistWithCache()
	sub := newSub("foo.*")
	s.Insert(sub)

	// The first miss is answered but not stored; the second is stored.
	for i, cached := range []int{0, 1, 1} {
		if r := s.Match("foo.bar"); len(r.psubs) != 1 || r.psubs[0] != sub {
			t.Fatalf("match %d: wrong result %+v", i, r)
		}
		if n := s.CacheCount(); n != cached {
			t.Fatalf("match %d: cache count %d, want %d", i, n, cached)
		}
	}
	if n := s.admit.rejects.Load(); n != 1 {
		t.Fatalf("admitRejects = %d, want 1", n)
	}

	// One-time subjects stay out of the cache, except for filter false
	// positives, which average about 0.5% over this many subjects.
	const unique = 4096
	for i := range unique {
		s.Match("inbox." + strconv.Itoa(i))
	}
	if stored := s.snapshotMatchCache().Counters.Stores - 1; stored > unique/100 {
		t.Fatalf("%d of %d one-time subjects stored", stored, unique)
	}
}

func TestCacheRebuild(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_REBUILD": "1"})
	s := NewSublistWithCache()
	s.Insert(newSub("r.*"))
	for i := range slCacheMax {
		s.Match("r." + strconv.Itoa(i))
	}
	s.RLock()
	before, old := maps.Clone(s.cache), reflect.ValueOf(s.cache).UnsafePointer()
	s.RUnlock()

	s.reduceCacheCount(0)
	s.RLock()
	defer s.RUnlock()
	if reflect.ValueOf(s.cache).UnsafePointer() == old {
		t.Fatal("cache map not replaced after sweep")
	}
	if len(s.cache) != slCacheSweep {
		t.Fatalf("cache count %d after sweep, want %d", len(s.cache), slCacheSweep)
	}
	for k, r := range s.cache {
		if before[k] != r {
			t.Fatalf("entry %q changed by rebuild", k)
		}
	}
}

func TestCacheSelectiveRemoveBatch(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_SELRB": "1"})
	s := NewSublistWithCache()
	keep := newSub("keep.*")
	s.Insert(keep)
	for i := range 100 {
		s.Match("keep." + strconv.Itoa(i))
	}
	batch := func(n int) []*subscription {
		var subs []*subscription
		for i := 1; i <= n; i++ {
			subs = append(subs, newSub("gone."+strconv.Itoa(i)))
		}
		for _, sub := range subs {
			s.Insert(sub)
		}
		s.Match("gone.1")
		return subs
	}

	// A small batch invalidates only the entry it affects.
	s.RemoveBatch(batch(slSelectiveRemoveMax))
	if n := s.CacheCount(); n != 100 {
		t.Fatalf("cache count %d after a small batch, want 100", n)
	}
	if r := s.Match("gone.1"); len(r.psubs) != 0 {
		t.Fatalf("stale result after a small batch: %+v", r)
	}

	// A larger batch drops the cache, as without the switch.
	s.RemoveBatch(batch(slSelectiveRemoveMax + 1))
	if n := s.CacheCount(); n != 0 {
		t.Fatalf("cache count %d after a large batch, want 0", n)
	}

	// Without an index a wildcard would scan the cache, so a small batch
	// containing one also drops it.
	for i := range 100 {
		s.Match("keep." + strconv.Itoa(i))
	}
	s.RemoveBatch(append(batch(2), newSub("gone.*")))
	if n := s.CacheCount(); n != 0 {
		t.Fatalf("cache count %d after a batch with a wildcard, want 0", n)
	}
}

func TestCacheSweepTarget(t *testing.T) {
	for _, tc := range []struct {
		env  string
		want int
	}{{"", slCacheSweep}, {"896", 896}, {"0", 0}, {"1024", slCacheSweep}, {"x", slCacheSweep}} {
		setCacheConfig(t, map[string]string{"NATS_SLC_SWEEP": tc.env})
		// Filling to the limit, not past it, starts no background sweep.
		s := NewSublistWithCache()
		for i := range slCacheMax {
			s.Match("t." + strconv.Itoa(i))
		}
		s.reduceCacheCount(0)
		if n := s.CacheCount(); n != tc.want {
			t.Fatalf("NATS_SLC_SWEEP=%q: %d entries after a sweep, want %d", tc.env, n, tc.want)
		}
	}
}

// TestCacheDifferentialSweepTarget runs the differential test with a high
// sweep target, so sweeps are frequent, and every other mechanism enabled.
func TestCacheDifferentialSweepTarget(t *testing.T) {
	setCacheConfig(t, map[string]string{
		"NATS_SLC_SWEEP": "896", "NATS_SLC_ADMIT": "1", "NATS_SLC_REBUILD": "1",
		"NATS_SLC_INDEX": "trie", "NATS_SLC_SELRB": "1",
	})
	testCacheDifferential(t)
}

// TestCacheLFUEviction checks that a sweep under frequency-based eviction
// keeps the entries hit since they were stored and evicts the others first.
func TestCacheLFUEviction(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_EVICT": "lfu"})
	s := NewSublistWithCache()
	s.Insert(newSub("c.>"))
	for i := range slCacheMax {
		s.Match("c." + strconv.Itoa(i))
	}
	hot := slCacheSweep / 2
	for i := range hot {
		s.Match("c." + strconv.Itoa(i))
	}
	s.reduceCacheCount(0)
	if n := s.CacheCount(); n != slCacheSweep {
		t.Fatalf("cache count %d after a sweep, want %d", n, slCacheSweep)
	}
	// The sweep halved every count, so none can be above freqMax/2.
	tab := s.lfc.tab.Load()
	for i := range tab.slots {
		if e := tab.slots[i].Load(); e != nil && e != lfTomb && e.freq.Load() > freqMax/2 {
			t.Fatalf("count of %q not halved by the sweep: %d", e.key, e.freq.Load())
		}
	}
	for i := range hot {
		if _, ok := s.lfc.get("c." + strconv.Itoa(i)); !ok {
			t.Fatalf("subject hit since the last sweep was evicted: c.%d", i)
		}
	}

	// When every entry is at the maximum count, a sweep still evicts down to
	// the target, each subject once.
	for i := range slCacheMax {
		for range freqMax {
			s.Match("c." + strconv.Itoa(i))
		}
	}
	s.reduceCacheCount(0)
	if n := s.CacheCount(); n != slCacheSweep {
		t.Fatalf("cache count %d after sweeping hot entries, want %d", n, slCacheSweep)
	}
}

// TestCacheLFUVictimsConcurrent selects victims while lookups keep raising
// hit counts, which must not make any subject a victim twice.
func TestCacheLFUVictimsConcurrent(t *testing.T) {
	setCacheConfig(t, map[string]string{"NATS_SLC_EVICT": "lfu"})
	s := NewSublistWithCache()
	s.Insert(newSub("v.>"))
	subjects := make([]string, slCacheMax)
	for i := range subjects {
		subjects[i] = "v." + strconv.Itoa(i)
		s.Match(subjects[i])
	}
	var done atomic.Bool
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := g; !done.Load(); i++ {
				s.lfc.get(subjects[i%len(subjects)])
			}
		}()
	}
	defer func() {
		done.Store(true)
		wg.Wait()
	}()
	for range 200 {
		s.Lock()
		keys := s.lfc.victims(slCacheMax - slCacheSweep)
		s.Unlock()
		if len(keys) != slCacheMax-slCacheSweep {
			t.Fatalf("%d victims, want %d", len(keys), slCacheMax-slCacheSweep)
		}
		seen := make(map[string]bool, len(keys))
		for _, k := range keys {
			if seen[k] {
				t.Fatalf("subject %q selected twice", k)
			}
			seen[k] = true
		}
	}
}

func TestCacheAdmitFilterWindow(t *testing.T) {
	f := &admitFilter{seed: maphash.MakeSeed()}
	if f.admit("a") || !f.admit("a") {
		t.Fatal("subject not admitted on exactly its second miss")
	}
	// Distinct subjects fill the window, and the last one clears the filter.
	for i := 0; f.n.Load() < admitWindow; i++ {
		f.admit("w." + strconv.Itoa(i))
	}
	if f.admit("a") {
		t.Fatal("filter not cleared after a full window")
	}
}

// BenchmarkCacheAdmission measures parallel Match throughput over a hot set of
// subjects mixed with a given percentage of one-time subjects, as produced by
// request-reply inboxes and JetStream acks.
func BenchmarkCacheAdmission(b *testing.B) {
	const hot, oneTime = 512, uint64(1 << 18)
	hotSubjects := make([]string, hot)
	for i := range hotSubjects {
		hotSubjects[i] = fmt.Sprintf("svc.a%d.b%d", i%16, i)
	}
	oneTimeSubjects := make([]string, oneTime)
	for i := range oneTimeSubjects {
		oneTimeSubjects[i] = fmt.Sprintf("_INBOX.bench.%d", i)
	}

	for _, c := range []cacheConfig{{"stock", nil}, {"admit", map[string]string{"NATS_SLC_ADMIT": "1"}}} {
		for _, pct := range []int{0, 30, 50} {
			b.Run(fmt.Sprintf("config=%s/oneTime=%d%%", c.name, pct), func(b *testing.B) {
				setCacheConfig(b, c.env)
				s := NewSublistWithCache()
				for _, subj := range hotSubjects {
					s.Insert(newSub(subj))
				}
				for i := range 16 {
					s.Insert(newSub(fmt.Sprintf("svc.a%d.*", i)))
				}
				s.Insert(newSub("_INBOX.>"))
				// RunParallel starts GOMAXPROCS goroutines. Each walks its own
				// slice of the one-time subjects, so none repeats within an
				// admission window.
				region := oneTime / uint64(runtime.GOMAXPROCS(0))
				var goroutines atomic.Uint64
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					// Striding n by 37 visits every residue mod 100, giving
					// exactly pct one-time subjects per 100 matches.
					var n, h uint64
					j := (goroutines.Add(1) - 1) * region
					for pb.Next() {
						if n++; int(n*37%100) < pct {
							s.Match(oneTimeSubjects[j%oneTime])
							j++
						} else {
							s.Match(hotSubjects[h%hot])
							h++
						}
					}
				})
			})
		}
	}
}

// BenchmarkCacheRebuild measures a wildcard subscribe and unsubscribe, each a
// full scan of a cache holding slCacheMax entries, after a long run of
// one-time subjects has repeatedly overflowed and swept the cache.
func BenchmarkCacheRebuild(b *testing.B) {
	for _, c := range []cacheConfig{{"stock", nil}, {"rebuild", map[string]string{"NATS_SLC_REBUILD": "1"}}} {
		b.Run("config="+c.name, func(b *testing.B) {
			setCacheConfig(b, c.env)
			s := NewSublistWithCache()
			s.Insert(newSub("svc.>"))
			for i := range 4_000_000 {
				s.Match("svc.once." + strconv.Itoa(i))
			}
			// Let the last sweep finish, then fill to the limit without
			// triggering another.
			checkFor(b, 5*time.Second, time.Millisecond, func() error {
				if atomic.LoadInt32(&s.ccSweep) != 0 {
					return fmt.Errorf("sweep in progress")
				}
				return nil
			})
			for i := 0; s.CacheCount() < slCacheMax; i++ {
				s.Match("svc.hot." + strconv.Itoa(i))
			}

			sub := newSub("none.*")
			for b.Loop() {
				s.Insert(sub)
				s.Remove(sub)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(2*slCacheMax*b.N), "ns/entry")
		})
	}
}

// BenchmarkCacheSweep measures one cycle of refilling the cache from
// slCacheSweep to slCacheMax+1 entries and sweeping it back. With rebuild the
// sweep copies the survivors and the refill grows the right-sized map again;
// in the server that growth happens in Match under the write lock.
func BenchmarkCacheSweep(b *testing.B) {
	keys := make([]string, slCacheMax+1)
	for i := range keys {
		keys[i] = "svc.once." + strconv.Itoa(i)
	}
	for _, c := range []cacheConfig{{"stock", nil}, {"rebuild", map[string]string{"NATS_SLC_REBUILD": "1"}}} {
		b.Run("config="+c.name, func(b *testing.B) {
			setCacheConfig(b, c.env)
			s := NewSublistWithCache()
			for b.Loop() {
				for _, k := range keys {
					s.cache[k] = emptyResult
				}
				s.reduceCacheCount(0)
			}
		})
	}
}

// BenchmarkCacheIndex measures what a cache index saves on wildcard changes
// and what it costs on misses. Sweeps run synchronously so that every
// configuration does the same work.
//
// update subscribes and unsubscribes a wildcard on a full cache that has been
// swept several times. With keys=shared every cached subject has the same
// first token, as with $JS.ACK or _INBOX; with keys=spread first tokens vary;
// with keys=flat every subject is two tokens under one prefix, like inboxes.
// match=none matches no entry; match=some and match=lead match 24 of the
// 1,024, which are invalidated and stored again, lead with a leading *.
// miss stores fresh subjects, sharing a first token or spread over 4,096,
// until the cache overflows and then sweeps it, reporting the cost per stored
// miss including the sweep.
func BenchmarkCacheIndex(b *testing.B) {
	var configs []cacheConfig
	for _, v := range []string{"", "dense", "trie"} {
		name := v
		if v == "" {
			name = "stock"
		}
		configs = append(configs, cacheConfig{name, map[string]string{"NATS_SLC_INDEX": v}})
	}
	configs = append(configs, cacheConfig{"lockfree", map[string]string{"NATS_SLC_LOCKFREE": "1"}})
	fresh := map[string][]string{}
	for i := range 1 << 16 {
		n := strconv.Itoa(i)
		fresh["shared"] = append(fresh["shared"], "svc.once."+n)
		fresh["spread"] = append(fresh["spread"], "d"+strconv.Itoa(i%4096)+".once."+n)
	}
	hot := map[string][]string{}
	for i := range slCacheMax - slCacheSweep {
		a, n := "a"+strconv.Itoa(i%32), "b"+strconv.Itoa(i)
		hot["shared"] = append(hot["shared"], "svc."+a+"."+n)
		hot["spread"] = append(hot["spread"], a+".svc."+n)
		hot["flat"] = append(hot["flat"], "svc."+n)
	}
	cases := []struct{ keys, match, pattern string }{
		{"shared", "none", "none.*"},
		{"shared", "some", "svc.a7.*"},
		{"shared", "lead", "*.a7.*"},
		{"spread", "some", "a7.svc.*"},
		{"flat", "none", "svc.*.none"},
	}

	// Holding ccSweep keeps match from scheduling sweeps of its own.
	// reduceCacheCount releases it, so sweep takes it again.
	newCache := func(b *testing.B, env map[string]string) *Sublist {
		setCacheConfig(b, env)
		s := NewSublistWithCache()
		s.Insert(newSub(">"))
		atomic.StoreInt32(&s.ccSweep, 1)
		return s
	}
	sweep := func(s *Sublist) {
		s.reduceCacheCount(s.modeVersion)
		atomic.StoreInt32(&s.ccSweep, 1)
	}

	for _, tc := range cases {
		for _, c := range configs {
			b.Run("op=update/keys="+tc.keys+"/match="+tc.match+"/config="+c.name, func(b *testing.B) {
				s := newCache(b, c.env)
				for i := range 4 * slCacheMax {
					s.Match(fresh["shared"][i])
					if i%slCacheMax == slCacheMax-1 {
						sweep(s)
					}
				}
				keys := hot[tc.keys]
				for _, subj := range keys {
					s.Match(subj)
				}
				sub := newSub(tc.pattern)
				for b.Loop() {
					s.Insert(sub)
					s.Remove(sub)
					if tc.match != "none" {
						for i := 7; i < len(keys); i += 32 {
							s.Match(keys[i])
						}
					}
				}
			})
		}
	}
	for _, keys := range []string{"shared", "spread"} {
		for _, c := range configs {
			b.Run("op=miss/keys="+keys+"/config="+c.name, func(b *testing.B) {
				s := newCache(b, c.env)
				const batch = slCacheMax + 1 - slCacheSweep
				subjects := fresh[keys]
				i := 0
				for b.Loop() {
					for range batch {
						s.Match(subjects[i%len(subjects)])
						i++
					}
					sweep(s)
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(batch*b.N), "ns/miss")
			})
		}
	}
}

// BenchmarkCacheDisconnect measures connection churn: a client subscribes to
// its inbox and two subjects and disconnects, then the account matches a
// number of its 512 cached subjects. Without selective invalidation every
// disconnect drops the cache, so those lookups miss. With it and an index
// they hit; without an index the inbox wildcard makes it drop the cache. The
// client's subscriptions invalidate no cached entry.
func BenchmarkCacheDisconnect(b *testing.B) {
	configs := []cacheConfig{
		{"stock", nil},
		{"selrb", map[string]string{"NATS_SLC_SELRB": "1"}},
		{"selrb+trie", map[string]string{"NATS_SLC_SELRB": "1", "NATS_SLC_INDEX": "trie"}},
	}
	hot := make([]string, 512)
	for i := range hot {
		hot[i] = "svc.a" + strconv.Itoa(i%32) + ".b" + strconv.Itoa(i)
	}
	for _, lookups := range []int{16, 256} {
		for _, c := range configs {
			b.Run("lookups="+strconv.Itoa(lookups)+"/config="+c.name, func(b *testing.B) {
				setCacheConfig(b, c.env)
				s := NewSublistWithCache()
				for i := range 32 {
					s.Insert(newSub("svc.a" + strconv.Itoa(i) + ".*"))
				}
				for _, subj := range hot {
					s.Match(subj)
				}
				n, h := 0, 0
				for b.Loop() {
					id := strconv.Itoa(n)
					n++
					c := &client{kind: CLIENT}
					subs := []*subscription{
						{client: c, subject: []byte("_INBOX." + id + ".*")},
						{client: c, subject: []byte("svc.c" + id + ".x")},
						{client: c, subject: []byte("svc.c" + id + ".y")},
					}
					for _, sub := range subs {
						s.Insert(sub)
					}
					s.RemoveBatch(subs)
					for range lookups {
						s.Match(hot[h%len(hot)])
						h++
					}
				}
			})
		}
	}
}

// BenchmarkCacheSweepTarget matches subjects drawn from a Zipf distribution
// over 4,096 subjects, more than the cache holds, and reports the hit rate
// for each sweep target. Sweeps run in the background as in the server.
func BenchmarkCacheSweepTarget(b *testing.B) {
	subjects := make([]string, 4096)
	for i := range subjects {
		subjects[i] = "svc.s" + strconv.Itoa(i)
	}
	for _, target := range []string{"256", "512", "768", "896"} {
		b.Run("sweep="+target, func(b *testing.B) {
			setCacheConfig(b, map[string]string{"NATS_SLC_SWEEP": target})
			s := NewSublistWithCache()
			s.Insert(newSub("svc.>"))
			z := rand.NewZipf(rand.New(rand.NewPCG(7260, 4)), 1.1, 1, uint64(len(subjects)-1))
			draws := make([]uint64, 1<<20)
			for i := range draws {
				draws[i] = z.Uint64()
			}
			i := 0
			start := s.snapshotMatchCache().Counters
			for b.Loop() {
				s.Match(subjects[draws[i%len(draws)]])
				i++
			}
			c := s.snapshotMatchCache().Counters
			b.ReportMetric(float64(c.Hits-start.Hits)/float64(c.Lookups-start.Lookups), "hit-rate")
		})
	}
}

// BenchmarkCacheShadow measures parallel lookups of 4,096 subjects with the
// cache off or on, without and with the shadow cache, which matters most
// while the cache is off. Run it with -cpu.
func BenchmarkCacheShadow(b *testing.B) {
	subjects := make([]string, 4096)
	for i := range subjects {
		subjects[i] = "svc.s" + strconv.Itoa(i)
	}
	for _, mode := range []matchCacheMode{matchCacheOff, matchCacheOnScan} {
		for _, shadow := range []string{"", "1"} {
			name := map[matchCacheMode]string{matchCacheOff: "off", matchCacheOnScan: "scan"}[mode]
			if shadow != "" {
				name += "+shadow"
			}
			b.Run("config="+name, func(b *testing.B) {
				setCacheConfig(b, map[string]string{"NATS_SLC_SHADOW": shadow})
				s := NewSublistWithCache()
				s.applyMatchCacheMode(mode)
				s.Insert(newSub("svc.>"))
				var seed atomic.Uint64
				b.RunParallel(func(pb *testing.PB) {
					r := rand.New(rand.NewPCG(seed.Add(1), 0))
					for pb.Next() {
						s.Match(subjects[r.IntN(len(subjects))])
					}
				})
			})
		}
	}
}

// BenchmarkCacheHit measures parallel lookups of 512 cached subjects, which
// all hit. Run it with -cpu to see how the read path scales with cores.
func BenchmarkCacheHit(b *testing.B) {
	subjects := make([]string, 512)
	for i := range subjects {
		subjects[i] = "svc.a" + strconv.Itoa(i%32) + ".b" + strconv.Itoa(i)
	}
	for _, c := range []cacheConfig{{"stock", nil}, {"lockfree", map[string]string{"NATS_SLC_LOCKFREE": "1"}}} {
		b.Run("config="+c.name, func(b *testing.B) {
			setCacheConfig(b, c.env)
			s := NewSublistWithCache()
			for _, subj := range subjects {
				s.Insert(newSub(subj))
				s.Match(subj)
			}
			var next atomic.Uint64
			b.RunParallel(func(pb *testing.PB) {
				i := next.Add(1) * 97
				for pb.Next() {
					s.Match(subjects[i%uint64(len(subjects))])
					i++
				}
			})
		})
	}
}

// BenchmarkCacheEviction compares random and lfu eviction on lookups drawn
// from a Zipf distribution over 4,096 subjects, static or shifting, reporting
// the hit rate. Both use the lock-free mirror, so they differ only in what a
// sweep evicts. The hit rate includes a cold start, so compare runs with a
// fixed -benchtime count.
func BenchmarkCacheEviction(b *testing.B) {
	subjects := make([]string, 4096)
	for i := range subjects {
		subjects[i] = "svc.s" + strconv.Itoa(i)
	}
	draws := make([]uint64, 1<<20)
	z := rand.NewZipf(rand.New(rand.NewPCG(7260, 4)), 1.1, 1, uint64(len(subjects)-1))
	for i := range draws {
		draws[i] = z.Uint64()
	}
	for _, shift := range []bool{false, true} {
		for _, sweep := range []string{"256", "768"} {
			for _, evict := range []string{"random", "lfu"} {
				workload := "static"
				if shift {
					workload = "shifting"
				}
				b.Run("workload="+workload+"/sweep="+sweep+"/evict="+evict, func(b *testing.B) {
					env := map[string]string{"NATS_SLC_LOCKFREE": "1", "NATS_SLC_SWEEP": sweep}
					if evict == "lfu" {
						env["NATS_SLC_EVICT"] = "lfu"
					}
					setCacheConfig(b, env)
					s := NewSublistWithCache()
					s.Insert(newSub("svc.>"))
					i := 0
					start := s.snapshotMatchCache().Counters
					for b.Loop() {
						// A shifting workload moves popularity to other subjects
						// every 65,536 lookups.
						d := draws[i%len(draws)]
						if shift {
							d = (d + uint64(i>>16)*512) % uint64(len(subjects))
						}
						s.Match(subjects[d])
						i++
					}
					c := s.snapshotMatchCache().Counters
					b.ReportMetric(float64(c.Hits-start.Hits)/float64(c.Lookups-start.Lookups), "hit-rate")
				})
			}
		}
	}
}

// BenchmarkCacheModeSwitch measures switching a full cache from scanning to an
// index and back, which builds the index under the sublist write lock.
func BenchmarkCacheModeSwitch(b *testing.B) {
	for _, mode := range []matchCacheMode{matchCacheOnDense, matchCacheOnTrie} {
		name := map[matchCacheMode]string{matchCacheOnDense: "dense", matchCacheOnTrie: "trie"}[mode]
		b.Run("to="+name, func(b *testing.B) {
			setCacheConfig(b, nil)
			s := NewSublistWithCache()
			s.Insert(newSub("svc.>"))
			for i := range slCacheMax {
				s.Match("svc.a" + strconv.Itoa(i%32) + ".b" + strconv.Itoa(i))
			}
			for b.Loop() {
				s.applyMatchCacheMode(mode)
				s.applyMatchCacheMode(matchCacheOnScan)
			}
		})
	}
}
