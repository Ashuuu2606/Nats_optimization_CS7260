# Track B results: LIVE vs STOCK on W3 (Mac, preliminary)

Host: MacBook Air, Apple M5, 10 cores (4P + 6E), macOS 26.6, fanless, on AC power. Run 2026-12-02 02:14–02:51 local. Server `GOMAXPROCS=4`. **3 paired blocks: preliminary, not the 10 predeclared confirmation blocks a report-quality claim needs.**

## 1. What was tested

| | |
|---|---|
| STOCK | upstream `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, unmodified |
| Integrated (LIVE, SAME-ON, FULL, PLAIN-DIAG) | `part-b-policy` `8135d59a56fe05ace0492afe50c2044d07b02355` (contains Part A `df904481`) |
| Harness | branch `exp/stock-b-manit-mba` at `1577c0aa`: Part C harness `be931f05`, the write-lock counters from `part-c-results` `92ee6182`, and the W3 flags |
| Toolchain | Go 1.26.9, default release build, no `-race`. Hashes in [BUILD.txt](BUILD.txt) |
| Arm switches | taken from each running server's environment, in [verify_env.jsonl](verify_env.jsonl) |

To reproduce on another Mac: check out `exp/stock-b-manit-mba`, run `eval/stockb/build.sh`, then `OUT=<dir> RATE=80000 eval/stockb/w3.sh blocks` and `python3 eval/stockb/analyze.py <dir>`. The exact sequence used here is [chain.sh](chain.sh), and the full steps are in [eval/stockb/README.md](../../eval/stockb/README.md). Use `FIRST_BLOCK=4 BLOCKS=7` to add the confirmation blocks.

**W3:** 8 publishers and one `svc.>` subscriber, with 16-byte payloads. After a 2 s warm-up there's a 90 s window: 45 s of never-repeated subjects (publisher ID plus sequence number), then 45 s of each publisher cycling through 896 subjects in its own seeded order. There's no churn and no reconnect, and the policy gets no phase signal. All four builds were sent the same offered rate, **640,000 msgs/s** (80,000 per publisher). That is 70% of the slowest build in either half (STOCK's unique half, about 919k msgs/s uncapped). Each block used a fresh server per run, the same seed across builds, and build order rotated by one.

## 2. Is the shared matcher exercised? (PLAIN-DIAG pilot, same rate)

| Half | Shared lookups per message | Shared hit rate | Shared hits per message |
|---|---|---|---|
| Unique | 1.000 | 0.00% (every miss is stored, 640k stores and evictions per second) | 0.000 |
| Reuse | 0.709 | 99.98% (100% after 5 s warm-up) | 0.709 |

The 896-subject cyclic trace was the first candidate tried. It meets the qualification targets (at least 0.60 lookups per message and at least 90% hits), so no other trace was screened. Lock-free (mirror) hits are included in these counters at this commit. STOCK has no equivalent counters and is reported as N/A.

## 3. Paired comparison: server CPU per delivered message at 640k msgs/s

Every run is valid: 640,000 ± 1 msgs/s achieved in the window and in each half, zero undelivered, zero slow consumers. Saving = `100 × (1 − treatment/stock)`, computed within each block. The interval is a 95% t-interval of the mean paired saving with 2 degrees of freedom.

| Comparison | Interval | STOCK ns/msg (median) | Treatment ns/msg (median) | Saving per block % | Median % | 95% interval % | Wins |
|---|---|---|---|---|---|---|---|
| **LIVE vs STOCK (primary)** | **whole 90 s** | 2,489 | 1,925 | +20.1, +22.7, +22.5 | **+22.5** | **+18.2 to +25.4** | 3/3 |
| LIVE vs STOCK | unique half | 3,324 | 2,221 | +31.8, +33.2, +34.1 | +33.2 | +30.1 to +35.9 | 3/3 |
| LIVE vs STOCK | reuse half | 1,654 | 1,634 | −4.2, +1.5, −0.8 | −0.8 | −8.2 to +5.9 | 1/3 |
| FULL vs STOCK | whole 90 s | 2,489 | 2,050 | +17.3, +17.6, +18.0 | +17.6 | +16.8 to +18.5 | 3/3 |
| FULL vs STOCK | unique half | 3,324 | 2,457 | +26.3, +26.1, +28.0 | +26.3 | +24.1 to +29.5 | 3/3 |
| FULL vs STOCK | reuse half | 1,654 | 1,657 | −1.3, +0.7, −2.2 | −1.3 | −4.6 to +2.7 | 1/3 |
| SAME-ON vs STOCK | whole 90 s | 2,489 | 2,049 | +17.3, +17.7, +19.2 | +17.7 | +15.6 to +20.5 | 3/3 |

LIVE vs SAME-ON, the effect of adaptive switching alone and not a stock comparison: whole run +3.4, +6.0, +4.2% (median +4.2%); unique half median +7.9%; reuse half median −0.9%.

Secondary, uncapped saturation (2 short rounds, 15 s per half; the server was not the bottleneck at about 3 of its 4 cores): unique-half delivered msgs/s STOCK 0.92M, LIVE 1.75–2.05M, SAME-ON 1.59–1.60M, FULL 1.59–1.64M. Reuse half 2.2–2.6M for all builds. This is not a sustainable-rate ladder, so treat it as directional only.

## 4. Verdict on the predeclared primary

**LIVE vs STOCK, W3 CPU per delivered message: cleared 10% in all 3 blocks, observed median +22.5%, and the 3-block interval (+18.2 to +25.4%) lies wholly above 10%.** This is preliminary: 3 blocks on one Mac, not the 10 predeclared confirmation blocks.

The whole gain comes from the unique-subject half. In the reuse half, no build differs measurably from stock.

## 5. Losses, limitations, correctness

- **No gain on reuse.** At 0.71 shared lookups per message and a near-100% hit rate, every build costs the same as stock per message in the reuse half. The saving comes from cheaper handling of one-time subjects. In STOCK and PLAIN-DIAG every miss takes the write lock to store and evict. Admission control cuts that to about 11.5k stores/s (SAME-ON, FULL), and LIVE's Off mode cuts it to about 5k/s.
- **LIVE keeps probing during the unique half.** It switches Off within the first second, then probes back to OnScan about every 6 s (OnScan for about 1 s, then Off again): 8–10 switches per run. In block 3 a probe started just before the 45 s boundary ended without "sustained reuse" at 46.9 s, so caching only resumed at 52.9 s. Median reuse-half hit rate for LIVE was 86.6% (99.98% for SAME-ON), and that block's reuse half was 4.2% worse than stock. The 45 s boundary is fixed by the runbook; we didn't tune anything to it.
- **Constructed workload.** The cyclic 896-subject trace and the 45 s/45 s split are a stress test, not production traffic. The size of the gain depends on the share of one-time traffic.
- **The load generator shares the machine.** macOS has no CPU pinning, so the server and harness share all 10 cores. Harness CPU was higher in STOCK runs (about 1.1 cores vs 0.8–0.9), so a heavier client may have slightly inflated stock's own CPU through contention. Server CPU is measured per process (`ps -o time=`, 10 ms resolution over 90 s windows).
- **Fanless laptop.** Rotated build order should spread any thermal drift across builds. STOCK's whole-run CPU per message fell slightly over the blocks (2,551 → 2,489 → 2,449 ns), which doesn't favour the treatments.
- **Correctness replay**, a separate run with the probe on at 100 iterations/s across both halves: STOCK, LIVE, SAME-ON and FULL each completed 9,200 iterations with **0 missed, 0 stale, 0 probe errors and 0 undelivered**. LIVE's replay crossed 8 switches in both directions, so both sides of a switch were covered.
- Not run: W4 (request/reply), the 10 confirmation blocks, and a second host.

Files: [summary.md](summary.md) (generated tables), [blocks_summary.csv](blocks_summary.csv) (one row per build per block), `*.jsonl` (raw harness results with per-second series and per-half segments), `logs/` (server logs, including LIVE's switch lines).
