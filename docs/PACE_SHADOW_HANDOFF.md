# PACE W3 shadow-gate handoff

Run W3 first, on one exclusive Xeon node. This compares the gated policy with the regular policy, both fixed modes, manual switching and upstream stock. Reports use server CPU per foreground delivery at matched load. No thresholds change in this handoff.

## Source and benchmark pins

| Component | Revision |
|---|---|
| Shared integrated release server | `6e27498c2b1a11f92d84beb98d522f1358a8d0e3` |
| Original shadow checkpoint | `f17f911924ab2dd3ec0d64943b174d3cc31f2774` |
| Original policy (gate disabled) | `8135d59a56fe05ace0492afe50c2044d07b02355` |
| Integrated Part A | `df9044811529b4f5987ca37062bb095d5d2cfe44` |
| Upstream stock | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0` |
| Manit’s W3 workload and harness | `1577c0aa37736571a17ab0121128808544e7df40` |
| Part C PACE allocator and launch conventions | `92ee618246e01c3dffc9fb61568390837e14d266` |
| Prior shadow pilot results | `f7e47f9fe3a03f57678209d525e80c4e58d3647b` |

The original Mac overlay was local under `eval/part-b/w3-five-arm/`. The handoff ports its temporary matcher endpoint and phase hook to [the runner](../eval/pace/shadow/run.py) and [harness overlay](../eval/pace/shadow/harness.go.txt). The server hook comes from `eval/part-b/changing/server.go.txt` at the integrated pin. Exports are built with Go 1.26.9 and default release options. `SERVER`, `HARNESS`, and `STOCK` in `run.py` are the actual pin equivalents of `POLICY_REF` or `PARTB_REF`. The old `part_b.sbatch` targets a different experiment and cap. Use the W3-specific job below.

## Fetch, dry-run and on-node replay

From a clean checkout of the team repo:

```sh
git fetch origin part-b-pace-shadow-handoff part-b-shadow-pilot exp/stock-b-manit-mba part-c-results
git switch --track origin/part-b-pace-shadow-handoff
export GOTOOLCHAIN=go1.26.9
go version
go test -race -count=1 -v ./server -run '^Test(MatchCacheController|MatchCacheShadowGate|CacheShadow|CacheModeSwitch|CacheConcurrentSwitches)'
```

Inside an interactive **exclusive Xeon allocation**, load the Go module if needed and run:

```sh
export SERVER_N=4 CLIENT_N=8 PLACEMENT=cross
eval "$(python3 -I eval/pace/shadow/cpus.py --show)"
export OUT="$PWD/results/shadow-w3-$SLURM_JOB_ID"
driver=eval/pace/shadow/run.py
python3 "$driver" "$OUT" build
python3 "$driver" "$OUT" dry-run
python3 "$driver" "$OUT" smoke --rate 20000
touch "$OUT/smoke-passed"
```

If compute nodes cannot download Go dependencies, build on a Linux/amd64 login node into the shared output directory and pass that absolute path when submitting. For example:

```sh
export OUT="$PWD/results/shadow-w3-final"
python3 eval/pace/shadow/run.py "$OUT" build
sbatch --export=ALL,OUT="$OUT" eval/pace/shadow/w3.sbatch
```

The dry-run launches no benchmark processes. It prints all six commands, expected flags, account `$G`, full SHAs and binary hashes. Smoke runs a separate subscription correctness probe at 20 iterations/s. Look for zero missed, stale and errored probe deliveries, drained application totals matching, and matching CPU masks. The shadow arm must show an actual veto, a later real Off→OnScan transition, and finish in OnScan. Regular adaptive must log switches with no gate action. Stock remains unmodified. Harness verifies a populated stock cache at run end, and its custom mode/version and shared counters are unavailable.

## Pilot and launch

Use one exclusive node for the pilot and its timed blocks. The launcher automates the smoke, uncapped pilot, a capped qualification pass and ten blocks. Submit from the repository root with the project’s usual Slurm account/partition options:

```sh
sbatch eval/pace/shadow/w3.sbatch
```

For manual control from the same interactive allocation:

```sh
python3 "$driver" "$OUT" pilot --rate 0
RATE=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["recommended_rate_per_publisher"])' "$OUT/pilot-rate.json")
python3 "$driver" "$OUT" qualify --rate "$RATE"
python3 "$driver" "$OUT" run --rate "$RATE" --blocks 10
python3 eval/pace/shadow/report.py "$OUT/runs.jsonl" | tee "$OUT/summary.md"
```

The pilot runs both halves for all six arms and sets the starting cap to 70% of the slowest observed delivered phase. An uncapped pilot is a short sustainable-rate estimate, so the qualification pass must also hold the cap in each half. If the uncapped pilot loses deliveries or hits a slow consumer, retain its failed rows and use increasing capped pilots, for example `pilot --rate 25000`, until a clean ceiling can be estimated. These capped results are lower bounds on capacity. If qualification fails, lower the rate and qualify again before any timed block. Rates are **per publisher**. Do not assume the Mac or historical PACE cap. Use the report’s per-half shared counters to verify that the workload reaches the shared matcher.

Resume in the same allocation, directory and CPU layout with the same `run` command. Completed arm records are appended and skipped, including invalid rows. A changed allocation is rejected to avoid combining hosts in a paired result. If the allocation expires, summarize the completed blocks and use a new directory for a new independent run. Use `--stop-at UNIX_EPOCH_SECONDS` to avoid starting a block too close to a deadline. The batch script requests an exclusive node, keeps arms serial, and has no PACE matrix submission loop. If time remains after W3, predeclare a separate 53+53-second gate-versus-regular comparison at the qualified rate. Keep it out of the W3 pairs.

## Experiment and checks

Each timed arm starts a fresh server. Eight publishers use persistent connections and one permanent `svc.>` subscriber gets one delivery per publish. Payloads are 16 bytes. The measured 90 seconds follow a 2-second warm-up and consist of 45 seconds of nonrepeating subjects, then 45 seconds cycling through the same 896 subjects with independent seeded orders per publisher. No application churn, reconnect, or harness correctness probe runs during timing. Only manual receives an explicit transition request. The live controller’s real probes stay enabled. Seeds 2201–2210 are shared within blocks. Arm order rotates by one each block.

All integrated arms configure `NATS_SLC_ADMIT=1 NATS_SLC_LOCKFREE=1 NATS_SLC_OPTSTORE=1 NATS_SLC_SELRB=1`. Stock has upstream defaults. Fixed Off uses `no_sublist_cache`. Manual starts Off on a cache-eligible account and calls the real transition hook at the boundary. Regular adaptive adds `NATS_SLC_POLICY=1`; the gate adds **`NATS_SLC_POLICY_SHADOW=1`** to regular adaptive. No Dense or Trie index is set. The gate owns its duty-cycled sampler. Continuous `NATS_SLC_SHADOW=1` is Part A’s standalone sampler and takes precedence over the gate if both are set. It is unset for all arms.

Startup skips the entire policy on hard cache-off or an explicit Dense/Trie setting. Otherwise it attaches the controller to eligible account sublists and the gate calls Part A’s `setMatchCacheShadow` before an active Off account’s probe. Enabling clears the sampled cache. The first interval is discarded. The next complete same-version Off interval estimates `max(0, 1 - 8*(ΔShadowLookups-ΔShadowHits)/ΔLookups)`. Part A chooses one subject in eight by hash. The gate requires at least 100 sampled lookups and estimated reuse below 5% to veto. Zero lookups, insufficient samples, an invalid delta or a version change cannot supply veto evidence. Positive evidence falls back to the ordinary probe, and at most two vetoes can occur consecutively. The idle guard and the baseline OnScan and real-probe rules remain in force. The disabled-gate `tick` decision path was compared with `8135d59a`. The first release smoke at the original checkpoint recovered but logged no veto because ordinary tick jitter put a completed observation just beyond the one-second freshness check. The server pin corrects that boundary condition by keeping evidence through the immediately following tick, with a stall guard. It leaves the evidence thresholds, cooldown and veto limit unchanged.

Linux CPU accounting requires `/proc/<pid>/stat` user+system ticks and `getconf CLK_TCK`. Linux fails if either read is unavailable. It never falls back to whole-second `ps`. The denominator is the foreground subscriber’s actual callback deliveries over the same snapshot interval. The initial two-second warm-up is outside the window. In-window learning, switching, real probes, shadow observation and cache rewarming are counted. Timing requires both half delivery rates within 1% of target, zero loss after drain and no slow consumers. Effective Linux flags are read from `/proc/<pid>/environ` with only the cache flags and GOMAXPROCS retained. The pinned Part C allocator selects separate physical cores and records NUMA layout. The driver checks actual server and harness masks and fixes server GOMAXPROCS to four.

`runs.jsonl` contains the CPU and foreground deliveries by half, matcher counters, actual phase flip time, mode/version samples and policy logs for each arm. Failed full-probe seconds are clipped to the measured unique half. The retained-probe offset is signed relative to the actual reuse boundary. A negative value means the retained real probe had started before reuse. Retention is inferred from continued OnScan because acceptance does not produce a separate log. A valid performance loss stays in its pair. Invalid arms remain visible and disqualify their block from paired arithmetic.

Compare gate vs regular adaptive for gate impact, regular adaptive vs both fixed settings for switching impact, and gate vs stock for the whole-project effect. Manual provides the measured boundary-informed reference. Compute percentage savings within each valid block and report median, range, wins and the 95% percentile bootstrap interval of median paired savings, resampling whole blocks. Keep all three comparisons separate.

## Local verification

The macOS arm64 release smoke checked all six arms at 160,000 offered publishes/s total. The gate produced two actual vetoes in Off/version 1, used its bounded fallback, and subsequently recovered to OnScan/version 4. Regular adaptive transitioned without gate decisions. Manual moved from eligible Off/version 1 to OnScan/version 2, the two integrated fixed arms stayed on their specified modes, and the upstream cache populated. The separate correctness probe and drained delivery checks passed for every arm. See [compact evidence](../eval/pace/shadow/smoke-evidence.json) for the full event sequence, probe counts and digests. The 14 focused Go 1.26.9 race tests passed, including the cold/zero-lookups and next-tick jitter regressions.

The integrated server, stock server and harness cross-compiled to Linux/amd64. Linux runtime behavior, process accounting and affinity on Xeon remain to be verified by the required on-node smoke above. The local smoke is a correctness check. It supplies no PACE performance result.

## Optional: calibrated policy arms and throughput sweeps

Branch `part-b-pace-merged` adds these to the handoff above. Its server pin
`172a8d08` is `6e27498c` plus the opt-in switches from `exp/policy-probe`
(probe abort, off/keep thresholds, continuous shadow). The gate keeps the
tick-carry fix above. With the new switches unset, all six arms run the same
code paths as `6e27498c`.

On the M4 the cache paid only above about 85% hits, so the 5% off threshold
left it on for every pool larger than the cache, where fixed Off was 1.3x to
3.9x faster. The thresholds depend on the machine, so calibrate first, in the
same allocation and directory as the W3 build:

```sh
sweep=eval/pace/shadow/sweep.py
python3 "$sweep" "$OUT" calibrate              # cache on vs Off, 16 workloads, 3 blocks (~45 min)
python3 "$sweep" "$OUT" calibrate-report       # prints suggested --off-below and --keep-above
```

Then add the arms to W3 (use a fresh `OUT` if six-arm blocks already exist
there, since a result set keeps one arm list):

```sh
X="--extra-arms tuned,fast --off-below <off> --keep-above <keep>"
python3 "$driver" "$OUT" smoke --rate 20000 $X
python3 "$driver" "$OUT" pilot --rate 0 $X        # then qualify and run with the same $X
python3 eval/pace/shadow/report.py "$OUT/runs.jsonl"
```

With the batch script, pass the arms and thresholds through the environment
(`sbatch --export` splits on commas, so use `+` between arms):

```sh
sbatch --export=ALL,OUT="$OUT2",EXTRA_ARMS=tuned+fast,OFF_BELOW=<off>,KEEP_ABOVE=<keep> eval/pace/shadow/w3.sbatch
```

`tuned` adds `NATS_SLC_POLICY_SHADOW=1 NATS_SLC_POLICY_ABORT=1
NATS_SLC_POLICY_OFF_BELOW=<off> NATS_SLC_POLICY_KEEP_ABOVE=<keep>` to the
regular policy. `fast` also sets `NATS_SLC_POLICY_SHADOW_CONTINUOUS=1`. On the
M4, fast returned to OnScan 1 s after reuse resumed and used 1.2% less CPU
than adaptive on W3, but cost 4 to 9% throughput where the cache stays off at
high lookup rates. Report both, and treat tuned as the primary arm.

Uncapped throughput, stock against the regular, tuned and fast policies and
fixed Off, 25 workloads, 10 blocks:

```sh
python3 "$sweep" "$OUT" tput --off-below <off> --keep-above <keep>
python3 "$sweep" "$OUT" tput-report
```

The server's GOMAXPROCS is the size of `SERVER_CPUS`, and results go to
`tput-p<N>.jsonl`, so a second allocation with `SERVER_N=8` gives the
8-core sweep without mixing results. `--only` limits a run to named
workloads. On the M4 (3 blocks), tuned was 1.23x to 3.59x stock where the
regular policy was 0.74x to 1.22x, and matched it where the cache pays.
