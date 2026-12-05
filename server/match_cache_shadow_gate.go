package server

import "time"

const matchCacheMaxShadowVetoes = 2

type matchCacheShadowGate struct {
	target            matchCacheShadowTarget
	log               func(action string, version, samples uint64, reuse float64)
	running           bool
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
		return
	}
	remaining := probeAfter.Sub(now)
	if active && remaining > 0 && remaining <= 5*matchCacheInterval/2 {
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
	g.stop()
	// Ticks drift by milliseconds, so a measurement from the previous tick can
	// be slightly more than one interval old.
	valid := !g.measured.IsZero() && now.Sub(g.measured) <= 3*matchCacheInterval/2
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
	g.vetoes = 0
	if g.log != nil {
		g.log("fallback probe", version, samples, reuse)
	}
	return false
}
