#!/usr/bin/env python3
"""Report serial W3 blocks and log-derived full-probe timing."""
import argparse
from collections import defaultdict
from datetime import datetime
import gzip
import json
import re
from pathlib import Path
from statistics import median
from random import Random

ARMS = ("stock", "off", "scan", "manual", "adaptive", "shadow")
EXTRA = ("tuned", "fast")


def read(path):
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "rt") as source:
        return [json.loads(row) for row in source]


def cpu(row):
    delivery=sum(s["recv"] for s in row.get("segments",[]))
    return 1e9*sum(s["server_cpu_s"] for s in row["segments"])/delivery if delivery else None


def phase_cpu(segment):
    return 1e9*segment["server_cpu_s"]/segment["recv"]


def wall(text):
    # Go writes up to nine fraction digits, which Python before 3.11 rejects.
    m = re.match(r"(.*T\d\d:\d\d:\d\d)(?:\.(\d+))?(.*)", text)
    return datetime.fromisoformat(f"{m.group(1)}.{(m.group(2) or '0').ljust(6, '0')[:6]}{m.group(3)}").replace(tzinfo=None)


def timing(row):
    start = wall(row["window_start"])
    boundary = wall(row["w3_flips"][0]["wall"])
    failed, seconds, pending, veto = 0, 0.0, None, 0
    for line in row["events"]:
        if 'account "$G"' not in line:
            continue
        if "veto version=" in line:
            veto += 1
        if " -> " not in line:
            continue
        event = datetime.strptime(" ".join(line.split()[1:3]), "%Y/%m/%d %H:%M:%S.%f")
        if "(probe subject reuse)" in line or "(shadow shows reuse)" in line:
            pending = event
        else:
            if pending and ("probe ended" in line or "probe expired" in line or "probe aborted" in line):
                overlap = (min(event, boundary) - max(pending, start)).total_seconds()
                if overlap > 0:
                    failed += 1
                    seconds += overlap
            pending = None
    retained = None
    if pending and row["w3_mode_end"]["Mode"] == 1:
        retained = (pending-boundary).total_seconds()
    return failed, seconds, retained, veto


def paired(candidate, baseline, blocks):
    absolute = [cpu(run[baseline])-cpu(run[candidate]) for run in blocks]
    percent = [100*d/cpu(run[baseline]) for run,d in zip(blocks,absolute)]
    rng = Random(130)
    draws = sorted(median(rng.choices(percent,k=len(percent))) for _ in range(10000))
    interval = (draws[250],draws[9749]) if len(percent)>1 else None
    return (median(absolute), median(percent), min(absolute), max(absolute),
            min(percent), max(percent), sum(d>0 for d in absolute),interval)


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("input",type=Path)
    args=p.parse_args()
    blocks=defaultdict(dict)
    rows=read(args.input)
    print("| Rate check | Arm | Per-publisher cap | Unique delivered/s | Reuse delivered/s | Shared lookups/delivery U/R | Shared hit rate U/R | Status |")
    print("|---|---|---:|---:|---:|---|---|---|")
    for r in rows:
        if r.get("stage") not in ("pilot","qualify"):
            continue
        seg=r.get("segments",[])
        rates=[f"{s['recv']/s['secs']:.0f}" for s in seg] if len(seg)==2 else ["—","—"]
        lookups="/".join(f"{s['lookups']/s['recv']:.4f}" for s in seg) if r["arm"]!="stock" and len(seg)==2 and all(s["recv"] for s in seg) else "N/A"
        hits="/".join(f"{s['hit_rate']:.2%}" for s in seg) if lookups!="N/A" else "N/A"
        print(f"| {r['stage']} | {r['arm']} | {r['rate']} | {rates[0]} | {rates[1]} | {lookups} | {hits} | {', '.join(r['issues']) or 'valid'} |")
    print()
    for r in rows:
        if r.get("stage")=="run":
            blocks[r["block"]][r["arm"]]=r
    # Optional arms from run.py --extra-arms, when present.
    extra=[a for a in EXTRA if any(a in b for b in blocks.values())]
    arms=ARMS+tuple(extra)
    valid=[]
    names=["Stock","Off","OnScan","Manual","Adaptive","Shadow"]+[a.capitalize() for a in extra]
    print("| Block | "+" | ".join(names)+" | Delivery/s range | Loss | Status |")
    print("|---|"+"---:|"*len(names)+"---:|---:|---|")
    for n, rows in sorted(blocks.items()):
        issues=[f"{a}: {m}" for a,r in rows.items() for m in r["issues"]]
        if len(rows)!=len(arms):
            issues.append("incomplete")
        if not issues:
            valid.append(rows)
        costs=[cpu(rows.get(a,{})) for a in arms]
        cells=" | ".join(f"{v:.2f}" if v is not None else "—" for v in costs)
        rates=[sum(s["recv"] for s in r["segments"])/r["window_s"] for r in rows.values() if "segments" in r]
        loss=sum(r.get("delivery_missing",0) for r in rows.values())
        achieved=f"{min(rates):.1f}–{max(rates):.1f}" if rates else "—"
        print(f"| {n} | {cells} | {achieved} | {loss} | {', '.join(issues) or 'valid'} |")
    if not valid:
        return
    print("\n| Phase | Arm | Median ns/delivery | Shared lookups/publish | Hits/shared lookup |")
    print("|---|---|---:|---:|---:|")
    phase_checks=[]
    for i,name in enumerate(("Unique", "Reuse")):
        for arm in arms:
            seg=[r[arm]["segments"][i] for r in valid]
            lookups = f"{median(s['lookups']/s['recv'] for s in seg):.4f}" if arm!="stock" else "N/A"
            hits = f"{median(s['hit_rate'] for s in seg):.4%}" if arm!="stock" else "N/A"
            print(f"| {name} | {arm} | {median(map(phase_cpu,seg)):.2f} | {lookups} | {hits} |")
        samples=[phase_cpu(r["off"]["segments"][i])-phase_cpu(r["scan"]["segments"][i]) for r in valid]
        phase_checks.append(f"{name} paired Off minus OnScan: " + ", ".join(f"{d:+.2f}" for d in samples) + " ns/delivery.")
    print("\n" + "\n\n".join(phase_checks))
    print("\n| Candidate vs baseline | Median ns saved | Median paired savings | Paired ns range | Paired % range | Wins | 95% block bootstrap interval, % |")
    print("|---|---:|---:|---|---|---:|---|")
    for candidate, baselines in (("manual",("off","scan")),("adaptive",("off","scan","manual")),("shadow",("off","scan","manual","adaptive","stock")),
                                 *((a,("off","scan","manual","adaptive","shadow","stock")) for a in extra)):
        for baseline in baselines:
            ns, pct, lo, hi, lp, hp, wins, interval=paired(candidate,baseline,valid)
            ci=f"{interval[0]:+.2f}% to {interval[1]:+.2f}%" if interval else "N/A"
            print(f"| {candidate} vs {baseline} | {ns:+.2f} | {pct:+.2f}% | {lo:+.2f} to {hi:+.2f} | {lp:+.2f}% to {hp:+.2f}% | {wins}/{len(valid)} | {ci} |")
    print()
    for c in ("manual","adaptive","shadow",*extra):
        n=sum(cpu(r[c])<min(cpu(r["off"]),cpu(r["scan"])) for r in valid)
        print(f"- {c} beat both fixed arms in {n}/{len(valid)} blocks.")
    for b in ("off","scan"):
        manual=sum(cpu(r[b])-cpu(r["manual"]) for r in valid)
        if manual > 0 and all(cpu(r[b])>cpu(r["manual"]) for r in valid):
            captured={a:100*sum(cpu(r[b])-cpu(r[a]) for r in valid)/manual
                      for a in ("adaptive","shadow",*extra)}
            print(f"- Share of summed manual savings vs {b}: "
                  + ", ".join(f"{'gate' if a=='shadow' else a} {v:.1f}%" for a,v in captured.items()) + ".")
    d=[(cpu(r["adaptive"])-cpu(r["shadow"]))/cpu(r["adaptive"])*100 for r in valid]
    print("- Gate vs adaptive paired savings:",", ".join(f"{v:+.2f}%" for v in d))
    for i, phase in enumerate(("unique", "reuse")):
        phase_delta = [
            phase_cpu(r["adaptive"]["segments"][i]) - phase_cpu(r["shadow"]["segments"][i]) for r in valid
        ]
        print(f"- Gate vs adaptive during {phase}: median {median(phase_delta):+.2f} ns/delivery "
              f"({min(phase_delta):+.2f} to {max(phase_delta):+.2f}), "
              f"{sum(v>0 for v in phase_delta)}/{len(valid)} wins.")
    print("\n| Block | Adaptive failed probes / seconds | Gate failed probes / seconds | Adaptive retained probe offset | Gate retained probe offset | Gate vetoes |")
    print("|---|---:|---:|---:|---:|---:|")
    for r in valid:
        ac,as_,at,_=timing(r["adaptive"])
        sc,ss,st,v=timing(r["shadow"])
        sign=lambda t: "unverified" if t is None else f"{t:+.2f} s"
        print(f"| {r['adaptive']['block']} | {ac} / {as_:.2f} s | {sc} / {ss:.2f} s | {sign(at)} | {sign(st)} | {v} |")
    for a in extra:
        print(f"\n| Block | {a.capitalize()} failed probes / seconds | Retained probe offset | Vetoes |")
        print("|---|---:|---:|---:|")
        for r in valid:
            c,sec,t,v=timing(r[a])
            print(f"| {r[a]['block']} | {c} / {sec:.2f} s | {'unverified' if t is None else f'{t:+.2f} s'} | {v} |")


if __name__=="__main__":
    main()
