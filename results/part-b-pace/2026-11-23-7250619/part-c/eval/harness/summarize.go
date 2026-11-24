package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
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
				r.Bound = classifyBound(r.ServerCPUPct, r.HarnessCPUPct, p)
				out = append(out, r)
			}
		}
		fh.Close()
	}
	return out
}

// throughput returns the headline metric of a run's traffic type, its unit,
// and whether the traffic has a round trip with recorded latency.
func throughput(args map[string]string) (func(result) float64, string, bool) {
	switch t := args["traffic"]; {
	case t == "reqrep":
		return func(r result) float64 { return r.ReqsPerS }, "req/s", true
	case t == "js" || (t == "mqtt" && args["mqttqos"] == "1"):
		return func(r result) float64 { return r.ReqsPerS }, "acked pubs/s", true
	case t == "mqtt":
		return func(r result) float64 { return r.PubsPerS }, "pubs/s", false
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

// summarize prints, for each workload label, the median over repetitions of
// each configuration as a Markdown table, with throughput relative to the
// configuration named "stock".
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
	med := func(rs []result, f func(result) float64) float64 {
		v := make([]float64, len(rs))
		for i, r := range rs {
			v[i] = f(r)
		}
		return median(v)
	}
	sum := func(rs []result, f func(result) int64) (t int64) {
		for _, r := range rs {
			t += f(r)
		}
		return
	}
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
		fmt.Printf("| config | n | %s | vs stock | p50 us | p99 us | out msgs/s | server CPU %% | bound (server/client/neither) | sub changes/s | hit rate | violations |\n", unit)
		fmt.Println("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
		base := 0.0
		if rs := runs[key{l, "stock"}]; len(rs) > 0 {
			base = med(rs, thr)
		}
		for _, c := range configs {
			rs := runs[key{l, c}]
			if len(rs) == 0 {
				continue
			}
			t := med(rs, thr)
			vs := "-"
			if base > 0 {
				vs = fmt.Sprintf("%.2fx", t/base)
			}
			lat := func(f func(result) float64) string {
				if !rr {
					return "-"
				}
				return fmt.Sprintf("%.0f", med(rs, f))
			}
			var srv, cli int
			for _, r := range rs {
				switch r.Bound {
				case "server":
					srv++
				case "client":
					cli++
				}
			}
			viol := sum(rs, func(r result) int64 { return r.ProbeMissed + r.ProbeStale + r.DeliveryMissed })
			errs := sum(rs, func(r result) int64 { return r.ProbeErrors + r.ReqErrors + r.CchurnError })
			fmt.Printf("| %s | %d | %.0f | %s | %s | %s | %.0f | %.0f | %d/%d/%d | %.0f | %.3f | %d (errors %d) |\n",
				c, len(rs), t, vs,
				lat(func(r result) float64 { return r.LatP50us }), lat(func(r result) float64 { return r.LatP99us }),
				med(rs, func(r result) float64 { return r.OutMsgsPerS }),
				med(rs, func(r result) float64 { return r.ServerCPUPct }),
				srv, cli, len(rs)-srv-cli,
				med(rs, func(r result) float64 { return r.SubChangesPerS }),
				med(rs, func(r result) float64 { return r.HitRate }),
				viol, errs)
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
		"sub_changes_per_s", "server_cpu_pct", "harness_cpu_pct", "bound", "hit_rate", "violations", "errors"}
	w.Write(append(head, argCols...))
	for _, r := range readResults(args) {
		thr, unit, _ := throughput(r.Args)
		row := []string{r.Label, r.Config, strconv.Itoa(r.Rep), f(thr(r)), unit, f(r.LatP50us), f(r.LatP99us), f(r.LatP999us),
			f(r.InMsgsPerS), f(r.OutMsgsPerS), f(r.SubChangesPerS), f(r.ServerCPUPct), f(r.HarnessCPUPct), r.Bound, f(r.HitRate),
			strconv.FormatInt(r.ProbeMissed+r.ProbeStale+r.DeliveryMissed, 10),
			strconv.FormatInt(r.ProbeErrors+r.ReqErrors+r.CchurnError, 10)}
		for _, c := range argCols {
			row = append(row, r.Args[c])
		}
		w.Write(row)
	}
}
