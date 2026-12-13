# Part C: onetime

- Date: 2026-11-15 21:44 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta 98f9f41e, go1.26.9
- Command: `REPS=3 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh onetime` (harness commit 98f9f41e)
- Server GOMAXPROCS=4 unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 3 cores / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- Violations = stale-result probe failures + undelivered messages; must be 0.

### pub0-onetime@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 7175412 | 1.00x | - | - | 72 | 398 | 3/0/0 | 48 | 1.000 | 0 (errors 0) |
| nocache | 3 | 5251657 | 0.73x | - | - | 154 | 394 | 3/0/0 | 102 | 0.000 | 0 (errors 0) |
| admit | 3 | 8226057 | 1.15x | - | - | 82 | 398 | 3/0/0 | 54 | 1.000 | 0 (errors 0) |
| lockfree | 3 | 24447720 | 3.41x | - | - | 149 | 389 | 3/0/0 | 99 | 1.000 | 0 (errors 0) |
| admit+lockfree | 3 | 24718167 | 3.44x | - | - | 159 | 388 | 3/0/0 | 106 | 1.000 | 0 (errors 0) |
| lfu | 3 | 24474009 | 3.41x | - | - | 154 | 389 | 3/0/0 | 103 | 1.000 | 0 (errors 0) |

### pub0-onetime@0.1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.1 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 5159697 | 1.00x | - | - | 300 | 198 | 0/0/3 | 200 | 0.804 | 0 (errors 0) |
| nocache | 3 | 5320490 | 1.03x | - | - | 158 | 394 | 3/0/0 | 105 | 0.000 | 0 (errors 0) |
| admit | 3 | 6690834 | 1.30x | - | - | 300 | 365 | 3/0/0 | 200 | 0.896 | 0 (errors 0) |
| lockfree | 3 | 5946125 | 1.15x | - | - | 300 | 187 | 0/0/3 | 200 | 0.803 | 0 (errors 0) |
| admit+lockfree | 3 | 13741897 | 2.66x | - | - | 300 | 338 | 0/0/3 | 200 | 0.896 | 0 (errors 0) |
| lfu | 3 | 6203397 | 1.20x | - | - | 300 | 195 | 0/0/3 | 200 | 0.851 | 0 (errors 0) |

### pub0-onetime@0.3

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.3 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 4003108 | 1.00x | - | - | 300 | 183 | 0/0/3 | 200 | 0.468 | 0 (errors 0) |
| nocache | 3 | 5114642 | 1.28x | - | - | 149 | 394 | 3/0/0 | 100 | 0.000 | 0 (errors 0) |
| admit | 3 | 5446170 | 1.36x | - | - | 300 | 329 | 0/0/3 | 200 | 0.689 | 0 (errors 0) |
| lockfree | 3 | 3342107 | 0.83x | - | - | 300 | 166 | 0/0/3 | 200 | 0.467 | 0 (errors 0) |
| admit+lockfree | 3 | 7514722 | 1.88x | - | - | 300 | 301 | 0/0/3 | 200 | 0.689 | 0 (errors 0) |
| lfu | 3 | 3717602 | 0.93x | - | - | 300 | 171 | 0/0/3 | 200 | 0.572 | 0 (errors 0) |

### pub0-onetime@0.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.5 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 3336371 | 1.00x | - | - | 300 | 178 | 0/0/3 | 200 | 0.243 | 0 (errors 0) |
| nocache | 3 | 5106681 | 1.53x | - | - | 154 | 394 | 3/0/0 | 103 | 0.000 | 0 (errors 0) |
| admit | 3 | 4436744 | 1.33x | - | - | 300 | 307 | 0/0/3 | 200 | 0.481 | 0 (errors 0) |
| lockfree | 3 | 2730924 | 0.82x | - | - | 300 | 164 | 0/0/3 | 200 | 0.241 | 0 (errors 0) |
| admit+lockfree | 3 | 5221240 | 1.56x | - | - | 300 | 287 | 0/0/3 | 200 | 0.481 | 0 (errors 0) |
| lfu | 3 | 2938646 | 0.88x | - | - | 300 | 166 | 0/0/3 | 200 | 0.353 | 0 (errors 0) |

### pub0-onetime@0.7

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.7 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 3245367 | 1.00x | - | - | 300 | 176 | 0/0/3 | 200 | 0.093 | 0 (errors 0) |
| nocache | 3 | 4944609 | 1.52x | - | - | 144 | 394 | 3/0/0 | 96 | 0.000 | 0 (errors 0) |
| admit | 3 | 3889502 | 1.20x | - | - | 300 | 289 | 0/0/3 | 200 | 0.273 | 0 (errors 0) |
| lockfree | 3 | 2485084 | 0.77x | - | - | 300 | 162 | 0/0/3 | 200 | 0.093 | 0 (errors 0) |
| admit+lockfree | 3 | 4012881 | 1.24x | - | - | 300 | 278 | 0/0/3 | 200 | 0.273 | 0 (errors 0) |
| lfu | 3 | 2489764 | 0.77x | - | - | 300 | 163 | 0/0/3 | 200 | 0.121 | 0 (errors 0) |

### pub0-onetime@0.9

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.9 phase=0s procs=4 dur=5s

| config | n | in msgs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2963858 | 1.00x | - | - | 300 | 177 | 0/0/3 | 200 | 0.012 | 0 (errors 0) |
| nocache | 3 | 4837847 | 1.63x | - | - | 139 | 393 | 3/0/0 | 92 | 0.000 | 0 (errors 0) |
| admit | 3 | 3370732 | 1.14x | - | - | 300 | 280 | 0/0/3 | 200 | 0.065 | 0 (errors 0) |
| lockfree | 3 | 2357513 | 0.80x | - | - | 300 | 162 | 0/0/3 | 200 | 0.012 | 0 (errors 0) |
| admit+lockfree | 3 | 3213347 | 1.08x | - | - | 300 | 275 | 0/0/3 | 200 | 0.065 | 0 (errors 0) |
| lfu | 3 | 2365307 | 0.80x | - | - | 300 | 162 | 0/0/3 | 200 | 0.013 | 0 (errors 0) |
