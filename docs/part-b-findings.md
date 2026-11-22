# Part B adaptive subject-match cache

Set `NATS_SLC_POLICY=1` to enable the per-account Off/OnScan controller. Default caching uses fixed OnScan. `no_sublist_cache: true` is a hard opt-out. An explicit `NATS_SLC_INDEX=dense` or `trie` selects a fixed index and takes precedence over the adaptive flag. The server logs that decision at startup when adaptation was requested.

The controller uses same-version deltas of shared matcher lookups and hits. It keeps the original thresholds, warm-up, and cooldown. Once the cooldown expires, an Off account starts an OnScan probe only if at least one lookup reached its shared matcher during the latest sample interval. An idle Off account makes no transitions and emits no transition logs.

## Policy and attribution

The cost-score experiment was offline. It used hits, misses, and OnScan scan-work counts and tied a fitted hit-rate rule on all ten eligible held-out workload settings. [Held-out predictions](../eval/part-b/previous-held-out-score.json) The live controller uses hit rate alone. It does not read `WildcardUpdates` or `CandidatesChecked` or apply the Part A break-even estimates.

In the original alternating-workload experiments, fixed Off used less CPU than adaptive on all three schedules. The previously reported 13.7% compares the integrated adaptive build with stock at matched load. It is a whole-build CPU result. Part A's no-subscriber result and its padding ablation concern a different workload. Struct layout is a possible explanation for a Part A baseline difference in this workload, pending a workload-specific ablation. [Earlier stock comparison data](../eval/part-b/previous-stock-comparison.jsonl)

The post-rebase attribution matrix includes stock, Part A fixed OnScan, integrated fixed OnScan, integrated adaptive, and integrated fixed Off. Compare Part A against stock to measure the baseline shift, and adaptive against fixed OnScan in the same binary to isolate the policy. Fixed Off is also a comparator. These tests measure CPU per publish at matched load.

<!-- attribution:start -->
Three serial repeats per mode and schedule. CPU values are medians in µs per inbound publish. Positive paired percentages mean lower CPU for the first mode.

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

## Calibration and mode selection

`calibrateMatchCache()` returns a per-mode array of nanosecond estimates on private single-threaded sublists. It measures hits, stored and rejected misses, wildcard base work plus work per matched cached subject, and entry into each mode. `CandidatesChecked` counts **full-scan-equivalent entries** even in indexed modes. It cannot supply the number of matched cached subjects priced by the calibrator. `WildcardUpdates` counts subscription operations, and queue-weight work can affect candidate counts without adding a wildcard update.

The fixed-mode comparison runs Off, OnScan, OnDense, and OnTrie with a repeated 512-subject pool and matching wildcard churn. It measures whole-server CPU under contention, which the calibrator does not model. The controller stays two-mode. A four-mode rule would need an appropriate matched-subject signal, switching and warm-up costs, and an OnScan probe or another independent reuse signal when Off emits no cache hits.

## Reproduction

Run from the repository root with Python 3 and Go 1.26.9. The benchmark driver pins upstream stock at `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, Part A at `2fa41fbd37b39ceebc34c7492779cdc9241a2007`, and Part C's harness at `0d603e6aa7860b2105ad35ba2d2b9989c0699d38`. The integrated binary is built from the Part B checkout.

```sh
out="$(mktemp -d)/part-b-results"
GOTOOLCHAIN=go1.26.9 python3 eval/part-b/run.py "$out"
python3 eval/part-b/summarize.py "$out/runs.jsonl"
GOTOOLCHAIN=go1.26.9 go test -race ./server -run '^(TestMatchCacheController|TestCacheModeSwitch|TestCachePendingSweep|TestCacheConcurrent|TestCacheServerSubscriptionChanges|TestSublistRaceOn)' -count=1 -v
GOTOOLCHAIN=go1.26.9 go test ./server -run '^TestCacheCalibrate$' -count=1 -v
```

The driver prints and saves the exact harness invocations. It rotates modes for three serial repetitions, offers 800,000 publishes/s across four connections, runs one subscriber and a delivery probe at 10 iterations/s, and logs applied churn. The 5-, 15-, and 8-second phase schedules measure 30, 60, and 32 seconds after a five-second warm-up. Stock lacks the dedicated lookup and hit counters, which are recorded as unavailable for it.

On Go 1.26.9, all 18 focused top-level race tests passed, along with the Part A calibration test.
