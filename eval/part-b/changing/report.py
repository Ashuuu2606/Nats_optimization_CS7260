#!/usr/bin/env python3
"""Summarize matched-load trials and draw the confirmed mix as an SVG."""
import argparse
from bisect import bisect_left
import collections
from datetime import datetime
import gzip
import json
from pathlib import Path
import statistics as st

ARMS = ("off", "scan", "manual", "adaptive")


def read(path):
    op = gzip.open if path.suffix == ".gz" else open
    with op(path, "rt") as f:
        return [json.loads(line) for line in f]


def group(rows, stage):
    groups = collections.defaultdict(dict)
    for r in rows:
        if r["stage"] == stage:
            groups[(r["mix"], r["rep"])][r["mode"]] = r
    return {k: v for k, v in sorted(groups.items()) if set(v) == set(ARMS)}


def quality(arms):
    target = 4 * arms["off"]["rate_per_conn"]
    issues = []
    for arm, run in arms.items():
        m = run["metrics"]
        if m["missing"] or m["slow"] or m["whole"]["delivered"] != m["whole"]["ingress"]:
            issues.append(f"{arm} delivery")
        for half in ("a", "b"):
            if abs(m[half]["rate"] / target - 1) > .01 or abs(m[half]["ingress_rate"] / target - 1) > .01:
                issues.append(f"{arm} {half} load")
        if run["mix"] == 5:
            expected = 2 * run["churn_pairs_rate"]
            rates = [m[half]["applied_ops"] for half in ("a", "b")]
            if any(abs(x/expected-1) > .02 for x in rates) or abs(rates[0]-rates[1])/expected > .02:
                issues.append(f"{arm} churn")
    return issues


def value(run, part="whole"):
    return run["metrics"][part]["ns"]


def winner(arms, part="whole"):
    return min(("off", "scan"), key=lambda arm: value(arms[arm], part))


def pairs_report(blocks):
    for arm, ref in (("adaptive", "off"), ("adaptive", "scan"), ("manual", "off"), ("manual", "scan")):
        pairs = [(value(r[ref]), value(r[arm])) for r in blocks]
        delta = [base-new for base, new in pairs]
        percent = [100*(base-new)/base for base, new in pairs]
        print(f"{arm} vs {ref}: {st.median(delta):+.2f} ns/publish, "
              f"{st.median(percent):+.2f}%, {sum(d>0 for d in delta)}/{len(delta)} wins, "
              "pairs " + ", ".join(f"{d:+.2f}" for d in delta))
    opportunity, overhead, oracle = [], [], []
    for arms in blocks:
        off, scan = arms["off"], arms["scan"]
        use = arms["manual"]["metrics"]
        hypothetical = sum(min(value(off, k), value(scan, k))*use[k]["delivered"] for k in ("a", "b"))
        hypothetical /= use["whole"]["delivered"]
        best = value(arms[winner(arms)])
        oracle.append(best-hypothetical)
        overhead.append(value(arms["manual"])-hypothetical)
        opportunity.append(best-value(arms["manual"]))
    print("Phase-best fixed reference savings:", [round(x, 2) for x in oracle])
    print("Manual excess vs phase-best fixed reference:", [round(x, 2) for x in overhead])
    print("Manual savings vs better global arm:", [round(x, 2) for x in opportunity])



def transitions(run):
    phase = run["phase_ns"] / 1e9
    trace = run["trace"]
    switches = []
    ons = 0.0
    for left, right in zip(trace, trace[1:]):
        a, b = left["NS"]/1e9, right["NS"]/1e9
        if right["State"]["ModeVersion"] != left["State"]["ModeVersion"]:
            switches.append((round(max(a, 0)-phase, 3), round(b-phase, 3), right["State"]["Mode"]))
        if right["State"]["Mode"] == 1:
            ons += max(0, b-max(a, phase))
    events = run["events"]
    failed_spans = []
    pending = None
    for line in events:
        if "(probe subject reuse)" in line:
            pending = datetime.strptime(" ".join(line.split()[1:3]), "%Y/%m/%d %H:%M:%S.%f")
        elif pending is not None and ("probe ended without sustained reuse" in line or "probe expired" in line):
            end = datetime.strptime(" ".join(line.split()[1:3]), "%Y/%m/%d %H:%M:%S.%f")
            failed_spans.append(round((end-pending).total_seconds(), 3))
            pending = None
    return {"time_bounds_rel_boundary": switches,
            "second_half_onscan_s_sampled": round(ons, 2),
            "failed_probe_durations_s": failed_spans,
            "probe_starts": sum("(probe subject reuse)" in line for line in events),
            "probe_expiries": sum("probe ended without sustained reuse" in line or
                                  "probe expired" in line for line in events)}



def make_plot(arms, path):
    reference = winner(arms)
    run = arms["adaptive"]
    samples = run["trace"]
    tmax = max(r["trace"][-1]["NS"] for r in arms.values())/1e9
    phase = run["phase_ns"]/1e9
    ref = arms[reference]["trace"]
    loads = [s["Delivered"] for s in ref]
    cpus = [s["CPU"] for s in ref]

    def ref_cpu(n):
        j = min(len(loads)-1, max(1, bisect_left(loads, n)))
        slope = (cpus[j]-cpus[j-1])/max(1, loads[j]-loads[j-1])
        return cpus[j-1]-cpus[0]+slope*(n-loads[j-1])

    curves = {}
    for arm in ("adaptive", "manual"):
        trace = arms[arm]["trace"]
        curves[arm] = [(s["NS"]/1e9, (ref_cpu(s["Delivered"])-s["CPU"]+trace[0]["CPU"])/1e9)
                       for s in trace]
    ymin = min(0., *(y for coords in curves.values() for _, y in coords))
    ymax = max(0., *(y for coords in curves.values() for _, y in coords))
    pad = max(.05, (ymax-ymin)*.1)
    ymin -= pad
    ymax += pad
    def x(t):
        return 77+740*t/tmax
    def y(v):
        return 419-196*(v-ymin)/(ymax-ymin)
    boundary = x(phase)
    svg = ['<svg xmlns="http://www.w3.org/2000/svg" width="860" height="470" viewBox="0 0 860 470">',
           '<rect width="860" height="470" fill="white"/>',
           '<g font-family="system-ui,sans-serif" font-size="13" fill="#202633">',
           f'<text x="77" y="28" font-size="20" font-weight="600">Mix {run["mix"]}, confirmation block {run["rep"]}</text>',
           f'<text x="77" y="49">Cumulative server CPU saved versus fixed {reference}, at equal delivered work</text>',
           f'<path d="M {boundary:.2f} 83 V 419" stroke="#666" stroke-dasharray="5 5"/>',
           f'<text x="{boundary+7:.2f}" y="81">Workload boundary</text>',
           '<text x="23" y="111">OnScan</text><text x="44" y="156">Off</text>',
           '<text x="77" y="203">CPU seconds saved</text>',
           '<path d="M77 223 V419 H817" fill="none" stroke="#999"/>']
    for val in sorted(set([0, round(ymin+pad, 1), round(ymax-pad, 1)])):
        if ymin <= val <= ymax:
            yy = y(val)
            svg.append(f'<path d="M77 {yy:.2f} H817" stroke="#ddd"/><text x="70" y="{yy+4:.2f}" text-anchor="end">{val:g}</text>')
    for tick in range(0, int(tmax)+1, 15):
        xx = x(tick)
        svg.append(f'<text x="{xx:.2f}" y="439" text-anchor="middle">{tick}</text>')
    for arm, color, dx in (("adaptive", "#166b8e", 0), ("manual", "#b24b27", 5)):
        r = arms[arm]
        trace = sorted(r["trace"] + ([r["switch"]] if r["switch"] else []), key=lambda s: s["NS"])
        start = trace[0]
        level = lambda s: 151 - 45*s["State"]["Mode"] + dx
        steps = [f'M{x(start["NS"]/1e9):.2f} {level(start)}']
        for s in trace[1:]:
            steps.append(f'H{x(s["NS"]/1e9):.2f} V{level(s)}')
        curve = " ".join(f"{x(t):.2f},{y(v):.2f}" for t, v in curves[arm])
        xi = 622 + dx*21
        svg.extend([f'<path d="{" ".join(steps)}" fill="none" stroke="{color}" stroke-width="2"/>',
                    f'<polyline points="{curve}" fill="none" stroke="{color}" stroke-width="2"/>',
                    f'<text x="{xi}" y="64" fill="{color}">{arm}</text>'])
    svg.append('<text x="447" y="459" text-anchor="middle">Elapsed seconds</text></g></svg>')
    path.write_text("\n".join(svg))


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("results", type=Path)
    ap.add_argument("--plot", type=Path)
    args = ap.parse_args()
    rows = read(args.results)
    for stage in ("pilot", "churn-pilot"):
        for r in (x for x in rows if x["stage"] == stage):
            print(stage, r["mode"], r["pool"], r["metrics"]["a"], r["metrics"]["b"])
    print("| Mix | Off | OnScan | Manual | Adaptive | Actual delivered/s range | Fixed winner A → B |")
    print("|---|---:|---:|---:|---:|---:|---|")
    for (mix, _), arms in group(rows, "screen").items():
        rates = [r["metrics"]["whole"]["rate"] for r in arms.values()]
        cells = " | ".join(f"{value(arms[a]):.2f}" for a in ARMS)
        print(f"| {mix} | {cells} | {min(rates):.0f}–{max(rates):.0f} | {winner(arms,'a')} → {winner(arms,'b')} |")
        issues = quality(arms)
        if issues:
            print("Unmatched:", issues)
    for (mix, _), arms in group(rows, "screen").items():
        print("screen detail", mix, {arm: [
            {k: round(arms[arm]["metrics"][half][k], 4) for k in
             ("ns", "rate", "ingress_rate", "lookups", "hit_rate", "applied_ops", "extra")}
            for half in ("a", "b")] for arm in ARMS})
    for stage in ("confirm", "opposite", "optimized"):
        blocks = []
        for key, arms in group(rows, stage).items():
            issues = quality(arms)
            print(stage, key, {a: round(value(r), 2) for a, r in arms.items()}, "unmatched:", issues)
            if not issues:
                blocks.append(arms)
                print("adaptive trace", transitions(arms["adaptive"]))
        if blocks:
            pairs_report(blocks)
            if stage == "confirm" and args.plot:
                scores = [value(arms[winner(arms)])-value(arms["adaptive"]) for arms in blocks]
                median = st.median(scores)
                chosen = min(zip(scores, blocks), key=lambda pair: abs(pair[0]-median))[1]
                make_plot(chosen, args.plot)
    for r in (x for x in rows if x["stage"] == "correctness"):
        print("correctness", r["mode"], r["mid_probe_iters"], r["probe_iters"],
              [r[k] for k in ("probe_errors", "probe_stale", "probe_missed")], r["metrics"]["missing"])


if __name__ == "__main__":
    main()
