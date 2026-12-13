# Part C: conns

- Date: 2026-11-27 07:09 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-03-007-23-1, Slurm job 7376549 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh conns` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns_calibration.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### pub0-conns@4

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5511447 [5443027, 5590262] | 1.00x | 1.24x [1.20, 1.26] | - | - | 727 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4457860 [4406933, 4557003] | 0.81x | 1.00x | - | - | 897 | 16.1 | 23 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3286992 [3254835, 3365961] | 0.60x | 0.74x [0.72, 0.75] | - | - | 1238 | 64.1 | 24 | 407 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 14362156 [14229576, 14425767] | 2.61x | 3.22x [3.15, 3.26] | - | - | 284 | 15.2 | 23 | 408 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 14325300 [13955181, 14377395] | 2.60x | 3.21x [3.14, 3.25] | - | - | 285 | 15.3 | 25 | 409 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5551859 [5513901, 5687420] | 1.01x | 1.25x [1.22, 1.26] | - | - | 723 | 16.0 | 24 | 401 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3476878 [3419730, 3581806] | 0.63x | 0.78x [0.76, 0.79] | - | - | 1172 | 64.1 | 23 | 408 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 4508203 [4487210, 4562563] | 0.82x | 1.01x [0.99, 1.03] | - | - | 887 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5511447 | 5551859 | 1.01x [0.99, 1.02] |

### pub8-lchurn10k-conns@4

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1560919 [1529519, 1607248] | 1.00x | 1.02x [0.98, 1.05] | - | - | 3449 | 237.4 | 24 | 540 | 0/0/10 | 15301 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1522849 [1494275, 1578066] | 0.98x | 1.00x | - | - | 3512 | 238.4 | 24 | 535 | 0/0/10 | 15292 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1375632 [1353535, 1423736] | 0.88x | 0.90x [0.87, 0.93] | - | - | 3836 | 287.0 | 24 | 528 | 0/0/10 | 15466 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2293428 [2231001, 2393248] | 1.47x | 1.51x [1.45, 1.56] | - | - | 2646 | 138.8 | 25 | 608 | 0/0/10 | 14825 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2284841 [2230344, 2379033] | 1.46x | 1.50x [1.44, 1.55] | - | - | 2669 | 138.9 | 25 | 610 | 0/0/10 | 14739 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1584427 [1554057, 1648085] | 1.02x | 1.04x [1.00, 1.08] | - | - | 3423 | 236.4 | 24 | 542 | 0/0/10 | 14970 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1355253 [1332775, 1395712] | 0.87x | 0.89x [0.86, 0.91] | - | - | 3869 | 287.0 | 24 | 523 | 0/0/10 | 15290 | 0.000 | 0 (errors 0) |
| policy | 10 | 1527211 [1496999, 1571010] | 0.98x | 1.00x [0.97, 1.03] | - | - | 3513 | 238.1 | 24 | 536 | 0/0/10 | 15298 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1560919 | 1584427 | 1.02x [0.98, 1.06] |

### rr-conns@4

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 161069 [159358, 163787] | 1.00x | 1.06x [1.05, 1.09] | 758 | 1828 | 22158 | 764.8 | 24 | 356 | 0/0/10 | 200 | 0.149* | 0 (errors 0) |
| parta-off | 10 | 151264 [148535, 154234] | 0.94x | 1.00x | 812 | 1873 | 22901 | 775.6 | 24 | 346 | 0/0/10 | 200 | 0.153 | 0 (errors 0) |
| nocache | 10 | 338651 [334907, 344983] | 2.10x | 2.24x [2.20, 2.29] | 352 | 858 | 15112 | 726.4 | 24 | 510 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 150027 [149089, 153546] | 0.93x | 0.99x [0.98, 1.02] | 827 | 1809 | 22144 | 686.4 | 24 | 332 | 0/0/10 | 200 | 0.240 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 340023 [335462, 344284] | 2.11x | 2.25x [2.21, 2.30] | 349 | 906 | 14469 | 582.9 | 24 | 491 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 311223 [308234, 319872] | 1.93x | 2.06x [2.03, 2.12] | 387 | 930 | 15801 | 575.2 | 26 | 492 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 339843 [335153, 345649] | 2.11x | 2.25x [2.21, 2.30] | 349 | 863 | 15003 | 724.3 | 24 | 511 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 149177 [148611, 152148] | 0.93x | 0.99x [0.97, 1.01] | 825 | 1898 | 23036 | 777.9 | 24 | 344 | 0/0/10 | 200 | 0.153 | 0 (errors 0) |
| parta-off-noprobe | 10 | 303696 [301009, 310874] | 1.89x | 2.01x [1.98, 2.06] | 398 | 949 | 16156 | 568.4 | 26 | 490 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 357556 [352118, 362856] | 2.22x | 2.36x [2.31, 2.41] | 339 | 799 | 13920 | 601.0 | 26 | 497 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 273071 [270866, 279604] | 1.70x | 1.81x [1.78, 1.85] | 438 | 1036 | 17176 | 636.5 | 26 | 470 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 351928 [348873, 359542] | 2.18x | 2.33x [2.29, 2.38] | 343 | 811 | 14193 | 600.9 | 25 | 499 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 355196 [352009, 359707] | 2.21x | 2.35x [2.31, 2.40] | 341 | 804 | 13968 | 600.2 | 25 | 497 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 355416 [351171, 364394] | 2.21x | 2.35x [2.31, 2.41] | 340 | 807 | 13928 | 600.0 | 25 | 497 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 161069 | 311223 | 1.93x [1.90, 1.99] |
| parta-off | 151264 | 303696 | 2.01x [1.98, 2.06] |
| nocache | 338651 | 357556 | 1.06x [1.03, 1.07] |
| lockfree | 150027 | 273071 | 1.82x [1.78, 1.86] |
| admit+trie+selrb+lockfree+optstore | 340023 | 351928 | 1.04x [1.02, 1.06] |
| parta-nocache | 339843 | 355196 | 1.05x [1.03, 1.06] |
| policy | 149177 | 355416 | 2.38x [2.34, 2.43] |

### pub0-conns@8

traffic=pub conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5227606 [4999086, 5329739] | 1.00x | 1.14x [1.12, 1.18] | - | - | 1498 | 16.0 | 24 | 783 | 10/0/0 | 47 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4573521 [4465821, 4600471] | 0.87x | 1.00x | - | - | 1714 | 16.0 | 24 | 783 | 10/0/0 | 45 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3129851 [3086366, 3180690] | 0.60x | 0.68x [0.68, 0.70] | - | - | 2490 | 64.0 | 24 | 782 | 10/0/0 | 94 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 25395528 [24554713, 25775542] | 4.86x | 5.55x [5.38, 5.70] | - | - | 302 | 15.3 | 24 | 767 | 10/0/0 | 135 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 24651927 [24202214, 25517374] | 4.72x | 5.39x [5.32, 5.54] | - | - | 311 | 15.3 | 26 | 766 | 10/0/0 | 143 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5215698 [5039275, 5265169] | 1.00x | 1.14x [1.11, 1.17] | - | - | 1517 | 16.0 | 24 | 792 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3390731 [3314717, 3458755] | 0.65x | 0.74x [0.73, 0.76] | - | - | 2301 | 64.1 | 24 | 781 | 10/0/0 | 100 | 0.000 | 0 (errors 0) |
| policy | 10 | 4563652 [4521985, 4580472] | 0.87x | 1.00x [0.99, 1.02] | - | - | 1715 | 16.1 | 24 | 783 | 10/0/0 | 45 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5227606 | 5215698 | 1.00x [0.96, 1.02] |

### pub8-lchurn10k-conns@8

traffic=pub conns=8 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1812869 [1777379, 1858204] | 1.00x | 1.03x [1.01, 1.05] | - | - | 3539 | 224.9 | 25 | 640 | 0/0/10 | 16056 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1764297 [1715968, 1786639] | 0.97x | 1.00x | - | - | 3614 | 225.9 | 25 | 638 | 0/0/10 | 16061 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1613782 [1598462, 1651152] | 0.89x | 0.91x [0.90, 0.94] | - | - | 3932 | 272.0 | 24 | 636 | 0/0/10 | 16180 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2620713 [2571225, 2682004] | 1.45x | 1.49x [1.46, 1.52] | - | - | 2685 | 137.6 | 25 | 704 | 0/0/10 | 15267 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2636210 [2587537, 2666972] | 1.45x | 1.49x [1.47, 1.53] | - | - | 2681 | 137.6 | 25 | 705 | 0/0/10 | 15185 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1826426 [1807217, 1875071] | 1.01x | 1.04x [1.02, 1.06] | - | - | 3529 | 225.8 | 24 | 645 | 0/0/10 | 15420 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1581966 [1562513, 1626487] | 0.87x | 0.90x [0.88, 0.93] | - | - | 4009 | 271.1 | 23 | 635 | 0/0/10 | 16073 | 0.000 | 0 (errors 0) |
| policy | 10 | 1761057 [1732103, 1804278] | 0.97x | 1.00x [0.98, 1.03] | - | - | 3627 | 226.1 | 25 | 637 | 0/0/10 | 16163 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1812869 | 1826426 | 1.01x [0.99, 1.03] |

### rr-conns@8

traffic=reqrep conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 147140 [145721, 150274] | 1.00x | 1.06x [1.05, 1.08] | 1700 | 3518 | 25764 | 776.9 | 25 | 379 | 0/0/10 | 200 | 0.193* | 0 (errors 0) |
| parta-off | 10 | 138587 [137113, 142180] | 0.94x | 1.00x | 1812 | 3689 | 26531 | 788.1 | 25 | 368 | 0/0/10 | 200 | 0.196 | 0 (errors 0) |
| nocache | 10 | 388073 [384993, 397647] | 2.64x | 2.80x [2.77, 2.86] | 616 | 1454 | 15361 | 765.4 | 24 | 595 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 147212 [145900, 149539] | 1.00x | 1.06x [1.05, 1.08] | 1712 | 3452 | 25014 | 675.3 | 24 | 368 | 0/0/10 | 200 | 0.240 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 380902 [374978, 388137] | 2.59x | 2.75x [2.70, 2.79] | 621 | 1609 | 14851 | 583.2 | 25 | 565 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 316204 [311632, 324195] | 2.15x | 2.28x [2.24, 2.34] | 782 | 1695 | 17752 | 548.5 | 28 | 561 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 388916 [382395, 394524] | 2.64x | 2.81x [2.75, 2.84] | 615 | 1455 | 15345 | 763.3 | 25 | 597 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 137564 [136937, 140803] | 0.93x | 0.99x [0.98, 1.01] | 1828 | 3707 | 26680 | 788.9 | 25 | 367 | 0/0/10 | 200 | 0.195 | 0 (errors 0) |
| parta-off-noprobe | 10 | 302311 [295659, 309065] | 2.05x | 2.18x [2.14, 2.22] | 823 | 1744 | 18310 | 546.3 | 26 | 553 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 412915 [407039, 420021] | 2.81x | 2.98x [2.93, 3.02] | 586 | 1376 | 13931 | 605.2 | 26 | 576 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 267506 [262803, 274455] | 1.82x | 1.93x [1.89, 1.96] | 931 | 1979 | 19466 | 619.5 | 26 | 521 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 404937 [398627, 410398] | 2.75x | 2.92x [2.87, 2.96] | 598 | 1394 | 14372 | 599.3 | 26 | 581 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 412213 [405997, 419549] | 2.80x | 2.97x [2.92, 3.02] | 588 | 1375 | 13991 | 603.0 | 26 | 577 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 410325 [405921, 418887] | 2.79x | 2.96x [2.91, 3.01] | 591 | 1376 | 14042 | 603.6 | 26 | 578 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 147140 | 316204 | 2.15x [2.10, 2.20] |
| parta-off | 138587 | 302311 | 2.18x [2.14, 2.22] |
| nocache | 388073 | 412915 | 1.06x [1.04, 1.08] |
| lockfree | 147212 | 267506 | 1.82x [1.77, 1.85] |
| admit+trie+selrb+lockfree+optstore | 380902 | 404937 | 1.06x [1.04, 1.08] |
| parta-nocache | 388916 | 412213 | 1.06x [1.04, 1.08] |
| policy | 137564 | 410325 | 2.98x [2.93, 3.03] |

### pub0-conns@16

traffic=pub conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5196408 [5076683, 5322446] | 1.00x | 1.14x [1.12, 1.17] | - | - | 1522 | 16.1 | 24 | 789 | 10/0/0 | 22 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4548518 [4448626, 4579780] | 0.88x | 1.00x | - | - | 1735 | 16.1 | 25 | 787 | 10/0/0 | 22 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3099802 [3028476, 3192060] | 0.60x | 0.68x [0.67, 0.70] | - | - | 2533 | 64.0 | 24 | 785 | 10/0/0 | 42 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 25420446 [25215849, 25867929] | 4.89x | 5.59x [5.55, 5.71] | - | - | 302 | 15.4 | 25 | 769 | 10/0/0 | 63 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 25385260 [25117626, 25675894] | 4.89x | 5.58x [5.52, 5.70] | - | - | 303 | 15.4 | 25 | 769 | 10/0/0 | 64 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5216552 [5052423, 5289024] | 1.00x | 1.15x [1.13, 1.17] | - | - | 1518 | 16.0 | 24 | 790 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3407574 [3363720, 3454487] | 0.66x | 0.75x [0.74, 0.77] | - | - | 2294 | 64.0 | 25 | 783 | 10/0/0 | 43 | 0.000 | 0 (errors 0) |
| policy | 10 | 4539056 [4483905, 4596468] | 0.87x | 1.00x [0.99, 1.02] | - | - | 1735 | 16.1 | 24 | 787 | 10/0/0 | 20 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5196408 | 5216552 | 1.00x [0.99, 1.02] |

### pub8-lchurn10k-conns@16

traffic=pub conns=16 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1788592 [1767908, 1831439] | 1.00x | 1.02x [1.00, 1.05] | - | - | 3661 | 245.3 | 25 | 654 | 0/0/10 | 18328 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1747512 [1728250, 1778176] | 0.98x | 1.00x | - | - | 3739 | 244.7 | 27 | 653 | 0/0/10 | 18400 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1578211 [1548577, 1594822] | 0.88x | 0.90x [0.88, 0.92] | - | - | 4111 | 294.7 | 25 | 648 | 0/0/10 | 18501 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2566322 [2549519, 2619044] | 1.43x | 1.47x [1.44, 1.49] | - | - | 2672 | 143.0 | 26 | 685 | 0/0/10 | 17218 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2583608 [2562773, 2605979] | 1.44x | 1.48x [1.45, 1.50] | - | - | 2660 | 143.0 | 27 | 688 | 0/0/10 | 17321 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1812825 [1793597, 1845192] | 1.01x | 1.04x [1.02, 1.06] | - | - | 3620 | 245.2 | 25 | 656 | 0/0/10 | 17978 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1545485 [1537035, 1562238] | 0.86x | 0.88x [0.87, 0.90] | - | - | 4189 | 294.4 | 26 | 646 | 0/0/10 | 18818 | 0.000 | 0 (errors 0) |
| policy | 10 | 1754911 [1730831, 1773644] | 0.98x | 1.00x [0.99, 1.02] | - | - | 3711 | 245.0 | 27 | 653 | 0/0/10 | 18522 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1788592 | 1812825 | 1.01x [1.00, 1.03] |

### rr-conns@16

traffic=reqrep conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=8 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 139621 [139044, 144017] | 1.00x | 1.06x [1.04, 1.08] | 3642 | 6849 | 28429 | 784.5 | 26 | 397 | 0/0/10 | 200 | 0.215* | 0 (errors 0) |
| parta-off | 10 | 132153 [130433, 135646] | 0.95x | 1.00x | 3863 | 7298 | 29335 | 794.5 | 26 | 387 | 0/0/10 | 200 | 0.217 | 0 (errors 0) |
| nocache | 10 | 406810 [404567, 414977] | 2.91x | 3.08x [3.03, 3.15] | 1197 | 2608 | 15694 | 774.9 | 25 | 637 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 144233 [142072, 147742] | 1.03x | 1.09x [1.07, 1.11] | 3523 | 6666 | 27363 | 665.8 | 26 | 395 | 0/0/10 | 200 | 0.240 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 392910 [387301, 399365] | 2.81x | 2.97x [2.92, 3.02] | 1213 | 3053 | 15354 | 573.2 | 26 | 605 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 303725 [299218, 310794] | 2.18x | 2.30x [2.25, 2.35] | 1647 | 3303 | 19624 | 538.9 | 28 | 595 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 405395 [403888, 412200] | 2.90x | 3.07x [3.03, 3.13] | 1201 | 2607 | 15753 | 770.9 | 25 | 638 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 131127 [129939, 134321] | 0.94x | 0.99x [0.98, 1.01] | 3885 | 7223 | 29556 | 795.4 | 26 | 387 | 0/0/10 | 200 | 0.217 | 0 (errors 0) |
| parta-off-noprobe | 10 | 288574 [284056, 299010] | 2.07x | 2.18x [2.14, 2.22] | 1741 | 3400 | 20288 | 538.8 | 28 | 585 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 439159 [433729, 445257] | 3.15x | 3.32x [3.26, 3.38] | 1103 | 2547 | 14170 | 601.5 | 28 | 623 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 256524 [252646, 263361] | 1.84x | 1.94x [1.90, 1.99] | 1967 | 3755 | 21312 | 613.2 | 28 | 547 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 424170 [419740, 431043] | 3.04x | 3.21x [3.16, 3.27] | 1150 | 2517 | 14840 | 586.6 | 27 | 627 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 436595 [433295, 443623] | 3.13x | 3.30x [3.26, 3.36] | 1112 | 2528 | 14357 | 599.4 | 28 | 626 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 434904 [430933, 440130] | 3.11x | 3.29x [3.24, 3.34] | 1115 | 2543 | 14393 | 599.8 | 28 | 625 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 139621 | 303725 | 2.18x [2.11, 2.22] |
| parta-off | 132153 | 288574 | 2.18x [2.14, 2.22] |
| nocache | 406810 | 439159 | 1.08x [1.05, 1.09] |
| lockfree | 144233 | 256524 | 1.78x [1.74, 1.83] |
| admit+trie+selrb+lockfree+optstore | 392910 | 424170 | 1.08x [1.06, 1.10] |
| parta-nocache | 405395 | 436595 | 1.08x [1.06, 1.09] |
| policy | 131127 | 434904 | 3.32x [3.27, 3.37] |
