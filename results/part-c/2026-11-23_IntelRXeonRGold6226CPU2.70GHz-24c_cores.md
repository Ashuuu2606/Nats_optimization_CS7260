# Part C: cores

- Date: 2026-11-23 09:28 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_cores_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh cores` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_cores_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_cores_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### rr-cores@1

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 144654 [144293, 144907] | 1.00x | 0.99x [0.99, 1.00] | 812 | 2333 | 5858 | 789.6 | 24 | 85 | 0/0/10 | 200 | 0.166* | 0 (errors 0) |
| parta-off | 10 | 145620 [145405, 146245] | 1.01x | 1.00x | 805 | 2330 | 5797 | 789.4 | 23 | 85 | 0/0/10 | 200 | 0.166 | 0 (errors 0) |
| nocache | 10 | 150199 [149489, 150656] | 1.04x | 1.03x [1.03, 1.03] | 784 | 2248 | 5609 | 813.7 | 24 | 84 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 149346 [149077, 150410] | 1.03x | 1.03x [1.02, 1.03] | 800 | 2183 | 5620 | 685.3 | 24 | 84 | 0/0/10 | 200 | 0.242 | 0 (errors 0) |
| stock-noprobe | 10 | 162838 [162606, 163885] | 1.13x | 1.12x [1.11, 1.13] | 736 | 1975 | 5082 | 566.2 | 24 | 83 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 145664 [145284, 146150] | 1.01x | 1.00x [1.00, 1.00] | 805 | 2323 | 5800 | 789.8 | 24 | 85 | 0/0/10 | 200 | 0.165 | 0 (errors 0) |

### pub0-cores@1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 3226314 [3188057, 3245204] | 1.00x | 1.01x [1.01, 1.02] | - | - | 307 | 16.0 | 23 | 99 | 10/0/0 | 4 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 3185589 [3167751, 3192508] | 0.99x | 1.00x | - | - | 310 | 16.0 | 23 | 99 | 10/0/0 | 4 | 1.000 | 0 (errors 0) |
| nocache | 10 | 2168712 [2158292, 2183364] | 0.67x | 0.68x [0.68, 0.68] | - | - | 457 | 64.2 | 24 | 99 | 10/0/0 | 5 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 3305291 [3294816, 3312941] | 1.02x | 1.04x [1.03, 1.04] | - | - | 300 | 15.9 | 23 | 99 | 10/0/0 | 4 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 3217727 [3195929, 3234579] | 1.00x | 1.01x [1.01, 1.02] | - | - | 308 | 16.0 | 24 | 99 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 3221861 [3178317, 3230268] | 1.00x | 1.01x [1.01, 1.02] | - | - | 307 | 16.0 | 24 | 99 | 10/0/0 | 4 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@1

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=1 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1483443 [1469868, 1497234] | 1.00x | 0.99x [0.98, 1.00] | - | - | 665 | 154.4 | 36 | 99 | 10/0/0 | 8688 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1497952 [1487266, 1509267] | 1.01x | 1.00x | - | - | 658 | 153.3 | 34 | 98 | 10/0/0 | 8786 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1468249 [1460201, 1480288] | 0.99x | 0.98x [0.98, 0.99] | - | - | 675 | 155.5 | 35 | 100 | 10/0/0 | 8840 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1484702 [1479931, 1502371] | 1.00x | 0.99x [0.99, 1.00] | - | - | 660 | 152.6 | 34 | 98 | 10/0/0 | 8773 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1486375 [1469735, 1500593] | 1.00x | 0.99x [0.98, 1.00] | - | - | 665 | 154.3 | 34 | 98 | 10/0/0 | 8566 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1505494 [1493645, 1515612] | 1.01x | 1.01x [1.00, 1.01] | - | - | 652 | 152.3 | 34 | 98 | 10/0/0 | 8702 | 1.000 | 0 (errors 0) |

### rr-cores@2

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 153994 [153218, 155051] | 1.00x | 1.00x [0.99, 1.00] | 766 | 2057 | 9255 | 790.9 | 24 | 142 | 0/0/10 | 200 | 0.158* | 0 (errors 0) |
| parta-off | 10 | 154256 [153629, 154939] | 1.00x | 1.00x | 765 | 2064 | 9133 | 790.7 | 24 | 141 | 0/0/10 | 200 | 0.158 | 0 (errors 0) |
| nocache | 10 | 200183 [199191, 201876] | 1.30x | 1.30x [1.29, 1.31] | 572 | 1599 | 7384 | 788.1 | 24 | 148 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 161478 [160520, 161978] | 1.05x | 1.05x [1.04, 1.05] | 734 | 1943 | 8614 | 697.1 | 23 | 139 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| stock-noprobe | 10 | 212973 [212127, 214171] | 1.38x | 1.38x [1.37, 1.39] | 545 | 1464 | 6966 | 590.7 | 25 | 148 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 154261 [153384, 155385] | 1.00x | 1.00x [0.99, 1.01] | 764 | 2053 | 9171 | 790.8 | 25 | 141 | 0/0/10 | 200 | 0.158 | 0 (errors 0) |

### pub0-cores@2

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 4343665 [4190391, 4595232] | 1.00x | 0.98x [0.94, 1.02] | - | - | 456 | 16.0 | 23 | 197 | 10/0/0 | 10 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4440748 [4268762, 4531705] | 1.02x | 1.00x | - | - | 448 | 16.1 | 23 | 198 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3083036 [2987077, 3249589] | 0.71x | 0.69x [0.67, 0.72] | - | - | 638 | 63.9 | 24 | 197 | 10/0/0 | 15 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 6407383 [6337700, 6480285] | 1.48x | 1.44x [1.41, 1.48] | - | - | 304 | 15.8 | 22 | 194 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 4304959 [4182064, 4764688] | 0.99x | 0.97x [0.93, 1.04] | - | - | 453 | 16.0 | 24 | 197 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 4377146 [4310864, 4568822] | 1.01x | 0.99x [0.96, 1.02] | - | - | 449 | 16.0 | 24 | 197 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@2

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=2 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1330465 [1314815, 1339856] | 1.00x | 0.99x [0.98, 1.00] | - | - | 1313 | 206.5 | 25 | 175 | 0/0/10 | 8676 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1345558 [1323573, 1356367] | 1.01x | 1.00x | - | - | 1295 | 204.4 | 24 | 174 | 0/0/10 | 8656 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1183381 [1164868, 1191833] | 0.89x | 0.88x [0.87, 0.89] | - | - | 1496 | 241.5 | 24 | 178 | 0/0/10 | 8787 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1738877 [1723238, 1756998] | 1.31x | 1.29x [1.28, 1.31] | - | - | 1021 | 141.3 | 24 | 178 | 0/0/10 | 8357 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1364119 [1345101, 1373743] | 1.03x | 1.01x [1.00, 1.03] | - | - | 1287 | 208.8 | 24 | 176 | 0/0/10 | 8244 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1350785 [1338687, 1366192] | 1.02x | 1.00x [0.99, 1.02] | - | - | 1291 | 204.5 | 25 | 174 | 0/0/10 | 8666 | 1.000 | 0 (errors 0) |

### rr-cores@4

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 158482 [156696, 159498] | 1.00x | 1.00x [0.99, 1.01] | 772 | 1781 | 16523 | 774.3 | 25 | 263 | 0/0/10 | 200 | 0.151* | 0 (errors 0) |
| parta-off | 10 | 158049 [156463, 158917] | 1.00x | 1.00x | 774 | 1783 | 16533 | 775.3 | 24 | 261 | 0/0/10 | 200 | 0.152 | 0 (errors 0) |
| nocache | 10 | 298094 [296738, 299511] | 1.88x | 1.89x [1.88, 1.90] | 391 | 1083 | 10460 | 739.1 | 25 | 312 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 158723 [158155, 159473] | 1.00x | 1.00x [1.00, 1.01] | 774 | 1748 | 16035 | 692.0 | 25 | 255 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| stock-noprobe | 10 | 291754 [288885, 293106] | 1.84x | 1.85x [1.83, 1.86] | 408 | 1051 | 10675 | 581.6 | 25 | 311 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 157742 [155633, 159169] | 1.00x | 1.00x [0.99, 1.01] | 777 | 1781 | 16534 | 775.5 | 24 | 261 | 0/0/10 | 200 | 0.152 | 0 (errors 0) |

### pub0-cores@4

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5447309 [5249159, 5613785] | 1.00x | 0.99x [0.96, 1.01] | - | - | 718 | 16.0 | 25 | 392 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5510557 [5338026, 5662887] | 1.01x | 1.00x | - | - | 711 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3338438 [3219801, 3407320] | 0.61x | 0.61x [0.58, 0.61] | - | - | 1175 | 64.1 | 24 | 392 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13280210 [12570015, 13374359] | 2.44x | 2.41x [2.28, 2.44] | - | - | 292 | 15.7 | 24 | 389 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5445760 [5369078, 5778467] | 1.00x | 0.99x [0.97, 1.03] | - | - | 723 | 16.0 | 25 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5502273 [5399735, 5718083] | 1.01x | 1.00x [0.98, 1.03] | - | - | 716 | 16.0 | 24 | 392 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@4

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1634185 [1596729, 1645668] | 1.00x | 0.99x [0.98, 1.00] | - | - | 2048 | 206.7 | 24 | 335 | 0/0/10 | 8118 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1654113 [1628045, 1672176] | 1.01x | 1.00x | - | - | 2027 | 205.2 | 24 | 335 | 0/0/10 | 8123 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1440653 [1436102, 1446555] | 0.88x | 0.87x [0.86, 0.88] | - | - | 2353 | 255.2 | 24 | 340 | 0/0/10 | 8241 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2052165 [2001610, 2060250] | 1.26x | 1.24x [1.22, 1.25] | - | - | 1656 | 137.2 | 24 | 340 | 0/0/10 | 8005 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1632881 [1606182, 1646906] | 1.00x | 0.99x [0.98, 1.00] | - | - | 2055 | 213.4 | 23 | 336 | 0/0/10 | 7844 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1655151 [1632600, 1672435] | 1.01x | 1.00x [0.99, 1.01] | - | - | 2024 | 204.9 | 24 | 335 | 0/0/10 | 8187 | 1.000 | 0 (errors 0) |

### rr-cores@8

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 162068 [160536, 162868] | 1.00x | 1.00x [1.00, 1.01] | 752 | 1816 | 21985 | 764.1 | 25 | 356 | 0/0/10 | 200 | 0.149* | 0 (errors 0) |
| parta-off | 10 | 161388 [160195, 162161] | 1.00x | 1.00x | 754 | 1828 | 21989 | 765.3 | 24 | 355 | 0/0/10 | 200 | 0.149 | 0 (errors 0) |
| nocache | 10 | 334980 [332188, 336308] | 2.07x | 2.08x [2.06, 2.09] | 356 | 860 | 15111 | 728.9 | 24 | 506 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 157500 [156270, 158941] | 0.97x | 0.98x [0.97, 0.98] | 785 | 1726 | 21465 | 687.4 | 24 | 339 | 0/0/10 | 200 | 0.240 | 0 (errors 0) |
| stock-noprobe | 10 | 312557 [310453, 313512] | 1.93x | 1.94x [1.93, 1.95] | 385 | 920 | 15660 | 578.4 | 27 | 490 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 161025 [159566, 161834] | 0.99x | 1.00x [0.99, 1.00] | 757 | 1825 | 21990 | 766.0 | 25 | 354 | 0/0/10 | 200 | 0.150 | 0 (errors 0) |

### pub0-cores@8

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5593480 [5395595, 5772248] | 1.00x | 1.00x [0.97, 1.04] | - | - | 716 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5574113 [5375299, 5682268] | 1.00x | 1.00x | - | - | 718 | 16.1 | 23 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3335983 [3171363, 3403952] | 0.60x | 0.60x [0.58, 0.62] | - | - | 1220 | 64.1 | 24 | 407 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 14202226 [13708016, 14259794] | 2.54x | 2.55x [2.50, 2.62] | - | - | 287 | 15.2 | 24 | 408 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5591429 [5414312, 5706960] | 1.00x | 1.00x [0.97, 1.04] | - | - | 718 | 16.0 | 25 | 401 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5493081 [5382639, 5649680] | 0.98x | 0.99x [0.96, 1.03] | - | - | 729 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |

### pub8-lchurn10k-cores@8

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1739608 [1716361, 1748410] | 1.00x | 1.00x [0.98, 1.01] | - | - | 3196 | 230.9 | 24 | 558 | 0/0/10 | 7989 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1739771 [1715080, 1753713] | 1.00x | 1.00x | - | - | 3192 | 231.2 | 23 | 556 | 0/0/10 | 7990 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1526132 [1515497, 1537399] | 0.88x | 0.88x [0.87, 0.88] | - | - | 3581 | 280.5 | 24 | 547 | 0/0/10 | 8024 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2362778 [2314848, 2386643] | 1.36x | 1.36x [1.34, 1.37] | - | - | 2545 | 137.3 | 25 | 601 | 0/0/10 | 7796 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1769131 [1750692, 1790116] | 1.02x | 1.02x [1.01, 1.03] | - | - | 3161 | 228.8 | 24 | 560 | 0/0/10 | 7509 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1744115 [1720127, 1761383] | 1.00x | 1.00x [0.99, 1.01] | - | - | 3185 | 231.2 | 24 | 555 | 0/0/10 | 8097 | 1.000 | 0 (errors 0) |
