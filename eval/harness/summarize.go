package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
)

func readResults(files []string) []result {
	var out []result
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			fatalf("%v", err)
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			var r result
			if json.Unmarshal(sc.Bytes(), &r) == nil && r.Label != "" {
				// Recompute so results recorded before "neither" existed
				// are labelled the same way.
				p, _ := strconv.Atoi(r.Args["procs"])
				r.Bound = classifyBound(r.ServerCPUPct, r.HarnessCPUPct, serverCores(p, r.Args["servercpus"]), clientCores(r.Args["clientcpus"]))
				out = append(out, r)
			}
		}
		fh.Close()
	}
	return out
}

// throughput returns the headline metric of a run's traffic type, its unit,
// and whether the traffic has a round trip with recorded latency. Traffic
// without acknowledgements (pub, MQTT QoS 0) is measured by the messages the
// server took in (/varz in_msgs), not by the harness's publish calls: those
// only fill a client-side buffer, so they also count messages still in it,
// or lost with a failed write.
func throughput(args map[string]string) (func(result) float64, string, bool) {
	switch t := args["traffic"]; {
	case t == "reqrep":
		return func(r result) float64 { return r.ReqsPerS }, "req/s", true
	case t == "js" || (t == "mqtt" && args["mqttqos"] == "1"):
		return func(r result) float64 { return r.ReqsPerS }, "acked pubs/s", true
	}
	return func(r result) float64 { return r.InMsgsPerS }, "in msgs/s", false
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	v = append([]float64(nil), v...)
	sort.Float64s(v)
	if len(v)%2 == 1 {
		return v[len(v)/2]
	}
	return (v[len(v)/2-1] + v[len(v)/2]) / 2
}

// baseline is the configuration mechanisms are compared against: Part A's
// binary with every switch off, since its struct layout alone changes
// throughput (docs/part-a.md, Baseline).
const baseline = "parta-off"

// medianCI returns a distribution-free confidence interval of at least 95%
// for the median: order statistics k and n+1-k, with k the largest rank such
// that P(Binomial(n, 1/2) < k) <= 2.5%. It needs at least 6 values.
func medianCI(v []float64) (lo, hi float64, ok bool) {
	n := len(v)
	k, cum, p := 0, 0.0, math.Pow(0.5, float64(n))
	for i := 0; i < n; i++ {
		if cum+p > 0.025 {
			break
		}
		cum += p
		k = i + 1
		p = p * float64(n-i) / float64(i+1)
	}
	if k < 1 {
		return 0, 0, false
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[k-1], s[n-k], true
}

// ratioCI is a 95% percentile bootstrap interval of median(x)/median(y),
// resampling both sides independently with a fixed seed so the tables are
// reproducible. It needs at least 6 values on each side.
func ratioCI(x, y []float64) (lo, hi float64, ok bool) {
	if len(x) < 6 || len(y) < 6 {
		return 0, 0, false
	}
	const iters = 2000
	rng := rand.New(rand.NewPCG(1, 2))
	rs := make([]float64, 0, iters)
	bx, by := make([]float64, len(x)), make([]float64, len(y))
	for i := 0; i < iters; i++ {
		for j := range bx {
			bx[j] = x[rng.IntN(len(x))]
		}
		for j := range by {
			by[j] = y[rng.IntN(len(y))]
		}
		if m := median(by); m > 0 {
			rs = append(rs, median(bx)/m)
		}
	}
	if len(rs) < iters/2 {
		return 0, 0, false
	}
	sort.Float64s(rs)
	return rs[int(0.025*float64(len(rs)))], rs[int(0.975*float64(len(rs)))-1], true
}

func probeOff(r result) bool { return r.Args["probe"] == "0" }

// summarize prints, for each workload label, the median over repetitions of
// each configuration as a Markdown table, with 95% confidence intervals and
// throughput relative to stock and to Part A with every switch off.
func summarize(files []string) {
	type key struct{ label, config string }
	runs := map[key][]result{}
	var labels, configs []string
	seenL, seenC := map[string]bool{}, map[string]bool{}
	for _, r := range readResults(files) {
		k := key{r.Label, r.Config}
		runs[k] = append(runs[k], r)
		if !seenL[r.Label] {
			seenL[r.Label], labels = true, append(labels, r.Label)
		}
		if !seenC[r.Config] {
			seenC[r.Config], configs = true, append(configs, r.Config)
		}
	}
	vals := func(rs []result, f func(result) float64) []float64 {
		v := make([]float64, len(rs))
		for i, r := range rs {
			v[i] = f(r)
		}
		return v
	}
	med := func(rs []result, f func(result) float64) float64 { return median(vals(rs, f)) }
	sum := func(rs []result, f func(result) int64) (t int64) {
		for _, r := range rs {
			t += f(r)
		}
		return
	}
	fmt.Println()
	fmt.Println("Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `" + baseline + "` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.")
	for _, l := range labels {
		var first result
		for _, c := range configs {
			if rs := runs[key{l, c}]; len(rs) > 0 {
				first = rs[0]
				break
			}
		}
		thr, unit, rr := throughput(first.Args)
		a := first.Args
		fmt.Printf("\n### %s\n\n", l)
		fmt.Printf("traffic=%s conns=%s subs=%s wchurn=%s lchurn=%s cchurn=%s mqttchurn=%s onetime=%s phase=%s procs=%s dur=%s\n\n",
			a["traffic"], a["conns"], a["subs"], a["wchurn"], a["lchurn"], a["cchurn"], a["mqttchurn"], a["onetime"], a["phase"], a["procs"], a["dur"])
		fmt.Printf("| config | n | %s [95%% CI] | vs stock | vs %s [95%% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU %% | bound (server/client/neither) | sub changes/s | hit rate | violations |\n", unit, baseline)
		fmt.Println("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
		var stockV, baseV []float64
		if rs := runs[key{l, "stock"}]; len(rs) > 0 {
			stockV = vals(rs, thr)
		}
		if rs := runs[key{l, baseline}]; len(rs) > 0 {
			baseV = vals(rs, thr)
		}
		for _, c := range configs {
			rs := runs[key{l, c}]
			if len(rs) == 0 {
				continue
			}
			v := vals(rs, thr)
			t := median(v)
			tput := fmt.Sprintf("%.0f", t)
			if lo, hi, ok := medianCI(v); ok {
				tput += fmt.Sprintf(" [%.0f, %.0f]", lo, hi)
			}
			vsStock, vsBase := "-", "-"
			if m := median(stockV); m > 0 {
				vsStock = fmt.Sprintf("%.2fx", t/m)
			}
			if m := median(baseV); m > 0 {
				vsBase = fmt.Sprintf("%.2fx", t/m)
				if c != baseline {
					if lo, hi, ok := ratioCI(v, baseV); ok {
						vsBase += fmt.Sprintf(" [%.2f, %.2f]", lo, hi)
					}
				}
			}
			lat := func(f func(result) float64) string {
				if !rr {
					return "-"
				}
				return fmt.Sprintf("%.0f", med(rs, f))
			}
			var srv, cli int
			stockHR := false
			for _, r := range rs {
				switch r.Bound {
				case "server":
					srv++
				case "client":
					cli++
				}
				stockHR = stockHR || r.HitRateSrc == "stock"
			}
			hr := fmt.Sprintf("%.3f", med(rs, func(r result) float64 { return r.HitRate }))
			if stockHR {
				hr += "*"
			}
			viol := sum(rs, func(r result) int64 { return r.ProbeMissed + r.ProbeStale + r.DeliveryMissed })
			errs := sum(rs, func(r result) int64 { return r.ProbeErrors + r.ReqErrors + r.CchurnError })
			violS := fmt.Sprintf("%d (errors %d)", viol, errs)
			if probeOff(rs[0]) {
				violS = fmt.Sprintf("probe off: %d undelivered (errors %d)", sum(rs, func(r result) int64 { return r.DeliveryMissed }), errs)
			}
			opt := func(f func(result) float64, format string) string {
				if m := med(rs, f); m > 0 {
					return fmt.Sprintf(format, m)
				}
				return "-"
			}
			fmt.Printf("| %s | %d | %s | %s | %s | %s | %s | %s | %s | %s | %.0f | %d/%d/%d | %.0f | %s | %s |\n",
				c, len(rs), tput, vsStock, vsBase,
				lat(func(r result) float64 { return r.LatP50us }), lat(func(r result) float64 { return r.LatP99us }),
				opt(func(r result) float64 { return r.ServerCPUnsPerOp }, "%.0f"),
				opt(func(r result) float64 { return r.AllocBytesPerOp }, "%.1f"),
				opt(func(r result) float64 { return r.ServerRSSMiB }, "%.0f"),
				med(rs, func(r result) float64 { return r.ServerCPUPct }),
				srv, cli, len(rs)-srv-cli,
				med(rs, func(r result) float64 { return r.SubChangesPerS }),
				hr, violS)
		}
	}
}

// writeCSV prints one row per run, or with -series one row per time series
// sample, for plotting.
func writeCSV(args []string) {
	series := len(args) > 0 && args[0] == "-series"
	if series {
		args = args[1:]
	}
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()
	f := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
	if series {
		w.Write([]string{"label", "config", "rep", "t", "phase", "throughput", "in_msgs_per_s", "reqs_per_s", "sub_changes_per_s", "hit_rate", "server_cpu_pct"})
		for _, r := range readResults(args) {
			thr, _, _ := throughput(r.Args)
			for _, s := range r.Series {
				t := thr(result{InMsgsPerS: s.InMsgsPerS, ReqsPerS: s.ReqsPerS, PubsPerS: s.PubsPerS})
				w.Write([]string{r.Label, r.Config, strconv.Itoa(r.Rep), f(s.T), s.Phase, f(t), f(s.InMsgsPerS), f(s.ReqsPerS), f(s.SubChangesPerS), f(s.HitRate), f(s.ServerCPUPct)})
			}
		}
		return
	}
	argCols := []string{"traffic", "procs", "conns", "subs", "wchurn", "lchurn", "cchurn", "mqttchurn", "onetime", "pool", "phase"}
	head := []string{"label", "config", "rep", "throughput", "unit", "lat_p50_us", "lat_p99_us", "lat_p999_us", "in_msgs_per_s", "out_msgs_per_s",
		"sub_changes_per_s", "server_cpu_pct", "harness_cpu_pct", "bound", "hit_rate", "hit_rate_src", "violations", "errors", "probe",
		"server_cpu_ns_per_op", "server_cpu_ns_per_in_msg", "alloc_bytes_per_op", "mallocs_per_op", "gcs_per_s", "server_rss_mib", "server_heap_mib",
		"lookups_per_s", "stores_per_s", "wildcard_updates_per_s", "wildcard_matches_per_s", "candidates_checked_per_s", "evictions_per_s"}
	w.Write(append(head, argCols...))
	for _, r := range readResults(args) {
		thr, unit, _ := throughput(r.Args)
		row := []string{r.Label, r.Config, strconv.Itoa(r.Rep), f(thr(r)), unit, f(r.LatP50us), f(r.LatP99us), f(r.LatP999us),
			f(r.InMsgsPerS), f(r.OutMsgsPerS), f(r.SubChangesPerS), f(r.ServerCPUPct), f(r.HarnessCPUPct), r.Bound, f(r.HitRate), r.HitRateSrc,
			strconv.FormatInt(r.ProbeMissed+r.ProbeStale+r.DeliveryMissed, 10),
			strconv.FormatInt(r.ProbeErrors+r.ReqErrors+r.CchurnError, 10), r.Args["probe"],
			f(r.ServerCPUnsPerOp), f(r.ServerCPUnsPerInMsg), f(r.AllocBytesPerOp), f(r.MallocsPerOp), f(r.GCsPerS), f(r.ServerRSSMiB), f(r.ServerHeapMiB),
			f(r.LookupsPerS), f(r.StoresPerS), f(r.WildcardUpdatesPerS), f(r.WildcardMatchesPerS), f(r.CandidatesCheckedPerS), f(r.EvictionsPerS)}
		for _, c := range argCols {
			row = append(row, r.Args[c])
		}
		w.Write(row)
	}
}
