# Part C: end-to-end evaluation, status

Status as of 2026-11-22, branch `part-c-results` (on `part-a-mechanisms` at `fd39439c`). The harness now includes the review fixes: 10 repetitions with confidence intervals, rotated configuration order, `parta-off` as the baseline, a probe-off control, Part A's new `/subsz` counters, calibration costs, per-operation CPU and memory, and pprof profiles. Part B's policy runs in every plan. **The full rerun has not started yet**, so the results in [part-c-results.md](part-c-results.md) are still the 2026-11-15 ones: six of eight plans, 3 repetitions, on Part A at `17eb5302`. The remaining work is in [part-c-todo.md](part-c-todo.md). How to run everything is in [eval/README.md](../eval/README.md).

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

## Findings so far

The findings below are from the 2026-11-15 runs, measured against stock on older Part A code, and will be replaced by the rerun. A smoke run on 2026-11-22 (2 repetitions, 2 s) reproduced the headline end to end: lockfree 40.5M vs stock 8.5M msgs/s without subscribers on all cores. The current findings are in [part-c-results.md](part-c-results.md). In short:

- **LOCKFREE** gives 3.4 to 3.8x publishing without subscribers and 1.3x with subscribers under churn, but nothing on request-reply (0.97 to 1.02x), JetStream or MQTT. It needs at least 2 server cores.
- **Admission control works:** with LOCKFREE it gives 2.66x at 10% one-time subjects, where LOCKFREE alone gives 1.15x. Above 30% one-time subjects LOCKFREE alone is slower than stock.
- **No shared cache (`nocache`) beats stock by 20 to 39%** on request-reply and JetStream, and wins outright above 70% one-time subjects. A policy has to beat it.
- **The index (trie + selective invalidation) is slightly slower than stock** at the churn rates measured so far. The `churn` plan, not yet run, sweeps higher.
- **Correctness:** 0 violations in all runs.

The sections below are the earlier preliminary numbers, kept for the record.

### LOCKFREE (first run, 5 repetitions, server at 4 cores)

`results/part-c/2026-11-15_AppleM5-10c_lockfree.md`:

| Workload | lockfree vs stock | nocache vs stock |
| --- | --- | --- |
| Request-reply | 1.03x | 1.28x |
| + 1k wildcard changes/s | 1.04x | 1.30x |
| + 10k wildcard changes/s | 1.11x | 1.46x |
| + 10k literal changes/s | 1.06x | 1.19x |
| + 500 client disconnects/s | 1.02x | 1.31x |
| Old request style (one subscription per request) | 1.19x | 0.98x |

- **LOCKFREE barely helps request-reply.** Each reply goes to a unique inbox, so most lookups miss, and the lock-free path speeds up hits only.
- **With no shared cache at all, request-reply runs 19 to 46% faster than stock**, with lower p99. On this workload the stock cache costs more than it saves. That is the problem admission control is meant to fix, so `admit` is the configuration to watch in the full run.
- **Caveat:** request-reply runs were limited by the client (harness 4.5 to 5.3 cores, server 2.1 to 3.0 of its 4), so these ratios are lower bounds.
- The publish rows of that file understate LOCKFREE, because of a harness bug fixed afterwards. See the next section.

### After the harness fixes (single 4-second checks)

| Check | Result |
| --- | --- |
| No subscribers: stock vs LOCKFREE | 8.7M vs **41.0M msgs/s** (4.7x). Part A reported 40.9M, so the headline holds end to end |
| No subscribers, 10k literal churn/s: stock vs LOCKFREE | 8.7M vs 25.2M (2.9x). Churn now reaches its target |
| Stock request-reply at 1, 2, 4 server cores | 346k, 303k, 258k req/s: faster with *fewer* cores, and only server-bound at 1 core |
| JetStream (memory / file), stock | 106k / 78k acknowledged publishes/s |
| MQTT QoS 0 / QoS 1, stock | 2.76M msgs/s / 92k acknowledged publishes/s |
| MQTT, 200 sessions/s | cache hit rate drops from 1.0 to 0.93 (disconnects clear the cache) |

### Correctness

- **0 violations** (stale results or lost messages) in every run so far, across stock and Part A configurations, including all mechanisms on.
- `eval/probe_check.sh` against deliberately broken servers, 1,802 probe iterations each:
  - wildcard subscribe skips the cache update: 1,159 missed deliveries
  - wildcard unsubscribe skips it (with the safeguard below disabled): 1,154 stale deliveries
  - stock: 0
- **Finding:** stock never delivers to a removed subscription, even from a stale cache entry. `deliverMsg` skips subscriptions marked closed, and removal marks them closed. So the only real correctness risk is a cached result that **misses a new subscription**. Invalidating on removal, which is what selective invalidation does, is a performance question, not a correctness one.

## Harness problems found and fixed

These are recorded so earlier numbers are read correctly.

1. **Publishers updated one shared counter per message**, which capped the client. LOCKFREE without subscribers measured 14M instead of 41M. Now counted in batches.
2. **Churn connections waited a round trip every 64 changes**, so under load literal churn reached only 3.5k to 6k of the requested 10k/s. Fixed; the rate the server applied is now recorded as `sub_changes_per_s`.
3. **A leftover server from a crashed run was silently measured** instead of the configured one. This affected one batch of test runs only, not any committed results. The harness now refuses to start if its ports are taken and always stops its server.
4. **The first repetition after an idle period ran 5 to 60% faster** on this Mac; repetitions 2 to 5 agreed within about 3%. A discarded 60-second burn-in now precedes every plan.
5. **An interrupted run logged false stale deliveries.** When the controlling session ended, the harness got SIGHUP and the probe reported 5 stale iterations while the server shut down. No result line is written for such a run, and reruns gave 0. The probe now stops judging once the harness is interrupted. Run long plans under `nohup`.
6. **"Client-bound" was wrong for some runs.** With one-time subjects, stock used 1.8 of 4 server cores and the harness 0.6, so neither side was saturated (likely lock contention). Runs are now labelled `server`, `client` (harness at least 3 cores) or `neither`; the summarizer recomputes the label for older results.
7. **`matrix.sh` overwrote a same-day result of the same plan.** It now appends the time to the filename instead.

## Open issues for Part A (Ashutosh)

1. **Not merged into `main`.** The README requires a PR reviewed by a teammate. The interface contract is also only on `Part-A/B-Interface`, not on `main`.
2. ~~**The index cannot be switched while the server runs.**~~ Done in `f689d845`: `applyMatchCacheMode` switches between `Off`, `OnScan`, `OnDense` and `OnTrie` at runtime.
3. ~~**Part A's binary with every switch off is not equivalent to stock.**~~ Explained in `docs/part-a.md` (Baseline): Part A's larger `Sublist` struct changes cache-line placement, and padding stock's struct closes about three quarters of the gap. Part C now compares mechanisms against `parta-off` and shows stock alongside. The earlier gaps were 1.14 to 1.20x publishing without subscribers, 0.93x on request-reply with client churn, 0.94x on JetStream and 0.75x without subscribers on 2 cores.
4. ~~**Hit rates in `/subsz` are over-counted.**~~ Explained in `docs/part-a.md`: stock's `cache_hit_rate` counts interest-check hits too, so it can exceed one, in stock as well. The harness now uses `num_hits / num_lookups`. Still to check in the rerun: LOCKFREE read exactly 0.240 on every request-reply workload under the old formula.
5. ~~**Request:** expose the policy counters in `/subsz`.~~ Done in `9b6d462f`; the harness records them.
6. Checked here: Part A's code passes `go test ./server/ -race -run 'TestSublist|TestCache'`. With admission on, three upstream tests fail on cache statistics, as their doc says; the team should agree whether that is acceptable.

## Dependencies on Part B (Krteyu)

- The policy landed on `part-b-policy` (`cd7e57ce`, 2026-11-22), switched on with `NATS_SLC_POLICY=1`. It lacks the last 2 Part A commits, so `eval/build.sh` merges `origin/part-a-mechanisms` into it in a temporary worktree; the merge is clean.
- Every plan runs it as configuration `policy`; the `phase` plan shows its reaction over time.
- The yardstick for the policy is the best fixed configuration per workload, which the `full` and sweep plans produce. The calibration records and per-run counters let Part B check its cost model against measured CPU per operation.

## Left to do in Part C

See [part-c-todo.md](part-c-todo.md). In short: the full rerun of all nine plans at 10 repetitions (`DRYRUN=1 eval/run_all.sh` estimates about 20 hours at 5 s windows), then the write-up from its results and a pull request to `main`.

## Machine and conventions

- Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6. Go 1.26.9, pinned with `GOTOOLCHAIN` to match Part A.
- Server `GOMAXPROCS=4` by default. The server and the harness share the machine without CPU pinning (macOS has none), so check the `bound` column of each table.
