"""Summarize round 2: the nosub-896 recheck, threshold sensitivity, and the
continuous shadow (throughput and W3).

    python3 eval/mac/policy/analyze2.py
"""
import collections
import json
import os
import statistics as st
import sys
from datetime import datetime

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import analyze as A  # noqa: E402


def tput():
    d, order = collections.defaultdict(lambda: collections.defaultdict(dict)), []
    for r in A.rows("round2.jsonl"):
        rate = r["recv_per_s"] if r["args"]["subs"] != "0" else r["pubs_per_s"]
        d[r["label"]][r["rep"]][r["config"]] = rate
        if r["label"] not in order:
            order.append(r["label"])
    print("== Throughput, median paired ratio (wins/blocks)\n")
    for lab in order:
        reps = list(d[lab].values())
        base = "STOCK" if "STOCK" in reps[0] else "TUNED"
        cells = []
        for a in reps[0]:
            v = [x[a] / x[base] for x in reps if a in x]
            cells.append(f"{a} {st.median(v):.2f}x {sum(y > 1 for y in v)}/{len(v)}")
        print(f"{lab:20} vs {base}: " + " | ".join(cells))


def w3():
    d = collections.defaultdict(dict)
    for r in A.rows("w3-round2.jsonl"):
        if not r.get("complete"):
            continue
        s = {x["phase"]: x for x in r["result"]["segments"]}
        d[r["block"]][r["arm"]] = (r["result"]["server_cpu_ns_per_in_msg"], s["A"]["hit_rate"], A.on_seconds(r, 45.0), r)
    print(f"\n== W3, {len(d)} paired blocks\n")
    print(f"{'arm':11} {'repeated-half hit':>17} {'on s':>5} {'CPU saving vs ADAPT':>20}")
    for a in ["ADAPT", "GATE-ABORT", "TUNED", "FAST"]:
        bs = [b for b in d if a in d[b]]
        v = [100 * (1 - d[b][a][0] / d[b]["ADAPT"][0]) for b in bs]
        print(f"{a:11} {st.median(d[b][a][1] for b in bs):17.3f} {st.median(d[b][a][2] for b in bs):5.1f} "
              f"{st.median(v):+13.1f}% {sum(x > 0 for x in v)}/{len(v)}")
    back = []
    for b in sorted(d):
        r = d[b]["FAST"][3]
        w0 = A.window_start(r["result"])
        for e in r["policy_log"]:
            if e["kind"] == "policy" and "-> OnScan" in e["msg"]:
                t = datetime.strptime(e["ts"], "%Y/%m/%d %H:%M:%S.%f").timestamp() - w0
                if t > 40:
                    back.append(round(t - 45, 1))
    print(f"\nFAST: cache back on {back} s after the switch to repeated subjects")


if __name__ == "__main__":
    tput()
    w3()
