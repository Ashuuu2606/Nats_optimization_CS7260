#!/usr/bin/env python3
"""Summarize observation cost in original paired Mac blocks and diagnostic samples."""
import argparse
from collections import defaultdict
import json
from pathlib import Path
import random
from statistics import median


def paired(left, right):
    differences = [left[i] - right[i] for i in sorted(left.keys() & right.keys())]
    if not differences:
        return None
    rng = random.Random(20261125)
    boot = sorted(median(rng.choices(differences, k=len(differences))) for _ in range(10000))
    return {"median": median(differences), "lo": boot[250], "hi": boot[9749],
            "pairs": differences}


def summarize(rows):
    modes = defaultdict(dict)
    signals = {}
    for row in rows:
        if row["stage"] == "timed":
            modes[row["config"]][row["rep"]] = row["ns_per_publish"]
        elif row["stage"] == "diagnostic":
            combined, shadow = [], []
            for a, b in zip(row["samples"], row["samples"][1:]):
                elapsed = b["time_ns"] - a["time_ns"]
                if elapsed <= 0:
                    continue
                if (a["combined_version"] == b["combined_version"]
                        and b["combined_lookups"] - a["combined_lookups"] >= 100):
                    combined.append((b["write_lock_held_ns"] - a["write_lock_held_ns"]) / elapsed)
                demand = b["off_lookups"] - a["off_lookups"]
                sampled = b["shadow_lookups"] - a["shadow_lookups"]
                if a["off_version"] == b["off_version"] and demand >= 100 and sampled > 0:
                    misses = sampled - (b["shadow_hits"] - a["shadow_hits"])
                    shadow.append(max(0, 1 - 8 * misses / demand))
            reuse, one_time = ("one-time", "reuse") if row["reverse"] else ("reuse", "one-time")
            signals.setdefault(reuse, {})["combined_hold_fraction"] = combined
            signals.setdefault(one_time, {})["off_shadow_reuse"] = shadow
    return {
        "mode_medians": {mode: median(reps.values()) for mode, reps in modes.items()},
        "C_minus_B": paired(modes["C"], modes["B"]),
        "A_minus_C": paired(modes["A"], modes["C"]),
        "signals": signals,
    }


def summarize_static(rows):
    groups = defaultdict(lambda: defaultdict(dict))
    for row in rows:
        if row["label"].startswith("probe-"):
            continue
        stage = "two-confirmation" if row["label"] == "two" and row["rep"] >= 5 else row["label"]
        groups[stage][row["mode"]][row["rep"]] = row["ns_per_publish"]
    result = {}
    for stage, modes in groups.items():
        subject = "split" if stage.startswith("two") else "combined"
        result[stage] = {
            "mode_medians_ns_per_publish": {mode: median(reps.values()) for mode, reps in modes.items()},
            "paired_percent_saved": {
                baseline: [100 * (1 - modes[subject][i] / comparisons[i])
                           for i in sorted(modes[subject].keys() & comparisons.keys())]
                for baseline, comparisons in modes.items() if baseline != subject},
        }
    result["probe_iterations"] = sum(r["probe_iterations"] for r in rows)
    result["errors"] = sum(r["errors"] for r in rows)
    return result


def summarize_four_arm(rows):
    arms = defaultdict(dict)
    for row in rows:
        if row["stage"] == "timed":
            arms[row["config"]][row["rep"]] = row
    report = {}
    for arm, values in sorted(arms.items()):
        runs = list(values.values())
        report[arm] = {"repeats": len(runs), "cpu_ns_per_publish": median(r["ns_per_publish"] for r in runs)}
        report[arm]["accounts"] = {
            name: {k: median(a[k] for r in runs for a in r["accounts"] if a["account"] == name)
                   for k in ("in_msgs_per_s", "out_msgs_per_s", "write_locks_per_s",
                             "write_lock_held_fraction")}
            for name in ("A", "B")
        }
    comparisons = {}
    duty = any(row.get("duty") for row in rows)
    comparisons_to_run = (("H", "D"), ("S", "H"), ("S", "D"), ("A", "S")) if duty else (
        ("C", "D"), ("B", "C"), ("A", "D"))
    for left, right in comparisons_to_run:
        a = {i: r["ns_per_publish"] for i, r in arms[left].items()}
        b = {i: r["ns_per_publish"] for i, r in arms[right].items()}
        diff = paired(a, b)
        if diff:
            percent = paired({i: 100 for i in a}, {i: 100 * x / a[i] for i, x in b.items() if i in a})
            comparisons[f"{left}_minus_{right}"] = {
                **diff, "percent": percent,
                "positive": sum(x > 0 for x in diff["pairs"]),
                "negative": sum(x < 0 for x in diff["pairs"]),
                "ties": sum(x == 0 for x in diff["pairs"]),
            }
    result = {"arms": report, "comparisons": comparisons,
            "probe_iterations": sum(r["probe_iterations"] for r in rows),
            "errors": sum(r["errors"] for r in rows)}
    if duty:
        estimates = [max(0, 1 - 8 * (b["shadow_lookups"] - b["shadow_hits"]) / b["lookups"])
                     for row in rows if row["stage"] == "timed" and row["config"] == "S"
                     for b in row["bursts"] if b["shadow_lookups"] > 0]
        result["valid_shadow_bursts"] = len(estimates)
        if estimates:
            result["shadow_reuse"] = [min(estimates), median(estimates), max(estimates)]
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("runs", type=Path)
    args = parser.parse_args()
    rows = [json.loads(line) for line in args.runs.read_text().splitlines()]
    if rows and "effective_flags" in rows[0]:
        result = summarize_four_arm(rows)
    elif rows and "stage" in rows[0]:
        result = summarize(rows)
    else:
        result = summarize_static(rows)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
