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
		g.stop()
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
	if active && remaining > 0 && remaining <= 5*matchCacheInterval/2 {
		g.target.setMatchCacheShadow(true)
		g.running, g.warm = true, false
		g.measured = time.Time{}
	}
}

func (g *matchCacheShadowGate) veto(now time.Time, version uint64) bool {
	if g.target == nil {
		return false
	}
	g.stop()
	valid := !g.measured.IsZero() && now.Sub(g.measured) < 2*matchCacheInterval
	samples, reuse := uint64(0), float64(-1)
	if valid {
		samples, reuse = g.samples, g.reuse
	}
	g.measured = time.Time{}
	if valid && samples >= matchCacheMinLookups && reuse < matchCacheLowReuse && g.vetoes < matchCacheMaxShadowVetoes {
		g.vetoes++
		if g.log != nil {
			g.log("veto", version, samples, reuse)
		}
		return true
	}
	g.vetoes = 0
	if g.log != nil {
		g.log("fallback probe", version, samples, reuse)
	}
	return false
}
