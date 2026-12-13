# Part C: phase

- Date: 2026-11-15 22:04 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta 98f9f41e, go1.26.9
- Command: `REPS=3 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh phase` (harness commit 98f9f41e)
- Server GOMAXPROCS=4 unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 3 cores / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- Violations = stale-result probe failures + undelivered messages; must be 0.

### phase-pub

traffic=pub conns=4 subs=4 wchurn=5000 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=5s procs=4 dur=40s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 1483807 | 1.00x | - | - | 1483473 | 294 | 0/3/0 | 5595 | 0.334 | 0 (errors 0) |
| nocache | 3 | 1974989 | 1.33x | - | - | 1974686 | 317 | 0/3/0 | 5592 | 0.000 | 0 (errors 0) |
| trie+selrb | 3 | 1436356 | 0.97x | - | - | 1435978 | 298 | 0/3/0 | 5595 | 0.364 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 3 | 1842334 | 1.24x | - | - | 1842043 | 309 | 0/3/0 | 5594 | 0.378 | 0 (errors 0) |

### phase-rr

traffic=reqrep conns=4 subs=0 wchurn=5000 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=5s procs=4 dur=40s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 147623 | 1.00x | 842 | 1793 | 295544 | 287 | 0/3/0 | 5595 | 0.195 | 0 (errors 0) |
| nocache | 3 | 182441 | 1.24x | 684 | 1318 | 365178 | 287 | 0/3/0 | 5595 | 0.000 | 0 (errors 0) |
| trie+selrb | 3 | 142044 | 0.96x | 869 | 1934 | 284383 | 289 | 0/3/0 | 5594 | 0.197 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 3 | 182631 | 1.24x | 688 | 1408 | 365561 | 283 | 0/3/0 | 5595 | 0.481 | 0 (errors 0) |
