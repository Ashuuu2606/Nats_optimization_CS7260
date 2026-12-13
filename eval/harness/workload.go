package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

// Traffic subjects are <prefix>.g<group>.s<n>, 32 groups, so one subscriber
// per group wildcard (<prefix>.gN.*) receives each message exactly once.
// Services and ordinary publishing use the prefix svc; the events of mixed
// traffic use evt, so responders never receive them.
const groups = 32

func subject(prefix string, n int) string {
	return prefix + ".g" + strconv.Itoa(n%groups) + ".s" + strconv.Itoa(n)
}

func svcSubject(n int) string { return subject("svc", n) }

// workload is one account's foreground traffic. The main workload comes from
// the command-line flags; with -acctb a second one runs in account B.
type workload struct {
	acct       string // "A" or "B" with -accounts, else ""
	traffic    string
	conns      int
	inflight   int
	services   int
	responders int
	oldReq     bool
	pool       int
	onetime    float64
	subs       int
	rate       int
	zipf       float64
	evConns    int
	evRate     int
	evPool     int
	seed       int64
	flags      string // account B's flags, for the record

	opts     []nats.Option // credentials of the account
	cnt      *counters
	lat      *latencies
	reuse    map[string]*reuseTracker // stream name -> tracker, with -reusedist
	pubConns []*nats.Conn
	pubMu    sync.Mutex
}

func mainWorkload() *workload {
	w := &workload{
		traffic: *traffic, conns: *conns, inflight: *inflight, services: *services,
		responders: *responders, oldReq: *oldReq, pool: *pool, onetime: *onetime,
		subs: *subs, rate: *rate, zipf: *zipf, evConns: *evConns, evRate: *evRate,
		evPool: *evPool, seed: *seed, cnt: &cnt, lat: &latencies{},
	}
	if *accounts {
		w.acct = "A"
	}
	w.validate()
	return w
}

// parseAcctB parses -acctb, account B's workload as comma-separated
// key=value pairs (no spaces, so eval/matrix.sh can pass it unquoted), e.g.
// traffic=reqrep,inflight=32. It accepts the foreground traffic flags of
// reqrep, pub and mixed, with the same defaults as the main flags.
func parseAcctB(s string) *workload {
	fs := flag.NewFlagSet("acctb", flag.ContinueOnError)
	w := &workload{acct: "B", seed: 1 << 20, flags: s, cnt: &counters{}, lat: &latencies{},
		opts: []nats.Option{nats.UserInfo("b", "b")}}
	fs.StringVar(&w.traffic, "traffic", "reqrep", "")
	fs.IntVar(&w.conns, "conns", 4, "")
	fs.IntVar(&w.inflight, "inflight", 8, "")
	fs.IntVar(&w.services, "services", 512, "")
	fs.IntVar(&w.responders, "responders", 2, "")
	fs.BoolVar(&w.oldReq, "oldreq", false, "")
	fs.IntVar(&w.pool, "pool", 512, "")
	fs.Float64Var(&w.onetime, "onetime", 0, "")
	fs.IntVar(&w.subs, "subs", 0, "")
	fs.IntVar(&w.rate, "rate", 0, "")
	fs.Float64Var(&w.zipf, "zipf", 0, "")
	fs.IntVar(&w.evConns, "evconns", 2, "")
	fs.IntVar(&w.evRate, "evrate", 20000, "")
	fs.IntVar(&w.evPool, "evpool", 512, "")
	var args []string
	for _, kv := range strings.Split(s, ",") {
		if kv = strings.TrimSpace(kv); kv != "" {
			args = append(args, "-"+kv)
		}
	}
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fatalf("-acctb %q: %v (keys: traffic conns inflight services responders oldreq pool onetime subs rate zipf evconns evrate evpool)", s, err)
	}
	w.validate()
	return w
}

func (w *workload) validate() {
	if w.zipf != 0 && w.zipf <= 1 {
		fatalf("-zipf must be 0 (uniform) or greater than 1, got %v", w.zipf)
	}
	if *accounts && w.traffic != "reqrep" && w.traffic != "pub" && w.traffic != "mixed" && w.traffic != "none" {
		fatalf("-accounts supports reqrep, pub, mixed and none traffic, got %q", w.traffic)
	}
}

// start starts the workload's foreground traffic.
func (w *workload) start(url string, wg *sync.WaitGroup) {
	switch w.traffic {
	case "reqrep":
		w.startReqRep(url, wg)
	case "pub":
		w.startSubscribers(url, "svc")
		w.startPub(url, wg, pubSpec{prefix: "svc", conns: w.conns, rate: w.rate, pool: w.pool, onetime: w.onetime, stream: "pub"})
	case "mixed":
		// A microservice account: requests to services with skewed
		// popularity, plus an event stream fanned out to subscribers at a
		// fixed rate. Client churn (-cchurn) adds short-lived clients.
		w.startReqRep(url, wg)
		w.startSubscribers(url, "evt")
		w.startPub(url, wg, pubSpec{prefix: "evt", conns: w.evConns, rate: w.evRate, pool: w.evPool, stream: "evt"})
	case "js":
		startJS(url, wg, w.lat)
	case "mqtt":
		w.startSubscribers(url, "svc")
		startMQTT(fmt.Sprintf("127.0.0.1:%d", *mqttPort), wg, w.lat)
	case "none":
	default:
		fatalf("unknown traffic %q", w.traffic)
	}
}

// offered is the offered load of the headline traffic in operations/s, or
// 0 when it runs flat out.
func (w *workload) offered() float64 {
	switch {
	case w.rate <= 0:
		return 0
	case w.traffic == "reqrep" || w.traffic == "mixed" || w.traffic == "pub",
		w.traffic == "mqtt" && *mqttQoS == 0:
		return float64(w.rate * w.conns)
	}
	return 0
}

// tracker returns the reuse tracker of one stream, or nil without
// -reusedist.
func (w *workload) tracker(stream string, subjects int, zipf float64) *reuseTracker {
	if !*reuseDist {
		return nil
	}
	if w.reuse == nil {
		w.reuse = map[string]*reuseTracker{}
	}
	t := w.reuse[stream]
	if t == nil {
		t = newReuseTracker(subjects, zipf)
		w.reuse[stream] = t
	}
	return t
}

// picker returns a function choosing a subject index in [0, n): uniform, or
// Zipf with exponent zipf (rank 0 the most popular). Rank k is subject k,
// so the hottest subjects spread over all 32 groups.
func picker(r *rand.Rand, n int, zipf float64) func() int {
	if zipf > 0 && n > 1 {
		z := rand.NewZipf(r, zipf, 1, uint64(n-1))
		return func() int { return int(z.Uint64()) }
	}
	return func() int { return r.Intn(n) }
}

// cyclicPicker returns a function that visits every index in [0, n) once per
// cycle, in a seeded order starting at a seeded offset, so each subject's
// reuse distance on one connection is exactly n.
func cyclicPicker(r *rand.Rand, n int) func() int {
	perm := r.Perm(n)
	i := r.Intn(n)
	return func() int {
		v := perm[i]
		if i++; i == n {
			i = 0
		}
		return v
	}
}

// pacer hands out send times at a fixed rate from its start, shared by the
// workers of one connection, so the offered load does not depend on the
// server's response time (open loop, within the connection's in-flight
// limit). A run behind schedule catches up as fast as it can; the achieved
// rate is then below the offered one.
type pacer struct {
	start time.Time
	every float64 // ns between sends
	n     atomic.Int64
}

func newPacer(rate int) *pacer {
	if rate <= 0 {
		return nil
	}
	return &pacer{start: time.Now(), every: 1e9 / float64(rate)}
}

// next waits for the next send time and returns it; false once the run
// stops.
func (p *pacer) next() (time.Time, bool) {
	due := p.start.Add(time.Duration(float64(p.n.Add(1)-1) * p.every))
	for {
		d := time.Until(due)
		if d <= 0 {
			return due, true
		}
		if stop.Load() {
			return due, false
		}
		time.Sleep(min(d, time.Millisecond))
	}
}

// startReqRep starts responders in one queue group on every service subject
// and requesters that each keep one request outstanding. With the default
// (new) request style nats.go has one _INBOX.<id>.* subscription per
// connection and every reply goes to a subject that never recurs. With
// -rate, each connection issues rate requests/s, and latency counts from the
// scheduled send time, so queueing behind a slow server is included.
func (w *workload) startReqRep(url string, wg *sync.WaitGroup) {
	for range w.responders {
		rc := connect(url, w.opts...)
		for i := range w.services {
			sub, err := rc.QueueSubscribe(svcSubject(i), "svc", func(m *nats.Msg) { m.Respond(m.Data) })
			if err != nil {
				fatalf("responder subscribe: %v", err)
			}
			sub.SetPendingLimits(-1, -1)
		}
		rc.Flush()
	}
	opts := append([]nats.Option(nil), w.opts...)
	if w.oldReq {
		opts = append(opts, nats.UseOldRequestStyle())
	}
	rt := w.tracker("req", w.services, w.zipf)
	for c := range w.conns {
		nc := connect(url, opts...)
		p := newPacer(w.rate)
		pub := rt.publisher()
		for k := range w.inflight {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := rand.New(rand.NewSource(w.seed + int64(c*1000+k)))
				pick := picker(r, w.services, w.zipf)
				var mine []time.Duration
				for !stop.Load() {
					var t0 time.Time
					if p != nil {
						due, ok := p.next()
						if !ok {
							break
						}
						t0 = due
					}
					i := pick()
					rt.use(pub, i)
					if p == nil {
						t0 = time.Now()
					}
					_, err := nc.Request(svcSubject(i), payload, *reqTimeout)
					d := time.Since(t0)
					if err != nil {
						w.cnt.reqErr.Add(1)
						continue
					}
					w.cnt.reqs.Add(1)
					if measuring.Load() {
						mine = append(mine, d)
					}
				}
				w.lat.add(mine)
			}()
		}
	}
}

// startSubscribers starts -subs connections that together cover every
// <prefix> subject once.
func (w *workload) startSubscribers(url, prefix string) {
	h := func(*nats.Msg) { w.cnt.recv.Add(1) }
	for i := range w.subs {
		sc := connect(url, w.opts...)
		var pats []string
		if w.subs == 1 {
			pats = []string{prefix + ".>"}
		} else {
			for g := i; g < groups; g += w.subs {
				pats = append(pats, prefix+".g"+strconv.Itoa(g)+".*")
			}
		}
		if i == 0 && w.onetime > 0 && w.traffic == "pub" {
			pats = append(pats, "_INBOX.>")
		}
		for _, p := range pats {
			sub, err := sc.Subscribe(p, h)
			if err != nil {
				fatalf("subscribe: %v", err)
			}
			sub.SetPendingLimits(-1, -1)
		}
		sc.Flush()
	}
}

// pubSpec describes one set of publishers.
type pubSpec struct {
	prefix  string
	conns   int
	rate    int // per connection, 0 = flat out
	pool    int // 0 = every subject new
	onetime float64
	stream  string // reuse tracker name
}

// startPub starts publishers sending to a fixed pool of subjects or to new
// ones.
func (w *workload) startPub(url string, wg *sync.WaitGroup, s pubSpec) {
	poolS := make([]string, s.pool)
	for i := range poolS {
		poolS[i] = subject(s.prefix, i)
	}
	rt := w.tracker(s.stream, s.pool, w.zipf)
	for c := range s.conns {
		nc := connect(url, w.opts...)
		w.pubMu.Lock()
		w.pubConns = append(w.pubConns, nc)
		w.pubMu.Unlock()
		pub := rt.publisher()
		wg.Add(1)
		go func() {
			defer wg.Done()
			// The shared counter is updated in batches: one atomic add per
			// message from every publisher would cost the client more than
			// the server's match.
			const batch = 256
			r := rand.New(rand.NewSource(w.seed + int64(c+100)))
			var pick func() int
			switch {
			case s.pool > 0 && *order == "cyclic":
				pick = cyclicPicker(r, s.pool)
			case s.pool > 0:
				pick = picker(r, s.pool, w.zipf)
			}
			start, n, pending := time.Now(), 0, int64(0)
			for !stop.Load() {
				if s.rate > 0 && n >= int(time.Since(start).Seconds()*float64(s.rate)) {
					time.Sleep(200 * time.Microsecond)
					continue
				}
				var subj string
				newSubjects := s.pool == 0 || (*phase > 0 && phaseB.Load())
				switch {
				case s.onetime > 0 && hostile() && r.Float64() < s.onetime:
					subj = "_INBOX." + strconv.Itoa(c) + "." + strconv.Itoa(n)
					rt.unique(pub)
				case newSubjects && *uniq == "seq":
					// Publisher ID plus sequence number, above every pool
					// index, so a new subject never repeats in the run.
					subj = subject(s.prefix, 1<<40+c<<32+n)
					rt.unique(pub)
				case newSubjects:
					subj = subject(s.prefix, r.Intn(1<<30))
					rt.unique(pub)
				default:
					i := pick()
					subj = poolS[i]
					rt.use(pub, i)
				}
				nc.Publish(subj, payload)
				n++
				if pending++; pending == batch {
					w.cnt.pubs.Add(pending)
					pending = 0
				}
			}
			w.cnt.pubs.Add(pending)
			nc.Flush()
		}()
	}
}

// drainDelivery waits for subscribers or consumers to receive everything
// published and returns how many messages never arrived. Every subject is
// covered exactly once, so any shortfall is a lost message. For js, a
// publish that timed out may still have been stored, so only acknowledged
// publishes are expected.
func (w *workload) drainDelivery() int64 {
	var want func() int64
	switch {
	case (w.traffic == "pub" || w.traffic == "mqtt" || w.traffic == "mixed") && w.subs > 0:
		want = w.cnt.pubs.Load
	case w.traffic == "js" && *consumers > 0:
		want = w.cnt.reqs.Load
	default:
		return 0
	}
	for _, nc := range w.pubConns {
		nc.Flush()
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) && w.cnt.recv.Load() < want() {
		time.Sleep(10 * time.Millisecond)
	}
	return max(0, want()-w.cnt.recv.Load())
}

// paced calls fn rate times per second until stop, catching up after short
// stalls but not by more than one second of work. With -phase it pauses in
// phase A.
func paced(rate int, fn func()) {
	pacedIf(rate, hostile, fn)
}

func pacedIf(rate int, on func() bool, fn func()) {
	start, n := time.Now(), 0
	for !stop.Load() {
		if !on() {
			time.Sleep(time.Millisecond)
			start, n = time.Now(), 0
			continue
		}
		due := int(time.Since(start).Seconds() * float64(rate))
		if due-n > rate {
			start, n = time.Now(), 0
			continue
		}
		if n >= due {
			time.Sleep(200 * time.Microsecond)
			continue
		}
		fn()
		n++
	}
}

// split divides rate over n workers; the first ones get the remainder.
func split(rate, n, k int) int {
	r := rate / n
	if k < rate%n {
		r++
	}
	return r
}

func startChurn(url, addr string, wg *sync.WaitGroup) {
	// Each churn kind runs on -churnconns connections, so one connection's
	// round trips do not cap the applied rate.
	nconn := max(1, *churnConns)
	if *wchurn > 0 {
		// Each wildcard insert or removal makes stock scan the whole cache.
		for k := range nconn {
			r := split(*wchurn, nconn, k)
			if r == 0 {
				continue
			}
			nc := connect(url)
			wg.Add(1)
			go func() {
				defer wg.Done()
				i := k
				paced(r, func() {
					pat := "churn.c" + strconv.Itoa(i) + ".*"
					if *wchurnMatch {
						pat = "svc.g" + strconv.Itoa(i%groups) + ".*"
					}
					if s, err := nc.SubscribeSync(pat); err == nil {
						s.Unsubscribe()
						cnt.wchurn.Add(1)
					}
					i += nconn
					backpressure(nc)
				})
			}()
		}
	}
	if *lchurn > 0 {
		// Each literal change advances the generation, discarding every
		// client's private result cache.
		for k := range nconn {
			r := split(*lchurn, nconn, k)
			if r == 0 {
				continue
			}
			nc := connect(url)
			wg.Add(1)
			go func() {
				defer wg.Done()
				i := k
				paced(r, func() {
					if s, err := nc.SubscribeSync("churn.l" + strconv.Itoa(i)); err == nil {
						s.Unsubscribe()
						cnt.lchurn.Add(1)
					}
					i += nconn
					backpressure(nc)
				})
			}()
		}
	}
	if *cchurn > 0 {
		// Short-lived clients like request-style or MQTT clients: each
		// disconnect removes its subscriptions in one batch, which clears the
		// whole cache in stock.
		const workers = 8
		var seq atomic.Int64
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				paced(max(1, *cchurn/workers), func() {
					if err := shortClient(addr, seq.Add(1)); err != nil {
						cnt.cchurnErr.Add(1)
						return
					}
					cnt.cchurn.Add(1)
				})
			}()
		}
	}
}

// backpressure waits while more than 64 KiB of churn protocol is buffered
// in the client. Churn connections used to Flush every 64 changes, which
// waits a full round trip; under a saturated server that capped churn at
// 3.5k to 6k pairs/s instead of the requested 10k. The rate the server
// actually applied is reported as sub_changes_per_s.
func backpressure(nc *nats.Conn) {
	for {
		b, err := nc.Buffered()
		if err != nil || b < 64<<10 || stop.Load() {
			return
		}
		time.Sleep(100 * time.Microsecond)
	}
}

func shortClient(addr string, id int64) error {
	rc, err := dialRaw(addr)
	if err != nil {
		return err
	}
	defer rc.close()
	if err := rc.write(fmt.Sprintf("SUB _INBOX.cc%d.* 1\r\nSUB cc.l%d 2\r\nPING\r\n", id, id)); err != nil {
		return err
	}
	_, err = rc.untilPong(time.Now().Add(5*time.Second), "")
	return err
}
