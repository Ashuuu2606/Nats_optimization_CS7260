#!/usr/bin/env python3
"""Audit the default PACE evaluation outputs without rebuilding or running jobs."""
import argparse
from collections import Counter
import itertools
import json
import math
from pathlib import Path
import re
import sys


ALL = "admit+trie+selrb+lockfree"
RR = "rr rr-wchurn1k rr-wchurn10k rr-lchurn10k rr-cchurn500 rr-oldreq".split()
PUB = "pub-nosub pub-nosub-lchurn10k pub-8sub-lchurn10k".split()
JS = "js-ack js-ack-wchurn1k js-ack-file".split()
MQTT = "mqtt-qos0 mqtt-qos1 mqtt-qos0-sess200".split()
# The plans as recorded on 2026-11-23 (matrix.sh at 6ef0cf05), including the
# policy and controls. Later runs write <stem>_expected.tsv, which the check
# uses instead, so these stay fixed for the recorded experiment.
PLANS = {
    "headline": (["headline-pub-nosub", "headline-pub-nosub-lchurn10k"],
                 "stock parta-off lockfree lockfree-noprobe stock-noprobe policy".split()),
    "partA": ([f"partA-sub{s}@{c}" for s in (0, 1, 8) for c in (0, 1000, 10000)],
              "stock parta-off lockfree stock-noprobe policy".split()),
    "lockfree": (RR + PUB, "stock parta-off lockfree nocache stock-noprobe policy".split()),
    "onetime": ([f"pub0-onetime@{x}" for x in ("0", "0.1", "0.3", "0.5", "0.7", "0.9")],
                "stock parta-off nocache admit lockfree admit+lockfree lfu stock-noprobe policy".split()),
    "cores": ([f"{family}@{p}" for p in (1, 2, 4, 8)
               for family in ("rr-cores", "pub0-cores", "pub8-lchurn10k-cores")],
              "stock parta-off nocache lockfree stock-noprobe policy".split()),
    "phase": (["phase-pub", "phase-rr"],
              ["stock", "parta-off", "nocache", "trie+selrb", ALL, "stock-noprobe", "policy"]),
    "jsmqtt": (JS + MQTT, "stock parta-off nocache lockfree admit trie+selrb stock-noprobe policy".split()),
    "churn": ([f"{family}@{c}" for c in (0, 100, 1000, 5000, 10000, 20000)
               for family in ("rr-wchurn", "pub8-wchurnmatch", "pub8-lchurn")]
              + [f"rr-cchurn@{c}" for c in (0, 50, 200, 500, 1000)],
              ["stock", "parta-off", "nocache", "lockfree", "admit", "trie", "trie+selrb",
               ALL, "stock-noprobe", "policy"]),
    "full": ([RR[i] for i in (0, 1, 2, 4, 5)] + PUB
             + ["pub-onetime50", "pub-highcard-wchurn1k"] + JS[:2] + MQTT,
             ["stock", "parta-off", "nocache", "lockfree", "admit", "dense", "trie",
              "trie+selrb", "lfu", "admit+lockfree", ALL, "stock-noprobe", "policy"]),
}
# Every plan matrix.sh knows. A file name is <date>_<host>_<plan>[-<tag>][_HHMM].jsonl.
KNOWN_PLANS = list(PLANS) + ["matched", "conns", "accounts", "zipf", "mixed", "rrcontrols"]
FILE_RE = re.compile(r"_(" + "|".join(KNOWN_PLANS) + r")(?:-([A-Za-z0-9]+))?(?:_\d{4})?\.jsonl$")
ANCILLARY = ("_pprof.jsonl", "_calibration.jsonl", "_reuse.jsonl")


def plan_of(path):
    """Returns (plan, plan with tag) for a measured matrix file, or None."""
    found = FILE_RE.search(path.name)
    if not found:
        return None
    return found[1], found[1] + ("-" + found[2] if found[2] else "")


def read_expected(path):
    """Reads <stem>_expected.tsv: (pairs of label and config, reps)."""
    pairs, reps = [], None
    for line in path.read_text().splitlines():
        if line.startswith("#"):
            m = re.search(r"reps=(\d+)", line)
            reps = int(m[1]) if m else reps
        elif line.strip():
            label, config = line.split("\t")
            pairs.append((label, config))
    return pairs, reps


def headline(row):
    """The headline throughput field's value, as in summarize.go."""
    args = row.get("args") or {}
    traffic = args.get("traffic")
    if traffic in ("reqrep", "mixed", "js") or (traffic == "mqtt" and args.get("mqttqos") == "1"):
        return "reqs_per_s", row.get("reqs_per_s")
    if row.get("accounts"):
        return "accounts[0].throughput", row["accounts"][0].get("throughput")
    return "in_msgs_per_s", row.get("in_msgs_per_s")


COUNTERS = ("probe_missed", "probe_stale", "probe_errors", "delivery_missing",
            "req_errors", "cchurn_errors", "slow_consumers")


class Audit:
    def __init__(self):
        self.errors = []
        self.notes = []

    def require(self, condition, message):
        if not condition:
            self.errors.append(message)

    def read(self, path):
        rows = []
        try:
            with Path(path).open() as f:
                for number, line in enumerate(f, 1):
                    try:
                        row = json.loads(line)
                        if not isinstance(row, dict):
                            raise ValueError("expected an object")
                        rows.append(row)
                    except (ValueError, TypeError) as exc:
                        self.errors.append(f"{path}:{number}: invalid JSON: {exc}")
        except OSError as exc:
            self.errors.append(str(exc))
        return rows


def cpu_set(value):
    result = set()
    for part in value.split(","):
        match = re.fullmatch(r"(\d+)(?:-(\d+))?", part.strip())
        if not match:
            raise ValueError(f"invalid CPU list: {value!r}")
        first, last = int(match[1]), int(match[2] or match[1])
        if last < first or last - first > 65536:
            raise ValueError(f"invalid CPU range: {part!r}")
        result.update(range(first, last + 1))
    return result


def check_masks(audit, server, client, context):
    try:
        a, b = cpu_set(server), cpu_set(client)
        audit.require(not a & b, f"{context}: server and client CPU masks overlap")
        return a, b
    except (ValueError, AttributeError) as exc:
        audit.errors.append(f"{context}: {exc}")
        return set(), set()


def check_counters(audit, row, context, fields=COUNTERS):
    for field in fields:
        audit.require(field in row and row[field] == 0,
                      f"{context}: {field}={row.get(field, 'MISSING')}")


def positive(value):
    return isinstance(value, (int, float)) and math.isfinite(value) and value > 0


def check_matrix(audit, files, reps, plans):
    by_plan = {}
    for path in files:
        if path.name.endswith(ANCILLARY):
            continue
        found = plan_of(path)
        if not found:
            audit.errors.append(f"unrecognized matrix filename: {path}")
            continue
        plan = found[1]
        if plan not in plans:
            continue
        if plan in by_plan:
            audit.errors.append(f"multiple files for {plan}; select one run explicitly: {by_plan[plan]}, {path}")
        by_plan[plan] = path
    for plan in plans:
        if plan not in by_plan:
            audit.errors.append(f"missing matrix plan: {plan}")
            continue
        path = by_plan[plan]
        rows = audit.read(path)
        manifest = path.with_name(path.stem + "_expected.tsv")
        if manifest.is_file():
            pairs, plan_reps = read_expected(manifest)
            expected = {(label, config, rep) for label, config in pairs
                        for rep in range(1, (plan_reps or reps) + 1)}
        elif plan in PLANS:
            labels, configs = PLANS[plan]
            expected = set(itertools.product(labels, configs, range(1, reps + 1)))
        else:
            audit.errors.append(f"{plan}: no {manifest.name}, and the plan has no recorded layout")
            continue
        counts = Counter((r.get("label"), r.get("config"), r.get("rep")) for r in rows)
        missing, extra = expected - counts.keys(), counts.keys() - expected
        duplicates = [key for key, count in counts.items() if count != 1]
        audit.require(not missing, f"{plan}: {len(missing)} missing trials; examples: {sorted(missing)[:3]}")
        audit.require(not extra, f"{plan}: {len(extra)} unexpected trials; examples: {list(extra)[:3]}")
        audit.require(not duplicates, f"{plan}: duplicate trial IDs: {duplicates[:3]}")
        models = set()
        for row in rows:
            context = f"{plan}/{row.get('label')}/{row.get('config')}/rep{row.get('rep')}"
            check_counters(audit, row, context)
            audit.require(not row.get("pprof"), f"{context}: profiling run mixed into measurements")
            audit.require(positive(row.get("window_s")), f"{context}: invalid measurement window")
            for field in ("server_cpu_pct", "harness_cpu_pct", "server_cpu_ns_per_op",
                          "alloc_bytes_per_op", "lat_p50_us", "lat_p99_us"):
                value = row.get(field)
                audit.require(isinstance(value, (int, float)) and math.isfinite(value) and value >= 0,
                              f"{context}: missing/invalid {field}")
            args = row.get("args") or {}
            metric, value = headline(row)
            audit.require(positive(value), f"{context}: invalid/zero {metric}")
            for account in row.get("accounts") or []:
                check_counters(audit, account, f"{context}/account {account.get('account')}",
                               ("delivery_missing", "req_errors"))
                audit.require(positive(account.get("throughput")),
                              f"{context}/account {account.get('account')}: invalid/zero throughput")
            offered = row.get("offered_per_s") or 0
            if offered and value and value < 0.98 * offered:
                audit.notes.append(f"{context}: achieved {value:.0f} of offered {offered:.0f}/s; not a matched-load point")
            models.add(row.get("cpu_model"))
            probe = not str(row.get("config", "")).endswith("-noprobe")
            audit.require(row.get("probe_on") is probe, f"{context}: incorrect probe_on")
            audit.require(not probe or positive(row.get("probe_iters")), f"{context}: probe never completed")
            actual_server, actual_client = check_masks(audit, row.get("server_cpus_allowed", ""),
                                                       row.get("harness_cpus_allowed", ""), context)
            try:
                pool = sorted(cpu_set(args.get("servercpus", "")))
                procs = int(args.get("procs", ""))
                wanted = set(pool if procs == 0 else pool[:procs])
                audit.require(wanted == actual_server and (procs == 0 or len(wanted) == procs),
                              f"{context}: server affinity differs from requested CPUs")
                audit.require(cpu_set(args.get("clientcpus", "")) == actual_client,
                              f"{context}: client affinity differs from requested CPUs")
            except (ValueError, TypeError):
                audit.errors.append(f"{context}: missing/invalid requested CPU masks or procs")
        audit.require(len(models) == 1 and bool(next(iter(models), None)),
                      f"{plan}: missing or mixed CPU models: {models}")
        for suffix in (".md", ".csv", "_machine.txt"):
            sibling = path.with_name(path.stem + suffix)
            audit.require(sibling.is_file() and sibling.stat().st_size > 0, f"missing/empty artifact: {sibling}")
        bounds = Counter(r.get("bound", "unknown") for r in rows)
        print(f"{plan}: {len(rows)}/{len(expected)} trials; CPU={','.join(str(x) for x in models)}; bounds={dict(bounds)}")


def check_part_b(audit, directory, reps):
    rows = audit.read(directory / "runs.jsonl")
    expected = {(f"phase-{n}", mode, rep) for n in (5, 15, 8)
                for mode in ("stock", "part-a-scan", "integrated-scan", "adaptive", "off") for rep in range(reps)}
    expected |= {("indexed-churn", mode, rep) for mode in ("off", "integrated-scan", "dense", "trie") for rep in range(reps)}
    actual = Counter((r.get("label"), r.get("config"), r.get("rep")) for r in rows)
    audit.require(set(actual) == expected and all(n == 1 for n in actual.values()),
                  f"Part B: missing, duplicate, or unexpected trials ({len(rows)}/{len(expected)} rows)")
    for row in rows:
        context = f"Part B/{row.get('label')}/{row.get('config')}/{row.get('rep')}"
        check_counters(audit, row, context, COUNTERS[:4])
        audit.require(positive(row.get("probe_iters")), f"{context}: probe never completed")
        audit.require(positive(row.get("in_msgs_per_s")), f"{context}: invalid throughput")
        name = f"{row.get('label')}-{row.get('rep')}-{row.get('config')}.json"
        full = audit.read(directory / name)
        audit.require(len(full) == 1, f"{context}: missing full per-run JSON")
        if full:
            check_counters(audit, full[0], context)
            audit.require(all(full[0].get(k) == row.get(k) for k in ("label", "config", "rep")),
                          f"{context}: full JSON identity differs from compact record")
    try:
        pinning = json.loads((directory / "pinning.json").read_text())
        audit.require(bool(pinning.get("cpu_model")), "Part B: missing CPU model")
        check_masks(audit, pinning.get("server_cpus_pool", ""), pinning.get("client_cpus", ""), "Part B pinning")
        provenance = json.loads((directory / "provenance.json").read_text())
        audit.require(all(provenance.get(k) for k in ("go", "stock", "part_a", "harness", "integrated_head")),
                      "Part B: missing source/toolchain provenance")
    except (OSError, ValueError, AttributeError) as exc:
        audit.errors.append(f"Part B metadata: {exc}")
    try:
        rate = str(json.loads((directory / "pinning.json").read_text()).get("rate_per_conn", "run.py default"))
    except (OSError, ValueError, AttributeError):
        rate = "run.py default"
    if rate == "0":
        audit.notes.append("Part B ran without a rate cap (PARTB_RATE=0); throughput measures capacity.")
    else:
        audit.notes.append("Part B is capped near 800k messages/s; compare CPU cost when throughput reaches that ceiling.")
    audit.notes.append("Part B's old harness records intended CPU pools and measures Linux CPU with whole-second ps resolution.")
    print(f"Part B: {len(rows)}/{len(expected)} trials")


def check_benchmark(audit, path):
    try:
        text = path.read_text()
    except OSError as exc:
        audit.errors.append(str(exc))
        return
    expected = set(itertools.product((0, 1, 8), (0, 1000, 10000), ("stock", "lockfree")))
    counts = Counter()
    pattern = r"^BenchmarkCacheServerChurn/subscribers=(\d+)/churn=(\d+)/config=(stock|lockfree)-(\d+)\s+(\d+)\s"
    for line in text.splitlines():
        match = re.match(pattern, line)
        if match:
            counts[(int(match[1]), int(match[2]), match[3])] += 1
            audit.require(int(match[5]) == 2_000_000, f"benchmark: unexpected iteration count: {line}")
            try:
                fields = line.split()
                audit.require(positive(float(fields[fields.index("Mmsgs/s") - 1])) and
                              positive(float(fields[fields.index("ns/op") - 1])),
                              "benchmark: invalid/zero throughput or ns/op")
            except (ValueError, IndexError):
                audit.errors.append(f"benchmark: missing timing/throughput metric: {line}")
        elif line.startswith("BenchmarkCacheServerChurn/"):
            audit.errors.append(f"benchmark: malformed result row: {line}")
    audit.require(set(counts) == expected and all(n == 10 for n in counts.values()),
                  f"benchmark: expected 18 combinations x 10 repetitions; got {sum(counts.values())} rows")
    audit.require(bool(re.search(r"^PASS\s*$", text, re.M)), "benchmark: missing PASS")
    audit.require(not re.search(r"^FAIL\b|^--- FAIL:|^panic:", text, re.M), "benchmark: failure/panic in raw output")
    audit.require(bool(re.search(r"^# Machine:\s*\S", text, re.M)), "benchmark: missing machine/CPU header")
    records = 0
    affinity_cases = Counter()
    for line in text.splitlines():
        if "# cache-bench " in line:
            try:
                row = json.loads(line.split("# cache-bench ", 1)[1])
                a, b = check_masks(audit, row["server_cpus_allowed"], row["client_cpus_allowed"], "benchmark")
                audit.require(row.get("server_gomaxprocs") == len(a) and row.get("client_gomaxprocs") == len(b),
                              "benchmark: GOMAXPROCS does not match CPU masks")
                case = re.fullmatch(r"BenchmarkCacheServerChurn/subscribers=(\d+)/churn=(\d+)/config=(stock|lockfree)",
                                    row.get("benchmark", ""))
                if case:
                    affinity_cases[(int(case[1]), int(case[2]), case[3])] += 1
                records += 1
            except (ValueError, KeyError, TypeError) as exc:
                audit.errors.append(f"benchmark: invalid affinity record: {exc}")
    audit.require(records > 0, "benchmark: missing affinity records")
    audit.require(all(affinity_cases[case] >= 10 for case in expected),
                  "benchmark: fewer than 10 affinity records for one or more workload/configuration combinations")
    audit.notes.append("The benchmark's config=stock is Part A with switches off; use the matrix's stock for upstream comparisons.")
    print(f"Benchmark: {sum(counts.values())}/180 result rows; {records} affinity records")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--matrix", type=Path, nargs="+", help="measured matrix JSONL files; ancillary JSONL files are ignored")
    parser.add_argument("--plans", nargs="+", default=list(PLANS),
                        help="plans to require, with a tag where the run had one (e.g. conns-same); "
                             "default: the recorded 2026-11-23 plans")
    parser.add_argument("--reps", type=int, default=10)
    parser.add_argument("--part-b", type=Path, help="Part B output directory")
    parser.add_argument("--part-b-reps", type=int, default=3)
    parser.add_argument("--bench", type=Path, help="benchmark raw result file")
    args = parser.parse_args()
    if not (args.matrix or args.part_b or args.bench) or min(args.reps, args.part_b_reps) < 1:
        parser.error("supply results to check and positive repetition counts")
    unknown = [p for p in args.plans if p.split("-", 1)[0] not in KNOWN_PLANS]
    if unknown:
        parser.error(f"unknown plans {unknown}; known: {KNOWN_PLANS}")
    audit = Audit()
    if args.matrix:
        check_matrix(audit, args.matrix, args.reps, args.plans)
    if args.part_b:
        check_part_b(audit, args.part_b, args.part_b_reps)
    if args.bench:
        check_benchmark(audit, args.bench)
    for note in audit.notes:
        print("NOTE:", note)
    if audit.errors:
        print(f"FAIL: {len(audit.errors)} issues; showing the first 25")
        for error in audit.errors[:25]:
            print(" -", error)
        return 1
    print("PASS: requested completeness, counter, metadata and CPU-mask checks passed.")
    print("Next review confidence intervals, bottlenecks, applied churn, profiles and source versions before drawing conclusions.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
