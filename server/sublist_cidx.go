// CS7260 prototype: token-trie index over the literal subjects held in the
// Sublist match cache, so wildcard insert/remove can enumerate only the cached
// subjects that the wildcard can match instead of scanning the whole cache.
package server

import (
	"hash/maphash"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// slcMode selects cache-maintenance strategy for experiments:
//
//	"" / "stock" : upstream linear scan
//	"index"      : trie over cached subjects
//	"flush"      : drop the whole cache on any wildcard update
var slcMode = os.Getenv("NATS_SLC")

type cnode struct {
	kids map[string]*cnode
	term bool
	key  string // the cached subject, valid when term
}

type cidx struct {
	root cnode
	n    int
}

type cacheIndex interface {
	insert(subject string)
	remove(subject string)
	match(pattern string, fn func(key string))
	size() int
}

func newCidx() cacheIndex {
	if slcMode == "part" || slcMode == "adaptive" || slcMode == "v2" {
		return &pidx{b: make(map[string]map[string]struct{})}
	}
	return &cidx{}
}

func (x *cidx) size() int { return x.n }

// pidx partitions cached subjects by their first token. A wildcard update whose
// first token is literal scans only that partition.
type pidx struct {
	b map[string]map[string]struct{}
	n int
}

func firstTok(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == btsep {
			return s[:i]
		}
	}
	return s
}

func (x *pidx) size() int { return x.n }

func (x *pidx) insert(subject string) {
	t := firstTok(subject)
	m := x.b[t]
	if m == nil {
		m = make(map[string]struct{}, 8)
		x.b[t] = m
	}
	if _, ok := m[subject]; !ok {
		m[subject] = struct{}{}
		x.n++
	}
}

func (x *pidx) remove(subject string) {
	t := firstTok(subject)
	if m := x.b[t]; m != nil {
		if _, ok := m[subject]; ok {
			delete(m, subject)
			x.n--
			if len(m) == 0 {
				delete(x.b, t)
			}
		}
	}
}

func (x *pidx) match(pattern string, fn func(key string)) {
	t := firstTok(pattern)
	if t == "*" || t == ">" {
		for _, m := range x.b {
			for k := range m {
				if matchLiteral(k, pattern) {
					fn(k)
				}
			}
		}
		return
	}
	for k := range x.b[t] {
		if matchLiteral(k, pattern) {
			fn(k)
		}
	}
}

func (x *cidx) insert(subject string) {
	n := &x.root
	start := 0
	for i := 0; i <= len(subject); i++ {
		if i == len(subject) || subject[i] == btsep {
			t := subject[start:i]
			if n.kids == nil {
				n.kids = make(map[string]*cnode, 2)
			}
			c := n.kids[t]
			if c == nil {
				c = &cnode{}
				n.kids[t] = c
			}
			n = c
			start = i + 1
		}
	}
	if !n.term {
		n.term = true
		n.key = subject
		x.n++
	}
}

func (x *cidx) remove(subject string) {
	var stack [32]*cnode
	var toks [32]string
	d := 0
	n := &x.root
	start := 0
	for i := 0; i <= len(subject); i++ {
		if i == len(subject) || subject[i] == btsep {
			t := subject[start:i]
			c := n.kids[t]
			if c == nil {
				return
			}
			if d < 32 {
				stack[d], toks[d] = n, t
			}
			d++
			n = c
			start = i + 1
		}
	}
	if !n.term {
		return
	}
	n.term = false
	n.key = ""
	x.n--
	if d > 32 {
		return
	}
	// prune empty nodes bottom-up
	for j := d - 1; j >= 0; j-- {
		p, t := stack[j], toks[j]
		c := p.kids[t]
		if c.term || len(c.kids) > 0 {
			break
		}
		delete(p.kids, t)
	}
}

// match calls fn(key) for every cached literal subject matched by pattern.
func (x *cidx) match(pattern string, fn func(key string)) {
	var tsa [32]string
	toks := tokenizeSubjectIntoSlice(tsa[:0], pattern)
	cidxWalk(&x.root, toks, fn)
}

func cidxWalk(n *cnode, toks []string, fn func(string)) {
	if len(toks) == 0 {
		if n.term {
			fn(n.key)
		}
		return
	}
	t := toks[0]
	if len(t) == 1 && t[0] == fwc {
		// '>' : every terminal at depth >= 1 below n
		for _, c := range n.kids {
			cidxAll(c, fn)
		}
		return
	}
	if len(t) == 1 && t[0] == pwc {
		for _, c := range n.kids {
			cidxWalk(c, toks[1:], fn)
		}
		return
	}
	if c := n.kids[t]; c != nil {
		cidxWalk(c, toks[1:], fn)
	}
}

func cidxAll(n *cnode, fn func(string)) {
	if n.term {
		fn(n.key)
	}
	for _, c := range n.kids {
		cidxAll(c, fn)
	}
}

// cidxUseIndex decides, per wildcard update, whether to walk the index or scan.
// In "hybrid" mode a pattern whose first token is a wildcard touches most of
// the index anyway, so the flat scan is cheaper.
func cidxUseIndex(pattern string) bool {
	if slcMode != "hybrid" {
		return true // "index" always walks; "part" handles leading wildcards itself
	}
	return !(len(pattern) > 0 && (pattern[0] == pwc || pattern[0] == fwc) && (len(pattern) == 1 || pattern[1] == btsep))
}

// ---- Adaptive policy prototype ("adaptive" mode) ----
//
// Every adEpoch matches, one publisher runs adapt() under the write lock and
// picks one of three states from counters gathered during the epoch:
//
//	adScan  : stock cache, wildcard updates scan the cache
//	adIndex : cache plus first-token partition index
//	adOff   : no cache; a hash-sampled ghost set estimates the hit rate a
//	          cache would get, so we can turn it back on
var adEpoch uint64 = 1 << 14

const (
	adScan  = 0
	adIndex = 1
	adOff   = 2

	adMinHit      = 0.35 // cache on -> off below this hit rate
	adGhostOnHit  = 0.60 // off -> on above this sampled hit rate
	adScanPerPub  = 2.0  // scan -> index when cache entries scanned per publish exceed this
	adIdxUpdRatio = 1.0 / 4096
	adGhostShift  = 4 // sample 1/16 of subjects
	adGhostCap    = slCacheMax >> adGhostShift
)

type adaptState struct {
	state                 int
	lastM, lastH          uint64
	wc, scanned           uint64 // under sublist write lock
	gmu                   sync.Mutex
	ghost                 map[string]struct{}
	gLook, gHit           uint64
	transitions           uint64
	// v2
	stores, evicts             uint64 // under sublist write lock
	hold                       int
	lastScanCost, lastIdxCost  float64
}

var adSeed = maphash.MakeSeed()

func newAdaptState() *adaptState {
	return &adaptState{ghost: make(map[string]struct{}, adGhostCap)}
}

// ghostTouch is called on matches while the cache is off.
func (a *adaptState) ghostTouch(subject string) {
	if maphash.String(adSeed, subject)&(1<<adGhostShift-1) != 0 {
		return
	}
	a.gmu.Lock()
	a.gLook++
	if _, ok := a.ghost[subject]; ok {
		a.gHit++
	} else {
		if len(a.ghost) >= adGhostCap {
			for k := range a.ghost {
				delete(a.ghost, k)
				break
			}
		}
		a.ghost[strings.Clone(subject)] = struct{}{}
	}
	a.gmu.Unlock()
}

func (s *Sublist) adapt() {
	s.Lock()
	defer s.Unlock()
	a := s.ad
	m, h := atomic.LoadUint64(&s.matches), atomic.LoadUint64(&s.cacheHits)
	dm, dh := float64(m-a.lastM), float64(h-a.lastH)
	a.lastM, a.lastH = m, h
	if slcMode == "v2" {
		if s.cache != nil && s.adaptV2(a) {
			a.transitions++
			atomic.AddUint64(&s.genid, 1)
		}
		return
	}
	wc, scanned := float64(a.wc), float64(a.scanned)
	a.wc, a.scanned = 0, 0
	if dm == 0 {
		return
	}
	switch a.state {
	case adScan, adIndex:
		if dh/dm < adMinHit {
			s.cache, s.cidx = nil, nil
			a.state = adOff
			a.gmu.Lock()
			a.gLook, a.gHit = 0, 0
			a.gmu.Unlock()
		} else if a.state == adScan && scanned/dm > adScanPerPub {
			px := &pidx{b: make(map[string]map[string]struct{})}
			for k := range s.cache {
				px.insert(k)
			}
			s.cidx = px
			a.state = adIndex
		} else if a.state == adIndex && wc/dm < adIdxUpdRatio {
			s.cidx = nil
			a.state = adScan
		} else {
			return
		}
	case adOff:
		a.gmu.Lock()
		look, hit := a.gLook, a.gHit
		a.gLook, a.gHit = 0, 0
		a.gmu.Unlock()
		if look < 64 || float64(hit)/float64(look) < adGhostOnHit {
			return
		}
		s.cache = make(map[string]*SublistResult)
		a.state = adScan
	}
	a.transitions++
	atomic.AddUint64(&s.genid, 1)
}

// ---- Extra knobs, each independent of NATS_SLC ----
//
//	NATS_SLC_ADMIT=1   : admission doorkeeper. A missed subject is cached only on
//	                     its second miss within the doorkeeper window, so subjects
//	                     seen once (reply inboxes, JetStream acks) never enter the
//	                     cache, and their miss runs under the read lock.
//	NATS_SLC_REBUILD=1 : after a sweep, rebuild the cache map at its live size.
//	NATS_SLC_SELRB=1   : RemoveBatch with few subs invalidates only what those
//	                     subs touch instead of dropping the whole cache.
var (
	slcAdmit   = os.Getenv("NATS_SLC_ADMIT") == "1"
	slcRebuild = os.Getenv("NATS_SLC_REBUILD") == "1"
	slcSelRB   = os.Getenv("NATS_SLC_SELRB") == "1"
)

const (
	admitBits    = 1 << 16
	admitWindow  = 1 << 13 // insertions before the filter is cleared (aging)
	selRBMaxSubs = 16
)

type admitFilter struct {
	words [admitBits / 64]uint64
	adds  atomic.Uint32
}

// seen reports whether subject was (probably) seen in the current window and
// records it. Two bit positions from one 64-bit hash.
func (f *admitFilter) seen(subject string) bool {
	h := maphash.String(adSeed, subject)
	i1, i2 := h&(admitBits-1), (h>>32)&(admitBits-1)
	w1, b1 := &f.words[i1>>6], uint64(1)<<(i1&63)
	w2, b2 := &f.words[i2>>6], uint64(1)<<(i2&63)
	if atomic.LoadUint64(w1)&b1 != 0 && atomic.LoadUint64(w2)&b2 != 0 {
		return true
	}
	atomic.OrUint64(w1, b1)
	atomic.OrUint64(w2, b2)
	if f.adds.Add(1) >= admitWindow {
		f.adds.Store(0)
		for i := range f.words {
			atomic.StoreUint64(&f.words[i], 0)
		}
	}
	return false
}

// ---- Policy v2 ("v2" mode): admission always on + cost-model scan/index choice ----
//
// Admission keeps one-time subjects out of the cache, which subsumes the
// "cache off" state. What is left is a two-way choice per epoch:
//
//	scan cost  = (entries scanned by wildcard updates) * cScan
//	index cost = (cache inserts + cache deletes) * cIdx + (wildcard updates) * cIdxQ
//
// The per-operation costs are measured once (calibrate) on this machine. A
// switch needs the other side to be cheaper by v2Margin for v2Hold epochs in a
// row (hysteresis), so the policy does not flap on noisy epochs.
const (
	v2Margin = 1.25
	v2Hold   = 2
)

var (
	v2Once              sync.Once
	cScan, cIdx, cIdxQ  float64 // ns
)

func v2Calibrate() {
	r := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 { r ^= r << 13; r ^= r >> 7; r ^= r << 17; return r }
	keys := make([]string, 1024)
	m := make(map[string]*SublistResult, 1024)
	for i := range keys {
		keys[i] = "app" + itoa(int(next()%20)) + ".r" + itoa(int(next()%10)) + ".d" + itoa(int(next()%500)) + ".m" + itoa(int(next()%8))
		m[keys[i]] = emptyResult
	}
	pat := "app3.r2.*.m1"
	const reps = 200
	t0 := nanotime()
	c := 0
	for i := 0; i < reps; i++ {
		for k := range m {
			if matchLiteral(k, pat) {
				c++
			}
		}
	}
	cScan = float64(nanotime()-t0) / float64(reps*len(m))
	px := &pidx{b: make(map[string]map[string]struct{})}
	t0 = nanotime()
	for rep := 0; rep < 20; rep++ {
		for _, k := range keys {
			px.insert(k)
		}
		for _, k := range keys {
			px.remove(k)
		}
	}
	cIdx = float64(nanotime()-t0) / float64(20*2*len(keys))
	for _, k := range keys {
		px.insert(k)
	}
	t0 = nanotime()
	for i := 0; i < reps; i++ {
		px.match(pat, func(string) { c++ })
	}
	cIdxQ = float64(nanotime()-t0) / reps
	_ = c
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// adaptV2 runs under the sublist write lock.
func (s *Sublist) adaptV2(a *adaptState) bool {
	v2Once.Do(v2Calibrate)
	scanCost := float64(a.scanned) * cScan
	idxCost := float64(a.stores+a.evicts)*cIdx + float64(a.wc)*cIdxQ
	a.lastScanCost, a.lastIdxCost = scanCost, idxCost
	a.wc, a.scanned, a.stores, a.evicts = 0, 0, 0, 0
	switch a.state {
	case adScan:
		if scanCost > v2Margin*idxCost && scanCost > 0 {
			a.hold++
		} else {
			a.hold = 0
		}
		if a.hold >= v2Hold {
			px := &pidx{b: make(map[string]map[string]struct{})}
			for k := range s.cache {
				px.insert(k)
			}
			s.cidx = px
			a.state, a.hold = adIndex, 0
			return true
		}
	case adIndex:
		if idxCost > v2Margin*scanCost {
			a.hold++
		} else {
			a.hold = 0
		}
		if a.hold >= v2Hold {
			s.cidx = nil
			a.state, a.hold = adScan, 0
			return true
		}
	}
	return false
}

func nanotime() int64 { return time.Now().UnixNano() }
