# Part C: end-to-end evaluation

This directory holds the Part C workloads and measurement scripts. They measure the Part A cache mechanisms and the Part B policy through a real `nats-server` process with real client connections. Part A's numbers in `docs/part-a.md` come mostly from microbenchmarks of the sublist alone.

## Quick start

```sh
eval/build.sh            # builds eval/bin/: stock, parta and policy servers, server.test, harness
eval/probe_check.sh      # shows the correctness probe catches stale results (about 1 min)
eval/matrix.sh smoke     # 4 short runs, about 30 s
DRYRUN=1 eval/run_all.sh # runs and estimated time per plan
nohup eval/run_all.sh > results/part-c/run_all.log 2>&1 &
                         # everything: build, probe check, every plan, plots;
                         # nohup so a closed terminal does not stop it
```

To run on a PACE node with the server and harness pinned to separate cores, see [pace/README.md](pace/README.md). With `SERVER_CPUS` and `CLIENT_CPUS` set (Linux), `eval/matrix.sh` pins every run that way.

`eval/build.sh` builds `nats-server-policy` from `origin/part-b-policy` with `origin/part-a-mechanisms` merged in (in a temporary worktree, nothing committed), so the policy runs on the same Part A code as `parta`. Set `POLICY_REF=` to skip it, or `POLICY_REF`/`POLICY_MERGE` to other refs.

`eval/matrix.sh <plan>` writes under `results/part-c/<date>_<machine>_<plan>` (`OUTDIR` to write elsewhere, e.g. for tests):

- `.jsonl`: one JSON line per run, with every flag recorded.
- `.md`: header (date, machine, commits, exact command) and median tables with 95% confidence intervals.
- `.csv`: one row per run.
- `_calibration.jsonl`: `calibrateMatchCache`'s costs in ns (hit, store, reject, wildcard base and per match, entering the mode, for each of Off, OnScan, OnDense, OnTrie), measured on this machine for the switches of each Part A configuration before the runs. They come from `server/sublist_cache_calibrate_eval_test.go`, run through `eval/bin/server.test`.
- `_pprof/` and `_pprof.jsonl`: a separate profiling pass after the measured runs, one run per workload and configuration, with the server's CPU profile over the window and heap and allocs profiles at its end (`go tool pprof -top <file>`). Profiling slows the server, so these runs are not in the results.

A plan with a time series also writes `_series.csv`. `eval/plot.sh <file>.jsonl` draws PNGs into `results/part-c/plots/`.

Defaults are `REPS=10 DUR=10s WARMUP=2s PROCS=4 BURNIN=60s` (`eval/run_all.sh`: `REPS=10 DUR=5s`), and any of them can be set in the environment, as can `PPROF=0` and `CALIBRATE=0` to skip those steps. Repetitions are the outer loop, so drift of the machine spreads over all configurations instead of biasing one, and the order of configurations rotates by one each repetition, so none always runs first or after the same neighbour. The burn-in is a discarded first run, because the first minutes after an idle period ran up to 60% faster on macOS.

Ten repetitions give a distribution-free 95% confidence interval of the median (the 2nd and 9th of the ten values; 97.9% coverage). Ratios to stock and to `parta-off` get a 95% bootstrap interval of the ratio of medians. Both need at least 6 repetitions; sweep plots shade the median's interval.

## Plans

Every plan except `smoke` also runs `parta-off` (the baseline), `stock-noprobe` (the probe control) and `policy` (when `eval/bin/nats-server-policy` exists); the table lists the rest.

| Plan | Configurations | Workloads |
| --- | --- | --- |
| `headline` | stock, lockfree, lockfree-noprobe | Part A's headline: publishing without subscribers on all cores (in process: stock 14.1M, lockfree 40.9M msgs/s), and with 10k literal churn/s |
| `lockfree` | stock, lockfree, nocache | Request-reply with and without churn, publishing with and without subscribers |
| `partA` | stock, lockfree | Part A's `server_churn` table: 0, 1 or 8 subscribers, 0, 1k or 10k literal churn/s, all cores |
| `churn` | stock, nocache, lockfree, admit, trie, trie+selrb, all | Sweeps: wildcard churn on request-reply, matching wildcard churn and literal churn with 8 subscribers (0 to 20k/s), client churn (0 to 1k/s) |
| `cores` | stock, nocache, lockfree | Server cores 1, 2, 4, 8 for request-reply, publishing without subscribers, and 8 subscribers with churn |
| `onetime` | stock, nocache, admit, lockfree, admit+lockfree, lfu | Fraction of messages to one-time subjects, 0 to 0.9 |
| `phase` | stock, nocache, trie+selrb, all | Alternating 5 s phases, steady and hostile, with a time series |
| `jsmqtt` | stock, nocache, lockfree, admit, trie+selrb | JetStream and MQTT workloads |
| `full` | all 11 fixed configurations | 15 workloads across every traffic type |

Configurations:

- **stock**: `nats-server-stock`, built from `main`, i.e. upstream `64dda80` with no changes.
- **parta-off**: Part A's binary with every switch off, **the baseline for mechanisms**. Part A enlarges the `Sublist` struct, which changes how its lock and counters fall on cache lines, so throughput differs from stock with no code path changed (`docs/part-a.md`, Baseline). Tables show both `vs stock` and `vs parta-off`; the mechanisms' effect is the latter.
- **stock-noprobe**, **lockfree-noprobe**: the same without the correctness probe (`-probe 0`), a control for the probe's own cost. They report undelivered messages but cannot detect stale results.
- **nocache**: stock with `no_sublist_cache: true`, i.e. no shared cache at all.
- **Part A mechanisms**: Part A's binary with the switches from `docs/part-a.md`. The harness strips any `NATS_SLC_*` variable from your shell, so only the configured switches reach the server.
- **policy**: `nats-server-policy` with `NATS_SLC_POLICY=1`, Part B's adaptive policy, added to every plan when the binary exists (`POLICY=0` to skip). `POLICY_ENV=<switches>` instead runs it as switches of `nats-server-parta`. Its binary contains Part B's code as well, so its layout may differ slightly from `parta-off`.

Sweep labels have the form `<family>@<value>`. The plotter draws one line per configuration against the swept value.

## Workloads

`eval/harness` starts the server as a child process (`-procs` sets `GOMAXPROCS`, and 0 means all cores). It applies load for a warm-up period, then measures over a fixed window. Each workload combines one foreground traffic type with optional background churn.

| Flag | Workload | Cache cost it stresses |
| --- | --- | --- |
| `-traffic reqrep` | `-conns` x `-inflight` requesters calling `nc.Request` on `-services` subjects, served by `-responders` in a queue group. Each reply goes to a unique `_INBOX.<id>.<n>` subject | One-time subjects (admission control) |
| `-oldreq` | Old request style: one inbox subscription per request | Literal subscription churn from real request traffic |
| `-traffic pub` | `-conns` publishers over `-pool` subjects (0 = always new subjects), `-subs` subscriber connections that together receive each message once, `-onetime` fraction to one-time inboxes | Hits (lock-free path), misses, delivery |
| `-traffic js` | Work-queue stream `EVAL` on `js.>` (`-jsstorage memory\|file`). Publishers wait for each PubAck and `-consumers` pull consumers ack every message | One-time subjects both ways: unique `_INBOX` replies and unique `$JS.ACK...` subjects |
| `-traffic mqtt` | `-conns` MQTT 3.1.1 devices publish to `svc/gN/sM`, delivered to `-subs` NATS subscribers. `-mqttqos 1` waits for each PUBACK and records latency | MQTT-to-NATS translation, and JetStream for QoS 1 |
| `-wchurn R` | R wildcard subscribe+unsubscribe pairs/s. They use an unused namespace by default, `-wchurnmatch` to match `svc.gN.*` traffic | Stock scans the whole cache on each change (indexes) |
| `-lchurn R` | R literal subscribe+unsubscribe pairs/s, as in Part A's server benchmark | Generation bumps that discard every client's private cache (lock-free path) |
| `-cchurn R` | R short-lived clients/s, each subscribing an inbox wildcard and a literal before disconnecting | Disconnect clears the whole cache in stock (selective invalidation) |
| `-mqttchurn R` | R MQTT sessions/s that connect, subscribe `cmd/<id>/#` and disconnect | Wildcard insert and batch removal through the MQTT session code |
| `-phase D` | Alternates phase A (no churn, pool subjects) and phase B (churn on, every pub/mqtt subject new), D each, starting with A at the window start | What an adaptive policy must react to |
| `-interval D` | Records a time series sample every D during the window | Policy reaction over time |

The MQTT client is a minimal one in `mqtt.go`, so the server module gains no dependency.

## Correctness

The project rule is that no message may be delivered using a stale match result, so every run includes a probe (`-probe`, 100 iterations/s by default) in a separate namespace. It runs in both phases. Each iteration does the following:

1. Caches an empty result for a subject.
2. Subscribes a literal, `*` or `>` pattern from another client and waits for the server's PONG.
3. Checks that exactly one message arrives before a sentinel ("missed" otherwise).
4. Unsubscribes.
5. Checks that nothing arrives before the sentinel ("stale" otherwise).

The probe's subscriber speaks the raw protocol, because nats.go silently drops messages for removed subscriptions. With subscribers or consumers, every run also checks that each published message was delivered. Tables report all of these as **violations**, which must be 0.

`eval/probe_check.sh` builds deliberately broken servers and shows that the probe catches them. In one run of 1,802 iterations: `noadd` (wildcard subscribes skip the cache update) gave 1,159 missed, `noremove` gave 1,154 stale, and stock gave none.

`noremove` needs a second bug, which matters for the project. Stock marks a removed subscription closed, and `deliverMsg` drops messages for closed subscriptions. A cached result that still lists a removed subscriber therefore never delivers to it; it only costs a wasted delivery attempt. **The real correctness risk is a cached result that misses a new subscription.** Invalidating on removal, which is what selective invalidation does, is about performance, not correctness.

## Metrics

| Field | Source |
| --- | --- |
| `reqs_per_s`, `lat_p50/p90/p99/p999/max_us` | Completed requests (or acknowledged publishes) and round-trip times in the window |
| `in_msgs_per_s`, `out_msgs_per_s`, `slow_consumers` | Server `/varz` deltas |
| `sub_changes_per_s` | Subscription inserts plus removes the server applied (`/subsz`). This is the churn the server really saw, including the probe's 200/s. The client-side `wchurn/lchurn/cchurn_per_s` are what the harness issued |
| `matches_per_s`, `cache_entries_end` | Server `/subsz` deltas |
| `hit_rate`, `hit_rate_src` | `num_hits / num_lookups` from Part A's counters (`lookups`), as `docs/part-a.md` recommends. Stock binaries lack them and report stock's `cache_hit_rate` (`stock`, marked `*` in tables), which divides hits from both `Match` and interest checks by `Match` calls only and can exceed 1.0 on interest-heavy workloads such as JetStream |
| `lookups_per_s`, `stores_per_s`, `wildcard_updates_per_s`, `wildcard_matches_per_s`, `candidates_checked_per_s`, `evictions_per_s` | Part A's cache counters in `/subsz` (summed over accounts), the inputs of Part B's cost model; 0 for stock |
| `server_cpu_ns_per_op`, `server_cpu_ns_per_in_msg` | Server CPU time per operation of the headline throughput (request, acknowledged publish or message in) and per message in |
| `alloc_bytes_per_op`, `mallocs_per_op`, `gcs_per_s`, `server_heap_mib` | Server Go runtime statistics from `/debug/vars` (`memstats`) on the monitoring port |
| `server_rss_mib` | Server resident memory at the end of the window (`/varz` `mem`) |
| `probe_on` | Whether the correctness probe ran |
| `server_cpu_pct`, `harness_cpu_pct` | CPU over the window, where 100 = one core |
| `bound` | `server` if the server used at least 90% of its cores, `client` if the harness used at least 3 cores, else `neither` (usually waiting on a lock, as stock does with one-time subjects). A client-bound run understates server-side differences |
| `series` | With `-interval`: per-interval throughput, sub changes, hit rate and server CPU, with the phase |

## Caveats

- macOS has no CPU affinity, so the server and the harness share the 4 performance and 6 efficiency cores. Keep the machine idle during runs and check the `bound` column.
- Request-reply is mostly client-bound: nats.go request handling costs more on the client than routing costs the server. In stock, request-reply was faster with fewer server cores (346k req/s at 1 core, 258k at 4), and only the 1-core server was the bottleneck. The `cores` plan measures this.
- The prototype measurements in `feasibility/` on the `prototype` branch were taken on Linux with the server pinned to one core, so they are not directly comparable.
- Calibration costs are single-threaded overheads on a small sublist (see `docs/part-a.md`), so they exclude lock contention; compare them with `server_cpu_ns_per_op` as a check of the cost model, not as a prediction of it.
- Reading `/debug/vars` briefly stops the server's goroutines (`runtime.ReadMemStats`), twice per run and once per time series sample.
