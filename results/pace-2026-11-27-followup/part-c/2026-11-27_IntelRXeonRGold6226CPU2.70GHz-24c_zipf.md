# Part C: zipf

- Date: 2026-11-27 11:00 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-7-1, Slurm job 7376547 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_zipf_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh zipf` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_zipf_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_zipf_calibration.jsonl`.
- Subject reuse distances from a separate unmeasured pass (`reuse` field): `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_zipf_reuse.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_zipf_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### pub0-zipf-pool512@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5435552 [5229211, 5611041] | 1.00x | 1.25x [1.20, 1.32] | - | - | 720 | 16.0 | 23 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4362956 [4205962, 4459687] | 0.80x | 1.00x | - | - | 902 | 16.0 | 24 | 393 | 10/0/0 | 37 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3352457 [3130958, 3485790] | 0.62x | 0.77x [0.72, 0.81] | - | - | 1166 | 64.0 | 23 | 392 | 10/0/0 | 76 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13451665 [12802218, 13543522] | 2.47x | 3.08x [2.99, 3.18] | - | - | 289 | 15.7 | 24 | 388 | 10/0/0 | 66 | 1.000 | 0 (errors 0) |
| admit | 10 | 4463631 [4234085, 4673660] | 0.82x | 1.02x [0.99, 1.06] | - | - | 881 | 16.0 | 24 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| lfu | 10 | 13444447 [12876031, 13649292] | 2.47x | 3.08x [2.99, 3.19] | - | - | 290 | 15.7 | 23 | 390 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 13407471 [13128705, 13576997] | 2.47x | 3.07x [2.98, 3.18] | - | - | 291 | 15.7 | 24 | 389 | 10/0/0 | 66 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13212557 [12845886, 13341047] | 2.43x | 3.03x [2.95, 3.13] | - | - | 293 | 15.7 | 24 | 388 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5504061 [5035913, 5544002] | 1.01x | 1.26x [1.17, 1.30] | - | - | 715 | 16.0 | 23 | 394 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3583819 [3221316, 3697207] | 0.66x | 0.82x [0.75, 0.86] | - | - | 1089 | 64.0 | 23 | 391 | 10/0/0 | 80 | 0.000 | 0 (errors 0) |
| policy | 10 | 4413952 [4338278, 4699446] | 0.81x | 1.01x [0.99, 1.06] | - | - | 891 | 16.0 | 24 | 394 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5435552 | 5504061 | 1.01x [0.93, 1.04] |

### pub8-zipf-pool512@0

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1920619 [1839986, 1997963] | 1.00x | 1.01x [0.94, 1.06] | - | - | 1754 | 151.3 | 24 | 337 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 1900729 [1855118, 2033355] | 0.99x | 1.00x | - | - | 1777 | 151.3 | 24 | 338 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| nocache | 10 | 1848230 [1798597, 1937639] | 0.96x | 0.97x [0.91, 1.02] | - | - | 1831 | 158.8 | 24 | 338 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1939082 [1876496, 2042412] | 1.01x | 1.02x [0.96, 1.07] | - | - | 1739 | 149.2 | 24 | 338 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 1899183 [1859793, 2024944] | 0.99x | 1.00x [0.95, 1.06] | - | - | 1781 | 151.4 | 24 | 337 | 0/0/10 | 200 | 0.998 | 0 (errors 0) |
| lfu | 10 | 1945039 [1871117, 2020268] | 1.01x | 1.02x [0.95, 1.06] | - | - | 1732 | 149.2 | 24 | 338 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 1918137 [1862001, 2006346] | 1.00x | 1.01x [0.96, 1.07] | - | - | 1765 | 149.3 | 24 | 338 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1940325 [1843032, 2008023] | 1.01x | 1.02x [0.95, 1.06] | - | - | 1749 | 149.2 | 25 | 338 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 2053506 [1975116, 2153830] | 1.07x | 1.08x [1.01, 1.14] | - | - | 1645 | 134.4 | 24 | 337 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1881471 [1794311, 1952040] | 0.98x | 0.99x [0.92, 1.04] | - | - | 1813 | 158.3 | 24 | 340 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1909152 [1859315, 2027578] | 0.99x | 1.00x [0.94, 1.06] | - | - | 1769 | 151.3 | 24 | 338 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1920619 | 2053506 | 1.07x [1.00, 1.15] |

### rr-zipf-svc512@0

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 156651 [154063, 161204] | 1.00x | 1.07x [1.04, 1.10] | 782 | 1809 | 16819 | 776.0 | 24 | 263 | 0/0/10 | 200 | 0.152* | 0 (errors 0) |
| parta-off | 10 | 147000 [144471, 150471] | 0.94x | 1.00x | 838 | 1893 | 17509 | 787.2 | 24 | 258 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| nocache | 10 | 300465 [298532, 305863] | 1.92x | 2.04x [2.00, 2.09] | 388 | 1075 | 10500 | 738.1 | 24 | 315 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 151447 [149364, 154215] | 0.97x | 1.03x [1.01, 1.05] | 814 | 1814 | 16717 | 692.3 | 25 | 253 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| admit | 10 | 293699 [289747, 298220] | 1.87x | 2.00x [1.95, 2.04] | 394 | 1119 | 10677 | 692.8 | 25 | 314 | 0/0/10 | 200 | 0.328 | 0 (errors 0) |
| lfu | 10 | 179507 [176566, 182659] | 1.15x | 1.22x [1.19, 1.25] | 683 | 1571 | 15172 | 671.2 | 25 | 272 | 0/0/10 | 200 | 0.353 | 0 (errors 0) |
| admit+lockfree | 10 | 306997 [303231, 312239] | 1.96x | 2.09x [2.04, 2.13] | 378 | 1079 | 10094 | 566.1 | 25 | 310 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 303952 [300312, 310171] | 1.94x | 2.07x [2.02, 2.11] | 380 | 1106 | 10157 | 571.7 | 24 | 309 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 291815 [288086, 297227] | 1.86x | 1.99x [1.94, 2.03] | 409 | 1057 | 10755 | 580.3 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 299808 [296080, 306451] | 1.91x | 2.04x [2.00, 2.08] | 389 | 1084 | 10503 | 737.9 | 24 | 315 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 146402 [143246, 150058] | 0.93x | 1.00x [0.97, 1.03] | 842 | 1893 | 17575 | 786.8 | 25 | 257 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| parta-off-noprobe | 10 | 287441 [282900, 292978] | 1.83x | 1.96x [1.91, 2.00] | 416 | 1059 | 10938 | 578.5 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 323397 [318473, 327839] | 2.06x | 2.20x [2.15, 2.24] | 367 | 983 | 9686 | 596.3 | 25 | 313 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 265675 [261960, 270553] | 1.70x | 1.81x [1.77, 1.85] | 448 | 1142 | 11610 | 650.9 | 25 | 308 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 316930 [313527, 325107] | 2.02x | 2.16x [2.11, 2.21] | 375 | 999 | 9901 | 595.0 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 265680 [261252, 271169] | 1.70x | 1.81x [1.76, 1.85] | 447 | 1150 | 11612 | 668.5 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 316397 [312496, 322634] | 2.02x | 2.15x [2.11, 2.20] | 376 | 1000 | 9947 | 595.8 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 317177 [311565, 320024] | 2.02x | 2.16x [2.10, 2.19] | 375 | 998 | 9920 | 599.6 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 321119 [319127, 325778] | 2.05x | 2.18x [2.14, 2.23] | 369 | 990 | 9716 | 596.1 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 321985 [317899, 328171] | 2.06x | 2.19x [2.14, 2.23] | 369 | 988 | 9708 | 596.2 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 156651 | 291815 | 1.86x [1.80, 1.91] |
| parta-off | 147000 | 287441 | 1.96x [1.91, 2.00] |
| nocache | 300465 | 323397 | 1.08x [1.05, 1.09] |
| lockfree | 151447 | 265675 | 1.75x [1.71, 1.80] |
| admit | 293699 | 316930 | 1.08x [1.06, 1.11] |
| lfu | 179507 | 265680 | 1.48x [1.44, 1.52] |
| admit+lockfree | 306997 | 316397 | 1.03x [1.01, 1.05] |
| admit+trie+selrb+lockfree+optstore | 303952 | 317177 | 1.04x [1.02, 1.06] |
| parta-nocache | 299808 | 321119 | 1.07x [1.05, 1.09] |
| policy | 146402 | 321985 | 2.20x [2.14, 2.24] |

### pub0-zipf-pool512@1.1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5500084 [5232421, 5654926] | 1.00x | 1.24x [1.18, 1.29] | - | - | 716 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4448799 [4304602, 4684217] | 0.81x | 1.00x | - | - | 879 | 16.0 | 24 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3341414 [3118744, 3459060] | 0.61x | 0.75x [0.70, 0.77] | - | - | 1173 | 64.1 | 23 | 392 | 10/0/0 | 74 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 14056328 [13778593, 14120034] | 2.56x | 3.16x [3.06, 3.24] | - | - | 278 | 15.7 | 24 | 389 | 10/0/0 | 67 | 1.000 | 0 (errors 0) |
| admit | 10 | 4452163 [4384439, 4700402] | 0.81x | 1.00x [0.98, 1.05] | - | - | 877 | 16.0 | 24 | 393 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| lfu | 10 | 14113993 [13969462, 14219328] | 2.57x | 3.17x [3.08, 3.25] | - | - | 276 | 15.7 | 23 | 389 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 13916823 [12707428, 14125403] | 2.53x | 3.13x [2.86, 3.22] | - | - | 278 | 15.7 | 24 | 387 | 9/0/1 | 66 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13904826 [13717166, 14073574] | 2.53x | 3.13x [3.04, 3.21] | - | - | 279 | 15.7 | 24 | 388 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5534889 [5104308, 5630215] | 1.01x | 1.24x [1.18, 1.28] | - | - | 712 | 16.0 | 24 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3522796 [3305444, 3690684] | 0.64x | 0.79x [0.76, 0.82] | - | - | 1110 | 64.0 | 23 | 392 | 10/0/0 | 79 | 0.000 | 0 (errors 0) |
| policy | 10 | 4412277 [4310166, 4578510] | 0.80x | 0.99x [0.97, 1.03] | - | - | 889 | 16.0 | 24 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5500084 | 5534889 | 1.01x [0.95, 1.05] |

### pub8-zipf-pool512@1.1

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1902827 [1854643, 1995039] | 1.00x | 0.99x [0.94, 1.05] | - | - | 1771 | 145.1 | 24 | 336 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 1924943 [1862041, 2012652] | 1.01x | 1.00x | - | - | 1750 | 145.1 | 24 | 337 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| nocache | 10 | 1861751 [1816509, 1961198] | 0.98x | 0.97x [0.92, 1.04] | - | - | 1806 | 150.6 | 24 | 337 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1953830 [1868590, 2038071] | 1.03x | 1.02x [0.94, 1.08] | - | - | 1726 | 142.9 | 24 | 337 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 1938865 [1850833, 2009995] | 1.02x | 1.01x [0.95, 1.07] | - | - | 1739 | 145.1 | 24 | 337 | 0/0/10 | 200 | 0.998 | 0 (errors 0) |
| lfu | 10 | 1951206 [1859166, 2056426] | 1.03x | 1.01x [0.95, 1.08] | - | - | 1728 | 142.8 | 24 | 337 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 1917004 [1859250, 2025794] | 1.01x | 1.00x [0.94, 1.08] | - | - | 1752 | 143.0 | 23 | 336 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1945939 [1875753, 2035363] | 1.02x | 1.01x [0.95, 1.08] | - | - | 1734 | 142.9 | 24 | 337 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 2021596 [1937876, 2124978] | 1.06x | 1.05x [0.98, 1.13] | - | - | 1659 | 134.4 | 23 | 335 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1898644 [1808628, 1987543] | 1.00x | 0.99x [0.92, 1.04] | - | - | 1784 | 150.6 | 24 | 337 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1929522 [1855162, 2038146] | 1.01x | 1.00x [0.94, 1.06] | - | - | 1749 | 145.1 | 24 | 337 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1902827 | 2021596 | 1.06x [1.00, 1.13] |

### rr-zipf-svc512@1.1

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 199951 [197817, 205773] | 1.00x | 1.05x [1.02, 1.08] | 605 | 1467 | 14301 | 677.7 | 25 | 286 | 0/0/10 | 200 | 0.081* | 0 (errors 0) |
| parta-off | 10 | 190245 [187490, 195401] | 0.95x | 1.00x | 638 | 1518 | 14799 | 681.9 | 23 | 282 | 0/0/10 | 200 | 0.084 | 0 (errors 0) |
| nocache | 10 | 312559 [307734, 318809] | 1.56x | 1.64x [1.59, 1.67] | 374 | 1041 | 10029 | 680.0 | 23 | 313 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 190760 [188420, 195537] | 0.95x | 1.00x [0.97, 1.03] | 638 | 1504 | 14502 | 634.7 | 25 | 277 | 0/0/10 | 200 | 0.381 | 0 (errors 0) |
| admit | 10 | 303624 [298389, 309346] | 1.52x | 1.60x [1.55, 1.62] | 385 | 1071 | 10346 | 658.8 | 24 | 314 | 0/0/10 | 200 | 0.181 | 0 (errors 0) |
| lfu | 10 | 209981 [206542, 213689] | 1.05x | 1.10x [1.06, 1.13] | 579 | 1372 | 13647 | 643.1 | 23 | 287 | 0/0/10 | 200 | 0.423 | 0 (errors 0) |
| admit+lockfree | 10 | 315847 [311003, 321432] | 1.58x | 1.66x [1.60, 1.69] | 372 | 1025 | 9882 | 564.2 | 23 | 312 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 311762 [307672, 318271] | 1.56x | 1.64x [1.58, 1.67] | 375 | 1043 | 9998 | 569.9 | 24 | 312 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| stock-noprobe | 10 | 293706 [289333, 299447] | 1.47x | 1.54x [1.49, 1.58] | 406 | 1051 | 10717 | 575.2 | 25 | 315 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 311505 [306272, 318200] | 1.56x | 1.64x [1.58, 1.67] | 375 | 1041 | 10083 | 680.2 | 24 | 314 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 190872 [186028, 195186] | 0.95x | 1.00x [0.96, 1.03] | 636 | 1522 | 14787 | 681.5 | 24 | 282 | 0/0/10 | 200 | 0.084 | 0 (errors 0) |
| parta-off-noprobe | 10 | 289147 [284088, 294636] | 1.45x | 1.52x [1.47, 1.55] | 413 | 1055 | 10877 | 574.1 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 326124 [321708, 332195] | 1.63x | 1.71x [1.66, 1.75] | 363 | 976 | 9589 | 591.8 | 24 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 267089 [263497, 272176] | 1.34x | 1.40x [1.36, 1.44] | 444 | 1133 | 11579 | 646.0 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 320346 [316581, 327623] | 1.60x | 1.68x [1.63, 1.72] | 370 | 988 | 9802 | 589.9 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 267286 [262127, 272363] | 1.34x | 1.40x [1.35, 1.44] | 444 | 1149 | 11543 | 663.8 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 317188 [315007, 326070] | 1.59x | 1.67x [1.62, 1.71] | 374 | 994 | 9862 | 591.0 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 318172 [315551, 325794] | 1.59x | 1.67x [1.62, 1.71] | 373 | 998 | 9867 | 594.4 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 326153 [321582, 330627] | 1.63x | 1.71x [1.66, 1.74] | 363 | 980 | 9592 | 591.2 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 326097 [320935, 331994] | 1.63x | 1.71x [1.66, 1.75] | 364 | 979 | 9587 | 591.7 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 199951 | 293706 | 1.47x [1.42, 1.50] |
| parta-off | 190245 | 289147 | 1.52x [1.47, 1.55] |
| nocache | 312559 | 326124 | 1.04x [1.02, 1.07] |
| lockfree | 190760 | 267089 | 1.40x [1.36, 1.44] |
| admit | 303624 | 320346 | 1.06x [1.04, 1.08] |
| lfu | 209981 | 267286 | 1.27x [1.24, 1.31] |
| admit+lockfree | 315847 | 317188 | 1.00x [0.99, 1.03] |
| admit+trie+selrb+lockfree+optstore | 311762 | 318172 | 1.02x [1.00, 1.05] |
| parta-nocache | 311505 | 326153 | 1.05x [1.02, 1.07] |
| policy | 190872 | 326097 | 1.71x [1.66, 1.76] |

### pub0-zipf-pool512@1.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5586980 [5162772, 5647722] | 1.00x | 1.27x [1.16, 1.31] | - | - | 704 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4392817 [4219706, 4690531] | 0.79x | 1.00x | - | - | 895 | 16.0 | 24 | 393 | 10/0/0 | 35 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3329264 [3111992, 3470476] | 0.60x | 0.76x [0.72, 0.80] | - | - | 1179 | 64.0 | 24 | 391 | 10/0/0 | 76 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 14501490 [13735966, 14639494] | 2.60x | 3.30x [3.16, 3.41] | - | - | 267 | 15.7 | 24 | 389 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| admit | 10 | 4296243 [4212804, 4376503] | 0.77x | 0.98x [0.94, 1.01] | - | - | 905 | 16.0 | 23 | 391 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| lfu | 10 | 14529796 [14358558, 14640953] | 2.60x | 3.31x [3.17, 3.42] | - | - | 267 | 15.7 | 24 | 388 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 14481809 [14170578, 14589180] | 2.59x | 3.30x [3.16, 3.40] | - | - | 268 | 15.7 | 24 | 388 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 14350929 [13581735, 14564983] | 2.57x | 3.27x [3.12, 3.38] | - | - | 270 | 15.7 | 25 | 388 | 10/0/0 | 71 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5215420 [5041477, 5465953] | 0.93x | 1.19x [1.14, 1.26] | - | - | 754 | 16.0 | 23 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3499242 [3232316, 3682744] | 0.63x | 0.80x [0.75, 0.84] | - | - | 1122 | 64.0 | 23 | 392 | 10/0/0 | 78 | 0.000 | 0 (errors 0) |
| policy | 10 | 4360743 [4232018, 4566739] | 0.78x | 0.99x [0.95, 1.03] | - | - | 898 | 16.0 | 24 | 391 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5586980 | 5215420 | 0.93x [0.91, 1.03] |

### pub8-zipf-pool512@1.5

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1820550 [1753579, 1952415] | 1.00x | 0.99x [0.89, 1.08] | - | - | 1839 | 142.6 | 23 | 333 | 0/0/10 | 200 | 0.997* | 0 (errors 0) |
| parta-off | 10 | 1839576 [1772901, 1987568] | 1.01x | 1.00x | - | - | 1822 | 142.6 | 24 | 335 | 0/0/10 | 200 | 0.997 | 0 (errors 0) |
| nocache | 10 | 1813560 [1761002, 1949743] | 1.00x | 0.99x [0.90, 1.08] | - | - | 1848 | 145.8 | 24 | 335 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1844039 [1792256, 1969935] | 1.01x | 1.00x [0.92, 1.10] | - | - | 1818 | 140.0 | 24 | 335 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit | 10 | 1831155 [1766227, 1991052] | 1.01x | 1.00x [0.91, 1.10] | - | - | 1821 | 142.6 | 23 | 335 | 0/0/10 | 200 | 0.996 | 0 (errors 0) |
| lfu | 10 | 1861138 [1772969, 1976592] | 1.02x | 1.01x [0.91, 1.10] | - | - | 1798 | 140.1 | 24 | 335 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 1865630 [1799296, 1985340] | 1.02x | 1.01x [0.92, 1.09] | - | - | 1796 | 140.1 | 24 | 335 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1850863 [1779765, 1978211] | 1.02x | 1.01x [0.92, 1.09] | - | - | 1812 | 140.2 | 24 | 334 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 1879738 [1786695, 2004096] | 1.03x | 1.02x [0.92, 1.12] | - | - | 1778 | 134.9 | 24 | 334 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1835295 [1764440, 1971116] | 1.01x | 1.00x [0.91, 1.08] | - | - | 1833 | 145.7 | 23 | 336 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1809609 [1773992, 1976729] | 0.99x | 0.98x [0.90, 1.09] | - | - | 1846 | 142.6 | 24 | 334 | 0/0/10 | 200 | 0.997 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1820550 | 1879738 | 1.03x [0.95, 1.13] |

### rr-zipf-svc512@1.5

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 236310 [234417, 243925] | 1.00x | 1.04x [1.01, 1.07] | 505 | 1276 | 12739 | 639.1 | 25 | 301 | 0/0/10 | 200 | 0.045* | 0 (errors 0) |
| parta-off | 10 | 227948 [226502, 234555] | 0.96x | 1.00x | 525 | 1305 | 13080 | 640.6 | 23 | 298 | 0/0/10 | 200 | 0.046 | 0 (errors 0) |
| nocache | 10 | 321060 [317662, 328711] | 1.36x | 1.41x [1.37, 1.44] | 365 | 1005 | 9738 | 650.4 | 23 | 312 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 225172 [221246, 229876] | 0.95x | 0.99x [0.96, 1.01] | 533 | 1299 | 13026 | 622.0 | 25 | 293 | 0/0/10 | 200 | 0.445 | 0 (errors 0) |
| admit | 10 | 312458 [309800, 319415] | 1.32x | 1.37x [1.33, 1.41] | 375 | 1034 | 10058 | 640.8 | 24 | 314 | 0/0/10 | 200 | 0.092 | 0 (errors 0) |
| lfu | 10 | 239264 [236885, 244551] | 1.01x | 1.05x [1.02, 1.08] | 499 | 1253 | 12502 | 641.1 | 24 | 299 | 0/0/10 | 200 | 0.466 | 0 (errors 0) |
| admit+lockfree | 10 | 322559 [319299, 329525] | 1.36x | 1.42x [1.38, 1.44] | 365 | 999 | 9683 | 562.9 | 23 | 312 | 0/0/10 | 200 | 0.487 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 321079 [317522, 328284] | 1.36x | 1.41x [1.37, 1.44] | 365 | 1009 | 9712 | 566.0 | 25 | 312 | 0/0/10 | 200 | 0.487 | 0 (errors 0) |
| stock-noprobe | 10 | 293779 [289520, 301683] | 1.24x | 1.29x [1.25, 1.32] | 406 | 1043 | 10703 | 573.0 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 319700 [317580, 327167] | 1.35x | 1.40x [1.37, 1.43] | 366 | 1010 | 9792 | 650.6 | 25 | 313 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 319799 [316580, 327218] | 1.35x | 1.40x [1.36, 1.43] | 366 | 1014 | 9775 | 650.7 | 23 | 312 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-off-noprobe | 10 | 289549 [287284, 298246] | 1.23x | 1.27x [1.24, 1.31] | 413 | 1052 | 10824 | 572.0 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 331449 [328068, 338728] | 1.40x | 1.45x [1.41, 1.48] | 357 | 963 | 9441 | 588.9 | 25 | 313 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 269134 [265072, 274994] | 1.14x | 1.18x [1.14, 1.20] | 442 | 1126 | 11476 | 644.3 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 325650 [322431, 331235] | 1.38x | 1.43x [1.39, 1.45] | 364 | 974 | 9663 | 587.2 | 25 | 315 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 267414 [265122, 274459] | 1.13x | 1.17x [1.14, 1.20] | 444 | 1135 | 11532 | 661.6 | 25 | 308 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 323688 [320830, 330507] | 1.37x | 1.42x [1.38, 1.45] | 366 | 982 | 9742 | 588.2 | 25 | 315 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 321339 [320308, 330864] | 1.36x | 1.41x [1.37, 1.45] | 368 | 987 | 9787 | 591.8 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 330167 [323876, 335983] | 1.40x | 1.45x [1.40, 1.48] | 359 | 966 | 9471 | 589.2 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 329615 [326177, 337466] | 1.39x | 1.45x [1.41, 1.48] | 359 | 970 | 9501 | 589.0 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 236310 | 293779 | 1.24x [1.20, 1.27] |
| parta-off | 227948 | 289549 | 1.27x [1.24, 1.31] |
| nocache | 321060 | 331449 | 1.03x [1.01, 1.05] |
| lockfree | 225172 | 269134 | 1.20x [1.16, 1.23] |
| admit | 312458 | 325650 | 1.04x [1.02, 1.06] |
| lfu | 239264 | 267414 | 1.12x [1.09, 1.15] |
| admit+lockfree | 322559 | 323688 | 1.00x [0.98, 1.03] |
| admit+trie+selrb+lockfree+optstore | 321079 | 321339 | 1.00x [0.98, 1.03] |
| parta-nocache | 319700 | 330167 | 1.03x [1.01, 1.05] |
| policy | 319799 | 329615 | 1.03x [1.01, 1.05] |

### pub0-zipf-pool16384@0

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1405681 [1389769, 1431160] | 1.00x | 1.05x [1.04, 1.07] | - | - | 872 | 62.3 | 22 | 123 | 0/0/10 | 200 | 0.041* | 0 (errors 0) |
| parta-off | 10 | 1341757 [1329144, 1349899] | 0.95x | 1.00x | - | - | 896 | 62.3 | 24 | 120 | 0/0/10 | 200 | 0.042 | 0 (errors 0) |
| nocache | 10 | 3312218 [3121712, 3479549] | 2.36x | 2.47x [2.34, 2.59] | - | - | 1180 | 64.1 | 23 | 392 | 10/0/0 | 76 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1010341 [990342, 1015552] | 0.72x | 0.75x [0.75, 0.76] | - | - | 1193 | 131.6 | 23 | 121 | 0/0/10 | 200 | 0.041 | 0 (errors 0) |
| admit | 10 | 1436164 [1426018, 1442115] | 1.02x | 1.07x [1.06, 1.08] | - | - | 893 | 62.3 | 23 | 128 | 0/0/10 | 200 | 0.040 | 0 (errors 0) |
| lfu | 10 | 1015423 [996097, 1031944] | 0.72x | 0.76x [0.75, 0.77] | - | - | 1209 | 147.8 | 24 | 123 | 0/0/10 | 200 | 0.041 | 0 (errors 0) |
| admit+lockfree | 10 | 1262945 [1253942, 1269712] | 0.90x | 0.94x [0.93, 0.95] | - | - | 1006 | 78.1 | 24 | 127 | 0/0/10 | 200 | 0.040 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1116316 [1112570, 1130573] | 0.79x | 0.83x [0.83, 0.84] | - | - | 1120 | 122.4 | 24 | 125 | 0/0/10 | 200 | 0.041 | 0 (errors 0) |
| stock-noprobe | 10 | 1420316 [1407643, 1438649] | 1.01x | 1.06x [1.05, 1.07] | - | - | 847 | 62.1 | 23 | 121 | 0/0/10 | 0 | 0.041* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3605514 [3254876, 3660104] | 2.56x | 2.69x [2.46, 2.72] | - | - | 1089 | 64.1 | 24 | 390 | 10/0/0 | 78 | 0.000 | 0 (errors 0) |
| policy | 10 | 3618146 [3232450, 3672261] | 2.57x | 2.70x [2.43, 2.73] | - | - | 1080 | 64.1 | 23 | 390 | 10/0/0 | 81 | 0.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1405681 | 1420316 | 1.01x [1.00, 1.02] |

### pub8-zipf-pool16384@0

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 447517 [441874, 462418] | 1.00x | 1.05x [1.02, 1.09] | - | - | 5506 | 281.0 | 24 | 248 | 0/0/10 | 200 | 0.034* | 0 (errors 0) |
| parta-off | 10 | 427227 [418919, 432708] | 0.95x | 1.00x | - | - | 5501 | 283.6 | 25 | 234 | 0/0/10 | 200 | 0.034 | 0 (errors 0) |
| nocache | 10 | 1277953 [1247271, 1331049] | 2.86x | 2.99x [2.91, 3.13] | - | - | 2706 | 241.5 | 23 | 345 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 411509 [407074, 419583] | 0.92x | 0.96x [0.94, 1.00] | - | - | 5419 | 292.1 | 24 | 223 | 0/0/10 | 200 | 0.042 | 0 (errors 0) |
| admit | 10 | 385802 [375738, 400503] | 0.86x | 0.90x [0.88, 0.95] | - | - | 6443 | 292.7 | 25 | 248 | 0/0/10 | 200 | 0.037 | 0 (errors 0) |
| lfu | 10 | 410064 [405854, 421907] | 0.92x | 0.96x [0.94, 0.99] | - | - | 5458 | 308.8 | 24 | 224 | 0/0/10 | 200 | 0.042 | 0 (errors 0) |
| admit+lockfree | 10 | 390059 [378986, 402540] | 0.87x | 0.91x [0.88, 0.95] | - | - | 6082 | 236.7 | 25 | 237 | 0/0/10 | 200 | 0.041 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 373425 [366193, 383920] | 0.83x | 0.87x [0.85, 0.90] | - | - | 6139 | 279.6 | 25 | 229 | 0/0/10 | 200 | 0.041 | 0 (errors 0) |
| stock-noprobe | 10 | 444539 [434293, 460179] | 0.99x | 1.04x [1.01, 1.09] | - | - | 5602 | 229.4 | 24 | 249 | 0/0/10 | 0 | 0.034* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1269169 [1244012, 1325480] | 2.84x | 2.97x [2.90, 3.10] | - | - | 2747 | 241.6 | 24 | 348 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1268367 [1242446, 1336665] | 2.83x | 2.97x [2.88, 3.14] | - | - | 2732 | 241.6 | 24 | 346 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 447517 | 444539 | 0.99x [0.95, 1.03] |

### rr-zipf-svc16384@0

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s services="16384"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 128650 [126783, 131359] | 1.00x | 1.06x [1.03, 1.08] | 960 | 2052 | 18862 | 862.3 | 63 | 242 | 0/0/10 | 200 | 0.009* | 0 (errors 0) |
| parta-off | 10 | 121362 [120065, 124156] | 0.94x | 1.00x | 1016 | 2161 | 19472 | 873.9 | 63 | 236 | 0/0/10 | 200 | 0.009 | 0 (errors 0) |
| nocache | 10 | 296712 [294019, 300858] | 2.31x | 2.44x [2.39, 2.48] | 401 | 920 | 10870 | 826.3 | 68 | 322 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 114144 [113572, 117093] | 0.89x | 0.94x [0.92, 0.97] | 1077 | 2316 | 19887 | 782.6 | 64 | 227 | 0/0/10 | 200 | 0.011 | 0 (errors 0) |
| admit | 10 | 228761 [225473, 233910] | 1.78x | 1.88x [1.83, 1.93] | 505 | 1402 | 13497 | 839.2 | 66 | 308 | 0/0/10 | 200 | 0.016 | 0 (errors 0) |
| lfu | 10 | 115418 [113962, 117487] | 0.90x | 0.95x [0.93, 0.97] | 1065 | 2295 | 19650 | 816.9 | 64 | 226 | 0/0/10 | 200 | 0.011 | 0 (errors 0) |
| admit+lockfree | 10 | 231650 [229244, 238362] | 1.80x | 1.91x [1.86, 1.97] | 499 | 1332 | 12964 | 612.0 | 65 | 300 | 0/0/10 | 200 | 0.018 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 222492 [219488, 227547] | 1.73x | 1.83x [1.78, 1.88] | 513 | 1481 | 13375 | 629.5 | 65 | 297 | 0/0/10 | 200 | 0.018 | 0 (errors 0) |
| stock-noprobe | 10 | 128229 [126765, 130901] | 1.00x | 1.06x [1.03, 1.08] | 966 | 2013 | 18920 | 687.3 | 65 | 242 | 0/0/10 | 0 | 0.008* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 295744 [293311, 301892] | 2.30x | 2.44x [2.38, 2.48] | 402 | 923 | 10888 | 826.8 | 69 | 323 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 295756 [293572, 301004] | 2.30x | 2.44x [2.38, 2.49] | 402 | 913 | 10922 | 826.0 | 68 | 323 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-off-noprobe | 10 | 121921 [120177, 123934] | 0.95x | 1.00x [0.98, 1.02] | 1017 | 2130 | 19545 | 688.8 | 65 | 237 | 0/0/10 | 0 | 0.008 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 295395 [293205, 300969] | 2.30x | 2.43x [2.38, 2.48] | 402 | 902 | 10898 | 711.7 | 67 | 322 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 109383 [108209, 112155] | 0.85x | 0.90x [0.88, 0.92] | 1133 | 2383 | 20952 | 834.0 | 65 | 229 | 0/0/10 | 0 | 0.008 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 231266 [227954, 237181] | 1.80x | 1.91x [1.85, 1.95] | 502 | 1272 | 13380 | 696.8 | 67 | 309 | 0/0/10 | 0 | 0.015 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 110226 [108129, 111827] | 0.86x | 0.91x [0.88, 0.92] | 1126 | 2360 | 20933 | 868.1 | 65 | 230 | 0/0/10 | 0 | 0.008 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 226127 [223809, 231583] | 1.76x | 1.86x [1.81, 1.91] | 513 | 1294 | 13585 | 705.8 | 67 | 306 | 0/0/10 | 0 | 0.015 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 216514 [214143, 223486] | 1.68x | 1.78x [1.74, 1.84] | 526 | 1483 | 13923 | 726.0 | 67 | 302 | 0/0/10 | 0 | 0.015 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 295271 [292858, 299638] | 2.30x | 2.43x [2.37, 2.48] | 404 | 898 | 10917 | 711.7 | 69 | 322 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 294875 [291849, 299421] | 2.29x | 2.43x [2.37, 2.47] | 404 | 902 | 10936 | 711.4 | 68 | 322 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 128650 | 128229 | 1.00x [0.97, 1.03] |
| parta-off | 121362 | 121921 | 1.00x [0.98, 1.02] |
| nocache | 296712 | 295395 | 1.00x [0.98, 1.01] |
| lockfree | 114144 | 109383 | 0.96x [0.93, 0.98] |
| admit | 228761 | 231266 | 1.01x [0.98, 1.04] |
| lfu | 115418 | 110226 | 0.96x [0.93, 0.97] |
| admit+lockfree | 231650 | 226127 | 0.98x [0.94, 1.00] |
| admit+trie+selrb+lockfree+optstore | 222492 | 216514 | 0.97x [0.95, 1.01] |
| parta-nocache | 295744 | 295271 | 1.00x [0.98, 1.02] |
| policy | 295756 | 294875 | 1.00x [0.98, 1.01] |

### pub0-zipf-pool16384@1.1

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1" pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 2135686 [2126705, 2152643] | 1.00x | 1.04x [1.04, 1.05] | - | - | 561 | 31.4 | 23 | 120 | 0/0/10 | 200 | 0.683* | 0 (errors 0) |
| parta-off | 10 | 2049292 [2036666, 2074667] | 0.96x | 1.00x | - | - | 577 | 31.4 | 23 | 118 | 0/0/10 | 200 | 0.683 | 0 (errors 0) |
| nocache | 10 | 3405940 [3125076, 3471051] | 1.59x | 1.66x [1.57, 1.69] | - | - | 1146 | 64.1 | 24 | 391 | 10/0/0 | 74 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1879754 [1863701, 1895506] | 0.88x | 0.92x [0.91, 0.92] | - | - | 648 | 51.9 | 24 | 122 | 0/0/10 | 200 | 0.684 | 0 (errors 0) |
| admit | 10 | 2060321 [2049296, 2083182] | 0.96x | 1.01x [1.00, 1.01] | - | - | 605 | 29.7 | 22 | 125 | 0/0/10 | 200 | 0.718 | 0 (errors 0) |
| lfu | 10 | 2000903 [1987785, 2024085] | 0.94x | 0.98x [0.97, 0.98] | - | - | 616 | 50.6 | 23 | 123 | 0/0/10 | 200 | 0.732 | 0 (errors 0) |
| admit+lockfree | 10 | 2110658 [2091957, 2124434] | 0.99x | 1.03x [1.02, 1.04] | - | - | 591 | 39.6 | 24 | 125 | 0/0/10 | 200 | 0.718 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1784203 [1770518, 1793348] | 0.84x | 0.87x [0.86, 0.88] | - | - | 691 | 68.8 | 23 | 123 | 0/0/10 | 200 | 0.718 | 0 (errors 0) |
| stock-noprobe | 10 | 2176072 [2158499, 2189830] | 1.02x | 1.06x [1.05, 1.07] | - | - | 543 | 31.2 | 23 | 118 | 0/0/10 | 0 | 0.683* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3450172 [3223904, 3646651] | 1.62x | 1.68x [1.57, 1.75] | - | - | 1133 | 64.0 | 23 | 391 | 10/0/0 | 77 | 0.000 | 0 (errors 0) |
| policy | 10 | 2043442 [2027247, 2066192] | 0.96x | 1.00x [0.99, 1.01] | - | - | 580 | 31.4 | 24 | 119 | 0/0/10 | 200 | 0.684 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 2135686 | 2176072 | 1.02x [1.01, 1.02] |

### pub8-zipf-pool16384@1.1

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1" pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 794017 [778872, 823757] | 1.00x | 1.08x [1.02, 1.13] | - | - | 3524 | 197.1 | 24 | 280 | 0/0/10 | 200 | 0.240* | 0 (errors 0) |
| parta-off | 10 | 738211 [718267, 767339] | 0.93x | 1.00x | - | - | 3642 | 200.2 | 25 | 269 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| nocache | 10 | 1610462 [1558913, 1670411] | 2.03x | 2.18x [2.07, 2.29] | - | - | 2122 | 182.9 | 24 | 340 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 750853 [735530, 774647] | 0.95x | 1.02x [0.97, 1.06] | - | - | 3610 | 205.7 | 25 | 271 | 0/0/10 | 200 | 0.584 | 0 (errors 0) |
| admit | 10 | 727677 [707938, 760328] | 0.92x | 0.99x [0.93, 1.03] | - | - | 3807 | 200.3 | 24 | 276 | 0/0/10 | 200 | 0.308 | 0 (errors 0) |
| lfu | 10 | 816863 [792882, 845538] | 1.03x | 1.11x [1.05, 1.16] | - | - | 3432 | 204.3 | 25 | 279 | 0/0/10 | 200 | 0.633 | 0 (errors 0) |
| admit+lockfree | 10 | 776961 [766809, 808073] | 0.98x | 1.05x [1.00, 1.11] | - | - | 3580 | 192.7 | 24 | 278 | 0/0/10 | 200 | 0.623 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 714080 [697593, 733541] | 0.90x | 0.97x [0.92, 1.01] | - | - | 3765 | 222.1 | 25 | 269 | 0/0/10 | 200 | 0.638 | 0 (errors 0) |
| stock-noprobe | 10 | 822752 [802565, 855030] | 1.04x | 1.11x [1.06, 1.17] | - | - | 3468 | 167.4 | 24 | 284 | 0/0/10 | 0 | 0.230* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1600943 [1570384, 1679732] | 2.02x | 2.17x [2.06, 2.29] | - | - | 2128 | 183.1 | 24 | 342 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 735807 [722824, 764755] | 0.93x | 1.00x [0.95, 1.05] | - | - | 3661 | 200.5 | 24 | 268 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 794017 | 822752 | 1.04x [0.99, 1.08] |

### rr-zipf-svc16384@1.1

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1" services="16384"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 170088 [167321, 174534] | 1.00x | 1.06x [1.03, 1.08] | 723 | 1585 | 15916 | 721.9 | 63 | 270 | 0/0/10 | 200 | 0.060* | 0 (errors 0) |
| parta-off | 10 | 161163 [159707, 165607] | 0.95x | 1.00x | 762 | 1653 | 16398 | 722.3 | 64 | 264 | 0/0/10 | 200 | 0.062 | 0 (errors 0) |
| nocache | 10 | 313051 [310392, 318965] | 1.84x | 1.94x [1.89, 1.98] | 381 | 852 | 10193 | 719.1 | 67 | 318 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 155078 [153490, 157933] | 0.91x | 0.96x [0.94, 0.98] | 794 | 1697 | 16501 | 672.3 | 65 | 256 | 0/0/10 | 200 | 0.277 | 0 (errors 0) |
| admit | 10 | 287802 [283557, 295192] | 1.69x | 1.79x [1.74, 1.82] | 411 | 1004 | 11001 | 704.5 | 66 | 316 | 0/0/10 | 200 | 0.123 | 0 (errors 0) |
| lfu | 10 | 163111 [161075, 166618] | 0.96x | 1.01x [0.98, 1.03] | 754 | 1595 | 16068 | 683.0 | 65 | 261 | 0/0/10 | 200 | 0.311 | 0 (errors 0) |
| admit+lockfree | 10 | 293425 [290373, 301474] | 1.73x | 1.82x [1.77, 1.87] | 404 | 959 | 10653 | 580.4 | 67 | 313 | 0/0/10 | 200 | 0.358 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 285053 [282172, 291762] | 1.68x | 1.77x [1.72, 1.82] | 413 | 1029 | 10888 | 587.0 | 66 | 310 | 0/0/10 | 200 | 0.357 | 0 (errors 0) |
| stock-noprobe | 10 | 182583 [180071, 187192] | 1.07x | 1.13x [1.10, 1.17] | 673 | 1419 | 15285 | 603.1 | 65 | 279 | 0/0/10 | 0 | 0.019* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 311578 [307872, 318429] | 1.83x | 1.93x [1.88, 1.98] | 383 | 861 | 10214 | 719.4 | 67 | 317 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 159554 [158507, 164133] | 0.94x | 0.99x [0.96, 1.02] | 771 | 1659 | 16471 | 723.0 | 65 | 265 | 0/0/10 | 200 | 0.062 | 0 (errors 0) |
| parta-off-noprobe | 10 | 174059 [172158, 178619] | 1.02x | 1.08x [1.05, 1.11] | 708 | 1474 | 15724 | 602.8 | 67 | 274 | 0/0/10 | 0 | 0.019 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 314026 [309784, 317936] | 1.85x | 1.95x [1.89, 1.98] | 379 | 836 | 10106 | 636.8 | 69 | 316 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 158257 [156840, 162555] | 0.93x | 0.98x [0.96, 1.01] | 780 | 1644 | 16813 | 701.9 | 66 | 266 | 0/0/10 | 0 | 0.019 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 291759 [289442, 298692] | 1.72x | 1.81x [1.76, 1.85] | 406 | 935 | 10836 | 622.2 | 67 | 317 | 0/0/10 | 0 | 0.078 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 159663 [157531, 163006] | 0.94x | 0.99x [0.96, 1.01] | 770 | 1644 | 16658 | 724.6 | 65 | 266 | 0/0/10 | 0 | 0.022 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 289790 [286808, 295067] | 1.70x | 1.80x [1.75, 1.84] | 409 | 940 | 10918 | 626.5 | 67 | 316 | 0/0/10 | 0 | 0.077 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 282618 [279525, 286487] | 1.66x | 1.75x [1.70, 1.79] | 417 | 1000 | 11093 | 635.7 | 67 | 313 | 0/0/10 | 0 | 0.078 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 311764 [309039, 318496] | 1.83x | 1.93x [1.88, 1.98] | 381 | 835 | 10157 | 636.8 | 68 | 316 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 312927 [308645, 317828] | 1.84x | 1.94x [1.89, 1.98] | 382 | 835 | 10151 | 637.0 | 69 | 316 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 170088 | 182583 | 1.07x [1.04, 1.11] |
| parta-off | 161163 | 174059 | 1.08x [1.05, 1.11] |
| nocache | 313051 | 314026 | 1.00x [0.98, 1.02] |
| lockfree | 155078 | 158257 | 1.02x [1.00, 1.05] |
| admit | 287802 | 291759 | 1.01x [1.00, 1.04] |
| lfu | 163111 | 159663 | 0.98x [0.95, 1.00] |
| admit+lockfree | 293425 | 289790 | 0.99x [0.96, 1.01] |
| admit+trie+selrb+lockfree+optstore | 285053 | 282618 | 0.99x [0.96, 1.01] |
| parta-nocache | 311578 | 311764 | 1.00x [0.98, 1.02] |
| policy | 159554 | 312927 | 1.96x [1.91, 1.99] |

### pub0-zipf-pool16384@1.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5" pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 3036026 [3011849, 3043213] | 1.00x | 1.08x [1.06, 1.08] | - | - | 489 | 18.1 | 23 | 148 | 0/0/10 | 200 | 0.958* | 0 (errors 0) |
| parta-off | 10 | 2824096 [2806342, 2852458] | 0.93x | 1.00x | - | - | 519 | 18.1 | 24 | 147 | 0/0/10 | 200 | 0.958 | 0 (errors 0) |
| nocache | 10 | 3196232 [3088522, 3451123] | 1.05x | 1.13x [1.10, 1.19] | - | - | 1229 | 64.0 | 24 | 392 | 10/0/0 | 74 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 5215352 [5118972, 5257387] | 1.72x | 1.85x [1.81, 1.86] | - | - | 346 | 19.5 | 23 | 180 | 0/0/10 | 200 | 0.959 | 0 (errors 0) |
| admit | 10 | 3027466 [2965962, 3063389] | 1.00x | 1.07x [1.05, 1.08] | - | - | 536 | 17.9 | 23 | 162 | 0/0/10 | 200 | 0.963 | 0 (errors 0) |
| lfu | 10 | 5650264 [5576862, 5728439] | 1.86x | 2.00x [1.97, 2.02] | - | - | 338 | 19.2 | 24 | 191 | 0/0/10 | 200 | 0.967 | 0 (errors 0) |
| admit+lockfree | 10 | 5628889 [5558107, 5681786] | 1.85x | 1.99x [1.97, 2.01] | - | - | 337 | 18.4 | 24 | 190 | 0/0/10 | 200 | 0.963 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 4634210 [4617980, 4677642] | 1.53x | 1.64x [1.63, 1.65] | - | - | 359 | 23.2 | 23 | 167 | 0/0/10 | 200 | 0.963 | 0 (errors 0) |
| stock-noprobe | 10 | 3099270 [3058164, 3127137] | 1.02x | 1.10x [1.08, 1.10] | - | - | 471 | 18.0 | 24 | 146 | 0/0/10 | 0 | 0.958* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3489853 [3224952, 3660034] | 1.15x | 1.24x [1.15, 1.28] | - | - | 1120 | 64.0 | 24 | 390 | 10/0/0 | 78 | 0.000 | 0 (errors 0) |
| policy | 10 | 2816546 [2792756, 2873505] | 0.93x | 1.00x [0.99, 1.01] | - | - | 521 | 18.1 | 23 | 147 | 0/0/10 | 200 | 0.958 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 3036026 | 3099270 | 1.02x [1.01, 1.03] |

### pub8-zipf-pool16384@1.5

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5" pool="16384"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1680304 [1621230, 1751455] | 1.00x | 1.01x [0.94, 1.08] | - | - | 1972 | 147.4 | 23 | 331 | 0/0/10 | 200 | 0.517* | 0 (errors 0) |
| parta-off | 10 | 1661245 [1600373, 1751205] | 0.99x | 1.00x | - | - | 1991 | 147.5 | 24 | 330 | 0/0/10 | 200 | 0.521 | 0 (errors 0) |
| nocache | 10 | 1765158 [1718039, 1900841] | 1.05x | 1.06x [0.99, 1.17] | - | - | 1899 | 149.1 | 24 | 335 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1719115 [1661417, 1822102] | 1.02x | 1.03x [0.97, 1.12] | - | - | 1948 | 148.6 | 23 | 335 | 0/0/10 | 200 | 0.872 | 0 (errors 0) |
| admit | 10 | 1680712 [1624225, 1799328] | 1.00x | 1.01x [0.94, 1.11] | - | - | 1982 | 147.1 | 25 | 332 | 0/0/10 | 200 | 0.570 | 0 (errors 0) |
| lfu | 10 | 1748051 [1702980, 1868147] | 1.04x | 1.05x [0.98, 1.15] | - | - | 1923 | 147.8 | 24 | 335 | 0/0/10 | 200 | 0.896 | 0 (errors 0) |
| admit+lockfree | 10 | 1737964 [1682869, 1831182] | 1.03x | 1.05x [0.97, 1.13] | - | - | 1929 | 147.4 | 24 | 334 | 0/0/10 | 200 | 0.886 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1702437 [1631255, 1765176] | 1.01x | 1.02x [0.95, 1.09] | - | - | 1959 | 152.6 | 25 | 333 | 0/0/10 | 200 | 0.887 | 0 (errors 0) |
| stock-noprobe | 10 | 1747701 [1701420, 1869539] | 1.04x | 1.05x [0.99, 1.14] | - | - | 1920 | 138.9 | 24 | 334 | 0/0/10 | 0 | 0.361* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1817901 [1739970, 1915806] | 1.08x | 1.09x [1.01, 1.17] | - | - | 1856 | 148.8 | 24 | 336 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1670659 [1595372, 1776146] | 0.99x | 1.01x [0.93, 1.08] | - | - | 1977 | 147.4 | 24 | 329 | 0/0/10 | 200 | 0.517 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1680304 | 1747701 | 1.04x [0.99, 1.13] |

### rr-zipf-svc16384@1.5

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.5" services="16384"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 231216 [229111, 237113] | 1.00x | 1.04x [1.01, 1.06] | 521 | 1217 | 12992 | 639.6 | 65 | 300 | 0/0/10 | 200 | 0.043* | 0 (errors 0) |
| parta-off | 10 | 222695 [220089, 229858] | 0.96x | 1.00x | 543 | 1246 | 13348 | 641.2 | 65 | 296 | 0/0/10 | 200 | 0.044 | 0 (errors 0) |
| nocache | 10 | 326040 [324922, 333606] | 1.41x | 1.46x [1.43, 1.50] | 366 | 807 | 9685 | 656.7 | 67 | 315 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 215863 [212792, 220944] | 0.93x | 0.97x [0.94, 0.99] | 560 | 1247 | 13401 | 621.7 | 65 | 289 | 0/0/10 | 200 | 0.432 | 0 (errors 0) |
| admit | 10 | 319924 [317274, 324469] | 1.38x | 1.44x [1.40, 1.46] | 372 | 826 | 9883 | 646.3 | 67 | 315 | 0/0/10 | 200 | 0.086 | 0 (errors 0) |
| lfu | 10 | 229015 [226539, 235066] | 0.99x | 1.03x [1.00, 1.05] | 525 | 1175 | 12866 | 641.4 | 67 | 295 | 0/0/10 | 200 | 0.452 | 0 (errors 0) |
| admit+lockfree | 10 | 326823 [323668, 334723] | 1.41x | 1.47x [1.43, 1.50] | 364 | 796 | 9579 | 562.4 | 66 | 313 | 0/0/10 | 200 | 0.473 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 325399 [322873, 332497] | 1.41x | 1.46x [1.42, 1.49] | 366 | 812 | 9652 | 566.7 | 67 | 314 | 0/0/10 | 200 | 0.473 | 0 (errors 0) |
| stock-noprobe | 10 | 261078 [258236, 267478] | 1.13x | 1.17x [1.14, 1.19] | 459 | 1019 | 11819 | 570.9 | 67 | 308 | 0/0/10 | 0 | 0.001* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 326819 [322704, 332612] | 1.41x | 1.47x [1.43, 1.49] | 365 | 807 | 9671 | 656.6 | 67 | 315 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 325333 [323583, 331620] | 1.41x | 1.46x [1.42, 1.48] | 365 | 805 | 9680 | 656.6 | 67 | 315 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-off-noprobe | 10 | 254628 [251581, 260758] | 1.10x | 1.14x [1.11, 1.17] | 474 | 1032 | 12075 | 570.0 | 67 | 306 | 0/0/10 | 0 | 0.001 | probe off: 0 undelivered (errors 0) |
| nocache-noprobe | 10 | 327781 [325188, 335522] | 1.42x | 1.47x [1.43, 1.50] | 362 | 784 | 9540 | 595.2 | 67 | 313 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree-noprobe | 10 | 232355 [228402, 237032] | 1.00x | 1.04x [1.01, 1.07] | 518 | 1159 | 12911 | 646.5 | 65 | 299 | 0/0/10 | 0 | 0.001 | probe off: 0 undelivered (errors 0) |
| admit-noprobe | 10 | 322351 [319895, 326297] | 1.39x | 1.45x [1.41, 1.47] | 368 | 802 | 9752 | 591.8 | 67 | 314 | 0/0/10 | 0 | 0.010 | probe off: 0 undelivered (errors 0) |
| lfu-noprobe | 10 | 232231 [229805, 238428] | 1.00x | 1.04x [1.01, 1.07] | 516 | 1164 | 12890 | 664.9 | 67 | 299 | 0/0/10 | 0 | 0.001 | probe off: 0 undelivered (errors 0) |
| admit+lockfree-noprobe | 10 | 320473 [315367, 325902] | 1.39x | 1.44x [1.40, 1.46] | 372 | 805 | 9867 | 593.3 | 68 | 315 | 0/0/10 | 0 | 0.010 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 318240 [315505, 324586] | 1.38x | 1.43x [1.39, 1.45] | 372 | 822 | 9874 | 596.2 | 68 | 315 | 0/0/10 | 0 | 0.010 | probe off: 0 undelivered (errors 0) |
| parta-nocache-noprobe | 10 | 327033 [323055, 334402] | 1.41x | 1.47x [1.43, 1.50] | 364 | 790 | 9595 | 594.7 | 67 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy-noprobe | 10 | 326182 [324174, 332824] | 1.41x | 1.46x [1.43, 1.50] | 364 | 785 | 9601 | 594.9 | 68 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 231216 | 261078 | 1.13x [1.11, 1.15] |
| parta-off | 222695 | 254628 | 1.14x [1.11, 1.17] |
| nocache | 326040 | 327781 | 1.01x [0.98, 1.02] |
| lockfree | 215863 | 232355 | 1.08x [1.05, 1.10] |
| admit | 319924 | 322351 | 1.01x [0.99, 1.02] |
| lfu | 229015 | 232231 | 1.01x [0.99, 1.04] |
| admit+lockfree | 326823 | 320473 | 0.98x [0.96, 1.00] |
| admit+trie+selrb+lockfree+optstore | 325399 | 318240 | 0.98x [0.96, 1.00] |
| parta-nocache | 326819 | 327033 | 1.00x [0.98, 1.02] |
| policy | 325333 | 326182 | 1.00x [0.99, 1.02] |
