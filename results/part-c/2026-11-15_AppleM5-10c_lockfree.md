# Part C: lockfree

- Date: 2026-11-15 01:56 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta c178f728, go1.26.9
- Command: `REPS=5 DUR=10s WARMUP=2s PROCS=4 eval/matrix.sh lockfree` (harness commit c178f728)
- Server GOMAXPROCS=4; harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Violations = stale-result probe failures + undelivered messages; must be 0.

## Notes

> **Superseded in part (2026-11-15, later):** the harness that produced these numbers updated one shared counter per published message, which limited the publishing client. With that fixed, a 4-second check gave stock 8.7M and LOCKFREE 41.0M msgs/s without subscribers (4.7x; Part A reported 40.9M). With 10k literal churn/s, now reached, it gave 8.7M vs 25.2M (2.9x). The `pub-*` rows below understate LOCKFREE. The request-reply rows are unaffected by that fix but remain client-bound. Rerun with `eval/matrix.sh lockfree` and `partA`.

**Findings**

- **Request-reply:** `NATS_SLC_LOCKFREE=1` changes request-reply throughput by 0.98x to 1.11x of stock. The exception is the old request style, where every request adds and removes a subscription: there it gives 1.19x. Each reply goes to a subject that never recurs, so most lookups miss, and the lock-free path speeds up hits only.
- **Cache off beats stock on request-reply:** with no shared cache (`nocache`), request-reply runs 1.19x to 1.46x faster than stock, with lower p99. On this workload the stock cache costs more than it saves. Admission control targets exactly this.
- **Publishing without subscribers:** `LOCKFREE` gives 2.25x (Part A measured 2.9x in-process). With 8 subscribers and literal churn it gives 1.27x (Part A: 1.29x).
- **Correctness:** 0 stale results and 0 lost messages in all 180 runs.

**Caveats**

- **Request-reply is client-bound.** The harness used 4.5 to 5.3 cores while the server used about 2.1 to 3.0 of its 4. Request-reply ratios are therefore lower bounds; a rerun with a server-bound setup is pending. LOCKFREE without subscribers is client-bound too (server 318%, harness 551%).
- **Part A's binary with all switches off (`parta-off`) is not equivalent to stock.** It is 1.20x faster without subscribers. Against `parta-off`, LOCKFREE without subscribers gives 1.88x, not 2.25x. Cause not yet known.
- **Literal churn missed its target under saturating publishers.** In `pub-*-lchurn10k` it reached 3.5k to 6.1k pairs/s instead of 10k, and the rate differed by configuration, so those rows compare unequal churn.
- **Hit rates are not comparable across stock and Part A configurations.** Part A changed how `/subsz` counts hits: LOCKFREE reads 0.240 on every request-reply workload, and a separate check with all mechanisms on read 1.064 on JetStream.
- **Repetition 1 is an outlier.** It ran 5% to 60% faster on every workload (01:20 to 01:27), and repetitions 2 to 5 agree within about 3%. The medians and the direction of every ratio are unaffected. `matrix.sh` now runs a discarded burn-in first.

### rr

traffic=reqrep conns=4 wchurn=0 lchurn=0 cchurn=0 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 167350 | 1.00x | 767 | 1348 | 334984 | 294 | 0.153 | 0/0/0 | 0 (errors 0) |
| parta-off | 5 | 167904 | 1.00x | 764 | 1306 | 336091 | 297 | 0.152 | 0/0/0 | 0 (errors 0) |
| lockfree | 5 | 171722 | 1.03x | 734 | 1375 | 343728 | 285 | 0.240 | 0/0/0 | 0 (errors 0) |
| nocache | 5 | 214421 | 1.28x | 583 | 1051 | 429128 | 285 | 0.000 | 0/0/0 | 0 (errors 0) |

### rr-wchurn1k

traffic=reqrep conns=4 wchurn=1000 lchurn=0 cchurn=0 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 162074 | 1.00x | 769 | 1470 | 324425 | 288 | 0.224 | 1000/0/0 | 0 (errors 0) |
| parta-off | 5 | 164944 | 1.02x | 749 | 1469 | 330192 | 285 | 0.224 | 1000/0/0 | 0 (errors 0) |
| lockfree | 5 | 168377 | 1.04x | 744 | 1421 | 337043 | 284 | 0.241 | 1000/0/0 | 0 (errors 0) |
| nocache | 5 | 211372 | 1.30x | 580 | 1136 | 423039 | 281 | 0.000 | 1000/0/0 | 0 (errors 0) |

### rr-wchurn10k

traffic=reqrep conns=4 wchurn=10000 lchurn=0 cchurn=0 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 107015 | 1.00x | 1058 | 2590 | 214321 | 212 | 0.234 | 10198/0/0 | 0 (errors 0) |
| parta-off | 5 | 107969 | 1.01x | 1045 | 2683 | 216227 | 212 | 0.233 | 10221/0/0 | 0 (errors 0) |
| lockfree | 5 | 118268 | 1.11x | 949 | 2489 | 236829 | 218 | 0.241 | 10192/0/0 | 0 (errors 0) |
| nocache | 5 | 156006 | 1.46x | 680 | 2124 | 312280 | 231 | 0.000 | 10228/0/0 | 0 (errors 0) |

### rr-lchurn10k

traffic=reqrep conns=4 wchurn=0 lchurn=10000 cchurn=0 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 134607 | 1.00x | 827 | 2202 | 269509 | 235 | 0.233 | 0/10170/0 | 0 (errors 0) |
| parta-off | 5 | 134464 | 1.00x | 823 | 2259 | 269213 | 232 | 0.233 | 0/10192/0 | 0 (errors 0) |
| lockfree | 5 | 143116 | 1.06x | 774 | 2106 | 286519 | 236 | 0.240 | 0/10183/0 | 0 (errors 0) |
| nocache | 5 | 160576 | 1.19x | 666 | 2068 | 321447 | 233 | 0.000 | 0/10178/0 | 0 (errors 0) |

### rr-cchurn500

traffic=reqrep conns=4 wchurn=0 lchurn=0 cchurn=500 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 159332 | 1.00x | 798 | 1414 | 318947 | 292 | 0.159 | 0/0/496 | 0 (errors 0) |
| parta-off | 5 | 162450 | 1.02x | 771 | 1453 | 325196 | 293 | 0.157 | 0/0/496 | 0 (errors 0) |
| lockfree | 5 | 162287 | 1.02x | 770 | 1430 | 324856 | 289 | 0.229 | 0/0/497 | 0 (errors 0) |
| nocache | 5 | 208996 | 1.31x | 590 | 1117 | 418288 | 286 | 0.000 | 0/0/496 | 0 (errors 0) |

### rr-oldreq

traffic=reqrep conns=4 wchurn=0 lchurn=0 cchurn=0 procs=4 dur=10s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 125573 | 1.00x | 982 | 2001 | 251440 | 299 | 0.500 | 0/0/0 | 0 (errors 0) |
| parta-off | 5 | 124248 | 0.99x | 991 | 2047 | 248785 | 296 | 0.500 | 0/0/0 | 0 (errors 0) |
| lockfree | 5 | 149732 | 1.19x | 824 | 1699 | 299753 | 306 | 0.500 | 0/0/0 | 0 (errors 0) |
| nocache | 5 | 122508 | 0.98x | 1015 | 2000 | 245304 | 299 | 0.000 | 0/0/0 | 0 (errors 0) |

### pub-nosub

traffic=pub conns=4 wchurn=0 lchurn=0 cchurn=0 procs=4 dur=10s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 6367863 | 1.00x | - | - | 68 | 397 | 1.000 | 0/0/0 | 0 (errors 0) |
| parta-off | 5 | 7638295 | 1.20x | - | - | 77 | 397 | 1.000 | 0/0/0 | 0 (errors 0) |
| lockfree | 5 | 14327294 | 2.25x | - | - | 300 | 318 | 1.000 | 0/0/0 | 0 (errors 0) |
| nocache | 5 | 5286471 | 0.83x | - | - | 155 | 393 | 0.000 | 0/0/0 | 0 (errors 0) |

### pub-nosub-lchurn10k

traffic=pub conns=4 wchurn=0 lchurn=10000 cchurn=0 procs=4 dur=10s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 5966510 | 1.00x | - | - | 87 | 393 | 1.000 | 0/3709/0 | 0 (errors 0) |
| parta-off | 5 | 7216573 | 1.21x | - | - | 93 | 393 | 1.000 | 0/3517/0 | 0 (errors 0) |
| lockfree | 5 | 9133531 | 1.53x | - | - | 300 | 201 | 1.000 | 0/5582/0 | 0 (errors 0) |
| nocache | 5 | 4751502 | 0.80x | - | - | 215 | 389 | 0.000 | 0/6131/0 | 0 (errors 0) |

### pub-8sub-lchurn10k

traffic=pub conns=4 wchurn=0 lchurn=10000 cchurn=0 procs=4 dur=10s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | hit rate | churn/s (w/l/c) | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 5 | 2112425 | 1.00x | - | - | 2112034 | 305 | 1.000 | 0/5604/0 | 0 (errors 0) |
| parta-off | 5 | 2013357 | 0.95x | - | - | 2013127 | 309 | 1.000 | 0/5771/0 | 0 (errors 0) |
| lockfree | 5 | 2690702 | 1.27x | - | - | 2690301 | 295 | 1.000 | 0/5159/0 | 0 (errors 0) |
| nocache | 5 | 1759257 | 0.83x | - | - | 1758780 | 305 | 0.000 | 0/5835/0 | 0 (errors 0) |
