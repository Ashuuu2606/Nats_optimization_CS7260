#!/usr/bin/env python3
"""Derive review tables and optional diagnostic plots from audited PACE results.

Run check_results.py first. This script reports medians; the original matrix
Markdown tables remain the source of confidence intervals. Plans stay separate.
"""
import argparse
from collections import defaultdict
import csv
import json
from pathlib import Path
import re
from statistics import median

from check_results import ANCILLARY, headline, plan_of


def read_jsonl(path):
    return [json.loads(line) for line in path.read_text().splitlines()]


def throughput(row):
    return headline(row)[1]


def write_csv(path, rows):
    if not rows:
        return
    with path.open("w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=list(rows[0]), lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def derive(files, part_b, bench, out):
    groups = defaultdict(list)
    plans = set()
    reuse_files = []
    for path in files:
        if path.name.endswith("_reuse.jsonl"):
            reuse_files.append(path)
            continue
        if path.name.endswith(ANCILLARY):
            continue
        found = plan_of(path)
        if not found:
            raise ValueError(f"unrecognized matrix filename: {path}")
        plan = found[1]
        if plan in plans:
            raise ValueError(f"select only one file per plan: {plan}")
        plans.add(plan)
        for row in read_jsonl(path):
            groups[plan, row["label"], row["config"]].append(row)
    summaries = []
    for (plan, label, config), rows in sorted(groups.items()):
        item = dict(plan=plan, label=label, config=config, n=len(rows),
                    throughput=median(throughput(r) for r in rows))
        for field in ("lat_p99_us", "server_cpu_ns_per_op", "server_cpu_ns_per_in_msg",
                      "alloc_bytes_per_op", "server_cpu_pct", "harness_cpu_pct", "wchurn_per_s",
                      "lchurn_per_s", "cchurn_per_s", "sub_changes_per_s"):
            item[field] = median(r[field] for r in rows)
        item["offered_per_s"] = rows[0].get("offered_per_s") or 0
        summaries.append(item)
    write_csv(out / "matrix_medians.csv", summaries)
    by_key = {(r["plan"], r["label"], r["config"]): r for r in summaries}
    # Every configuration with a probe-off twin. The stock pair keeps its
    # original columns, so probe_controls.csv reads as before.
    probes, twins = [], []
    for (plan, label, config), row in sorted(by_key.items()):
        if config.endswith("-noprobe") or (plan, label, config + "-noprobe") not in by_key:
            continue
        control = by_key[plan, label, config + "-noprobe"]
        ratio = control["throughput"] / row["throughput"] if row["throughput"] else float("nan")
        twins.append(dict(plan=plan, label=label, config=config, probe=row["throughput"],
                          no_probe=control["throughput"], no_probe_over_probe=ratio,
                          probe_p99_us=row["lat_p99_us"], no_probe_p99_us=control["lat_p99_us"],
                          probe_cpu_ns_per_op=row["server_cpu_ns_per_op"],
                          no_probe_cpu_ns_per_op=control["server_cpu_ns_per_op"],
                          probe_sub_changes_per_s=row["sub_changes_per_s"],
                          no_probe_sub_changes_per_s=control["sub_changes_per_s"]))
        if config == "stock":
            probes.append(dict(plan=plan, label=label, stock_probe=row["throughput"],
                               stock_no_probe=control["throughput"],
                               no_probe_over_probe=ratio,
                               probe_p99_us=row["lat_p99_us"],
                               no_probe_p99_us=control["lat_p99_us"]))
    write_csv(out / "probe_controls.csv", probes)
    write_csv(out / "probe_twins.csv", twins)
    # Matched offered load: achieved against offered, and CPU per operation.
    matched = []
    for (plan, label, config), rows in sorted(groups.items()):
        offered = rows[0].get("offered_per_s") or 0
        if not offered:
            continue
        fractions = [throughput(r) / offered for r in rows]
        matched.append(dict(plan=plan, label=label, config=config, n=len(rows), offered_per_s=offered,
                            achieved=median(throughput(r) for r in rows),
                            min_achieved_over_offered=min(fractions),
                            carried_offered_load=min(fractions) >= 0.98,
                            server_cpu_ns_per_op=median(r["server_cpu_ns_per_op"] for r in rows),
                            server_cpu_ns_per_in_msg=median(r["server_cpu_ns_per_in_msg"] for r in rows),
                            server_cpu_pct=median(r["server_cpu_pct"] for r in rows),
                            lat_p99_us=median(r["lat_p99_us"] for r in rows)))
    write_csv(out / "matched_load.csv", matched)
    # Two-account runs: one row per account.
    accounts = []
    for (plan, label, config), rows in sorted(groups.items()):
        if not rows[0].get("accounts"):
            continue
        for i, first in enumerate(rows[0]["accounts"]):
            per = [r["accounts"][i] for r in rows if len(r.get("accounts") or []) > i]
            accounts.append(dict(plan=plan, label=label, config=config, account=first["account"],
                                 traffic=first["traffic"], flags=first.get("flags", ""), n=len(per),
                                 **{f: median(a[f] for a in per) for f in (
                                     "throughput", "lat_p99_us", "hit_rate", "lookups_per_s",
                                     "stores_per_s", "sub_changes_per_s", "cache_entries_end")},
                                 hit_rate_src=first["hit_rate_src"],
                                 server_cpu_ns_per_op=median(r["server_cpu_ns_per_op"] for r in rows)))
    write_csv(out / "accounts.csv", accounts)
    # Reuse distances from the unmeasured -reusedist passes.
    reuse = []
    for path in reuse_files:
        for row in read_jsonl(path):
            for stream, st in sorted((row.get("reuse") or {}).items()):
                for scope in ("account", "per_publisher"):
                    d = st[scope]
                    reuse.append(dict(file=path.name, label=row["label"], stream=stream, scope=scope,
                                      subjects=st["subjects"], zipf=st["zipf"], publishers=st["publishers"],
                                      msgs=d["msgs"], distinct_subjects=d["distinct_subjects"],
                                      first_uses=d["first_uses"], unique_subject_msgs=d["unique_subject_msgs"],
                                      reuses=d["reuses"], p50_le=d["p50_le"], p90_le=d["p90_le"],
                                      p99_le=d["p99_le"], log2_hist=" ".join(map(str, d["log2_hist"]))))
    write_csv(out / "reuse_distances.csv", reuse)
    churn = []
    for (plan, label, config), rows in sorted(groups.items()):
        if plan not in ("churn", "rrcontrols") or "@" not in label:
            continue
        field = "cchurn" if label.startswith("rr-cchurn") else (
            "lchurn" if label.startswith("pub8-lchurn") else "wchurn")
        requested = float(rows[0]["args"][field])
        churn.append(dict(plan=plan, label=label, config=config, family=label.split("@")[0],
                          requested_pairs_or_disconnects_per_s=requested,
                          issued_pairs_or_disconnects_per_s=median(r[field + "_per_s"] for r in rows),
                          applied_sub_inserts_plus_removes_per_s=median(r["sub_changes_per_s"] for r in rows)))
    write_csv(out / "churn_rates.csv", churn)
    if part_b is None or bench is None:
        return probes, churn
    pb_groups = defaultdict(list)
    for row in read_jsonl(part_b / "runs.jsonl"):
        pb_groups[row["label"], row["config"]].append(row)
    pb = [dict(label=label, config=config, n=len(rows),
               in_msgs_per_s=median(r["in_msgs_per_s"] for r in rows),
               cpu_us_per_publish=median(r["cpu_us_per_publish"] for r in rows))
          for (label, config), rows in sorted(pb_groups.items())]
    write_csv(out / "part_b_medians.csv", pb)
    bench_groups = defaultdict(list)
    for line in bench.read_text().splitlines():
        m = re.match(r"BenchmarkCacheServerChurn/subscribers=(\d+)/churn=(\d+)/config=(stock|lockfree)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) Mmsgs/s", line)
        if m:
            bench_groups[int(m[1]), int(m[2]), m[3]].append((float(m[4]), float(m[5])))
    benchmarks = []
    for (subscribers, target, config), rows in sorted(bench_groups.items()):
        baseline = bench_groups[subscribers, target, "stock"]
        benchmarks.append(dict(subscribers=subscribers, target_churn_pairs_per_s=target,
                               config=config, n=len(rows), ns_per_op=median(r[0] for r in rows),
                               Mmsgs_per_s=median(r[1] for r in rows),
                               ratio_vs_parta_off=median(r[1] for r in rows) / median(r[1] for r in baseline)))
    write_csv(out / "benchmark_medians.csv", benchmarks)
    return probes, churn


def plot(probes, churn, out):
    import matplotlib
    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    labels = {"rr": "Quiet request/reply", "rr-wchurn1k": "Request/reply + 1k wildcard pairs/s",
              "pub-nosub": "Publish, no subscribers", "pub-onetime50": "Publish, 50% one-time subjects",
              "js-ack": "JetStream memory", "mqtt-qos0": "MQTT QoS 0", "mqtt-qos1": "MQTT QoS 1"}
    selected = {r["label"]: r for r in probes if r["plan"] == "full"}
    if not labels.keys() <= selected.keys() or not churn:
        raise ValueError("diagnostic plots require the full and churn plans")
    fig, ax = plt.subplots(figsize=(9, 4))
    ax.barh(list(labels.values()), [selected[k]["no_probe_over_probe"] for k in labels], color="#31688e")
    ax.axvline(1, color="black", linestyle="--", linewidth=1)
    ax.invert_yaxis()
    ax.set_xlabel("Median throughput without probe / with probe (stock, n=10 each)")
    ax.set_title("The correctness probe changes some workloads substantially")
    fig.tight_layout()
    fig.savefig(out / "probe_effect.png", dpi=180)
    plt.close(fig)
    families = {"rr-wchurn": "Request/reply: wildcard churn", "pub8-wchurnmatch": "Publish, 8 subscribers: matching wildcard churn",
                "pub8-lchurn": "Publish, 8 subscribers: literal churn"}
    fig, axes = plt.subplots(1, 3, figsize=(13, 4), sharex=True, sharey=True)
    for ax, (family, title) in zip(axes, families.items()):
        ax.plot([0, 20000], [0, 20000], "k--", linewidth=1, label="Target reached")
        for config in ("stock", "parta-off", "lockfree"):
            rows = sorted((r for r in churn if r["family"] == family and r["config"] == config),
                          key=lambda r: r["requested_pairs_or_disconnects_per_s"])
            ax.plot([r["requested_pairs_or_disconnects_per_s"] for r in rows],
                    [r["issued_pairs_or_disconnects_per_s"] for r in rows], "o-", label=config)
        ax.set_title(title, fontsize=9)
        ax.set_xlabel("Requested subscribe/unsubscribe pairs/s")
        ax.set_xticks([0, 5000, 10000, 15000, 20000])
        ax.grid(alpha=.2)
    axes[0].set_ylabel("Issued pairs/s, median of 10 trials")
    axes[-1].legend(fontsize=8)
    fig.tight_layout()
    fig.savefig(out / "churn_targets.png", dpi=180)
    plt.close(fig)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--matrix", nargs="+", type=Path, required=True)
    parser.add_argument("--part-b", type=Path, help="Part B output directory (with --bench)")
    parser.add_argument("--bench", type=Path, help="benchmark raw result file (with --part-b)")
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--plots", action="store_true", help="requires matplotlib")
    args = parser.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    probes, churn = derive(args.matrix, args.part_b, args.bench, args.out)
    if args.plots:
        plot(probes, churn, args.out)
    print(f"Wrote review tables{' and plots' if args.plots else ''} to {args.out}")


if __name__ == "__main__":
    main()
