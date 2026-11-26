# Part B adaptive subject-match cache

Set `NATS_SLC_POLICY=1` to enable the per-account Off/OnScan controller. Default caching uses fixed OnScan. `no_sublist_cache: true` is a hard opt-out. An explicit `NATS_SLC_INDEX=dense` or `trie` selects a fixed index and takes precedence over the adaptive flag. The server logs that decision at startup when adaptation was requested.

The controller uses same-version deltas of shared matcher lookups and hits. It keeps the original thresholds, warm-up, and cooldown. Once the cooldown expires, an Off account starts an OnScan probe only if at least one lookup reached its shared matcher during the latest sample interval. An idle Off account makes no transitions and emits no transition logs.

## 57-run attribution study

The cost-score experiment was offline. It used hits, misses, and OnScan scan-work counts and tied a fitted hit-rate rule on all ten eligible held-out workload settings. [Held-out predictions](../eval/part-b/previous-held-out-score.json) The live controller uses hit rate alone. It does not read `WildcardUpdates` or `CandidatesChecked` or apply the Part A break-even estimates.

In the original alternating-workload experiments, fixed Off used less CPU than adaptive on all three schedules. The previously reported 13.7% compares the integrated adaptive build with stock at matched load. It is a whole-build CPU result. Part A's no-subscriber result and its padding ablation concern a different workload. Struct layout is a possible explanation for a Part A baseline difference in this workload, pending a workload-specific ablation. [Earlier stock comparison data](../eval/part-b/previous-stock-comparison.jsonl)

The attribution study measured stock `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, Part A `2fa41fbd37b39ceebc34c7492779cdc9241a2007`, and the integrated server source preserved in `cd7e57ce05a818140fa792b38efdb3ffed880a19`. The integrated build was measured from `ee151c2628d1fe989754265dd00ae80f7200f2ec` plus the idle and index-precedence edits later committed in `cd7e57ce`. These stock comparisons apply to that earlier measured source. The later calibration study used the full Part A merge.

<!-- attribution:start -->
Three serial repeats per mode and schedule. CPU values are medians in µs per inbound publish. Within each repetition, the savings are `100 × (1 − subject CPU per publish / baseline CPU per publish)`. The table reports the median of the three paired percentages. Adaptive versus stock describes the whole build. Adaptive versus fixed OnScan in the same integrated binary isolates the policy.

| Schedule | Stock | Part A OnScan | Integrated OnScan | Adaptive | Fixed Off | Part A vs. stock | Adaptive vs. stock | Adaptive vs. integrated OnScan |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 5 s | 1.546 | 1.589 | 1.588 | 1.516 | 1.325 | -2.3% | +1.9% | +3.6% |
| 15 s | 1.538 | 1.568 | 1.566 | 1.408 | 1.296 | -2.0% | +8.4% | +10.1% |
| 8 s | 1.537 | 1.564 | 1.565 | 1.316 | 1.288 | -1.9% | +14.4% | +15.9% |

Attribution runs achieved 799,994–800,062 publishes/s and about 1,020 applied subscription changes/s. Across all 57 runs the harness recorded zero delivery or probe errors.

Adaptive used less CPU than integrated OnScan in all nine pairs. Part A fixed OnScan used roughly 2% more CPU than stock in these workloads. Integrated fixed Off had the lowest median CPU on all three schedules, although adaptive narrowly beat Off in one eight-second pair. These are CPU savings at matched load.

With matching wildcard churn, the fixed modes used 1.358 (Off), 1.435 (OnScan), 1.434 (OnDense), and 1.401 (OnTrie) µs per publish. These runs achieved 800,041–800,066 publishes/s and about 5,020 applied changes/s. The three cache-enabled modes hit on about 94.6% of shared lookups. Trie used roughly 2.3% less CPU than OnScan, while fixed Off still had the lowest CPU.

[Per-run data](../eval/part-b/results.jsonl) · [Run provenance](../eval/part-b/provenance.json)
<!-- attribution:end -->

## 27-run calibration study

This study measured the integrated merge `5f210d6b08060c717b4e256f07aa75d7168a397f`, which includes Part A `fd39439cf504aaff68d3018ee5444aefa4dd52e5`. The 27-run study compares modes on that integrated binary. It does not update the stock comparison.

`calibrateMatchCache()` returns a per-mode array of nanosecond estimates on private single-threaded sublists. It measures hits, stored and rejected misses, wildcard base work plus work per matched cached subject, and entry into each mode. The snapshot's `WildcardMatches` counts cached entries updated or invalidated by wildcard maintenance in scan and indexed modes. The same counter is exposed as `num_wildcard_matches` in aggregate `/subsz` statistics. `CandidatesChecked` still counts **full-scan-equivalent entries** even in indexed modes. `WildcardUpdates` counts subscription operations, and queue-weight maintenance can contribute cache work without adding a wildcard subscription update.

The fixed-mode comparison runs Off, OnScan, OnDense, and OnTrie with a repeated 512-subject pool and matching wildcard churn. It measures whole-server CPU under contention, which the calibrator does not model. For the model evaluation, each destination mode is priced using its own fixed-mode intervals from the other repetitions. Off's zero hits and matched cached subjects describe its own work only. A real switch would need a way to estimate the destination's events, plus allowance for probing, entry, and warm-up. The live controller stays two-mode while the new measurements are evaluated.

### Merged-revision model evaluation

The fixed runs use startup-selected modes, so each scored interval stays at mode version zero. The estimate is hit cost plus stored miss cost plus rejected miss cost plus wildcard base cost plus per-matched-subject cost. Phase-boundary intervals are excluded. Each held-out repetition is predicted from the two other repetitions of each destination mode under the same workload.

All 27 runs sustained 800,044–800,077 inbound publishes/s. The 7,590 delivery probes reported zero errors. The independently sampled monitor counters occasionally produced a tiny negative rejected-miss delta at interval boundaries. The analysis clamps those residuals to zero and rejects material underflow.

| Workload | Observed winners by repeat | Predicted winners | Correct winners |
|---|---|---|---:|
| 8 s reuse | OnTrie, OnScan, OnDense | OnTrie, OnTrie, OnTrie | 1/3 |
| 8 s unique | Off, Off, Off | Off, Off, Off | 3/3 |
| High-reuse wildcard churn | Off, Off, Off | OnTrie, OnTrie, OnTrie | 0/3 |

In the high-reuse trial, cached modes updated or invalidated about 16 cache entries per wildcard operation, while the full-scan counter was about 604 entries per operation. Scaling scan base cost by cache fill still predicted Trie as the winner in all three repeats, while Off used the least measured CPU.

The model picked **4 of 9** held-out winners. The live controller still uses hit rate.

Before transitions, the best fixed mode saved a median 130.2 ns per publish versus Off in reuse phases and 0.0 ns in unique phases.

The host calibration estimated full-cache entry into Dense and Trie at 53.5 µs and 69.7 µs, respectively. These round-trip estimates omit the lost reuse during cooldown and warm-up.

Median optimistic headroom over fixed Off before transitions was 0.0651 µs per publish. In the eight-second schedule, the controller went Off about 1.95 seconds into unique traffic and began its recovery probe about six to seven seconds later. It then discarded the version-spanning and warm-up samples and required two qualifying windows. Measured adaptive CPU minus the phase oracle was +0.0874 µs per publish, and adaptive minus the fixed-Off reference was +0.0337 µs per publish. The gap includes those decisions, transitions, and fixed-run variability, so it is an end-to-end difference rather than an isolated switch cost.

The calibrated model excludes contention and case-specific matching costs. [Compact calibration data and provenance](../eval/part-b/calibration-results.json)

## Reproduction

The later Mac static-split and observation-cost experiments use a newer integrated server and the two-account harness. Their [results and reproduction commands](../eval/part-b/observation/README.md) include the merged-revision race tests and separate delivery checks.

Run with Python 3 and Go 1.26.9. The current runner exports Part C’s harness at `9b874273bc50b781496b408564607a3235c8f752` from `part-c-results` and applies the harness patches stored with the runner. The packaged measurements record their original harness revision, `0d603e6aa7860b2105ad35ba2d2b9989c0699d38`. The `eval/harness` source is identical at both revisions. The driver saves the exact serial invocations in `commands.sh` and raw output in the requested directory.

```sh
python3 eval/part-b/summarize.py eval/part-b/results.jsonl
python3 eval/part-b/calibration.py eval/part-b/calibration-results.json
out="$(mktemp -d)/calibration"
GOTOOLCHAIN=go1.26.9 python3 eval/part-b/run.py "$out" --study calibration
python3 eval/part-b/calibration.py "$out" --collect "$out/compact.json"
GOTOOLCHAIN=go1.26.9 go test -race ./server -run '^(TestMatchCacheController|TestCacheCounters|TestCacheStatsCounters|TestCacheWildcardMatches|TestCacheModeSwitch|TestCachePendingSweep|TestCacheConcurrent|TestCacheServerSubsz|TestCacheServerSubscriptionChanges|TestSublistRaceOn)' -count=1 -v
GOTOOLCHAIN=go1.26.9 go test ./server -run '^TestCacheCalibrate$' -count=1 -v
```

To rerun attribution using the measured server code, use a separate temporary clone at the earlier integration revision:

```sh
scratch="$(mktemp -d)"
git clone --local --no-hardlinks . "$scratch/source"
git -C "$scratch/source" checkout --detach cd7e57ce05a818140fa792b38efdb3ffed880a19
(cd "$scratch/source" && GOTOOLCHAIN=go1.26.9 python3 eval/part-b/run.py "$scratch/attribution")
python3 eval/part-b/summarize.py "$scratch/attribution/runs.jsonl"
```

The driver rotates modes for three serial repetitions, offers 800,000 publishes/s across four connections, runs one subscriber and a delivery probe at 10 iterations/s, and logs applied churn. The 5-, 15-, and 8-second phase schedules measure 30, 60, and 32 seconds after a five-second warm-up. Stock lacks the dedicated lookup and hit counters, which are recorded as unavailable for it.

On the merged revision, all 22 focused top-level race tests passed with Go 1.26.9, along with the Part A calibration test.

The clean-copy packaging smoke used `run.py "$out" --study calibration --smoke` with dependencies cached and network module downloads disabled. It ran the three calibration samples and a four-second OnScan trial at about 80,000 publishes/s. All 50 delivery probes completed without errors, and both summary scripts reproduced the tables from the packaged data.

## Mac global optimization versus per-account selection

This study used merged server `cb1a996cc5238b3a00aa13287e4b4e569ea8476a`, Part A `df9044811529b4f5987ca37062bb095d5d2cfe44`, and Part C harness `be931f0533e60b220f1bd0617b8c3e1e272c9137`. The original Mac static-split and continuous observation studies used `b2e18923`. Their tables were regenerated from packaged data.

All arms used one experiment binary, four server procs, 3 s warm-up, an 8 s measurement window, and no probe during timing. Across ten interleaved blocks, both accounts sustained about 400,000 publishes/s with one delivery per publish. Combined enabled admission, Trie, selective invalidation, and LOCKFREE. Optimized enabled admission, LOCKFREE, and OPTSTORE with OnScan. The hook verified account modes and effective flags before traffic. Adaptation and shadow were disabled.

| Arm | Reuse / one-time account | Median CPU ns/publish | Reuse write locks/s / sampled hold | One-time write locks/s / sampled hold |
|---|---|---:|---:|---:|
| A | Off / Off | 1,450.1 | 0 / 0.000% | 0 / 0.000% |
| B | Combined / Off | 1,441.9 | 0 / 0.000% | 0 / 0.000% |
| C | Optimized / Optimized | 1,461.4 | 0 / 0.000% | 7,100 / 0.196% |
| D | Optimized / Off | 1,431.3 | 0 / 0.000% | 0 / 0.000% |

Write-lock hold time is already scaled by Part A. A zero estimate means the sampler recorded no held time in that window.

| Comparison | Median paired CPU difference, ns/publish (95% paired interval) | Median paired savings for second arm | Positive / negative pairs |
|---|---:|---:|---:|
| C − D | +24.7 [+14.4, +33.8] | +1.69% | 9 / 1 |
| B − C | −17.5 [−22.0, −11.9] | −1.21% | 1 / 9 |
| A − D | +22.3 [+14.2, +32.3] | +1.54% | 9 / 1 |

The global optimized setting did not close the old static split's advantage on this workload. The optimized static split beat both global fixed settings. All paired results are retained, including the large outliers. Separate correctness replays probed both workload roles and reported zero errors across 440 probes. On the merged revision, 21 focused race tests and 96 cache, sublist, and controller tests passed.

The earlier +22 ns/publish observation result includes shadow sampling and the periodic observer hook. Part A's always-on write-lock instrumentation was present in both of those arms.

```sh
out="$(mktemp -d)/four-arm"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/run.py "$out" --four-arm
python3 -B eval/part-b/observation/summarize.py "$out/runs.jsonl"
```

[Per-run data](../eval/part-b/observation/four-arm-results.jsonl) · [Provenance](../eval/part-b/observation/four-arm-provenance.json)

### Duty-cycled observation on the optimized split

The same merged server and pinned harness ran five fresh paired blocks, with four server procs, 3 s warm-up, 65 s measurement, and about 400,000 delivered publishes/s per account. Global Off was the better global fixed arm in the four-arm study. The three split arms kept the assignments fixed while comparing no observer (D), the one-second observer hook with shadow disabled (H), and the same hook with duty-cycled shadow (S).

The shadow sampled two one-second intervals and then stayed off for 18. It reset its delta baseline at enable, discarded the first interval, and kept only the second complete interval inside the timing window with an unchanged Off mode version and enough lookups. There were 15 valid bursts across five S runs. The median shadow reuse estimate was 14.4%, with a range of 5.0–17.7%.

| Arm | Median CPU ns/publish |
|---|---:|
| Global Off (A) | 1,431.6 |
| Optimized split without observer (D) | 1,404.0 |
| Optimized split with hook only (H) | 1,402.7 |
| Optimized split with duty-cycled shadow (S) | 1,403.2 |

| Paired difference | Median ns/publish (95% paired bootstrap interval) |
|---|---:|
| Observer hook cost, H − D | −1.3 [−26.1, +1.6] |
| Incremental shadow cost, S − H | +1.1 [−0.6, +2.2] |
| Total observation cost, S − D | −1.2 [−25.0, +1.7] |
| Savings remaining against global Off, A − S | +30.0 [+25.3, +30.7] |

The observation-cost intervals include zero, so there was no demonstrated CPU overhead at this resolution. The observed split still saved CPU against Off in all five pairs, with a median paired saving of 2.08%. Both accounts had median write-lock rates and sampled hold fractions of zero across these quiet timed runs. A separate account-A replay recorded 220 probes with zero errors, and the harness checked delivery counts for both accounts.

Duty-cycled observation fits within the observed static-split margin on this workload. The experiment never switched cache modes. It supports testing how the signals behave when accounts exchange workloads, with the live hit-rate policy retained as the baseline.

```sh
out="$(mktemp -d)/duty"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/run.py "$out" --duty --repeats 5
python3 -B eval/part-b/observation/summarize.py "$out/runs.jsonl"
```

[Duty-cycle per-run data](../eval/part-b/observation/duty-results.jsonl) · [Duty-cycle provenance](../eval/part-b/observation/duty-provenance.json)
