# Part C: lockfree

- Date: 2026-11-23 06:25 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_lockfree_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh lockfree` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_lockfree_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_lockfree_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### rr

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 161461 [159322, 162664] | 1.00x | 1.01x [1.00, 1.02] | 758 | 1758 | 16252 | 770.4 | 23 | 263 | 0/0/10 | 200 | 0.150* | 0 (errors 0) |
| parta-off | 10 | 159771 [158721, 161587] | 0.99x | 1.00x | 767 | 1770 | 16348 | 773.8 | 24 | 261 | 0/0/10 | 200 | 0.151 | 0 (errors 0) |
| lockfree | 10 | 160415 [160090, 161155] | 0.99x | 1.00x [1.00, 1.01] | 765 | 1729 | 15866 | 692.7 | 24 | 255 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| nocache | 10 | 302403 [299809, 303883] | 1.87x | 1.89x [1.87, 1.91] | 385 | 1077 | 10343 | 737.6 | 25 | 312 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 295039 [293195, 295995] | 1.83x | 1.85x [1.83, 1.86] | 403 | 1043 | 10551 | 581.4 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 160041 [158139, 161112] | 0.99x | 1.00x [0.99, 1.01] | 764 | 1774 | 16314 | 773.6 | 25 | 261 | 0/0/10 | 200 | 0.151 | 0 (errors 0) |

### rr-wchurn1k

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 135695 [134959, 136139] | 1.00x | 1.00x [1.00, 1.01] | 897 | 2045 | 17743 | 847.0 | 24 | 241 | 0/0/10 | 2199 | 0.228* | 0 (errors 0) |
| parta-off | 10 | 135254 [134689, 135666] | 1.00x | 1.00x | 901 | 2046 | 17778 | 848.4 | 24 | 240 | 0/0/10 | 2199 | 0.228 | 0 (errors 0) |
| lockfree | 10 | 149635 [148768, 150617] | 1.10x | 1.11x [1.10, 1.11] | 812 | 1854 | 16267 | 712.1 | 24 | 243 | 0/0/10 | 2199 | 0.241 | 0 (errors 0) |
| nocache | 10 | 278461 [276646, 280186] | 2.05x | 2.06x [2.05, 2.07] | 402 | 1250 | 10860 | 882.8 | 24 | 303 | 0/0/10 | 2199 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 136731 [136130, 137572] | 1.01x | 1.01x [1.01, 1.02] | 892 | 2025 | 17646 | 846.0 | 24 | 241 | 0/0/10 | 2000 | 0.227* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 135186 [134833, 135637] | 1.00x | 1.00x [1.00, 1.00] | 900 | 2057 | 17736 | 848.4 | 25 | 240 | 0/0/10 | 2199 | 0.228 | 0 (errors 0) |

### rr-wchurn10k

traffic=reqrep conns=4 subs=0 wchurn=10000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 94191 [91118, 94554] | 1.00x | 1.00x [0.99, 1.02] | 1275 | 3109 | 21237 | 988.5 | 24 | 200 | 0/0/10 | 16169 | 0.233* | 0 (errors 0) |
| parta-off | 10 | 93767 [90334, 93950] | 1.00x | 1.00x | 1278 | 3116 | 21265 | 989.4 | 25 | 199 | 0/0/10 | 16286 | 0.233 | 0 (errors 0) |
| lockfree | 10 | 101148 [98676, 101418] | 1.07x | 1.08x [1.05, 1.10] | 1200 | 2904 | 19781 | 853.3 | 23 | 199 | 0/0/10 | 16414 | 0.241 | 0 (errors 0) |
| nocache | 10 | 152718 [149449, 154159] | 1.62x | 1.63x [1.60, 1.65] | 739 | 1884 | 14798 | 985.0 | 25 | 225 | 0/0/10 | 16772 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 95247 [92229, 95817] | 1.01x | 1.02x [1.00, 1.03] | 1262 | 3057 | 20988 | 983.1 | 24 | 200 | 0/0/10 | 15403 | 0.232* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 93903 [91196, 94355] | 1.00x | 1.00x [0.99, 1.02] | 1275 | 3121 | 21174 | 989.4 | 26 | 199 | 0/0/10 | 16206 | 0.233 | 0 (errors 0) |

### rr-lchurn10k

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 115694 [114918, 116400] | 1.00x | 1.00x [0.99, 1.00] | 1053 | 2266 | 18622 | 957.4 | 25 | 215 | 0/0/10 | 16207 | 0.233* | 0 (errors 0) |
| parta-off | 10 | 115814 [115400, 116903] | 1.00x | 1.00x | 1046 | 2269 | 18544 | 957.4 | 24 | 215 | 0/0/10 | 16136 | 0.233 | 0 (errors 0) |
| lockfree | 10 | 121761 [120977, 122298] | 1.05x | 1.05x [1.04, 1.06] | 986 | 2153 | 17547 | 824.4 | 25 | 214 | 0/0/10 | 16188 | 0.241 | 0 (errors 0) |
| nocache | 10 | 154432 [150332, 155274] | 1.33x | 1.33x [1.30, 1.34] | 725 | 1869 | 14695 | 974.6 | 24 | 226 | 0/0/10 | 16891 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 116682 [116041, 117440] | 1.01x | 1.01x [1.00, 1.01] | 1032 | 2232 | 18516 | 950.3 | 25 | 216 | 0/0/10 | 15230 | 0.232* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 115593 [114922, 116678] | 1.00x | 1.00x [0.99, 1.00] | 1053 | 2290 | 18521 | 957.9 | 25 | 215 | 0/0/10 | 16335 | 0.233 | 0 (errors 0) |

### rr-cchurn500

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=500 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 158391 [157236, 159954] | 1.00x | 1.01x [1.00, 1.02] | 765 | 1893 | 16622 | 892.9 | 31 | 263 | 0/0/10 | 2182 | 0.155* | 0 (errors 0) |
| parta-off | 10 | 156390 [154709, 157543] | 0.99x | 1.00x | 775 | 1900 | 16757 | 896.2 | 30 | 261 | 0/0/10 | 2183 | 0.156 | 0 (errors 0) |
| lockfree | 10 | 158045 [157726, 158345] | 1.00x | 1.01x [1.00, 1.02] | 768 | 1863 | 16302 | 810.9 | 30 | 258 | 0/0/10 | 2182 | 0.230 | 0 (errors 0) |
| nocache | 10 | 301855 [299698, 303019] | 1.91x | 1.93x [1.91, 1.95] | 385 | 1141 | 10449 | 801.9 | 32 | 315 | 0/0/10 | 2182 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 176697 [176256, 178363] | 1.12x | 1.13x [1.12, 1.14] | 677 | 1749 | 15421 | 795.1 | 31 | 273 | 0/0/10 | 1984 | 0.112* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 156186 [155081, 157019] | 0.99x | 1.00x [0.99, 1.01] | 777 | 1924 | 16697 | 896.4 | 32 | 261 | 0/0/10 | 2182 | 0.157 | 0 (errors 0) |

### rr-oldreq

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 88492 [88165, 88884] | 1.00x | 1.02x [1.01, 1.02] | 1418 | 2779 | 27635 | 1975.9 | 24 | 245 | 0/0/10 | 177160 | 0.500* | 0 (errors 0) |
| parta-off | 10 | 87042 [86804, 87471] | 0.98x | 1.00x | 1441 | 2827 | 27877 | 1976.6 | 24 | 243 | 0/0/10 | 174257 | 0.500 | 0 (errors 0) |
| lockfree | 10 | 107295 [106494, 107679] | 1.21x | 1.23x [1.23, 1.24] | 1161 | 2381 | 24572 | 1446.2 | 23 | 264 | 0/0/10 | 214759 | 0.500 | 0 (errors 0) |
| nocache | 10 | 86739 [86276, 86926] | 0.98x | 1.00x [0.99, 1.00] | 1447 | 2804 | 27716 | 2070.3 | 25 | 240 | 0/0/10 | 173651 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 89939 [89525, 90368] | 1.02x | 1.03x [1.03, 1.04] | 1394 | 2732 | 27257 | 1973.2 | 24 | 245 | 0/0/10 | 179853 | 0.500* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 87462 [86856, 87943] | 0.99x | 1.00x [1.00, 1.01] | 1437 | 2821 | 27796 | 1976.5 | 24 | 243 | 0/0/10 | 175107 | 0.500 | 0 (errors 0) |

### pub-nosub

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5492318 [5249711, 5899564] | 1.00x | 1.02x [0.98, 1.09] | - | - | 716 | 16.0 | 24 | 393 | 10/0/0 | 39 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5384437 [5349169, 5637701] | 0.98x | 1.00x | - | - | 727 | 16.0 | 24 | 392 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 13279050 [12776117, 13407156] | 2.42x | 2.47x [2.37, 2.50] | - | - | 292 | 15.7 | 23 | 389 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3344842 [3321464, 3457130] | 0.61x | 0.62x [0.60, 0.64] | - | - | 1169 | 64.0 | 25 | 391 | 10/0/0 | 77 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 5353047 [5258438, 5448218] | 0.97x | 0.99x [0.96, 1.01] | - | - | 739 | 16.0 | 24 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5679523 [5371317, 5922766] | 1.03x | 1.05x [1.00, 1.07] | - | - | 689 | 16.0 | 24 | 392 | 10/0/0 | 39 | 1.000 | 0 (errors 0) |

### pub-nosub-lchurn10k

traffic=pub conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5330316 [5098357, 5469673] | 1.00x | 0.99x [0.92, 1.04] | - | - | 709 | 17.1 | 25 | 378 | 10/0/0 | 9439 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5361923 [5138866, 5687016] | 1.01x | 1.00x | - | - | 703 | 17.0 | 24 | 378 | 10/0/0 | 9471 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 13516140 [13441563, 13609860] | 2.54x | 2.52x [2.38, 2.61] | - | - | 287 | 15.5 | 23 | 388 | 10/0/0 | 8237 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3248834 [3062224, 3318897] | 0.61x | 0.61x [0.56, 0.63] | - | - | 1155 | 65.8 | 24 | 377 | 10/0/0 | 10277 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 5254863 [5132679, 5495897] | 0.99x | 0.98x [0.92, 1.02] | - | - | 723 | 16.9 | 25 | 381 | 10/0/0 | 8931 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5322089 [5195426, 5438160] | 1.00x | 0.99x [0.93, 1.04] | - | - | 708 | 17.0 | 23 | 378 | 10/0/0 | 9517 | 1.000 | 0 (errors 0) |

### pub-8sub-lchurn10k

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1665238 [1653338, 1674994] | 1.00x | 0.99x [0.99, 1.00] | - | - | 2010 | 205.4 | 25 | 335 | 0/0/10 | 8277 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1675474 [1653882, 1688423] | 1.01x | 1.00x | - | - | 1997 | 204.6 | 24 | 335 | 0/0/10 | 8144 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 2094492 [2052046, 2106614] | 1.26x | 1.25x [1.24, 1.26] | - | - | 1621 | 137.3 | 24 | 339 | 0/0/10 | 8096 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1469216 [1459590, 1480447] | 0.88x | 0.88x [0.87, 0.89] | - | - | 2309 | 253.4 | 24 | 340 | 0/0/10 | 8360 | 0.000* | 0 (errors 0) |
| stock-noprobe | 10 | 1664120 [1645331, 1675244] | 1.00x | 0.99x [0.98, 1.00] | - | - | 2011 | 214.2 | 24 | 335 | 0/0/10 | 7894 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1696001 [1668471, 1706517] | 1.02x | 1.01x [1.00, 1.02] | - | - | 1979 | 204.6 | 25 | 336 | 0/0/10 | 8203 | 1.000 | 0 (errors 0) |
