"""Summarize results: per workload, medians and paired ratios against a baseline arm."""
import json, statistics as st, sys
from collections import defaultdict
import os

HERE = os.path.dirname(os.path.abspath(__file__))

def load(path):
    R = defaultdict(lambda: defaultdict(dict))
    for l in open(path):
        d = json.loads(l)
        subs = int(d["args"].get("subs", 0))
        d["tput"] = d["recv_per_s"] if subs > 0 else d["pubs_per_s"]
        d["loss"] = (1 - d["recv_per_s"] / d["pubs_per_s"]) if subs > 0 and d["pubs_per_s"] else 0
        R[d["label"]][d["config"]][d["rep"]] = d
    return R

def table(path, base, arms):
    R = load(path)
    print(f"\n== {path} (throughput, ratio to {base}: median [min, max] wins)")
    for label, c in R.items():
        row = f"{label:22s} {base} {st.median(x['tput'] for x in c[base].values())/1e3:7.0f}k"
        for a in arms:
            if a not in c: continue
            r = sorted(c[a][k]["tput"] / c[base][k]["tput"] for k in c[a] if k in c[base])
            row += f" | {a} {st.median(x['tput'] for x in c[a].values())/1e3:7.0f}k {st.median(r):.2f}x [{r[0]:.2f},{r[-1]:.2f}] {sum(x>1 for x in r)}/{len(r)}"
        loss = max(x["loss"] for arm in c.values() for x in arm.values())
        print(row + f" | max loss {100*loss:.2f}%")

table(HERE + "/results/t1.jsonl", "STOCK", ["FULL", "LIVE"])
table(HERE + "/results/t1b.jsonl", "STOCK", ["FULL", "LIVE"])
table(HERE + "/results/t2.jsonl", "STOCK", ["FULL", "LIVE", "LIVE-noadmit"])
table(HERE + "/results/t3.jsonl", "LIVE", ["LIVE-noadmit", "LIVE-no-lockfree", "LIVE-no-optstore", "LIVE-no-selrb"])
