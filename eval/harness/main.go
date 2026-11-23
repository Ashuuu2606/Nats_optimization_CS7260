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
	procs    = flag.Int("procs", 4, "GOMAXPROCS of the server (0 = all cores, or all of -servercpus)")

	// Pinning (Linux). The server is started under taskset on the first
	// -procs CPUs of -servercpus. The harness itself is pinned by whoever
	// starts it (eval/matrix.sh runs it under taskset -c $CLIENT_CPUS);
	// -clientcpus only records that list and sizes the "client" bound.
	serverCPUs = flag.String("servercpus", "", "Linux: CPU list the server is pinned to, e.g. 0-7; it uses the first -procs of them")
	clientCPUs = flag.String("clientcpus", "", "Linux: CPU list the harness was pinned to, for the record and the bound")
	port       = flag.Int("port", 4333, "client port")
	mport      = flag.Int("mport", 8333, "monitoring port")
	srvLog     = flag.String("log", "", "server log file (default: discarded)")

	// Profiles. Profiling slows the server, so eval/matrix.sh profiles in a
	// separate pass whose runs are not part of the measured results.
	pprofDir  = flag.String("pprof", "", "if set, save the server's CPU profile over the window and heap and allocs profiles at its end to this directory")
	pprofPort = flag.Int("pport", 6333, "server profiling port, used with -pprof")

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
	Time     string            `json:"time"`
	Label    string            `json:"label"`
	Config   string            `json:"config"`
	Rep      int               `json:"rep"`
	Bin      string            `json:"bin"`
	Env      string            `json:"env"`
	NoCache  bool              `json:"nocache"`
	Args     map[string]string `json:"args"`
	Host     string            `json:"host"`
	CPUModel string            `json:"cpu_model"`
	Hostname string            `json:"hostname"`
	// CPUs each process was allowed to run on, read from /proc (Linux):
	// shows whether pinning took effect.
	ServerCPUsAllowed  string  `json:"server_cpus_allowed,omitempty"`
	HarnessCPUsAllowed string  `json:"harness_cpus_allowed,omitempty"`
	HarnessGo          string  `json:"harness_go"`
	WindowSecs         float64 `json:"window_s"`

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
	// HitRate is hits / lookups from Part A's counters, or for binaries
	// without them (stock) the stock cache_hit_rate, which also counts
	// interest-check hits and can exceed one; HitRateSrc says which.
	HitRate       float64 `json:"hit_rate"`
	HitRateSrc    string  `json:"hit_rate_src"` // "lookups" | "stock"
	CacheEntries  uint32  `json:"cache_entries_end"`
	SlowConsumers int64   `json:"slow_consumers"`

	// Part A's cache counters as rates (0 for stock binaries).
	LookupsPerS           float64 `json:"lookups_per_s"`
	StoresPerS            float64 `json:"stores_per_s"`
	WildcardUpdatesPerS   float64 `json:"wildcard_updates_per_s"`
	WildcardMatchesPerS   float64 `json:"wildcard_matches_per_s"`
	CandidatesCheckedPerS float64 `json:"candidates_checked_per_s"`
	EvictionsPerS         float64 `json:"evictions_per_s"`

	// Cost per operation, an operation being the unit of the headline
	// throughput (request, acknowledged publish or ingested message), and
	// per message the server took in.
	ServerCPUnsPerOp    float64 `json:"server_cpu_ns_per_op"`
	ServerCPUnsPerInMsg float64 `json:"server_cpu_ns_per_in_msg"`
	AllocBytesPerOp     float64 `json:"alloc_bytes_per_op"`
	MallocsPerOp        float64 `json:"mallocs_per_op"`
	GCsPerS             float64 `json:"gcs_per_s"`
	ServerRSSMiB        float64 `json:"server_rss_mib"`  // at the end of the window
	ServerHeapMiB       float64 `json:"server_heap_mib"` // live heap at the end of the window

	ProbeOn bool   `json:"probe_on"`
	Pprof   string `json:"pprof,omitempty"` // profile file prefix, for profiled runs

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
	prefix := ""
	profDone := make(chan struct{})
	if *pprofDir != "" {
		if err := os.MkdirAll(*pprofDir, 0o755); err != nil {
			fatalf("%v", err)
		}
		prefix = fileSafe(*label + "_" + *config + "_rep" + fmt.Sprint(*rep))
		secs := int(dur.Seconds())
		if secs < 1 {
			secs = 1
		}
		go func() {
			defer close(profDone)
			srv.profile(fmt.Sprintf("/debug/pprof/profile?seconds=%d", secs), prefix+"_cpu.pb.gz")
		}()
	} else {
		close(profDone)
	}
	a := snapshot(srv)
	measuring.Store(true)
	// Phases start with A at the start of the window; warm-up is phase A.
	windowDone := make(chan struct{})
	if *phase > 0 {
		go func() {
			t := time.NewTicker(*phase)
			defer t.Stop()
			for {
				select {
				case <-t.C:
					phaseB.Store(!phaseB.Load())
				case <-windowDone:
					return
				}
			}
		}()
	}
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
	b := snapshot(srv)
	<-seriesDone
	if *pprofDir != "" {
		<-profDone
		srv.profile("/debug/pprof/heap", prefix+"_heap.pb.gz")
		srv.profile("/debug/pprof/allocs", prefix+"_allocs.pb.gz")
	}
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
	r.Pprof = prefix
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
		s.HitRate, _ = hitRate(prev, cur)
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
		DeliveryMissed: missing, ProbeOn: *probeRate > 0,

		LookupsPerS:           float64(b.lookups-a.lookups) / w,
		StoresPerS:            float64(b.stores-a.stores) / w,
		WildcardUpdatesPerS:   float64(b.wcUpdates-a.wcUpdates) / w,
		WildcardMatchesPerS:   float64(b.wcMatches-a.wcMatches) / w,
		CandidatesCheckedPerS: float64(b.candidates-a.candidates) / w,
		EvictionsPerS:         float64(b.evictions-a.evictions) / w,

		GCsPerS:       float64(b.numGC-a.numGC) / w,
		ServerRSSMiB:  float64(b.rss) / (1 << 20),
		ServerHeapMiB: float64(b.heap) / (1 << 20),
	}
	r.HitRate, r.HitRateSrc = hitRate(a, b)
	r.LatP50us, r.LatP90us, r.LatP99us, r.LatP999us, r.LatMaxus = lat.percentiles()
	r.Bound = classifyBound(r.ServerCPUPct, r.HarnessCPUPct, serverCores(*procs, *serverCPUs), clientCores(*clientCPUs))
	r.CPUModel = cpuModel()
	r.Hostname, _ = os.Hostname()
	if runtime.GOOS == "linux" {
		r.ServerCPUsAllowed = srvAllowed
		r.HarnessCPUsAllowed = cpusAllowed("self")
	}
	thr, _, _ := throughput(args)
	if ops := thr(r) * w; ops > 0 {
		r.ServerCPUnsPerOp = (b.srvCPU - a.srvCPU) * 1e9 / ops
		r.AllocBytesPerOp = float64(b.totalAlloc-a.totalAlloc) / ops
		r.MallocsPerOp = float64(b.mallocs-a.mallocs) / ops
	}
	if in := b.inMsgs - a.inMsgs; in > 0 {
		r.ServerCPUnsPerInMsg = (b.srvCPU - a.srvCPU) * 1e9 / float64(in)
	}
	return r
}

// hitRate is the cache hit rate between two snapshots: hits / lookups from
// Part A's counters when the server has them, as docs/part-a.md recommends,
// and otherwise (stock) the stock cache_hit_rate, which divides hits from
// both Match and interest checks by Match calls only.
func hitRate(a, b snap) (float64, string) {
	if b.hasLookups {
		if dl := b.lookups - a.lookups; dl > 0 {
			return float64(b.hits-a.hits) / float64(dl), "lookups"
		}
		return 0, "lookups"
	}
	if dm := b.matches - a.matches; dm > 0 {
		return (b.stockHits - a.stockHits) / float64(dm), "stock"
	}
	return 0, "stock"
}

// fileSafe replaces characters that are awkward in file names.
func fileSafe(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', ' ', ':', '*', '>', '|':
			return '_'
		}
		return r
	}, s)
}

// classifyBound names what limited a run: "server" if the server used at
// least 90% of its cores, "client" if the harness used at least 90% of the
// cores it is pinned to (or, unpinned, at least 3 cores), and otherwise
// "neither". Neither side saturated usually means waiting rather
// than computing: in stock with one-time subjects the server used 1.8 of 4
// cores and the harness 0.6, consistent with contention on the shared cache
// lock, so such a run is not client-bound.
func classifyBound(serverPct, harnessPct float64, srvCores, cliCores int) string {
	clientLimit := 300.0
	if cliCores > 0 {
		clientLimit = 90 * float64(cliCores)
	}
	switch {
	case serverPct >= 90*float64(srvCores):
		return "server"
	case harnessPct >= clientLimit:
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
	inMsgs, outMsgs, slow, rss                                  int64
	matches, subChanges                                         uint64
	stockHits                                                   float64
	cacheEntries                                                uint32
	srvCPU, selfCPU                                             float64

	// Part A's counters; hasLookups is false for stock binaries.
	hasLookups                                                         bool
	lookups, hits, stores, wcUpdates, wcMatches, candidates, evictions uint64

	totalAlloc, mallocs, heap uint64
	numGC                     uint32
}

func snapshot(srv *server) snap {
	srv.alive()
	s := snap{wall: time.Now()}
	s.pubs, s.recv, s.reqs, s.reqErr = cnt.pubs.Load(), cnt.recv.Load(), cnt.reqs.Load(), cnt.reqErr.Load()
	s.wchurn, s.lchurn, s.cchurn, s.cchurnErr = cnt.wchurn.Load(), cnt.lchurn.Load(), cnt.cchurn.Load(), cnt.cchurnErr.Load()
	v := srv.varz()
	s.inMsgs, s.outMsgs, s.slow, s.rss = v.InMsgs, v.OutMsgs, v.SlowConsumers, v.Mem
	z := srv.subsz()
	s.matches, s.cacheEntries = z.NumMatches, z.NumCache
	s.subChanges = z.NumInserts + z.NumRemoves
	s.stockHits = z.CacheHitRate * float64(z.NumMatches)
	if z.NumLookups != nil {
		s.hasLookups, s.lookups, s.hits = true, *z.NumLookups, z.NumHits
		s.stores, s.wcUpdates, s.wcMatches = z.NumStores, z.NumWildcardUpdates, z.NumWildcardMatches
		s.candidates, s.evictions = z.NumCandidatesChecked, z.NumEvictions
	}
	m := srv.memstats()
	s.totalAlloc, s.mallocs, s.heap, s.numGC = m.TotalAlloc, m.Mallocs, m.HeapAlloc, m.NumGC
	s.srvCPU = srv.cpuSeconds()
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	s.selfCPU = tv(ru.Utime) + tv(ru.Stime)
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
	return fmt.Sprintf("%s, %d cores, %s/%s", cpuModel(), runtime.NumCPU(), runtime.GOOS, runtime.GOARCH)
}

func fatalf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "harness: "+format+"\n", a...)
	os.Exit(1)
}
