package server

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

type cacheBenchServerInfo struct {
	URL         string `json:"url"`
	PID         int    `json:"server_pid"`
	CPUsAllowed string `json:"server_cpus_allowed"`
	Procs       int    `json:"server_gomaxprocs"`
}

// TestCacheServerChurnProcess hosts only the server in a child test process.
// Closing its stdin stops it, including when the client process exits early.
func TestCacheServerChurnProcess(t *testing.T) {
	if os.Getenv("NATS_CACHE_BENCH_HELPER") != "1" {
		t.Skip("helper for BenchmarkCacheServerChurn's separate-process mode")
	}
	s := RunServer(DefaultOptions())
	defer s.Shutdown()
	info := cacheBenchServerInfo{
		URL: s.ClientURL(), PID: os.Getpid(),
		CPUsAllowed: cacheBenchAllowedCPUs(), Procs: runtime.GOMAXPROCS(0),
	}
	if err := json.NewEncoder(os.Stdout).Encode(info); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

// cacheServerChurnURL leaves the original in-process benchmark available.
// PACE enables the child server and supplies disjoint physical CPU lists.
func cacheServerChurnURL(b testing.TB, env map[string]string) string {
	b.Helper()
	if os.Getenv("NATS_CACHE_BENCH_PROCESS") != "1" {
		s := RunServer(DefaultOptions())
		b.Cleanup(s.Shutdown)
		return s.ClientURL()
	}
	serverCPUs, clientCPUs := os.Getenv("SERVER_CPUS"), os.Getenv("CLIENT_CPUS")
	var serverSet map[int]bool
	if serverCPUs != "" || clientCPUs != "" {
		if runtime.GOOS != "linux" || serverCPUs == "" || clientCPUs == "" {
			b.Fatal("pinning requires Linux and both SERVER_CPUS and CLIENT_CPUS")
		}
		var err error
		serverSet, err = cacheBenchCPUSet(serverCPUs)
		if err != nil {
			b.Fatal(err)
		}
		clientSet, err := cacheBenchCPUSet(clientCPUs)
		if err != nil {
			b.Fatal(err)
		}
		for cpu := range serverSet {
			if clientSet[cpu] {
				b.Fatalf("server and client CPU lists overlap at CPU %d", cpu)
			}
		}
		actual, err := cacheBenchCPUSet(cacheBenchAllowedCPUs())
		if err != nil || !maps.Equal(clientSet, actual) {
			b.Fatalf("benchmark client affinity is %q, want %q", cacheBenchAllowedCPUs(), clientCPUs)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		b.Fatal(err)
	}
	args := []string{exe, "-test.run=^TestCacheServerChurnProcess$", "-test.timeout=0"}
	if serverCPUs != "" {
		args = append([]string{"taskset", "-c", serverCPUs}, args...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	// Explicitly forward only this configuration's cache switches. In
	// particular, an adaptive policy in the shell must not affect these runs.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "NATS_SLC_") && !strings.HasPrefix(kv, "NATS_CACHE_BENCH_HELPER=") &&
			!(serverCPUs != "" && strings.HasPrefix(kv, "GOMAXPROCS=")) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	cmd.Env = append(cmd.Env, "NATS_CACHE_BENCH_HELPER=1")
	if serverCPUs != "" {
		cmd.Env = append(cmd.Env, "GOMAXPROCS="+strconv.Itoa(len(serverSet)))
	}
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		b.Fatal(err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		b.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		b.Fatal(err)
	}
	exited := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(exited) }()
	b.Cleanup(func() {
		stdin.Close()
		select {
		case <-exited:
			if waitErr != nil {
				b.Errorf("benchmark server exited: %v", waitErr)
			}
		case <-time.After(5 * time.Second):
			cmd.Process.Kill()
			<-exited
			b.Error("benchmark server did not stop after closing its stdin")
		}
	})
	var info cacheBenchServerInfo
	ready := make(chan error, 1)
	go func() {
		ready <- json.NewDecoder(stdout).Decode(&info)
		// The test runner writes PASS when the helper returns. Keep draining
		// stdout so it can exit and be reaped during cleanup.
		io.Copy(io.Discard, stdout)
	}()
	select {
	case err := <-ready:
		if err != nil {
			b.Fatalf("reading benchmark server readiness: %v", err)
		}
	case <-time.After(10 * time.Second):
		b.Fatal("benchmark server did not become ready within 10 seconds")
	}
	if serverCPUs != "" {
		actual, err := cacheBenchCPUSet(info.CPUsAllowed)
		if err != nil || !maps.Equal(serverSet, actual) || info.Procs != len(serverSet) {
			b.Fatalf("server affinity/procs = %q/%d, want %q/%d", info.CPUsAllowed, info.Procs, serverCPUs, len(serverSet))
		}
	}
	record := struct {
		cacheBenchServerInfo
		Benchmark   string `json:"benchmark"`
		ClientCPUs  string `json:"client_cpus_allowed"`
		ClientProcs int    `json:"client_gomaxprocs"`
	}{info, b.Name(), cacheBenchAllowedCPUs(), runtime.GOMAXPROCS(0)}
	data, err := json.Marshal(record)
	if err != nil {
		b.Fatal(err)
	}
	// Let testing place the log after the result row so affinity records
	// cannot interrupt a benchmark line consumed by benchstat.
	b.Logf("# cache-bench %s", data)
	return info.URL
}

func cacheBenchAllowedCPUs() string {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if value, ok := strings.CutPrefix(line, "Cpus_allowed_list:"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func cacheBenchCPUSet(value string) (map[int]bool, error) {
	cpus := make(map[int]bool)
	for _, part := range strings.Split(value, ",") {
		lo, hi, isRange := strings.Cut(strings.TrimSpace(part), "-")
		first, err := strconv.Atoi(lo)
		if err != nil || first < 0 {
			return nil, fmt.Errorf("invalid CPU list %q", value)
		}
		last := first
		if isRange {
			last, err = strconv.Atoi(hi)
			if err != nil || last < first {
				return nil, fmt.Errorf("invalid CPU list %q", value)
			}
		}
		for cpu := first; cpu <= last; cpu++ {
			cpus[cpu] = true
		}
	}
	return cpus, nil
}

func TestCacheBenchCPUSet(t *testing.T) {
	got, err := cacheBenchCPUSet("0,2-4,7")
	want := map[int]bool{0: true, 2: true, 3: true, 4: true, 7: true}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("CPU set = %v, %v; want %v", got, err, want)
	}
	for _, value := range []string{"", "-1", "1-", "5-2", "cpu0", "1-2-3"} {
		if _, err := cacheBenchCPUSet(value); err == nil {
			t.Errorf("accepted invalid CPU list %q", value)
		}
	}
}

func TestCacheServerChurnSeparateProcess(t *testing.T) {
	t.Setenv("NATS_CACHE_BENCH_PROCESS", "1")
	// This lifecycle test also runs on macOS. The PACE job supplies both
	// CPU lists, which enables the Linux-only affinity checks.
	t.Setenv("SERVER_CPUS", "")
	t.Setenv("CLIENT_CPUS", "")
	url := cacheServerChurnURL(t, map[string]string{"NATS_SLC_LOCKFREE": "1"})
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	sub, err := nc.SubscribeSync("bench.ready")
	if err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := nc.Publish("bench.ready", []byte("ready")); err != nil {
		t.Fatal(err)
	}
	if msg, err := sub.NextMsg(time.Second); err != nil || string(msg.Data) != "ready" {
		t.Fatalf("child server delivery = %v, %v", msg, err)
	}
}
