"""Summarize the overnight results.

    python3 eval/mac/policy/analyze.py

W3 (exp/results/w3.jsonl): server CPU per delivered message, whole run and per
half, paired by block. A run counts only if it delivered at least 99% of the
offered rate in each half. "Oracle" is fixed Off in the one-time half plus
fixed On in the repeated half, the best any switching rule could do without
paying for a switch. Time with the cache on in the one-time half comes from
the policy's own switch log.

Throughput (exp/results/tput.jsonl): median delivered rate per arm, and the
ratio to stock and to the deployed policy (LIVE) paired by block.
"""
import collections
import json
import os
import re
import statistics as st
from datetime import datetime

HERE = os.path.dirname(os.path.abspath(__file__))
RES = os.path.join(HERE, "results")
# Block 1 of W3 ran while the laptop recharged from 2% after a low-power
# sleep. Its first six runs cost 10 to 30% more CPU and fall steadily, so the
# block is dropped. The runs are kept in w3.jsonl.
EXCLUDE_W3_BLOCKS = {1}


def rows(name):
    p = os.path.join(RES, name)
    return [json.loads(l) for l in open(p)] if os.path.exists(p) else []


def seg(res, phase):
    for s in res.get("segments") or []:
        if s["phase"] == phase:
            return s
    return None


def window_start(res):
    m = re.match(r"(.*T\d\d:\d\d:\d\d)(?:\.(\d+))?(.*)", res["window_start"])
    return datetime.fromisoformat(f"{m.group(1)}.{(m.group(2) or '0').ljust(6, '0')[:6]}{m.group(3)}").timestamp()


def on_seconds(row, end):
    """Seconds with the cache on between the window start and end, from the
    policy's switch log. The run starts with the cache on."""
    w0 = window_start(row["result"])
    t_prev, on, total = 0.0, True, 0.0
    for e in row["policy_log"]:
        m = re.match(r"(\w+) -> (\w+)", e["msg"]) if e["kind"] == "policy" else None
        if not m:
            continue
        t = datetime.strptime(e["ts"], "%Y/%m/%d %H:%M:%S.%f").timestamp() - w0
        t = min(max(t, 0.0), end)
        if on:
            total += t - t_prev
        t_prev, on = t, m.group(2) != "Off"
    if on:
        total += end - t_prev
    return total


def w3():
    data = collections.defaultdict(dict)
    for r in rows("w3.jsonl"):
        if not r.get("complete") or r["block"] in EXCLUDE_W3_BLOCKS:
            continue
        res = r["result"]
        a, b = seg(res, "B"), seg(res, "A")
        if not a or not b:
            continue
        offered = float(r["cmd"][r["cmd"].index("-rate") + 1]) * 8
        if min(a["in_msgs_per_s"], b["in_msgs_per_s"]) < 0.99 * offered:
            print(f"invalid: block {r['block']} {r['arm']}")
            continue
        data[r["block"]][r["arm"]] = {
            "whole": res["server_cpu_ns_per_in_msg"], "unique": a["server_cpu_ns_per_in_msg"],
            "repeated": b["server_cpu_ns_per_in_msg"], "row": r}
    blocks = sorted(b for b in data if {"OFF", "ON", "STOCK"} <= set(data[b]))
    arms = ["STOCK", "OFF", "ON", "ADAPT", "GATE", "ABORT", "GATE-ABORT", "TUNED"]
    print(f"\n== W3, {len(blocks)} paired blocks: server CPU ns per delivered message (median)\n")
    print(f"{'arm':11} {'whole':>7} {'one-time':>8} {'repeated':>8} {'vs stock':>9} {'vs off':>7} {'vs on':>7} {'vs adapt':>8} {'share':>6} {'on s':>5}")
    for arm in arms:
        bs = [b for b in blocks if arm in data[b]]
        if not bs:
            continue
        med = lambda k: st.median(data[b][arm][k] for b in bs)

        def save(base):
            v = [100 * (1 - data[b][arm]["whole"] / data[b][base]["whole"]) for b in bs if base in data[b]]
            wins = sum(x > 0 for x in v)
            return f"{st.median(v):+.1f}% {wins}/{len(v)}" if v else ""
        # Share of the oracle's saving over fixed Off that the arm captures.
        share = []
        for b in bs:
            d = data[b]
            oracle = (d["OFF"]["unique"] + d["ON"]["repeated"]) / 2
            if d["OFF"]["whole"] > oracle:
                share.append((d["OFF"]["whole"] - d[arm]["whole"]) / (d["OFF"]["whole"] - oracle))
        on = st.median(on_seconds(data[b][arm]["row"], 45.0) for b in bs) if arm not in ("STOCK", "OFF", "ON") else float("nan")
        print(f"{arm:11} {med('whole'):7.0f} {med('unique'):8.0f} {med('repeated'):8.0f} {save('STOCK'):>9} "
              f"{save('OFF'):>7} {save('ON'):>7} {save('ADAPT'):>8} {100 * st.median(share):5.0f}% {on:5.1f}")
    oracle = st.median((data[b]["OFF"]["unique"] + data[b]["ON"]["repeated"]) / 2 for b in blocks)
    print(f"{'oracle':11} {oracle:7.0f}   (fixed Off for the one-time half, fixed On for the repeated half)")
    print("\nvs columns: median paired CPU saving and wins. share: of the oracle's saving over fixed Off.")
    print("on s: seconds with the cache on during the 45 s one-time half (lower is better).")


def tput():
    data = collections.defaultdict(lambda: collections.defaultdict(dict))
    order = []
    for r in rows("tput.jsonl"):
        rate = r["recv_per_s"] if r["args"]["subs"] != "0" else r["pubs_per_s"]
        if r["args"]["traffic"] == "reqrep":
            rate = r["reqs_per_s"]
        data[r["label"]][r["rep"]][r["config"]] = (rate, r.get("hit_rate") or 0)
        if r["label"] not in order:
            order.append(r["label"])
    print("\n== Throughput: median ratio over paired blocks (wins/blocks)\n")
    print(f"{'workload':22} {'stock':>9} {'LIVE/stock':>12} {'TUNED/stock':>12} {'OFF/stock':>10} {'TUNED/LIVE':>11} {'hit LIVE':>8}")
    for lab in order:
        reps = [d for d in data[lab].values() if len(d) == 4]
        if not reps:
            continue

        def ratio(a, b):
            v = [d[a][0] / d[b][0] for d in reps]
            return f"{st.median(v):.2f}x {sum(x > 1 for x in v)}/{len(v)}"
        print(f"{lab:22} {st.median(d['STOCK'][0] for d in reps) / 1e3:8.0f}k {ratio('LIVE', 'STOCK'):>12} "
              f"{ratio('TUNED', 'STOCK'):>12} {ratio('OFF', 'STOCK'):>10} {ratio('TUNED', 'LIVE'):>11} "
              f"{st.median(d['LIVE'][1] for d in reps):8.2f}")


if __name__ == "__main__":
    w3()
    tput()
