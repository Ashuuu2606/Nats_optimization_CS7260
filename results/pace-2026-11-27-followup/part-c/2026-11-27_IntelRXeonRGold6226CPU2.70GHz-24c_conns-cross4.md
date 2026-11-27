# Part C: conns (cross4)

- Date: 2026-11-27 09:37 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-03-007-23-2, Slurm job 7376550 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-cross4_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr TAG=cross4 CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh conns` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-3 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-cross4_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-cross4_calibration.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-cross4_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### pub0-conns@4

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5497947 [5290338, 5787020] | 1.00x | 1.27x [1.19, 1.32] | - | - | 715 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4337867 [4252991, 4599322] | 0.79x | 1.00x | - | - | 904 | 16.0 | 23 | 394 | 10/0/0 | 37 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3255011 [3170506, 3361902] | 0.59x | 0.75x [0.71, 0.77] | - | - | 1204 | 64.0 | 24 | 392 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13535466 [13254940, 13653617] | 2.46x | 3.12x [2.95, 3.17] | - | - | 288 | 15.7 | 24 | 389 | 10/0/0 | 67 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13302346 [13231258, 13446554] | 2.42x | 3.07x [2.90, 3.12] | - | - | 291 | 15.7 | 24 | 388 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5636716 [5373380, 5700964] | 1.03x | 1.30x [1.22, 1.32] | - | - | 698 | 16.0 | 23 | 394 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3436869 [3342176, 3530752] | 0.63x | 0.79x [0.75, 0.81] | - | - | 1138 | 64.0 | 23 | 391 | 10/0/0 | 77 | 0.000 | 0 (errors 0) |
| policy | 10 | 4358213 [4251133, 4585533] | 0.79x | 1.00x [0.95, 1.03] | - | - | 905 | 16.0 | 24 | 393 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5497947 | 5636716 | 1.03x [0.97, 1.05] |

### pub8-lchurn10k-conns@4

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1471992 [1441810, 1522367] | 1.00x | 1.00x [0.97, 1.02] | - | - | 2221 | 192.2 | 24 | 327 | 0/0/10 | 15169 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1476124 [1440419, 1510725] | 1.00x | 1.00x | - | - | 2221 | 190.1 | 25 | 328 | 0/0/10 | 15130 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1372392 [1355786, 1423221] | 0.93x | 0.93x [0.91, 0.96] | - | - | 2410 | 226.2 | 24 | 331 | 0/0/10 | 15363 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1969394 [1931410, 2017236] | 1.34x | 1.33x [1.30, 1.37] | - | - | 1747 | 139.5 | 24 | 344 | 0/0/10 | 14875 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1954100 [1914832, 2024263] | 1.33x | 1.32x [1.29, 1.37] | - | - | 1758 | 139.4 | 25 | 344 | 0/0/10 | 15020 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1494994 [1474117, 1537034] | 1.02x | 1.01x [0.99, 1.04] | - | - | 2194 | 193.4 | 23 | 329 | 0/0/10 | 14965 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1373004 [1344477, 1411355] | 0.93x | 0.93x [0.90, 0.96] | - | - | 2406 | 224.8 | 23 | 331 | 0/0/10 | 15329 | 0.000 | 0 (errors 0) |
| policy | 10 | 1477360 [1438318, 1518216] | 1.00x | 1.00x [0.97, 1.03] | - | - | 2224 | 190.5 | 24 | 328 | 0/0/10 | 15152 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1471992 | 1494994 | 1.02x [0.99, 1.05] |

### rr-conns@4

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 154260 [152264, 157110] | 1.00x | 1.06x [1.04, 1.08] | 796 | 1828 | 17002 | 778.1 | 24 | 262 | 0/0/10 | 200 | 0.153* | 0 (errors 0) |
| parta-off | 10 | 146041 [144611, 148316] | 0.95x | 1.00x | 842 | 1898 | 17692 | 787.3 | 24 | 257 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| nocache | 10 | 296997 [293508, 300792] | 1.93x | 2.03x [2.00, 2.06] | 393 | 1099 | 10552 | 739.0 | 24 | 313 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 149947 [148580, 152159] | 0.97x | 1.03x [1.01, 1.04] | 820 | 1829 | 16891 | 692.3 | 25 | 253 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 300369 [297259, 304515] | 1.95x | 2.06x [2.02, 2.08] | 385 | 1120 | 10206 | 569.8 | 24 | 306 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 287312 [284525, 291583] | 1.86x | 1.97x [1.94, 2.00] | 416 | 1065 | 10878 | 580.5 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 296714 [291639, 300647] | 1.92x | 2.03x [2.00, 2.06] | 393 | 1097 | 10561 | 738.6 | 24 | 313 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 145039 [143069, 147200] | 0.94x | 0.99x [0.98, 1.00] | 852 | 1905 | 17665 | 789.2 | 24 | 256 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| parta-off-noprobe | 10 | 283486 [281746, 288472] | 1.84x | 1.94x [1.92, 1.98] | 422 | 1065 | 11010 | 579.5 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 318173 [314620, 325081] | 2.06x | 2.18x [2.15, 2.22] | 373 | 999 | 9740 | 596.3 | 25 | 310 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 263317 [260635, 266450] | 1.71x | 1.80x [1.78, 1.83] | 452 | 1155 | 11665 | 651.2 | 25 | 307 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 311059 [308861, 316505] | 2.02x | 2.13x [2.10, 2.17] | 382 | 1012 | 10008 | 598.8 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 317668 [314957, 323092] | 2.06x | 2.18x [2.14, 2.21] | 374 | 998 | 9769 | 596.0 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 317835 [314331, 323218] | 2.06x | 2.18x [2.15, 2.21] | 374 | 995 | 9754 | 596.3 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 154260 | 287312 | 1.86x [1.82, 1.90] |
| parta-off | 146041 | 283486 | 1.94x [1.92, 1.98] |
| nocache | 296997 | 318173 | 1.07x [1.06, 1.09] |
| lockfree | 149947 | 263317 | 1.76x [1.73, 1.78] |
| admit+trie+selrb+lockfree+optstore | 300369 | 311059 | 1.04x [1.02, 1.06] |
| parta-nocache | 296714 | 317668 | 1.07x [1.06, 1.09] |
| policy | 145039 | 317835 | 2.19x [2.17, 2.23] |

### pub0-conns@8

traffic=pub conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5571750 [5431123, 5769180] | 1.00x | 1.25x [1.20, 1.29] | - | - | 709 | 16.0 | 24 | 394 | 10/0/0 | 21 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4473306 [4359688, 4641569] | 0.80x | 1.00x | - | - | 882 | 16.0 | 24 | 392 | 10/0/0 | 18 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3237096 [3163617, 3368841] | 0.58x | 0.72x [0.70, 0.75] | - | - | 1210 | 63.9 | 23 | 393 | 10/0/0 | 47 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13568706 [13356456, 13625885] | 2.44x | 3.03x [2.93, 3.10] | - | - | 287 | 15.6 | 24 | 388 | 10/0/0 | 42 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13457052 [13380742, 13573929] | 2.42x | 3.01x [2.91, 3.08] | - | - | 288 | 15.6 | 24 | 388 | 10/0/0 | 43 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5468622 [5337920, 5783658] | 0.98x | 1.22x [1.18, 1.28] | - | - | 721 | 16.0 | 23 | 393 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3548207 [3317789, 3597361] | 0.64x | 0.79x [0.75, 0.81] | - | - | 1109 | 64.0 | 24 | 392 | 10/0/0 | 50 | 0.000 | 0 (errors 0) |
| policy | 10 | 4448496 [4433915, 4654423] | 0.80x | 0.99x [0.96, 1.04] | - | - | 880 | 16.0 | 24 | 393 | 10/0/0 | 19 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5571750 | 5468622 | 0.98x [0.95, 1.03] |

### pub8-lchurn10k-conns@8

traffic=pub conns=8 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1518789 [1493544, 1547779] | 1.00x | 1.01x [0.98, 1.03] | - | - | 2242 | 219.6 | 24 | 339 | 0/0/10 | 16153 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1510740 [1479667, 1527028] | 0.99x | 1.00x | - | - | 2254 | 218.2 | 24 | 340 | 0/0/10 | 16010 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1370846 [1354011, 1398007] | 0.90x | 0.91x [0.90, 0.93] | - | - | 2506 | 267.3 | 24 | 344 | 0/0/10 | 16243 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2219869 [2185274, 2273880] | 1.46x | 1.47x [1.45, 1.51] | - | - | 1604 | 138.9 | 24 | 356 | 0/0/10 | 15813 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2217748 [2186273, 2264164] | 1.46x | 1.47x [1.45, 1.51] | - | - | 1601 | 138.9 | 25 | 355 | 0/0/10 | 15853 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1541994 [1530055, 1590397] | 1.02x | 1.02x [1.01, 1.05] | - | - | 2206 | 222.0 | 24 | 341 | 0/0/10 | 15601 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1351555 [1337168, 1369423] | 0.89x | 0.89x [0.88, 0.91] | - | - | 2546 | 265.3 | 24 | 344 | 0/0/10 | 16064 | 0.000 | 0 (errors 0) |
| policy | 10 | 1490705 [1481855, 1525472] | 0.98x | 0.99x [0.98, 1.01] | - | - | 2272 | 217.5 | 25 | 339 | 0/0/10 | 16202 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1518789 | 1541994 | 1.02x [1.00, 1.04] |

### rr-conns@8

traffic=reqrep conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 139637 [138518, 142249] | 1.00x | 1.06x [1.04, 1.07] | 1782 | 3798 | 18918 | 796.6 | 25 | 265 | 0/0/10 | 200 | 0.196* | 0 (errors 0) |
| parta-off | 10 | 132326 [131008, 134261] | 0.95x | 1.00x | 1889 | 3927 | 19714 | 804.2 | 25 | 260 | 0/0/10 | 200 | 0.198 | 0 (errors 0) |
| nocache | 10 | 345279 [342202, 349702] | 2.47x | 2.61x [2.57, 2.64] | 656 | 1911 | 9418 | 780.9 | 24 | 324 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 144810 [143954, 147276] | 1.04x | 1.09x [1.08, 1.11] | 1725 | 3625 | 18026 | 681.8 | 25 | 261 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 338949 [336530, 345776] | 2.43x | 2.56x [2.53, 2.60] | 656 | 2144 | 9251 | 570.8 | 24 | 314 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 313791 [312077, 319777] | 2.25x | 2.37x [2.34, 2.41] | 764 | 1953 | 10171 | 570.0 | 26 | 320 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 343351 [339444, 349246] | 2.46x | 2.59x [2.55, 2.64] | 661 | 1898 | 9436 | 781.0 | 24 | 325 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 130726 [129667, 132640] | 0.94x | 0.99x [0.97, 1.00] | 1913 | 4013 | 19817 | 806.8 | 25 | 259 | 0/0/10 | 200 | 0.198 | 0 (errors 0) |
| parta-off-noprobe | 10 | 309486 [306773, 314342] | 2.22x | 2.34x [2.30, 2.38] | 778 | 1969 | 10381 | 569.4 | 26 | 320 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 389220 [387131, 396674] | 2.79x | 2.94x [2.90, 3.00] | 599 | 1680 | 8308 | 597.5 | 25 | 323 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 282597 [281082, 286814] | 2.02x | 2.14x [2.11, 2.17] | 854 | 2114 | 11136 | 640.4 | 26 | 316 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 368201 [365559, 375827] | 2.64x | 2.78x [2.74, 2.83] | 635 | 1729 | 8737 | 594.6 | 25 | 323 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 387705 [385689, 397192] | 2.78x | 2.93x [2.89, 2.99] | 601 | 1694 | 8319 | 597.7 | 26 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 387086 [383845, 395941] | 2.77x | 2.93x [2.89, 2.98] | 602 | 1689 | 8362 | 597.4 | 26 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 139637 | 313791 | 2.25x [2.21, 2.28] |
| parta-off | 132326 | 309486 | 2.34x [2.30, 2.38] |
| nocache | 345279 | 389220 | 1.13x [1.12, 1.15] |
| lockfree | 144810 | 282597 | 1.95x [1.92, 1.98] |
| admit+trie+selrb+lockfree+optstore | 338949 | 368201 | 1.09x [1.07, 1.11] |
| parta-nocache | 343351 | 387705 | 1.13x [1.11, 1.15] |
| policy | 130726 | 387086 | 2.96x [2.92, 3.01] |

### pub0-conns@16

traffic=pub conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5481219 [5269480, 5829107] | 1.00x | 1.24x [1.20, 1.31] | - | - | 713 | 15.9 | 24 | 392 | 10/0/0 | 11 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4425437 [4355324, 4601796] | 0.81x | 1.00x | - | - | 889 | 16.0 | 24 | 394 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3280081 [3153111, 3432058] | 0.60x | 0.74x [0.71, 0.78] | - | - | 1194 | 63.8 | 24 | 391 | 10/0/0 | 23 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13438468 [13417888, 13535083] | 2.45x | 3.04x [2.95, 3.08] | - | - | 288 | 15.6 | 23 | 387 | 10/0/0 | 24 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13533231 [13304313, 13584034] | 2.47x | 3.06x [2.97, 3.10] | - | - | 288 | 15.6 | 25 | 388 | 10/0/0 | 26 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5439200 [5328987, 5803054] | 0.99x | 1.23x [1.19, 1.31] | - | - | 725 | 16.0 | 25 | 396 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3511698 [3308740, 3571238] | 0.64x | 0.79x [0.75, 0.81] | - | - | 1113 | 63.8 | 24 | 391 | 10/0/0 | 26 | 0.000 | 0 (errors 0) |
| policy | 10 | 4457447 [4326342, 4615058] | 0.81x | 1.01x [0.97, 1.04] | - | - | 886 | 16.0 | 24 | 393 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5481219 | 5439200 | 0.99x [0.93, 1.06] |

### pub8-lchurn10k-conns@16

traffic=pub conns=16 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1470859 [1463238, 1503798] | 1.00x | 1.01x [1.00, 1.03] | - | - | 2340 | 236.5 | 25 | 344 | 0/0/10 | 18490 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1453344 [1441625, 1482559] | 0.99x | 1.00x | - | - | 2370 | 235.4 | 26 | 344 | 0/0/10 | 18484 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1309470 [1288642, 1322805] | 0.89x | 0.90x [0.89, 0.91] | - | - | 2663 | 284.7 | 26 | 348 | 0/0/10 | 18609 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2235938 [2219450, 2258521] | 1.52x | 1.54x [1.52, 1.56] | - | - | 1582 | 141.5 | 26 | 354 | 0/0/10 | 18204 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2233490 [2224011, 2260241] | 1.52x | 1.54x [1.52, 1.55] | - | - | 1582 | 141.5 | 26 | 353 | 0/0/10 | 18304 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1498540 [1486638, 1511665] | 1.02x | 1.03x [1.02, 1.04] | - | - | 2302 | 237.1 | 25 | 344 | 0/0/10 | 17943 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1289616 [1281124, 1314270] | 0.88x | 0.89x [0.88, 0.90] | - | - | 2705 | 283.1 | 25 | 348 | 0/0/10 | 18589 | 0.000 | 0 (errors 0) |
| policy | 10 | 1465271 [1447633, 1485007] | 1.00x | 1.01x [0.99, 1.02] | - | - | 2348 | 235.4 | 26 | 344 | 0/0/10 | 18637 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1470859 | 1498540 | 1.02x [1.00, 1.03] |

### rr-conns@16

traffic=reqrep conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 130853 [129478, 132902] | 1.00x | 1.06x [1.05, 1.07] | 3860 | 7579 | 20294 | 810.3 | 25 | 265 | 0/0/10 | 200 | 0.218* | 0 (errors 0) |
| parta-off | 10 | 123807 [122705, 125630] | 0.95x | 1.00x | 4077 | 8011 | 21108 | 817.4 | 25 | 261 | 0/0/10 | 200 | 0.220 | 0 (errors 0) |
| nocache | 10 | 369017 [367390, 375100] | 2.82x | 2.98x [2.95, 3.02] | 1241 | 3185 | 9007 | 788.0 | 24 | 332 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 138160 [137413, 141040] | 1.06x | 1.12x [1.10, 1.14] | 3640 | 7252 | 19300 | 675.3 | 25 | 267 | 0/0/10 | 200 | 0.242 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 343202 [340576, 349523] | 2.62x | 2.77x [2.74, 2.81] | 1302 | 4223 | 9260 | 558.8 | 25 | 318 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 321129 [317902, 325497] | 2.45x | 2.59x [2.56, 2.62] | 1512 | 3698 | 10068 | 559.7 | 27 | 323 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 367584 [364395, 372481] | 2.81x | 2.97x [2.93, 3.01] | 1245 | 3184 | 9040 | 786.9 | 24 | 332 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 122199 [121374, 124662] | 0.93x | 0.99x [0.98, 1.00] | 4135 | 8113 | 21304 | 819.1 | 25 | 260 | 0/0/10 | 200 | 0.220 | 0 (errors 0) |
| parta-off-noprobe | 10 | 316840 [315259, 321852] | 2.42x | 2.56x [2.53, 2.59] | 1529 | 3723 | 10222 | 559.0 | 27 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 427975 [425675, 436031] | 3.27x | 3.46x [3.42, 3.50] | 1074 | 3001 | 7679 | 593.7 | 28 | 329 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 288850 [286593, 292330] | 2.21x | 2.33x [2.31, 2.36] | 1692 | 4007 | 11156 | 628.8 | 27 | 322 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 380321 [376398, 385332] | 2.91x | 3.07x [3.03, 3.11] | 1226 | 3198 | 8606 | 582.0 | 27 | 327 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 426856 [422687, 431858] | 3.26x | 3.45x [3.41, 3.49] | 1078 | 3001 | 7700 | 593.4 | 27 | 329 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 425677 [421501, 432562] | 3.25x | 3.44x [3.39, 3.49] | 1078 | 3006 | 7743 | 593.0 | 28 | 329 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 130853 | 321129 | 2.45x [2.42, 2.48] |
| parta-off | 123807 | 316840 | 2.56x [2.53, 2.59] |
| nocache | 369017 | 427975 | 1.16x [1.15, 1.17] |
| lockfree | 138160 | 288850 | 2.09x [2.05, 2.11] |
| admit+trie+selrb+lockfree+optstore | 343202 | 380321 | 1.11x [1.09, 1.12] |
| parta-nocache | 367584 | 426856 | 1.16x [1.15, 1.17] |
| policy | 122199 | 425677 | 3.48x [3.42, 3.52] |
