# Targeted PACE follow-up

The November 23 PACE results at `1d02434a471334baded92726539fe59829581c3b` motivate a probe-off reuse screen. The one-time sweep combined admission with LOCKFREE and showed different throughput and CPU rankings, so it cannot isolate the effect of admission at matched load. The correctness probe changed quiet traffic, and high wildcard targets often missed their requested rates. This follow-up uses one integrated binary for each fixed-mode comparison and records applied work.

## Start with the quick screen

Fetch `part-c-results` and the handoff branch in a full clone. On the login node, make Go 1.26.9 and its modules available to compute nodes. Use your PACE partition and account as needed. Submit from the repository root:

```sh
git fetch origin
git switch --track origin/part-b-pace-followup
GOTOOLCHAIN=go1.26.9 go mod download
sbatch --export=ALL,QUICK=1 eval/part-b/pace-followup.sbatch
```

Use `git switch part-b-pace-followup` if the handoff branch is already local. Supply your allocation's `--partition` and `--account` to `sbatch` if required. Slurm writes `partb-targeted-<job ID>.out` and the runner writes `pace-reuse-<job ID>/` by default.

Quick mode runs 36 trials across three workloads: 10% one-time subjects without delivery, 50% with delivery, and the 768-subject delivery case. It uses one saturation pilot and three paced repeats per mode, with a three-second warm-up and four-second measurement window. The timed portion is about four minutes, plus build, startup, and queue time.

## Interpret the screening results

1. **Check comparable work.** In `runs.jsonl`, filter to `stage: "screen"`. Compare `offered`, `inbound`, `delivered`, and `applied_changes` across modes for the same workload and repeat. The runner rejects paced ingress more than 2.5% from target and aborts on delivery or slow-consumer errors. Delivery should be near one message per inbound publish in the steady one-subscriber cases. A failed or incomplete job can leave partial output. Check the Slurm log and verify that the quick run has 36 rows.
2. **Read the paired CPU differences.** In `screen-paired.json`, `scan-vs-off` is `100 × (1 − OnScan CPU per publish / Off CPU per publish)`, calculated within each repeat. A median of `+8` means OnScan used about 8% less CPU at the matched rate. A negative value favors Off. `admission-vs-scan` isolates the effect of admission in the cached mode. Keep the individual paired values alongside the median. Three consistent differences can justify a follow-up. A sign change, or a difference close to the run-to-run spread, is inconclusive. The bootstrap interval from three pairs is descriptive.
3. **Use both reuse counters.** `shared_lookups_per_publish` shows how often traffic reached the shared matcher. `shared_hit_rate` is conditional on those lookups. A high hit rate with almost no shared lookups can have little effect on whole-server CPU. A null hit rate means there were no shared lookups in the measurement window. Off can report lookup demand but cannot observe hits a cache would have produced.
4. **Keep throughput and correctness separate.** The `saturation` rows set the paced rate. A single quick pilot per mode gives a starting point for matching load. The paced CPU differences do not establish a throughput gain. Quick performance trials run with the correctness probe off. The full targeted job has separate probe-enabled validation.

If plain OnScan consistently helps one workload and Off helps another, confirm those choices before using them as the two simultaneous accounts. If admission alone wins, treat it as a separate candidate because the existing controller switches only between Off and plain OnScan.

Return the Slurm log, `runs.jsonl`, `screen-paired.json`, `paired.json` if present, `provenance.json`, and `commands.sh`. Include any errors or incomplete workload labels.

## Confirm with the full targeted run

```sh
sbatch --export=ALL,QUICK=0 eval/part-b/pace-followup.sbatch
```

The full run screens all reuse cases, confirms selected comparisons with ten fresh pairs, and runs a separate delivery probe per selected mode. Use its paired results for performance claims and the next experiment’s workload selection.

## Run the reuse screen inside an allocation

Use an exclusive Linux compute allocation with Go 1.26.9, Python 3, and both Part B and the pinned Part C harness objects available locally. Select disjoint physical cores with Part C’s selector. No throughput matrix or controller build is involved.

```sh
selector="$(mktemp)"
git show 1d02434a:eval/pace/cpus.py > "$selector"
export SERVER_N=4 CLIENT_N=8
eval "$(python3 "$selector")"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/pace_followup.py "$PWD/pace-reuse-output" --study reuse
```

The runner tries 0%, 10%, and 50% one-time subjects with the original 512-subject pool, first without subscribers and then with delivery. It adds a 768-subject delivery case and falls back to literal churn if no plain OnScan screen wins all three pairs. Modes rotate across repetitions and use the pinned harness's deterministic per-publisher seeds. Saturation trials select the common offered rate at 70% of the slowest median ingress. The runner screens at that rate, then repeats the strongest consistently signed cases with ten fresh pairs and a separate probe-enabled validation run per selected mode.

## Later wildcard screen

After the two-account comparison, submit `sbatch --export=ALL,STUDY=wildcard eval/part-b/pace-followup.sbatch`, or run inside the same allocation:

```sh
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/pace_followup.py "$PWD/pace-wildcard-output" --study wildcard --wildcard-pairs 500
```

The runner rejects mismatched ingress or applied churn. Under matching churn it also checks that delivered message rates are comparable across configurations. Lower the churn target if the modes cannot sustain the same applied work.

## Artifacts and pending measurements

The runner records provenance, CPU masks, topology, exact invocations, raw snapshots, and compact per-run and paired differences. CPU uses Linux process user plus system ticks, divided by `getconf CLK_TCK`. Performance trials disable the correctness probe. [Linux process-stat fields](https://man7.org/linux/man-pages/man5/proc_pid_stat.5.html)

The two-account workload selection depends on completed reuse data. Sweep frequency still requires a direct diagnostic counter. Capacity evictions in this runner measure entries removed and cannot distinguish individual sweeps. The disconnect, concurrency, and controller-candidate experiments remain gated on the screening evidence. Collect CPU and mutex profiles separately from headline trials. [Go diagnostics guide](https://go.dev/doc/diagnostics)
