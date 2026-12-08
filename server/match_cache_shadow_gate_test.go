package server

import (
	"slices"
	"testing"
	"time"
)

type shadowGateTarget struct {
	fakeMatchCachePolicyTarget
	sampling bool
	enables  int
}

func (f *shadowGateTarget) setMatchCacheShadow(on bool) {
	f.sampling = on
	if on {
		f.enables++
	}
}

func TestMatchCacheShadowGate(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		sampled                uint64
		hits                   uint64
		invalid, idle, version bool
		want                   []string
	}{
		{name: "two vetoes then fallback", sampled: 200, want: []string{"veto", "veto", "fallback probe"}},
		{name: "sparse", sampled: 99, want: []string{"fallback probe"}},
		{name: "positive", sampled: 200, hits: 198, want: []string{"fallback probe"}},
		{name: "invalid", sampled: 200, invalid: true, want: []string{"fallback probe"}},
		{name: "idle", idle: true},
		{name: "version reset", sampled: 200, version: true, want: []string{"fallback probe"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &shadowGateTarget{}
			f.snapshot.Mode = matchCacheOff
			var got []string
			c := &matchCacheController{target: f, shadow: matchCacheShadowGate{target: f,
				log: func(action string, _, _ uint64, _ float64) { got = append(got, action) }}}
			now := time.Unix(100, 0)
			for tick := 0; tick <= 24 && len(f.requests) == 0; tick++ {
				if !tc.idle {
					f.snapshot.Counters.Lookups += 1600
				}
				if f.sampling {
					f.snapshot.Counters.ShadowLookups += tc.sampled
					f.snapshot.Counters.ShadowHits += tc.hits
					if tc.invalid {
						f.snapshot.Counters.ShadowHits += tc.sampled + 1
					}
				}
				if tc.version && (tick == 5 || tick == 10) {
					if !f.sampling {
						t.Fatal("expected active sampler before version change")
					}
					f.snapshot.ModeVersion++
				}
				if tc.version && tick >= 13 {
					f.snapshot.Counters.ShadowHits = f.snapshot.Counters.ShadowLookups
				}
				if err := c.tick(now.Add(time.Duration(tick) * time.Second)); err != nil {
					t.Fatal(err)
				}
				if tc.version && (tick == 5 || tick == 10) && f.sampling {
					t.Fatal("version change left sampler enabled")
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("actions %v want %v", got, tc.want)
			}
			if f.sampling || (tc.idle && f.enables != 0) {
				t.Fatal("unexpected active or idle sampler")
			}
			if !tc.idle && !slices.Equal(f.requests, []matchCacheMode{matchCacheOnScan}) {
				t.Fatal(f.requests)
			}
		})
	}
}

// A negative cold sample must not veto, and an empty measured window must
// invalidate that cold evidence instead of reusing it at the decision edge.
func TestMatchCacheShadowGateColdAndZeroLookups(t *testing.T) {
	start := time.Unix(100, 0)
	cold := matchCacheCounters{Lookups: 1600, ShadowLookups: 200}
	for _, tc := range []struct {
		name string
		next matchCacheCounters
	}{
		{"empty", cold},
		{"reuse after cold start", matchCacheCounters{Lookups: 3200, ShadowLookups: 400, ShadowHits: 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &shadowGateTarget{}
			g := &matchCacheShadowGate{target: f}
			probe := start.Add(2 * time.Second)
			g.observe(start, probe, true, matchCacheCounters{}, cold)
			g.observe(start.Add(time.Second), probe, true, matchCacheCounters{}, cold)
			if !g.measured.IsZero() {
				t.Fatal("the warm-up window became eligible evidence")
			}
			g.observe(probe, probe, tc.next.Lookups > cold.Lookups, cold, tc.next)
			if g.veto(probe, 0, matchCacheLowReuse) || f.sampling {
				t.Fatal("cold/empty evidence vetoed or left the sampler running")
			}
		})
	}
}

func TestMatchCacheShadowGateNextTickJitter(t *testing.T) {
	for _, tc := range []struct {
		name      string
		extraTick bool
		want      bool
	}{
		{"next tick just over one second", false, true},
		{"second tick expires the observation", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &shadowGateTarget{}
			g := &matchCacheShadowGate{target: f}
			start := time.Unix(100, 0)
			deadline := start.Add(2*time.Second + 100*time.Microsecond)
			before := matchCacheCounters{}
			cold := matchCacheCounters{Lookups: 1600, ShadowLookups: 200}
			measured := matchCacheCounters{Lookups: 3200, ShadowLookups: 400}
			g.observe(start, deadline, true, before, before)
			g.observe(start.Add(time.Second), deadline, true, before, cold)
			g.observe(start.Add(2*time.Second), deadline, true, cold, measured)
			if tc.extraTick {
				g.observe(deadline.Add(time.Second/2), deadline, true, measured, measured)
			}
			now := deadline.Add(time.Second)
			g.observe(now, deadline, true, measured, measured)
			if got := g.veto(now, 0, matchCacheLowReuse); got != tc.want {
				t.Fatalf("veto=%v, want %v", got, tc.want)
			}
		})
	}
}

func TestMatchCacheShadowGateContinuous(t *testing.T) {
	f := &shadowGateTarget{}
	f.snapshot.Mode = matchCacheOff
	c := &matchCacheController{target: f, shadow: matchCacheShadowGate{target: f, continuous: true}}
	now := time.Unix(100, 0)
	tick := func(sampled, hits uint64) {
		t.Helper()
		f.snapshot.Counters.Lookups += 1600
		if f.sampling {
			f.snapshot.Counters.ShadowLookups += sampled
			f.snapshot.Counters.ShadowHits += hits
		}
		if err := c.tick(now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Second)
	}
	tick(0, 0) // Off; the probe is due in 5 s.
	tick(200, 0)
	if !f.sampling {
		t.Fatal("continuous sampler not started while off")
	}
	tick(200, 0) // Warm-up.
	tick(200, 0) // No reuse: stays off, sampler keeps running.
	if len(f.requests) != 0 || !f.sampling {
		t.Fatalf("requests %v, sampling %v", f.requests, f.sampling)
	}
	tick(200, 199) // Reuse returns before the scheduled probe.
	if !slices.Equal(f.requests, []matchCacheMode{matchCacheOnScan}) {
		t.Fatalf("requested %v, want an early probe", f.requests)
	}
	if f.sampling {
		t.Fatal("sampler left running after the probe")
	}
}
