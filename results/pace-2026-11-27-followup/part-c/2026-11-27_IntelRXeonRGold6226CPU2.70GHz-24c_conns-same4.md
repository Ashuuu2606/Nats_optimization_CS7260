# Part C: conns (same4)

- Date: 2026-11-27 07:21 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-03-007-23-2, Slurm job 7376550 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-same4_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr TAG=same4 CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh conns` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-3 (all of them for -procs 0), harness on 4-11; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-same4_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-same4_calibration.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns-same4_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### pub0-conns@4

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5483745 [5364809, 5797822] | 1.00x | 1.22x [1.17, 1.30] | - | - | 717 | 16.0 | 23 | 393 | 10/0/0 | 39 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4512206 [4364853, 4617862] | 0.82x | 1.00x | - | - | 875 | 16.0 | 24 | 394 | 10/0/0 | 37 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3282588 [3162146, 3451962] | 0.60x | 0.73x [0.70, 0.77] | - | - | 1197 | 63.9 | 23 | 392 | 10/0/0 | 79 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13617043 [13386649, 13788564] | 2.48x | 3.02x [2.93, 3.12] | - | - | 286 | 15.7 | 23 | 390 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13526026 [13069111, 13740860] | 2.47x | 3.00x [2.89, 3.11] | - | - | 289 | 15.7 | 23 | 390 | 10/0/0 | 72 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5627584 [5294172, 5714571] | 1.03x | 1.25x [1.16, 1.29] | - | - | 704 | 16.0 | 24 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3544826 [3432063, 3657708] | 0.65x | 0.79x [0.76, 0.81] | - | - | 1104 | 64.0 | 24 | 392 | 10/0/0 | 81 | 0.000 | 0 (errors 0) |
| policy | 10 | 4610931 [4432940, 4694848] | 0.84x | 1.02x [0.98, 1.06] | - | - | 859 | 16.0 | 24 | 394 | 10/0/0 | 38 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5483745 | 5627584 | 1.03x [0.93, 1.05] |

### pub8-lchurn10k-conns@4

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1540910 [1533512, 1563883] | 1.00x | 1.01x [1.00, 1.02] | - | - | 2185 | 189.2 | 24 | 337 | 0/0/10 | 14915 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1530129 [1522437, 1541686] | 0.99x | 1.00x | - | - | 2192 | 188.3 | 25 | 336 | 0/0/10 | 14937 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1438933 [1426359, 1451199] | 0.93x | 0.94x [0.93, 0.95] | - | - | 2360 | 222.1 | 24 | 339 | 0/0/10 | 15359 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2053821 [2040880, 2064789] | 1.33x | 1.34x [1.33, 1.35] | - | - | 1736 | 139.0 | 24 | 356 | 0/0/10 | 14737 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2029962 [2025283, 2034589] | 1.32x | 1.33x [1.32, 1.33] | - | - | 1746 | 139.0 | 24 | 355 | 0/0/10 | 14878 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1565150 [1550853, 1582485] | 1.02x | 1.02x [1.01, 1.03] | - | - | 2149 | 190.0 | 24 | 337 | 0/0/10 | 14629 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1445340 [1435135, 1458086] | 0.94x | 0.94x [0.94, 0.95] | - | - | 2356 | 220.1 | 24 | 340 | 0/0/10 | 14885 | 0.000 | 0 (errors 0) |
| policy | 10 | 1533276 [1522744, 1546616] | 1.00x | 1.00x [0.99, 1.01] | - | - | 2188 | 188.3 | 24 | 336 | 0/0/10 | 15037 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1540910 | 1565150 | 1.02x [1.00, 1.02] |

### rr-conns@4

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 164567 [163732, 166360] | 1.00x | 1.06x [1.05, 1.07] | 748 | 1734 | 15930 | 766.8 | 23 | 262 | 0/0/10 | 200 | 0.149* | 0 (errors 0) |
| parta-off | 10 | 154609 [153772, 155622] | 0.94x | 1.00x | 798 | 1817 | 16575 | 778.0 | 24 | 256 | 0/0/10 | 200 | 0.152 | 0 (errors 0) |
| nocache | 10 | 337710 [336256, 341681] | 2.05x | 2.18x [2.17, 2.20] | 340 | 1016 | 9707 | 723.5 | 24 | 328 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 157101 [155960, 158121] | 0.95x | 1.02x [1.01, 1.02] | 786 | 1776 | 15879 | 693.0 | 25 | 249 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 338434 [335813, 343603] | 2.06x | 2.19x [2.17, 2.21] | 336 | 1045 | 9470 | 576.5 | 23 | 320 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 312606 [310810, 313871] | 1.90x | 2.02x [2.01, 2.03] | 381 | 1018 | 10377 | 572.4 | 25 | 325 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 336038 [335751, 340885] | 2.04x | 2.17x [2.16, 2.20] | 342 | 1015 | 9744 | 723.5 | 24 | 328 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 153569 [153088, 154132] | 0.93x | 0.99x [0.99, 1.00] | 804 | 1832 | 16605 | 779.6 | 25 | 255 | 0/0/10 | 200 | 0.152 | 0 (errors 0) |
| parta-off-noprobe | 10 | 306057 [304797, 308244] | 1.86x | 1.98x [1.96, 1.99] | 390 | 1022 | 10579 | 571.0 | 25 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 361925 [359422, 367109] | 2.20x | 2.34x [2.32, 2.37] | 323 | 942 | 8939 | 595.4 | 25 | 324 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 279518 [278539, 280025] | 1.70x | 1.81x [1.79, 1.81] | 426 | 1105 | 11309 | 643.1 | 25 | 316 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 352961 [351341, 356731] | 2.14x | 2.28x [2.26, 2.31] | 331 | 956 | 9229 | 597.0 | 25 | 326 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 360638 [358420, 366223] | 2.19x | 2.33x [2.31, 2.35] | 325 | 937 | 8985 | 595.2 | 25 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 360380 [355302, 365315] | 2.19x | 2.33x [2.31, 2.36] | 325 | 941 | 8981 | 595.4 | 25 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 164567 | 312606 | 1.90x [1.89, 1.91] |
| parta-off | 154609 | 306057 | 1.98x [1.96, 1.99] |
| nocache | 337710 | 361925 | 1.07x [1.06, 1.09] |
| lockfree | 157101 | 279518 | 1.78x [1.77, 1.79] |
| admit+trie+selrb+lockfree+optstore | 338434 | 352961 | 1.04x [1.03, 1.05] |
| parta-nocache | 336038 | 360638 | 1.07x [1.06, 1.08] |
| policy | 153569 | 360380 | 2.35x [2.33, 2.37] |

### pub0-conns@8

traffic=pub conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5557412 [5235388, 5649156] | 1.00x | 1.23x [1.16, 1.28] | - | - | 709 | 16.0 | 24 | 396 | 10/0/0 | 21 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4506709 [4364381, 4676846] | 0.81x | 1.00x | - | - | 872 | 16.0 | 24 | 394 | 10/0/0 | 19 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3360380 [3186907, 3429074] | 0.60x | 0.75x [0.71, 0.77] | - | - | 1168 | 63.9 | 24 | 392 | 10/0/0 | 49 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13707287 [13557925, 13821647] | 2.47x | 3.04x [2.94, 3.14] | - | - | 285 | 15.6 | 24 | 390 | 10/0/0 | 42 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13599413 [13326973, 13692382] | 2.45x | 3.02x [2.91, 3.10] | - | - | 287 | 15.6 | 24 | 389 | 10/0/0 | 45 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5481625 [5222239, 5744252] | 0.99x | 1.22x [1.16, 1.27] | - | - | 722 | 16.0 | 24 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3581589 [3330034, 3659450] | 0.64x | 0.79x [0.76, 0.83] | - | - | 1096 | 63.9 | 23 | 392 | 10/0/0 | 51 | 0.000 | 0 (errors 0) |
| policy | 10 | 4480588 [4392587, 4568073] | 0.81x | 0.99x [0.96, 1.03] | - | - | 871 | 16.0 | 23 | 392 | 10/0/0 | 18 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5557412 | 5481625 | 0.99x [0.95, 1.05] |

### pub8-lchurn10k-conns@8

traffic=pub conns=8 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1585546 [1564219, 1593128] | 1.00x | 1.02x [1.01, 1.03] | - | - | 2197 | 217.7 | 24 | 348 | 0/0/10 | 15841 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1552711 [1547535, 1568394] | 0.98x | 1.00x | - | - | 2236 | 216.2 | 24 | 347 | 0/0/10 | 15934 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1419243 [1405182, 1424680] | 0.90x | 0.91x [0.91, 0.92] | - | - | 2465 | 264.0 | 24 | 351 | 0/0/10 | 15992 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2297217 [2268048, 2318848] | 1.45x | 1.48x [1.47, 1.49] | - | - | 1586 | 138.5 | 24 | 364 | 10/0/0 | 15665 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2286987 [2263748, 2325366] | 1.44x | 1.47x [1.46, 1.49] | - | - | 1592 | 138.7 | 25 | 363 | 10/0/0 | 15714 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1611074 [1599636, 1617771] | 1.02x | 1.04x [1.03, 1.04] | - | - | 2160 | 219.2 | 24 | 347 | 0/0/10 | 15361 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1392958 [1387402, 1406217] | 0.88x | 0.90x [0.89, 0.90] | - | - | 2520 | 262.0 | 24 | 351 | 0/0/10 | 15928 | 0.000 | 0 (errors 0) |
| policy | 10 | 1555746 [1540540, 1576897] | 0.98x | 1.00x [0.99, 1.01] | - | - | 2226 | 215.7 | 24 | 347 | 0/0/10 | 15926 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1585546 | 1611074 | 1.02x [1.01, 1.03] |

### rr-conns@8

traffic=reqrep conns=8 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 148397 [147436, 148973] | 1.00x | 1.06x [1.05, 1.06] | 1683 | 3570 | 17860 | 785.9 | 25 | 265 | 0/0/10 | 200 | 0.194* | 0 (errors 0) |
| parta-off | 10 | 140281 [139568, 140501] | 0.95x | 1.00x | 1783 | 3778 | 18507 | 795.3 | 24 | 259 | 0/0/10 | 200 | 0.196 | 0 (errors 0) |
| nocache | 10 | 377590 [375405, 382725] | 2.54x | 2.69x [2.68, 2.71] | 593 | 1759 | 8958 | 766.6 | 24 | 338 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 150998 [150078, 151460] | 1.02x | 1.08x [1.07, 1.08] | 1655 | 3518 | 17226 | 682.9 | 25 | 260 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 370834 [369390, 373127] | 2.50x | 2.64x [2.63, 2.66] | 595 | 1978 | 8802 | 571.0 | 25 | 326 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 322610 [322007, 324440] | 2.17x | 2.30x [2.29, 2.31] | 751 | 1902 | 10276 | 562.3 | 26 | 331 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 377633 [376044, 380014] | 2.54x | 2.69x [2.68, 2.70] | 594 | 1752 | 8979 | 765.6 | 24 | 339 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 138174 [137417, 138738] | 0.93x | 0.98x [0.98, 0.99] | 1810 | 3823 | 18680 | 798.3 | 25 | 258 | 0/0/10 | 200 | 0.196 | 0 (errors 0) |
| parta-off-noprobe | 10 | 316702 [314938, 317723] | 2.13x | 2.26x [2.25, 2.27] | 767 | 1921 | 10458 | 561.1 | 26 | 331 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 421184 [418252, 427144] | 2.84x | 3.00x [2.99, 3.04] | 544 | 1626 | 7906 | 595.4 | 26 | 333 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 285325 [284693, 285965] | 1.92x | 2.03x [2.03, 2.04] | 855 | 2124 | 11361 | 632.0 | 26 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 399025 [397513, 401134] | 2.69x | 2.84x [2.83, 2.86] | 580 | 1652 | 8388 | 589.7 | 25 | 335 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 420157 [417850, 423740] | 2.83x | 3.00x [2.98, 3.01] | 545 | 1637 | 7955 | 595.1 | 25 | 334 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 419588 [418341, 424538] | 2.83x | 2.99x [2.99, 3.01] | 545 | 1626 | 7949 | 595.5 | 26 | 334 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 148397 | 322610 | 2.17x [2.16, 2.19] |
| parta-off | 140281 | 316702 | 2.26x [2.25, 2.27] |
| nocache | 377590 | 421184 | 1.12x [1.11, 1.13] |
| lockfree | 150998 | 285325 | 1.89x [1.89, 1.90] |
| admit+trie+selrb+lockfree+optstore | 370834 | 399025 | 1.08x [1.07, 1.08] |
| parta-nocache | 377633 | 420157 | 1.11x [1.11, 1.12] |
| policy | 138174 | 419588 | 3.04x [3.03, 3.06] |

### pub0-conns@16

traffic=pub conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5579776 [5414837, 5798942] | 1.00x | 1.24x [1.18, 1.28] | - | - | 709 | 16.0 | 24 | 394 | 10/0/0 | 12 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4503164 [4471411, 4704049] | 0.81x | 1.00x | - | - | 872 | 16.0 | 24 | 395 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3360555 [3317405, 3431103] | 0.60x | 0.75x [0.72, 0.76] | - | - | 1176 | 64.2 | 24 | 394 | 10/0/0 | 25 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13594988 [13492341, 13676059] | 2.44x | 3.02x [2.90, 3.04] | - | - | 287 | 15.6 | 24 | 391 | 10/0/0 | 26 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13658982 [13480840, 13732555] | 2.45x | 3.03x [2.91, 3.05] | - | - | 285 | 15.6 | 25 | 390 | 10/0/0 | 25 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5636238 [5366107, 5777145] | 1.01x | 1.25x [1.19, 1.27] | - | - | 696 | 16.0 | 24 | 394 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3458634 [3268413, 3564843] | 0.62x | 0.77x [0.72, 0.79] | - | - | 1142 | 64.1 | 23 | 393 | 10/0/0 | 25 | 0.000 | 0 (errors 0) |
| policy | 10 | 4487351 [4389093, 4639982] | 0.80x | 1.00x [0.96, 1.03] | - | - | 870 | 16.0 | 24 | 394 | 10/0/0 | 10 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5579776 | 5636238 | 1.01x [0.95, 1.05] |

### pub8-lchurn10k-conns@16

traffic=pub conns=16 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1541843 [1522888, 1551529] | 1.00x | 1.01x [1.00, 1.03] | - | - | 2297 | 235.1 | 26 | 354 | 0/0/10 | 18211 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1521494 [1496620, 1531659] | 0.99x | 1.00x | - | - | 2326 | 234.0 | 26 | 354 | 0/0/10 | 18258 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1348464 [1342395, 1359752] | 0.87x | 0.89x [0.88, 0.90] | - | - | 2646 | 284.7 | 25 | 357 | 0/0/10 | 18397 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2306815 [2292745, 2330157] | 1.50x | 1.52x [1.51, 1.54] | - | - | 1575 | 141.0 | 26 | 363 | 10/0/0 | 17851 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2301082 [2279822, 2326402] | 1.49x | 1.51x [1.50, 1.54] | - | - | 1575 | 141.1 | 25 | 363 | 10/0/0 | 17863 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1553005 [1538905, 1564077] | 1.01x | 1.02x [1.01, 1.04] | - | - | 2285 | 236.8 | 25 | 354 | 0/0/10 | 17928 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1343101 [1337461, 1349783] | 0.87x | 0.88x [0.88, 0.90] | - | - | 2660 | 281.8 | 25 | 357 | 0/0/10 | 18136 | 0.000 | 0 (errors 0) |
| policy | 10 | 1516590 [1501430, 1528344] | 0.98x | 1.00x [0.99, 1.01] | - | - | 2338 | 234.1 | 25 | 354 | 0/0/10 | 18275 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1541843 | 1553005 | 1.01x [1.00, 1.02] |

### rr-conns@16

traffic=reqrep conns=16 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 137841 [137189, 138521] | 1.00x | 1.06x [1.05, 1.07] | 3675 | 7148 | 19298 | 799.5 | 25 | 266 | 0/0/10 | 200 | 0.217* | 0 (errors 0) |
| parta-off | 10 | 129747 [129054, 130875] | 0.94x | 1.00x | 3913 | 7654 | 20183 | 808.9 | 25 | 261 | 0/0/10 | 200 | 0.218 | 0 (errors 0) |
| nocache | 10 | 396822 [394579, 398951] | 2.88x | 3.06x [3.04, 3.07] | 1145 | 2970 | 8647 | 775.0 | 24 | 343 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 143622 [143322, 144253] | 1.04x | 1.11x [1.10, 1.11] | 3527 | 7047 | 18507 | 676.3 | 25 | 266 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 369325 [366065, 371369] | 2.68x | 2.85x [2.82, 2.86] | 1213 | 3952 | 8897 | 557.7 | 25 | 329 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| stock-noprobe | 10 | 320596 [319878, 322105] | 2.33x | 2.47x [2.45, 2.48] | 1523 | 3713 | 10491 | 553.5 | 27 | 336 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 394751 [391514, 396553] | 2.86x | 3.04x [3.02, 3.06] | 1154 | 2990 | 8702 | 774.4 | 25 | 344 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 128793 [128278, 129098] | 0.93x | 0.99x [0.99, 1.00] | 3938 | 7775 | 20223 | 810.6 | 25 | 261 | 0/0/10 | 200 | 0.218 | 0 (errors 0) |
| parta-off-noprobe | 10 | 315199 [314058, 316182] | 2.29x | 2.43x [2.41, 2.44] | 1552 | 3740 | 10660 | 552.9 | 27 | 335 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 451834 [449922, 452978] | 3.28x | 3.48x [3.46, 3.49] | 1003 | 2918 | 7459 | 589.3 | 28 | 337 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 285021 [283955, 285961] | 2.07x | 2.20x [2.18, 2.21] | 1729 | 4040 | 11583 | 623.5 | 27 | 330 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 404537 [402650, 406136] | 2.93x | 3.12x [3.10, 3.13] | 1150 | 3044 | 8359 | 576.8 | 27 | 339 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 450789 [447118, 452766] | 3.27x | 3.47x [3.45, 3.49] | 1007 | 2917 | 7487 | 588.3 | 27 | 338 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 449894 [446433, 452124] | 3.26x | 3.47x [3.44, 3.48] | 1006 | 2914 | 7515 | 588.5 | 27 | 338 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 137841 | 320596 | 2.33x [2.31, 2.34] |
| parta-off | 129747 | 315199 | 2.43x [2.41, 2.44] |
| nocache | 396822 | 451834 | 1.14x [1.13, 1.14] |
| lockfree | 143622 | 285021 | 1.98x [1.97, 1.99] |
| admit+trie+selrb+lockfree+optstore | 369325 | 404537 | 1.10x [1.09, 1.10] |
| parta-nocache | 394751 | 450789 | 1.14x [1.14, 1.15] |
| policy | 128793 | 449894 | 3.49x [3.47, 3.51] |
