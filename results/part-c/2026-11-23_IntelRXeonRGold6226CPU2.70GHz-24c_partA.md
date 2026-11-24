# Part C: partA

- Date: 2026-11-23 05:11 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_partA_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh partA` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_partA_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_partA_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### partA-sub0@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5470186 [5366431, 5786885] | 1.00x | 0.96x [0.95, 1.01] | - | - | 732 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5668925 [5408797, 5800894] | 1.04x | 1.00x | - | - | 707 | 16.1 | 23 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 14221675 [13611894, 14266453] | 2.60x | 2.51x [2.42, 2.56] | - | - | 287 | 15.2 | 24 | 408 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5591631 [5417117, 5831812] | 1.02x | 0.99x [0.96, 1.02] | - | - | 718 | 16.0 | 24 | 401 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5559492 [5484914, 5644105] | 1.02x | 0.98x [0.97, 1.01] | - | - | 720 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |

### partA-sub0@1000

traffic=pub conns=4 subs=0 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5424055 [5169601, 5521739] | 1.00x | 0.99x [0.95, 1.00] | - | - | 726 | 16.3 | 24 | 393 | 0/0/10 | 2199 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5473791 [5417455, 5531163] | 1.01x | 1.00x | - | - | 718 | 16.3 | 23 | 393 | 0/0/10 | 2200 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 14971816 [14655963, 15000743] | 2.76x | 2.74x [2.70, 2.76] | - | - | 273 | 11.3 | 23 | 408 | 0/0/10 | 2200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5448164 [5322864, 5694527] | 1.00x | 1.00x [0.97, 1.02] | - | - | 723 | 16.2 | 25 | 394 | 0/0/10 | 1999 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5395344 [5236887, 5619750] | 0.99x | 0.99x [0.96, 1.01] | - | - | 728 | 16.3 | 24 | 393 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub0@10000

traffic=pub conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5079939 [4908211, 5130986] | 1.00x | 1.02x [1.00, 1.05] | - | - | 728 | 17.3 | 24 | 370 | 0/0/10 | 10384 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4969285 [4823679, 5061449] | 0.98x | 1.00x | - | - | 744 | 17.3 | 23 | 369 | 0/0/10 | 10286 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 15237489 [14930791, 15371684] | 3.00x | 3.07x [3.00, 3.15] | - | - | 268 | 9.7 | 23 | 410 | 0/0/10 | 8554 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5126700 [4990659, 5202042] | 1.01x | 1.03x [1.01, 1.06] | - | - | 726 | 17.2 | 24 | 372 | 0/0/10 | 9688 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5004948 [4904087, 5087473] | 0.99x | 1.01x [0.98, 1.04] | - | - | 739 | 17.3 | 24 | 370 | 0/0/10 | 10348 | 1.000 | 0 (errors 0) |

### partA-sub1@0

traffic=pub conns=4 subs=1 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1495346 [1488488, 1522548] | 1.00x | 0.98x [0.97, 1.00] | - | - | 1569 | 155.0 | 24 | 235 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 1523130 [1513351, 1550781] | 1.02x | 1.00x | - | - | 1527 | 154.8 | 23 | 233 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| lockfree | 10 | 1532547 [1527298, 1539592] | 1.02x | 1.01x [0.99, 1.01] | - | - | 1523 | 153.0 | 23 | 233 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1646105 [1627077, 1652011] | 1.10x | 1.08x [1.06, 1.09] | - | - | 1346 | 134.3 | 25 | 222 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1536652 [1510163, 1542891] | 1.03x | 1.01x [0.99, 1.02] | - | - | 1519 | 154.7 | 24 | 233 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

### partA-sub1@1000

traffic=pub conns=4 subs=1 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1286582 [1279869, 1301253] | 1.00x | 0.98x [0.98, 1.00] | - | - | 2035 | 227.5 | 24 | 262 | 0/0/10 | 2200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1306453 [1297058, 1317488] | 1.02x | 1.00x | - | - | 1968 | 226.8 | 23 | 258 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 1640144 [1622092, 1651311] | 1.27x | 1.26x [1.24, 1.27] | - | - | 1391 | 135.1 | 23 | 228 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1300240 [1293546, 1304897] | 1.01x | 1.00x [0.99, 1.00] | - | - | 1974 | 225.4 | 24 | 257 | 0/0/10 | 2000 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1295819 [1278242, 1306049] | 1.01x | 0.99x [0.98, 1.00] | - | - | 1986 | 226.9 | 24 | 257 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub1@10000

traffic=pub conns=4 subs=1 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1287797 [1218753, 1317267] | 1.00x | 1.00x [0.95, 1.01] | - | - | 1899 | 256.7 | 127 | 249 | 0/0/10 | 10056 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1287642 [1270739, 1332875] | 1.00x | 1.00x | - | - | 1811 | 257.5 | 132 | 243 | 0/0/10 | 10118 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 1159615 [1126397, 1174934] | 0.90x | 0.90x [0.87, 0.91] | - | - | 1139 | 158.8 | 147 | 132 | 0/0/10 | 10015 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1289705 [1248016, 1321123] | 1.00x | 1.00x [0.96, 1.02] | - | - | 2004 | 249.2 | 84 | 259 | 0/0/10 | 10063 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1306875 [1269064, 1329025] | 1.01x | 1.01x [0.98, 1.04] | - | - | 1792 | 259.2 | 136 | 235 | 0/0/10 | 9937 | 1.000 | 0 (errors 0) |

### partA-sub8@0

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 2336990 [2328403, 2360861] | 1.00x | 1.00x [1.00, 1.01] | - | - | 2511 | 149.0 | 25 | 587 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 2334307 [2322238, 2346630] | 1.00x | 1.00x | - | - | 2505 | 149.0 | 24 | 584 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| lockfree | 10 | 2355796 [2345693, 2387439] | 1.01x | 1.01x [1.01, 1.02] | - | - | 2493 | 147.5 | 24 | 588 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 2528117 [2510346, 2540190] | 1.08x | 1.08x [1.08, 1.09] | - | - | 2337 | 135.2 | 25 | 592 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 2349442 [2334719, 2369215] | 1.01x | 1.01x [1.00, 1.01] | - | - | 2483 | 148.8 | 25 | 584 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

### partA-sub8@1000

traffic=pub conns=4 subs=8 wchurn=0 lchurn=1000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1928849 [1917357, 1940310] | 1.00x | 0.99x [0.99, 1.00] | - | - | 2948 | 211.2 | 25 | 570 | 0/0/10 | 2199 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1940031 [1922886, 1947654] | 1.01x | 1.00x | - | - | 2927 | 211.0 | 23 | 568 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 2447590 [2430282, 2469301] | 1.27x | 1.26x [1.25, 1.27] | - | - | 2422 | 136.1 | 24 | 592 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1961000 [1941574, 1972996] | 1.02x | 1.01x [1.00, 1.02] | - | - | 2915 | 209.0 | 24 | 572 | 0/0/10 | 1999 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1947412 [1931468, 1965313] | 1.01x | 1.00x [1.00, 1.01] | - | - | 2922 | 210.5 | 25 | 568 | 0/0/10 | 2199 | 1.000 | 0 (errors 0) |

### partA-sub8@10000

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1769808 [1758257, 1787517] | 1.00x | 0.99x [0.99, 1.00] | - | - | 3118 | 231.5 | 24 | 552 | 0/0/10 | 8569 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1780350 [1766108, 1791770] | 1.01x | 1.00x | - | - | 3094 | 231.5 | 24 | 550 | 0/0/10 | 8640 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 2447581 [2438449, 2450246] | 1.38x | 1.37x [1.37, 1.38] | - | - | 2446 | 137.4 | 24 | 599 | 0/0/10 | 8376 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1807828 [1797112, 1823007] | 1.02x | 1.02x [1.01, 1.02] | - | - | 3067 | 228.8 | 24 | 555 | 0/0/10 | 8052 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1785600 [1764356, 1803290] | 1.01x | 1.00x [1.00, 1.01] | - | - | 3079 | 231.4 | 25 | 550 | 0/0/10 | 8643 | 1.000 | 0 (errors 0) |
