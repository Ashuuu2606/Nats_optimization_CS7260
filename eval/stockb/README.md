# Track B: deployed adaptive build vs stock (W3)

Primary question: does the integrated adaptive build (LIVE) use at least 10% less server CPU per delivered message than real upstream stock NATS at the same offered rate, on W3? Secondary: FULL (five fixed mechanisms) vs STOCK, and SAME-ON (LIVE without the policy) for attribution. Mac only, no PACE. Results from different machines are never paired.

## Builds

`eval/stockb/build.sh` builds each binary from a pinned commit in its own temporary worktree, with Go 1.26.9 and default release options (no `-race`), and writes `eval/bin/BUILD.txt` with the commits and SHA-256 hashes.

| Binary | Source |
|---|---|
| `nats-server-stock` | upstream `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, unmodified, shared cache on |
| `nats-server-integrated` | `part-b-policy` `8135d59a56fe05ace0492afe50c2044d07b02355`, which contains Part A `df9044811529b4f5987ca37062bb095d5d2cfe44` |
| `harness` | this branch: Part C's harness `be931f05` plus the write-lock counters from `part-c-results` `92ee6182` and the W3 flags below |

## Arms

The harness strips every inherited `NATS_SLC_*` variable and passes only these. `w3.sh verify` records each running server's real environment (`ps -E`) in `verify_env.jsonl`.

| Arm | Binary | Switches |
|---|---|---|
| STOCK | stock | none |
| FULL | integrated | `NATS_SLC_ADMIT=1 NATS_SLC_INDEX=trie NATS_SLC_SELRB=1 NATS_SLC_LOCKFREE=1 NATS_SLC_OPTSTORE=1` |
| LIVE | integrated | `NATS_SLC_ADMIT=1 NATS_SLC_SELRB=1 NATS_SLC_LOCKFREE=1 NATS_SLC_OPTSTORE=1 NATS_SLC_POLICY=1` |
| SAME-ON | integrated | LIVE without `NATS_SLC_POLICY` (fixed OnScan) |
| PLAIN-DIAG | integrated | none (fixed plain OnScan); pilots only |

Eviction/sweep tuning, shadow sampling and the shadow gate stay at their defaults. LIVE's mode switches are read from each run's server log (`Match cache policy for account ...`).

## W3 workload

8 publisher connections, one permanent `svc.>` subscriber, 16-byte payloads, one account, one intended delivery per message, no churn, no reconnect at the boundary, server `GOMAXPROCS=4`, correctness probe off in timed runs.

- 2 s warm-up, then a 90 s window: 45 s of unique subjects (`svc.gN.s<2^40 + publisher<<32 + sequence>`, never repeated), then 45 s cycling through 896 subjects. Each publisher visits every subject once per cycle, in its own seeded order from a seeded offset. The policy gets no phase signal.
- Every arm gets the same offered rate (`RATE` per connection × 8), set at about 70% of the slowest arm's sustainable rate in either half, found with `w3.sh sat`.
- Fresh server per run. In a block every arm uses the same seed, arm order rotates by one per block, and each block gets a new seed.

Harness flags added on this branch (defaults keep the old behaviour): `-seed`, `-order cyclic`, `-phasefirst B`, `-uniq seq`, and per-phase `segments` in each result. Segments are split by a snapshot taken right before the phase flips, with CPU, messages, deliveries and shared-matcher counters for each half.

## Metric

Server CPU per delivered message = server process user+system CPU over the interval (macOS `ps -o time=`, 10 ms resolution) ÷ messages the server took in during that interval. Each message has exactly one intended delivery, and after drain every run must show zero undelivered messages. Reported for the whole 90 s window, including learning, probes and warm-up of the cache, and for each half. Saving vs STOCK = `100 × (1 − treatment/stock)`, computed within each block. A run is invalid if a message went undelivered, there was a slow consumer, or the achieved rate in the window or in either half was more than 1% off the offered rate.

## Run

```sh
eval/stockb/build.sh
export OUT=results/stock-b-2026-12-02-mba
eval/stockb/w3.sh smoke                          # ~1.5 min
eval/stockb/w3.sh verify                         # ~2 min
eval/stockb/w3.sh sat                            # ~5 min, prints nothing; then:
python3 eval/stockb/analyze.py $OUT              # suggests RATE
RATE=<per-conn> eval/stockb/w3.sh pilot          # ~1.5 min
RATE=<per-conn> BLOCKS=3 eval/stockb/w3.sh blocks   # ~20 min for 3 blocks
RATE=<per-conn> eval/stockb/w3.sh probe          # ~6.5 min
python3 eval/stockb/analyze.py $OUT --md $OUT/summary.md
```

`blocks` saves one row per arm per block to `$OUT/blocks.jsonl` as it finishes. It skips (block, arm) pairs already recorded as complete, so rerunning the same command resumes. Use `FIRST_BLOCK=4 BLOCKS=2` to add blocks.
