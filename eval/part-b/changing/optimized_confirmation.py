#!/usr/bin/env python3
"""Report the five fresh optimized blocks, leaving the original screen separate."""
import argparse
from collections import defaultdict
from datetime import datetime
import json
from pathlib import Path
from statistics import median

from report import ARMS, quality, read, value


def bounds(run):
    """Mode transitions are sampled at 1 Hz. Return their brackets relative to reuse."""
    rows = run["trace"]
    phase = run["phase_ns"]
    return {
        right["State"]["ModeVersion"]: ((left["NS"]-phase)/1e9, (right["NS"]-phase)/1e9)
        for left, right in zip(rows, rows[1:])
        if right["State"]["ModeVersion"] == left["State"]["ModeVersion"] + 1
    }


def probe_trace(run):
    intervals = bounds(run)
    version = run["trace"][0]["State"]["ModeVersion"]
    pending = None
    failures = 0
    seconds_lo = seconds_hi = 0.
    for item in run["events"]:
        if 'account "$G"' not in item or " -> " not in item:
            continue
        version += 1
        stamp = datetime.strptime(" ".join(item.split()[1:3]), "%Y/%m/%d %H:%M:%S.%f")
        if "(probe subject reuse)" in item:
            pending = version, stamp
            continue
        if pending and ("probe ended without sustained reuse" in item or "probe expired" in item):
            start_version, start = pending
            if start_version not in intervals:
                raise ValueError(f"No sample bracket for probe version {start_version}")
            lo, hi = intervals[start_version]
            elapsed = (stamp-start).total_seconds()
            if lo < 0:
                failures += 1
                seconds_lo += min(elapsed, max(0, -hi))
                seconds_hi += min(elapsed, -lo)
        pending = None
    recovered = None
    if pending and run["trace"][-1]["State"]["Mode"] == 1:
        recovered = intervals.get(pending[0])
    return failures, (seconds_lo, seconds_hi), recovered


def span(lo, hi, digits=2):
    lo = round(lo, digits) or 0.
    hi = round(hi, digits) or 0.
    if lo == hi:
        return f"{lo:.{digits}f}"
    return f"{lo:.{digits}f} to {hi:.{digits}f}"


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("raw", type=Path)
    ap.add_argument("--screen", type=Path)
    ap.add_argument("--failures", type=Path)
    args = ap.parse_args()
    by_block = defaultdict(dict)
    for r in read(args.raw):
        if r["stage"] == "optimized-confirm":
            by_block[r["rep"]][r["mode"]] = r
    failed = defaultdict(list)
    if args.failures:
        for line in args.failures.read_text().splitlines():
            event = json.loads(line)
            failed[event["block"]].append(f'{event["arm"]}: {event["reason"]}')
    print("| Block | Off | Optimized OnScan | Manual | Adaptive | Delivered/s range | Status |")
    print("|---|---:|---:|---:|---:|---:|---|")
    valid = []
    for i in range(1, 6):
        arm = by_block[i]
        flags = list(failed[i])
        if set(arm) != set(ARMS):
            flags.append("incomplete block")
        else:
            flags.extend(quality(arm))
            for key, r in arm.items():
                flags.extend(f"{key}: {e}" for e in r["validation_errors"])
        if not flags:
            valid.append((i, arm))
        rates = [r["metrics"]["whole"]["rate"] for r in arm.values()]
        cells = " | ".join(f"{value(arm[a]):.2f}" if a in arm else "—" for a in ARMS)
        status = "; ".join(flags) if flags else "Matched, zero loss"
        rate_range = span(min(rates), max(rates), 1) if rates else "—"
        print(f"| {i} | {cells} | {rate_range} | {status} |")
    if not valid:
        print("\nNo valid complete blocks.")
        return
    print("\n| Comparison | Median paired saving (ns/publish) | Median paired saving (%) | Range (ns/publish) | Range (%) | Wins |")
    print("|---|---:|---:|---|---|---:|")
    for ref in ("off", "scan"):
        for candidate in ("adaptive", "manual"):
            absolutes = [value(r[ref])-value(r[candidate]) for _, r in valid]
            percents = [100*d/value(r[ref]) for d, (_, r) in zip(absolutes, valid)]
            print(f"| {candidate} vs {ref} | {median(absolutes):+.2f} | {median(percents):+.2f}% | "
                  f"{span(min(absolutes), max(absolutes))} | {span(min(percents), max(percents))} | "
                  f"{sum(v>0 for v in absolutes)}/{len(valid)} |")
    wins = sum(value(r["adaptive"]) < min(value(r["off"]), value(r["scan"])) for _, r in valid)
    print(f"\nAdaptive beat both fixed arms in **{wins}/{len(valid)}** valid blocks.")
    print("\n| Baseline | Sum of adaptive paired savings | Sum of manual paired savings | Share captured |")
    print("|---|---:|---:|---:|")
    for ref in ("off", "scan"):
        d = [value(r[ref])-value(r["manual"]) for _, r in valid]
        manual = sum(d)
        adaptive = sum(value(r[ref])-value(r["adaptive"]) for _, r in valid)
        clear = manual > 0 and len(d) >= 3 and sum(x>0 for x in d) >= len(d)-1
        if clear:
            share = f"{adaptive/manual*100:.1f}%"
        elif manual:
            share = f"Manual advantage unclear (arithmetic ratio {adaptive/manual*100:.1f}%)"
        else:
            share = "Undefined (zero summed manual advantage)"
        print(f"| {ref} | {adaptive:+.2f} | {manual:+.2f} | {share} |")
    print("\n| Block | Failed probes in unique half | Seconds in failed probes | Retained probe start relative to reuse (s) | Adaptive − manual unique (ns/publish) | Adaptive − manual reuse (ns/publish) |")
    print("|---|---:|---:|---|---:|---:|")
    for i, r in valid:
        count, sec, recovered = probe_trace(r["adaptive"])
        delay = span(*recovered, 1) if recovered else "Unverified"
        a, b = (value(r["adaptive"], h)-value(r["manual"], h) for h in ("a", "b"))
        print(f"| {i} | {count} | {span(*sec, 2)} | {delay} | {a:+.2f} | {b:+.2f} |")
    if args.screen:
        r = {x["mode"]: x for x in read(args.screen) if x["stage"] == "optimized"}
        print("\nOriginal screen (excluded above):", ", ".join(f"{a} {value(r[a]):.2f}" for a in ARMS))


if __name__ == "__main__":
    main()
