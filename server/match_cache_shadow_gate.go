package server

import "time"

const matchCacheMaxShadowVetoes = 2

type matchCacheShadowGate struct {
	target            matchCacheShadowTarget
	log               func(action string, version, samples uint64, reuse float64)
	running           bool
	carried           bool
	warm              bool
	started, measured time.Time
	samples           uint64
	reuse             float64
	vetoes            int
	// continuous keeps the sampler running for as long as the cache is off and
	// measures every interval, so that returning reuse is seen within about a
	// second instead of at the next scheduled probe.
	continuous bool
}

func (g *matchCacheShadowGate) stop() {
	if g.running {
		g.target.setMatchCacheShadow(false)
		g.running = false
	}
}

func (g *matchCacheShadowGate) reset() {
	g.stop()
	g.measured = time.Time{}
	g.carried = false
	g.vetoes = 0
}

func (g *matchCacheShadowGate) observe(now, probeAfter time.Time, active bool, previous, current matchCacheCounters) {
	if g.target == nil {
		return
	}
	if g.running {
		if !g.warm {
			g.warm = true // Discard the first full controller interval after enable.
			g.started = now
			return
		}
		if g.continuous {
			defer func() { g.started = now }()
		} else {
			g.stop()
		}
		g.measured = time.Time{}
		if now.Sub(g.started) > 2*matchCacheInterval ||
			current.Lookups <= previous.Lookups ||
			current.ShadowLookups < previous.ShadowLookups || current.ShadowHits < previous.ShadowHits {
			return
		}
		sampled := current.ShadowLookups - previous.ShadowLookups
		hits := current.ShadowHits - previous.ShadowHits
		total := current.Lookups - previous.Lookups
		if hits > sampled || sampled > total {
			return
		}
		g.samples = sampled
		g.reuse = max(0, 1-8*float64(sampled-hits)/float64(total))
		g.measured = now
		g.carried = false
		return
	}
	// A tick can land just before the cooldown deadline, so keep its
	// observation through the next tick. Track ticks rather than requiring
	// their wall-time separation to be no more than exactly one second.
	if g.carried {
		g.measured = time.Time{}
	}
	g.carried = !g.measured.IsZero()
	remaining := probeAfter.Sub(now)
	if active && (g.continuous || remaining > 0 && remaining <= 5*matchCacheInterval/2) {
		g.target.setMatchCacheShadow(true)
		g.running, g.warm = true, false
		g.measured = time.Time{}
	}
}

// veto reports whether to skip a probe, given the hit rate below which the
// controller would turn the cache off.
func (g *matchCacheShadowGate) veto(now time.Time, version uint64, below float64) bool {
	if g.target == nil {
		return false
	}
	if !g.continuous {
		g.stop()
	}
	valid := !g.measured.IsZero() && now.Sub(g.measured) < 2*matchCacheInterval
	samples, reuse := uint64(0), float64(-1)
	if valid {
		samples, reuse = g.samples, g.reuse
	}
	g.measured = time.Time{}
	if valid && samples >= matchCacheMinLookups && reuse < below && g.vetoes < matchCacheMaxShadowVetoes {
		g.vetoes++
		if g.log != nil {
			g.log("veto", version, samples, reuse)
		}
		return true
	}
	g.stop()
	g.vetoes = 0
	if g.log != nil {
		g.log("fallback probe", version, samples, reuse)
	}
	return false
}

// reuseSeen reports whether the last interval's estimate, from enough
// sampled lookups, reached the hit rate a probe needs to keep the cache on.
func (g *matchCacheShadowGate) reuseSeen(now time.Time, keep float64) bool {
	return g.continuous && !g.measured.IsZero() && now.Sub(g.measured) <= 3*matchCacheInterval/2 &&
		g.samples >= matchCacheMinLookups && g.reuse >= keep
}
