#!/usr/bin/env python3
"""Run the pinned six-arm W3 experiment using immutable source pins.

--extra-arms tuned,fast adds the calibrated policy arms from exp/policy-probe
(abort, off/keep thresholds, continuous shadow) to every stage. Without it
the six-arm protocol is unchanged."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shlex
import platform
import fcntl
import subprocess
import time

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
SERVER = "172a8d08834d99b5aecd36b1958d8b77430a32bf"  # 6e27498c plus the opt-in switches from exp/policy-probe
BASE = "8135d59a56fe05ace0492afe50c2044d07b02355"
HARNESS = "1577c0aa"
FULL_FLAGS = "NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1,NATS_SLC_SELRB=1"
STOCK = "64dda80fdd87b41b2afcdc5faf5d846db6c189b0"
ARMS = ("stock", "off", "scan", "manual", "adaptive", "shadow")


def replace(path, before, after):
    text = path.read_text()
    if text.count(before) != 1:
        raise ValueError(f"{path}: {before!r} insertion point mismatch")
    path.write_text(text.replace(before, after))


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("out", type=Path)
    p.add_argument("stage", choices=("build", "dry-run", "smoke", "pilot", "qualify", "run"))
    p.add_argument("--go", default=os.environ.get("GO", "go"))
    p.add_argument("--rate", type=int, default=None)
    p.add_argument("--stop-at", type=float, default=float("inf"))
    p.add_argument("--blocks", type=int, default=10)
    p.add_argument("--server-cpus", default=os.environ.get("SERVER_CPUS", ""))
    p.add_argument("--client-cpus", default=os.environ.get("CLIENT_CPUS", ""))
    # Environment defaults let w3.sbatch pass these; sbatch --export splits on
    # commas, so EXTRA_ARMS also accepts tuned+fast.
    p.add_argument("--extra-arms", default=os.environ.get("EXTRA_ARMS", ""),
                   help="tuned and/or fast, comma or + separated; needs --off-below and --keep-above")
    p.add_argument("--off-below", type=float, default=float(os.environ["OFF_BELOW"]) if os.environ.get("OFF_BELOW") else None)
    p.add_argument("--keep-above", type=float, default=float(os.environ["KEEP_ABOVE"]) if os.environ.get("KEEP_ABOVE") else None)
    args = p.parse_args()
    linux = platform.system() == "Linux"
    if not 1 <= args.blocks <= 10 or (args.rate is not None and args.rate < 0):
        p.error("expected 1–10 blocks and a nonnegative per-publisher rate")
    extra = tuple(a for a in args.extra_arms.replace("+", ",").split(",") if a)
    if any(a not in ("tuned", "fast") for a in extra):
        p.error("--extra-arms takes tuned and/or fast")
    if extra and not (args.off_below and args.keep_above and 0 < args.off_below <= args.keep_above < 1):
        p.error("extra arms need 0 < --off-below <= --keep-above < 1, from calibrate")
    arms = ARMS + extra
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)

    # One process may append to a result set at a time.
    lock = (out/".runner.lock").open("w")
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)

    def cmd(argv, **kwargs):
        cwd = kwargs.pop("cwd", REPO)
        with (out/"commands.txt").open("a") as f:
            print(f"(cd {shlex.quote(str(cwd))} && {shlex.join(argv)})", file=f)
        timeout=kwargs.pop("timeout", None)
        if timeout is None:
            return subprocess.run(argv, check=True, cwd=cwd, **kwargs)
        with subprocess.Popen(argv, cwd=cwd, **kwargs) as proc:
            try:
                stdout, stderr = proc.communicate(timeout=timeout)
            except (subprocess.TimeoutExpired, KeyboardInterrupt):
                # The harness handles TERM and stops its server before exiting.
                proc.terminate()
                try:
                    proc.communicate(timeout=8)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.communicate()
                raise
            if proc.returncode:
                raise subprocess.CalledProcessError(proc.returncode,argv,stdout,stderr)
            return subprocess.CompletedProcess(argv,proc.returncode,stdout,stderr)

    if args.stage == "build":
        if cmd([args.go, "env", "GOVERSION"], text=True, capture_output=True).stdout.strip() != "go1.26.9":
            p.error("requires Go 1.26.9")
        harness_sha = cmd(["git","rev-parse",HARNESS],capture_output=True,text=True).stdout.strip()
        for ref, name, paths in ((SERVER,"server",[]),(harness_sha,"harness",["eval/harness"]),(STOCK,"upstream",[])):
            dest = out/name
            dest.mkdir()
            archive = cmd(["git","archive",ref,*paths],capture_output=True).stdout
            cmd(["tar","-xf","-"],cwd=dest,input=archive)
        source = out/"server"/"server"
        hook = cmd(["git","show",SERVER+":eval/part-b/changing/server.go.txt"],capture_output=True).stdout
        (source/"w3_benchmark.go").write_bytes(hook)
        sf = source/"server.go"
        start = "\ts.startMatchCachePolicy(opts)"
        replace(sf,start,"\ts.changingBenchmarkStart()\n"+start)
        mux = "\tmux.HandleFunc(s.basePath(SubszPath), s.HandleSubsz)"
        replace(sf,mux,mux+'\n\tmux.HandleFunc("/part-b-changing", s.changingBenchmarkSample)')
        h = out/"harness"/"eval"/"harness"
        (h/"w3_benchmark.go").write_bytes((HERE/"harness.go.txt").read_bytes())
        main_go = h/"main.go"
        replace(main_go,"type result struct {",'''type result struct {
            W3EffectiveEnv []string `json:"w3_effective_env"`
            W3ModeStart w3Mode `json:"w3_mode_start"`
            W3ModeEnd w3Mode `json:"w3_mode_end"`
            W3Flips []w3Flip `json:"w3_flips"`
            W3DrainedRecv int64 `json:"w3_drained_recv"`
            W3DrainedPubs int64 `json:"w3_drained_pubs"`
        ''')
        replace(main_go,"type sample struct {",'''type sample struct {
            W3Mode w3Mode `json:"w3_mode"`
        ''')
        replace(main_go,"type snap struct {","type snap struct {\n w3mode w3Mode\n")
        replace(main_go,"\ts.srvCPU = srv.cpuSeconds()", "\ts.w3mode = srv.w3Mode(\"\")\n\ts.srvCPU = srv.cpuSeconds()")
        replace(main_go,"\tboundPhases := []string{phaseName()}","\tboundPhases := []string{phaseName()}\n var w3Flips []w3Flip")
        replace(main_go,"\t\t\t\t\tphaseB.Store(!phaseB.Load())",'''                    var switched *w3Mode
                    if *w3Manual {
                        applied := srv.w3Mode("scan")
                        switched = &applied
                    }
                    phaseB.Store(!phaseB.Load())
                    w3Flips = append(w3Flips, w3Flip{time.Now().Format(time.RFC3339Nano), switched})''')
        replace(main_go,"\tr.Pprof = prefix",'''    r.W3EffectiveEnv = srv.w3EffectiveEnv()
            r.W3ModeStart, r.W3ModeEnd, r.W3Flips = a.w3mode, b.w3mode, w3Flips
            r.W3DrainedRecv, r.W3DrainedPubs = cnt.recv.Load(), cnt.pubs.Load()
            r.Pprof = prefix''')
        replace(main_go,"\t\ts.HitRate, _ = hitRate(prev, cur)","\t\ts.W3Mode = cur.w3mode\n\t\ts.HitRate, _ = hitRate(prev, cur)")
        cmd([args.go,"build","-o",str(out/"nats"),"."],cwd=out/"server")
        cmd([args.go,"build","-o",str(out/"stock"),"."],cwd=out/"upstream")
        platform_go = h/"platform.go"
        replace(platform_go,"\treturn 100\n", "\tpanic(\"cannot determine Linux CLK_TCK\")\n")
        replace(h/"server.go", '\tout, err := exec.Command("ps", "-o", "time=", "-p", strconv.Itoa(s.cmd.Process.Pid)).Output()', '\tif runtime.GOOS == "linux" {\n        panic("cannot read server /proc process CPU")\n    }\n\tout, err := exec.Command("ps", "-o", "time=", "-p", strconv.Itoa(s.cmd.Process.Pid)).Output()')
        replace(h/"server.go", '"path/filepath"', '"path/filepath"\n "runtime"')
        cmd([args.go,"build","-o",str(out/"load"),*map(str,sorted(h.glob("*.go")))])
        digests={x:hashlib.sha256((out/x).read_bytes()).hexdigest() for x in ("load","nats","stock")}
        (out/"provenance.json").write_text(json.dumps(dict(stock=STOCK,server=SERVER,baseline_rule=BASE,part_a="df9044811529b4f5987ca37062bb095d5d2cfe44",harness=harness_sha,go="1.26.9", server_flags=FULL_FLAGS, binary_sha256=digests, build_target=cmd([args.go,"env","GOOS","GOARCH"],capture_output=True,text=True).stdout.split(), cpu_source="Linux /proc user+system ticks; macOS ps only for smoke"),indent=2)+"\n")
        return

    if linux and args.stage != "dry-run":
        if len(mask(args.server_cpus)) != 4 or mask(args.server_cpus) & mask(args.client_cpus):
            p.error("server needs four CPUs disjoint from the client")
        if not args.server_cpus or not args.client_cpus:
            p.error("Linux needs explicit server and client CPU lists from cpus.py")
        if args.stage in ("pilot","qualify","run") and not os.environ.get("SLURM_JOB_ID"):
            p.error("timed Linux stages require the exclusive Slurm allocation")

    pins=json.loads((out/"provenance.json").read_text())
    if pins["server"] != SERVER:
        p.error(f"{out} was built from {pins['server']}, not {SERVER}; rebuild in a fresh directory")
    # A result set keeps one arm list and one pair of thresholds. A directory
    # from before arms.json existed holds the six default arms.
    arm_file = out/"arms.json"
    arm_spec = dict(arms=list(arms), off_below=args.off_below if extra else None,
                    keep_above=args.keep_above if extra else None)
    if args.stage != "dry-run":
        if arm_file.exists():
            if json.loads(arm_file.read_text()) != arm_spec:
                p.error(f"arms or thresholds differ from {arm_file}; use a fresh directory")
        elif (out/"runs.jsonl").exists() and extra:
            p.error(f"{out} already holds six-arm results; use a fresh directory for extra arms")
    for name, digest in pins["binary_sha256"].items():
        if hashlib.sha256((out/name).read_bytes()).hexdigest() != digest:
            p.error(f"{name} differs from the recorded build")
    print(json.dumps(pins,sort_keys=True),flush=True)
    if not linux and args.stage in ("pilot","qualify","run"):
        p.error("timed PACE stages require Linux")
    if linux and args.stage != "dry-run":
        placement=dict(host=platform.node(),server=args.server_cpus,client=args.client_cpus,
                       layout=subprocess.check_output(["lscpu","-p=CPU,CORE,SOCKET,NODE"],text=True),
                       job=os.environ.get("SLURM_JOB_ID"))
        physical={int(cpu):(socket,core) for line in placement["layout"].splitlines() if not line.startswith("#")
                  for cpu,core,socket,_ in [line.split(",")]}
        selected=mask(args.server_cpus)|mask(args.client_cpus)
        if not selected <= physical.keys() or len({physical[c] for c in selected})!=len(selected):
            p.error("selected CPUs are missing or share physical cores")
        placement_file=out/"placement.json"
        if placement_file.exists() and json.loads(placement_file.read_text()) != placement:
            p.error("CPU/NUMA placement or allocation changed; use a fresh run directory")
        placement_file.write_text(json.dumps(placement,indent=2)+"\n")
    if args.stage != "dry-run":
        arm_file.write_text(json.dumps(arm_spec)+"\n")

    def argv_for(arm,half,seed,rate,probe,log):
        env = "" if arm == "stock" else FULL_FLAGS
        extra = []
        if arm == "stock":
            extra = ["-w3-stock"]
        elif arm == "off":
            extra = ["-nocache"]
        elif arm == "manual":
            env += ",NATS_SLC_BENCH_START=off,NATS_SLC_BENCH_MANUAL=1"
            extra = ["-w3-manual"]
        elif arm in ("adaptive","shadow"):
            env += ",NATS_SLC_POLICY=1"
            if arm == "shadow":
                env += ",NATS_SLC_POLICY_SHADOW=1"
        elif arm in ("tuned","fast"):
            env += (",NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1"
                    f",NATS_SLC_POLICY_OFF_BELOW={args.off_below},NATS_SLC_POLICY_KEEP_ABOVE={args.keep_above}")
            if arm == "fast":
                env += ",NATS_SLC_POLICY_SHADOW_CONTINUOUS=1"
        argv = [str(out/"load"),"-bin",str(out/("stock" if arm=="stock" else "nats")),
                "-port","15495","-mport","19495","-traffic","pub","-conns","8","-subs","1",
                "-pool","896","-order","cyclic","-uniq","seq","-phase",f"{half}s","-phasefirst","B",
                "-dur",f"{half*2}s","-warmup","2s","-payload","16","-procs","4","-interval","1s",
                "-rate",str(rate),"-seed",str(seed),"-probe",str(probe),"-config",arm,
                "-env",env,"-log",str(log),*extra]
        if args.server_cpus and args.client_cpus:
            argv = ["taskset","-c",args.client_cpus,*argv,"-servercpus",args.server_cpus,
                    "-clientcpus",args.client_cpus]
        return argv, env

    if args.stage=="dry-run":
        for arm in arms:
            argv,env=argv_for(arm,45,2201,args.rate or 0,0,out/f"dry-{arm}.log")
            print(f"arm={arm} account=$G env={env or '(stock defaults)'} {shlex.join(argv)}")
        return

    rows_file=out/"runs.jsonl"
    rows=[json.loads(line) for line in rows_file.read_text().splitlines()] if rows_file.exists() else []
    def run(arm, block, pos, half, seed, rate, probe=0):
        stage=args.stage
        stem=out/f"{stage}-{block}-{arm}-{rate}-{time.time_ns()}"
        argv,env=argv_for(arm,half,seed,rate,probe,stem.with_suffix(".log"))
        info=dict(arm=arm,block=block,position=pos,stage=stage,rate=rate,seed=seed,
                  expected_flags=env,target_account="$G",artifact=stem.name,
                  server_sha=pins["stock" if arm=="stock" else "server"],harness_sha=pins["harness"],
                  server_sha256=pins["binary_sha256"]["stock" if arm=="stock" else "nats"],
                  harness_sha256=pins["binary_sha256"]["load"])
        try:
            with stem.with_suffix(".stderr").open("w") as err:
                result=cmd(argv,stdout=subprocess.PIPE,stderr=err,
                           timeout=min(2*half+40,args.stop_at-time.time()))
            raw=json.loads(result.stdout)
            raw.update(info)
            raw["events"]=[l for l in stem.with_suffix(".log").read_text().splitlines()
                           if any(t in l for t in ("Match cache policy","shadow gate","benchmark manual"))]
            if arm=="stock":
                raw["w3_mode_start"]=raw["w3_mode_end"]=None
                for sample in raw["series"]:
                    sample["w3_mode"]=None
                raw["stock_mode_evidence"]={"default_cache_entries_end":raw["cache_entries_end"]}
            raw["issues"]=validate(raw,rate*8,probe,args.server_cpus,args.client_cpus)
        except (subprocess.SubprocessError, ValueError, OSError) as err:
            raw={**info,"issues":[str(err)]}
        with rows_file.open("a") as f:
            print(json.dumps(raw,separators=(",",":")),file=f,flush=True)
        rows.append(raw)
        modes=[raw.get(k) for k in ("w3_mode_start","w3_mode_end")]
        print(json.dumps(dict(**info,issues=raw["issues"],modes=modes,
                              effective=raw.get("w3_effective_env"),cpu=cpu_per_delivery(raw))),flush=True)
        return raw

    if args.stage=="smoke":
        rate=args.rate or 20000
        for pos,arm in enumerate(("shadow","adaptive","manual","off","scan","stock")+extra):
            r=run(arm,0,pos,22 if arm in ("shadow","tuned","fast") else 12 if arm=="adaptive" else 4,2190,rate,20)
            if r["issues"]:
                p.error(f"{arm} smoke failed: {r['issues']}")
        return

    smoke_passed={r["arm"] for r in rows if r["stage"]=="smoke" and not r["issues"]}
    if smoke_passed != set(arms):
        p.error("complete a passing on-node correctness smoke first")

    if args.stage=="pilot":
        # Check every arm/half. Capped ladders can substitute when an uncapped
        # arm loses messages; their levels are verified lower bounds.
        rate=args.rate if args.rate is not None else 0
        batch=[run(arm,0,i,22,2191,rate) for i,arm in enumerate(arms)]
        if any(r["issues"] for r in batch):
            p.error("pilot invalid; choose a capped pilot rate and rerun (rows preserved)")
        slow=min(s["recv"]/s["secs"] for r in batch for s in r["segments"])
        recommended=int(slow*0.70/8)
        (out/"pilot-rate.json").write_text(json.dumps(dict(slowest_deliveries_s=slow,
            recommended_rate_per_publisher=recommended,pilot_rate_per_publisher=rate),indent=2)+"\n")
        print(f"Qualify: --rate {recommended}",flush=True)
        return

    if not args.rate:
        p.error("specify a positive, per-publisher --rate")
    qualification=out/"qualified-rate.json"
    if args.stage=="qualify":
        batch=[run(a,0,i,22,2192,args.rate) for i,a in enumerate(arms)]
        if any(r["issues"] for r in batch):
            p.error("qualification failed; lower the common rate before timed blocks")
        qualification.write_text(json.dumps(dict(rate=args.rate))+"\n")
        return
    if not qualification.exists() or json.loads(qualification.read_text())["rate"]!=args.rate:
        p.error("qualify the common rate first")
    timed=[r for r in rows if r["stage"]=="run"]
    if any(r["rate"]!=args.rate for r in timed):
        p.error("resume at the original rate")
    done={(r["block"],r["arm"]) for r in timed}
    for block in range(1,args.blocks+1):
        i=(block-1)%len(arms)
        order=arms[i:]+arms[:i]
        remaining=sum((block,a) not in done for a in order)
        if time.time()+remaining*98 > args.stop_at:
            print("cutoff before block",block,flush=True)
            return
        for pos,arm in enumerate(order):
            if (block,arm) not in done:
                run(arm,block,pos,45,2200+block,args.rate)


def cpu_per_delivery(r):
    segments=r.get("segments",[])
    recv=sum(s["recv"] for s in segments)
    return 1e9*sum(s["server_cpu_s"] for s in segments)/recv if recv else None


def mask(spec):
    return {i for part in spec.split(",") if part for limits in [list(map(int,part.split("-")))]
            for i in range(limits[0],limits[-1]+1)}


def validate(r,target,probe,server_cpus,client_cpus):
    problems=[]
    if r["delivery_missing"] or r["w3_drained_recv"] != r["w3_drained_pubs"] or r["slow_consumers"]:
        problems.append("delivery/slow consumer")
    if (probe and r["probe_iters"] == 0) or any(r[k] for k in ("probe_missed","probe_stale","probe_errors")):
        problems.append("correctness probe did not pass")
    segments=r["segments"]
    if [s["phase"] for s in segments]!=["B","A"] or any(s["recv"]<=0 or
            (target and abs(s["recv"]/s["secs"]/target-1)>.01) for s in segments):
        problems.append("unmatched foreground deliveries or missing phase")
    actual=set(r["w3_effective_env"])
    expected={"GOMAXPROCS=4",*(v for v in r["expected_flags"].split(",") if v)}
    if actual != expected:
        problems.append("effective flags differ")
    if server_cpus and (mask(r.get("server_cpus_allowed","")) != mask(server_cpus) or
            mask(r.get("harness_cpus_allowed","")) != mask(client_cpus) or mask(server_cpus)&mask(client_cpus)):
        problems.append("unexpected or overlapping CPU masks")
    a,b=r["w3_mode_start"],r["w3_mode_end"]
    mode=lambda s:(s["Mode"],s["ModeVersion"])
    events=[l for l in r["events"] if 'account "$G"' in l]
    if r["arm"]=="stock":
        if not r["cache_entries_end"]:
            problems.append("stock cache did not populate")
    elif r["arm"] in ("scan","off"):
        initial=1 if r["arm"]=="scan" else 0
        if any(mode(s)!=(initial,0) for s in [a,b,*(x["w3_mode"] for x in r["series"])]):
            problems.append("fixed mode/version changed")
    elif r["arm"]=="manual":
        flips=r["w3_flips"] or []
        if (len(flips)!=1 or mode(a)!=(0,1) or mode(b)!=(1,2) or
                mode(flips[0]["switched"])!=(1,2)):
            problems.append("manual switch unverified")
    else:
        if probe and (not any("OnScan -> Off" in l for l in events) or not any("Off -> OnScan" in l for l in events)):
            problems.append("adaptive transitions unverified")
        vetoes=[l for l in events if "veto version=" in l]
        if r["arm"]=="shadow" and (not any("shadow gate for account" in l for l in events) or (probe and
                (not vetoes or mode(b)[0]!=1 or not any("Off -> OnScan" in l for l in events[events.index(vetoes[0])+1:])))):
            problems.append("gate veto or smoke recovery unverified")
        if r["arm"]=="adaptive" and any("shadow gate for account" in l for l in events):
            problems.append("baseline logged a gate action")
    return problems


if __name__=="__main__":
    main()
