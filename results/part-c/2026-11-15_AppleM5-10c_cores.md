# Part C: cores

- Date: 2026-11-15 23:10 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta 6160dfe3, go1.26.9
- Command: `REPS=3 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh cores` (harness commit 6160dfe3)
- Server GOMAXPROCS=4 unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 3 cores / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- Violations = stale-result probe failures + undelivered messages; must be 0.

### rr-cores@1

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 239950 | 1.00x | 493 | 1235 | 480194 | 96 | 3/0/0 | 200 | 0.132 | 0 (errors 0) |
| parta-off | 3 | 256126 | 1.07x | 459 | 1224 | 512558 | 95 | 3/0/0 | 200 | 0.127 | 0 (errors 0) |
| nocache | 3 | 262187 | 1.09x | 452 | 1117 | 524681 | 95 | 3/0/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 252412 | 1.05x | 470 | 1186 | 505111 | 97 | 3/0/0 | 200 | 0.240 | 0 (errors 0) |

### pub0-cores@1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 9912621 | 1.00x | - | - | 5 | 100 | 3/0/0 | 3 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 9626832 | 0.97x | - | - | 5 | 99 | 3/0/0 | 4 | 1.000 | 0 (errors 0) |
| nocache | 3 | 7491423 | 0.76x | - | - | 5 | 99 | 3/0/0 | 4 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 9150970 | 0.92x | - | - | 6 | 100 | 3/0/0 | 4 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@1

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2972254 | 1.00x | - | - | 2972217 | 96 | 3/0/0 | 14661 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 3113380 | 1.05x | - | - | 3113254 | 98 | 3/0/0 | 14749 | 1.000 | 0 (errors 0) |
| nocache | 3 | 3010771 | 1.01x | - | - | 3011292 | 98 | 3/0/0 | 14926 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2966552 | 1.00x | - | - | 2966328 | 98 | 3/0/0 | 14433 | 1.000 | 0 (errors 0) |

### rr-cores@2

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 223248 | 1.00x | 529 | 1311 | 446752 | 183 | 3/0/0 | 200 | 0.134 | 0 (errors 0) |
| parta-off | 3 | 223510 | 1.00x | 531 | 1267 | 447296 | 183 | 3/0/0 | 200 | 0.133 | 0 (errors 0) |
| nocache | 3 | 274375 | 1.23x | 438 | 1013 | 549004 | 183 | 2/1/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 226770 | 1.02x | 526 | 1248 | 453815 | 184 | 2/1/0 | 200 | 0.242 | 0 (errors 0) |

### pub0-cores@2

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 10060828 | 1.00x | - | - | 19 | 199 | 3/0/0 | 13 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 7507658 | 0.75x | - | - | 17 | 199 | 3/0/0 | 11 | 1.000 | 0 (errors 0) |
| nocache | 3 | 8000051 | 0.80x | - | - | 40 | 198 | 3/0/0 | 27 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 12886423 | 1.28x | - | - | 18 | 198 | 3/0/0 | 13 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@2

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2457994 | 1.00x | - | - | 2457730 | 182 | 2/1/0 | 14009 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 2372884 | 0.97x | - | - | 2372070 | 187 | 3/0/0 | 13792 | 1.000 | 0 (errors 0) |
| nocache | 3 | 1992126 | 0.81x | - | - | 1991811 | 183 | 2/1/0 | 13993 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2937388 | 1.20x | - | - | 2937067 | 183 | 3/0/0 | 13074 | 1.000 | 0 (errors 0) |

### rr-cores@4

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 166861 | 1.00x | 769 | 1300 | 333985 | 297 | 0/3/0 | 200 | 0.153 | 0 (errors 0) |
| parta-off | 3 | 165699 | 0.99x | 761 | 1339 | 331680 | 293 | 0/3/0 | 200 | 0.154 | 0 (errors 0) |
| nocache | 3 | 213242 | 1.28x | 575 | 1202 | 426757 | 271 | 0/3/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 168313 | 1.01x | 755 | 1355 | 336898 | 290 | 0/3/0 | 200 | 0.240 | 0 (errors 0) |

### pub0-cores@4

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 7227405 | 1.00x | - | - | 75 | 397 | 3/0/0 | 50 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 8225523 | 1.14x | - | - | 80 | 398 | 3/0/0 | 54 | 1.000 | 0 (errors 0) |
| nocache | 3 | 5380803 | 0.74x | - | - | 157 | 394 | 3/0/0 | 105 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 24417575 | 3.38x | - | - | 154 | 387 | 3/0/0 | 103 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@4

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2110087 | 1.00x | - | - | 2110540 | 299 | 0/3/0 | 11853 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 2029539 | 0.96x | - | - | 2029198 | 310 | 0/3/0 | 12230 | 1.000 | 0 (errors 0) |
| nocache | 3 | 1816083 | 0.86x | - | - | 1815884 | 311 | 0/3/0 | 12812 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2773818 | 1.31x | - | - | 2773604 | 302 | 0/3/0 | 11166 | 1.000 | 0 (errors 0) |

### rr-cores@8

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | req/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 160137 | 1.00x | 798 | 1336 | 320548 | 365 | 0/3/0 | 200 | 0.155 | 0 (errors 0) |
| parta-off | 3 | 161405 | 1.01x | 795 | 1364 | 323077 | 364 | 0/3/0 | 200 | 0.155 | 0 (errors 0) |
| nocache | 3 | 201768 | 1.26x | 623 | 1125 | 403790 | 364 | 0/3/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 159722 | 1.00x | 799 | 1348 | 319715 | 356 | 0/3/0 | 200 | 0.239 | 0 (errors 0) |

### pub0-cores@8

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 7055181 | 1.00x | - | - | 300 | 405 | 0/0/3 | 200 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 7538388 | 1.07x | - | - | 300 | 403 | 0/0/3 | 200 | 1.000 | 0 (errors 0) |
| nocache | 3 | 4954365 | 0.70x | - | - | 300 | 405 | 0/0/3 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 23865909 | 3.38x | - | - | 300 | 414 | 0/3/0 | 200 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@8

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2061163 | 1.00x | - | - | 2060683 | 432 | 0/3/0 | 10208 | 1.000 | 0 (errors 0) |
| parta-off | 3 | 2029392 | 0.98x | - | - | 2028980 | 432 | 0/3/0 | 9948 | 1.000 | 0 (errors 0) |
| nocache | 3 | 1832119 | 0.89x | - | - | 1831687 | 436 | 0/3/0 | 10482 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2761218 | 1.34x | - | - | 2761180 | 439 | 0/3/0 | 9684 | 1.000 | 0 (errors 0) |
