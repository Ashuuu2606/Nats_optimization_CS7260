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

func TestMatchCacheShadowGateTickDrift(t *testing.T) {
	f := &shadowGateTarget{}
	now := time.Unix(100, 0)
	for _, tc := range []struct {
		age  time.Duration
		want bool
	}{
		{age: 1003 * time.Millisecond, want: true},
		{age: 2 * time.Second, want: false},
	} {
		g := matchCacheShadowGate{target: f, measured: now.Add(-tc.age), samples: 200}
		if got := g.veto(now, 1, matchCacheLowReuse); got != tc.want {
			t.Errorf("measurement %v old: veto %v, want %v", tc.age, got, tc.want)
		}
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
