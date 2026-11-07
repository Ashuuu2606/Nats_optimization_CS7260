package server

import (
	"fmt"
	"hash/maphash"
	"maps"
	"math/rand/v2"
	"reflect"
	"runtime"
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
}

type cacheConfig struct {
	name string
	env  map[string]string
}

// cacheConfigs holds every combination of switch settings. A configuration is
// named by its enabled switches, e.g. "admit+rebuild", or "stock" if none.
var cacheConfigs = func() []cacheConfig {
	configs := []cacheConfig{{env: map[string]string{}}}
	for _, sw := range cacheSwitches {
		label := strings.ToLower(strings.TrimPrefix(sw.env, "NATS_SLC_"))
		var next []cacheConfig
		for _, c := range configs {
			for _, v := range sw.values {
				nc := cacheConfig{name: c.name, env: maps.Clone(c.env)}
				nc.env[sw.env] = v
				if v != "" {
					l := label
					if v != "1" {
						l += "=" + v
					}
					nc.name = strings.TrimPrefix(nc.name+"+"+l, "+")
				}
				next = append(next, nc)
			}
		}
		configs = next
	}
	for i := range configs {
		if configs[i].name == "" {
			configs[i].name = "stock"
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
}

func forEachCacheConfig(t *testing.T, f func(*testing.T)) {
	for _, c := range cacheConfigs {
		t.Run(c.name, func(t *testing.T) {
			setCacheConfig(t, c.env)
			f(t)
		})
	}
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

func TestCacheStats(t *testing.T) {
	setCacheConfig(t, nil)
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

	var live []*subscription
	for op := range ops {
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
			batch := make([]*subscription, min(1+r.IntN(3), len(live)))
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

		case r.IntN(4000) == 0:
			// Batch removes clear the cache too often for it to fill, so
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
	s.RLock()
	defer s.RUnlock()
	if s.cstats.evictions == 0 || s.cstats.wildcardUpdates == 0 {
		t.Fatalf("cache maintenance not exercised: %d evictions, %d wildcard updates",
			s.cstats.evictions, s.cstats.wildcardUpdates)
	}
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
// while a writer changes subscriptions that match them. After each change the
// writer requires every subject to match as on an uncached reference, so a
// result computed before the change and stored after it is detected.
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
	started.Add(readers)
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
	defer func() {
		done.Store(true)
		wg.Wait()
	}()

	started.Wait()
	r := rand.New(rand.NewPCG(7260, 2))
	var live []*subscription
	for op := range changes {
		if len(live) > 0 && r.IntN(2) == 0 {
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
	if n := s.cstats.admitRejects.Load(); n != 1 {
		t.Fatalf("admitRejects = %d, want 1", n)
	}

	// One-time subjects stay out of the cache, except for filter false
	// positives, which average about 0.5% over this many subjects.
	const unique = 4096
	for i := range unique {
		s.Match("inbox." + strconv.Itoa(i))
	}
	s.RLock()
	stored := s.cstats.stores - 1
	s.RUnlock()
	if stored > unique/100 {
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

	s.reduceCacheCount()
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
				s.reduceCacheCount()
			}
		})
	}
}
