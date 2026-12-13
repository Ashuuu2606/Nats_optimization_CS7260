"""Paired blocks of W3 (45 s of one-time subjects, then 45 s over 896 repeated
subjects, 8 publishers at a fixed total rate, one svc.> subscriber), comparing
the policy variants with stock and the two fixed modes.

    python3 eval/mac/policy/w3.py <out.jsonl> <blocks> [arm ...]

Each block runs every arm once, in an order rotated by one per block, with the
same seed. Completed (block, arm) pairs already in the output are skipped, so
rerunning resumes. Server CPU per delivered message comes from the harness,
per half from its segments.
"""
import json
import os
import re
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
BIN = os.path.join(HERE, "bin")
FOUR = "NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1"
ARMS = {
    "STOCK": ("nats-server-stock", "", []),
    "OFF": ("nats-server-int", FOUR, ["-nocache"]),
    "ON": ("nats-server-int", FOUR, []),
    "ADAPT": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1", []),
    "GATE": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1", []),
    "ABORT": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1,NATS_SLC_POLICY_ABORT=1", []),
    "GATE-ABORT": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1", []),
    "TUNED": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1"
              ",NATS_SLC_POLICY_OFF_BELOW=0.75,NATS_SLC_POLICY_KEEP_ABOVE=0.85", []),
    "FAST": ("nats-server-int", FOUR + ",NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1"
             ",NATS_SLC_POLICY_OFF_BELOW=0.75,NATS_SLC_POLICY_KEEP_ABOVE=0.85,NATS_SLC_POLICY_SHADOW_CONTINUOUS=1", []),
}
RATE = os.environ.get("RATE", "80000")  # per publisher, 8 publishers
PHASE, DUR = os.environ.get("PHASE", "45s"), os.environ.get("DUR", "90s")
W3 = ["-traffic", "pub", "-conns", "8", "-subs", "1", "-pool", "896", "-order", "cyclic",
      "-uniq", "seq", "-phase", PHASE, "-phasefirst", "B", "-dur", DUR, "-warmup", "2s",
      "-payload", "16", "-procs", "4", "-interval", "1s", "-rate", RATE, "-probe", "0"]
SWITCH = re.compile(r"\] (\S+ \S+) \[INF\] Match cache (policy|shadow gate) for account \"[^\"]+\": (.*)")


def done(path):
    out = set()
    if os.path.exists(path):
        for line in open(path):
            r = json.loads(line)
            if r.get("complete"):
                out.add((r["block"], r["arm"]))
    return out


def run(path, block, pos, arm):
    binary, env, extra = ARMS[arm]
    log = os.path.join(HERE, "logs", f"{os.path.basename(path)}_b{block}_{arm}.log")
    os.makedirs(os.path.dirname(log), exist_ok=True)
    cmd = [os.path.join(BIN, "harness"), "-bin", os.path.join(BIN, binary), "-env", env,
           "-config", arm, "-label", "w3", "-rep", str(block), "-seed", str(1000 + block),
           "-log", log, *W3, *extra]
    child_env = {k: v for k, v in os.environ.items() if not k.startswith("NATS_SLC") and k != "GOMAXPROCS"}
    p = subprocess.run(cmd, capture_output=True, text=True, env=child_env)
    row = {"block": block, "arm": arm, "position": pos, "exit": p.returncode, "cmd": cmd}
    try:
        row["result"] = json.loads([l for l in p.stdout.splitlines() if l.startswith("{")][-1])
        row["complete"] = p.returncode == 0
    except Exception as e:
        row["complete"], row["error"] = False, f"{e}: {p.stderr[-500:]}"
    events = []
    if os.path.exists(log):
        for line in open(log):
            m = SWITCH.search(line)
            if m:
                events.append({"ts": m.group(1), "kind": m.group(2), "msg": m.group(3)})
    row["policy_log"] = events
    with open(path, "a") as f:
        f.write(json.dumps(row) + "\n")
    print(f"{time.strftime('%H:%M:%S')} block {block} {arm}: exit {p.returncode}, {len(events)} policy events", flush=True)
    time.sleep(5)


def main():
    path, blocks = sys.argv[1], int(sys.argv[2])
    arms = sys.argv[3:] or list(ARMS)
    first = int(os.environ.get("FIRST_BLOCK", "1"))
    for block in range(first, first + blocks):
        for k in range(len(arms)):
            arm = arms[(k + block) % len(arms)]
            if (block, arm) not in done(path):
                run(path, block, k, arm)


if __name__ == "__main__":
    main()
