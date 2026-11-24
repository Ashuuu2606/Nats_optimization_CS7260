#!/usr/bin/env python3
"""Runs Krteyu's eval/part-b/run.py with the server and the harness pinned to
separate cores, without changing run.py:

    python3 eval/pace/part_b_pinned.py <part-b checkout>/eval/part-b/run.py <output dir> [--repeats N]

SERVER_CPUS and CLIENT_CPUS (from eval/pace/cpus.py) must be set. Each harness
command run.py starts is prefixed with `taskset -c $CLIENT_CPUS`, and its -bin
is replaced by a wrapper that execs the server under `taskset -c` on the first
-procs CPUs of SERVER_CPUS (exec keeps the PID, so the harness still measures
and stops the server itself). <output dir>/pinning.json records the CPU model,
the node and the core lists.

PARTB_RATE replaces run.py's -rate (200000 messages/s per connection over 4
connections, an 800k messages/s offered-load ceiling): 0 removes the cap, so
the modes run flat out and throughput measures capacity. Unset keeps run.py's
rate. The value used is recorded in pinning.json.

run.py builds its harness from HARNESS = 0d603e6a, the tip of the deleted
part-c-eval branch, which a fresh clone does not have. 9b874273 on
part-c-results has the same eval/harness tree (88e979f4), and
phase-harness.patch applies to it, so HARNESS is pointed there
(PARTB_HARNESS overrides).
"""
import importlib.util
import json
import os
import platform
import stat
import subprocess
import sys
import tempfile
from pathlib import Path

SAME_HARNESS = "9b874273bc50b781496b408564607a3235c8f752"


def cpu_list(s):
    out = []
    for part in s.split(","):
        if part:
            lo, _, hi = part.partition("-")
            out.extend(range(int(lo), int(hi or lo) + 1))
    return out


def cpu_model():
    try:
        for line in open("/proc/cpuinfo"):
            if line.startswith("model name"):
                return line.split(":", 1)[1].strip()
    except OSError:
        pass
    return platform.processor()


def main():
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    run_py = Path(sys.argv[1]).resolve()
    server_pool = cpu_list(os.environ["SERVER_CPUS"])
    client_cpus = os.environ["CLIENT_CPUS"]

    spec = importlib.util.spec_from_file_location("partb_run", run_py)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    mod.HARNESS = os.environ.get("PARTB_HARNESS", SAME_HARNESS)

    rate = os.environ.get("PARTB_RATE")
    if rate is not None and not rate.isdigit():
        sys.exit("PARTB_RATE must be a non-negative integer, got %r" % rate)
    wrappers = Path(tempfile.mkdtemp(prefix="partb-pin-"))
    original_run = mod.run

    def server_wrapper(binary, procs):
        cpus = ",".join(map(str, server_pool[:procs]))
        w = wrappers / ("%s-%d" % (Path(binary).name, procs))
        if not w.exists():
            w.write_text('#!/bin/sh\nexec taskset -c %s %s "$@"\n' % (cpus, binary))
            w.chmod(w.stat().st_mode | stat.S_IXUSR)
        return str(w)

    def pinned_run(args, **kwargs):
        args = list(args)
        if args and str(args[0]).endswith("/harness") and "-bin" in args:
            procs = int(args[args.index("-procs") + 1]) if "-procs" in args else len(server_pool)
            if procs <= 0 or procs > len(server_pool):
                procs = len(server_pool)
            i = args.index("-bin")
            args[i + 1] = server_wrapper(args[i + 1], procs)
            if rate is not None and "-rate" in args:
                args[args.index("-rate") + 1] = rate
            args = ["taskset", "-c", client_cpus] + args
        return original_run(args, **kwargs)

    mod.run = pinned_run
    out = Path(sys.argv[2]).resolve()
    sys.argv = [str(run_py)] + sys.argv[2:]
    mod.main()

    try:
        lscpu = subprocess.run(["lscpu"], capture_output=True, text=True).stdout
    except OSError:
        lscpu = ""
    (out / "pinning.json").write_text(json.dumps({
        "cpu_model": cpu_model(), "node": platform.node(),
        "slurm_job": os.environ.get("SLURM_JOB_ID"),
        "server_cpus_pool": os.environ["SERVER_CPUS"], "client_cpus": client_cpus,
        "harness_commit": mod.HARNESS, "rate_per_conn": rate if rate is not None else "run.py default",
        "lscpu": lscpu,
    }, indent=2) + "\n")


if __name__ == "__main__":
    main()
