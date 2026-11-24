# Part C: end-to-end results

Run on 2026-11-15, 21:05 to 23:10, with `PLANS="lockfree partA onetime phase jsmqtt cores" REPS=3 DUR=5s eval/run_all.sh`. The machine was an Apple M5 with 10 cores (4 performance + 6 efficiency) and 32 GiB, on macOS 26.6 with Go 1.26.9. Unless a sweep says otherwise, the server ran with `GOMAXPROCS=4`, unpinned. The stock binary is built from `main` (upstream `64dda80`), and the Part A binary from `part-c-eval` (which includes `part-a-mechanisms`).

Every number is a median over 3 runs of 5 s, after a 2 s warm-up and a discarded 60 s burn-in per plan. Ratios are against stock. The full tables are in `results/part-c/2026-11-15_AppleM5-10c_<plan>.md`, and the plots in `results/part-c/plots/`.

The `churn` and `full` plans have not been run yet (about 2 h 20 min together).

## Correctness

- **0 violations in 573 runs.** No probe found a stale or missed delivery, and no published message was lost, across stock, `nocache` and every Part A configuration.
- **The probe catches broken servers.** `eval/probe_check.sh` passed before the run, in 1,802 iterations each:
  - a server whose wildcard subscribes skip the cache update: 1,165 missed deliveries
  - a server whose wildcard unsubscribes skip it: 1,158 stale deliveries
  - stock: 0
- **One false alarm, explained.** One run was killed when the controlling session ended, and it logged 5 stale probe iterations during server shutdown. Rerunning the same workload 4 times gave 0. Killing a run deliberately reproduced the 5 lines, so the alarm came from the shutdown, not from Part A. The harness now ignores the probe once it is interrupted (commit `6160dfe3`).

## Answers

### 1. Does `NATS_SLC_LOCKFREE=1` help request-reply and churn, as Part A asked?

**Not on request-reply. It does on publishing, with and without churn.**

| Workload (4 server cores) | lockfree vs stock | nocache vs stock |
| --- | --- | --- |
| Request-reply | 0.97x | **1.22x** |
| + 1k wildcard changes/s | 1.02x | **1.30x** |
| + 10k wildcard changes/s | 0.98x | **1.39x** |
| + 10k literal changes/s | 1.01x | 1.04x |
| + 500 client disconnects/s | 1.00x | **1.25x** |
| Old request style (one subscription per request) | **1.22x** | 0.98x |
| Publishing, no subscribers | **3.80x** | 0.77x |
| Publishing, no subscribers, + 10k literal changes/s | **2.93x** | 0.76x |
| Publishing, 8 subscribers, + 10k literal changes/s | **1.34x** | 0.87x |

(`lockfree_2106.md`)

- **Why request-reply gains nothing:**
  - Each reply goes to a subject seen only once, so the shared cache misses.
  - LOCKFREE speeds up hits only.
  - The exception is the old request style, where each request adds and removes a subscription. There LOCKFREE avoids discarding every client's private cache on each change.
- **On request-reply, turning the shared cache off beats stock by 22 to 39%,** with lower p99. Stock spends more storing one-time results than the cache saves. This is the problem admission control targets (question 3).
- **Request-reply is limited by the client at 4 cores.** The harness used about 5 cores, the server 2 to 3 of its 4, so the request-reply ratios are lower bounds. With the server on 1 core it is the bottleneck, and LOCKFREE then gives 1.05x and nocache 1.09x (question 4).

### 2. Does Part A's server benchmark hold through a real server?

**Yes in shape; smaller in absolute numbers.** (`partA.md`, all cores)

| Subscribers | Literal churn/s | stock (M msgs/s) | lockfree (M msgs/s) | Ratio here | Part A ratio |
| --- | --- | --- | --- | --- | --- |
| 0 | 0 | 7.15 | 24.2 | 3.39x | 2.9x |
| 0 | 10k | 5.16 | 18.0 | 3.49x | 3.5x |
| 1 | 10k | 1.55 | 1.76 | 1.14x | 1.17x |
| 8 | 0 | 2.73 | 2.72 | 1.00x | 0.99x |
| 8 | 10k | 1.98 | 2.62 | 1.33x | 1.29x |

- **The ratios agree within 0.5x;** both show the largest gain without subscribers and no gain with subscribers and no churn.
- **Absolute throughput is lower than in Part A's in-process test.** The harness runs as a separate process on the same machine, with real sockets.
- **The 41M msgs/s headline needs a free client.** With the publishing client on its own, a single check reached 41.0M (Part A: 40.9M). Here the client shares the machine, which caps the result at 24 to 29M.

### 3. Does admission control fix the cost of one-time subjects?

**Yes, and it is what makes LOCKFREE useful once subjects churn.** Publishing without subscribers, with a fraction of messages to subjects never seen again (`onetime.md`):

| Fraction one-time | nocache | admit | lockfree | admit+lockfree | lfu |
| --- | --- | --- | --- | --- | --- |
| 0 | 0.73x | 1.15x | 3.41x | 3.44x | 3.41x |
| 0.1 | 1.03x | 1.30x | 1.15x | **2.66x** | 1.20x |
| 0.3 | 1.28x | 1.36x | 0.83x | **1.88x** | 0.93x |
| 0.5 | 1.53x | 1.33x | 0.82x | **1.56x** | 0.88x |
| 0.7 | 1.52x | 1.20x | 0.77x | 1.24x | 0.77x |
| 0.9 | **1.63x** | 1.14x | 0.80x | 1.08x | 0.80x |

![onetime](../results/part-c/plots/2026-11-15_AppleM5-10c_onetime_pub0-onetime.png)

- **LOCKFREE alone falls below stock from 30% one-time subjects.** Every miss is stored and must be mirrored for the lock-free path.
- **Admission keeps one-time results out**, and with LOCKFREE it leads up to a 50% one-time fraction.
- **Beyond 70% the cache is a pure cost,** and `nocache` wins. This crossover is exactly what Part B's policy should detect: bypass the cache when the miss rate is high.
- **Stock is waiting, not working, here.** Its server used only 1.8 of 4 cores and the harness 0.6, so neither side saturated; contention on the shared cache's write lock is the likely cause. The tables label such runs `neither`. Admission raises server CPU to 2.8 to 3.6 cores.
- **LFU** eviction makes no difference end to end.

### 4. How many server cores does each mechanism need?

(`cores.md`, ratios vs stock at the same core count)

| Server cores | Request-reply: nocache | Request-reply: lockfree | No subscribers: lockfree | 8 subscribers + 10k churn: lockfree |
| --- | --- | --- | --- | --- |
| 1 | 1.09x | 1.05x | 0.92x | 1.00x |
| 2 | 1.23x | 1.02x | 1.28x | 1.20x |
| 4 | 1.28x | 1.01x | **3.38x** | 1.31x |
| 8 | 1.26x | 1.00x | **3.38x** | 1.34x |

- **LOCKFREE needs parallel publishers on several cores;** on 1 core it is slightly slower than stock.
- **Stock request-reply gets slower as the server gets more cores:** 240k req/s at 1 core, 223k at 2, 167k at 4, 160k at 8. Only the 1-core server is the bottleneck. The other runs are limited by the client, so the drop is not a server measurement.

### 5. Steady vs hostile phases (baseline for Part B's policy)

The window alternates 5 s phases:

- **Phase A (steady):** pooled subjects, no churn.
- **Phase B (hostile):** new subjects and churn.

Results are averaged over the whole window (`phase.md`):

| Workload | nocache | trie+selrb | admit+trie+selrb+lockfree |
| --- | --- | --- | --- |
| Publishing, 8 subscribers | 1.33x | 0.97x | 1.24x |
| Request-reply | 1.24x | 0.96x | 1.24x |

![phase](../results/part-c/plots/2026-11-15_AppleM5-10c_phase_phase-rr.png)

- **No fixed configuration wins in both phases by much, and none beats `nocache` overall.** A policy has to beat `nocache` here, or switching is not worth it.
- **The trie index with selective invalidation is slightly slower than stock.** These workloads churn wildcards at only 1k/s; the `churn` plan sweeps up to 20k/s, where indexes should pay off.

### 6. JetStream and MQTT

(`jsmqtt.md`)

| Workload | parta-off | nocache | lockfree | admit | trie+selrb |
| --- | --- | --- | --- | --- | --- |
| JetStream, memory, acked | 0.98x | **1.20x** | 0.97x | 1.09x | 0.91x |
| + 1k wildcard changes/s | 0.94x | **1.18x** | 0.98x | 1.17x | 0.87x |
| JetStream, file | 0.94x | 1.01x | 0.97x | 1.01x | 1.00x |
| MQTT QoS 0 | 0.99x | 0.98x | 0.98x | 1.00x | 1.03x |
| MQTT QoS 1 (acked) | 0.99x | 1.07x | 0.98x | 1.04x | 0.95x |
| MQTT QoS 0, 200 sessions/s | 0.99x | 1.03x | 0.98x | 0.92x | 1.01x |

- **JetStream behaves like request-reply.**
  - Unique reply and ack subjects make the shared cache a cost, so `nocache` gains 20% and admission recovers about half of that.
  - With file storage, disk writes dominate and no configuration matters.
- **MQTT is within ±8% for every configuration.** The MQTT-to-NATS translation costs more than matching does.

## Part A's binary with every switch off

It should match stock, but it doesn't everywhere:

- **Faster without subscribers:** 1.14 to 1.17x at 4 cores, and 1.13 to 1.15x in the `partA` table.
- **Slower in some runs:**
  - 0.93x on request-reply with client churn
  - 0.94x on JetStream
  - 0.75x without subscribers at 2 cores
- **Elsewhere within 3%.**

Part A changed code paths even when the switches are off. Both directions need explaining before any "vs stock" ratio is attributed to a mechanism alone.

## Caveats

- **Only 3 repetitions of 5 s.** Differences below about 5% are not meaningful. The first plan (`lockfree`, 5 x 10 s, earlier the same day) agrees in direction everywhere except request-reply LOCKFREE (1.03x then, 0.97x now), which is within that noise.
- **Server and harness share an unpinned 10-core machine,** so check the `bound` column:
  - Request-reply and JetStream are never server-bound at 4 cores.
  - Publishing without subscribers is server-bound.
- **Part A's hit rates in `/subsz` are not comparable with stock's;** they read above 1.0 in one earlier check. The tables report them, but no conclusion here uses them.
