# Does the existing adaptive cache beat both global modes?

## Pilot and screening

All timed comparisons used CPU nanoseconds per publish delivered to the application subscriber at a total offered load of 400,000 publishes/s. This experiment measured CPU at matched delivered load. It did not measure maximum throughput.

The fixed-mode pilot selected 768 subjects. In the reuse half, OnScan saw 0.354 shared lookups per delivered publish and a 99.96% shared hit rate. It used 2,934 ns/publish vs 3,043 for Off. In the unique half, OnScan saw roughly one lookup per publish, essentially zero hits, and used 4,724 ns/publish vs 3,514 for Off. The smoke checks verified the actual account modes and fixed versions, a manual Off→OnScan switch with one version increment, and normal adaptive operation. The initial pilot and later screen ran at the same delivered load but at different absolute CPU levels. The screen and confirmation comparisons use their own serial blocks.

| Mix, 45 s per half | Fixed Off | Fixed OnScan | Manual | Adaptive | Delivered/s across arms | Lower fixed CPU by half |
|---|---:|---:|---:|---:|---:|---|
| 1. Reusable → unique | 1,769.63 | 2,102.59 | 1,697.16 | 1,805.06 | ~399,998 | OnScan → Off |
| 2. Unique → reusable | 1,766.73 | 2,021.57 | 1,679.07 | 1,827.04 | ~399,998 | Off → OnScan |
| 3. Reusable → 50% one-time | 1,659.67 | 1,889.89 | 1,695.99 | 1,994.06 | 399,997–399,998 | OnScan → Off |
| 4. Zipf 1.2 → uniform, same 16,384-subject catalog | 1,713.45 | 2,121.35 | 1,746.13 | 1,829.58 | ~399,998 | Off → Off |
| 5. Unrelated literal → matching wildcard churn | 1,828.96 | 1,710.52 | 1,665.64 | 1,695.48 | 399,992–399,998 | OnScan → OnScan |

Off had lower CPU in the 50% one-time half even as fixed OnScan's shared hit rate stayed at 11.5% and the adaptive arm stayed OnScan throughout. In the catalog mix, OnScan saw 0.256 and 0.970 shared lookups per application publish and 26.3% and 3.3% shared hit rates in the Zipf and uniform halves, respectively. In mix 5, 500 pairs/s yielded about 1,000 applied SUB/UNSUB operations/s in both halves across all modes. The matching-wildcard half added 312,108–313,992 churn-client deliveries per run, about 6.9–7.0k/s, excluded from the CPU denominator. OnScan hit rates were approximately 100% and 96.8%. Its measured CPU beat Off in both churn halves. Manual's one-block lead on that mix does not establish a phase crossover.

The complete blocks were lossless and passed the throughput and churn matching checks. Manual's screen advantage over the better fixed arm was +72.47, +87.66, −36.32, −32.68 and +44.88 ns/publish for mixes 1–5. The runner selected mix 2 before using the adaptive measurements for any decision.

## Fresh confirmation: unique → reusable

Adaptive beat fixed OnScan in **5/5** blocks and lost to fixed Off in **5/5**. Manual beat both in **5/5**. The runs delivered 399,997.69–399,998.35 publishes/s with no delivery loss. Arm medians were 1,744.20 Off, 2,070.77 OnScan, 1,693.44 manual, and 1,897.59 adaptive, all in ns per delivered publish.

| Paired comparison | Median savings, ns/publish | Median paired savings | Wins | All five paired differences, ns/publish |
|---|---:|---:|---:|---|
| Adaptive vs Off | −153.39 | −8.79% | 0/5 | −109.78, −153.39, −130.10, −179.01, −153.97 |
| Adaptive vs OnScan | +178.50 | +8.62% | 5/5 | +254.51, +136.44, +178.50, +158.41, +191.43 |
| Manual vs Off | +42.09 | +2.41% | 5/5 | +82.61, +16.08, +78.35, +39.90, +42.09 |
| Manual vs OnScan | +386.95 | +18.50% | 5/5 | +446.90, +305.91, +386.95, +377.33, +387.49 |

The phase-best fixed reference, weighted by manual's actual deliveries and ignoring switching costs, saved 27.51–57.41 ns/publish versus fixed Off across the five blocks. The real manual switch paid the measured switch and warm-up cost and still saved 16.08–82.61 ns/publish. Timing variations between independent server processes can put manual on either side of the phase-best reference. The manual assignment happened at the boundary, with the traffic change recorded 0.18–2.57 ms after the nominal boundary across these trials.

The trace points to repeated failed probes while subjects were unique. Adaptive turned Off within 2 s of initial traffic, then made three unsuccessful OnScan probes per run. Those probes lasted 16–18 s combined in each 45 s unique half. The next probe took the account into the retained OnScan period between 1 s before and 2 s after the boundary, by the per-second mode samples. Adaptive used a median 391.66 ns/publish more than manual in the unique half and 4.40 more in the reusable half. At this phase length, there was a modest repeatable switching opportunity and the existing controller missed it, with most excess CPU accruing before recovery.

Test one probe gate that uses a cheap sampled reuse estimate while Off. Measure the signal's CPU cost and whether it prevents futile probes without delaying recovery. The live controller was unchanged during this experiment.

A separate 12+12 s probe-enabled replay across the same boundary completed 956 checks across the four arms. Each passed 119 checks before the boundary and 120 after it, with zero probe errors, stale results, missed deliveries or application delivery loss. These replays are outside the timing results.

## Reverse direction check

One fresh, separately labeled 45+45 s block fit before the timing cutoff. For reusable → unique, Off / OnScan / manual / adaptive measured **1,753.45 / 2,079.22 / 1,612.88 / 1,778.87 ns per delivered publish**. Adaptive beat OnScan by 300.35 ns/publish and trailed Off by 25.42. This is one additional block. It is excluded from the five-block confirmation.

## Evidence

[Representative confirmation plot](confirmed.svg) · [Compact raw traces](runs.jsonl.gz) · [Revisions and settings](provenance.json) · [Recorded commands](commands.txt) · [Portable reproduction](README.md)

The pinned Go 1.26.9 run passed all 13 focused top-level tests, including the controller, live delivery, opt-out, mode switching and concurrent sublist tests under the race detector. [Test output](go-test.txt) and [exact test command](commands.txt).
