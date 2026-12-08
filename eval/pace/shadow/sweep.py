#!/usr/bin/env python3
"""Calibration and uncapped throughput sweeps with the binaries that run.py built.

    sweep.py OUT calibrate [--blocks 3]
    sweep.py OUT calibrate-report
    sweep.py OUT tput --off-below X --keep-above Y [--blocks 10]
    sweep.py OUT tput-report

OUT is a directory where `run.py OUT build` has run. CPU lists come from
cpus.py as for run.py; the server's GOMAXPROCS is the size of its list, so a
4-core and an 8-core sweep need separate allocations and write separate files
(calib-p4.jsonl, tput-p8.jsonl, ...). Every run starts a fresh server, arm
order rotates by one each block, and completed (workload, arm, block) runs are
skipped on resume.

calibrate runs the cache always on (scan) against fixed Off over workloads
below, at and above the cache size, and suggests the off/keep thresholds for
run.py --extra-arms tuned,fast and for tput: the cache paid on the M4 only
above about 85% hits, but the break-even depends on the machine.
"""
import argparse
import collections
import fcntl
import hashlib
import json
import os
import platform
import statistics
import subprocess
import time
from pathlib import Path

from run import SERVER

FULL = "NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1,NATS_SLC_SELRB=1"
W = ["-warmup", "5s", "-dur", "20s"]
PUB = ["-traffic", "pub", "-conns", "8"]

CALIBRATE = {f"nosub-{n}": [*PUB, "-subs", "0", "-pool", str(n)] for n in (896, 1152, 1280, 1536, 2048, 4096, 16384)}
CALIBRATE |= {
    "nosub-zipf1.1-2048": [*PUB, "-subs", "0", "-pool", "2048", "-zipf", "1.1"],
    "nosub-zipf1.1-16384": [*PUB, "-subs", "0", "-pool", "16384", "-zipf", "1.1"],
    "nosub-zipf1.3-8192": [*PUB, "-subs", "0", "-pool", "8192", "-zipf", "1.3"],
    **{f"churn-{n}": [*PUB, "-subs", "8", "-lchurn", "500", "-pool", str(n)] for n in (896, 2048, 4096, 16384)},
    "wchurnmatch500-896": [*PUB, "-subs", "8", "-wchurn", "500", "-wchurnmatch", "-pool", "896"],
    "steady-896": [*PUB, "-subs", "8", "-pool", "896"],
    "steady-2048": [*PUB, "-subs", "8", "-pool", "2048"],
}
TPUT = {**CALIBRATE}
TPUT |= {
    "churn-512": [*PUB, "-subs", "8", "-lchurn", "500", "-pool", "512"],
    "wchurnmatch2000-896": [*PUB, "-subs", "8", "-wchurn", "2000", "-wchurnmatch", "-pool", "896"],
    "nosub-2048-c4": ["-traffic", "pub", "-conns", "4", "-subs", "0", "-pool", "2048"],
    "nosub-2048-c16": ["-traffic", "pub", "-conns", "16", "-subs", "0", "-pool", "2048"],
    "reqrep": ["-traffic", "reqrep", "-inflight", "32"],
    "reqrep-lchurn200": ["-traffic", "reqrep", "-inflight", "32", "-lchurn", "200"],
    "phase20s-896": [*PUB, "-subs", "8", "-pool", "896", "-phase", "20s", "-warmup", "2s", "-dur", "120s"],
    "phase60s-896": [*PUB, "-subs", "8", "-pool", "896", "-phase", "60s", "-warmup", "2s", "-dur", "120s"],
}
ARMS = {"calibrate": ("scan", "off"), "tput": ("stock", "adaptive", "tuned", "fast", "off")}


def mask(spec):
    return {i for part in spec.split(",") if part for lo, *hi in [list(map(int, part.split("-")))]
            for i in range(lo, (hi or [lo])[0] + 1)}


def env_for(arm, off, keep):
    if arm == "stock":
        return ""
    env = FULL
    if arm in ("adaptive", "tuned", "fast"):
        env += ",NATS_SLC_POLICY=1"
    if arm in ("tuned", "fast"):
        env += f",NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1,NATS_SLC_POLICY_OFF_BELOW={off},NATS_SLC_POLICY_KEEP_ABOVE={keep}"
    if arm == "fast":
        env += ",NATS_SLC_POLICY_SHADOW_CONTINUOUS=1"
    return env


def rate(r):
    if r["args"]["traffic"] == "reqrep":
        return r["reqs_per_s"]
    return r["recv_per_s"] if r["args"]["subs"] != "0" else r["pubs_per_s"]


def load(path):
    return [json.loads(l) for l in path.read_text().splitlines()] if path.exists() else []


def report(path, arms, base):
    by = collections.defaultdict(lambda: collections.defaultdict(dict))
    order = []
    for r in load(path):
        if "error" in r:
            continue
        by[r["label"]][r["block"]][r["arm"]] = r
        if r["label"] not in order:
            order.append(r["label"])
    out = []
    for label in order:
        blocks = [b for b in by[label].values() if set(arms) <= b.keys()]
        if not blocks:
            continue
        cells = {}
        for a in arms:
            v = [rate(b[a]) / rate(b[base]) for b in blocks]
            cells[a] = (statistics.median(v), sum(x > 1 for x in v), len(v))
        hit = statistics.median(b[arms[0]].get("hit_rate") or 0 for b in blocks)
        out.append((label, statistics.median(rate(b[base]) for b in blocks), cells, hit))
    return out


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("out", type=Path)
    p.add_argument("stage", choices=("calibrate", "calibrate-report", "tput", "tput-report"))
    p.add_argument("--blocks", type=int, default=None)
    p.add_argument("--only", default="", help="comma list of workloads to run (default all)")
    p.add_argument("--off-below", type=float, default=None)
    p.add_argument("--keep-above", type=float, default=None)
    p.add_argument("--server-cpus", default=os.environ.get("SERVER_CPUS", ""))
    p.add_argument("--client-cpus", default=os.environ.get("CLIENT_CPUS", ""))
    p.add_argument("--procs", type=int, default=None, help="reports: which core count's file to read")
    args = p.parse_args()
    out = args.out.resolve()
    procs = args.procs or len(mask(args.server_cpus)) or 4
    kind = args.stage.split("-")[0]
    results = out / f"{'calib' if kind == 'calibrate' else 'tput'}-p{procs}.jsonl"

    if args.stage == "calibrate-report":
        rows = report(results, ("scan", "off"), "off")
        print(f"| Workload | Hit rate (on) | On / Off | Wins |\n|---|---:|---:|---:|")
        for label, _, c, hit in sorted(rows, key=lambda x: -x[3]):
            print(f"| {label} | {hit:.2f} | {c['scan'][0]:.2f}x | {c['scan'][1]}/{c['scan'][2]} |")
        lose = [hit for _, _, c, hit in rows if c["scan"][0] < 1]
        win = [hit for _, _, c, hit in rows if c["scan"][0] >= 1 and hit > max(lose, default=0)]
        odd = [label for label, _, c, hit in rows if c["scan"][0] >= 1 and hit <= max(lose, default=0)]
        if odd:
            print(f"\nOn wins below the highest losing hit rate in {', '.join(odd)}; check these before trusting the suggestion.")
        if lose and win:
            lo, hi = max(lose), min(min(win), 0.99)
            # Just above the highest losing hit rate, with up to ten points of
            # hysteresis below the lowest winning one (M4: 0.72, 0.86 -> 0.75, 0.85).
            off = round(min(lo + 0.03, hi), 2)
            keep = round(max(off, min(off + 0.10, hi - 0.01)), 2)
            print(f"\nOn loses up to {lo:.2f} hits and wins from {hi:.2f}. Suggested: --off-below {off} --keep-above {keep}")
        else:
            print("\nNo clean separation by hit rate; inspect the table before choosing thresholds.")
        return
    if args.stage == "tput-report":
        arms = ARMS["tput"]
        rows = report(results, arms, "stock")
        print("| Workload | Stock/s | " + " | ".join(f"{a}/stock" for a in arms[1:]) + " | fast/adaptive |")
        print("|---|---:|" + "---:|" * len(arms))
        by = collections.defaultdict(dict)
        for r in load(results):
            if "error" not in r:
                by[(r["label"], r["block"])][r["arm"]] = r
        for label, stock, c, _ in rows:
            v = [rate(b["fast"]) / rate(b["adaptive"]) for (l, _), b in by.items() if l == label and {"fast", "adaptive"} <= b.keys()]
            rel = f"{statistics.median(v):.2f}x {sum(x > 1 for x in v)}/{len(v)}"
            print(f"| {label} | {stock / 1e3:,.0f}k | " + " | ".join(f"{c[a][0]:.2f}x {c[a][1]}/{c[a][2]}" for a in arms[1:]) + f" | {rel} |")
        return

    # Same checks as run.py before any timed run.
    pins = json.loads((out / "provenance.json").read_text())
    if pins["server"] != SERVER:
        p.error(f"{out} was built from {pins['server']}, not {SERVER}; rebuild with run.py in a fresh directory")
    for name, digest in pins["binary_sha256"].items():
        if hashlib.sha256((out / name).read_bytes()).hexdigest() != digest:
            p.error(f"{name} differs from the recorded build")
    if platform.system() == "Linux":
        if not args.server_cpus or not args.client_cpus or mask(args.server_cpus) & mask(args.client_cpus):
            p.error("Linux needs disjoint --server-cpus and --client-cpus from cpus.py")
        if not os.environ.get("SLURM_JOB_ID"):
            p.error("timed Linux runs require the exclusive Slurm allocation")
    if kind == "tput" and not (args.off_below and args.keep_above and 0 < args.off_below <= args.keep_above < 1):
        p.error("tput needs 0 < --off-below <= --keep-above < 1, from calibrate-report")
    blocks = args.blocks or (3 if kind == "calibrate" else 10)
    arms = ARMS[kind]
    workloads = CALIBRATE if kind == "calibrate" else TPUT
    if args.only:
        workloads = {k: v for k, v in workloads.items() if k in args.only.split(",")}
    spec_file = out / f"{results.stem}.spec.json"
    spec = dict(arms=list(arms), off_below=args.off_below, keep_above=args.keep_above, procs=procs,
                server_cpus=args.server_cpus, client_cpus=args.client_cpus, host=platform.node())
    if spec_file.exists() and json.loads(spec_file.read_text()) != spec:
        p.error(f"settings differ from {spec_file}; use a fresh directory or the same settings")
    spec_file.write_text(json.dumps(spec) + "\n")
    lock = (out / ".runner.lock").open("w")  # shares run.py's lock and ports
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)

    # Failed runs are retried on resume.
    done = {(r["label"], r["arm"], r["block"]) for r in load(results) if "error" not in r}
    for block in range(1, blocks + 1):
        for label, flags in workloads.items():
            order = arms[block % len(arms):] + arms[:block % len(arms)]
            for arm in order:
                if (label, arm, block) in done:
                    continue
                log = out / f"{results.stem}-{label}-{arm}-{block}.log"
                argv = [str(out / "load"), "-bin", str(out / ("stock" if arm == "stock" else "nats")),
                        "-port", "15495", "-mport", "19495", "-procs", str(procs), "-probe", "0",
                        "-config", arm, "-label", label, "-rep", str(block), "-env", env_for(arm, args.off_below, args.keep_above),
                        "-log", str(log), *W, *flags, *(["-nocache"] if arm == "off" else []),
                        *(["-w3-stock"] if arm == "stock" else [])]
                if args.server_cpus and args.client_cpus:
                    argv = ["taskset", "-c", args.client_cpus, *argv,
                            "-servercpus", args.server_cpus, "-clientcpus", args.client_cpus]
                try:
                    proc = subprocess.run(argv, capture_output=True, text=True, timeout=200)
                    lines = [l for l in proc.stdout.splitlines() if l.startswith("{")]
                    row = json.loads(lines[-1]) if proc.returncode == 0 and lines else {"error": proc.stderr[-500:]}
                except subprocess.TimeoutExpired:
                    row = {"error": "timed out"}
                row.update(label=label, arm=arm, block=block, procs=procs)
                with results.open("a") as f:
                    f.write(json.dumps(row, separators=(",", ":")) + "\n")
                print(f"{time.strftime('%H:%M:%S')} {label} {arm} block {block}: "
                      + ("error" if "error" in row else f"{rate(row):,.0f}/s hit {row.get('hit_rate') or 0:.2f}"), flush=True)


if __name__ == "__main__":
    main()
