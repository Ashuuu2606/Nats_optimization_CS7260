# PACE throughput sweep, 8 server cores, 2026-12-08

Step 4 of `docs/PACE_SHADOW_HANDOFF.md` with 8 server cores: `sweep.py tput
--off-below 0.92 --keep-above 0.98`, 25 workloads, arms stock, adaptive,
tuned, fast and off, 10 blocks with the arm order rotated, 0 errors. Job
7649749 on Xeon Gold 6226 `atl1-1-03-007-24-2`, server CPUs 0-7
(GOMAXPROCS 8), harness CPUs 12-19 on the other NUMA node. Same binaries as
`../shadow-w3-2026-12-08/` (copied with `provenance.json`). Batch script:
`../pace-jobs-2026-12-08/tput.sbatch` with `SERVER_N=8`.

Files: `tput-report-p8.md` (ratios to stock), `tput-p8.jsonl` (every run),
`tput-p8.spec.json`, `logs/` (Slurm log and the server logs as a tarball).
The 4-core sweep is in `../shadow-w3-2026-12-08/tput-report-p4.md`.

Median delivered rate over stock:

- `tuned` is faster than stock on every workload: 1.01x (steady-896) to 4.88x
  (nosub-896), 10/10 blocks each.
- Where `adaptive` is slower than stock (pools of 1,280 to 4,096 and 2,048 with
  4 or 16 connections, 0.74x to 0.89x), `tuned` is 1.63x to 2.10x.
- Where the cache pays, `tuned` equals `adaptive` (4.88x vs 4.84x at
  nosub-896, 3.59x vs 3.62x at wchurnmatch2000-896).
- nosub-1152 favours Off at 8 cores (Off 1.61x, `adaptive` 1.11x, `tuned`
  1.54x), the reverse of 4 cores.
- `fast` is within 2% of `tuned` on every workload except nosub-2048-c4
  (0.96x).

These are sweep rows: run.py's per-run checks (effective env, loss, CPU masks)
are not applied, so treat them as throughput only.
