# Part C: partA

- Date: 2026-11-15 21:30 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta 98f9f41e, go1.26.9
- Command: `REPS=3 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh partA` (harness commit 98f9f41e)
- Server GOMAXPROCS=4 unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 3 cores / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- Violations = stale-result probe failures + undelivered messages; must be 0.

### partA-sub0@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 7150120 | 1.00x | - | - | 300 | 406 | 0/0/3 | 200 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 8229938 | 1.15x | - | - | 300 | 407 | 0/0/3 | 200 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 24220931 | 3.39x | - | - | 300 | 412 | 0/3/0 | 200 | 1.000 | 0 (errors 0) |

### partA-sub0@1000

traffic=pub conns=4 subs=0 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 6710753 | 1.00x | - | - | 300 | 403 | 0/0/3 | 2199 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 7567599 | 1.13x | - | - | 300 | 402 | 0/0/3 | 2200 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 24965800 | 3.72x | - | - | 300 | 414 | 0/3/0 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub0@10000

traffic=pub conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 5157061 | 1.00x | - | - | 300 | 375 | 0/0/3 | 20381 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 5553182 | 1.08x | - | - | 300 | 373 | 0/0/3 | 20478 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 17979213 | 3.49x | - | - | 299 | 325 | 0/3/0 | 10021 | 1.000 | 0 (errors 0) |

### partA-sub1@0

traffic=pub conns=4 subs=1 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2217479 | 1.00x | - | - | 2217115 | 350 | 0/0/3 | 200 | 0.999 | 0 (errors 0) |
| parta-off | 3 | 2172074 | 0.98x | - | - | 2171612 | 350 | 0/0/3 | 200 | 0.999 | 0 (errors 0) |
| lockfree | 3 | 2176846 | 0.98x | - | - | 2176517 | 351 | 0/0/3 | 200 | 1.000 | 0 (errors 0) |

### partA-sub1@1000

traffic=pub conns=4 subs=1 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 1856039 | 1.00x | - | - | 1855675 | 360 | 0/0/3 | 2200 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 1845920 | 0.99x | - | - | 1845665 | 360 | 0/0/3 | 2199 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 2244697 | 1.21x | - | - | 2244050 | 349 | 0/0/3 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub1@10000

traffic=pub conns=4 subs=1 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 1546923 | 1.00x | - | - | 1547084 | 202 | 0/3/0 | 20301 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 1520963 | 0.98x | - | - | 1519924 | 210 | 0/3/0 | 20191 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 1759470 | 1.14x | - | - | 1759169 | 184 | 0/3/0 | 20198 | 1.000 | 0 (errors 0) |

### partA-sub8@0

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2726175 | 1.00x | - | - | 2725993 | 457 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |
| parta-off | 3 | 2705748 | 0.99x | - | - | 2705137 | 458 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |
| lockfree | 3 | 2717857 | 1.00x | - | - | 2717182 | 454 | 0/3/0 | 200 | 1.000 | 0 (errors 0) |

### partA-sub8@1000

traffic=pub conns=4 subs=8 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2231128 | 1.00x | - | - | 2230534 | 452 | 0/3/0 | 2199 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 2167789 | 0.97x | - | - | 2167331 | 453 | 0/3/0 | 2200 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 2745240 | 1.23x | - | - | 2744931 | 448 | 0/3/0 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub8@10000

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 1979117 | 1.00x | - | - | 1979040 | 452 | 0/3/0 | 9628 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 1890749 | 0.96x | - | - | 1890570 | 448 | 0/3/0 | 9860 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 2622821 | 1.33x | - | - | 2622570 | 460 | 0/3/0 | 9119 | 1.000 | 0 (errors 0) |
