#!/usr/bin/env python3
"""Track B W3 tables from eval/stockb/w3.sh output.

    python3 eval/stockb/analyze.py <OUT dir> [--md summary.md]

Reads sat.jsonl, pilot.jsonl, blocks.jsonl and probe.jsonl when present.
Server CPU per delivered message = server user+system CPU in the interval
divided by the messages the server took in during it (one intended delivery
each; delivery is checked separately). Savings vs STOCK are computed within
each block first: 100 * (1 - treatment / stock).
"""
import csv
import json
import os
import re
import statistics
import sys
from datetime import datetime

T95 = {1: 12.706, 2: 4.303, 3: 3.182, 4: 2.776, 5: 2.571, 6: 2.447, 7: 2.365, 8: 2.306, 9: 2.262, 10: 2.228, 11: 2.201}
ARMS = ["STOCK", "LIVE", "SAME-ON", "FULL"]


def load(path):
    if not os.path.exists(path):
        return []
    return [json.loads(l) for l in open(path) if l.strip()]


def seg(r, phase):
    for s in r.get("segments") or []:
        if s["phase"] == phase:
            return s
    return None


def switches(row):
    """Policy switches as (seconds since window start, from, to, reason)."""
    r = row.get("result") or {}
    ws = r.get("window_start")
    out = []
    if not ws:
        return out
    # Go trims trailing zeros of the fraction; older Pythons need 6 digits.
    m = re.match(r"(.*T\d\d:\d\d:\d\d)(?:\.(\d+))?(.*)", ws)
    ws = f"{m.group(1)}.{(m.group(2) or '0').ljust(6, '0')[:6]}{m.group(3)}"
    w0 = datetime.fromisoformat(ws).timestamp()
    for e in row.get("policy_log", []):
        if "ts" not in e:
            continue
        t = datetime.strptime(e["ts"], "%Y/%m/%d %H:%M:%S.%f").timestamp()
        out.append((t - w0, e["from"], e["to"], e["reason"]))
    return out


def invalid_reasons(row, tol=0.01):
    why = []
    if not row.get("complete"):
        return [row.get("error", f"exit {row.get('exit')}")]
    r = row["result"]
    if r.get("delivery_missing", 0):
        why.append(f"{r['delivery_missing']} undelivered")
    if r.get("slow_consumers", 0):
        why.append(f"{r['slow_consumers']} slow consumers")
    if r.get("req_errors", 0):
        why.append(f"{r['req_errors']} errors")
    off = r.get("offered_per_s") or 0
    if off:
        if abs(r["in_msgs_per_s"] / off - 1) > tol:
            why.append(f"window achieved {r['in_msgs_per_s'] / off:.3f} of offered")
        for s in r.get("segments") or []:
            if abs(s["in_msgs_per_s"] / off - 1) > tol:
                why.append(f"half {s['phase']} achieved {s['in_msgs_per_s'] / off:.3f} of offered")
    return why


def fmt(x, d=0):
    return "N/A" if x is None else f"{x:,.{d}f}"


def interval(vals):
    if len(vals) < 2:
        return None
    m = statistics.mean(vals)
    h = T95.get(len(vals) - 1, 2.0) * statistics.stdev(vals) / len(vals) ** 0.5
    return (m - h, m + h)


def diag(s):
    if s is None or not s.get("has_lookups"):
        return "N/A (no counters)"
    return (f"{s['lookups_per_in_msg']:.3f} lookups/msg, hit {100 * s['hit_rate']:.2f}%, {s['hits_per_in_msg']:.3f} hits/msg, "
            f"{s['stores'] / s['secs']:,.0f} stores/s, {s['evictions'] / s['secs']:,.0f} evictions/s, "
            f"{s['candidates_checked'] / s['secs']:,.0f} candidates/s, {s['num_write_locks'] / s['secs']:,.0f} write locks/s, "
            f"wait {s['write_lock_wait_ns'] / 1e6:,.1f} ms, held {s['write_lock_held_ns'] / 1e6:,.1f} ms, entries {s['cache_entries_end']}")


def main():
    d = sys.argv[1]
    md = []
    p = md.append

    sat = load(os.path.join(d, "sat.jsonl"))
    if sat:
        p("## Saturation (uncapped publishers, 15 s unique then 15 s reuse)\n")
        p("| arm | round | unique half in msgs/s | reuse half in msgs/s | undelivered | server CPU % | harness CPU % | bound |")
        p("|---|---|---|---|---|---|---|---|")
        lows = {}
        for row in sorted(sat, key=lambda x: (ARMS.index(x["arm"]) if x["arm"] in ARMS else 9, x["block"])):
            if not row.get("complete"):
                p(f"| {row['arm']} | {row['block']} | failed | | | | | |")
                continue
            r = row["result"]
            b, a = seg(r, "B"), seg(r, "A")
            lows.setdefault(row["arm"], []).append(min(b["in_msgs_per_s"], a["in_msgs_per_s"]))
            p(f"| {row['arm']} | {row['block']} | {fmt(b['in_msgs_per_s'])} | {fmt(a['in_msgs_per_s'])} | {r['delivery_missing']} | "
              f"{r['server_cpu_pct']:.0f} | {r['harness_cpu_pct']:.0f} | {r.get('bound', '')} |")
        slowest = min((statistics.median(v), k) for k, v in lows.items())
        per_conn = int(0.7 * slowest[0] / 8 / 1000) * 1000
        p(f"\nSlowest arm/half: {slowest[1]} at a median {slowest[0]:,.0f} msgs/s. 70% of it: RATE={per_conn} per connection, "
          f"{8 * per_conn:,} msgs/s total.\n")

    pilot = load(os.path.join(d, "pilot.jsonl"))
    if pilot:
        p("## PLAIN-DIAG pilot (shared matcher reach)\n")
        for row in pilot:
            r = row.get("result") or {}
            p(f"- pool {row['block']}, offered {fmt(r.get('offered_per_s'))} msgs/s, invalid: {', '.join(invalid_reasons(row)) or 'no'}")
            for ph, name in (("B", "unique half"), ("A", "reuse half")):
                p(f"  - {name}: {diag(seg(r, ph))}")
            # Post-warm-up reuse half: from the per-second series, skip the
            # first 5 s after the switch.
            ser = [s for s in r.get("series") or [] if s.get("phase") == "A"]
            if len(ser) > 5:
                hr = [s["hit_rate"] for s in ser[5:]]
                p(f"  - reuse half after 5 s warm-up: hit rate median {100 * statistics.median(hr):.2f}% (per-second samples)")
        p("")

    blocks = load(os.path.join(d, "blocks.jsonl"))
    if blocks:
        # Latest complete row per (block, arm).
        rows = {}
        for row in blocks:
            if row.get("complete") or (row["block"], row["arm"]) not in rows:
                rows[(row["block"], row["arm"])] = row
        blks = sorted({b for b, _ in rows})
        metrics = [("whole run", None), ("unique half", "B"), ("reuse half", "A")]

        def cpu(row, ph):
            r = row["result"]
            if ph is None:
                return r["server_cpu_ns_per_in_msg"]
            return seg(r, ph)["server_cpu_ns_per_in_msg"]

        p("## W3 per run (server CPU ns per delivered message)\n")
        p("| block | pos | arm | seed | offered/s | achieved/s | whole | unique half | reuse half | server CPU % | harness CPU % | policy switches (s after window start) | invalid |")
        p("|---|---|---|---|---|---|---|---|---|---|---|---|---|")
        csvrows = []
        for b in blks:
            for arm in sorted([a for bb, a in rows if bb == b], key=lambda a: rows[(b, a)]["position"]):
                row = rows[(b, arm)]
                why = invalid_reasons(row)
                if not row.get("complete"):
                    p(f"| {b} | {row['position']} | {arm} | {row['seed']} | | | | | | | | | {'; '.join(why)} |")
                    continue
                r = row["result"]
                sw = "; ".join(f"{t:.1f} {f}->{to}" for t, f, to, _ in switches(row)) or ("none" if arm == "LIVE" else "")
                p(f"| {b} | {row['position']} | {arm} | {row['seed']} | {fmt(r.get('offered_per_s'))} | {fmt(r['in_msgs_per_s'])} | "
                  f"{cpu(row, None):.1f} | {cpu(row, 'B'):.1f} | {cpu(row, 'A'):.1f} | {r['server_cpu_pct']:.0f} | {r['harness_cpu_pct']:.0f} | {sw} | {'; '.join(why) or 'valid'} |")
                csvrows.append({"block": b, "position": row["position"], "arm": arm, "seed": row["seed"],
                                "offered_per_s": r.get("offered_per_s"), "achieved_per_s": r["in_msgs_per_s"],
                                "cpu_ns_whole": cpu(row, None), "cpu_ns_unique": cpu(row, "B"), "cpu_ns_reuse": cpu(row, "A"),
                                "server_cpu_pct": r["server_cpu_pct"], "harness_cpu_pct": r["harness_cpu_pct"],
                                "delivery_missing": r["delivery_missing"], "switches": sw, "valid": not why, "invalid": "; ".join(why)})
        with open(os.path.join(d, "blocks_summary.csv"), "w", newline="") as fh:
            w = csv.DictWriter(fh, fieldnames=list(csvrows[0].keys()))
            w.writeheader()
            w.writerows(csvrows)

        p("\n## W3 paired savings vs STOCK (100 × (1 − treatment/stock), per block)\n")
        p("| treatment | interval | per-block savings % | median % | range % | wins | mean, 95% t-interval % | median CPU ns/msg stock → treatment |")
        p("|---|---|---|---|---|---|---|---|")
        valid = {k: v for k, v in rows.items() if v.get("complete") and not invalid_reasons(v)}
        for arm in ["LIVE", "SAME-ON", "FULL"]:
            for name, ph in metrics:
                sv, st, tr = [], [], []
                for b in blks:
                    if (b, "STOCK") in valid and (b, arm) in valid:
                        s, t = cpu(valid[(b, "STOCK")], ph), cpu(valid[(b, arm)], ph)
                        sv.append(100 * (1 - t / s))
                        st.append(s)
                        tr.append(t)
                if not sv:
                    continue
                ci = interval(sv)
                ci_s = f"{statistics.mean(sv):+.1f} ({ci[0]:+.1f} to {ci[1]:+.1f})" if ci else f"{statistics.mean(sv):+.1f}"
                p(f"| {arm} | {name} | {', '.join(f'{x:+.1f}' for x in sv)} | {statistics.median(sv):+.1f} | "
                  f"{min(sv):+.1f} to {max(sv):+.1f} | {sum(x > 0 for x in sv)}/{len(sv)} | {ci_s} | "
                  f"{statistics.median(st):.1f} → {statistics.median(tr):.1f} |")
        # Policy's incremental effect: LIVE vs SAME-ON.
        p("\nLIVE vs SAME-ON (incremental effect of switching; not a stock comparison):\n")
        for name, ph in metrics:
            sv = [100 * (1 - cpu(valid[(b, 'LIVE')], ph) / cpu(valid[(b, 'SAME-ON')], ph))
                  for b in blks if (b, "LIVE") in valid and (b, "SAME-ON") in valid]
            if sv:
                p(f"- {name}: per block {', '.join(f'{x:+.1f}' for x in sv)}%, median {statistics.median(sv):+.1f}%")

        p("\n## Shared matcher diagnostics per half (median over valid blocks)\n")
        for arm in ["LIVE", "SAME-ON", "FULL"]:
            for ph, name in (("B", "unique"), ("A", "reuse")):
                ss = [seg(valid[(b, arm)]["result"], ph) for b in blks if (b, arm) in valid]
                if not ss:
                    continue
                mid = sorted(ss, key=lambda s: s["server_cpu_ns_per_in_msg"])[len(ss) // 2]
                p(f"- {arm} {name}: {diag(mid)}")
        p("- STOCK: N/A (upstream has no equivalent counters; not patched)")

    probe = load(os.path.join(d, "probe.jsonl"))
    if probe:
        p("\n## Correctness replay (probe on, 100 iterations/s, both halves)\n")
        p("| arm | probe iterations | missed | stale | probe errors | undelivered | policy switches |")
        p("|---|---|---|---|---|---|---|")
        for row in probe:
            if not row.get("complete"):
                p(f"| {row['arm']} | failed: {row.get('error', '')} | | | | | |")
                continue
            r = row["result"]
            sw = "; ".join(f"{t:.1f} {f}->{to}" for t, f, to, _ in switches(row)) or "none"
            p(f"| {row['arm']} | {r['probe_iters']} | {r['probe_missed']} | {r['probe_stale']} | {r['probe_errors']} | {r['delivery_missing']} | {sw} |")

    text = "\n".join(md) + "\n"
    print(text)
    if "--md" in sys.argv:
        open(sys.argv[sys.argv.index("--md") + 1], "w").write(text)


if __name__ == "__main__":
    main()
