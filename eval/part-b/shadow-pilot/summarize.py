#!/usr/bin/env python3
"""Summarize fixed mode ranking and paired phase-switch observations."""
import argparse
from collections import defaultdict
from datetime import datetime
import gzip
import json
from pathlib import Path
import sys

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"changing"))
from report import quality, value

ARMS = ("off", "scan", "manual", "adaptive", "shadow")


def trace(row):
    samples = row["trace"]
    boundary = row["phase_ns"]
    brackets = {
        b["State"]["ModeVersion"]: ((a["NS"]-boundary)/1e9, (b["NS"]-boundary)/1e9)
        for a,b in zip(samples,samples[1:])
        if b["State"]["ModeVersion"]==a["State"]["ModeVersion"]+1
    }
    version=samples[0]["State"]["ModeVersion"]
    count=0
    low=high=0.
    pending=None
    for line in row["events"]:
        if 'account "$G"' not in line or " -> " not in line:
            continue
        version+=1
        now=datetime.strptime(" ".join(line.split()[1:3]),"%Y/%m/%d %H:%M:%S.%f")
        if "(probe subject reuse)" in line:
            pending=(version,now)
            continue
        if pending and ("probe exp" in line or "probe ended" in line):
            if pending[0] in brackets:
                a,b=brackets[pending[0]]
                elapsed=(now-pending[1]).total_seconds()
                if a<0:
                    count+=1
                    low+=min(elapsed,max(0,-b))
                    high+=min(elapsed,-a)
        pending=None
    recovered=brackets.get(pending[0]) if pending and samples[-1]["State"]["Mode"]==1 else None
    vetoes=sum('account "$G"' in l and "veto version=" in l for l in row["events"])
    fallbacks=sum('account "$G"' in l and "fallback probe version=" in l for l in row["events"])
    return count, low, high, recovered, vetoes, fallbacks


def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument("trace",type=Path)
    ap.add_argument("selection",type=Path)
    args=ap.parse_args()
    open_rows=gzip.open if args.trace.suffix==".gz" else open
    with open_rows(args.trace,"rt") as f:
        rows=[json.loads(l) for l in f]
    groups=defaultdict(dict)
    print("| Topology / phase | Mode | CPU ns/delivery | Deliveries/s | Loss | Shared lookups/publish | Hit rate | Stores/publish | Evictions/publish |")
    print("|---|---|---:|---:|---:|---:|---:|---:|---:|")
    for r in rows:
        if r["stage"]=="screen":
            m=r["metrics"]["whole"]
            a,b=(r["trace"][i]["State"]["Counters"] for i in (0,-1))
            stores=(b["Stores"]-a["Stores"])/m["delivered"]
            evicts=(b["Evictions"]-a["Evictions"])/m["delivered"]
            print(f"| {r['label']} | {r['mode']} | {m['ns']:.2f} | {m['rate']:.1f} | "
                  f"{r['metrics']['missing']} | {m['lookups']:.4f} | {m['hit_rate']:.4%} | {stores:.5f} | {evicts:.5f} |")
        elif r["stage"]=="pilot":
            groups[(r["rep"],int(r["label"]))][r["mode"]]=r
    selection=json.loads(args.selection.read_text())
    print("\n| Topology | Hostile phase | Reuse saving from On | Hostile saving from Off | Rank score |")
    print("|---|---|---:|---:|---:|")
    for v in selection["ranked"]:
        print(f"| {v['topology']} | {v['hostile']} | {v['reuse_gain']:+.2f} | {v['hostile_gain']:+.2f} | {v['score']:+.2f} |")
    print("\nFixed-only selection:",str(selection["choice"]))
    qualifies=[]
    for (rep,sec),arms in sorted(groups.items()):
        print(f"\n### {sec}+{sec} s, block {rep}\n")
        print("| Arm | CPU ns/delivery | Achieved deliveries/s | Loss |")
        print("|---|---:|---:|---:|")
        for key in ARMS:
            if key in arms:
                r=arms[key]
                print(f"| {key} | {value(r):.2f} | {r['metrics']['whole']['rate']:.1f} | {r['metrics']['missing']} |")
        if set(arms)!=set(ARMS):
            print("\nIncomplete block.")
            continue
        # The inherited quality function only has extra churn checks for mix 5.
        errors=quality(arms)+[e for r in arms.values() for e in r["validation_errors"]]
        if errors:
            print("\nInvalid block:",errors)
            continue
        print()
        cv={a:value(r) for a,r in arms.items()}
        saved={a:100*(cv[a]-cv["manual"])/cv[a] for a in ("off","scan")}
        if rep==1:
            qualifies.append(min(saved.values())>=3.)
        print(f"Manual savings vs Off {cv['off']-cv['manual']:+.2f} ns ({saved['off']:+.2f}%) "
              f"and vs OnScan {cv['scan']-cv['manual']:+.2f} ns ({saved['scan']:+.2f}%).")
        gain=cv["adaptive"]-cv["shadow"]
        print(f"Gate savings vs baseline adaptive {gain:+.2f} ns ({100*gain/cv['adaptive']:+.2f}%). "
              f"Gate savings vs Off {cv['off']-cv['shadow']:+.2f} ns and vs OnScan {cv['scan']-cv['shadow']:+.2f} ns.")
        print("\n| Controller | Failed probes begun during hostile traffic | Failed probe seconds during hostile traffic | Retained probe start relative to reuse | Vetoes | Fallbacks |")
        print("|---|---:|---:|---|---:|---:|")
        for a in ("adaptive","shadow"):
            n,lo,hi,delay,veto,fallback=trace(arms[a])
            timing=f"{delay[0]:+.1f} to {delay[1]:+.1f} s" if delay else "Unverified"
            print(f"| {a} | {n} | {lo:.2f}–{hi:.2f} | {timing} | {veto} | {fallback} |")
    print("\nQualification met:",len(qualifies)==2 and all(qualifies))


if __name__=="__main__":
    main()
