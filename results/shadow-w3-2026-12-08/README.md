# PACE W3 six-arm run, calibration and 4-core sweep, 2026-12-08

`docs/PACE_SHADOW_HANDOFF.md` on branch `part-b-pace-merged` (86431ea8), all
four steps, with one build shared by every folder:

| Step | Folder |
|---|---|
| 1. W3, Krteyu's six arms | this folder (`summary.md`, `runs.jsonl`) |
| 2. Calibration | this folder (`calibrate-report.md`, `calib-p4.jsonl`) |
| 3. W3, eight arms (`tuned`, `fast` at 0.92/0.98) | `../shadow-w3-extra-2026-12-08/` |
| 4. Throughput, 4 server cores | this folder (`tput-report-p4.md`, `tput-p4.jsonl`) |
| 4. Throughput, 8 server cores | `../shadow-tput8-2026-12-08/` |

The batch scripts for steps 3 and 4 are in `../pace-jobs-2026-12-08/`. Steps 3
and 4 use the binaries built here, copied with `provenance.json`, so every
folder has the same binary hashes.

## Setup

| | |
|---|---|
| Server | `172a8d08` (Krteyu's `6e27498c` plus the opt-in switches from `exp/policy-probe`) |
| Stock | `64dda80` |
| Harness | `1577c0aa` plus `eval/pace/shadow/harness.go.txt` |
| Go | 1.26.9, built on the login node (`provenance.json` has the binary hashes) |
| Nodes | Xeon Gold 6226, `coc-cpu`, `-C gold6226`, exclusive |
| Pinning | server CPUs 0-3 (GOMAXPROCS 4), harness CPUs 12-19, on the other NUMA node |
| W3 job | 7645612 on `atl1-1-03-007-20-1` (`w3.sbatch`: smoke, pilot, qualify, 10 blocks) |
| Calibration job | 7647411 on `atl1-1-03-007-28-2` (`sweep.py calibrate`, 3 blocks) |

## Files

- `summary.md`: `report.py runs.jsonl`, the W3 tables.
- `runs.jsonl`: every smoke, pilot, qualify and timed run, with its checks.
- `calibrate-report.md`, `calib-p4.jsonl`: cache always on (`scan`) vs `off`, 17 workloads.
- `provenance.json`, `placement.json`, `arms.json`, `pilot-rate.json`, `qualified-rate.json`, `calib-p4.spec.json`, `commands.txt`: pins, CPU layout and exact commands.
- `logs/`: server logs for every run and both Slurm job logs.

Binaries and the exported source trees are left out; `run.py OUT build` rebuilds
them from the pins.

## Results

Smoke: all six arms passed. 0 missed, stale or errored probes; CPU masks
matched; the gate vetoed twice on about 20,000 samples each, then recovered to
OnScan.

Pilot: stock's unique half was slowest (566k deliveries/s; other arms 1.06M to
1.32M), so the cap is 49,543/s per publisher (396k/s total). All arms qualified.

W3, 10 of 10 blocks valid, 0 loss. Server CPU per delivered message, paired:

| Comparison | Median saving | Wins | 95% block bootstrap |
|---|---:|---:|---|
| gate vs stock | +14.06% | 10/10 | +13.50% to +14.58% |
| gate vs adaptive | +0.57% | 9/10 | +0.05% to +1.23% |
| gate vs off | +2.42% | 10/10 | +2.12% to +2.84% |
| adaptive vs off | +1.90% | 10/10 | +1.61% to +2.11% |
| gate vs manual | -2.45% | 0/10 | -2.89% to -2.00% |

The gate wastes 1 to 2 probes per block (5 to 11 s) where adaptive wastes 3 to
4 (16 to 21 s), and captures 51% of manual's saving over Off (adaptive 39%).
It returns to OnScan late, though: its reuse-half hit rate is 86.6% against
99.98% for adaptive, which costs 22 ns per delivery in that half.

Calibration: the cache pays only at 0.99 hits or more, except uniform 1,152
subjects, which wins at 0.87 (1.19x) while Zipf 1.1 at 0.86 and Zipf 1.3 at
0.89 lose. `calibrate-report` suggests `--off-below 0.92 --keep-above 0.98`,
much higher than the M4's 0.75/0.85. Steps 3 and 4 use 0.92/0.98.

Throughput, 4 server cores (job 7649748, 25 workloads, 5 arms, 10 blocks, 0
errors; `tput-report-p4.md`). Median delivered rate over stock:

- `tuned` is faster than stock on every workload: 1.02x (steady-896) to 2.96x
  (churn-4096), 10/10 blocks each.
- Where `adaptive` is slower than stock (pools of 1,280 to 4,096 and 2,048 with
  4 or 16 connections, 0.72x to 1.02x), `tuned` is 1.57x to 1.99x.
- Where the cache pays (896 subjects, wildcard churn), `tuned` equals
  `adaptive` (2.46x vs 2.43x at nosub-896, 3.31x vs 3.33x at
  wchurnmatch2000-896).
- Costs of the thresholds: nosub-1152 (87% hits, the calibration exception)
  1.65x vs `adaptive` 1.84x; reqrep-lchurn200 1.95x vs 2.08x.
- `fast` is up to 5% below `tuned` where the cache stays off (0.95x at
  nosub-2048, 0.97x at 2,048 with 4 or 16 connections), the cost of the
  continuous sampler; elsewhere they are within 2%.

The 4-core sweep ran as job 7649748 on `atl1-1-03-007-23-1`, server CPUs 0-3,
harness CPUs 12-19. Its Slurm log and server logs (tarball) are in `logs/`.

## Notes

- `report.py` fails on the node's Python 3.9: `datetime.fromisoformat` cannot
  parse the nanosecond timestamps in `window_start`. The batch job therefore
  ended FAILED after all 60 timed runs, and the dependent calibration job was
  resubmitted as 7647411. `summary.md` was regenerated with
  `module load python/3.11.9`; the data is unchanged.
- Calibration ran on a different node of the same type, not in the W3
  allocation.
