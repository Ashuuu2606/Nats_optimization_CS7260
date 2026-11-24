# Part C: end-to-end evaluation, status

Status as of **2026-11-23**, branch `part-c-results`. All nine PACE matrix plans completed with 10 repetitions, together with Krteyu's Part B attribution run and the separate-process server churn benchmark. The audit passes: **7,240 matrix trials, 57 Part B trials, 180 benchmark results**, with zero reported correctness/error counters. The [PACE results review](part-c-results.md) records the hardware, source versions, intervals, probe effects, unmet churn targets and policy limits. The [remaining work](part-c-todo.md) is targeted follow-up and review. Running and replicating the jobs is documented in [eval/pace/README.md](../eval/pace/README.md).

## What Part C must deliver

From the README: "Workloads (request-reply, JetStream, MQTT, churn sweeps) and measurement scripts", with results in `results/` stating the date, machine and exact command. The baselines are stock and `no_sublist_cache`. The correctness rule is that no message may be delivered using a stale match result.

The Part A teammate also asked us to test `NATS_SLC_LOCKFREE=1` against stock on request-reply and churn workloads. Their 14M to 41M msgs/s figure was publishing with no subscribers.

## Done

| Requirement | Where |
| --- | --- |
| Request-reply, publish/subscribe, JetStream and MQTT workloads | `eval/harness/` (`workload.go`, `jetstream.go`, `mqtt.go`) |
| Churn: wildcard, literal, client disconnects, MQTT sessions | `-wchurn`, `-lchurn`, `-cchurn`, `-mqttchurn` |
| Measurement: throughput, latency percentiles, server and client CPU, applied churn, cache statistics, bottleneck | `eval/harness/main.go`, one JSON line per run |
| Cost per operation: server CPU, allocations, GC, RSS and heap; pprof profiles in a separate pass | `eval/harness/main.go`, `-pprof`; `<stem>_pprof/` |
| Part A's cache counters (lookups, hits, stores, wildcard updates and matches, candidates, evictions); hit rate as hits / lookups | `/subsz`, recorded per run |
| `calibrateMatchCache` costs per configuration, for checking Part B's cost model | `<stem>_calibration.jsonl` |
| Each mechanism on and off, combinations, against stock, `parta-off` (the baseline) and `nocache` | 11 configurations in `eval/matrix.sh`, plus `parta-off` in every plan |
| 10 repetitions, rotated configuration order, 95% confidence intervals of medians and ratios | `eval/matrix.sh`, `eval/harness/summarize.go` |
| Probe-off control for the probe's cost; Part A's 41M msgs/s headline recorded as data | `stock-noprobe` in every plan; `headline` plan |
| Sweeps: churn rate, server cores, fraction of one-time subjects; a replica of Part A's server table | `churn`, `cores`, `onetime`, `partA` plans |
| Correctness check in every run, proven able to fail | probe in `eval/harness/probe.go`; `eval/probe_check.sh` |
| Part B's policy | `eval/build.sh` builds it from `part-b-policy` merged with the latest Part A; configuration `policy` in every plan |
| Results with date, machine, commits and exact command | `results/part-c/<date>_<machine>_<plan>.{jsonl,md,csv}` |
| Plots | `eval/plot.sh`: sweep lines with confidence bands, phase time series, heatmaps relative to stock and to `parta-off` |
| One command for everything | `eval/run_all.sh` |

Stock means a binary built from `main` (upstream `64dda80`), not Part A's binary with its switches off. That build is a separate configuration, `parta-off`, and it is the baseline for mechanisms: Part A's larger `Sublist` struct changes throughput by itself (`docs/part-a.md`, Baseline).

## Findings from the completed PACE run

- LOCKFREE gives **2.58x [2.53, 2.69]** publishing without subscribers on eight server cores; CPU cost falls from 723 to 286 ns/message.
- Admission plus LOCKFREE gives **3.41x [3.39, 3.43]** at 10% one-time subjects. LOCKFREE alone loses from 30%; bypass wins throughput by 50%, while using more CPU per message.
- At an achieved 1k wildcard subscribe/unsubscribe pairs/s, all mechanisms give **2.19x [2.19, 2.20]** request/reply throughput with lower p99 and CPU cost.
- Quiet request/reply is strongly affected by the probe: stock is 153k req/s with it and 284k without. Probe-enabled ratios cannot establish the same gains for a quiet account.
- High churn targets plateau at about 4k to 8k issued pairs/s, depending on the workload. Report actual rates; these are not measurements at 20k pairs/s.
- The live Part B controller at the measured revision chooses Off/OnScan using hit rate. It misses several profitable bypass opportunities and does not implement calibrated selection among all modes.
- The benchmark and matrix disagree for one subscriber at a high churn target; complete cell-by-cell replication has not been established.

See [the full results and qualifications](part-c-results.md). The [older laptop write-up](part-c-results-2026-11-15.md) is historical and uses different source revisions and baselines.

## Harness problems found and fixed

These are recorded so earlier numbers are read correctly.

1. **Publishers updated one shared counter per message**, which capped the client. LOCKFREE without subscribers measured 14M instead of 41M. Now counted in batches.
2. **Churn connections waited a round trip every 64 changes**, so under load literal churn reached only 3.5k to 6k of the requested 10k/s. The rate the server applied is now recorded as `sub_changes_per_s`. The PACE run still misses high requested rates; see the results review before claiming that limit is resolved.
3. **A leftover server from a crashed run was silently measured** instead of the configured one. This affected one batch of test runs only, not any committed results. The harness now refuses to start if its ports are taken and always stops its server.
4. **The first repetition after an idle period ran 5 to 60% faster** on this Mac; repetitions 2 to 5 agreed within about 3%. A discarded 60-second burn-in now precedes every plan.
5. **An interrupted run logged false stale deliveries.** When the controlling session ended, the harness got SIGHUP and the probe reported 5 stale iterations while the server shut down. No result line is written for such a run, and reruns gave 0. The probe now stops judging once the harness is interrupted. Run long plans under `nohup`.
6. **"Client-bound" was wrong for some runs.** With one-time subjects, stock used 1.8 of 4 server cores and the harness 0.6, so neither side was saturated (likely lock contention). Runs are now labelled `server`, `client` (90% of the pinned harness cores; 3 cores when unpinned) or `neither`; the summarizer recomputes the label for older results. `neither` does not rule out a serial bottleneck.
7. **`matrix.sh` overwrote a same-day result of the same plan.** It now appends the time to the filename instead.

## Open issues for Part A (Ashutosh)

1. **Not merged into `main`.** The README requires a PR reviewed by a teammate. The interface contract is also only on `Part-A/B-Interface`, not on `main`.
2. ~~**The index cannot be switched while the server runs.**~~ Done in `f689d845`: `applyMatchCacheMode` switches between `Off`, `OnScan`, `OnDense` and `OnTrie` at runtime.
3. ~~**Part A's binary with every switch off is not equivalent to stock.**~~ Explained in `docs/part-a.md` (Baseline): Part A's larger `Sublist` struct changes cache-line placement, and padding stock's struct closes about three quarters of the gap. Part C now compares mechanisms against `parta-off` and shows stock alongside. The earlier gaps were 1.14 to 1.20x publishing without subscribers, 0.93x on request-reply with client churn, 0.94x on JetStream and 0.75x without subscribers on 2 cores.
4. ~~**Hit rates in `/subsz` are over-counted.**~~ Explained in `docs/part-a.md`: stock's `cache_hit_rate` counts interest-check hits too, so it can exceed one, in stock as well. The harness now uses `num_hits / num_lookups`. PACE LOCKFREE request/reply rows remain near 0.241 under the corrected counters; a similar value alone does not establish a counter bug.
5. ~~**Request:** expose the policy counters in `/subsz`.~~ Done in `9b6d462f`; the harness records them.
6. Checked here: Part A's code passes `go test ./server/ -race -run 'TestSublist|TestCache'`. With admission on, three upstream tests fail on cache statistics, as their doc says; the team should agree whether that is acceptable.

## Part B and remaining work

The matrix used policy `54bdba47` merged with Part A `fd39439c`. Krteyu's separate attribution runner used unmerged integrated `54bdba47` and the older `9b874273` harness, so its CPU measurements have whole-second Linux `ps` resolution. Results near 800k messages/s hit the offered-load cap. The live controller is hit-rate based; cost-model validation remains separate.

[part-c-todo.md](part-c-todo.md) lists targeted probe-off comparisons, achieved high-churn validation, the benchmark discrepancy, raw profile review, model validation and the teammate-reviewed PR. A blanket rerun of all jobs is unnecessary for the qualified findings already reported.

## PACE machine and conventions

Intel Xeon Gold 6226 @ 2.70 GHz, two sockets x 12 physical cores, one hardware thread per core, 187 GiB, RHEL 9.8, Go 1.26.9. Exclusive nodes; server CPUs 0-7 and harness CPUs 12-19 on separate NUMA nodes. Server defaults to four cores; headline and Part A replication use eight. Machine records and per-run actual CPU masks are included with the matrix results.
