# Mac account observation cost

This experiment measures the cost of observing the previously tested static split. It uses the same 50:50 workload and keeps the production controller out of the experiment. Account A publishes from a 768-subject reusable pool. Account B publishes from a 512-subject pool with 50% one-time subjects. Each offers 400,000 publishes/s through four connections, with one delivery per foreground publish. The server runs with GOMAXPROCS=4, a three-second warm-up, and an eight-second measurement window.

- **A** fixes both accounts Off with `no_sublist_cache: true`.
- **B** starts both accounts with Combined and sets B Off before client traffic. Combined enables admission, Trie, selective invalidation, and LOCKFREE. OPTSTORE stays disabled.
- **C** adds one snapshot read per second in the Combined account and Part A's existing shadow cache only in the Off account. It uses the same startup modes and mechanisms as B and never switches. The observer buffers samples and flushes after measurement when the harness shuts down the server.

The runner first smoke-tests A, B, and C, then runs ten fresh interleaved blocks with matching workload seeds. Through the experiment build hook, each run verifies the actual account modes and, for C, an advancing shadow lookup count. The pinned harness checks each account's ingress and deliveries separately. Timed trials disable the correctness probe. A separate replay enables it in account A, and the harness checks structural delivery totals for both accounts. The diagnostic replays keep traffic unchanged and reverse the fixed modes so each workload is observed both in Combined and Off. Diagnostic-only Off snapshots are outside the timed comparison.

## Reproduce

Run on macOS from the repository root with Python 3, the Xcode command-line tools, and Go 1.26.9. The runner exports server `b2e189232f5bd6d5a38d3666c688b3484aa42333` (includes Part A `4a7a77c6d5e2e971b0300bfcd211557451beb2fd`) and Part C harness `be931f0533e60b220f1bd0617b8c3e1e272c9137`. Fetch the branch containing that harness if the commit is absent. It uses a temporary exported server with an added startup hook and a temporary harness with a Darwin CPU sampler. All timing modes share one server binary. No production source is edited.

```sh
out="$(mktemp -d)/observation"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/run.py "$out"
python3 -B eval/part-b/observation/summarize.py "$out/runs.jsonl"
```

The runner records each exact invocation in `commands.sh` with raw logs and JSON in the output directory. It reads user and system time from `proc_pid_rusage`, converts the ticks using the Mach timebase, and saves CPU per inbound publish in compact `runs.jsonl` alongside `provenance.json`. The summary resamples the ten within-block differences 10,000 times for a paired percentile interval around the median. Diagnostic intervals must preserve mode version and contain at least 100 shared lookups. The shadow reuse estimate additionally requires a nonempty shadow sample, and lock-held time is already scaled by Part A.

The recorded smoke initially exposed a unit mismatch. The raw harness divided ticks by one billion without applying the hardware timebase. The packaged results apply this Mac's measured factor of 125/3 to the original tick deltas, and the reproducer applies the conversion directly. The converted sampler agreed with an independent `getrusage` check within 0.01%. All three smoke configurations passed their mode and delivery checks. C collected eight timed observations and its Off account accumulated 448,298 shadow lookups. The measured +22 ns/publish covers shadow sampling plus the periodic observer hook. Part A's always-on write-lock instrumentation was present in both B and C.

<!-- results:start -->
## Findings

| Configuration | Median server CPU (ns per inbound publish) |
|---|---:|
| A | 2,787.3 |
| B | 2,766.7 |
| C | 2,784.8 |

| Paired difference | Median (ns/publish) | 95% paired bootstrap interval |
|---|---:|---:|
| Observation cost, C − B | +22.0 | [+13.5, +35.5] |
| Advantage remaining over Off, A − C | +4.9 | [-7.2, +18.5] |

| Workload | Combined lock-held fraction, median (range), n | Off shadow reuse, median (range), n |
|---|---:|---:|
| reuse | 0.00% (0.00%–0.00%), n=7 | 100.00% (100.00%–100.00%), n=7 |
| one-time | 0.60% (0.54%–1.63%), n=7 | 12.15% (11.18%–12.50%), n=7 |

Across timed runs, account A achieved 399,908–399,983 publishes/s and account B achieved 399,908–399,985 publishes/s. Delivered rates were 399,910–399,983 for A and 399,907–399,983 for B. The separate replay completed 220 probes with zero errors in the probed account.

Both diagnostic signals separated these workloads in the sampled windows. A zero lock-held estimate means the sampler recorded no held time in those intervals. The interval for the remaining gain over Off includes zero, so the experiment does not establish that observation pays for itself. Stop here.

[Compact per-run data](results.jsonl) · [Provenance](provenance.json)
<!-- results:end -->

## Reproduce the earlier static-split and regression tests

The earlier static-split experiment used the same pinned server and harness revisions, but used the unmodified harness's macOS `ps` CPU reader. Its temporary startup override and 72 compact rows are included separately. The full command runs 40 performance screens, two correctness replays, and 30 fresh confirmation runs in the original order. Use `--smoke` for a single probe-enabled split preflight.

```sh
static_out="$(mktemp -d)/static-split"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/static_split.py "$static_out"
python3 -B eval/part-b/observation/summarize.py "$static_out/runs.jsonl"
python3 -B eval/part-b/observation/summarize.py eval/part-b/observation/static-results.jsonl
```

In confirmation, the static split saved a median 1.15% CPU against global Off and 1.31% against global Combined. The paired savings favored the split in 9 of 10 and 10 of 10 blocks, respectively. The two correctness replays recorded 280 probes with zero errors. [Static-split data](static-results.jsonl)

On merge `b2e18923`, the following focused race suite passed 20 top-level tests. It covers the controller, sampled lock times, shadow counters, optimistic stores, mode switches, concurrent switching, and live delivery. The earlier attribution, calibration, and associated regression commands are recorded in the [Part B findings](../../../docs/part-b-findings.md).

```sh
GOTOOLCHAIN=go1.26.9 go test -race ./server \
  -run '^(TestMatchCacheController|TestCacheWriteLockTimes|TestCacheShadow|TestCacheOptimisticStore|TestCacheModeSwitch|TestCachePendingSweep|TestCacheConcurrentSwitches|TestCacheServerSubsz|TestCacheServerSubscriptionChanges|TestSublistRaceOn)' \
  -count=1 -v
```

## Reproduce the later four-arm and duty-cycle tests

These two studies used merge `cb1a996cc5238b3a00aa13287e4b4e569ea8476a`, which includes Part A `df9044811529b4f5987ca37062bb095d5d2cfe44`, and the same pinned harness. The runner's experiment-only hook checks modes and mechanism flags. The four-arm run uses ten 8-second paired blocks and two separate correctness replays. The duty run uses five 65-second paired blocks and one separate correctness replay.

```sh
four="$(mktemp -d)/four-arm"
duty="$(mktemp -d)/duty"
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/run.py "$four" --four-arm
GOTOOLCHAIN=go1.26.9 python3 -B eval/part-b/observation/run.py "$duty" --duty --repeats 5
python3 -B eval/part-b/observation/summarize.py "$four/runs.jsonl"
python3 -B eval/part-b/observation/summarize.py "$duty/runs.jsonl"
```

Read the [latest findings](../../../docs/part-b-findings.md) and regenerate the published tables from `four-arm-results.jsonl` and `duty-results.jsonl` with the same summary command. The pinned merged revision passed the focused race command above with 21 top-level tests. The full cache selection passed all 96 tests:

```sh
GOTOOLCHAIN=go1.26.9 go test ./server -run '^Test(Cache|Sublist|MatchCacheController)' -count=1 -v
```
