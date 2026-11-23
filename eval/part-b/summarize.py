#!/usr/bin/env python3
"""Print paired CPU comparisons and check achieved load and delivery."""
from collections import defaultdict
import json
from pathlib import Path
from statistics import median
import sys

groups = defaultdict(lambda: defaultdict(dict))
for line in Path(sys.argv[1]).read_text().splitlines():
    r = json.loads(line)
    groups[r["label"]][r["config"]][r["rep"]] = r

for workload, modes in groups.items():
    print(workload)
    for mode, reps in modes.items():
        rows = list(reps.values())
        cpu = [r["cpu_us_per_publish"] for r in rows]
        rate = [r["in_msgs_per_s"] for r in rows]
        errors = sum(r[k] for r in rows for k in ("probe_stale", "probe_missed",
                                                   "probe_errors", "delivery_missing"))
        hits = [r["hit_rate"] for r in rows if r["hit_rate"] is not None]
        print(mode, len(rows), f"CPU {median(cpu):.4f} [{min(cpu):.4f}, {max(cpu):.4f}]",
              f"publish/s {min(rate):.0f}–{max(rate):.0f}",
              f"changes/s {median(r['sub_changes_per_s'] for r in rows):.0f}",
              f"hit rate {median(hits):.4f}" if hits else "hit rate unavailable",
              f"delivery errors {errors}")
        if min(rate) < 0.98 * 800_000 or max(rate) > 1.02 * 800_000:
            print("  Achieved rate outside the 2% matched-load tolerance.")
    for subject, baselines in (("adaptive", ("stock", "integrated-scan", "off")),
                               ("part-a-scan", ("stock",))):
        if subject not in modes:
            continue
        for baseline in baselines:
            pairs = []
            for rep in sorted(modes[subject].keys() & modes[baseline].keys()):
                a = modes[subject][rep]["cpu_us_per_publish"]
                b = modes[baseline][rep]["cpu_us_per_publish"]
                pairs.append(round(100 * (1 - a / b), 2))
            if pairs:
                print(subject, "reduction vs", baseline, "median", median(pairs), "pairs", pairs)
