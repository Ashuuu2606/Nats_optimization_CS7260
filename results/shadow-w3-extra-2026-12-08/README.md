# PACE W3 eight-arm run, 2026-12-08

Step 3 of `docs/PACE_SHADOW_HANDOFF.md`: Krteyu's six arms plus `tuned` and
`fast` with `--off-below 0.92 --keep-above 0.98` (from the calibration in
`../shadow-w3-2026-12-08/`). Job 7649747 on Xeon Gold 6226
`atl1-1-03-007-21-2`, server CPUs 0-3, harness CPUs 12-19. Same binaries as
`../shadow-w3-2026-12-08/` (copied with `provenance.json`). Batch script:
`../pace-jobs-2026-12-08/w3-extra.sbatch`.

Smoke: all eight arms passed (0 missed, stale or errored probes). `tuned`
aborted its fallback probe on low reuse; `fast` came back through "shadow shows
reuse". Pilot cap 49,341/s per publisher; all arms qualified.

W3, 10 of 10 blocks valid, 0 loss (`summary.md`). Server CPU per delivered
message, paired:

| Comparison | Median saving | Wins | 95% block bootstrap |
|---|---:|---:|---|
| tuned vs stock | +14.84% | 10/10 | +14.60% to +15.21% |
| fast vs stock | +14.64% | 10/10 | +14.40% to +14.92% |
| gate vs stock | +13.92% | 10/10 | +13.72% to +14.48% |
| tuned vs adaptive | +1.15% | 9/10 | +0.77% to +1.69% |
| fast vs adaptive | +0.88% | 10/10 | +0.47% to +1.53% |
| gate vs adaptive | +0.48% | 6/10 | -0.65% to +1.05% |
| tuned vs gate | +1.03% | 9/10 | +0.59% to +1.41% |
| tuned vs manual | -1.74% | 0/10 | -2.20% to -1.07% |

Share of manual's saving over Off: adaptive 42.7%, gate 48.1%, tuned 67.2%,
fast 62.4%.

- Failed probes per block: adaptive 3 to 4 (15 to 21 s), gate 1 to 2 (6 to
  11 s), tuned and fast 2 (4 s, cut short by the abort).
- Return after reuse resumes: fast 1 to 2 s, tuned 2 to 7 s, gate about 7 s.
  Reuse-half hit rate: fast 95.6%, tuned 86.7%, gate 85.6%, adaptive 99.98%.
- `fast` gains in the reuse half but pays for its sampler in the unique half,
  so `tuned` saves slightly more overall.
- Gate vs adaptive is not significant in this run (CI crosses zero); in the
  six-arm run it was +0.57%, 9/10, CI +0.05% to +1.23%.
