# Running Part C on PACE

Scripts for running the evaluation on a PACE node held exclusively (`--exclusive`), with the server and the harness pinned to separate physical cores and the CPU model recorded. Run everything from the repository root, on the `part-c-results` branch.

## One-command replication

On a PACE login node, with this branch checked out in a full Git clone (Part B builds historical commits), run:

```sh
eval/pace/replicate.sh --dry-run     # preview; no setup or jobs
eval/pace/replicate.sh               # setup, then submit all four jobs
```

The launcher loads the Go module if needed, downloads Go 1.26.9 and dependencies, creates `../nats-part-b`, builds the binaries, and prepares matplotlib. Setup must finish on the login node before disconnecting. It then submits:

| Job | Settings | Time limit |
| --- | --- | --- |
| `parta-bench` | `BenchmarkCacheServerChurn`, 2 million messages per trial, 10 repetitions | 3 h |
| `partc-matrix`, first group | `headline partA lockfree onetime cores phase jsmqtt`, 10 repetitions, 5 s windows (phase uses 40 s) | 11 h |
| `partc-matrix`, second group | `churn full`, 10 repetitions, 5 s windows; waits for the first matrix group to succeed | 13 h |
| `partb-run` | Krteyu's `eval/part-b/run.py`, 3 repetitions | 6 h |

These are the settings used for the original PACE runs. Each job requests an exclusive node and uses the existing CPU selection and recording scripts. The two matrix jobs run sequentially because they rebuild shared binaries. Once all four job IDs appear, SSH can be closed.

Allocation settings can be supplied for the teammate's account:

```sh
PARTITION=coc-cpu ACCOUNT=coc eval/pace/replicate.sh
```

Omit those variables to use cluster defaults; `QOS` and `GO_MODULE` can also be set. Time limits are configurable with `MATRIX_FIRST_TIME`, `MATRIX_SECOND_TIME`, `PARTB_TIME`, and `BENCH_TIME`; Slurm checks all four requests before setup starts. `REPS`, `DUR`, and `REPEATS` override the matrix repetitions, matrix window, and Part B repetitions. `PARTB_DIR` changes the sibling checkout's location.

The launcher stops if another evaluation is active in this checkout, or if the measurement source has uncommitted changes. An existing Part B checkout must be clean. `--dry-run` works without Slurm, Go, downloads, or filesystem writes.

Each launch saves `setup.log`, `run.json` (source commit, resolved source refs, settings, and time limits), and `jobs.tsv` (job IDs and log paths) under `eval/pace/logs/replicate-<timestamp>-<pid>/`. Partial submission failures leave the IDs of jobs already submitted in that file. The usual result paths below are unchanged.

Source defaults are upstream `64dda80` for stock, `origin/part-b-policy` for policy and Part B, and `origin/part-a-mechanisms` for the policy merge. They are resolved once to commit hashes and passed to the jobs. To reproduce an earlier code snapshot, check out that Part C commit and set `STOCK_REF`, `POLICY_REF`, `POLICY_MERGE`, and `PARTB_REF` to its recorded commits. Numerical results also depend on the node's CPU model, which is recorded with the results.

For the recorded 2026-11-23 experiment, check out `1d02434a` (the last commit whose
server and harness source is unchanged from the measured `6ef0cf05` revision; later
commits add workloads and change `matrix.sh` defaults such as probe-off twins and
`parta-nocache`), then use its reproduction tooling with the following fixed refs
instead of the moving branch defaults:

```sh
PARTITION=coc-cpu ACCOUNT=coc \
STOCK_REF=865fba20886603c031ce8eaff6ab82771c21033e \
POLICY_REF=54bdba47f0bc99fd117f4a90160fe56c2e895ca2 \
POLICY_MERGE=fd39439cf504aaff68d3018ee5444aefa4dd52e5 \
PARTB_REF=54bdba47f0bc99fd117f4a90160fe56c2e895ca2 \
REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s REPEATS=3 \
SERVER_N=8 CLIENT_N=8 PPROF=1 CALIBRATE=1 \
eval/pace/replicate.sh
```

Use the teammate's allocation settings where necessary. The recorded nodes used a Xeon
Gold 6226, with server CPUs `0-7` and clients `12-19` on separate NUMA nodes; another CPU
or placement can produce different numbers. The [recorded-run index](../../results/pace-2026-11-23/README.md)
links all result sets, logs, checksums and analysis commands.

## Follow-up experiments

`eval/pace/followup.sh` builds once on the login node (stock from the recorded
2026-11-23 run, `POLICY_REF`/`PARTB_REF=8135d59a` and `POLICY_MERGE=df904481`
by default) and submits independent exclusive jobs that share that build
(`SKIP_BUILD=1`), so they can run at the same time:

```sh
eval/pace/followup.sh --dry-run                 # commands only
PARTITION=coc-cpu ACCOUNT=coc eval/pace/followup.sh            # all jobs
eval/pace/followup.sh matched partb             # a subset
```

| Job | What | Plans / settings | Default limit |
| --- | --- | --- | --- |
| `matched` | CPU per operation at 50% and 80% of stock's saturation, next to saturation runs | `matched`, stock saturation from `MATCHED_FROM` (default the recorded `full` plan) | 8 h |
| `zipf` | Zipf popularity with reuse distances | `zipf` | 10 h |
| `accmix` | Two accounts at once; mixed microservice traffic | `accounts mixed` | 7 h |
| `conns8` | 4, 8 and 16 connections at 8 server cores | `conns`, `CONNS_PROCS=8` | 4 h |
| `numa` | Same vs cross NUMA node at 4 server and 8 harness cores | `conns` twice, `PLACEMENT=same TAG=same4` and `PLACEMENT=cross TAG=cross4` | 7 h |
| `rrcontrols` | Every request/reply workload with a probe-off twin, churn over 4 connections | `rrcontrols` | 11 h |
| `partb` | Part B's study at 10 repeats without the 800k cap | `REPEATS=10 PARTB_RATE=0` | 4 h |

Every follow-up matrix plan includes `admit+trie+selrb+lockfree+optstore`, using
`NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1`.
The harness saves the measurement-window deltas of `num_write_locks`,
`write_lock_wait_ns` and `write_lock_held_ns` from `/subsz` in JSONL and CSV.

Every matrix plan also runs `parta-nocache`, Off from Part A's binary, where it has
`nocache`, and probe-off twins for request/reply and mixed workloads. Validate with
the new plans named, e.g.
`python3 eval/pace/check_results.py --matrix results/part-c/<date>_*.jsonl --plans matched zipf accounts mixed conns conns-same4 conns-cross4 rrcontrols`
(the checker reads each run's `_expected.tsv`), and
`--part-b results/part-b-pace/<date>-<job>-rate0 --part-b-reps 10` (its expected-trial
check is unchanged). `analyze_results.py` (`--part-b`/`--bench` now optional) adds
`probe_twins.csv`, `matched_load.csv`, `accounts.csv` and `reuse_distances.csv`.

`PLACEMENT=same` needs SERVER_N + CLIENT_N physical cores on one NUMA node (12 on the
Xeon Gold 6226). The `matched` plan's rates come from stock's medians in
`MATCHED_FROM`; use a file from the same CPU model.

The remaining sections describe the individual setup and submission steps.

## 1. Check what the cluster offers (about 10 minutes)

```sh
eval/pace/check.sh                    # report from the login node, then a 10-minute exclusive test job
cat eval/pace/logs/check-<jobid>.out  # when the job has finished
```

The report answers:

- **Partitions and time limits.** The matrix needs about 20 hours at 10 repetitions. Split it into jobs that fit the limit with `PLANS=` (see step 3).
- **Whether `--exclusive` is accepted** (dry runs at 8, 12 and 24 hours) and, from the job, whether it was granted (`OverSubscribe=NO`).
- **The node's CPU model, sockets, cores, NUMA nodes and frequency governor.**
- **Whether pinning works.** Two processes on disjoint core lists must report those lists back.
- **The core lists the runs would use** (`eval/pace/cpus.py`). The server gets 8 physical cores of one NUMA node and the harness 8 others, one thread per core, so SMT siblings stay idle. A node needs at least 16 physical cores.
- **Tools and internet** on the login node and in the job.

Set `PARTITION=<name>` if the default partition is not the right one.

## 2. Set up (once, on the login node)

```sh
eval/pace/setup.sh
```

Downloads Go 1.26.9 and the Go modules, checks out `part-b-policy` next to the repository (`PARTB_DIR` to change where, `PARTB_REF` for the source ref), builds `eval/bin/` (stock, Part A, the Part B policy, the test binary and the harness), and creates the plot environment. Compute nodes may have no internet, so all downloads happen here.

## 3. Submit the runs

Estimate first, then give each job the estimate plus a margin, within the cluster's limit:

```sh
DRYRUN=1 PLANS="headline partA lockfree onetime cores phase jsmqtt" eval/run_all.sh   # about 9 h at 10 reps
DRYRUN=1 PLANS="churn full" eval/run_all.sh                                            # about 11 h

matrix_job=$(sbatch --parsable -t 11:00:00 --export=ALL,PLANS="headline partA lockfree onetime cores phase jsmqtt" eval/pace/matrix.sbatch)
sbatch --dependency=afterok:"${matrix_job%%;*}" -t 13:00:00 --export=ALL,PLANS="churn full" eval/pace/matrix.sbatch
sbatch eval/pace/part_b.sbatch                  # Krteyu's run.py, pinned (REPEATS=3 by default)
sbatch eval/pace/bench.sbatch                   # Part A's BenchmarkCacheServerChurn
```

The estimates were made on the laptop; a different node may differ, but run time is mostly fixed windows, so not by much.

| Job | Output |
| --- | --- |
| `matrix.sbatch` | `results/part-c/<date>_<cpu>_<plan>.*` as on a laptop, plus `_machine.txt` (lscpu, NUMA, cgroup, governor, Slurm job) |
| `part_b.sbatch` | `results/part-b-pace/<date>-<jobid>/`: run.py's files plus `pinning.json` |
| `bench.sbatch` | `results/part-a/server_churn_pace-<jobid>_raw.txt` |
| all | Slurm logs in `eval/pace/logs/` |

## How the pinning works

- **Matrix:** `eval/matrix.sh` runs each harness under `taskset -c $CLIENT_CPUS`, and the harness (`-servercpus`) starts the server under `taskset -c` on the first `-procs` CPUs of `SERVER_CPUS`, with `GOMAXPROCS` equal to that count. A workload with `-procs 0` gets all 8 server cores. Each run records the CPU lists both processes were actually allowed (`server_cpus_allowed`, `harness_cpus_allowed`), and the harness refuses to run if the server's list is not the requested one. The "client" bound is 90% of the harness's pinned cores.
- **Krteyu's `run.py`:** `eval/pace/part_b_pinned.py` runs it unchanged, except that each harness command gets the `taskset` prefix and its `-bin` becomes a wrapper that execs the server under `taskset` (the PID is the server's, so the harness still measures and stops it). It also points `run.py`'s `HARNESS` from `0d603e6a`, which is no longer on GitHub, to `9b874273`, which has the identical harness files.
- **`BenchmarkCacheServerChurn`:** `bench.sbatch` enables `NATS_CACHE_BENCH_PROCESS=1`. The test executable starts a child copy that hosts only the server, pinned to `SERVER_CPUS`; publishers, subscribers and churn stay in the parent, pinned to `CLIENT_CPUS`. Each process gets its own CPU count as `GOMAXPROCS`. The benchmark checks both actual CPU masks before timing and records them in `# cache-bench` JSON lines in the raw results. The four publishers, 512 subjects, 16-byte payload, subscriber/churn combinations and flush-based timing are preserved. Ordinary benchmark commands still use the original in-process mode. These PACE results use separate processes and must be labelled that way when compared with the earlier laptop results. As in the original benchmark, `config=stock` is Part A's code with switches off; the matrix also runs the upstream stock binary.

Before the long benchmark job, a short check on an allocated compute node is:

```sh
eval "$(python3 -I eval/pace/cpus.py)"
NATS_CACHE_BENCH_PROCESS=1 GOMAXPROCS=8 taskset -c "$CLIENT_CPUS" go test ./server/ \
    -run '^$' -bench '^BenchmarkCacheServerChurn$' -benchtime=2000x -count=1
```

Every `# cache-bench` line must show the selected server and client CPU lists on separate cores. This command uses the default eight client cores; use their actual count for `GOMAXPROCS` if `CLIENT_N` was changed.

## Known limits

- `PARTB_RATE` (see `part_b_pinned.py`) replaces `run.py`'s `-rate 200000` per connection; `0` removes the 800k msgs/s offered-load ceiling.
- `run.py`'s harness predates the `/proc` reading, so on Linux it measures server CPU with `ps`, in whole seconds. Over its 15 to 60 s windows that is a 2 to 7% error in `server_cpu_pct` and in `cpu_us_per_publish`. Pointing `HARNESS` at a newer Part C commit fixes it, if `phase-harness.patch` is updated to apply there.
- The cluster's frequency governor and turbo settings are recorded, not changed.

## Validate and interpret a completed run

Check the four jobs with `sacct -X -j <job-ids> --format=JobID,JobName,State,ExitCode,Elapsed`.
They must finish as `COMPLETED` with `0:0`. A completed batch job alone does not establish
that every measurement succeeded: `matrix.sh` logs failed individual runs and continues.

The standard-library checker reads results without starting any jobs or rebuilding binaries.
For the original PACE run, from the repository root:

```sh
python3 eval/pace/check_results.py \
    --matrix results/part-c/2026-11-23_*.jsonl \
    --part-b results/part-b-pace/2026-11-23-7250619 \
    --bench results/part-a/server_churn_pace-7250429_raw.txt
```

Choose only the matrix files from the intended run. If it crossed midnight, also include
the next date's files; if it was rerun, select one file per plan explicitly. The checker
rejects duplicate plans rather than pooling different experiments. It ignores `_pprof.jsonl`
and `_calibration.jsonl` when counting measurements. Use `--reps` and `--part-b-reps` for
different repetition counts, or `--plans` for an intentionally partial matrix.

At the default settings, expect:

| Plan | Measured runs |
| --- | ---: |
| headline | 120 |
| partA | 450 |
| lockfree | 540 |
| onetime | 540 |
| cores | 720 |
| phase | 140 |
| jsmqtt | 480 |
| churn | 2,300 |
| full | 1,950 |
| Total matrix | 7,240 |
| Part B | 57 |
| Benchmark | 180 result rows |

Checks include every expected workload/configuration/repetition, strict JSON parsing,
zero reported probe failures, undelivered messages, request/churn errors and slow consumers,
probe execution outside the probe-off controls, positive throughput, CPU model recording,
and disjoint actual CPU masks matching the matrix's requested CPU lists. For Part B, the
full per-run JSON is checked as well as `runs.jsonl`; its older harness records intended CPU
pools rather than actual per-process masks. The checker is a basic data audit; separately
inspect profiles, calibration records, applied churn, and source versions in the headers.

Interpret the `.md` tables and plots only after resolving audit failures:

- Compare mechanisms with `parta-off`; show upstream `stock` alongside it. They use different
  server layouts, so a gain over stock alone does not isolate a mechanism's effect.
- Use the medians and confidence intervals. A ratio interval spanning 1 does not establish a
  clear speedup. Keep workloads, payloads, cores, CPU model and applied churn comparable.
- Review p99 latency, server CPU ns/op, allocations/op and `bound` alongside throughput.
  Client saturation or an unmet churn target limits what the result says about the server.
- Compare policy with `nocache` and the best fixed configuration for each workload. Inspect
  phase time series and decision logs for switching behavior, not just whole-window averages.
- Krteyu's runner offers four publishers at 200k messages/s each. Results near 800k/s reach
  that offered-load ceiling; use CPU cost to compare configurations there. Its whole-second
  Linux `ps` accounting also limits precision of small CPU-cost differences.
- Summarize `server_churn_pace-<jobid>_raw.txt` with `benchstat -col /config <file>`.
  Its `config=stock` is Part A with switches off, as in the original benchmark.

The reviewed PACE findings, source versions, measurement limits and targeted follow-ups are
in [docs/part-c-results.md](../../docs/part-c-results.md). The original laptop write-up is
preserved in [docs/part-c-results-2026-11-15.md](../../docs/part-c-results-2026-11-15.md).

The supplied PACE archive passes the basic audit. Its controls show a substantial probe
effect on quiet request/reply, and its highest requested churn rates were not reached.
Do not infer unprobed performance or 20k churn capacity from those labels alone.

To regenerate the review's medians, probe controls, churn diagnostics and static plots:

```sh
eval/.venv/bin/python eval/pace/analyze_results.py \
    --matrix results/part-c/2026-11-23_*.jsonl \
    --part-b results/part-b-pace/2026-11-23-7250619 \
    --bench results/part-a/server_churn_pace-7250429_raw.txt \
    --out results/pace-2026-11-23 --plots
```

Omit `--plots` to use only the Python standard library. Plans remain separate; these CSVs
report medians, while the original matrix Markdown tables provide confidence intervals.
