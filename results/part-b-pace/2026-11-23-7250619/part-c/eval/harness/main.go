// Command harness runs one end-to-end workload against a nats-server process
// started with a given cache configuration and prints one JSON result line.
//
//	harness -bin eval/bin/nats-server-parta -env NATS_SLC_LOCKFREE=1 \
//	        -config lockfree -label rr -traffic reqrep -wchurn 1000
//	harness summarize results/part-c/<file>.jsonl
//
// See eval/README.md for the workloads, the configurations and the metrics.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

var (
	// Server under test.
	bin      = flag.String("bin", "eval/bin/nats-server-parta", "nats-server binary")
	envFlags = flag.String("env", "", "comma-separated cache switches for the server, e.g. NATS_SLC_LOCKFREE=1,NATS_SLC_INDEX=trie")
	noCache  = flag.Bool("nocache", false, "run the server with no_sublist_cache: true")
	procs    = flag.Int("procs", 4, "GOMAXPROCS of the server (0 = all cores)")
	port     = flag.Int("port", 4333, "client port")
	mport    = flag.Int("mport", 8333, "monitoring port")
	srvLog   = flag.String("log", "", "server log file (default: discarded)")

	// Labels copied into the result.
	label  = flag.String("label", "", "workload label for grouping results")
	config = flag.String("config", "", "configuration name for grouping results")
	rep    = flag.Int("rep", 0, "repetition number")

	// Timing.
	warmup = flag.Duration("warmup", 2*time.Second, "load before the measurement window")
	dur    = flag.Duration("dur", 10*time.Second, "measurement window")

	// Foreground traffic.
	traffic    = flag.String("traffic", "reqrep", "reqrep | pub | js | mqtt | none")
	conns      = flag.Int("conns", 4, "requester, publisher or MQTT device connections")
	inflight   = flag.Int("inflight", 8, "reqrep, js: concurrent requests or publishes per connection")
	services   = flag.Int("services", 512, "reqrep: service subjects")
	responders = flag.Int("responders", 2, "reqrep: responder connections, each in queue group on every service subject")
	oldReq     = flag.Bool("oldreq", false, "reqrep: old request style (one reply subscription per request)")
	reqTimeout = flag.Duration("reqtimeout", 2*time.Second, "reqrep: request timeout")
	pool       = flag.Int("pool", 512, "pub: distinct subjects (0 = every subject new)")
	onetime    = flag.Float64("onetime", 0, "pub: fraction of messages to one-time _INBOX subjects")
	subs       = flag.Int("subs", 0, "pub, mqtt: NATS subscriber connections sharing all subjects (0 = no delivery)")
	rate       = flag.Int("rate", 0, "pub, mqtt QoS 0: messages/s per connection (0 = flat out)")
	payloadSz  = flag.Int("payload", 16, "payload bytes")

	// JetStream: publishers wait for each PubAck (reply to a one-time inbox),
	// consumers ack each message on a one-time $JS.ACK subject.
	consumers = flag.Int("consumers", 4, "js: pull consumers sharing all subjects of a work-queue stream (0 = none)")
	jsStorage = flag.String("jsstorage", "memory", "js: memory | file")

	// MQTT: devices publish to svc/gN/sM, i.e. NATS subjects svc.gN.sM.
	mqttPort  = flag.Int("mqttport", 18833, "mqtt: listener port")
	mqttQoS   = flag.Int("mqttqos", 0, "mqtt: publish QoS 0 (fire and forget) or 1 (wait for each PUBACK)")
	mqttChurn = flag.Int("mqttchurn", 0, "mqtt: device sessions/s that connect, subscribe cmd/<id>/#, and disconnect")

	// Background churn.
	wchurn      = flag.Int("wchurn", 0, "wildcard subscribe+unsubscribe pairs/s")
	wchurnMatch = flag.Bool("wchurnmatch", false, "churned wildcards match traffic subjects (svc.gN.*) instead of an unused namespace")
	lchurn      = flag.Int("lchurn", 0, "literal subscribe+unsubscribe pairs/s")
	cchurn      = flag.Int("cchurn", 0, "client connects/s; each subscribes an inbox wildcard and a literal, then disconnects")

	// Correctness probe.
	probeRate = flag.Int("probe", 100, "stale-result probe iterations/s (0 = off)")

	// Phases and time series, for evaluating an adaptive policy.
	phase    = flag.Duration("phase", 0, "if >0, alternate phases of this length: A = steady (no churn, pool subjects), B = hostile (churn on, pub/mqtt subjects all new); starts with A")
	interval = flag.Duration("interval", 0, "if >0, record a time series sample at this interval during the window")
)

type result struct {
	Time       string            `json:"time"`
	Label      string            `json:"label"`
	Config     string            `json:"config"`
	Rep        int               `json:"rep"`
	Bin        string            `json:"bin"`
	Env        string            `json:"env"`
	NoCache    bool              `json:"nocache"`
	Args       map[string]string `json:"args"`
	Host       string            `json:"host"`
	HarnessGo  string            `json:"harness_go"`
	WindowSecs float64           `json:"window_s"`

	InMsgsPerS  float64 `json:"in_msgs_per_s"`
	OutMsgsPerS float64 `json:"out_msgs_per_s"`
	PubsPerS    float64 `json:"pubs_per_s"`
	RecvPerS    float64 `json:"recv_per_s"`
	ReqsPerS    float64 `json:"reqs_per_s"`
	ReqErrors   int64   `json:"req_errors"`
	LatP50us    float64 `json:"lat_p50_us"`
	LatP90us    float64 `json:"lat_p90_us"`
	LatP99us    float64 `json:"lat_p99_us"`
	LatP999us   float64 `json:"lat_p999_us"`
	LatMaxus    float64 `json:"lat_max_us"`

	WchurnPerS     float64 `json:"wchurn_per_s"`
	LchurnPerS     float64 `json:"lchurn_per_s"`
	CchurnPerS     float64 `json:"cchurn_per_s"`
	CchurnError    int64   `json:"cchurn_errors"`
	SubChangesPerS float64 `json:"sub_changes_per_s"` // inserts + removes applied by the server

	ServerCPUPct  float64 `json:"server_cpu_pct"`
	HarnessCPUPct float64 `json:"harness_cpu_pct"`
	Bound         string  `json:"bound"` // see classifyBound
	MatchesPerS   float64 `json:"matches_per_s"`
	HitRate       float64 `json:"hit_rate"`
	CacheEntries  uint32  `json:"cache_entries_end"`
	SlowConsumers int64   `json:"slow_consumers"`

	ProbeIters     int64 `json:"probe_iters"`
	ProbeMissed    int64 `json:"probe_missed"`
	ProbeStale     int64 `json:"probe_stale"`
	ProbeErrors    int64 `json:"probe_errors"`
	DeliveryMissed int64 `json:"delivery_missing"`

	Series []sample `json:"series,omitempty"`
}

// sample is one interval of the time series.
type sample struct {
	T              float64 `json:"t"` // seconds since the window started, at the end of the interval
	Phase          string  `json:"phase,omitempty"`
	InMsgsPerS     float64 `json:"in_msgs_per_s"`
	PubsPerS       float64 `json:"pubs_per_s"`
	RecvPerS       float64 `json:"recv_per_s"`
	ReqsPerS       float64 `json:"reqs_per_s"`
	SubChangesPerS float64 `json:"sub_changes_per_s"`
	HitRate        float64 `json:"hit_rate"`
	ServerCPUPct   float64 `json:"server_cpu_pct"`
}

// counters are cumulative; the window is the difference of two snapshots.
type counters struct {
	pubs, recv, reqs, reqErr, wchurn, lchurn, cchurn, cchurnErr atomic.Int64
}

var (
	cnt       counters
	stop      atomic.Bool
	measuring atomic.Bool
	phaseB    atomic.Bool
	// stopping is set when the harness is interrupted. The server is then
	// shutting down, so the probe stops judging deliveries.
	stopping atomic.Bool
	payload  []byte
)

// hostile reports whether churn and new subjects are on: always without
// phases, and in phase B with them.
var phaseLiteralAlways = flag.Bool("phase-literal-always", false, "keep literal churn active in both phases")

func hostile() bool { return *phase == 0 || phaseB.Load() }

func phaseName() string {
	switch {
	case *phase == 0:
		return ""
	case phaseB.Load():
		return "B"
	}
	return "A"
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "summarize":
			summarize(os.Args[2:])
			return
		case "csv":
			writeCSV(os.Args[2:])
			return
		}
	}
	flag.Parse()
	payload = make([]byte, *payloadSz)

	srv, err := startServer()
	if err != nil {
		fatalf("start server: %v", err)
	}
	defer srv.kill()
	url := fmt.Sprintf("nats://127.0.0.1:%d", *port)
	addr := fmt.Sprintf("127.0.0.1:%d", *port)

	var wg sync.WaitGroup
	var lat latencies
	switch *traffic {
	case "reqrep":
		startReqRep(url, &wg, &lat)
	case "pub":
		startSubscribers(url)
		startPub(url, &wg)
	case "js":
		startJS(url, &wg, &lat)
	case "mqtt":
		startSubscribers(url)
		startMQTT(fmt.Sprintf("127.0.0.1:%d", *mqttPort), &wg, &lat)
	case "none":
	default:
		fatalf("unknown traffic %q", *traffic)
	}
	startChurn(url, addr, &wg)
	var pr probeStats
	if *probeRate > 0 {
		pnc := connect(url)
		defer pnc.Close()
		wg.Add(1)
		go func() { defer wg.Done(); probe(addr, pnc, *probeRate, &pr) }()
	}

	time.Sleep(*warmup)
	a := snapshot(srv)
 emitBoundary("start", a)
	measuring.Store(true)
	// Phases start with A at the start of the window; warm-up is phase A.
	windowDone := make(chan struct{})
	phaseDone := make(chan struct{})
	go func() {
		defer close(phaseDone)
		if *phase == 0 { return }
		timer := time.NewTicker(*phase)
		defer timer.Stop()
		for elapsed := *phase; elapsed < *dur; elapsed += *phase {
			select {
			case <-timer.C:
				boundary := snapshot(srv)
				phaseB.Store(!phaseB.Load())
				emitBoundary("switch", boundary)
			case <-windowDone:
				return
			}
		}
	}()

	var series []sample
	seriesDone := make(chan struct{})
	if *interval > 0 {
		go func() {
			defer close(seriesDone)
			series = sampleSeries(srv, a, windowDone)
		}()
	} else {
		close(seriesDone)
	}
	time.Sleep(*dur)
	measuring.Store(false)
	close(windowDone)
 <-phaseDone
 b := snapshot(srv)
 emitBoundary("end", b)
	<-seriesDone
	stop.Store(true)

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(*reqTimeout + 10*time.Second):
		fmt.Fprintln(os.Stderr, "harness: workers did not stop in time")
	}
	missing := drainDelivery()

	r := buildResult(a, b, &lat, &pr, missing)
	r.Series = series
	out, _ := json.Marshal(r)
	fmt.Println(string(out))
}

// sampleSeries records one sample per interval until done. The phase of a
// sample is the phase at its end.
func sampleSeries(srv *server, start snap, done chan struct{}) []sample {
	var out []sample
	t := time.NewTicker(*interval)
	defer t.Stop()
	prev := start
	for {
		select {
		case <-done:
			return out
		case <-t.C:
		}
		cur := snapshot(srv)
		w := cur.wall.Sub(prev.wall).Seconds()
		per := func(x, y int64) float64 { return float64(y-x) / w }
		s := sample{
			T: cur.wall.Sub(start.wall).Seconds(), Phase: phaseName(),
			InMsgsPerS: per(prev.inMsgs, cur.inMsgs), PubsPerS: per(prev.pubs, cur.pubs),
			RecvPerS: per(prev.recv, cur.recv), ReqsPerS: per(prev.reqs, cur.reqs),
			SubChangesPerS: float64(cur.subChanges-prev.subChanges) / w,
			ServerCPUPct:   100 * (cur.srvCPU - prev.srvCPU) / w,
		}
		if dm := cur.matches - prev.matches; dm > 0 {
			s.HitRate = (cur.hits - prev.hits) / float64(dm)
		}
		out = append(out, s)
		prev = cur
	}
}

func buildResult(a, b snap, lat *latencies, pr *probeStats, missing int64) result {
	w := b.wall.Sub(a.wall).Seconds()
	per := func(x, y int64) float64 { return float64(y-x) / w }
	args := map[string]string{}
	flag.VisitAll(func(f *flag.Flag) { args[f.Name] = f.Value.String() })
	r := result{
		Time: time.Now().Format(time.RFC3339), Label: *label, Config: *config, Rep: *rep,
		Bin: *bin, Env: *envFlags, NoCache: *noCache, Args: args,
		Host: hostInfo(), HarnessGo: runtime.Version(), WindowSecs: w,

		InMsgsPerS: per(a.inMsgs, b.inMsgs), OutMsgsPerS: per(a.outMsgs, b.outMsgs),
		PubsPerS: per(a.pubs, b.pubs), RecvPerS: per(a.recv, b.recv),
		ReqsPerS: per(a.reqs, b.reqs), ReqErrors: b.reqErr - a.reqErr,
		WchurnPerS: per(a.wchurn, b.wchurn), LchurnPerS: per(a.lchurn, b.lchurn),
		CchurnPerS: per(a.cchurn, b.cchurn), CchurnError: b.cchurnErr - a.cchurnErr,
		SubChangesPerS: float64(b.subChanges-a.subChanges) / w,

		ServerCPUPct:  100 * (b.srvCPU - a.srvCPU) / w,
		HarnessCPUPct: 100 * (b.selfCPU - a.selfCPU) / w,
		MatchesPerS:   float64(b.matches-a.matches) / w,
		CacheEntries:  b.cacheEntries,
		SlowConsumers: b.slow - a.slow,

		ProbeIters: pr.iters.Load(), ProbeMissed: pr.missed.Load(),
		ProbeStale: pr.stale.Load(), ProbeErrors: pr.errors.Load(),
		DeliveryMissed: missing,
	}
	if dm := b.matches - a.matches; dm > 0 {
		r.HitRate = (b.hits - a.hits) / float64(dm)
	}
	r.LatP50us, r.LatP90us, r.LatP99us, r.LatP999us, r.LatMaxus = lat.percentiles()
	r.Bound = classifyBound(r.ServerCPUPct, r.HarnessCPUPct, *procs)
	return r
}

// classifyBound names what limited a run: "server" if the server used at
// least 90% of its cores, "client" if the harness used at least 3 cores, and
// otherwise "neither". Neither side saturated usually means waiting rather
// than computing: in stock with one-time subjects the server used 1.8 of 4
// cores and the harness 0.6, consistent with contention on the shared cache
// lock, so such a run is not client-bound.
func classifyBound(serverPct, harnessPct float64, procs int) string {
	cores := procs
	if cores <= 0 {
		cores = runtime.NumCPU()
	}
	switch {
	case serverPct >= 90*float64(cores):
		return "server"
	case harnessPct >= 300:
		return "client"
	}
	return "neither"
}

// latencies collects request round trips inside the measurement window.
type latencies struct {
	mu  sync.Mutex
	all []time.Duration
}

func (l *latencies) add(d []time.Duration) {
	l.mu.Lock()
	l.all = append(l.all, d...)
	l.mu.Unlock()
}

func (l *latencies) percentiles() (p50, p90, p99, p999, max float64) {
	if len(l.all) == 0 {
		return
	}
	sort.Slice(l.all, func(i, j int) bool { return l.all[i] < l.all[j] })
	at := func(q float64) float64 {
		i := int(q * float64(len(l.all)-1))
		return float64(l.all[i]) / 1e3
	}
	return at(0.50), at(0.90), at(0.99), at(0.999), at(1)
}

// snap is the state at one edge of the measurement window.
type snap struct {
	wall                                                        time.Time
	pubs, recv, reqs, reqErr, wchurn, lchurn, cchurn, cchurnErr int64
	inMsgs, outMsgs, slow                                       int64
	matches, subChanges                                         uint64
	hits                                                        float64
	cacheEntries                                                uint32
	srvCPU, selfCPU                                             float64
}

func snapshot(srv *server) snap {
	srv.alive()
	s := snap{wall: time.Now()}
	s.pubs, s.recv, s.reqs, s.reqErr = cnt.pubs.Load(), cnt.recv.Load(), cnt.reqs.Load(), cnt.reqErr.Load()
	s.wchurn, s.lchurn, s.cchurn, s.cchurnErr = cnt.wchurn.Load(), cnt.lchurn.Load(), cnt.cchurn.Load(), cnt.cchurnErr.Load()
	v := srv.varz()
	s.inMsgs, s.outMsgs, s.slow = v.InMsgs, v.OutMsgs, v.SlowConsumers
	z := srv.subsz()
	s.matches, s.cacheEntries = z.NumLookups, z.NumCache
	s.subChanges = z.NumInserts + z.NumRemoves
	s.hits = float64(z.NumHits)
	s.srvCPU = srv.cpuSeconds()
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	s.selfCPU = tv(ru.Utime) + tv(ru.Stime)
	raw, _ := json.Marshal(map[string]any{"time": s.wall, "inbound": s.inMsgs, "cpu_seconds": s.srvCPU, "lookups": z.NumLookups, "hits": z.NumHits, "candidates": z.NumCandidates, "wildcard_changes": z.NumWildcardUpdates, "sub_changes": s.subChanges, "phase": phaseName(), "wchurn_pairs": s.wchurn, "lchurn_pairs": s.lchurn})
 fmt.Fprintln(os.Stderr, string(raw))
 return s
}

func tv(t syscall.Timeval) float64 { return float64(t.Sec) + float64(t.Usec)/1e6 }

func connect(url string, opts ...nats.Option) *nats.Conn {
	opts = append(opts, nats.MaxReconnects(0))
	nc, err := nats.Connect(url, opts...)
	if err != nil {
		fatalf("connect: %v", err)
	}
	return nc
}

func hostInfo() string {
	cpu, _ := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output()
	return fmt.Sprintf("%s, %d cores, %s/%s", strings.TrimSpace(string(cpu)), runtime.NumCPU(), runtime.GOOS, runtime.GOARCH)
}

func fatalf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "harness: "+format+"\n", a...)
	os.Exit(1)
}

func emitBoundary(kind string, s snap) {
 raw, _ := json.Marshal(map[string]any{"boundary": kind, "time": s.wall, "phase": phaseName(), "inbound": s.inMsgs, "cpu": s.srvCPU, "lookups": s.matches, "hits": s.hits, "changes": s.subChanges, "literal_pairs": s.lchurn, "wild_pairs": s.wchurn})
 fmt.Fprintln(os.Stderr, string(raw))
}
