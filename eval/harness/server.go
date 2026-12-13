package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// srvAllowed is the CPU list the server may run on, read once it is up.
var srvAllowed string

// server is a nats-server child process.
type server struct {
	cmd    *exec.Cmd
	dir    string
	exited chan struct{}
	once   sync.Once
}

func startServer() (*server, error) {
	// A server left over from an earlier run would answer the health check
	// and silently be measured instead of this one.
	ports := []int{*port, *mport}
	if *traffic == "mqtt" {
		ports = append(ports, *mqttPort)
	}
	if *pprofDir != "" {
		ports = append(ports, *pprofPort)
	}
	for _, p := range ports {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err != nil {
			return nil, fmt.Errorf("port %d is in use (a leftover nats-server? try: pkill -f eval/bin/nats-server): %v", p, err)
		}
		l.Close()
	}
	dir, err := os.MkdirTemp("", "harness")
	if err != nil {
		return nil, err
	}
	conf := filepath.Join(dir, "server.conf")
	if err := os.WriteFile(conf, []byte(serverConf(dir)), 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command(*bin, "-c", conf)
	if cpus := pinnedServerCPUs(); cpus != nil {
		// taskset execs the server in place, so the PID stays the server's.
		cmd = exec.Command("taskset", "-c", cpuListString(cpus), *bin, "-c", conf)
	}
	cmd.Env = serverEnv()
	if *srvLog != "" {
		f, err := os.Create(*srvLog)
		if err != nil {
			return nil, err
		}
		cmd.Stdout, cmd.Stderr = f, f
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &server{cmd: cmd, dir: dir}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	s.exited = exited
	// Stop the server if the harness is interrupted or its output pipe
	// closes, so no server outlives its run.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGHUP)
	go func() {
		<-sig
		stopping.Store(true)
		s.kill()
		os.Exit(1)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			return nil, fmt.Errorf("server exited during startup (see -log)")
		default:
		}
		if resp, err := http.Get(s.mon("/healthz")); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				srvAllowed = cpusAllowed(strconv.Itoa(cmd.Process.Pid))
				if want := pinnedServerCPUs(); want != nil {
					if got, _ := parseCPUList(srvAllowed); cpuListString(got) != cpuListString(want) {
						s.kill()
						return nil, fmt.Errorf("server pinned to %q, want %s", srvAllowed, cpuListString(want))
					}
				}
				return s, nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	s.kill()
	return nil, fmt.Errorf("server not healthy after 10s")
}

// serverConf is the server configuration: JetStream for js and mqtt traffic
// (MQTT requires it and a server name), the MQTT listener for mqtt traffic.
func serverConf(dir string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "server_name: harness\nlisten: \"127.0.0.1:%d\"\nhttp: \"127.0.0.1:%d\"\n", *port, *mport)
	if *noCache {
		b.WriteString("no_sublist_cache: true\n")
	}
	if *pprofDir != "" {
		fmt.Fprintf(&b, "prof_port: %d\n", *pprofPort)
	}
	if *traffic == "js" || *traffic == "mqtt" {
		fmt.Fprintf(&b, "jetstream { store_dir: %q, max_memory_store: 4GB }\n", filepath.Join(dir, "js"))
	}
	if *traffic == "mqtt" {
		fmt.Fprintf(&b, "mqtt { listen: \"127.0.0.1:%d\" }\n", *mqttPort)
	}
	if *accounts {
		// Connections without credentials (the main workload, churn, the
		// probe's raw protocol) land in A; account B's connect as b.
		b.WriteString("accounts {\n  A: { users: [ { user: a, password: a } ] }\n  B: { users: [ { user: b, password: b } ] }\n}\nno_auth_user: a\n")
	}
	return b.String()
}

// serverEnv is the harness environment without any cache switch or
// GOMAXPROCS, plus the requested ones, so a stray variable in the shell
// cannot leak into a run.
func serverEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "NATS_SLC") || strings.HasPrefix(kv, "GOMAXPROCS=") {
			continue
		}
		env = append(env, kv)
	}
	if cpus := pinnedServerCPUs(); cpus != nil {
		env = append(env, "GOMAXPROCS="+strconv.Itoa(len(cpus)))
	} else if *procs > 0 {
		env = append(env, "GOMAXPROCS="+strconv.Itoa(*procs))
	}
	for _, kv := range strings.Split(*envFlags, ",") {
		if kv = strings.TrimSpace(kv); kv != "" {
			if !strings.HasPrefix(kv, "NATS_SLC") {
				fatalf("-env accepts only NATS_SLC_* switches, got %q", kv)
			}
			env = append(env, kv)
		}
	}
	return env
}

func (s *server) kill() {
	s.once.Do(func() {
		s.cmd.Process.Signal(os.Interrupt)
		select {
		case <-s.exited:
		case <-time.After(5 * time.Second):
			s.cmd.Process.Kill()
			<-s.exited
		}
		os.RemoveAll(s.dir)
	})
}

// alive fails the run if the server has exited, e.g. crashed under load.
func (s *server) alive() {
	select {
	case <-s.exited:
		fatalf("server exited during the run (see -log)")
	default:
	}
}

func (s *server) mon(path string) string {
	return fmt.Sprintf("http://127.0.0.1:%d%s", *mport, path)
}

type varz struct {
	InMsgs        int64 `json:"in_msgs"`
	OutMsgs       int64 `json:"out_msgs"`
	SlowConsumers int64 `json:"slow_consumers"`
	Mem           int64 `json:"mem"` // resident set size, bytes
}

// subsz holds the stock /subsz fields and Part A's cache counters, which are
// summed over accounts. Stock binaries lack the Part A fields (HasLookups
// false).
type subsz struct {
	NumCache     uint32  `json:"num_cache"`
	NumInserts   uint64  `json:"num_inserts"`
	NumRemoves   uint64  `json:"num_removes"`
	NumMatches   uint64  `json:"num_matches"`
	CacheHitRate float64 `json:"cache_hit_rate"`

	NumLookups           *uint64 `json:"num_lookups"`
	NumHits              uint64  `json:"num_hits"`
	NumStores            uint64  `json:"num_stores"`
	NumWildcardUpdates   uint64  `json:"num_wildcard_updates"`
	NumCandidatesChecked uint64  `json:"num_candidates_checked"`
	NumWildcardMatches   uint64  `json:"num_wildcard_matches"`
	NumEvictions         uint64  `json:"num_evictions"`
	NumWriteLocks        uint64  `json:"num_write_locks"`
	WriteLockWaitNanos   uint64  `json:"write_lock_wait_ns"`
	WriteLockHeldNanos   uint64  `json:"write_lock_held_ns"`
}

// memstats is the part of the server's Go runtime statistics, served by
// expvar at /debug/vars on the monitoring port, that the harness records.
type memstats struct {
	TotalAlloc uint64 `json:"TotalAlloc"`
	Mallocs    uint64 `json:"Mallocs"`
	HeapAlloc  uint64 `json:"HeapAlloc"`
	NumGC      uint32 `json:"NumGC"`
}

func (s *server) varz() (v varz) {
	s.get("/varz", &v)
	return
}

func (s *server) subsz() (z subsz) {
	s.get("/subsz", &z)
	return
}

// accStat is one account's message counts from /accstatz: Received are the
// messages the server took in from the account's clients.
type accStat struct {
	Account  string `json:"acc"`
	Received struct {
		Msgs int64 `json:"msgs"`
	} `json:"received"`
	Sent struct {
		Msgs int64 `json:"msgs"`
	} `json:"sent"`
}

func (s *server) accstatz() map[string]accStat {
	var v struct {
		Accounts []accStat `json:"account_statz"`
	}
	s.get("/accstatz?unused=1", &v)
	out := map[string]accStat{}
	for _, a := range v.Accounts {
		out[a.Account] = a
	}
	return out
}

// accountSublist is one account's sublist statistics from /accountz, with
// Part A's counters for Part A binaries.
func (s *server) accountSublist(acc string) subsz {
	var v struct {
		Account struct {
			Sublist *subsz `json:"sublist_stats"`
		} `json:"account_detail"`
	}
	s.get("/accountz?acc="+acc, &v)
	if v.Account.Sublist == nil {
		fatalf("monitor /accountz?acc=%s: no sublist_stats", acc)
	}
	return *v.Account.Sublist
}

func (s *server) memstats() memstats {
	var v struct {
		Memstats memstats `json:"memstats"`
	}
	s.get("/debug/vars", &v)
	return v.Memstats
}

// profile fetches a pprof profile from the server's profiling port into
// <pprofDir>/<name>.
func (s *server) profile(path, name string) {
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s", *pprofPort, path))
	if err != nil {
		fmt.Fprintf(os.Stderr, "harness: profile %s: %v\n", path, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "harness: profile %s: %s\n", path, resp.Status)
		return
	}
	f, err := os.Create(filepath.Join(*pprofDir, name))
	if err != nil {
		fmt.Fprintf(os.Stderr, "harness: profile %s: %v\n", path, err)
		return
	}
	defer f.Close()
	io.Copy(f, resp.Body)
}

func (s *server) get(path string, v any) {
	resp, err := http.Get(s.mon(path))
	if err != nil {
		fatalf("monitor %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(b, v); err != nil {
		fatalf("monitor %s: %v", path, err)
	}
}

// cpuSeconds is the server's user plus system CPU time so far: from /proc on
// Linux, else from ps (macOS formats [[DD-]HH:]MM:SS.ss).
func (s *server) cpuSeconds() float64 {
	if v, ok := procCPUSeconds(s.cmd.Process.Pid); ok {
		return v
	}
	out, err := exec.Command("ps", "-o", "time=", "-p", strconv.Itoa(s.cmd.Process.Pid)).Output()
	if err != nil {
		fatalf("ps: %v", err)
	}
	f := strings.TrimSpace(string(out))
	days := 0.0
	if i := strings.Index(f, "-"); i >= 0 {
		days, _ = strconv.ParseFloat(f[:i], 64)
		f = f[i+1:]
	}
	secs, mult := 0.0, 1.0
	parts := strings.Split(f, ":")
	for i := len(parts) - 1; i >= 0; i-- {
		v, _ := strconv.ParseFloat(parts[i], 64)
		secs += v * mult
		mult *= 60
	}
	return secs + days*86400
}
