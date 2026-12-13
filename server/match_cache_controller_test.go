package server

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

type fakeMatchCachePolicyTarget struct {
	snapshot matchCacheSnapshot
	requests []matchCacheMode
	reject   error
}

func (f *fakeMatchCachePolicyTarget) snapshotMatchCache() matchCacheSnapshot {
	return f.snapshot
}

func (f *fakeMatchCachePolicyTarget) applyMatchCacheMode(next matchCacheMode) error {
	f.requests = append(f.requests, next)
	if err := f.reject; err != nil {
		f.reject = nil
		return err
	}
	f.snapshot.Mode = next
	f.snapshot.ModeVersion++
	return nil
}

func TestMatchCacheControllerRecoversFromOff(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{
		snapshot: matchCacheSnapshot{
			Mode: matchCacheOnScan,
			Counters: matchCacheCounters{
				Lookups: 10000,
				Hits:    9000,
			},
		},
	}
	controller := matchCacheController{target: target}
	now := time.Unix(0, 0)
	tick := func(advance time.Duration, lookups, hits uint64, wantErr error, wantRequests ...matchCacheMode) {
		t.Helper()
		now = now.Add(advance)
		target.snapshot.Counters.Lookups += lookups
		target.snapshot.Counters.Hits += hits
		if err := controller.tick(now); !errors.Is(err, wantErr) {
			t.Fatalf("tick at %v returned %v, want %v", now, err, wantErr)
		}
		if !slices.Equal(target.requests, wantRequests) {
			t.Fatalf("tick at %v requested %v, want %v", now, target.requests, wantRequests)
		}
	}

	tick(0, 0, 0, nil)
	tick(time.Second, 1000, 0, nil)
	rejected := errors.New("switch rejected")
	target.reject = rejected
	tick(time.Second, 1000, 0, rejected, matchCacheOff)
	if target.snapshot.Mode != matchCacheOnScan || target.snapshot.ModeVersion != 0 {
		t.Fatal("rejected switch changed the observed mode")
	}
	tick(time.Second, 1000, 0, nil, matchCacheOff, matchCacheOff)
	tick(time.Second, 1000, 0, nil, matchCacheOff, matchCacheOff)
	tick(matchCacheOffDelay-time.Second, 1000, 0, nil, matchCacheOff, matchCacheOff)
	tick(time.Second, 1000, 0, nil, matchCacheOff, matchCacheOff, matchCacheOnScan)
	wantRequests := []matchCacheMode{matchCacheOff, matchCacheOff, matchCacheOnScan}
	tick(time.Second, 1000, 0, nil, wantRequests...) // Spans the mode change.
	tick(time.Second, 1000, 0, nil, wantRequests...) // Probe warm-up.
	tick(time.Second, 1000, 500, nil, wantRequests...)
	tick(time.Second, 1000, 500, nil, wantRequests...)
	// Intermediate reuse is enough to stay on once the probe succeeds.
	tick(time.Second, 1000, 100, nil, wantRequests...)
	tick(time.Second, 1000, 100, nil, wantRequests...)
	if target.snapshot.Mode != matchCacheOnScan || target.snapshot.ModeVersion != 2 {
		t.Fatalf("expected OnScan after recovery, got %+v", target.snapshot)
	}
}

func TestMatchCacheControllerIdleOff(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{}
	target.snapshot.Counters.Lookups = 1000 // Past traffic is not evidence.
	logged := 0
	controller := matchCacheController{
		target: target,
		onSwitch: func(_, _ matchCacheMode, _ string, _ uint64) {
			logged++
		},
	}
	now := time.Unix(0, 0)
	for i := range 36 {
		if err := controller.tick(now.Add(time.Duration(i) * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if len(target.requests) != 0 || logged != 0 {
		t.Fatalf("idle account requested %v and logged %d switches", target.requests, logged)
	}
	target.snapshot.Counters.Lookups++
	if err := controller.tick(now.Add(36 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(target.requests, []matchCacheMode{matchCacheOnScan}) || logged != 1 {
		t.Fatalf("resumed traffic requested %v and logged %d switches", target.requests, logged)
	}
}

func TestMatchCacheControllerProbeDeadline(t *testing.T) {
	for _, test := range []struct {
		name    string
		lookups uint64
		hits    [3]uint64
		late    time.Duration
	}{
		{name: "idle"},
		{name: "poor reuse", lookups: 1000, hits: [3]uint64{10, 10, 10}},
		{name: "one noisy interval", lookups: 1000, hits: [3]uint64{500, 10, 10}},
		{name: "evidence arrives late", lookups: 1000, hits: [3]uint64{10, 500, 500}, late: time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := &fakeMatchCachePolicyTarget{}
			controller := matchCacheController{target: target}
			start := time.Unix(0, 0)
			probeStart := start.Add(matchCacheOffDelay)
			tick := func(now time.Time, lookups, hits uint64, want ...matchCacheMode) {
				t.Helper()
				target.snapshot.Counters.Lookups += lookups
				target.snapshot.Counters.Hits += hits
				if err := controller.tick(now); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(target.requests, want) {
					t.Fatalf("at %v requested %v, want %v", now.Sub(start), target.requests, want)
				}
			}

			tick(start, 0, 0)
			tick(probeStart, 1, 0, matchCacheOnScan)
			tick(probeStart.Add(time.Second), 1000, 900, matchCacheOnScan)   // Crosses the switch.
			tick(probeStart.Add(2*time.Second), 1000, 900, matchCacheOnScan) // Warm-up.
			tick(probeStart.Add(3*time.Second), test.lookups, test.hits[0], matchCacheOnScan)
			tick(probeStart.Add(4*time.Second), test.lookups, test.hits[1], matchCacheOnScan)
			tick(probeStart.Add(matchCacheProbeLimit+test.late), test.lookups, test.hits[2], matchCacheOnScan, matchCacheOff)
		})
	}
}

func TestMatchCacheControllerModeVersionResetsEvidence(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{snapshot: matchCacheSnapshot{Mode: matchCacheOnScan}}
	controller := matchCacheController{target: target}
	now := time.Unix(0, 0)
	tick := func(want ...matchCacheMode) {
		t.Helper()
		now = now.Add(time.Second)
		target.snapshot.Counters.Lookups += 1000
		if err := controller.tick(now); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(target.requests, want) {
			t.Fatalf("requested %v, want %v", target.requests, want)
		}
	}

	tick()
	tick() // First low-reuse interval.
	// An external round trip through Off leaves the same mode and a new version.
	target.snapshot.ModeVersion += 2
	tick()
	tick()
	tick(matchCacheOff)
}

func TestMatchCacheControllerAccountMatcher(t *testing.T) {
	setCacheConfig(t, nil)
	t.Setenv("NATS_SLC_POLICY", "")
	s := RunServer(DefaultOptions())
	defer s.Shutdown()
	sl := s.GlobalAccount().sl
	if snap := sl.snapshotMatchCache(); snap.Mode != matchCacheOnScan {
		t.Fatalf("fixed OnScan startup: %+v", snap)
	}

	nc, err := nats.Connect(s.ClientURL())
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	sub, err := nc.SubscribeSync("policy.*")
	if err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	deliver := func(subject string) {
		t.Helper()
		if err := nc.Publish(subject, nil); err != nil {
			t.Fatal(err)
		}
		msg, err := sub.NextMsg(time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if msg.Subject != subject {
			t.Fatalf("delivered %q, want %q", msg.Subject, subject)
		}
	}
	deliver("policy.repeated")

	now := time.Unix(0, 0)
	previous := make(map[*Sublist]*matchCacheController)
	active := make(map[*Sublist]*matchCacheController)
	tick := func(advance time.Duration) {
		now = now.Add(advance)
		s.sampleMatchCachePolicy(now, previous, active, false, false, false, 0, 0)
		previous, active = active, previous
		clear(active)
	}

	tick(0)
	for window := range matchCacheLowWindows {
		for i := range matchCacheMinLookups {
			sl.Match(fmt.Sprintf("unique.%d.%d", window, i))
		}
		tick(matchCacheInterval)
	}
	if snap := sl.snapshotMatchCache(); snap.Mode != matchCacheOff || snap.Entries != 0 || snap.ModeVersion != 1 {
		t.Fatalf("adaptive Off: %+v", snap)
	}
	deliver("policy.repeated")
	deliver("policy.firstSeenWhileOff")
	tick(matchCacheInterval) // Observe Off.
	sl.Match("traffic.while.off")
	tick(matchCacheOffDelay)
	tick(matchCacheInterval) // Observe OnScan.
	sl.Match("reused")
	tick(matchCacheInterval) // Warm up.
	for range matchCacheGoodWindows {
		for range matchCacheMinLookups {
			sl.Match("reused")
		}
		tick(matchCacheInterval)
	}
	if snap := sl.snapshotMatchCache(); snap.Mode != matchCacheOnScan || snap.ModeVersion != 2 {
		t.Fatalf("adaptive recovery: %+v", snap)
	}
	deliver("policy.repeated")
	deliver("policy.firstSeenAfterRecovery")
}

func TestMatchCacheControllerAccountOptOut(t *testing.T) {
	t.Setenv("NATS_SLC_POLICY_SHADOW", "1")
	t.Setenv("NATS_SLC_POLICY", "1")
	opts := DefaultOptions()
	opts.NoSublistCache = true
	s := RunServer(opts)
	defer s.Shutdown()
	sl := s.GlobalAccount().sl
	active := make(map[*Sublist]*matchCacheController)
	s.sampleMatchCachePolicy(time.Unix(0, 0), nil, active, false, false, false, 0, 0)
	if len(active) != 0 {
		t.Fatal("opted-out server registered adaptive targets")
	}
	if err := sl.applyMatchCacheMode(matchCacheOnScan); !errors.Is(err, errMatchCacheOptOut) {
		t.Fatalf("fixed Off accepted OnScan: %v", err)
	}
	if snap := sl.snapshotMatchCache(); snap.Mode != matchCacheOff || snap.ModeVersion != 0 {
		t.Fatalf("fixed Off: %+v", snap)
	}
}

func TestMatchCacheControllerExplicitIndexTakesPrecedence(t *testing.T) {
	t.Setenv("NATS_SLC_POLICY_SHADOW", "1")
	for _, test := range []struct {
		name string
		mode matchCacheMode
	}{
		{"dense", matchCacheOnDense},
		{"trie", matchCacheOnTrie},
	} {
		t.Run(test.name, func(t *testing.T) {
			setCacheConfig(t, map[string]string{"NATS_SLC_INDEX": test.name})
			t.Setenv("NATS_SLC_POLICY", "")
			opts := DefaultOptions()
			s := RunServer(opts)
			defer s.Shutdown()
			logger := &captureNoticeLogger{}
			s.SetLogger(logger, false, false)
			t.Setenv("NATS_SLC_POLICY", "1")
			s.startMatchCachePolicy(opts)
			logger.Lock()
			announced := slices.Contains(logger.notices, "Match cache policy disabled by explicit NATS_SLC_INDEX="+test.name)
			logger.Unlock()
			if snap := s.GlobalAccount().sl.snapshotMatchCache(); !announced || snap.Mode != test.mode || snap.ModeVersion != 0 {
				t.Fatalf("explicit index precedence: announced=%v snapshot=%+v", announced, snap)
			}
		})
	}
}

func TestMatchCacheControllerProbeAbort(t *testing.T) {
	for _, test := range []struct {
		name    string
		lookups [3]uint64
		hits    [3]uint64
		want    []matchCacheMode // after the warm-up and two measured intervals
	}{
		{name: "no reuse at warm-up", lookups: [3]uint64{10000, 10000, 10000},
			want: []matchCacheMode{matchCacheOnScan, matchCacheOff}},
		{name: "no reuse after warm-up", lookups: [3]uint64{10000, 10000, 10000}, hits: [3]uint64{5000, 0, 0},
			want: []matchCacheMode{matchCacheOnScan, matchCacheOff}},
		{name: "cold cache at low rate", lookups: [3]uint64{1000, 1000, 1000}, hits: [3]uint64{0, 30, 30},
			want: []matchCacheMode{matchCacheOnScan}},
		{name: "low reuse at low rate", lookups: [3]uint64{1000, 1000, 1000},
			want: []matchCacheMode{matchCacheOnScan}},
		{name: "reuse", lookups: [3]uint64{10000, 10000, 10000}, hits: [3]uint64{9000, 9000, 9000},
			want: []matchCacheMode{matchCacheOnScan}},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := &fakeMatchCachePolicyTarget{}
			controller := matchCacheController{target: target, abort: true}
			start := time.Unix(0, 0)
			probeStart := start.Add(matchCacheOffDelay)
			now := probeStart
			step := func(lookups, hits uint64) {
				t.Helper()
				target.snapshot.Counters.Lookups += lookups
				target.snapshot.Counters.Hits += hits
				if err := controller.tick(now); err != nil {
					t.Fatal(err)
				}
				now = now.Add(time.Second)
			}

			if err := controller.tick(start); err != nil {
				t.Fatal(err)
			}
			step(1, 0)     // Probe.
			step(10000, 0) // Crosses the switch.
			for i := range 3 {
				if len(target.requests) > 1 {
					break
				}
				step(test.lookups[i], test.hits[i])
			}
			if !slices.Equal(target.requests, test.want) {
				t.Fatalf("requested %v, want %v", target.requests, test.want)
			}
		})
	}
}

func TestMatchCacheControllerThresholds(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{
		snapshot: matchCacheSnapshot{Mode: matchCacheOnScan},
	}
	controller := matchCacheController{target: target, offBelow: 0.75, keepAbove: 0.85}
	now := time.Unix(0, 0)
	step := func(lookups, hits uint64) {
		t.Helper()
		target.snapshot.Counters.Lookups += lookups
		target.snapshot.Counters.Hits += hits
		if err := controller.tick(now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Second)
	}
	step(0, 0)
	step(1000, 800) // Above the off threshold: stays on.
	step(1000, 800)
	if len(target.requests) != 0 {
		t.Fatalf("requested %v at 80%% hits", target.requests)
	}
	step(1000, 500) // Two intervals below 75% turn it off.
	step(1000, 500)
	if !slices.Equal(target.requests, []matchCacheMode{matchCacheOff}) {
		t.Fatalf("requested %v, want Off", target.requests)
	}
}

func TestMatchCacheControllerAbortLeavesSteadyOn(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{snapshot: matchCacheSnapshot{Mode: matchCacheOnScan}}
	controller := matchCacheController{target: target, abort: true}
	now := time.Unix(0, 0)
	for _, hits := range []uint64{0, 9000, 0} {
		target.snapshot.Counters.Lookups += 10000
		target.snapshot.Counters.Hits += hits
		if err := controller.tick(now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Second)
	}
	if len(target.requests) != 0 {
		t.Fatalf("one low interval in steady OnScan requested %v", target.requests)
	}
}

func TestMatchCacheControllerKeepThreshold(t *testing.T) {
	target := &fakeMatchCachePolicyTarget{}
	controller := matchCacheController{target: target, offBelow: 0.75, keepAbove: 0.85}
	start := time.Unix(0, 0)
	now := start.Add(matchCacheOffDelay)
	step := func(lookups, hits uint64) {
		t.Helper()
		target.snapshot.Counters.Lookups += lookups
		target.snapshot.Counters.Hits += hits
		if err := controller.tick(now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Second)
	}
	if err := controller.tick(start); err != nil {
		t.Fatal(err)
	}
	step(1, 0)        // Probe.
	step(10000, 8000) // Crosses the switch.
	for len(target.requests) < 2 && now.Before(start.Add(matchCacheOffDelay+matchCacheProbeLimit+2*time.Second)) {
		step(10000, 8000) // 80% hits: above off, below keep.
	}
	if !slices.Equal(target.requests, []matchCacheMode{matchCacheOnScan, matchCacheOff}) {
		t.Fatalf("requested %v, want the probe to end Off", target.requests)
	}
}

func TestReuseThreshold(t *testing.T) {
	for v, want := range map[string]float64{"": 0, "x": 0, "0": 0, "1": 0, "-0.5": 0, "0.75": 0.75} {
		t.Setenv("NATS_SLC_TEST_THRESHOLD", v)
		if got := reuseThreshold("NATS_SLC_TEST_THRESHOLD"); got != want {
			t.Errorf("%q: got %v, want %v", v, got, want)
		}
	}
}
