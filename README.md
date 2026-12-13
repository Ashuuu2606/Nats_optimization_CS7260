# Workload-Aware Maintenance of the NATS Subject-Match Cache

CS 7260 (Network Algorithmics), Georgia Tech, Fall 2026
Ashutosh Bharadwaj, Krteyu Pillai, Manit Kapoor

This repository is a copy of the [NATS server](https://github.com/nats-io/nats-server) at upstream commit `64dda80` (October 9, 2026), with our changes to how it caches subscription matches. The original NATS README is kept as [README-NATS.md](README-NATS.md). Our final presentation is [presentation/final_deck.pdf](presentation/final_deck.pdf).

## Summary

NATS is an open-source message broker. Every message carries a subject such as `orders.eu.created`, and clients subscribe with patterns in which `*` matches one token and `>` matches the rest. For each message the server must find every subscription that matches, so it caches recent match results in a shared cache of 1,024 subjects per account.

We found that this cache often hurts. On a dedicated Intel Xeon server, stock NATS with its cache was slower than with the cache off in **42 of 71 workloads**, and request/reply ran at as little as **0.34x** of its speed without the cache.

We made two changes:

1. **Five mechanisms** that remove the cache's main costs. Together they make the cache **1.92x faster than stock NATS** in the median over the 71 workloads, and up to 4.9x.
2. **An adaptive policy** that turns each account's cache off when it does not pay. With thresholds calibrated once per machine, it is **faster than stock NATS in all 25 throughput workloads** we tested at 4 and 8 server cores, by up to 4.9x, and stays within 12% of the better of "cache always on" and "cache always off" in every one.

## Why the stock cache hurts

![Stock NATS with its cache against the cache off](docs/img/stock_cache_effect.png)

*Stock NATS with its cache, relative to the same server with the cache off (Intel Xeon, 10 runs each). Blue bars are workloads where the cache makes the server slower.*

We traced the losses to four costs:

| Cost in stock NATS | Why it hurts |
| --- | --- |
| Every cache hit takes a shared read-write lock | On 8 cores a hit costs 111.5 ns against 8.6 ns on one core, because the lock's memory moves between cores |
| Subjects used once are stored anyway | Request/reply inboxes and JetStream acknowledgements fill the cache and push out useful entries |
| Subscription changes are expensive | A wildcard change scans the whole cache, any change empties every client's private cache, and a disconnect clears the shared cache |
| A stored miss holds the write lock for the whole match | Other lookups wait behind it |

## What we built

### Five mechanisms

| Mechanism | What it does | Measured effect |
| --- | --- | --- |
| Lock-free reads | A copy of the cache that lookups read with no lock | Hits 48x faster than stock at 8 cores (2.3 ns against 111.5 ns) |
| Admission | Store a subject only on its second miss (a TinyLFU doorkeeper) | Request/reply back from 475k to 633k requests/s, slightly above no cache |
| Trie index | An index of cached subjects, so a wildcard change touches only the entries it matches | A wildcard change 3.4x faster |
| Selective invalidation | On a disconnect, remove only the leaving client's entries | A disconnect followed by 256 lookups 10.9x faster |
| Optimistic store | Match a miss under the read lock, take the write lock only to insert | 29% faster under wildcard churn |

![Our mechanisms against stock](docs/img/mechanisms_vs_stock.png)

*All five mechanisms against stock NATS and stock with the cache off (Intel Xeon). Over all 71 workloads: 1.92x stock in the median, faster in 62, within 2% in 5, slower in 4 (all with 16,384 subjects, more than any 1,024-entry cache holds).*

An ablation shows that lock-free reads and admission carry most of the gain.

### Adaptive policy

Even a cheap cache costs something when it does not hit. A per-account controller checks the cache's hit rate every second and switches between using the cache and bypassing it:

```mermaid
stateDiagram-v2
    direction LR
    On: Cache on
    Off: Cache off
    Trial: Trial (cache on, up to 6 s)
    On --> Off: hit rate below the off threshold for 2 s
    Off --> Trial: 5 s later, unless the shadow cache vetoes
    Trial --> On: keep threshold met 2 s in a row
    Trial --> Off: otherwise, or aborted early
```

The controller's original rule turned the cache off only below 5% hits. We added three things:

- **A shadow cache.** While the cache is off, a 1-in-8 sample of subjects estimates the hit rate the real cache would have (as in SHARDS). It cancels trials that would fail.
- **Early abort.** A trial ends as soon as a busy second shows a low hit rate.
- **Calibrated thresholds.** Measuring the cache on and off over 17 workloads showed that it pays only at high hit rates: above about 85% on an Apple M4 laptop and about 92% on the Xeon. We set the thresholds from one calibration run per machine.

![Cache on against cache off by hit rate](docs/img/calibration.png)

## Results

All results below are from Intel Xeon Gold 6226 nodes on Georgia Tech's PACE cluster, with the server and the load generator pinned to separate cores on different sockets, and 10 paired blocks per point.

![Throughput relative to stock, 25 workloads](docs/img/xeon_throughput.png)

| Result | Value |
| --- | --- |
| Throughput against stock, 25 workloads, 4 and 8 cores | Faster in all 25, every block. 1.01x to 4.9x |
| Workloads where the original policy lost to stock | 0.72x to 0.89x before, 1.57x to 2.10x with calibrated thresholds |
| Against the better of cache on and cache off | Median 93% (4 cores) and 96% (8 cores). Worst case 88% and 92%. Each fixed choice alone falls to 0.14x to 0.32x somewhere |
| CPU per message at a fixed load, against stock | 14.8% less (10 of 10 blocks). Most of this comes from the mechanisms. The policy adds 1.2% over the original policy |
| Correctness | No missed or stale deliveries in any run |

At a fixed load, the shadow cache and early abort cut the time the cache spends on during one-time traffic from 15 to 21 s per 45 s to 4 s:

![When each policy has the cache on](docs/img/fixed_load_timeline.png)

**Limits.** The thresholds must be measured on each machine, and hit rate gets 23 of 25 workloads right. In the other two (a uniform pool of 1,152 subjects, and request/reply with subscription churn) the cache pays below the threshold. Neither the hit rate nor the stores per lookup separates those cases. We also found two bugs in stock NATS's cache while testing: `NumInterest` returns different counts for cached and uncached subjects (still present upstream), and a weighted queue subscription bug that upstream has since fixed.

## Using it

Requires Go 1.26.9 (the repository pins it and Go downloads it automatically).

```bash
go build ./...
go test ./server/ -race -count=1 -run 'TestSublist|TestCache|TestMatchCache|TestReuseThreshold'
```

Every change is off by default and turned on with an environment variable, so one binary runs stock NATS and every configuration we compared. Our final configuration on the Xeon:

```bash
NATS_SLC_ADMIT=1 NATS_SLC_LOCKFREE=1 NATS_SLC_OPTSTORE=1 NATS_SLC_SELRB=1 \
NATS_SLC_POLICY=1 NATS_SLC_POLICY_SHADOW=1 NATS_SLC_POLICY_ABORT=1 \
NATS_SLC_POLICY_OFF_BELOW=0.92 NATS_SLC_POLICY_KEEP_ABOVE=0.98 \
./nats-server
```

On another machine, measure the two thresholds first with `python3 eval/pace/shadow/sweep.py <out> calibrate` and `calibrate-report`. All switches are listed in [docs/part-a.md](docs/part-a.md) and [docs/PACE_SHADOW_HANDOFF.md](docs/PACE_SHADOW_HANDOFF.md).

Correctness is checked by a differential test (200,000 random operations against an uncached reference), concurrency tests under the race detector, tests under 12 switch configurations, and a live probe that checked every benchmark run for missed or stale deliveries.

## Repository layout

| Path | Contents |
| --- | --- |
| `server/sublist.go`, `server/sublist_cache*.go` | The five mechanisms, the cache's counters and its runtime modes |
| `server/match_cache_*.go` | The adaptive policy, shadow veto, early abort and calibrated thresholds |
| `docs/part-a.md` | Design and measurements of the mechanisms |
| `docs/part-b-findings.md` | Design and measurements of the policy |
| `docs/part-c.md`, `docs/part-c-results.md` | The evaluation harness and the first PACE results |
| `docs/PACE_SHADOW_HANDOFF.md` | Runbook for the final Xeon experiments |
| `doc/NATS_AB_INTERFACE.md` | Interface between the mechanisms and the policy |
| `eval/harness/` | The load generator used in every experiment |
| `eval/pace/` | Xeon (PACE) launchers. The final runner is `eval/pace/shadow/` |
| `eval/mac/`, `eval/part-b/`, `eval/stockb/` | Laptop experiments: full system, policy changes and the fixed-load test |
| `results/` | Raw results with their commands. The final Xeon runs are `results/shadow-w3-*-2026-12-08/` and `results/shadow-tput8-2026-12-08/` |
| `presentation/` | Final slides, figures and the data behind them |
| `feasibility/` | Our proposal and the October feasibility prototype (as a patch on `64dda80`) |

## Reproducing the results

- **Final Xeon results** (throughput sweep, fixed-load test, calibration): follow [docs/PACE_SHADOW_HANDOFF.md](docs/PACE_SHADOW_HANDOFF.md), which uses `eval/pace/shadow/run.py` and `sweep.py` on an exclusive node.
- **Mechanisms over 71 workloads:** [results/pace-2026-11-27-followup/README.md](results/pace-2026-11-27-followup/README.md).
- **Microbenchmarks and ablation:** commands and raw data are in `results/part-a/`, described in [docs/part-a.md](docs/part-a.md).

## Team

| Member | Work |
| --- | --- |
| Ashutosh Bharadwaj | The five mechanisms, the policy's early abort, calibrated thresholds and continuous shadow, and the laptop experiments |
| Krteyu Pillai | The adaptive controller, the shadow veto and the pinned runner for the final Xeon tests |
| Manit Kapoor | The evaluation harness and all experiments on the PACE cluster |

The development branches are kept for history. All of them are merged into `main`.

## License

Apache License 2.0, as for upstream NATS. See [LICENSE](LICENSE).
