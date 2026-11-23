#!/usr/bin/env python3
"""Build pinned servers and run serial Part B attribution and fixed-mode trials."""
import argparse
import json
import os
import platform
from pathlib import Path
import shlex
import subprocess

PART_A = "2fa41fbd37b39ceebc34c7492779cdc9241a2007"
STOCK = "64dda80fdd87b41b2afcdc5faf5d846db6c189b0"
HARNESS = "0d603e6aa7860b2105ad35ba2d2b9989c0699d38"
HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]


def run(args, cwd=REPO, **kwargs):
    return subprocess.run(args, cwd=cwd, check=True, **kwargs)


def export(revision, dest, *paths):
    dest.mkdir()
    archive = subprocess.check_output(["git", "archive", revision, *paths], cwd=REPO)
    run(["tar", "-xf", "-"], cwd=dest, input=archive)


def calibrate(go, out):
    original = REPO / "server" / "sublist_cache_test.go"
    replacement = out / "calibration_test.go"
    replacement.write_text(original.read_text() + """
func TestCacheModelHostCosts(t *testing.T) {
    setCacheConfig(t, nil)
    fmt.Printf("MODEL_COSTS %+v\\n", calibrateMatchCache())
}
""")
    overlay = out / "overlay.json"
    # Let Go resolve the overlay key relative to its working directory,
    # including when the caller reached the checkout through a symlink.
    overlay.write_text(json.dumps({"Replace": {"server/sublist_cache_test.go": str(replacement)}}))
    costs = out / "calibration-costs.txt"
    with costs.open("w") as log:
        run([go, "test", "-overlay", str(overlay), "./server", "-run",
             "^TestCacheModelHostCosts$", "-count=3", "-v"], stdout=log)
    if costs.read_text().count("MODEL_COSTS ") != 3:
        raise SystemExit(f"calibration did not produce three samples; see {costs}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="new directory for run artifacts")
    parser.add_argument("--repeats", type=int, default=3)
    parser.add_argument("--study", choices=("attribution", "calibration"), default="attribution")
    parser.add_argument("--smoke", action="store_true", help="run one short fixed OnScan trial")
    args = parser.parse_args()
    out = args.output.resolve()
    out.mkdir()
    go = os.environ.get("GO", "go")
    version = subprocess.check_output([go, "env", "GOVERSION"], cwd=REPO, text=True).strip()
    if version != "go1.26.9":
        raise SystemExit(f"expected go1.26.9, got {version}")

    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=REPO, text=True).strip()
    (out / "provenance.json").write_text(json.dumps(
        {"go": version, "host": platform.platform(), "study": args.study, "stock": STOCK, "part_a": PART_A,
         "harness": HARNESS, "integrated_head": revision}, indent=2) + "\n")
    export(HARNESS, out / "part-c")
    with (HERE / "phase-harness.patch").open("rb") as patch:
        run(["patch", "-p1"], cwd=out / "part-c", stdin=patch)
    if args.study == "calibration":
        with (HERE / "calibration-harness.patch").open("rb") as patch:
            run(["patch", "-p1"], cwd=out / "part-c", stdin=patch)
        calibrate(go, out)
    elif not args.smoke:
        export(STOCK, out / "stock")
        export(PART_A, out / "part-a")
        run([go, "build", "-o", str(out / "nats-stock"), "."], cwd=out / "stock")
        run([go, "build", "-o", str(out / "nats-part-a"), "."], cwd=out / "part-a")
    run([go, "build", "-o", str(out / "nats-integrated"), "."])
    sources = sorted((out / "part-c" / "eval" / "harness").glob("*.go"))
    run([go, "build", "-o", str(out / "harness"), *map(str, sources)])

    fixed = {
        "stock": ("nats-stock", []),
        "part-a-scan": ("nats-part-a", []),
        "integrated-scan": ("nats-integrated", []),
        "adaptive": ("nats-integrated", ["-env=NATS_SLC_POLICY=1"]),
        "off": ("nats-integrated", ["-nocache"]),
        "dense": ("nats-integrated", ["-env=NATS_SLC_INDEX=dense"]),
        "trie": ("nats-integrated", ["-env=NATS_SLC_INDEX=trie"]),
    }
    plans = [
        (f"phase-{length}", ["-phase", f"{length}s", "-dur", f"{duration}s",
                             "-wchurn", "500", "-lchurn", "500"],
         ["stock", "part-a-scan", "integrated-scan", "adaptive", "off"])
        for length, duration in ((5, 30), (15, 60), (8, 32))
    ]
    plans.append(("indexed-churn", ["-dur", "15s", "-wchurn", "2500", "-wchurnmatch"],
                  ["off", "integrated-scan", "dense", "trie"]))
    if args.study == "calibration":
        modes = ["off", "integrated-scan", "dense", "trie"]
        plans = [
            ("phase8", ["-phase", "8s", "-dur", "32s", "-wchurn", "500", "-lchurn", "500"],
             modes + ["adaptive"]),
            ("matched-wildcards", ["-dur", "12s", "-wchurn", "2500", "-wchurnmatch"], modes),
        ]
    if args.smoke:
        plans = [("smoke", ["-dur", "4s", "-wchurn", "100", "-wchurnmatch"], ["integrated-scan"])]
        args.repeats = 1
    with (out / "commands.sh").open("w") as commands, (out / "runs.jsonl").open("w") as compact:
        for plan, flags, modes in plans:
            for rep in range(args.repeats):
                shift = rep % len(modes)
                for mode in modes[shift:] + modes[:shift]:
                    binary, options = fixed[mode]
                    stem = out / f"{plan}-{rep}-{mode}"
                    cmd = [str(out / "harness"), "-bin", str(out / binary),
                           "-traffic", "pub", "-port", "14340" if args.study == "calibration" else "14339",
                           "-mport", "18340" if args.study == "calibration" else "18339",
                           "-conns", "4", "-subs", "1", "-pool", "512", "-procs", "4",
                           "-rate", "20000" if args.smoke else "200000",
                           "-warmup", "1s" if args.smoke else "5s", "-interval", "1s",
                           "-probe", "10", "-label", plan, "-rep", str(rep),
                           "-config", mode, "-log", str(stem.with_suffix(".log")), *flags, *options]
                    print(shlex.join(cmd), file=commands, flush=True)
                    with stem.with_suffix(".snapshots").open("w") as snapshots:
                        result = json.loads(run(cmd, stdout=subprocess.PIPE, stderr=snapshots).stdout)
                    stem.with_suffix(".json").write_text(json.dumps(result) + "\n")
                    keys = ("label", "config", "rep", "window_s", "in_msgs_per_s",
                            "server_cpu_pct", "sub_changes_per_s", "wchurn_per_s",
                            "lchurn_per_s", "matches_per_s", "hit_rate", "probe_iters",
                            "probe_stale", "probe_missed", "probe_errors", "delivery_missing")
                    row = {k: result[k] for k in keys}
                    if mode == "stock":
                        row["matches_per_s"] = row["hit_rate"] = None
                    row["cpu_us_per_publish"] = round(result["server_cpu_pct"] * 10000 /
                                                      result["in_msgs_per_s"], 4)
                    print(json.dumps(row, separators=(",", ":")), file=compact, flush=True)
                    print(plan, rep, mode, round(row["in_msgs_per_s"]), flush=True)


if __name__ == "__main__":
    main()
