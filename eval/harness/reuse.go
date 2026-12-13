package main

import (
	"math/bits"
	"sync"
)

// reuseTracker records the reuse distances of one stream of subjects
// (-reusedist): for every message to a pool subject, the number of messages
// since the previous one to the same subject, both in the publishing
// connection's own stream and in the account's stream, which interleaves all
// connections in the order the tracker sees them. A distance of 1 is an
// immediate repeat.
//
// Every message takes one lock, which slows the load generator, so
// eval/matrix.sh records reuse distances in a separate unmeasured pass. The
// distances describe the generated subject stream, which does not depend on
// the server configuration.
type reuseTracker struct {
	mu       sync.Mutex
	subjects int
	zipf     float64
	acct     *reuseHist
	pubs     []*reuseHist
}

// reuseHist is the reuse distance distribution of one stream.
type reuseHist struct {
	seq      int64
	last     []int64 // per subject: seq of its last use, 0 = never
	inWindow []bool  // per subject: used inside the window
	// Counted inside the measurement window only.
	msgs, firstUses, untracked, distinct int64
	hist                                 [64]int64 // hist[i]: reuses with bits.Len(distance) == i+1
}

func newReuseHist(n int) *reuseHist {
	return &reuseHist{last: make([]int64, n), inWindow: make([]bool, n)}
}

func newReuseTracker(subjects int, zipf float64) *reuseTracker {
	return &reuseTracker{subjects: subjects, zipf: zipf, acct: newReuseHist(subjects)}
}

// publisher registers a connection's stream and returns its id.
func (t *reuseTracker) publisher() int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pubs = append(t.pubs, newReuseHist(t.subjects))
	return len(t.pubs) - 1
}

// use records a message to pool subject i from publisher pub.
func (t *reuseTracker) use(pub, i int) {
	if t == nil {
		return
	}
	count := measuring.Load()
	t.mu.Lock()
	t.acct.use(i, count)
	t.pubs[pub].use(i, count)
	t.mu.Unlock()
}

// unique records a message to a subject outside the pool (one-time or new),
// which is never reused.
func (t *reuseTracker) unique(pub int) {
	if t == nil {
		return
	}
	count := measuring.Load()
	t.mu.Lock()
	t.acct.unique(count)
	t.pubs[pub].unique(count)
	t.mu.Unlock()
}

func (h *reuseHist) use(i int, count bool) {
	h.seq++
	prev := h.last[i]
	h.last[i] = h.seq
	if !count {
		return
	}
	h.msgs++
	if !h.inWindow[i] {
		h.inWindow[i] = true
		h.distinct++
	}
	if prev == 0 {
		h.firstUses++
		return
	}
	h.hist[bits.Len64(uint64(h.seq-prev))-1]++
}

func (h *reuseHist) unique(count bool) {
	h.seq++
	if count {
		h.msgs++
		h.untracked++
	}
}

// reuseStats is the recorded result of one stream.
type reuseStats struct {
	Subjects   int     `json:"subjects"`
	Zipf       float64 `json:"zipf"`
	Publishers int     `json:"publishers"`
	// Account is the account's merged stream; PerPublisher sums the
	// distributions of the connections' own streams (distinct is their
	// mean).
	Account      reuseSummary `json:"account"`
	PerPublisher reuseSummary `json:"per_publisher"`
}

// reuseSummary describes one distribution. Log2Hist[i] counts reuses with a
// distance in [2^i, 2^(i+1)); percentiles are the upper end of the bucket
// that holds them, so they are accurate to a factor of two.
type reuseSummary struct {
	Msgs      int64   `json:"msgs"`
	Distinct  float64 `json:"distinct_subjects"`
	FirstUses int64   `json:"first_uses"`
	Untracked int64   `json:"unique_subject_msgs"`
	Reuses    int64   `json:"reuses"`
	P50       int64   `json:"p50_le"`
	P90       int64   `json:"p90_le"`
	P99       int64   `json:"p99_le"`
	Log2Hist  []int64 `json:"log2_hist"`
}

func (t *reuseTracker) stats() *reuseStats {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := &reuseStats{Subjects: t.subjects, Zipf: t.zipf, Publishers: len(t.pubs)}
	s.Account = summarizeReuse([]*reuseHist{t.acct})
	s.PerPublisher = summarizeReuse(t.pubs)
	return s
}

func summarizeReuse(hs []*reuseHist) reuseSummary {
	var s reuseSummary
	var hist [64]int64
	for _, h := range hs {
		s.Msgs += h.msgs
		s.FirstUses += h.firstUses
		s.Untracked += h.untracked
		s.Distinct += float64(h.distinct)
		for i, v := range h.hist {
			hist[i] += v
			s.Reuses += v
		}
	}
	if len(hs) > 0 {
		s.Distinct /= float64(len(hs))
	}
	top := 0
	for i, v := range hist {
		if v > 0 {
			top = i + 1
		}
	}
	s.Log2Hist = append([]int64{}, hist[:top]...)
	q := func(p float64) int64 {
		if s.Reuses == 0 {
			return 0
		}
		want, cum := int64(p*float64(s.Reuses)+0.5), int64(0)
		for i, v := range hist[:top] {
			if cum += v; cum >= max(want, 1) {
				return 1<<(i+1) - 1
			}
		}
		return 1<<top - 1
	}
	s.P50, s.P90, s.P99 = q(0.50), q(0.90), q(0.99)
	return s
}
