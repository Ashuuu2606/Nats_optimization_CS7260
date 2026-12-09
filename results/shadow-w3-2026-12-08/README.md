# PACE W3 six-arm run and calibration, 2026-12-08

Steps 1 and 2 of `docs/PACE_SHADOW_HANDOFF.md` on branch `part-b-pace-merged`
(86431ea8). Steps 3 (W3 with `tuned`/`fast`) and 4 (throughput sweeps) are not
run yet; they wait on the off/keep thresholds from the calibration below.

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
much higher than the M4's 0.75/0.85.

## Notes

- `report.py` fails on the node's Python 3.9: `datetime.fromisoformat` cannot
  parse the nanosecond timestamps in `window_start`. The batch job therefore
  ended FAILED after all 60 timed runs, and the dependent calibration job was
  resubmitted as 7647411. `summary.md` was regenerated with
  `module load python/3.11.9`; the data is unchanged.
- Calibration ran on a different node of the same type, not in the W3
  allocation.
