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
ERRORS = ("delivery_missing", "probe_missed", "probe_stale", "probe_errors", "slow_consumers")
SAMPLE = ("time_ns", "combined_version", "combined_lookups", "write_locks",
          "write_lock_wait_ns", "write_lock_held_ns", "off_version", "off_lookups",
          "shadow_lookups", "shadow_hits")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--repeats", type=int, default=10)
    args = parser.parse_args()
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
    (out / "provenance.json").write_text(json.dumps(
        {"server": SERVER, "part_a": PART_A, "harness": HARNESS, "host": platform.platform(),
         "cpu_model": subprocess.check_output(["sysctl", "-n", "machdep.cpu.brand_string"], text=True).strip(),
         "go": version, "cpu_source": "Darwin proc_pid_rusage user + system, converted with Mach timebase",
         "baseline": "original Mac static-split runner, 4 server procs, 3s warm-up, 8s window",
         "observer_cadence_seconds": 1}, indent=2) + "\n")
    for rev, dest, paths in ((SERVER, out / "server-src", []),
                             (HARNESS, out / "part-c", ["eval/harness"])):
        dest.mkdir()
        archive = command(["git", "archive", rev, *paths], stdout=subprocess.PIPE).stdout
        command(["tar", "-xf", "-"], cwd=dest, input=archive)
    source = out / "server-src" / "server" / "server.go"
    text = source.read_text()
    hook = "\ts.startMatchCachePolicy(opts)"
    if text.count(hook) != 1:
        raise RuntimeError("cannot locate benchmark startup hook")
    source.write_text(text.replace(hook, "\ts.startBenchmarkCacheObservation()\n" + hook)
                      + (HERE / "server-hook.go.txt").read_text())
    harness = out / "part-c" / "eval" / "harness"
    server = harness / "server.go"
    original = server.read_text()
    start = original.index("func (s *server) cpuSeconds() float64 {")
    end = original.index("\n}", start) + 2
    server.write_text(original[:start] + """func (s *server) cpuSeconds() float64 {
    return darwinCPUSeconds(s.cmd.Process.Pid)
}""" + original[end:])
    (harness / "cpu_darwin.go").write_text((HERE / "cpu.go.txt").read_text())
    main_go = harness / "main.go"
    original = main_go.read_text()
    boundary = "\tr.Series = series"
    if original.count(boundary) != 1:
        raise RuntimeError("cannot locate result boundaries")
    main_go.write_text(original.replace(boundary, '''
    fmt.Fprintf(os.Stderr, "bench-window %d %d\\n", a.wall.UnixNano(), b.wall.UnixNano())
''' + boundary))
    command([go, "build", "-o", str(out / "nats"), "."], cwd=out / "server-src")
    command([go, "build", "-o", str(out / "harness"), *map(str, sorted(harness.glob("*.go")))])

    def trial(stage, rep, config, reverse=False, probe=0):
        stem = out / f"{stage}-{rep}-{config}{'-reverse' if reverse else ''}"
        modes = "A:off;B:off" if config == "A" else ("A:off;B:trie" if reverse else "A:trie;B:off")
        flags = ["NATS_SLC_BENCH_MODES=" + modes]
        if config != "A":
            flags.append(COMBINED)
        if config == "C":
            observe = "diagnostic" if stage == "diagnostic" else "cost"
            flags.append("NATS_SLC_BENCH_OBSERVE=" + observe)
        args = [str(out / "harness"), "-bin", str(out / "nats"), "-port", "14341", "-mport", "18341",
                "-traffic", "pub", "-conns", "4", "-rate", "100000", "-subs", "1", "-procs", "4",
                "-pool", "768", "-acctb", "traffic=pub,conns=4,subs=1,pool=512,onetime=.5,rate=100000",
                "-warmup", "3s", "-dur", "8s", "-probe", str(probe), "-label", stage,
                "-config", config, "-rep", str(rep), "-log", str(stem.with_suffix(".log")),
                "-env", ",".join(flags)]
        if config == "A":
            args.append("-nocache")
        with stem.with_suffix(".stderr").open("w") as err:
            raw = command(args, stdout=subprocess.PIPE, stderr=err).stdout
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
        if config == "C" and (not shadow or int(shadow[1]) == 0 or len(samples) < 2):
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
        with (out / "runs.jsonl").open("a") as compact:
            print(json.dumps(row, separators=(",", ":")), file=compact)
        print(stage, rep, config, "reverse" if reverse else "", round(row["ns_per_publish"], 2), flush=True)

    for mode in "ABC":
        trial("smoke", 0, mode)
    for rep in range(args.repeats):
        for mode in "ABC"[rep % 3:] + "ABC"[:rep % 3]:
            trial("timed", rep, mode)
    trial("diagnostic", 0, "C")
    trial("diagnostic", 0, "C", reverse=True)
    trial("probe", 0, "C", probe=20)


if __name__ == "__main__":
    main()
