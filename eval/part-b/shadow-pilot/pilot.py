#!/usr/bin/env python3
"""Serial Mac shadow-gate pilot. Use an output directory outside the checkout."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shlex
import subprocess
import sys
import time

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "changing"))
from run import REPO, HARNESS, PART_A, OPTIMIZED, patch, summarize
from report import quality, value
from harness_patch import install

ARMS = ["off", "scan", "manual", "adaptive", "shadow"]
CONTROLLER = ("match_cache_controller.go", "match_cache_shadow_gate.go")


def read(path):
    return [json.loads(line) for line in path.read_text().splitlines()] if path.exists() else []


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("stage", choices=["build", "smoke", "screen", "run", "resume"])
    parser.add_argument("--go", default=os.environ.get("GO", "go"))
    parser.add_argument("--stop-at", type=float, default=float("inf"))
    parser.add_argument("--rate", type=int, default=100000)
    parser.add_argument("--repeats", type=int, default=1, help="paired blocks per predeclared schedule")
    args = parser.parse_args()
    out = args.output.resolve()
    out.mkdir(parents=True, exist_ok=True)

    def command(cmd, cwd=REPO, **kw):
        with (out/"commands.txt").open("a") as log:
            print(f"(cd {shlex.quote(str(cwd))} && {shlex.join(cmd)})", file=log)
        return subprocess.run(cmd, cwd=cwd, check=True, **kw)

    raw = out/"runs.jsonl"
    if args.stage == "build":
        go = command([args.go, "env", "GOVERSION"], text=True, capture_output=True).stdout.strip()
        if platform.system() != "Darwin" or go != "go1.26.9":
            parser.error("requires macOS and Go 1.26.9")
        rev = command(["git","rev-parse","HEAD"],text=True,capture_output=True).stdout.strip()
        for sha, dest, paths in ((rev,out/"server",[]),(HARNESS,out/"harness",["eval/harness"])):
            dest.mkdir()
            archive = command(["git","archive",sha,*paths],stdout=subprocess.PIPE).stdout
            command(["tar","-xf","-"],cwd=dest,input=archive)
        source = out/"server"/"server"
        for name in CONTROLLER:
            (source/name).write_bytes((REPO/"server"/name).read_bytes())
        harness = out/"harness"/"eval"/"harness"
        extras = {
            source/"changing_benchmark.go": HERE.parent/"changing"/"server.go.txt",
            harness/"changing.go": HERE.parent/"changing"/"harness.go.txt",
            harness/"changing_cpu.go": HERE.parent/"observation"/"cpu.go.txt",
        }
        for dest, path in extras.items():
            dest.write_bytes(path.read_bytes())
        monitor = "\tmux.HandleFunc(s.basePath(SubszPath), s.HandleSubsz)"
        patch(source/"server.go", monitor, monitor+'\n\tmux.HandleFunc("/part-b-changing", s.changingBenchmarkSample)')
        startup = "\ts.startMatchCachePolicy(opts)"
        patch(source/"server.go", startup, "\ts.changingBenchmarkStart()\n"+startup)
        main_marker = "\tpayload = make([]byte, *payloadSz)"
        patch(harness/"main.go", main_marker, main_marker+"\n\tif *changing != 0 { runChanging(); return }")
        install(harness/"changing.go",patch)
        command([args.go,"build","-o",str(out/"nats"),"."],cwd=out/"server")
        command([args.go,"build","-o",str(out/"load"),*map(str,sorted(harness.glob("*.go")))])
        digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
        (out/"provenance.json").write_text(json.dumps(dict(
            export=rev, part_a=PART_A, harness=HARNESS, go=go, os=platform.platform(),
            binary_sha256={x:digest(out/x) for x in ("nats","load")},
            controller_sha256={x:digest(source/x) for x in CONTROLLER},
            patches={str(x.relative_to(REPO)):digest(x) for x in [*extras.values(),HERE/"harness_patch.py"]},
            flags=OPTIMIZED, cores=4, publishers=4, payload_bytes=16, probe_during_timing=0,
            source_notes="Controller files copied from checkout; verify their digests at checkpoint."
        ),indent=2)+"\n")
        return

    used = {(r["stage"],r["label"],r["rep"],r["mode"]):r for r in read(raw)}

    def trial(stage,label,rep,arm,seed,half,topology,hostile,steady="",probe=0):
        if (stage,label,rep,arm) in used:
            return used[(stage,label,rep,arm)]
        stem = out/f"{stage}-{label}-{rep}-{arm}"
        env = OPTIMIZED
        if arm == "manual":
            env += ",NATS_SLC_BENCH_MANUAL=1,NATS_SLC_BENCH_START=off"
        if arm in ("adaptive","shadow"):
            env += ",NATS_SLC_POLICY=1"
        if arm == "shadow":
            env += ",NATS_SLC_POLICY_SHADOW=1"
        cmd=[str(out/"load"),"-bin",str(out/"nats"),"-port","15493","-mport","19493",
             "-changing","2","-config",arm,"-half",f"{half}s","-change-seed",str(seed),
             "-pool","768","-rate",str(args.rate),"-conns","4","-subs","1","-procs","4",
             "-probe",str(probe),"-env",env,"-log",str(stem.with_suffix(".log")),
             "-pilot-hostile",hostile]
        if steady:
            cmd += ["-pilot-steady",steady]
        if topology == "trie":
            cmd += ["-pilot-trie"]
        if arm == "off":
            cmd += ["-nocache"]
        with stem.with_suffix(".stderr").open("w") as stderr:
            payload=command(cmd,stdout=subprocess.PIPE,stderr=stderr,
                            timeout=min(half*2+22,args.stop_at-time.time())).stdout
        r=json.loads(payload)
        r.update(stage=stage,label=label,rep=rep,topology=topology,hostile=hostile,steady=steady,flags=env)
        r["events"]=[line for line in stem.with_suffix(".log").read_text().splitlines()
                     if re.search(r"Match cache (?:policy|shadow gate)|benchmark manual",line)]
        r["metrics"]=summarize(r)
        states=[s["State"] for s in r["trace"]]
        start=0 if arm in ("off","manual") else 1
        errors=[]
        if states[0]["Mode"] != start:
            errors.append("unexpected initial mode")
        if arm in ("off","scan") and any((s["Mode"],s["ModeVersion"])!=(start,states[0]["ModeVersion"]) for s in states):
            errors.append("fixed mode changed")
        if arm=="manual" and (states[-1]["Mode"],states[-1]["ModeVersion"])!=(1,states[0]["ModeVersion"]+1):
            errors.append("manual transition did not verify")
        r["validation_errors"]=errors
        with raw.open("a") as f:
            print(json.dumps(r,separators=(",",":")),file=f)
        print(stage,label,rep,arm,round(value(r),2),round(r["metrics"]["whole"]["rate"]),
              "loss",r["metrics"]["missing"],"flags",errors,flush=True)
        return r

    if args.stage=="smoke":
        row=trial("smoke","unique",0,"shadow",901,20,"plain","unique",probe=10)
        if (not row["probe_iters"] or any(row[k] for k in ("probe_errors","probe_stale","probe_missed")) or
            row["metrics"]["missing"] or row["validation_errors"] or
            not any("veto version=" in s for s in row["events"])):
            raise RuntimeError("live shadow correctness or veto smoke failed")
        print("probe iterations:", row["probe_iters"], flush=True)
        return

    selection=out/"selection.json"
    if args.stage in ("screen","resume") and not selection.exists():
        fixed={}
        for ti, topology in enumerate(("plain","trie")):
            for i, phase in enumerate(("reuse","unique","twice")):
                order=("off","scan") if (ti+i)%2==0 else ("scan","off")
                match={arm:trial("screen",f"{topology}-{phase}",0,arm,600+ti*3+i,8,topology,phase,phase)
                       for arm in order}
                fixed[topology,phase]=match
        ranked=[]
        for topology in ("plain","trie"):
            for hostile in ("unique","twice"):
                reuse=fixed[topology,"reuse"]
                bad=fixed[topology,hostile]
                a=value(reuse["off"])-value(reuse["scan"])
                b=value(bad["scan"])-value(bad["off"])
                issues=quality(reuse)+quality(bad)+[e for r in (*reuse.values(),*bad.values()) for e in r["validation_errors"]]
                ranked.append(dict(topology=topology,hostile=hostile,reuse_gain=a,hostile_gain=b,
                                   score=min(a,b),issues=issues))
        eligible=[x for x in ranked if x["score"]>0 and not x["issues"]]
        choice=max(eligible,key=lambda x:x["score"]) if eligible else None
        selection.write_text(json.dumps(dict(choice=choice,ranked=ranked),indent=2)+"\n")
        print(selection.read_text(),flush=True)
    if args.stage=="screen":
        return
    chosen=json.loads(selection.read_text())["choice"]
    if not chosen:
        print("No compatible crossover in fixed screen",flush=True)
        return
    for rep in range(1,args.repeats+1):
        for i, half in enumerate((37,53)):
            label=str(half)
            shift=(rep-1+i)%len(ARMS)
            order=ARMS[shift:]+ARMS[:shift]
            remaining=sum(("pilot",label,rep,arm) not in used for arm in order)
            if time.time()+remaining*(2*half+7)>args.stop_at:
                print(f"cutoff before complete {half}s block {rep}",flush=True)
                return
            for arm in order:
                trial("pilot",label,rep,arm,800+2*rep+i,half,chosen["topology"],chosen["hostile"])


if __name__ == "__main__":
    main()
