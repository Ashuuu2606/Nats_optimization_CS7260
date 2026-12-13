package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// parseCPUList parses a Linux CPU list such as "0-3,8,10-11".
func parseCPUList(s string) ([]int, error) {
	var out []int
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		lo, hi, isRange := strings.Cut(part, "-")
		a, err := strconv.Atoi(lo)
		if err != nil {
			return nil, fmt.Errorf("bad CPU list %q", s)
		}
		b := a
		if isRange {
			if b, err = strconv.Atoi(hi); err != nil || b < a {
				return nil, fmt.Errorf("bad CPU list %q", s)
			}
		}
		for c := a; c <= b; c++ {
			out = append(out, c)
		}
	}
	return out, nil
}

func cpuListString(cpus []int) string {
	s := make([]string, len(cpus))
	for i, c := range cpus {
		s[i] = strconv.Itoa(c)
	}
	return strings.Join(s, ",")
}

// pinnedServerCPUs is the CPUs the server is pinned to: the first -procs CPUs
// of -servercpus (all of them for -procs 0), or nil without pinning.
func pinnedServerCPUs() []int {
	if *serverCPUs == "" {
		return nil
	}
	if runtime.GOOS != "linux" {
		fatalf("-servercpus needs Linux (taskset); macOS has no CPU affinity")
	}
	pool, err := parseCPUList(*serverCPUs)
	if err != nil || len(pool) == 0 {
		fatalf("-servercpus: %v", err)
	}
	n := *procs
	if n <= 0 {
		n = len(pool)
	}
	if n > len(pool) {
		fatalf("-procs %d needs at least %d CPUs in -servercpus %q", n, n, *serverCPUs)
	}
	return pool[:n]
}

// serverCores is the number of cores the server may use: its pinned CPUs,
// else -procs, else every CPU.
func serverCores(procs int, serverCPUList string) int {
	if serverCPUList != "" {
		if pool, err := parseCPUList(serverCPUList); err == nil && len(pool) > 0 {
			if procs <= 0 || procs > len(pool) {
				return len(pool)
			}
			return procs
		}
	}
	if procs > 0 {
		return procs
	}
	return runtime.NumCPU()
}

// clientCores is the number of CPUs the harness is pinned to, or 0 if it is
// not pinned.
func clientCores(clientCPUList string) int {
	if clientCPUList == "" {
		return 0
	}
	c, err := parseCPUList(clientCPUList)
	if err != nil {
		return 0
	}
	return len(c)
}

// cpuModel is the processor's model name.
func cpuModel() string {
	switch runtime.GOOS {
	case "darwin":
		out, _ := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output()
		return strings.TrimSpace(string(out))
	case "linux":
		if f, err := os.Open("/proc/cpuinfo"); err == nil {
			defer f.Close()
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				if k, v, ok := strings.Cut(sc.Text(), ":"); ok && strings.TrimSpace(k) == "model name" {
					return strings.TrimSpace(v)
				}
			}
		}
		out, _ := exec.Command("sh", "-c", "lscpu | sed -n 's/^Model name: *//p'").Output()
		return strings.TrimSpace(string(out))
	}
	return ""
}

// cpusAllowed is the CPU list a process may run on (Linux), e.g. "0-3", so
// results show whether pinning took effect.
func cpusAllowed(pid string) string {
	f, err := os.Open("/proc/" + pid + "/status")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "Cpus_allowed_list:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

var clkTck = sync.OnceValue(func() float64 {
	out, err := exec.Command("getconf", "CLK_TCK").Output()
	if v, err2 := strconv.ParseFloat(strings.TrimSpace(string(out)), 64); err == nil && err2 == nil && v > 0 {
		return v
	}
	return 100
})

// procCPUSeconds is a process's user plus system CPU time from
// /proc/<pid>/stat (Linux), at clock-tick resolution; ps there reports whole
// seconds only.
func procCPUSeconds(pid int) (float64, bool) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, false
	}
	// The command name may contain spaces, so fields start after its ')'.
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0, false
	}
	f := strings.Fields(s[i+1:])
	// After the name: state(0) ... utime(11) stime(12).
	if len(f) < 13 {
		return 0, false
	}
	ut, err1 := strconv.ParseFloat(f[11], 64)
	st, err2 := strconv.ParseFloat(f[12], 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return (ut + st) / clkTck(), true
}
