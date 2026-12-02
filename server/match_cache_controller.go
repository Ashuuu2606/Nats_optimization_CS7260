package server

import (
	"os"
	"time"
)

const (
	matchCacheMinLookups  = 100
	matchCacheLowReuse    = 0.05
	matchCacheProbeReuse  = 0.20
	matchCacheLowWindows  = 2
	matchCacheOffDelay    = 5 * time.Second
	matchCacheProbeLimit  = 5 * time.Second
	matchCacheGoodWindows = 2
	matchCacheInterval    = time.Second
)

// matchCacheController owns one target and is driven by serialized ticks.
// The initial policy covers Off and OnScan. The thresholds are provisional
// and assume a regular sampling interval.
type matchCacheController struct {
	target      matchCachePolicyTarget
	onSwitch    func(from, to matchCacheMode, reason string, version uint64)
	shadow      matchCacheShadowGate
	previous    matchCacheSnapshot
	sampled     bool
	probeAfter  time.Time
	probeUntil  time.Time
	warming     bool
	lowWindows  int
	goodWindows int
}

func (c *matchCacheController) switchMode(from, to matchCacheMode, reason string) error {
	if err := c.target.applyMatchCacheMode(to); err != nil {
		return err
	}
	if c.onSwitch != nil {
		version := c.previous.ModeVersion + 1
		if c.shadow.target != nil {
			version = c.target.snapshotMatchCache().ModeVersion
		}
		c.onSwitch(from, to, reason, version)
	}
	return nil
}

// tick samples once. Callers supply the sampling time so the policy can be
// exercised independently of timers and account lifecycle.
func (c *matchCacheController) tick(now time.Time) error {
	current := c.target.snapshotMatchCache()
	previous := c.previous
	changed := !c.sampled || current.Mode != previous.Mode || current.ModeVersion != previous.ModeVersion
	c.previous, c.sampled = current, true

	if changed {
		c.shadow.reset()
		c.lowWindows = 0
		c.goodWindows = 0
		if current.Mode == matchCacheOff {
			c.probeAfter = now.Add(matchCacheOffDelay)
		}
		// Part A increments the version once per switch. An intervening
		// change invalidates the pending probe.
		c.warming = !c.probeUntil.IsZero() && current.Mode == matchCacheOnScan && previous.Mode == matchCacheOff &&
			current.ModeVersion == previous.ModeVersion+1
		if !c.warming {
			c.probeUntil = time.Time{}
		} else if !now.Before(c.probeUntil) {
			return c.switchMode(current.Mode, matchCacheOff, "probe expired before warm-up")
		}
		return nil
	}

	switch current.Mode {
	case matchCacheOff:
		active := current.Counters.Lookups > previous.Counters.Lookups
		c.shadow.observe(now, c.probeAfter, active, previous.Counters, current.Counters)
		// Wait for a lookup in this Off interval. Once the cooldown has
		// elapsed, renewed traffic can trigger the probe on the next tick.
		if now.Before(c.probeAfter) || current.Counters.Lookups == previous.Counters.Lookups {
			return nil
		}
		c.probeAfter = now.Add(matchCacheOffDelay)
		if c.shadow.veto(now, current.ModeVersion) {
			return nil
		}
		if err := c.switchMode(current.Mode, matchCacheOnScan, "probe subject reuse"); err != nil {
			return err
		}
		c.probeUntil = now.Add(matchCacheProbeLimit)
	case matchCacheOnScan:
		if c.warming {
			c.warming = false
			if now.Before(c.probeUntil) {
				return nil
			}
			return c.switchMode(current.Mode, matchCacheOff, "probe expired during warm-up")
		}
		lookups := current.Counters.Lookups - previous.Counters.Lookups
		hits := current.Counters.Hits - previous.Counters.Hits
		enoughTraffic := lookups >= matchCacheMinLookups
		reuse := float64(hits) / float64(max(1, lookups))
		if !c.probeUntil.IsZero() {
			// Require consecutive strong samples after warm-up. An interval
			// ending after the deadline cannot contribute evidence.
			if enoughTraffic && reuse >= matchCacheProbeReuse {
				c.goodWindows++
			} else {
				c.goodWindows = 0
			}
			if c.goodWindows >= matchCacheGoodWindows && !now.After(c.probeUntil) {
				c.probeUntil = time.Time{}
				return nil
			}
			if !now.Before(c.probeUntil) {
				return c.switchMode(current.Mode, matchCacheOff, "probe ended without sustained reuse")
			}
			return nil
		}
		if !enoughTraffic || reuse >= matchCacheLowReuse {
			c.lowWindows = 0
			return nil
		}
		c.lowWindows = min(c.lowWindows+1, matchCacheLowWindows)
		if c.lowWindows == matchCacheLowWindows {
			return c.switchMode(current.Mode, matchCacheOff, "consecutive low-reuse intervals")
		}
	}
	return nil
}

func (s *Server) startMatchCachePolicy(opts *Options) {
	if opts.NoSublistCache || os.Getenv("NATS_SLC_POLICY") != "1" {
		return
	}
	switch index := os.Getenv("NATS_SLC_INDEX"); index {
	case "dense", "trie":
		s.Noticef("Match cache policy disabled by explicit NATS_SLC_INDEX=%s", index)
		return
	}
	shadow := os.Getenv("NATS_SLC_POLICY_SHADOW") == "1"
	if shadow && os.Getenv("NATS_SLC_SHADOW") == "1" {
		s.Noticef("Match cache policy shadow gate disabled by continuous NATS_SLC_SHADOW")
		shadow = false
	}
	s.startGoRoutine(func() { s.runMatchCachePolicy(shadow) })
}

func (s *Server) runMatchCachePolicy(shadow bool) {
	defer s.grWG.Done()
	timer := time.NewTicker(matchCacheInterval)
	defer timer.Stop()

	controllers := make(map[*Sublist]*matchCacheController)
	active := make(map[*Sublist]*matchCacheController)
	for {
		s.sampleMatchCachePolicy(time.Now(), controllers, active, shadow)
		if shadow {
			for sl, controller := range controllers {
				if active[sl] == nil {
					controller.shadow.reset()
				}
			}
		}
		controllers, active = active, controllers
		clear(active)
		select {
		case <-timer.C:
		case <-s.quitCh:
			for _, c := range controllers {
				c.shadow.reset()
			}
			return
		}
	}
}

func (s *Server) sampleMatchCachePolicy(now time.Time, previous, active map[*Sublist]*matchCacheController, shadow bool) {
	s.accounts.Range(func(key, value any) bool {
		acc := value.(*Account)
		acc.mu.RLock()
		sl := acc.sl
		acc.mu.RUnlock()
		// Eligibility is set when the matcher is created. An adaptively
		// disabled matcher stays eligible for a later probe.
		if sl == nil || !sl.adaptive {
			return true
		}
		name := key.(string)
		c := previous[sl]
		if c == nil {
			c = &matchCacheController{
				target: sl,
				onSwitch: func(from, to matchCacheMode, reason string, version uint64) {
					if shadow {
						s.Noticef("Match cache policy for account %q: %s version=%d (%s)", name, matchCacheModeName(to), version, reason)
					}
					s.Noticef("Match cache policy for account %q: %s -> %s (%s)", name, matchCacheModeName(from), matchCacheModeName(to), reason)
				},
			}
			if shadow {
				c.shadow.target = sl
				c.shadow.log = func(action string, version uint64, samples uint64, reuse float64) {
					s.Noticef("Match cache shadow gate for account %q: %s version=%d samples=%d estimated_reuse=%.6f",
						name, action, version, samples, reuse)
				}
			}
		}
		if err := c.tick(now); err != nil {
			s.Warnf("Match cache policy for account %q: %v", name, err)
		}
		active[sl] = c
		return true
	})
}

func matchCacheModeName(mode matchCacheMode) string {
	if mode == matchCacheOff {
		return "Off"
	}
	return "OnScan"
}
