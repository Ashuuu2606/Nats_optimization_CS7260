# Part C: end-to-end evaluation

This directory holds the Part C workloads and measurement scripts. They measure the Part A cache mechanisms, and later the Part B policy, through a real `nats-server` process with real client connections. Part A's numbers in `docs/part-a.md` come mostly from microbenchmarks of the sublist alone.

## Quick start

```sh
eval/build.sh            # builds eval/bin/{nats-server-stock,nats-server-parta,harness}
eval/probe_check.sh      # shows the correctness probe catches stale results (about 1 min)
eval/matrix.sh smoke     # 4 short runs, about 30 s
nohup eval/run_all.sh &  # everything: build, probe check, every plan, plots (about 4 h);
                         # nohup so a closed terminal does not stop it
```

`eval/matrix.sh <plan>` writes three files under `results/part-c/<date>_<machine>_<plan>`:

- `.jsonl`: one JSON line per run, with every flag recorded.
- `.md`: header (date, machine, commits, exact command) and median tables.
- `.csv`: one row per run.

A plan with a time series also writes `_series.csv`. `eval/plot.sh <file>.jsonl` draws PNGs into `results/part-c/plots/`.

Defaults are `REPS=5 DUR=10s WARMUP=2s PROCS=4 BURNIN=60s`, and any of them can be set in the environment. Repetitions are the outer loop, so drift of the machine spreads over all configurations instead of biasing one. The burn-in is a discarded first run, because the first minutes after an idle period ran up to 60% faster on macOS.

## Plans

| Plan | Configurations | Workloads |
| --- | --- | --- |
| `lockfree` | stock, parta-off, lockfree, nocache | Request-reply with and without churn, publishing with and without subscribers |
| `partA` | stock, parta-off, lockfree | Part A's `server_churn` table: 0, 1 or 8 subscribers, 0, 1k or 10k literal churn/s, all cores |
| `churn` | stock, nocache, lockfree, admit, trie, trie+selrb, all | Sweeps: wildcard churn on request-reply, matching wildcard churn and literal churn with 8 subscribers (0 to 20k/s), client churn (0 to 1k/s) |
| `cores` | stock, parta-off, nocache, lockfree | Server cores 1, 2, 4, 8 for request-reply, publishing without subscribers, and 8 subscribers with churn |
| `onetime` | stock, nocache, admit, lockfree, admit+lockfree, lfu | Fraction of messages to one-time subjects, 0 to 0.9 |
| `phase` | stock, nocache, trie+selrb, all (+ policy) | Alternating 5 s phases, steady and hostile, with a time series |
| `jsmqtt` | 6 configurations | JetStream and MQTT workloads |
| `full` | all 11 configurations | 15 workloads across every traffic type |

Configurations:

- **stock**: `nats-server-stock`, built from `main`, i.e. upstream `64dda80` with no changes. The reference for every "vs stock" ratio.
- **parta-off**: Part A's binary with every switch off. It should match stock, and any gap is the cost of Part A's code when unused.
- **nocache**: stock with `no_sublist_cache: true`, i.e. no shared cache at all.
- **Part A mechanisms**: Part A's binary with the switches from `docs/part-a.md`. The harness strips any `NATS_SLC_*` variable from your shell, so only the configured switches reach the server.
- **policy**: when Part B lands, set `POLICY_ENV` to the switch that enables the policy (for example `POLICY_ENV=NATS_SLC_POLICY=1 eval/matrix.sh phase`). It is then added as configuration `policy` to any plan.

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
| `matches_per_s`, `hit_rate`, `cache_entries_end` | Server `/subsz` deltas. Part A counts hits differently in these stats (rates above 1.0 were seen), so hit rates are not comparable between stock and Part A configurations |
| `server_cpu_pct`, `harness_cpu_pct` | CPU over the window, where 100 = one core |
| `bound` | `server` if the server used at least 90% of its cores, `client` if the harness used at least 3 cores, else `neither` (usually waiting on a lock, as stock does with one-time subjects). A client-bound run understates server-side differences |
| `series` | With `-interval`: per-interval throughput, sub changes, hit rate and server CPU, with the phase |

## Caveats

- macOS has no CPU affinity, so the server and the harness share the 4 performance and 6 efficiency cores. Keep the machine idle during runs and check the `bound` column.
- Request-reply is mostly client-bound: nats.go request handling costs more on the client than routing costs the server. In stock, request-reply was faster with fewer server cores (346k req/s at 1 core, 258k at 4), and only the 1-core server was the bottleneck. The `cores` plan measures this.
- The prototype measurements in `feasibility/` on the `prototype` branch were taken on Linux with the server pinned to one core, so they are not directly comparable.
- Part A's policy counters (Stores, WildcardUpdates, CandidatesChecked, Evictions) are not exposed by the server, so the harness cannot record them. Exposing them, for example in `/subsz`, would let the results line up with Part B's cost model.
