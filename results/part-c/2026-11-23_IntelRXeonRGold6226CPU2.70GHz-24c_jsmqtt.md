# Part C: jsmqtt

- Date: 2026-11-23 12:36 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_jsmqtt_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh jsmqtt` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_jsmqtt_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_jsmqtt_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### js-ack

traffic=js conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 58065 [57849, 58284] | 1.00x | 1.01x [1.00, 1.01] | 518 | 1377 | 42260 | 2599.9 | 27 | 245 | 0/0/10 | 200 | 0.445* | 0 (errors 0) |
| parta-off | 10 | 57762 [57561, 57998] | 0.99x | 1.00x | 521 | 1382 | 42327 | 2600.2 | 25 | 245 | 0/0/10 | 200 | 0.087 | 0 (errors 0) |
| nocache | 10 | 74786 [74569, 75258] | 1.29x | 1.29x [1.29, 1.30] | 406 | 1170 | 33222 | 2543.1 | 27 | 249 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 58644 [58455, 58821] | 1.01x | 1.02x [1.01, 1.02] | 515 | 1336 | 40866 | 2394.2 | 25 | 240 | 0/0/10 | 200 | 0.314 | 0 (errors 0) |
| admit | 10 | 73991 [73876, 74325] | 1.27x | 1.28x [1.28, 1.29] | 409 | 1192 | 34037 | 2508.9 | 25 | 252 | 0/0/10 | 200 | 0.271 | 0 (errors 0) |
| trie+selrb | 10 | 50731 [50506, 50909] | 0.87x | 0.88x [0.87, 0.88] | 591 | 1512 | 46569 | 2991.5 | 26 | 236 | 0/0/10 | 200 | 0.089 | 0 (errors 0) |
| stock-noprobe | 10 | 64245 [63884, 64427] | 1.11x | 1.11x [1.11, 1.12] | 477 | 1200 | 38217 | 2217.3 | 27 | 245 | 0/0/10 | 0 | 0.541* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 57730 [57507, 57904] | 0.99x | 1.00x [0.99, 1.00] | 521 | 1375 | 42401 | 2600.8 | 26 | 245 | 0/0/10 | 200 | 0.086 | 0 (errors 0) |

### js-ack-wchurn1k

traffic=js conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 55295 [55088, 55443] | 1.00x | 1.00x [1.00, 1.01] | 530 | 1480 | 43406 | 2611.5 | 25 | 240 | 0/0/10 | 2200 | 0.816* | 0 (errors 0) |
| parta-off | 10 | 55131 [54656, 55275] | 1.00x | 1.00x | 533 | 1479 | 43467 | 2612.0 | 27 | 240 | 0/0/10 | 2200 | 0.128 | 0 (errors 0) |
| nocache | 10 | 71780 [71721, 72110] | 1.30x | 1.30x [1.30, 1.31] | 407 | 1280 | 34103 | 2618.4 | 27 | 245 | 0/0/10 | 2200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 54331 [54066, 54611] | 0.98x | 0.99x [0.98, 0.99] | 539 | 1499 | 43056 | 2414.8 | 27 | 234 | 0/0/10 | 2200 | 0.331 | 0 (errors 0) |
| admit | 10 | 69005 [68768, 69097] | 1.25x | 1.25x [1.25, 1.26] | 421 | 1318 | 35818 | 2569.9 | 26 | 247 | 0/0/10 | 2200 | 0.318 | 0 (errors 0) |
| trie+selrb | 10 | 50096 [49911, 50203] | 0.91x | 0.91x [0.91, 0.91] | 585 | 1595 | 46759 | 3008.5 | 27 | 234 | 0/0/10 | 2200 | 0.131 | 0 (errors 0) |
| stock-noprobe | 10 | 55902 [55681, 56147] | 1.01x | 1.01x [1.01, 1.02] | 525 | 1455 | 42875 | 2608.4 | 27 | 240 | 0/0/10 | 2000 | 0.813* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 54899 [54672, 55037] | 0.99x | 1.00x [0.99, 1.00] | 534 | 1490 | 43538 | 2611.8 | 27 | 239 | 0/0/10 | 2200 | 0.129 | 0 (errors 0) |

### js-ack-file

traffic=js conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 43438 [43359, 43569] | 1.00x | 1.01x [1.01, 1.02] | 721 | 1549 | 49370 | 2864.3 | 29 | 215 | 0/0/10 | 200 | 0.521* | 0 (errors 0) |
| parta-off | 10 | 42934 [42717, 43092] | 0.99x | 1.00x | 730 | 1571 | 49649 | 2832.6 | 30 | 213 | 0/0/10 | 200 | 0.091 | 0 (errors 0) |
| nocache | 10 | 48602 [48307, 48957] | 1.12x | 1.13x [1.13, 1.14] | 635 | 1461 | 41694 | 2856.6 | 34 | 203 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 43377 [43239, 43688] | 1.00x | 1.01x [1.01, 1.02] | 721 | 1531 | 48947 | 2689.9 | 30 | 212 | 0/0/10 | 200 | 0.331 | 0 (errors 0) |
| admit | 10 | 48535 [48292, 48671] | 1.12x | 1.13x [1.12, 1.14] | 639 | 1468 | 42099 | 2808.8 | 34 | 204 | 0/0/10 | 200 | 0.284 | 0 (errors 0) |
| trie+selrb | 10 | 40513 [40461, 40589] | 0.93x | 0.94x [0.94, 0.95] | 765 | 1663 | 53629 | 3219.6 | 33 | 217 | 0/0/10 | 200 | 0.093 | 0 (errors 0) |
| stock-noprobe | 10 | 45272 [45159, 45438] | 1.04x | 1.05x [1.05, 1.06] | 691 | 1445 | 45551 | 2499.9 | 35 | 206 | 0/0/10 | 0 | 0.632* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 43228 [42851, 43451] | 1.00x | 1.01x [1.00, 1.01] | 726 | 1552 | 49401 | 2854.3 | 30 | 214 | 0/0/10 | 200 | 0.091 | 0 (errors 0) |

### mqtt-qos0

traffic=mqtt conns=8 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1806719 [1791505, 1819950] | 1.00x | 0.99x [0.98, 1.00] | - | - | 2032 | 296.6 | 31 | 367 | 10/0/0 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 1823238 [1798737, 1853901] | 1.01x | 1.00x | - | - | 2021 | 296.8 | 30 | 368 | 10/0/0 | 200 | 0.999 | 0 (errors 0) |
| nocache | 10 | 1704887 [1697447, 1709092] | 0.94x | 0.94x [0.93, 0.94] | - | - | 2149 | 314.5 | 31 | 366 | 10/0/0 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1895512 [1864336, 1954725] | 1.05x | 1.04x [1.02, 1.07] | - | - | 1985 | 287.3 | 29 | 377 | 10/0/0 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 1821032 [1806457, 1835596] | 1.01x | 1.00x [0.99, 1.01] | - | - | 2015 | 296.4 | 29 | 368 | 10/0/0 | 200 | 0.999 | 0 (errors 0) |
| trie+selrb | 10 | 1827796 [1809679, 1864975] | 1.01x | 1.00x [0.99, 1.02] | - | - | 2017 | 296.3 | 30 | 368 | 10/0/0 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 2080677 [2062782, 2100331] | 1.15x | 1.14x [1.13, 1.15] | - | - | 1872 | 261.0 | 30 | 389 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1816050 [1795912, 1830262] | 1.01x | 1.00x [0.99, 1.00] | - | - | 2026 | 296.4 | 31 | 367 | 10/0/0 | 200 | 0.999 | 0 (errors 0) |

### mqtt-qos1

traffic=mqtt conns=32 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 68385 [68004, 68594] | 1.00x | 1.01x [1.01, 1.02] | 446 | 1117 | 40073 | 2344.9 | 39 | 274 | 0/0/10 | 200 | 0.175* | 0 (errors 0) |
| parta-off | 10 | 67445 [67314, 67575] | 0.99x | 1.00x | 452 | 1117 | 40504 | 2349.6 | 38 | 273 | 0/0/10 | 200 | 0.175 | 0 (errors 0) |
| nocache | 10 | 78846 [78516, 79076] | 1.15x | 1.17x [1.16, 1.17] | 396 | 1034 | 34978 | 2334.8 | 39 | 276 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 68499 [68359, 68667] | 1.00x | 1.02x [1.01, 1.02] | 443 | 1056 | 39797 | 2231.8 | 38 | 273 | 0/0/10 | 200 | 0.253 | 0 (errors 0) |
| admit | 10 | 77576 [77243, 77807] | 1.13x | 1.15x [1.15, 1.15] | 393 | 1045 | 36902 | 2285.3 | 39 | 286 | 0/0/10 | 200 | 0.406 | 0 (errors 0) |
| trie+selrb | 10 | 59021 [58890, 59134] | 0.86x | 0.88x [0.87, 0.88] | 511 | 1305 | 43905 | 2756.0 | 39 | 259 | 0/0/10 | 200 | 0.177 | 0 (errors 0) |
| stock-noprobe | 10 | 80250 [79912, 80850] | 1.17x | 1.19x [1.18, 1.20] | 381 | 959 | 34484 | 2007.7 | 43 | 277 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 67455 [67362, 67610] | 0.99x | 1.00x [1.00, 1.00] | 452 | 1123 | 40447 | 2348.6 | 39 | 273 | 0/0/10 | 200 | 0.175 | 0 (errors 0) |

### mqtt-qos0-sess200

traffic=mqtt conns=8 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=200 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1607178 [1591754, 1611678] | 1.00x | 1.00x [0.99, 1.01] | - | - | 2199 | 310.4 | 35 | 354 | 0/0/10 | 999 | 0.946* | 0 (errors 0) |
| parta-off | 10 | 1605531 [1595502, 1620234] | 1.00x | 1.00x | - | - | 2186 | 310.8 | 35 | 352 | 0/0/10 | 1000 | 0.948 | 0 (errors 0) |
| nocache | 10 | 1675330 [1657776, 1695023] | 1.04x | 1.04x [1.03, 1.05] | - | - | 2205 | 328.3 | 36 | 369 | 10/0/0 | 999 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1742373 [1722362, 1748621] | 1.08x | 1.09x [1.07, 1.09] | - | - | 2062 | 293.1 | 35 | 359 | 1/0/9 | 1000 | 0.979 | 0 (errors 0) |
| admit | 10 | 1624798 [1614741, 1647137] | 1.01x | 1.01x [1.00, 1.03] | - | - | 2174 | 309.5 | 35 | 354 | 0/0/10 | 1001 | 0.951 | 0 (errors 0) |
| trie+selrb | 10 | 1759322 [1753094, 1773296] | 1.09x | 1.10x [1.09, 1.11] | - | - | 2089 | 307.4 | 35 | 368 | 10/0/0 | 999 | 0.996 | 0 (errors 0) |
| stock-noprobe | 10 | 1717985 [1681709, 1739756] | 1.07x | 1.07x [1.06, 1.09] | - | - | 2051 | 280.3 | 36 | 352 | 0/0/10 | 803 | 0.798* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1619824 [1601431, 1632020] | 1.01x | 1.01x [1.00, 1.02] | - | - | 2182 | 310.5 | 36 | 353 | 0/0/10 | 1002 | 0.948 | 0 (errors 0) |
