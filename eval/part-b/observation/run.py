#!/usr/bin/env python3
"""Run the Mac observation-cost experiment against the pinned two-account workload."""
import argparse
import json
import os
from pathlib import Path
import platform
import re
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
SERVER = "b2e189232f5bd6d5a38d3666c688b3484aa42333"
PART_A = "4a7a77c6d5e2e971b0300bfcd211557451beb2fd"
HARNESS = "be931f0533e60b220f1bd0617b8c3e1e272c9137"
COMBINED = "NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1"
OPTIMIZED = "NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1"
FOUR_ARM_SERVER = "cb1a996cc5238b3a00aa13287e4b4e569ea8476a"
FOUR_ARM_PART_A = "df9044811529b4f5987ca37062bb095d5d2cfe44"
ERRORS = ("delivery_missing", "probe_missed", "probe_stale", "probe_errors", "slow_consumers")
SAMPLE = ("time_ns", "combined_version", "combined_lookups", "write_locks",
          "write_lock_wait_ns", "write_lock_held_ns", "off_version", "off_lookups",
          "shadow_lookups", "shadow_hits")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--repeats", type=int, default=10)
    parser.add_argument("--four-arm", action="store_true", help="compare global optimization with static splits")
    parser.add_argument("--duty", action="store_true", help="compare optimized split observation costs")
    args = parser.parse_args()
    if args.duty:
        args.four_arm = True
    if platform.system() != "Darwin" or args.repeats < 1:
        parser.error("requires macOS and at least one timed block")
    out = args.output.resolve()
    out.mkdir()
    go = os.environ.get("GO", "go")
    env = dict(os.environ, CGO_ENABLED="1")
    with (out / "commands.sh").open("w") as log:
        print("# CGO_ENABLED=1 for the Darwin CPU sampler", file=log)

    def command(cmd, cwd=REPO, **kwargs):
        with (out / "commands.sh").open("a") as log:
            print(f"(cd {shlex.quote(str(cwd))} && {shlex.join(list(map(str, cmd)))})",
                  file=log)
        return subprocess.run(cmd, cwd=cwd, env=env, check=True, **kwargs)

    version = command([go, "env", "GOVERSION"], stdout=subprocess.PIPE, text=True).stdout.strip()
    if version != "go1.26.9":
        parser.error(f"expected go1.26.9, got {version}")
    server_revision, part_a = (FOUR_ARM_SERVER, FOUR_ARM_PART_A) if args.four_arm else (SERVER, PART_A)
    (out / "provenance.json").write_text(json.dumps(
        {"server": server_revision, "part_a": part_a, "harness": HARNESS, "host": platform.platform(),
         "cpu_model": subprocess.check_output(["sysctl", "-n", "machdep.cpu.brand_string"], text=True).strip(),
         "go": version, "cpu_source": "Darwin proc_pid_rusage user + system, converted with Mach timebase",
         "baseline": "original Mac static-split workload, 4 server procs, 3s warm-up",
         "measurement_seconds": 65 if args.duty else 8,
         "observer_cadence_seconds": 1 if args.duty or not args.four_arm else None},
        indent=2) + "\n")
    for rev, dest, paths in ((server_revision, out / "server-src", []),
                             (HARNESS, out / "part-c", ["eval/harness"])):
        dest.mkdir()
        archive = command(["git", "archive", rev, *paths], stdout=subprocess.PIPE).stdout
        command(["tar", "-xf", "-"], cwd=dest, input=archive)
    source = out / "server-src" / "server" / "server.go"
    text = source.read_text()
    hook = "\ts.startMatchCachePolicy(opts)"
    if text.count(hook) != 1:
        raise RuntimeError("cannot locate benchmark startup hook")
    hook_file = "four-arm-hook.go.txt" if args.four_arm else "server-hook.go.txt"
    source.write_text(text.replace(hook, "\ts.startBenchmarkCacheObservation()\n" + hook)
                      + (HERE / hook_file).read_text())
    harness = out / "part-c" / "eval" / "harness"
    server = harness / "server.go"
    original = server.read_text()
    start = original.index("func (s *server) cpuSeconds() float64 {")
    end = original.index("\n}", start) + 2
    server_text = original[:start] + """func (s *server) cpuSeconds() float64 {
    return darwinCPUSeconds(s.cmd.Process.Pid)
}""" + original[end:]
    if args.four_arm:
        server_text = server_text.replace("type subsz struct {", """type subsz struct {
    WriteLocks uint64 `json:"num_write_locks"`
    WriteLockHeld uint64 `json:"write_lock_held_ns"`""")
    server.write_text(server_text)
    (harness / "cpu_darwin.go").write_text((HERE / "cpu.go.txt").read_text())
    main_go = harness / "main.go"
    original = main_go.read_text()
    boundary = "\tr.Series = series"
    if original.count(boundary) != 1:
        raise RuntimeError("cannot locate result boundaries")
    if args.four_arm:
        original = original.replace("type acctSnap struct {", """type acctSnap struct {
    writeLocks, writeLockHeld uint64""").replace("type acctResult struct {", """type acctResult struct {
    WriteLocksPerS float64 `json:"write_locks_per_s"`
    WriteLockHeldFraction float64 `json:"write_lock_held_fraction"`""")
        original = original.replace("\tz := srv.accountSublist(w.acct)", """\tz := srv.accountSublist(w.acct)
    s.writeLocks, s.writeLockHeld = z.WriteLocks, z.WriteLockHeld""")
        original = original.replace("\tr.Throughput = r.InMsgsPerS", """\tr.WriteLocksPerS = float64(b.writeLocks-a.writeLocks)/secs
    r.WriteLockHeldFraction = float64(b.writeLockHeld-a.writeLockHeld)/(secs*1e9)
\tr.Throughput = r.InMsgsPerS""", 1)
    main_go.write_text(original.replace(boundary, '''
    fmt.Fprintf(os.Stderr, "bench-window %d %d\\n", a.wall.UnixNano(), b.wall.UnixNano())
''' + boundary))
    command([go, "build", "-o", str(out / "nats"), "."], cwd=out / "server-src")
    command([go, "build", "-o", str(out / "harness"), *map(str, sorted(harness.glob("*.go")))])

    def trial(stage, rep, config, reverse=False, probe=0):
        stem = out / f"{stage}-{rep}-{config}{'-reverse' if reverse else ''}"
        modes = "A:off;B:off" if config == "A" else ("A:off;B:trie" if reverse else "A:trie;B:off")
        if args.four_arm:
            modes = {"A": "A:off;B:off", "B": "A:trie;B:off", "C": "A:scan;B:scan",
                     "D": "A:off;B:scan" if reverse else "A:scan;B:off",
                     "H": "A:scan;B:off", "S": "A:scan;B:off"}[config]
            flags = ["NATS_SLC_BENCH_MODES=" + modes,
                     "NATS_SLC_BENCH_ARM=" + ("D" if config in ("H", "S") else config)]
            if config != "A":
                flags.append(COMBINED if config == "B" else OPTIMIZED)
            if config in ("H", "S"):
                flags.append("NATS_SLC_BENCH_DUTY=" + ("shadow" if config == "S" else "hook"))
        else:
            flags = ["NATS_SLC_BENCH_MODES=" + modes]
            if config != "A":
                flags.append(COMBINED)
        if not args.four_arm and config == "C":
            observe = "diagnostic" if stage == "diagnostic" else "cost"
            flags.append("NATS_SLC_BENCH_OBSERVE=" + observe)
        traffic = ["-pool", "768", "-acctb", "traffic=pub,conns=4,subs=1,pool=512,onetime=.5,rate=100000"]
        if args.four_arm and reverse:
            traffic = ["-pool", "512", "-onetime", ".5",
                       "-acctb", "traffic=pub,conns=4,subs=1,pool=768,rate=100000"]
        cmd = [str(out / "harness"), "-bin", str(out / "nats"), "-port", "14341", "-mport", "18341",
                "-traffic", "pub", "-conns", "4", "-rate", "100000", "-subs", "1", "-procs", "4",
                *traffic,
                "-warmup", "3s", "-dur", "65s" if args.duty and stage == "timed" else "8s",
                "-probe", str(probe), "-label", stage,
                "-config", config, "-rep", str(rep), "-log", str(stem.with_suffix(".log")),
                "-env", ",".join(flags)]
        if config == "A":
            cmd.append("-nocache")
        with stem.with_suffix(".stderr").open("w") as err:
            raw = command(cmd, stdout=subprocess.PIPE, stderr=err).stdout
        stem.with_suffix(".json").write_bytes(raw)
        r = json.loads(raw)
        server_log = stem.with_suffix(".log").read_text()
        actual = re.findall(r"^bench-mode (\w+) (\w+) version=(\d+)$", server_log, re.M)
        if ";".join(f"{a}:{mode}" for a, mode, _ in actual) != modes:
            raise RuntimeError(f"{stem}: unexpected startup modes {actual}")
        accounts = r["accounts"]
        if (len(accounts) != 2 or any(r[key] for key in ERRORS)
                or any(a["delivery_missing"] or abs(a["in_msgs_per_s"] / 400000 - 1) > .025
                       or abs(a["out_msgs_per_s"] / a["in_msgs_per_s"] - 1) > .025 for a in accounts)):
            raise RuntimeError(f"{stem}: mismatched load or delivery error")
        shadow = re.search(r"^bench-shadow-final (\d+) (\d+)$", server_log, re.M)
        samples = [dict(zip(SAMPLE, map(int, line.split()[1:]))) for line in server_log.splitlines()
                   if line.startswith("bench-sample ")]
        if not args.four_arm and config == "C" and (not shadow or int(shadow[1]) == 0 or len(samples) < 2):
            raise RuntimeError(f"{stem}: shadow did not advance or observer did not sample")
        bounds = re.search(r"^bench-window (\d+) (\d+)$", stem.with_suffix(".stderr").read_text(), re.M)
        if not bounds:
            raise RuntimeError(f"{stem}: measurement boundaries missing")
        start, end = map(int, bounds.groups())
        row = {"stage": stage, "rep": rep, "config": config, "reverse": reverse,
               "ns_per_publish": 1e7 * r["server_cpu_pct"] / r["in_msgs_per_s"],
               "ingress": r["in_msgs_per_s"], "timed_ns": end - start,
               "accounts": [{k: a[k] for k in ("account", "in_msgs_per_s", "out_msgs_per_s",
                                                "lookups_per_s", "hit_rate")}
                            for a in accounts],
               "modes": actual, "shadow_final": list(map(int, shadow.groups())) if shadow else None,
               "timed_observer_samples": sum(start <= s["time_ns"] <= end for s in samples),
               "probe_iterations": r["probe_iters"], "errors": sum(r[k] for k in ERRORS)}
        if stage == "diagnostic":
            row["samples"] = [{**s, "time_ns": s["time_ns"] - start} for s in samples
                              if start <= s["time_ns"] <= end]
        if args.four_arm:
            row["effective_flags"] = re.findall(r"^bench-flags (.+)$", server_log, re.M)
            if len(row["effective_flags"]) != 2:
                raise RuntimeError(f"{stem}: actual mechanism flags missing")
            for account, source in zip(row["accounts"], accounts):
                for field in ("write_locks_per_s", "write_lock_held_fraction"):
                    account[field] = source[field]
        if args.duty:
            row["duty"] = True
            if config in ("H", "S"):
                hook = re.search(r"^bench-hook (\d+) (\d+)$", server_log, re.M)
                if not hook or int(hook[1]) == 0:
                    raise RuntimeError(f"{stem}: observer did not sample")
                bursts = []
                for bt, et, lookups, sampled, hits, stable in re.findall(
                    r"^bench-burst (\d+) (\d+) (\d+) (\d+) (\d+) (true|false)$", server_log, re.M
                ):
                    if start <= int(bt) < int(et) <= end and stable == "true" and int(lookups) >= 100:
                        bursts.append({"lookups": int(lookups), "shadow_lookups": int(sampled),
                                       "shadow_hits": int(hits), "start_ns": int(bt)-start,
                                       "end_ns": int(et)-start})
                if config == "H" and any(b["shadow_lookups"] for b in bursts):
                    raise RuntimeError(f"{stem}: shadow is active in hook-only arm")
                if config == "S" and stage == "timed" and sum(b["shadow_lookups"] > 0 for b in bursts) < 3:
                    raise RuntimeError(f"{stem}: fewer than three valid shadow bursts")
                row["bursts"] = bursts
        with (out / "runs.jsonl").open("a") as compact:
            print(json.dumps(row, separators=(",", ":")), file=compact)
        print(stage, rep, config, "reverse" if reverse else "", round(row["ns_per_publish"], 2), flush=True)

    arms = "ADHS" if args.duty else ("ABCD" if args.four_arm else "ABC")
    for mode in arms:
        trial("smoke", 0, mode)
    for rep in range(args.repeats):
        for mode in arms[rep % len(arms):] + arms[:rep % len(arms)]:
            trial("timed", rep, mode)
    if args.duty:
        trial("probe", 0, "S", probe=20)
    elif args.four_arm:
        trial("probe", 0, "D", probe=20)
        trial("probe", 0, "D", reverse=True, probe=20)
    else:
        trial("diagnostic", 0, "C")
        trial("diagnostic", 0, "C", reverse=True)
        trial("probe", 0, "C", probe=20)


if __name__ == "__main__":
    main()
