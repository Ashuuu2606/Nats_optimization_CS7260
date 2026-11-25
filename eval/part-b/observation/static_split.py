#!/usr/bin/env python3
"""Reproduce the Mac fixed-mode and static-split trials preceding observation."""
import argparse
import json
import os
from pathlib import Path
import re
import shlex
import subprocess

from run import HERE, REPO, SERVER, PART_A, HARNESS, COMBINED, ERRORS


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--smoke", action="store_true", help="verify one split trial")
    args = parser.parse_args()
    out = args.output.resolve()
    out.mkdir()
    go = os.environ.get("GO", "go")

    def command(cmd, cwd=REPO, **kwargs):
        with (out / "commands.sh").open("a") as log:
            print(f"(cd {shlex.quote(str(cwd))} && {shlex.join(cmd)})", file=log)
        return subprocess.run(cmd, cwd=cwd, check=True, **kwargs)

    version = command([go, "env", "GOVERSION"], stdout=subprocess.PIPE, text=True).stdout.strip()
    if version != "go1.26.9":
        parser.error(f"expected Go 1.26.9, got {version}")
    (out / "provenance.json").write_text(json.dumps(
        {"server": SERVER, "part_a": PART_A, "harness": HARNESS, "go": version,
         "cpu_source": "pinned harness macOS ps cumulative user + system"}, indent=2) + "\n")
    for revision, name, paths in ((SERVER, "src", []), (HARNESS, "part-c", ["eval/harness"])):
        dest = out / name
        dest.mkdir()
        archive = command(["git", "archive", revision, *paths], stdout=subprocess.PIPE).stdout
        command(["tar", "-xf", "-"], cwd=dest, input=archive)
    server = out / "src" / "server" / "server.go"
    text = server.read_text()
    marker = "\ts.startMatchCachePolicy(opts)"
    if text.count(marker) != 1:
        raise RuntimeError("cannot locate benchmark startup hook")
    server.write_text(text.replace(marker, "\ts.verifyBenchmarkMatchCacheModes()\n" + marker)
                      + "\n" + (HERE / "static-hook.go.txt").read_text())
    command([go, "build", "-o", str(out / "nats"), "."], cwd=out / "src")
    sources = sorted((out / "part-c" / "eval" / "harness").glob("*.go"))
    command([go, "build", "-o", str(out / "harness"), *map(str, sources)])

    def trial(label, rep, mode, workload, expected, probe=0):
        stem = out / f"{label}-{rep}-{mode}"
        env = "NATS_SLC_BENCH_MODES=" + expected
        if mode in ("combined", "split"):
            env += "," + COMBINED
        cmd = [str(out / "harness"), "-bin", str(out / "nats"), "-port", "14341", "-mport", "18341",
               "-traffic", "pub", "-conns", "4", "-rate", "100000", "-subs", "1", "-procs", "4",
               "-warmup", "2s" if probe else "3s", "-dur", "5s" if probe else "8s",
               "-probe", str(probe), "-config", mode, "-rep", str(rep), "-label", label,
               "-log", str(stem.with_suffix(".log")), "-env", env, *workload]
        if mode == "off":
            cmd.append("-nocache")
        with stem.with_suffix(".stderr").open("w") as err:
            raw = command(cmd, stdout=subprocess.PIPE, stderr=err).stdout
        stem.with_suffix(".json").write_bytes(raw)
        r = json.loads(raw)
        log = stem.with_suffix(".log").read_text()
        modes = re.findall(r"^bench-mode (\S+) (\S+) version=(\d+)$", log, re.M)
        if ";".join(f"{a}:{m}" for a, m, _ in modes) != expected:
            raise RuntimeError(f"{stem}: unexpected startup modes {modes}")
        ingress = r["in_msgs_per_s"]
        accounts = r.get("accounts", [])
        if (any(r[k] for k in ERRORS) or abs(ingress / (800000 if accounts else 400000) - 1) >= .025
                or any(abs(a["in_msgs_per_s"] / 400000 - 1) >= .025 or a["delivery_missing"]
                       for a in accounts)):
            raise RuntimeError(f"{stem}: unmatched load or delivery errors")
        row = compact(r, modes)
        with (out / "runs.jsonl").open("a") as compact_file:
            print(json.dumps(row, separators=(",", ":")), file=compact_file)
        print(label, rep, mode, round(row["ns_per_publish"], 1), flush=True)

    b = "traffic=pub,conns=4,subs=1,rate=100000,"
    two = ["-pool", "768", "-acctb", b + "pool=512,onetime=.5"]
    if args.smoke:
        trial("two", 0, "split", two, "A:trie;B:off", probe=20)
        return

    def matrix(label, workload, configs, start, stop):
        for rep in range(start, stop):
            shift = rep % len(configs)
            for mode in configs[shift:] + configs[:shift]:
                target = {"off": "off", "combined": "trie", "split": "trie", "scan": "scan"}[mode]
                expected = (f"A:{target};B:{'off' if mode == 'split' else target}" if label == "two"
                            else f"$G:{target}")
                trial(label, rep, mode, workload, expected)

    matrix("single-reuse", ["-pool", "768"], ["off", "combined"], 0, 5)
    matrix("single-unique", ["-pool", "512", "-onetime", ".5"], ["off", "combined"], 0, 5)
    matrix("two", two, ["off", "combined", "split", "scan"], 0, 5)
    trial("probe-reuse", 0, "split", two, "A:trie;B:off", probe=20)
    trial("probe-unique", 0, "split", ["-pool", "512", "-onetime", ".5", "-acctb", b + "pool=768"],
          "A:off;B:trie", probe=20)
    matrix("two", two, ["off", "combined", "split"], 5, 15)


def compact(raw, modes):
    return {"label": raw["label"], "rep": raw["rep"], "mode": raw["config"],
            "ns_per_publish": 1e7 * raw["server_cpu_pct"] / raw["in_msgs_per_s"],
            "ingress": raw["in_msgs_per_s"], "delivered": raw["out_msgs_per_s"],
            "modes": modes, "probe_iterations": raw["probe_iters"],
            "errors": sum(raw[k] for k in ERRORS),
            "accounts": [{k: a[k] for k in ("account", "in_msgs_per_s", "out_msgs_per_s",
                                            "lookups_per_s", "hit_rate", "delivery_missing")}
                         for a in raw.get("accounts", [])]}


if __name__ == "__main__":
    main()
