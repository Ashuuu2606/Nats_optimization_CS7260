# Part C: onetime

- Date: 2026-11-23 07:45 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_onetime_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh onetime` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_onetime_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_onetime_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### pub0-onetime@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5529197 [5501023, 5896714] | 1.00x | 1.00x [0.96, 1.04] | - | - | 709 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5555594 [5372837, 5901104] | 1.00x | 1.00x | - | - | 708 | 16.0 | 23 | 394 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3190915 [3130355, 3405520] | 0.58x | 0.57x [0.55, 0.61] | - | - | 1225 | 64.1 | 24 | 392 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| admit | 10 | 5490040 [5273687, 5691902] | 0.99x | 0.99x [0.95, 1.02] | - | - | 714 | 16.0 | 24 | 391 | 10/0/0 | 37 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 13359380 [13025042, 13527628] | 2.42x | 2.40x [2.32, 2.47] | - | - | 291 | 15.7 | 23 | 390 | 10/0/0 | 66 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 13390744 [13214696, 13460272] | 2.42x | 2.41x [2.33, 2.47] | - | - | 290 | 15.7 | 24 | 389 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| lfu | 10 | 13324422 [13198941, 13421642] | 2.41x | 2.40x [2.31, 2.46] | - | - | 291 | 15.7 | 23 | 388 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5506255 [5393394, 5780304] | 1.00x | 0.99x [0.96, 1.03] | - | - | 716 | 16.0 | 24 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5601500 [5368454, 5705522] | 1.01x | 1.01x [0.97, 1.04] | - | - | 701 | 16.0 | 24 | 391 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |

### pub0-onetime@0.1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.1 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 2262375 [2259912, 2266762] | 1.00x | 1.01x [1.01, 1.02] | - | - | 549 | 25.6 | 23 | 124 | 0/0/10 | 200 | 0.803* | 0 (errors 0) |
| parta-off | 10 | 2232688 [2222512, 2238662] | 0.99x | 1.00x | - | - | 555 | 25.6 | 22 | 124 | 0/0/10 | 200 | 0.803 | 0 (errors 0) |
| nocache | 10 | 3337724 [3226825, 3421404] | 1.48x | 1.49x [1.47, 1.53] | - | - | 1168 | 64.0 | 24 | 391 | 10/0/0 | 76 | 0.000* | 0 (errors 0) |
| admit | 10 | 4466069 [4348051, 4596489] | 1.97x | 2.00x [1.95, 2.06] | - | - | 710 | 21.1 | 23 | 316 | 0/0/10 | 200 | 0.896 | 0 (errors 0) |
| lockfree | 10 | 2468070 [2452621, 2471135] | 1.09x | 1.11x [1.10, 1.11] | - | - | 536 | 37.5 | 23 | 132 | 0/0/10 | 200 | 0.804 | 0 (errors 0) |
| admit+lockfree | 10 | 7622411 [7551606, 7680612] | 3.37x | 3.41x [3.39, 3.43] | - | - | 393 | 20.2 | 23 | 300 | 0/0/10 | 200 | 0.896 | 0 (errors 0) |
| lfu | 10 | 2679897 [2669463, 2683688] | 1.18x | 1.20x [1.20, 1.20] | - | - | 511 | 34.4 | 25 | 137 | 0/0/10 | 200 | 0.851 | 0 (errors 0) |
| stock-noprobe | 10 | 2297585 [2290175, 2301124] | 1.02x | 1.03x [1.03, 1.03] | - | - | 534 | 25.5 | 24 | 123 | 0/0/10 | 0 | 0.803* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 2241856 [2238151, 2254469] | 0.99x | 1.00x [1.00, 1.01] | - | - | 551 | 25.6 | 24 | 123 | 0/0/10 | 200 | 0.803 | 0 (errors 0) |

### pub0-onetime@0.3

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.3 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1765001 [1760497, 1776323] | 1.00x | 1.02x [1.01, 1.02] | - | - | 678 | 41.7 | 25 | 120 | 0/0/10 | 200 | 0.469* | 0 (errors 0) |
| parta-off | 10 | 1734072 [1730596, 1751142] | 0.98x | 1.00x | - | - | 690 | 41.7 | 23 | 120 | 0/0/10 | 200 | 0.468 | 0 (errors 0) |
| nocache | 10 | 3280708 [3191924, 3495225] | 1.86x | 1.89x [1.84, 1.98] | - | - | 1190 | 64.0 | 24 | 391 | 10/0/0 | 76 | 0.000* | 0 (errors 0) |
| admit | 10 | 3305428 [3253023, 3378480] | 1.87x | 1.91x [1.88, 1.93] | - | - | 777 | 31.0 | 22 | 257 | 0/0/10 | 200 | 0.689 | 0 (errors 0) |
| lockfree | 10 | 1433753 [1429236, 1437820] | 0.81x | 0.83x [0.82, 0.83] | - | - | 843 | 78.2 | 23 | 121 | 0/0/10 | 200 | 0.469 | 0 (errors 0) |
| admit+lockfree | 10 | 4016945 [4008792, 4037890] | 2.28x | 2.32x [2.30, 2.33] | - | - | 580 | 29.8 | 22 | 233 | 0/0/10 | 200 | 0.689 | 0 (errors 0) |
| lfu | 10 | 1558114 [1542902, 1574779] | 0.88x | 0.90x [0.89, 0.91] | - | - | 785 | 72.7 | 24 | 122 | 0/0/10 | 200 | 0.573 | 0 (errors 0) |
| stock-noprobe | 10 | 1789145 [1786241, 1810917] | 1.01x | 1.03x [1.03, 1.04] | - | - | 659 | 41.5 | 25 | 118 | 0/0/10 | 0 | 0.469* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1748014 [1743593, 1751035] | 0.99x | 1.01x [1.00, 1.01] | - | - | 684 | 41.7 | 25 | 119 | 0/0/10 | 200 | 0.469 | 0 (errors 0) |

### pub0-onetime@0.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.5 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1552381 [1540223, 1555681] | 1.00x | 1.02x [1.01, 1.03] | - | - | 781 | 52.5 | 25 | 121 | 0/0/10 | 200 | 0.244* | 0 (errors 0) |
| parta-off | 10 | 1519905 [1514190, 1524683] | 0.98x | 1.00x | - | - | 793 | 52.5 | 24 | 120 | 0/0/10 | 200 | 0.244 | 0 (errors 0) |
| nocache | 10 | 3342064 [3131367, 3408468] | 2.15x | 2.20x [2.08, 2.24] | - | - | 1174 | 64.0 | 24 | 391 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| admit | 10 | 2678584 [2626919, 2700024] | 1.73x | 1.76x [1.73, 1.77] | - | - | 847 | 41.0 | 24 | 227 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| lockfree | 10 | 1182204 [1177894, 1188191] | 0.76x | 0.78x [0.77, 0.78] | - | - | 1016 | 106.2 | 24 | 120 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| admit+lockfree | 10 | 2848435 [2808246, 2865233] | 1.83x | 1.87x [1.86, 1.88] | - | - | 738 | 39.7 | 24 | 210 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| lfu | 10 | 1272668 [1243650, 1297618] | 0.82x | 0.84x [0.82, 0.85] | - | - | 957 | 103.5 | 23 | 122 | 0/0/10 | 200 | 0.354 | 0 (errors 0) |
| stock-noprobe | 10 | 1574476 [1570438, 1582326] | 1.01x | 1.04x [1.03, 1.04] | - | - | 759 | 52.3 | 25 | 119 | 0/0/10 | 0 | 0.244* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1533845 [1529197, 1546273] | 0.99x | 1.01x [1.01, 1.02] | - | - | 785 | 52.5 | 25 | 120 | 0/0/10 | 200 | 0.244 | 0 (errors 0) |

### pub0-onetime@0.7

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.7 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1426650 [1419066, 1446079] | 1.00x | 1.02x [1.01, 1.04] | - | - | 854 | 59.7 | 25 | 122 | 0/0/10 | 200 | 0.095* | 0 (errors 0) |
| parta-off | 10 | 1399111 [1381711, 1427920] | 0.98x | 1.00x | - | - | 871 | 59.7 | 24 | 122 | 0/0/10 | 200 | 0.094 | 0 (errors 0) |
| nocache | 10 | 3349945 [3194238, 3412780] | 2.35x | 2.39x [2.34, 2.44] | - | - | 1168 | 64.1 | 24 | 391 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| admit | 10 | 2204026 [2190855, 2243658] | 1.54x | 1.58x [1.55, 1.61] | - | - | 940 | 51.1 | 24 | 207 | 0/0/10 | 200 | 0.273 | 0 (errors 0) |
| lockfree | 10 | 1060459 [1053992, 1073513] | 0.74x | 0.76x [0.75, 0.77] | - | - | 1137 | 124.9 | 23 | 120 | 0/0/10 | 200 | 0.094 | 0 (errors 0) |
| admit+lockfree | 10 | 2222024 [2197302, 2230270] | 1.56x | 1.59x [1.57, 1.60] | - | - | 881 | 49.7 | 24 | 196 | 0/0/10 | 200 | 0.273 | 0 (errors 0) |
| lfu | 10 | 1083595 [1057865, 1108530] | 0.76x | 0.77x [0.75, 0.79] | - | - | 1128 | 136.6 | 23 | 122 | 0/0/10 | 200 | 0.121 | 0 (errors 0) |
| stock-noprobe | 10 | 1447139 [1443218, 1475433] | 1.01x | 1.03x [1.02, 1.05] | - | - | 830 | 59.5 | 25 | 120 | 0/0/10 | 0 | 0.094* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1423572 [1397593, 1430206] | 1.00x | 1.02x [1.00, 1.03] | - | - | 853 | 59.7 | 24 | 121 | 0/0/10 | 200 | 0.094 | 0 (errors 0) |

### pub0-onetime@0.9

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.9 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1382141 [1377282, 1392984] | 1.00x | 1.03x [1.01, 1.03] | - | - | 886 | 63.7 | 25 | 122 | 0/0/10 | 200 | 0.012* | 0 (errors 0) |
| parta-off | 10 | 1347042 [1342118, 1386035] | 0.97x | 1.00x | - | - | 907 | 63.7 | 24 | 122 | 0/0/10 | 200 | 0.012 | 0 (errors 0) |
| nocache | 10 | 3367337 [3318306, 3452189] | 2.44x | 2.50x [2.46, 2.54] | - | - | 1161 | 64.0 | 25 | 391 | 10/0/0 | 74 | 0.000* | 0 (errors 0) |
| admit | 10 | 1948206 [1928752, 1965418] | 1.41x | 1.45x [1.43, 1.45] | - | - | 985 | 61.1 | 24 | 191 | 0/0/10 | 200 | 0.065 | 0 (errors 0) |
| lockfree | 10 | 1016424 [1003711, 1021972] | 0.74x | 0.75x [0.74, 0.76] | - | - | 1187 | 135.4 | 24 | 121 | 0/0/10 | 200 | 0.012 | 0 (errors 0) |
| admit+lockfree | 10 | 1867972 [1847171, 1876311] | 1.35x | 1.39x [1.37, 1.39] | - | - | 997 | 59.5 | 23 | 186 | 0/0/10 | 200 | 0.065 | 0 (errors 0) |
| lfu | 10 | 1017470 [998748, 1037147] | 0.74x | 0.76x [0.74, 0.77] | - | - | 1200 | 151.8 | 24 | 122 | 0/0/10 | 200 | 0.013 | 0 (errors 0) |
| stock-noprobe | 10 | 1409748 [1397301, 1427948] | 1.02x | 1.05x [1.03, 1.05] | - | - | 860 | 63.5 | 24 | 121 | 0/0/10 | 0 | 0.012* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 3378644 [3225708, 3480135] | 2.44x | 2.51x [2.42, 2.58] | - | - | 1155 | 64.1 | 25 | 389 | 10/0/0 | 76 | 0.000 | 0 (errors 0) |
