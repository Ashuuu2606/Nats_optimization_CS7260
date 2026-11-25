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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("runs", type=Path)
    args = parser.parse_args()
    rows = [json.loads(line) for line in args.runs.read_text().splitlines()]
    result = summarize(rows) if rows and "stage" in rows[0] else summarize_static(rows)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
