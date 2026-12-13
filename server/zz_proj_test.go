// CS7260 feasibility harness for sublist cache maintenance.
// Run: PROJ=1 go test -run TestProj -v ./server/
package server

import (
	"fmt"
	"sort"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func projSkip(t *testing.T) {
	if os.Getenv("PROJ") == "" {
		t.Skip("set PROJ=1")
	}
}

// Subject namespace: app.region.dev.metric (4 tokens).
const (
	pApps    = 20
	pRegions = 10
	pDevs    = 500
	pMetrics = 8
)

func pSubj(r *rand.Rand) string {
	return fmt.Sprintf("app%d.r%d.d%d.m%d", r.Intn(pApps), r.Intn(pRegions), r.Intn(pDevs), r.Intn(pMetrics))
}

// Build a sublist with nLit literal subs and nWC wildcard subs.
func pBuild(cache bool, nLit, nWC int, r *rand.Rand) *Sublist {
	s := NewSublist(cache)
	for i := 0; i < nLit; i++ {
		s.Insert(newSub(pSubj(r)))
	}
	for i := 0; i < nWC; i++ {
		s.Insert(newSub(pWild(r, 0)))
	}
	return s
}

// selective wildcard: app.r.dev.* or app.r.*.metric ; broad: app.>  or *.*.*.mX
func pWild(r *rand.Rand, broad int) string {
	if broad == 1 {
		return fmt.Sprintf("app%d.>", r.Intn(pApps))
	}
	if broad == 2 {
		return fmt.Sprintf("*.*.*.m%d", r.Intn(pMetrics))
	}
	if r.Intn(2) == 0 {
		return fmt.Sprintf("app%d.r%d.d%d.*", r.Intn(pApps), r.Intn(pRegions), r.Intn(pDevs))
	}
	return fmt.Sprintf("app%d.r%d.*.m%d", r.Intn(pApps), r.Intn(pRegions), r.Intn(pMetrics))
}

// Experiment 1: cost of one wildcard Insert+Remove vs cache occupancy.
func TestProjE1WildcardUpdateCost(t *testing.T) {
	projSkip(t)
	r := rand.New(rand.NewSource(1))
	fmt.Printf("E1: wildcard insert+remove pair cost (ns), 10k literal + 1k wc subs\n")
	fmt.Printf("%-8s %-10s %12s %12s %12s\n", "cacheC", "pattern", "cache-on", "cache-off", "matchesPerOp")
	for _, broad := range []int{0, 1, 2} {
		for _, C := range []int{0, 64, 256, 512, 1024} {
			var res [2]float64
			var hits float64
			for k, cache := range []bool{true, false} {
				s := pBuild(cache, 10000, 1000, rand.New(rand.NewSource(2)))
				const iters = 20000
				subs := make([]*subscription, iters)
				for i := range subs {
					subs[i] = newSub(pWild(r, broad))
				}
				var tot time.Duration
				var h int
				for i := 0; i < iters; i++ {
					// refill cache to C entries
					if cache {
						for len(s.cache) < C {
							s.Match(pSubj(r))
						}
						for len(s.cache) > C {
							for key := range s.cache {
								delete(s.cache, key)
								break
							}
						}
						for key := range s.cache {
							if matchLiteral(key, string(subs[i].subject)) {
								h++
							}
						}
					}
					st := time.Now()
					s.Insert(subs[i])
					s.Remove(subs[i])
					tot += time.Since(st)
				}
				res[k] = float64(tot.Nanoseconds()) / iters
				if cache {
					hits = float64(h) / iters
				}
			}
			name := []string{"selective", "app.>", "*.*.*.m"}[broad]
			fmt.Printf("%-8d %-10s %12.0f %12.0f %12.1f\n", C, name, res[0], res[1], hits)
		}
	}
}

// Experiment 2: mixed workload. Publishes drawn from a pool of P subjects
// (Zipf skew), with a wildcard churn event (insert new + remove old) every
// K publishes. Reports ns per publish (amortized), cache on vs off, hit rate.
func TestProjE2Mixed(t *testing.T) {
	projSkip(t)
	fmt.Printf("E2: mixed workload, 10k literal + 1k wc subs, ns/publish amortized\n")
	fmt.Printf("%-8s %-8s %-6s %10s %10s %8s %8s %10s\n", "pool", "churnK", "skew", "on", "off", "off/on", "hit%", "maint%")
	pools := []int{100, 1000, 10000, 1 << 30}
	churns := []int{0, 10000, 1000, 100, 10}
	for _, P := range pools {
		for _, K := range churns {
			for _, zipf := range []bool{true} {
				var ns [2]float64
				var hit, maint float64
				for k, cache := range []bool{true, false} {
					r := rand.New(rand.NewSource(7))
					s := pBuild(cache, 10000, 1000, rand.New(rand.NewSource(2)))
					pool := make([]string, 0)
					if P < 1<<30 {
						for i := 0; i < P; i++ {
							pool = append(pool, pSubj(r))
						}
					}
					z := rand.NewZipf(r, 1.1, 1, uint64(max(P, 2)-1))
					const N = 400000
					live := make([]*subscription, 0, 64)
					for i := 0; i < 32; i++ {
						sb := newSub(pWild(r, 0))
						s.Insert(sb)
						live = append(live, sb)
					}
					subjects := make([]string, N)
					for i := range subjects {
						if P >= 1<<30 {
							subjects[i] = pSubj(r)
						} else if zipf {
							subjects[i] = pool[z.Uint64()]
						} else {
							subjects[i] = pool[r.Intn(P)]
						}
					}
					churnSubs := make([]*subscription, N/max(K, 1)+2)
					for i := range churnSubs {
						churnSubs[i] = newSub(pWild(r, 0))
					}
					atomic.StoreUint64(&s.matches, 0)
					atomic.StoreUint64(&s.cacheHits, 0)
					runtime.GC()
					var mt time.Duration
					ci := 0
					st := time.Now()
					for i := 0; i < N; i++ {
						s.Match(subjects[i])
						if K > 0 && i%K == K-1 {
							m0 := time.Now()
							s.Insert(churnSubs[ci])
							old := live[ci%len(live)]
							s.Remove(old)
							live[ci%len(live)] = churnSubs[ci]
							ci++
							mt += time.Since(m0)
						}
					}
					el := time.Since(st)
					ns[k] = float64(el.Nanoseconds()) / N
					if cache {
						hit = 100 * float64(atomic.LoadUint64(&s.cacheHits)) / float64(atomic.LoadUint64(&s.matches))
						maint = 100 * float64(mt) / float64(el)
					}
				}
				pn := fmt.Sprint(P)
				if P >= 1<<30 {
					pn = "unique"
				}
				fmt.Printf("%-8s %-8d %-6v %10.0f %10.0f %8.2f %8.1f %10.1f\n", pn, K, zipf, ns[0], ns[1], ns[1]/ns[0], hit, maint)
			}
		}
	}
}

// Experiment 3: long-running unique-subject stream. Does per-match cost or
// sweep cost drift over time (map tombstones / no shrink)?
func TestProjE3Drift(t *testing.T) {
	projSkip(t)
	s := pBuild(true, 10000, 1000, rand.New(rand.NewSource(2)))
	r := rand.New(rand.NewSource(3))
	const chunk = 1000000
	fmt.Printf("E3: unique subjects stream, cache on. per-chunk ns/match and heap\n")
	for c := 0; c < 10; c++ {
		subs := make([]string, chunk)
		for i := range subs {
			subs[i] = fmt.Sprintf("u%d.r%d.d%d.m%d", r.Intn(1<<20), r.Intn(10), c*chunk+i, r.Intn(8))
		}
		st := time.Now()
		for i := range subs {
			s.Match(subs[i])
		}
		el := time.Since(st)
		// time a hit lookup and iterate cost
		s.Lock()
		it := time.Now()
		n := 0
		for range s.cache {
			n++
		}
		itT := time.Since(it)
		s.Unlock()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		fmt.Printf("chunk %2d: %6.0f ns/match  cache=%4d  range-cache=%8v  heap=%6.1fMB  numGoroutine=%d\n",
			c, float64(el.Nanoseconds())/chunk, n, itT, float64(ms.HeapAlloc)/1e6, runtime.NumGoroutine())
	}
}

// Experiment 4: parallel publishers + a churner. Throughput of matches.
func TestProjE4Parallel(t *testing.T) {
	projSkip(t)
	fmt.Printf("E4: %d procs, 2 publisher goroutines + 1 churner (wildcard sub every D)\n", runtime.GOMAXPROCS(0))
	fmt.Printf("%-8s %-10s %12s %12s\n", "pool", "churnGap", "on Mops/s", "off Mops/s")
	for _, P := range []int{1000, 1 << 30} {
		for _, gap := range []time.Duration{0, 100 * time.Microsecond, 10 * time.Microsecond, time.Microsecond} {
			var mops [2]float64
			for k, cache := range []bool{true, false} {
				s := pBuild(cache, 10000, 1000, rand.New(rand.NewSource(2)))
				r0 := rand.New(rand.NewSource(5))
				pool := make([]string, P%(1<<30))
				for i := range pool {
					pool[i] = pSubj(r0)
				}
				var stop atomic.Bool
				var total atomic.Uint64
				var wg sync.WaitGroup
				for g := 0; g < 2; g++ {
					wg.Add(1)
					go func(g int) {
						defer wg.Done()
						r := rand.New(rand.NewSource(int64(g + 10)))
						subs := make([]string, 1<<16)
						for i := range subs {
							if len(pool) > 0 {
								subs[i] = pool[r.Intn(len(pool))]
							} else {
								subs[i] = pSubj(r)
							}
						}
						n := uint64(0)
						for !stop.Load() {
							s.Match(subs[n&(1<<16-1)])
							n++
						}
						total.Add(n)
					}(g)
				}
				if gap > 0 {
					wg.Add(1)
					go func() {
						defer wg.Done()
						r := rand.New(rand.NewSource(99))
						for !stop.Load() {
							sb := newSub(pWild(r, 0))
							s.Insert(sb)
							s.Remove(sb)
							t0 := time.Now()
							for time.Since(t0) < gap {
							}
						}
					}()
				}
				time.Sleep(1500 * time.Millisecond)
				stop.Store(true)
				wg.Wait()
				mops[k] = float64(total.Load()) / 1.5 / 1e6
			}
			pn := fmt.Sprint(P)
			if P >= 1<<30 {
				pn = "unique"
			}
			fmt.Printf("%-8s %-10v %12.2f %12.2f\n", pn, gap, mops[0], mops[1])
		}
	}
}

// Experiment 5: is the cache map bloated? Compare range/scan cost of the live
// cache map against a freshly built map holding the same keys.
func TestProjE5MapBloat(t *testing.T) {
	projSkip(t)
	for _, workload := range []string{"unique", "pool1000+churn"} {
		s := pBuild(true, 10000, 1000, rand.New(rand.NewSource(2)))
		r := rand.New(rand.NewSource(3))
		pool := make([]string, 1000)
		for i := range pool {
			pool[i] = pSubj(r)
		}
		for i := 0; i < 3000000; i++ {
			if workload == "unique" {
				s.Match(fmt.Sprintf("u%d.r%d.d%d.m%d", i, r.Intn(10), r.Intn(500), r.Intn(8)))
			} else {
				s.Match(pool[r.Intn(1000)])
				if i%100 == 0 {
					sb := newSub(pWild(r, 0))
					s.Insert(sb)
					s.Remove(sb)
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
		s.Lock()
		fresh := make(map[string]*SublistResult, len(s.cache))
		for k, v := range s.cache {
			fresh[k] = v
		}
		pat := "app3.r2.*.m1"
		timeScan := func(m map[string]*SublistResult) time.Duration {
			best := time.Hour
			for rep := 0; rep < 20; rep++ {
				st := time.Now()
				c := 0
				for k := range m {
					if matchLiteral(k, pat) {
						c++
					}
				}
				if d := time.Since(st); d < best {
					best = d
				}
			}
			return best
		}
		live, fr := timeScan(s.cache), timeScan(fresh)
		n := len(s.cache)
		s.Unlock()
		fmt.Printf("E5 %-15s entries=%4d  scan live map=%9v (%5.1f ns/entry)  scan fresh map=%9v (%5.1f ns/entry)  ratio=%.1fx\n",
			workload, n, live, float64(live.Nanoseconds())/float64(n), fr, float64(fr.Nanoseconds())/float64(n), float64(live)/float64(fr))
	}
}

func projResKey(r *SublistResult) map[*subscription]int {
	m := map[*subscription]int{}
	for _, s := range r.psubs {
		m[s]++
	}
	for _, q := range r.qsubs {
		for _, s := range q {
			m[s]++
		}
	}
	return m
}

// Differential test: cached sublist (current slcMode) vs uncached reference.
func TestProjDifferential(t *testing.T) {
	for _, mode := range []string{"stock", "index", "flush", "hybrid", "part", "adaptive", "v2"} {
		old := slcMode
		slcMode = mode
		r := rand.New(rand.NewSource(42))
		s := NewSublistWithCache()
		ref := NewSublistNoCache()
		var live []*subscription
		tok := func(n int) string { return fmt.Sprintf("t%d", r.Intn(n)) }
		lit := func() string {
			d := 1 + r.Intn(4)
			x := tok(4)
			for i := 1; i < d; i++ {
				x += "." + tok(4)
			}
			return x
		}
		pat := func() string {
			d := 1 + r.Intn(4)
			parts := make([]string, d)
			for i := range parts {
				switch r.Intn(5) {
				case 0:
					parts[i] = "*"
				default:
					parts[i] = tok(4)
				}
			}
			if r.Intn(4) == 0 {
				parts[d-1] = ">"
			}
			x := parts[0]
			for _, p := range parts[1:] {
				x += "." + p
			}
			return x
		}
		checks := 0
		for op := 0; op < 300000; op++ {
			switch k := r.Intn(10); {
			case k < 2:
				var sb *subscription
				if r.Intn(2) == 0 {
					sb = newSub(lit())
				} else {
					sb = newSub(pat())
				}
				if r.Intn(5) == 0 {
					sb.queue = []byte(fmt.Sprintf("q%d", r.Intn(2)))
				}
				s.Insert(sb)
				ref.Insert(sb)
				live = append(live, sb)
			case k < 4 && len(live) > 0:
				i := r.Intn(len(live))
				sb := live[i]
				live[i] = live[len(live)-1]
				live = live[:len(live)-1]
				if r.Intn(20) == 0 {
					s.RemoveBatch([]*subscription{sb})
				} else {
					s.Remove(sb)
				}
				ref.Remove(sb)
			default:
				subj := lit()
				if r.Intn(50) == 0 {
					subj = fmt.Sprintf("u%d.x", op) // force sweeps
				}
				a, b := projResKey(s.Match(subj)), projResKey(ref.Match(subj))
				if len(a) != len(b) {
					t.Fatalf("mode %s op %d subj %s: got %d subs want %d", mode, op, subj, len(a), len(b))
				}
				for k, v := range b {
					if a[k] != v {
						t.Fatalf("mode %s op %d subj %s: mismatch", mode, op, subj)
					}
				}
				checks++
			}
		}
		if s.cidx != nil {
			s.Lock()
			if s.cidx.size() != len(s.cache) {
				t.Fatalf("index size %d != cache size %d", s.cidx.size(), len(s.cache))
			}
			s.Unlock()
		}
		tr := uint64(0)
		if s.ad != nil {
			tr = s.ad.transitions
		}
		t.Logf("mode %s: %d match checks ok, live subs %d, adaptive transitions %d", mode, checks, len(live), tr)
		slcMode = old
	}
}

// Concurrent adaptive test: publishers match stable subjects while a churner
// adds/removes wildcard subs in a disjoint namespace and the policy flips
// states often (small epoch). Stable results must never change.
func TestProjAdaptiveConcurrent(t *testing.T) {
	for _, md := range []string{"adaptive", "v2"} {
		t.Run(md, func(t *testing.T) { projAdaptiveConcurrent(t, md) })
	}
}

func projAdaptiveConcurrent(t *testing.T, md string) {
	old, oldE := slcMode, adEpoch
	slcMode, adEpoch = md, 256
	defer func() { slcMode, adEpoch = old, oldE }()
	s := NewSublistWithCache()
	want := map[string]int{}
	for i := 0; i < 50; i++ {
		subj := fmt.Sprintf("st.a%d.b%d", i%5, i)
		s.Insert(newSub(subj))
		want[subj]++
	}
	for i := 0; i < 5; i++ {
		s.Insert(newSub(fmt.Sprintf("st.a%d.*", i)))
	}
	var stop atomic.Bool
	var wg sync.WaitGroup
	var bad atomic.Int64
	for g := 0; g < 3; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(int64(g)))
			for !stop.Load() {
				var subj string
				if r.Intn(3) == 0 {
					subj = fmt.Sprintf("uniq.%d.%d", g, r.Int63()) // drives hit rate down
				} else {
					i := r.Intn(50)
					subj = fmt.Sprintf("st.a%d.b%d", i%5, i)
					res := s.Match(subj)
					if len(res.psubs) != want[subj]+1 {
						bad.Add(1)
					}
				}
				s.Match(subj)
			}
		}(g)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		r := rand.New(rand.NewSource(9))
		for !stop.Load() {
			sb := newSub(fmt.Sprintf("ch.x%d.*", r.Intn(100)))
			s.Insert(sb)
			s.Remove(sb)
		}
	}()
	time.Sleep(3 * time.Second)
	stop.Store(true)
	wg.Wait()
	t.Logf("matches %d, transitions %d, final state %d, bad %d", s.matches, s.ad.transitions, s.ad.state, bad.Load())
	if bad.Load() != 0 {
		t.Fatalf("%d stale or wrong results", bad.Load())
	}
}

// Experiment 6: hot pool + a fraction of one-time subjects (reply inboxes,
// JetStream acks). 2 goroutines publish, no subscription churn. Subjects are
// pre-generated, every one-time subject is distinct, 3 reps, median reported.
func TestProjE6Mixed(t *testing.T) {
	projSkip(t)
	const per = 1 << 21
	fmt.Printf("E6 mode=%q admit=%v: hot pool 1000 (zipf) + one-time fraction, 2 goroutines, median of 3\n", slcMode, slcAdmit)
	r0 := rand.New(rand.NewSource(5))
	pool := make([]string, 1000)
	for i := range pool {
		pool[i] = pSubj(r0)
	}
	for _, cache := range []bool{true, false} {
		for _, u := range []float64{0, 0.1, 0.3, 0.5, 0.8} {
			streams := make([][]string, 2)
			for g := range streams {
				r := rand.New(rand.NewSource(int64(g + 10)))
				z := rand.NewZipf(r, 1.1, 1, 999)
				st := make([]string, per)
				for i := range st {
					if r.Float64() < u {
						st[i] = fmt.Sprintf("_INBOX.g%d.%d", g, i)
					} else {
						st[i] = pool[z.Uint64()]
					}
				}
				streams[g] = st
			}
			var res []float64
			var hr float64
			for rep := 0; rep < 3; rep++ {
				s := pBuild(cache, 10000, 1000, rand.New(rand.NewSource(2)))
				var wg sync.WaitGroup
				var total atomic.Uint64
				var stop atomic.Bool
				t0 := time.Now()
				for g := 0; g < 2; g++ {
					wg.Add(1)
					go func(g int) {
						defer wg.Done()
						st := streams[g]
						n := 0
						for n < len(st) && !stop.Load() {
							s.Match(st[n])
							n++
						}
						stop.Store(true)
						total.Add(uint64(n))
					}(g)
				}
				wg.Wait()
				res = append(res, float64(total.Load())/time.Since(t0).Seconds()/1e6)
				if m := atomic.LoadUint64(&s.matches); m > 0 {
					hr = 100 * float64(atomic.LoadUint64(&s.cacheHits)) / float64(m)
				}
			}
			sort.Float64s(res)
			fmt.Printf("  cache=%-5v onetime=%.1f  %6.2f Mops/s (min %.2f max %.2f)  hit=%5.1f%%\n", cache, u, res[1], res[0], res[2], hr)
		}
		if !cache {
			break
		}
	}
}

// Experiment 7: raw scan cost, map iteration vs dense slice, 1024 keys.
func TestProjE7DenseScan(t *testing.T) {
	projSkip(t)
	r := rand.New(rand.NewSource(1))
	m := map[string]*SublistResult{}
	for len(m) < 1024 {
		m[pSubj(r)] = emptyResult
	}
	keys := make([]string, 0, 1024)
	for k := range m {
		keys = append(keys, k)
	}
	pat := "app3.r2.*.m1"
	const reps = 20000
	st := time.Now()
	c := 0
	for i := 0; i < reps; i++ {
		for k := range m {
			if matchLiteral(k, pat) {
				c++
			}
		}
	}
	mt := time.Since(st)
	st = time.Now()
	for i := 0; i < reps; i++ {
		for _, k := range keys {
			if matchLiteral(k, pat) {
				c++
			}
		}
	}
	dt := time.Since(st)
	fmt.Printf("E7 scan 1024 keys: map %.1f ns/entry, dense slice %.1f ns/entry (%d)\n",
		float64(mt.Nanoseconds())/reps/1024, float64(dt.Nanoseconds())/reps/1024, c)
}

func TestProjV2Calib(t *testing.T) {
	projSkip(t)
	v2Calibrate()
	fmt.Printf("V2 calibration: cScan=%.1f ns/entry  cIdx=%.1f ns/insert-or-delete  cIdxQ=%.1f ns/indexed wildcard query\n", cScan, cIdx, cIdxQ)
}
