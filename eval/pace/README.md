# Running Part C on PACE

Scripts for running the evaluation on a PACE node held exclusively (`--exclusive`), with the server and the harness pinned to separate physical cores and the CPU model recorded. Run everything from the repository root, on the `part-c-results` branch.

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

Downloads Go 1.26.9 and the Go modules, builds `eval/bin/` (stock, Part A, the Part B policy, the test binary and the harness), creates the plot environment, and checks out `part-b-policy` next to the repository (`PARTB_DIR` to change where). Compute nodes may have no internet, so all downloads happen here.

## 3. Submit the runs

Estimate first, then give each job the estimate plus a margin, within the cluster's limit:

```sh
DRYRUN=1 PLANS="headline partA lockfree onetime cores phase jsmqtt" eval/run_all.sh   # about 9 h at 10 reps
DRYRUN=1 PLANS="churn full" eval/run_all.sh                                            # about 11 h

sbatch -t 11:00:00 --export=ALL,PLANS="headline partA lockfree onetime cores phase jsmqtt" eval/pace/matrix.sbatch
sbatch -t 13:00:00 --export=ALL,PLANS="churn full" eval/pace/matrix.sbatch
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

- `run.py`'s harness predates the `/proc` reading, so on Linux it measures server CPU with `ps`, in whole seconds. Over its 15 to 60 s windows that is a 2 to 7% error in `server_cpu_pct` and in `cpu_us_per_publish`. Pointing `HARNESS` at a newer Part C commit fixes it, if `phase-harness.patch` is updated to apply there.
- The cluster's frequency governor and turbo settings are recorded, not changed.
