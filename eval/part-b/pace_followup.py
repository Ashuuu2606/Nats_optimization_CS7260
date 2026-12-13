#!/usr/bin/env python3
"""Targeted Linux cache screens using the pinned Part C publisher."""
import argparse
import json
import os
from pathlib import Path
import platform
import random
import shlex
import statistics
import subprocess

from run import HARNESS, HERE, REPO, export, run

MODES = {
    "off": ["-nocache"],
    "scan": [],
    "admission": ["-env=NATS_SLC_ADMIT=1"],
    "dense": ["-env=NATS_SLC_INDEX=dense"],
    "trie": ["-env=NATS_SLC_INDEX=trie"],
}
BASE = {"pool": 512, "subs": 0, "onetime": 0}
FIRST = [(f"pool512-subs{subs}-once{once}", BASE | {"subs": subs, "onetime": once})
         for subs in (0, 1) for once in (0, 0.1, 0.5)]
FIRST.append(("pool768-delivery", BASE | {"pool": 768, "subs": 1}))
FALLBACK = ("pool512-literal", BASE | {"subs": 1, "lchurn": 500})
QUICK_REUSE = {"pool512-subs0-once0.1", "pool512-subs1-once0.5", "pool768-delivery"}
ERRORS = ("probe_missed", "probe_stale", "probe_errors", "delivery_missing", "slow_consumers")


def summary(a, b):
    paired = [100 * (1 - x["cpu_ns_per_publish"] / y["cpu_ns_per_publish"])
              for x, y in zip(a, b)]
    rng = random.Random(20261123)
    boot = sorted(statistics.median(rng.choices(paired, k=len(paired))) for _ in range(4000))
    return {"paired_percent": paired, "median_percent": statistics.median(paired),
            "bootstrap_95_percent": [boot[99], boot[3899]]}


def cpu_set(text):
    result = set()
    for item in text.split(","):
        start, _, end = item.partition("-")
        result.update(range(int(start), int(end or start) + 1))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--study", choices=("reuse", "wildcard"), default="reuse")
    parser.add_argument("--wildcard-pairs", type=int, default=500,
                        help="initial wildcard pilot target (pairs/s)")
    parser.add_argument("--duration", type=int, help="measurement seconds (default: 8, or 4 for quick)")
    parser.add_argument("--quick", action="store_true",
                        help="screen three reuse cases and skip confirmation")
    args = parser.parse_args()
    if args.quick and args.study != "reuse":
        parser.error("--quick is only available for the reuse study")
    duration = args.duration if args.duration is not None else (4 if args.quick else 8)
    if duration < 3 or args.wildcard_pairs <= 0:
        parser.error("require a measurement window of at least three seconds and a positive wildcard rate")
    if platform.system() != "Linux":
        parser.error("Linux is required for /proc CPU accounting and taskset")
    server, client = (os.environ.get(key, "") for key in ("SERVER_CPUS", "CLIENT_CPUS"))
    if not server or not client:
        parser.error("set SERVER_CPUS and CLIENT_CPUS from the PACE physical-core selector")
    server_set, client_set = cpu_set(server), cpu_set(client)
    if len(server_set) != 4 or server_set & client_set:
        parser.error("select four server CPUs disjoint from the client CPU set")
    if not (server_set | client_set) <= os.sched_getaffinity(0):
        parser.error("CPU selection exceeds the Slurm allocation")

    out = args.output.resolve()
    out.mkdir()
    go = os.environ.get("GO", "go")
    version = subprocess.check_output([go, "env", "GOVERSION"], cwd=REPO, text=True).strip()
    if version != "go1.26.9":
        parser.error(f"expected go1.26.9, got {version}")
    topology = subprocess.check_output(["lscpu"], text=True)
    provenance = {"go": version, "harness": HARNESS, "server_cpus": server, "client_cpus": client,
                  "head": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=REPO, text=True).strip(),
                  "linux_clk_tck": int(subprocess.check_output(["getconf", "CLK_TCK"])),
                  "slurm_job": os.environ.get("SLURM_JOB_ID"), "topology": topology,
                  "quick": args.quick, "measurement_seconds": duration,
                  "source_diff": subprocess.check_output(["git", "diff", "HEAD", "--", "server", "go.mod", "go.sum"],
                                                         cwd=REPO, text=True)}
    (out / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
    export(HARNESS, out / "part-c", "eval/harness")
    for name in ("phase-harness.patch", "pace-harness.patch"):
        with (HERE / name).open("rb") as patch:
            run(["patch", "-p1"], cwd=out / "part-c", stdin=patch)
    sources = sorted((out / "part-c" / "eval" / "harness").glob("*.go"))
    run([go, "build", "-o", str(out / "harness"), *map(str, sources)])
    run([go, "build", "-o", str(out / "nats"), "."])
    wrapper = out / "pinned-server"
    wrapper.write_text(f"#!/bin/sh\nexec taskset -c {shlex.quote(server)} {shlex.quote(str(out / 'nats'))} \"$@\"\n")
    wrapper.chmod(0o755)

    def trial(label, stage, rep, mode, workload, rate, probe=0):
        stem = out / f"{label}-{stage}-{rep}-{mode}"
        args = ["taskset", "-c", client, str(out / "harness"), "-bin", str(wrapper),
                "-traffic", "pub", "-conns", "4", "-procs", "4", "-probe", str(probe),
                "-interval", "1s", "-rate", str(rate), "-warmup", "3s", "-dur", f"{duration}s",
                "-label", label, "-rep", str(rep), "-config", mode, "-log", str(stem.with_suffix(".log")),
                *MODES[mode]]
        for key, value in workload.items():
            args.extend([f"-{key}"] if value is True else [f"-{key}", str(value)])
        with (out / "commands.sh").open("a") as f:
            print(shlex.join(args), file=f)
        snapshots = stem.with_suffix(".snapshots")
        with snapshots.open("w") as err:
            raw = run(args, stdout=subprocess.PIPE, stderr=err).stdout
        stem.with_suffix(".json").write_bytes(raw)
        r = json.loads(raw)
        ingress = r["in_msgs_per_s"]
        records = [json.loads(line) for line in snapshots.read_text().splitlines()
                   if line.startswith("{")]
        boundaries = {sample["boundary"]: sample["time"] for sample in records
                      if sample.get("boundary") in ("start", "end")}
        samples = {sample["time"]: sample for sample in records if "boundary" not in sample}
        first, last = (samples[boundaries[k]] for k in ("start", "end"))
        counters = ("lookups", "hits", "stores", "evictions", "wildcard_changes",
                    "wildcard_matches", "candidates")
        row = {"workload": label, "stage": stage, "rep": rep, "mode": mode,
               "offered": 4 * rate or None, "inbound": ingress, "applied_changes": r["sub_changes_per_s"],
               "delivered": r["out_msgs_per_s"], "shared_lookups_per_publish": r["matches_per_s"] / ingress,
               "shared_hit_rate": r["hit_rate"] if r["matches_per_s"] else None,
               "cpu_ns_per_publish": 1e7 * r["server_cpu_pct"] / ingress,
               "slow_consumers": r["slow_consumers"], "delivery_probe_iterations": r["probe_iters"],
               "errors": sum(r[k] for k in ERRORS),
               "counters": {k: last[k] - first[k] for k in counters},
               "occupancy": [s["occupancy"] for s in sorted(samples.values(),
                              key=lambda s: s["time"])]}
        with (out / "runs.jsonl").open("a") as f:
            print(json.dumps(row), file=f)
        print(label, stage, rep, mode, round(ingress), flush=True)
        return row

    def rounds(label, stage, n, modes, workload, rate, probe=0):
        rows = {mode: [] for mode in modes}
        for rep in range(n):
            shift = rep % len(modes)
            for mode in modes[shift:] + modes[:shift]:
                r = trial(label, stage, rep, mode, workload, rate, probe)
                if r["errors"]:
                    raise RuntimeError(f"delivery or slow-consumer errors in {label}/{stage}/{rep}/{mode}")
                if rate and abs(r["inbound"] / (4 * rate) - 1) > .025:
                    raise RuntimeError(f"unmatched ingress in {label}/{stage}/{rep}/{mode}")
                rows[mode].append(r)
        if rate and not probe and "wchurn" in workload:
            applied = [r["applied_changes"] for rs in rows.values() for r in rs]
            target = 2 * workload["wchurn"]
            if min(applied) < .95 * target or max(applied) > 1.05 * target:
                raise RuntimeError(f"unmatched applied churn for {label}; lower --wildcard-pairs")
            useful = [r["delivered"] for rs in rows.values() for r in rs]
            if max(useful) > min(useful) * 1.025:
                raise RuntimeError(f"delivery fan-out differs for {label}; CPU comparison is descriptive")
        return rows

    studies = [*FIRST] if args.study == "reuse" else [
        (f"wild-{kind}-once{once}", BASE | {"subs": 1, "onetime": once} | flags)
        for once in (0, 0.5)
        for kind, flags in (("none", {}), ("unrelated", {"wchurn": args.wildcard_pairs}),
                            ("matched", {"wchurn": args.wildcard_pairs, "wchurnmatch": True}))
    ]
    modes = ["off", "scan", "admission"] if args.study == "reuse" else ["off", "scan", "dense", "trie"]
    if args.quick:
        studies = [case for case in studies if case[0] in QUICK_REUSE]
    screened = []
    screen_differences = {}
    while studies:
        label, workload = studies.pop(0)
        saturated = rounds(label, "saturation", 1 if args.quick else 3, modes, workload, 0)
        rate = int(.70 * min(statistics.median(r["inbound"] for r in rs)
                            for rs in saturated.values()) / 4)
        rows = rounds(label, "screen", 3, modes, workload, rate)
        screened.append((label, workload, rate, rows))
        screen_differences[label] = {f"{m}-vs-{b}": summary(rows[m], rows[b])
                                     for i, m in enumerate(modes) for b in modes[:i]}
        (out / "screen-paired.json").write_text(json.dumps(screen_differences, indent=2) + "\n")
        if not args.quick and label == "pool768-delivery" and not any(
            all(x > 0 for x in summary(rs["scan"], rs["off"])["paired_percent"])
            for _, _, _, rs in screened
        ):
            studies.append(FALLBACK)
    if args.quick:
        return

    chosen = {}
    for mode in modes[1:]:
        for direction in (1, -1):
            def strength(case):
                differences = summary(case[3][mode], case[3]["off"])["paired_percent"]
                return min(direction * x for x in differences)
            selected = max(screened, key=strength)
            if strength(selected) > 0:
                chosen[selected[0]] = selected
    differences = {}
    for label, workload, rate, _ in chosen.values():
        rows = rounds(label, "confirmation", 10, modes, workload, rate)
        rounds(label, "correctness", 1, modes, workload, rate, probe=10)
        differences[label] = {f"{m}-vs-{b}": summary(rows[m], rows[b])
                              for i, m in enumerate(modes) for b in modes[:i]}
        (out / "paired.json").write_text(json.dumps(differences, indent=2) + "\n")


if __name__ == "__main__":
    main()
