#!/usr/bin/env python3
"""Run the serial Mac changing-cache experiment using the pinned Part C harness."""
import argparse
import json
import os
from pathlib import Path
import platform
import re
import shlex
import subprocess

from report import quality
import time

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
SERVER = "8135d59a56fe05ace0492afe50c2044d07b02355"
PART_A = "df9044811529b4f5987ca37062bb095d5d2cfe44"
HARNESS = "be931f0533e60b220f1bd0617b8c3e1e272c9137"
ARMS = ["off", "scan", "manual", "adaptive"]
OPTIMIZED = "NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1"


def patch(path, old, new):
    text = path.read_text()
    if text.count(old) != 1:
        raise ValueError(f"{path}: missing or ambiguous insertion point")
    path.write_text(text.replace(old, new))


def summarize(raw):
    a, b, c = raw["trace"][0], next(s for s in raw["trace"][1:] if s["NS"] >= raw["half_ns"]), raw["trace"][-1]

    def interval(x, y):
        elapsed = (y["NS"] - x["NS"]) / 1e9
        delivered = y["Delivered"] - x["Delivered"]
        counters = {k: v - x["State"]["Counters"][k] for k, v in y["State"]["Counters"].items()}
        ingress = y["State"]["Ingress"] - x["State"]["Ingress"]
        egress = y["State"]["Egress"] - x["State"]["Egress"]
        return dict(ns=(y["CPU"]-x["CPU"])/max(1, delivered), rate=delivered/elapsed,
                    ingress_rate=ingress/elapsed, delivered=delivered, ingress=ingress,
                    extra=egress-ingress, elapsed=elapsed, lookups= counters["Lookups"]/max(1, delivered),
                    hit_rate=counters["Hits"]/max(1, counters["Lookups"]),
                    literal_pairs=(y["LiteralPairs"]-x["LiteralPairs"])/elapsed,
                    wildcard_pairs=(y["WildcardPairs"]-x["WildcardPairs"])/elapsed,
                    applied_ops=sum(y["State"][k]-x["State"][k] for k in ("Inserts", "Removes"))/elapsed)

    return {"whole": interval(a, c), "a": interval(a, b), "b": interval(b, c),
            "missing": c["Published"]-c["Delivered"], "slow": c["State"]["Slow"]-a["State"]["Slow"]}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("output", type=Path)
    ap.add_argument("stage", choices=["build", "pilot", "study", "optimized", "optimized-confirm"])
    ap.add_argument("--rate", type=int, default=100000, help="per publisher")
    ap.add_argument("--first-churn", type=int, default=500, help="pairs/s")
    ap.add_argument("--opposite-blocks", type=int, choices=range(6), default=5)
    ap.add_argument("--stop-at", type=float, default=float("inf"), help="Unix time to stop timing")
    args = ap.parse_args()
    out = args.output.resolve()
    out.mkdir(parents=True, exist_ok=True)
    go = os.environ.get("GO", "go")

    def cmd(command, cwd=REPO, **kwargs):
        with (out / "commands.sh").open("a") as log:
            print(f"(cd {shlex.quote(str(cwd))} && {shlex.join(command)})", file=log)
        return subprocess.run(command, cwd=cwd, check=True, **kwargs)

    if args.stage == "build":
        version = cmd([go, "env", "GOVERSION"], capture_output=True, text=True).stdout.strip()
        if version != "go1.26.9" or platform.system() != "Darwin":
            ap.error("requires Go 1.26.9 and macOS")
        for ref, name, sub in ((SERVER, "server", []), (HARNESS, "harness", ["eval/harness"])):
            dest = out / name
            dest.mkdir()
            with subprocess.Popen(["git", "archive", ref, *sub], cwd=REPO, stdout=subprocess.PIPE) as archive:
                cmd(["tar", "-xf", "-"], cwd=dest, stdin=archive.stdout)
                archive.stdout.close()
                if archive.wait() != 0:
                    raise RuntimeError(f"git archive failed for {ref}")
        source = out / "server" / "server"
        harness = out / "harness" / "eval" / "harness"
        monitor = "\tmux.HandleFunc(s.basePath(SubszPath), s.HandleSubsz)"
        patch(source / "server.go", monitor, monitor + '\n\tmux.HandleFunc("/part-b-changing", s.changingBenchmarkSample)')
        startup = "\ts.startMatchCachePolicy(opts)"
        patch(source / "server.go", startup, "\ts.changingBenchmarkStart()\n" + startup)
        patch(harness / "main.go", "\tpayload = make([]byte, *payloadSz)",
              "\tpayload = make([]byte, *payloadSz)\n\tif *changing != 0 { runChanging(); return }")
        for target, origin in ((source / "changing_benchmark.go", HERE / "server.go.txt"),
                               (harness / "changing.go", HERE / "harness.go.txt"),
                               (harness / "changing_cpu.go", HERE.parent / "observation" / "cpu.go.txt")):
            target.write_bytes(origin.read_bytes())
        cmd([go, "build", "-o", str(out / "nats"), "."], cwd=out / "server")
        cmd([go, "build", "-o", str(out / "load"), *map(str, sorted(harness.glob("*.go")))])
        (out / "provenance.json").write_text(json.dumps(dict(
            server=SERVER, part_a=PART_A, harness=HARNESS, go=version, host=platform.platform(),
            cpu="proc_pid_rusage RUSAGE_INFO_V2 user+system", server_procs=4, payload=16,
            warmup="none; first-publish learning timed", ports=[15491, 19491]), indent=2) + "\n")
        return

    def trial(kind, mix, rep, arm, seed, pool, seconds, rate, pairs, probe=0):
        stem = out / f"{kind}-{mix}-{rep}-{arm}"
        env = {"off": [], "scan": [], "adaptive": ["-env", "NATS_SLC_POLICY=1"],
               "manual": ["-env", "NATS_SLC_BENCH_MANUAL=1" +
                          (",NATS_SLC_BENCH_START=off" if mix == 2 else "")]}[arm]
        if kind in ("optimized", "optimized-confirm"):
            env = ["-env", ",".join([OPTIMIZED, *env[1:]])]
        argv = [str(out / "load"), "-bin", str(out / "nats"), "-port", "15491", "-mport", "19491",
                "-config", arm, "-changing", str(mix), "-half", f"{seconds}s", "-change-seed", str(seed),
                "-pool", str(pool), "-rate", str(rate), "-conns", "4", "-subs", "1", "-procs", "4",
                "-change-pairs", str(pairs), "-probe", str(probe), "-log", str(stem.with_suffix(".log")),
                *env, *(["-nocache"] if arm == "off" else [])]
        launch_ns = time.time_ns()
        with stem.with_suffix(".stderr").open("w") as stderr:
            proc = cmd(argv, stdout=subprocess.PIPE, stderr=stderr,
                       timeout=min(seconds*2+20, args.stop_at-time.time()))
        raw = json.loads(proc.stdout)
        raw["server_flags"] = env[1].split(",") if env else []
        raw["launch_wall_ns"] = launch_ns
        raw["exit_wall_ns"] = time.time_ns()
        log = stem.with_suffix(".log").read_text()
        raw["events"] = [line for line in log.splitlines() if re.search(r"Match cache policy|benchmark manual switch", line)]
        raw["stage"], raw["rep"], raw["metrics"] = kind, rep, summarize(raw)
        states = [s["State"] for s in raw["trace"]]
        start = 0 if arm == "off" or (arm == "manual" and mix == 2) else 1
        expected = {start}
        if arm in ("adaptive", "manual"):
            expected = {0, 1}
        errors = []
        if states[0]["Mode"] != start or any(s["Mode"] not in expected for s in states):
            errors.append("unexpected account mode")
        if arm in ("off", "scan") and any(
                s["ModeVersion"] != states[0]["ModeVersion"] for s in states):
            errors.append("fixed mode version changed")
        if arm == "manual" and (
                raw["switch"]["State"]["Mode"] != 1-start or states[-1]["Mode"] != 1-start or
                states[-1]["ModeVersion"] != states[0]["ModeVersion"] + 1):
            errors.append("manual boundary switch did not verify")
        raw["validation_errors"] = errors
        with (out / "runs.jsonl").open("a") as report:
            print(json.dumps(raw, separators=(",", ":")), file=report)
        m = raw["metrics"]
        print(kind, mix, rep, arm, round(m["whole"]["ns"], 2), round(m["whole"]["rate"]),
              "half", round(m["a"]["ns"], 2), round(m["b"]["ns"], 2),
              "lookups", round(m["a"]["lookups"], 3), round(m["b"]["lookups"], 3),
              "hits", round(m["a"]["hit_rate"], 3), round(m["b"]["hit_rate"], 3),
              "pairs", round(m["a"]["literal_pairs"]), round(m["b"]["wildcard_pairs"]),
              "missing", m["missing"], "slow", m["slow"], "probe",
              [raw[k] for k in ("probe_iters", "probe_errors", "probe_stale", "probe_missed")], flush=True)
        if errors or m["missing"] or m["slow"] or any(raw[k] for k in ("probe_errors", "probe_stale", "probe_missed")):
            if kind != "optimized-confirm":
                raise RuntimeError(f"{stem}: validation failed: {errors}")
        return raw

    if args.stage == "pilot":
        for rate in (args.rate,):
            for pool in (768, 896):
                rows = [trial("pilot", 1, rate, arm, 21, pool, 14, rate, args.first_churn)
                        for arm in ("scan", "off")]
                if rows[0]["metrics"]["a"]["lookups"] >= .02 or pool == 896:
                    break
        for arm in ("off", "scan"):
            trial("churn-pilot", 5, 0, arm, 25, pool, 10, args.rate, args.first_churn)
        (out / "settings.json").write_text(json.dumps(dict(pool=pool, rate=args.rate, pairs=args.first_churn)))
        for arm in ARMS:
            trial("smoke", 2, 0, arm, 10, pool, 7, args.rate, args.first_churn)
        return

    settings = json.loads((out / "settings.json").read_text())
    used = {}
    if (out / "runs.jsonl").exists():
        for line in (out / "runs.jsonl").read_text().splitlines():
            r = json.loads(line)
            used[(r["stage"], r["mix"], r["rep"], r["mode"])] = r

    def block(kind, mix, rep, shift, seed, probe=0, seconds=45):
        order = ARMS[shift%4:] + ARMS[:shift%4]
        missing = [arm for arm in order if (kind, mix, rep, arm) not in used]
        if time.time() + len(missing)*(seconds*2+7) > args.stop_at:
            return None
        return {arm: used.get((kind, mix, rep, arm)) or trial(
            kind, mix, rep, arm, seed, settings["pool"], seconds, settings["rate"], settings["pairs"], probe)
                for arm in order}

    def manual_headroom(arms):
        m = {arm: r["metrics"]["whole"]["ns"] for arm, r in arms.items()}
        return min(m["off"], m["scan"]) - m["manual"]

    if args.stage == "optimized-confirm":
        if settings != {"pool": 768, "rate": 100000, "pairs": 500}:
            ap.error("optimized confirmation requires the settings from the original optimized block")
        for rep in range(1, 6):
            order = ARMS[(rep-1)%4:] + ARMS[:(rep-1)%4]
            if time.time() + len(order)*97 > args.stop_at:
                print(f"cutoff before confirmation block {rep}", flush=True)
                break
            arms = {}
            for arm in order:
                try:
                    arms[arm] = used.get(("optimized-confirm", 2, rep, arm)) or trial(
                        "optimized-confirm", 2, rep, arm, 510+rep, settings["pool"],
                        45, settings["rate"], settings["pairs"])
                except (subprocess.SubprocessError, ValueError, OSError) as exc:
                    failure = dict(block=rep, arm=arm, reason=str(exc))
                    with (out / "optimized-confirm-failures.jsonl").open("a") as f:
                        print(json.dumps(failure), file=f)
                    print(failure, flush=True)
            issues = quality(arms) if len(arms) == len(ARMS) else ["incomplete block"]
            for arm, row in arms.items():
                issues.extend(f"{arm}: {error}" for error in row["validation_errors"])
            print("block", rep, "checks:", issues or "passed", flush=True)
        return

    if args.stage == "optimized":
        result = block("optimized", 2, 0, 0, 501)
        if result is None:
            ap.error("one complete optimized block does not fit before --stop-at")
        issues = quality(result)
        print("optimized load and delivery checks:", issues or "passed", flush=True)
        if issues:
            raise RuntimeError(f"unmatched optimized block: {issues}")
        return

    screens = {}
    for mix in range(1, 6):
        result = block("screen", mix, 0, mix-1, 100+mix)
        if result is None:
            break
        screens[mix] = result
    if len(screens) != 5:
        return
    valid = [mix for mix, arms in screens.items() if not quality(arms)]
    selected = max(valid, key=lambda mix: manual_headroom(screens[mix])) if valid else 1
    if not valid or manual_headroom(screens[selected]) <= 0:
        selected = 1
    (out / "selection.json").write_text(json.dumps(
        dict(mix=selected, screen_manual_headroom={k: manual_headroom(v) for k, v in screens.items()},
             invalid_screen_blocks={k: quality(v) for k, v in screens.items() if k not in valid})))
    print("confirmation mix", selected, flush=True)
    for rep in range(1, 6):
        if block("confirm", selected, rep, rep-1, 200+rep) is None:
            break
    block("correctness", selected, 0, 2, 301, probe=10, seconds=12)
    if selected in (1, 2):
        for rep in range(1, args.opposite_blocks + 1):
            if block("opposite", 3-selected, rep, rep-1, 400+rep) is None:
                break


if __name__ == "__main__":
    main()
