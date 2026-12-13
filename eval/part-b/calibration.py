#!/usr/bin/env python3
"""Collect compact fixed-mode interval totals and evaluate held-out rankings."""
import argparse
from collections import defaultdict
import datetime
import json
from pathlib import Path
import re
from statistics import median

MODES = ("off", "integrated-scan", "dense", "trie")
FIELDS = ("lookups", "hits", "stores", "wildcard_changes", "wildcard_matches",
          "candidates", "inbound", "cpu_seconds")
ERRORS = ("probe_missed", "probe_stale", "probe_errors", "delivery_missing")


def timestamp(value):
    value = re.sub(r"\.(\d+)", lambda m: "." + m[1][:6].ljust(6, "0"), value)
    return datetime.datetime.fromisoformat(value).timestamp()


def host_costs(path):
    rows = []
    for line in path.read_text().splitlines():
        if line.startswith("MODEL_COSTS "):
            rows.append([dict((k, float(v)) for k, v in
                              re.findall(r"(\w+):([\d.eE+\-]+)", cell))
                         for cell in re.findall(r"\{([^}]+)\}", line)])
    if len(rows) != 3 or any(len(row) != 4 for row in rows):
        raise ValueError("expected three calibration samples for four modes")
    return {mode: {k: median(row[i][k] for row in rows) for k in rows[0][i]}
            for i, mode in enumerate(MODES)}


def collect(directory):
    costs = host_costs(directory / "calibration-costs.txt")
    runs = []
    for path in sorted(directory.glob("*.snapshots")):
        result = json.loads(path.with_suffix(".json").read_text())
        mode = result["config"]
        if mode == "scan":  # Historical raw results used the shorter label.
            mode = "integrated-scan"
        raw = [json.loads(line) for line in path.read_text().splitlines() if line.startswith("{")]
        boundaries = sorted((r for r in raw if "boundary" in r), key=lambda r: r["time"])
        points = {timestamp(r["time"]): r for r in raw if "boundary" not in r}
        phases = []
        for left, right in zip(boundaries, boundaries[1:]):
            start, end = timestamp(left["time"]), timestamp(right["time"])
            times = sorted(t for t in points if start + 0.10 < t < end - 0.10)
            phase = {"name": left["phase"] or "steady", "inbound": right["inbound"] - left["inbound"]}
            if mode in MODES and len(times) >= 2:
                phase["events"] = {k: points[times[-1]][k] - points[times[0]][k] for k in FIELDS}
            phases.append(phase)
        runs.append({"workload": result["label"], "repeat": result["rep"], "mode": mode,
                     "rate": result["in_msgs_per_s"], "probe_iterations": result["probe_iters"],
                     "delivery_errors": sum(result[k] for k in ERRORS),
                     "cpu_seconds": boundaries[-1]["cpu"] - boundaries[0]["cpu"],
                     "phases": phases})
    data = {"cost_ns": costs, "runs": runs}
    provenance = directory / "provenance.json"
    if provenance.exists():
        data["provenance"] = json.loads(provenance.read_text())
    return data


def estimate(cost, events, scan_fill=False):
    misses = events["lookups"] - events["hits"] - events["stores"]
    if misses < -max(32, events["lookups"] * 0.0001):
        raise ValueError("material rejected-miss counter underflow")
    scan_work = events["candidates"] / 1024 if scan_fill else events["wildcard_changes"]
    return (events["hits"] * cost["Hit"] + events["stores"] * cost["Store"]
            + max(0, misses) * cost["Reject"] + scan_work * cost["WildcardBase"]
            + events["wildcard_matches"] * cost["WildcardPerMatch"]) / events["inbound"]


def summarize(data):
    fixed = defaultdict(dict)
    for run in data["runs"]:
        for phase in run["phases"]:
            if "events" in phase:
                key = run["workload"], phase["name"]
                modes = fixed[key].setdefault(run["repeat"], {})
                totals = modes.setdefault(run["mode"], dict.fromkeys(FIELDS, 0))
                for field in FIELDS:
                    totals[field] += phase["events"][field]
    def actual(events):
        return events["cpu_seconds"] / events["inbound"]

    order = (("phase8", "A"), ("phase8", "B"), ("matched-wildcards", "steady"))
    correct = count = 0
    for key in order:
        for rep, observed in sorted(fixed[key].items()):
            donors = [r for i, r in fixed[key].items() if i != rep]
            if set(observed) != set(MODES) or not donors or any(set(d) != set(MODES) for d in donors):
                continue
            ranking = sorted(MODES, key=lambda m: actual(observed[m]))
            prediction = sorted(MODES, key=lambda m: median(
                estimate(data["cost_ns"][m], d[m]) for d in donors))
            sensitivity = sorted(MODES, key=lambda m: median(
                estimate(data["cost_ns"][m], d[m], m in ("integrated-scan", "dense")) for d in donors))
            print(*key, rep, "observed", ranking, "predicted", prediction, "scaled", sensitivity)
            correct += ranking[0] == prediction[0]
            count += 1
    print(f"Held-out winners: {correct}/{count}")
    budgets, overheads, net = [], [], []
    for r in data["runs"]:
        if r["mode"] != "adaptive":
            continue
        total_off = oracle = inbound = 0
        for phase in r["phases"]:
            observed = fixed[(r["workload"], phase["name"])][r["repeat"]]
            n = phase["inbound"]
            off = actual(observed["off"])
            best = min(map(actual, observed.values()))
            print("Phase savings ns/pub", r["repeat"], phase["name"], round((off-best)*1e9, 2))
            inbound += n
            total_off += n * off
            oracle += n * best
        budgets.append((total_off-oracle)*1e6/inbound)
        overheads.append((r["cpu_seconds"]-oracle)*1e6/inbound)
        net.append((r["cpu_seconds"]-total_off)*1e6/inbound)
    if budgets:
        print("Median µs/pub: oracle budget, adaptive minus oracle, adaptive minus Off",
              *(round(median(x), 4) for x in (budgets, overheads, net)))
    attempts = data["runs"]
    print(len(attempts), "runs", sum(r["probe_iterations"] for r in attempts), "probes",
          sum(r["delivery_errors"] for r in attempts), "errors")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("--collect", type=Path, metavar="OUTPUT",
                        help="collect compact data from a raw benchmark output directory")
    args = parser.parse_args()
    data = collect(args.input) if args.collect else json.loads(args.input.read_text())
    if args.collect:
        args.collect.write_text(json.dumps(data, separators=(",", ":")) + "\n")
    summarize(data)


if __name__ == "__main__":
    main()
