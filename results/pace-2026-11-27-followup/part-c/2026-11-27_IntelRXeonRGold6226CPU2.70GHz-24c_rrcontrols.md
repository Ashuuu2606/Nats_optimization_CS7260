# Part C: rrcontrols

- Date: 2026-11-27 12:43 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-03-007-28-2, Slurm job 7376551 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_rrcontrols_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh rrcontrols` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_rrcontrols_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_rrcontrols_calibration.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_rrcontrols_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### rr

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 156219 [152102, 160026] | 1.00x | 1.05x [1.02, 1.09] | 786 | 1806 | 16827 | 777.2 | 25 | 263 | 0/0/10 | 200 | 0.152* | 0 (errors 0) |
| parta-off | 10 | 148459 [142737, 152249] | 0.95x | 1.00x | 831 | 1868 | 17429 | 784.9 | 23 | 259 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| parta-off-noprobe | 10 | 286781 [279459, 293635] | 1.84x | 1.93x [1.88, 2.00] | 417 | 1072 | 10917 | 579.6 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 296607 [292760, 303265] | 1.90x | 2.00x [1.97, 2.07] | 393 | 1096 | 10574 | 739.4 | 24 | 314 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 318016 [313118, 325967] | 2.04x | 2.14x [2.11, 2.22] | 374 | 1001 | 9789 | 596.9 | 25 | 311 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 151830 [147919, 154069] | 0.97x | 1.02x [1.00, 1.06] | 813 | 1806 | 16760 | 692.2 | 23 | 254 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 265901 [259734, 270746] | 1.70x | 1.79x [1.75, 1.86] | 447 | 1143 | 11636 | 651.8 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 289355 [283725, 296251] | 1.85x | 1.95x [1.91, 2.02] | 400 | 1143 | 10782 | 694.6 | 25 | 312 | 0/0/10 | 200 | 0.329 | 0 (errors 0) |
| admit-noprobe | 10 | 313582 [307375, 320908] | 2.01x | 2.11x [2.07, 2.19] | 379 | 1009 | 9982 | 595.0 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 119027 [115186, 121144] | 0.76x | 0.80x [0.78, 0.83] | 1036 | 2314 | 20514 | 1012.4 | 25 | 244 | 0/0/10 | 200 | 0.167 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 245914 [240255, 250947] | 1.57x | 1.66x [1.62, 1.72] | 482 | 1250 | 12537 | 765.4 | 24 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 301123 [294574, 307852] | 1.93x | 2.03x [1.99, 2.10] | 385 | 1105 | 10245 | 571.0 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 311430 [305664, 318980] | 1.99x | 2.10x [2.06, 2.17] | 381 | 1019 | 10060 | 599.2 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 300554 [295629, 307797] | 1.92x | 2.02x [1.99, 2.09] | 386 | 1111 | 10227 | 570.9 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 312353 [306524, 318353] | 2.00x | 2.10x [2.06, 2.18] | 380 | 1015 | 10033 | 599.5 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 290365 [283424, 296317] | 1.86x | 1.96x [1.90, 2.02] | 411 | 1065 | 10808 | 581.5 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 296883 [290863, 301566] | 1.90x | 2.00x [1.96, 2.07] | 393 | 1092 | 10584 | 739.7 | 23 | 314 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 317519 [311115, 324934] | 2.03x | 2.14x [2.10, 2.22] | 374 | 1004 | 9802 | 596.6 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 146734 [142579, 150255] | 0.94x | 0.99x [0.96, 1.03] | 841 | 1887 | 17546 | 788.1 | 24 | 257 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| policy-noprobe | 10 | 317175 [312486, 321734] | 2.03x | 2.14x [2.10, 2.21] | 374 | 998 | 9803 | 596.6 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 156219 | 290365 | 1.86x [1.81, 1.91] |
| parta-off | 148459 | 286781 | 1.93x [1.88, 2.00] |
| nocache | 296607 | 318016 | 1.07x [1.05, 1.09] |
| lockfree | 151830 | 265901 | 1.75x [1.71, 1.79] |
| admit | 289355 | 313582 | 1.08x [1.06, 1.11] |
| trie+selrb | 119027 | 245914 | 2.07x [2.02, 2.13] |
| admit+trie+selrb+lockfree | 301123 | 311430 | 1.03x [1.01, 1.05] |
| admit+trie+selrb+lockfree+optstore | 300554 | 312353 | 1.04x [1.02, 1.06] |
| parta-nocache | 296883 | 317519 | 1.07x [1.05, 1.09] |
| policy | 146734 | 317175 | 2.16x [2.11, 2.22] |

### rr-wchurn1k

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 133316 [129667, 136464] | 1.00x | 1.05x [1.02, 1.08] | 919 | 2134 | 18188 | 834.5 | 23 | 243 | 0/0/10 | 2200 | 0.216* | 0 (errors 0) |
| parta-off | 10 | 127181 [124078, 129256] | 0.95x | 1.00x | 965 | 2184 | 18724 | 837.1 | 23 | 239 | 0/0/10 | 2200 | 0.216 | 0 (errors 0) |
| parta-off-noprobe | 10 | 128268 [125735, 131761] | 0.96x | 1.01x [0.99, 1.04] | 958 | 2169 | 18615 | 831.2 | 23 | 239 | 0/0/10 | 2000 | 0.214 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 271377 [266471, 276532] | 2.04x | 2.13x [2.09, 2.18] | 410 | 1313 | 11159 | 872.2 | 23 | 303 | 0/0/10 | 2200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 271920 [268025, 279454] | 2.04x | 2.14x [2.10, 2.19] | 410 | 1302 | 11101 | 863.7 | 24 | 303 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 142172 [137347, 143858] | 1.07x | 1.12x [1.08, 1.14] | 864 | 1976 | 17040 | 713.1 | 25 | 242 | 0/0/10 | 2199 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 142286 [138610, 145178] | 1.07x | 1.12x [1.09, 1.15] | 863 | 1953 | 17000 | 711.3 | 24 | 242 | 0/0/10 | 2000 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 254062 [248880, 258895] | 1.91x | 2.00x [1.96, 2.05] | 432 | 1410 | 11674 | 795.9 | 24 | 297 | 0/0/10 | 2199 | 0.448 | 0 (errors 0) |
| admit-noprobe | 10 | 257007 [251995, 262675] | 1.93x | 2.02x [1.98, 2.07] | 427 | 1412 | 11540 | 789.3 | 23 | 297 | 0/0/10 | 2000 | 0.440 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 109751 [107132, 111207] | 0.82x | 0.86x [0.84, 0.88] | 1124 | 2505 | 21296 | 1069.0 | 24 | 234 | 0/0/10 | 2200 | 0.219 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 110329 [107395, 112440] | 0.83x | 0.87x [0.85, 0.89] | 1115 | 2476 | 21209 | 1071.6 | 23 | 234 | 0/0/10 | 2000 | 0.221 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 285162 [279130, 291444] | 2.14x | 2.24x [2.19, 2.30] | 392 | 1268 | 10325 | 519.7 | 25 | 295 | 0/0/10 | 2199 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 286500 [282168, 295433] | 2.15x | 2.25x [2.21, 2.31] | 390 | 1271 | 10279 | 518.9 | 24 | 295 | 0/0/10 | 1999 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 285286 [278948, 290327] | 2.14x | 2.24x [2.19, 2.30] | 391 | 1278 | 10313 | 519.6 | 24 | 294 | 0/0/10 | 2200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 285897 [280956, 294715] | 2.14x | 2.25x [2.21, 2.31] | 390 | 1279 | 10271 | 518.9 | 24 | 294 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 134881 [131589, 138917] | 1.01x | 1.06x [1.03, 1.09] | 908 | 2092 | 18050 | 830.6 | 23 | 244 | 0/0/10 | 2000 | 0.211* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 270332 [264486, 276780] | 2.03x | 2.13x [2.08, 2.18] | 412 | 1315 | 11205 | 870.5 | 23 | 304 | 0/0/10 | 2200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 271187 [266975, 278064] | 2.03x | 2.13x [2.09, 2.19] | 411 | 1301 | 11135 | 867.5 | 24 | 303 | 0/0/10 | 2000 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 126704 [123221, 128830] | 0.95x | 1.00x [0.97, 1.02] | 970 | 2211 | 18854 | 839.1 | 24 | 239 | 0/0/10 | 2200 | 0.219 | 0 (errors 0) |
| policy-noprobe | 10 | 127580 [124701, 130012] | 0.96x | 1.00x [0.98, 1.03] | 964 | 2175 | 18691 | 837.5 | 24 | 238 | 0/0/10 | 2000 | 0.217 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 133316 | 134881 | 1.01x [0.99, 1.04] |
| parta-off | 127181 | 128268 | 1.01x [0.99, 1.04] |
| nocache | 271377 | 271920 | 1.00x [0.99, 1.02] |
| lockfree | 142172 | 142286 | 1.00x [0.98, 1.03] |
| admit | 254062 | 257007 | 1.01x [0.99, 1.03] |
| trie+selrb | 109751 | 110329 | 1.01x [0.98, 1.03] |
| admit+trie+selrb+lockfree | 285162 | 286500 | 1.00x [0.99, 1.03] |
| admit+trie+selrb+lockfree+optstore | 285286 | 285897 | 1.00x [0.98, 1.03] |
| parta-nocache | 270332 | 271187 | 1.00x [0.98, 1.02] |
| policy | 126704 | 127580 | 1.01x [0.98, 1.03] |

### rr-wchurn10k

traffic=reqrep conns=4 subs=0 wchurn=10000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 56179 [55550, 56672] | 1.00x | 1.01x [1.00, 1.02] | 2104 | 5608 | 27861 | 1096.3 | 24 | 157 | 0/0/10 | 20454 | 0.235* | 0 (errors 0) |
| parta-off | 10 | 55522 [55363, 56583] | 0.99x | 1.00x | 2122 | 5714 | 28186 | 1099.4 | 25 | 158 | 0/0/10 | 20633 | 0.235 | 0 (errors 0) |
| parta-off-noprobe | 10 | 55750 [54859, 56399] | 0.99x | 1.00x [0.99, 1.01] | 2128 | 5637 | 28136 | 1091.5 | 24 | 157 | 0/0/10 | 20164 | 0.234 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 61726 [61571, 62242] | 1.10x | 1.11x [1.10, 1.12] | 1895 | 5302 | 22060 | 1128.6 | 25 | 137 | 0/0/10 | 20787 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 61787 [61065, 63407] | 1.10x | 1.11x [1.10, 1.13] | 1899 | 5297 | 21979 | 1123.5 | 23 | 136 | 0/0/10 | 20336 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 57495 [56359, 57840] | 1.02x | 1.04x [1.02, 1.04] | 2059 | 5510 | 27292 | 958.1 | 25 | 156 | 0/0/10 | 20677 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 57102 [56694, 57735] | 1.02x | 1.03x [1.01, 1.04] | 2064 | 5540 | 27016 | 954.1 | 25 | 155 | 0/0/10 | 20410 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 55473 [55166, 55719] | 0.99x | 1.00x [0.99, 1.00] | 2142 | 5696 | 31250 | 1118.8 | 25 | 175 | 0/0/10 | 20932 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 55595 [55100, 56021] | 0.99x | 1.00x [0.99, 1.01] | 2139 | 5660 | 30964 | 1109.3 | 23 | 172 | 0/0/10 | 20237 | 0.477 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 60694 [60313, 61242] | 1.08x | 1.09x [1.08, 1.10] | 1929 | 5290 | 25141 | 1305.3 | 23 | 154 | 0/0/10 | 20773 | 0.235 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 60560 [59980, 60943] | 1.08x | 1.09x [1.08, 1.10] | 1939 | 5306 | 25014 | 1298.4 | 23 | 152 | 0/0/10 | 20478 | 0.233 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 62317 [61524, 63392] | 1.11x | 1.12x [1.11, 1.13] | 1862 | 5282 | 20810 | 742.1 | 25 | 130 | 0/0/10 | 20868 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 61435 [60960, 61853] | 1.09x | 1.11x [1.09, 1.11] | 1903 | 5351 | 20913 | 738.7 | 25 | 128 | 0/0/10 | 20385 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 62303 [62001, 62634] | 1.11x | 1.12x [1.11, 1.13] | 1871 | 5284 | 20907 | 740.8 | 24 | 131 | 0/0/10 | 20910 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 61576 [60809, 62114] | 1.10x | 1.11x [1.09, 1.12] | 1897 | 5360 | 21007 | 737.1 | 24 | 130 | 0/0/10 | 20397 | 0.482 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 55959 [55591, 56458] | 1.00x | 1.01x [1.00, 1.01] | 2114 | 5652 | 27628 | 1090.4 | 24 | 156 | 0/0/10 | 20089 | 0.234* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 62007 [61207, 62535] | 1.10x | 1.12x [1.10, 1.13] | 1880 | 5300 | 22074 | 1130.3 | 24 | 137 | 0/0/10 | 20817 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 61591 [61068, 62272] | 1.10x | 1.11x [1.09, 1.12] | 1898 | 5319 | 22081 | 1123.5 | 23 | 137 | 0/0/10 | 20504 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 55291 [54879, 55816] | 0.98x | 1.00x [0.99, 1.00] | 2131 | 5779 | 28421 | 1098.2 | 25 | 158 | 0/0/10 | 20449 | 0.235 | 0 (errors 0) |
| policy-noprobe | 10 | 55260 [54837, 56017] | 0.98x | 1.00x [0.98, 1.00] | 2146 | 5696 | 28294 | 1093.9 | 23 | 157 | 0/0/10 | 20168 | 0.234 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 56179 | 55959 | 1.00x [0.99, 1.00] |
| parta-off | 55522 | 55750 | 1.00x [0.99, 1.01] |
| nocache | 61726 | 61787 | 1.00x [0.99, 1.01] |
| lockfree | 57495 | 57102 | 0.99x [0.99, 1.01] |
| admit | 55473 | 55595 | 1.00x [1.00, 1.01] |
| trie+selrb | 60694 | 60560 | 1.00x [0.99, 1.00] |
| admit+trie+selrb+lockfree | 62317 | 61435 | 0.99x [0.97, 0.99] |
| admit+trie+selrb+lockfree+optstore | 62303 | 61576 | 0.99x [0.98, 0.99] |
| parta-nocache | 62007 | 61591 | 0.99x [0.98, 1.01] |
| policy | 55291 | 55260 | 1.00x [0.99, 1.01] |

### rr-lchurn10k

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 60963 [60658, 61580] | 1.00x | 1.00x [0.98, 1.01] | 1925 | 5362 | 23120 | 1050.1 | 25 | 142 | 0/0/10 | 20885 | 0.234* | 0 (errors 0) |
| parta-off | 10 | 61251 [60298, 61926] | 1.00x | 1.00x | 1913 | 5308 | 23388 | 1049.5 | 23 | 142 | 0/0/10 | 20822 | 0.234 | 0 (errors 0) |
| parta-off-noprobe | 10 | 60290 [59966, 60831] | 0.99x | 0.98x [0.97, 1.00] | 1943 | 5402 | 23213 | 1045.6 | 25 | 141 | 0/0/10 | 20304 | 0.233 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 61965 [60970, 62767] | 1.02x | 1.01x [1.00, 1.03] | 1888 | 5307 | 21903 | 1100.3 | 23 | 136 | 0/0/10 | 20767 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 61068 [60765, 62354] | 1.00x | 1.00x [0.99, 1.02] | 1909 | 5353 | 21831 | 1095.6 | 24 | 134 | 0/0/10 | 20292 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 61245 [60683, 62195] | 1.00x | 1.00x [0.99, 1.02] | 1911 | 5329 | 22562 | 919.6 | 24 | 139 | 0/0/10 | 20932 | 0.240 | 0 (errors 0) |
| lockfree-noprobe | 10 | 60476 [60299, 61335] | 0.99x | 0.99x [0.98, 1.01] | 1931 | 5350 | 22577 | 914.5 | 23 | 138 | 0/0/10 | 20275 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 61646 [60934, 62186] | 1.01x | 1.01x [0.99, 1.02] | 1894 | 5329 | 21795 | 1018.5 | 25 | 135 | 0/0/10 | 20783 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 61239 [60349, 62501] | 1.00x | 1.00x [0.99, 1.02] | 1910 | 5359 | 21724 | 1012.8 | 23 | 134 | 0/0/10 | 20326 | 0.477 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 59938 [59544, 60653] | 0.98x | 0.98x [0.97, 0.99] | 1959 | 5363 | 25153 | 1278.5 | 24 | 150 | 0/0/10 | 20727 | 0.235 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 59896 [59088, 60482] | 0.98x | 0.98x [0.97, 0.99] | 1958 | 5389 | 24964 | 1272.1 | 23 | 150 | 0/0/10 | 20292 | 0.233 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 62135 [61591, 62769] | 1.02x | 1.01x [1.00, 1.03] | 1883 | 5298 | 20693 | 713.1 | 23 | 129 | 0/0/10 | 20735 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 61133 [60573, 62128] | 1.00x | 1.00x [0.99, 1.02] | 1911 | 5406 | 20739 | 709.8 | 23 | 128 | 0/0/10 | 20403 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 61882 [61091, 62397] | 1.02x | 1.01x [1.00, 1.02] | 1886 | 5336 | 20832 | 713.8 | 24 | 129 | 0/0/10 | 20815 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 61195 [60705, 62000] | 1.00x | 1.00x [0.99, 1.02] | 1904 | 5373 | 20869 | 710.5 | 24 | 128 | 0/0/10 | 20428 | 0.482 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 60969 [60042, 61807] | 1.00x | 1.00x [0.98, 1.01] | 1926 | 5327 | 23028 | 1044.8 | 24 | 141 | 0/0/10 | 20507 | 0.233* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 61452 [61033, 62254] | 1.01x | 1.00x [0.99, 1.02] | 1903 | 5331 | 21951 | 1100.5 | 25 | 136 | 0/0/10 | 20910 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 60979 [60520, 61994] | 1.00x | 1.00x [0.98, 1.01] | 1920 | 5378 | 21958 | 1096.2 | 24 | 134 | 0/0/10 | 20383 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 60694 [60466, 61607] | 1.00x | 0.99x [0.98, 1.01] | 1920 | 5340 | 23327 | 1051.1 | 24 | 143 | 0/0/10 | 20852 | 0.235 | 0 (errors 0) |
| policy-noprobe | 10 | 60292 [59756, 61408] | 0.99x | 0.98x [0.97, 1.00] | 1944 | 5381 | 23377 | 1046.3 | 25 | 142 | 0/0/10 | 20353 | 0.233 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 60963 | 60969 | 1.00x [0.99, 1.01] |
| parta-off | 61251 | 60290 | 0.98x [0.97, 1.00] |
| nocache | 61965 | 61068 | 0.99x [0.98, 1.00] |
| lockfree | 61245 | 60476 | 0.99x [0.98, 1.00] |
| admit | 61646 | 61239 | 0.99x [0.98, 1.01] |
| trie+selrb | 59938 | 59896 | 1.00x [0.99, 1.01] |
| admit+trie+selrb+lockfree | 62135 | 61133 | 0.98x [0.98, 1.00] |
| admit+trie+selrb+lockfree+optstore | 61882 | 61195 | 0.99x [0.98, 1.00] |
| parta-nocache | 61452 | 60979 | 0.99x [0.98, 1.00] |
| policy | 60694 | 60292 | 0.99x [0.98, 1.00] |

### rr-cchurn500

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=500 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 154643 [150120, 158987] | 1.00x | 1.06x [1.03, 1.10] | 787 | 1936 | 17107 | 897.2 | 30 | 265 | 0/0/10 | 2182 | 0.157* | 0 (errors 0) |
| parta-off | 10 | 145341 [140168, 148564] | 0.94x | 1.00x | 839 | 2029 | 17818 | 909.9 | 30 | 259 | 0/0/10 | 2182 | 0.160 | 0 (errors 0) |
| parta-off-noprobe | 10 | 161283 [156645, 165970] | 1.04x | 1.11x [1.07, 1.15] | 748 | 1894 | 16617 | 815.4 | 30 | 268 | 0/0/10 | 1984 | 0.117 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 297493 [291294, 304343] | 1.92x | 2.05x [2.00, 2.12] | 391 | 1162 | 10636 | 803.8 | 31 | 317 | 0/0/10 | 2182 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 301288 [295886, 306310] | 1.95x | 2.07x [2.02, 2.14] | 386 | 1154 | 10460 | 747.8 | 31 | 316 | 0/0/10 | 1984 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 150063 [145946, 152025] | 0.97x | 1.03x [1.00, 1.07] | 812 | 1957 | 17097 | 820.1 | 31 | 257 | 0/0/10 | 2182 | 0.230 | 0 (errors 0) |
| lockfree-noprobe | 10 | 149581 [146057, 151602] | 0.97x | 1.03x [1.00, 1.06] | 815 | 1972 | 17226 | 835.5 | 30 | 258 | 0/0/10 | 1983 | 0.229 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 221370 [213052, 229203] | 1.43x | 1.52x [1.47, 1.58] | 474 | 1834 | 13318 | 807.6 | 31 | 296 | 0/0/10 | 2183 | 0.277 | 0 (errors 0) |
| admit-noprobe | 10 | 225621 [219437, 234177] | 1.46x | 1.55x [1.51, 1.61] | 466 | 1819 | 13045 | 744.8 | 31 | 296 | 0/0/10 | 1986 | 0.189 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 117889 [114118, 119624] | 0.76x | 0.81x [0.79, 0.84] | 1044 | 2436 | 20845 | 1100.0 | 31 | 246 | 0/0/10 | 2182 | 0.185 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 127650 [124091, 129883] | 0.83x | 0.88x [0.85, 0.91] | 962 | 2301 | 19696 | 1011.9 | 31 | 252 | 0/0/10 | 1983 | 0.142 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 300239 [295189, 307794] | 1.94x | 2.07x [2.02, 2.13] | 385 | 1142 | 10268 | 577.5 | 32 | 308 | 0/0/10 | 2182 | 0.482 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 297095 [291672, 303561] | 1.92x | 2.04x [2.00, 2.11] | 389 | 1159 | 10445 | 629.3 | 32 | 311 | 0/0/10 | 1984 | 0.477 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 299908 [294514, 306197] | 1.94x | 2.06x [2.02, 2.13] | 385 | 1143 | 10275 | 577.8 | 32 | 308 | 0/0/10 | 2182 | 0.482 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 296520 [291239, 300675] | 1.92x | 2.04x [2.00, 2.11] | 389 | 1178 | 10437 | 629.0 | 32 | 310 | 0/0/10 | 1984 | 0.477 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 171628 [166022, 176259] | 1.11x | 1.18x [1.14, 1.22] | 697 | 1830 | 15868 | 801.4 | 32 | 273 | 0/0/10 | 1983 | 0.114* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 295882 [291426, 302812] | 1.91x | 2.04x [1.99, 2.10] | 393 | 1166 | 10690 | 805.0 | 31 | 317 | 0/0/10 | 2182 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 299922 [294643, 306845] | 1.94x | 2.06x [2.02, 2.13] | 388 | 1155 | 10540 | 748.1 | 31 | 316 | 0/0/10 | 1984 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 144414 [139467, 146883] | 0.93x | 0.99x [0.96, 1.03] | 846 | 2046 | 17904 | 911.6 | 31 | 259 | 0/0/10 | 2182 | 0.161 | 0 (errors 0) |
| policy-noprobe | 10 | 159835 [154890, 163338] | 1.03x | 1.10x [1.07, 1.14] | 755 | 1903 | 16722 | 817.6 | 31 | 267 | 0/0/10 | 1983 | 0.118 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 154643 | 171628 | 1.11x [1.07, 1.14] |
| parta-off | 145341 | 161283 | 1.11x [1.07, 1.15] |
| nocache | 297493 | 301288 | 1.01x [0.99, 1.03] |
| lockfree | 150063 | 149581 | 1.00x [0.97, 1.02] |
| admit | 221370 | 225621 | 1.02x [0.99, 1.06] |
| trie+selrb | 117889 | 127650 | 1.08x [1.05, 1.11] |
| admit+trie+selrb+lockfree | 300239 | 297095 | 0.99x [0.97, 1.01] |
| admit+trie+selrb+lockfree+optstore | 299908 | 296520 | 0.99x [0.97, 1.00] |
| parta-nocache | 295882 | 299922 | 1.01x [0.99, 1.03] |
| policy | 144414 | 159835 | 1.11x [1.07, 1.14] |

### rr-oldreq

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 86183 [84315, 88161] | 1.00x | 1.04x [1.02, 1.07] | 1459 | 2850 | 28427 | 1976.1 | 23 | 245 | 0/0/10 | 172529 | 0.500* | 0 (errors 0) |
| parta-off | 10 | 82674 [80492, 83870] | 0.96x | 1.00x | 1519 | 2972 | 29186 | 1977.0 | 24 | 242 | 0/0/10 | 165526 | 0.500 | 0 (errors 0) |
| parta-off-noprobe | 10 | 84242 [81761, 85615] | 0.98x | 1.02x [0.99, 1.05] | 1493 | 2889 | 28669 | 1973.9 | 25 | 242 | 0/0/10 | 168457 | 0.500 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 84972 [82570, 86761] | 0.99x | 1.03x [1.00, 1.05] | 1484 | 2870 | 28338 | 2070.6 | 23 | 241 | 0/0/10 | 170115 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 85381 [82776, 86613] | 0.99x | 1.03x [1.01, 1.06] | 1477 | 2843 | 28215 | 2066.9 | 25 | 241 | 0/0/10 | 170738 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 102288 [99264, 103927] | 1.19x | 1.24x [1.21, 1.27] | 1225 | 2480 | 25609 | 1446.0 | 25 | 262 | 0/0/10 | 204742 | 0.500 | 0 (errors 0) |
| lockfree-noprobe | 10 | 104174 [102055, 105967] | 1.21x | 1.26x [1.23, 1.29] | 1203 | 2415 | 25159 | 1439.8 | 23 | 263 | 0/0/10 | 208324 | 0.500 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 83286 [80907, 84412] | 0.97x | 1.01x [0.98, 1.03] | 1515 | 2887 | 28983 | 1978.0 | 24 | 242 | 0/0/10 | 166745 | 0.499 | 0 (errors 0) |
| admit-noprobe | 10 | 84304 [82719, 86020] | 0.98x | 1.02x [1.00, 1.05] | 1493 | 2863 | 28679 | 1974.4 | 24 | 242 | 0/0/10 | 168578 | 0.500 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 76997 [75222, 78113] | 0.89x | 0.93x [0.91, 0.96] | 1640 | 3159 | 30807 | 2006.0 | 23 | 238 | 0/0/10 | 154168 | 0.500 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 78255 [76558, 79626] | 0.91x | 0.95x [0.92, 0.97] | 1611 | 3126 | 30474 | 2001.4 | 23 | 238 | 0/0/10 | 156487 | 0.500 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 99190 [96686, 100696] | 1.15x | 1.20x [1.17, 1.23] | 1267 | 2502 | 25400 | 1368.6 | 24 | 252 | 0/0/10 | 198542 | 0.499 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 100407 [98341, 101999] | 1.17x | 1.21x [1.19, 1.25] | 1250 | 2472 | 25147 | 1365.5 | 25 | 252 | 0/0/10 | 200769 | 0.500 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 104756 [102559, 105611] | 1.22x | 1.27x [1.24, 1.30] | 1196 | 2395 | 24511 | 1366.7 | 24 | 257 | 0/0/10 | 209683 | 0.500 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 106071 [103777, 107440] | 1.23x | 1.28x [1.25, 1.32] | 1182 | 2369 | 24229 | 1364.3 | 24 | 257 | 0/0/10 | 212119 | 0.500 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 88022 [86000, 90301] | 1.02x | 1.06x [1.04, 1.09] | 1430 | 2776 | 27876 | 1973.0 | 23 | 246 | 0/0/10 | 176007 | 0.500* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 81587 [79535, 82801] | 0.95x | 0.99x [0.96, 1.01] | 1542 | 2972 | 29232 | 2070.5 | 23 | 239 | 0/0/10 | 163354 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 82227 [79741, 83344] | 0.95x | 0.99x [0.97, 1.02] | 1533 | 2940 | 28990 | 2067.1 | 23 | 239 | 0/0/10 | 164433 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 82128 [79769, 83384] | 0.95x | 0.99x [0.96, 1.02] | 1531 | 2984 | 29251 | 1977.8 | 23 | 241 | 0/0/10 | 164429 | 0.500 | 0 (errors 0) |
| policy-noprobe | 10 | 83506 [81340, 85131] | 0.97x | 1.01x [0.99, 1.04] | 1507 | 2895 | 28872 | 1973.8 | 23 | 241 | 0/0/10 | 166991 | 0.500 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 86183 | 88022 | 1.02x [1.00, 1.04] |
| parta-off | 82674 | 84242 | 1.02x [0.99, 1.05] |
| nocache | 84972 | 85381 | 1.00x [0.98, 1.03] |
| lockfree | 102288 | 104174 | 1.02x [1.00, 1.04] |
| admit | 83286 | 84304 | 1.01x [0.99, 1.04] |
| trie+selrb | 76997 | 78255 | 1.02x [0.99, 1.04] |
| admit+trie+selrb+lockfree | 99190 | 100407 | 1.01x [0.99, 1.04] |
| admit+trie+selrb+lockfree+optstore | 104756 | 106071 | 1.01x [0.99, 1.04] |
| parta-nocache | 81587 | 82227 | 1.01x [0.98, 1.03] |
| policy | 82128 | 83506 | 1.02x [0.99, 1.04] |

### rr-wchurn@0

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 157138 [152604, 160797] | 1.00x | 1.06x [1.03, 1.10] | 781 | 1799 | 16766 | 776.6 | 23 | 264 | 0/0/10 | 200 | 0.152* | 0 (errors 0) |
| parta-off | 10 | 148002 [143352, 151322] | 0.94x | 1.00x | 832 | 1889 | 17491 | 786.1 | 24 | 259 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| parta-off-noprobe | 10 | 286038 [278895, 292978] | 1.82x | 1.93x [1.89, 1.99] | 418 | 1071 | 10947 | 580.3 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 295636 [291819, 304310] | 1.88x | 2.00x [1.96, 2.06] | 394 | 1099 | 10590 | 740.1 | 24 | 315 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 318735 [312313, 323357] | 2.03x | 2.15x [2.11, 2.22] | 373 | 997 | 9771 | 596.8 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 151510 [148254, 154376] | 0.96x | 1.02x [1.00, 1.06] | 814 | 1822 | 16712 | 692.2 | 25 | 254 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 265284 [259456, 271364] | 1.69x | 1.79x [1.75, 1.84] | 448 | 1148 | 11638 | 651.8 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 288615 [284057, 294465] | 1.84x | 1.95x [1.91, 2.01] | 402 | 1140 | 10810 | 694.8 | 24 | 312 | 0/0/10 | 200 | 0.330 | 0 (errors 0) |
| admit-noprobe | 10 | 313631 [308078, 318546] | 2.00x | 2.12x [2.08, 2.18] | 379 | 1006 | 9975 | 595.0 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 119249 [115525, 121201] | 0.76x | 0.81x [0.78, 0.83] | 1035 | 2320 | 20458 | 1012.4 | 23 | 244 | 0/0/10 | 200 | 0.167 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 247133 [240677, 251538] | 1.57x | 1.67x [1.63, 1.72] | 480 | 1247 | 12473 | 765.9 | 25 | 308 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 300644 [295387, 306543] | 1.91x | 2.03x [1.99, 2.09] | 386 | 1106 | 10254 | 570.5 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 311007 [306666, 318334] | 1.98x | 2.10x [2.06, 2.17] | 383 | 1012 | 10063 | 599.3 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 301064 [295243, 305237] | 1.92x | 2.03x [1.99, 2.09] | 385 | 1115 | 10221 | 571.1 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 311625 [306327, 316257] | 1.98x | 2.11x [2.07, 2.17] | 381 | 1012 | 10040 | 599.5 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 289645 [283275, 294182] | 1.84x | 1.96x [1.91, 2.02] | 412 | 1066 | 10834 | 581.3 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 296189 [290418, 300924] | 1.88x | 2.00x [1.96, 2.06] | 394 | 1094 | 10607 | 739.5 | 24 | 314 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 316748 [312359, 323489] | 2.02x | 2.14x [2.10, 2.22] | 375 | 999 | 9815 | 596.6 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 146299 [142560, 150706] | 0.93x | 0.99x [0.97, 1.02] | 844 | 1906 | 17553 | 788.0 | 24 | 257 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| policy-noprobe | 10 | 316654 [311116, 321673] | 2.02x | 2.14x [2.10, 2.21] | 375 | 1000 | 9815 | 596.6 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 157138 | 289645 | 1.84x [1.79, 1.90] |
| parta-off | 148002 | 286038 | 1.93x [1.89, 1.99] |
| nocache | 295636 | 318735 | 1.08x [1.05, 1.09] |
| lockfree | 151510 | 265284 | 1.75x [1.71, 1.79] |
| admit | 288615 | 313631 | 1.09x [1.07, 1.10] |
| trie+selrb | 119249 | 247133 | 2.07x [2.02, 2.13] |
| admit+trie+selrb+lockfree | 300644 | 311007 | 1.03x [1.02, 1.06] |
| admit+trie+selrb+lockfree+optstore | 301064 | 311625 | 1.04x [1.02, 1.06] |
| parta-nocache | 296189 | 316748 | 1.07x [1.05, 1.09] |
| policy | 146299 | 316654 | 2.16x [2.11, 2.21] |

### rr-wchurn@100

traffic=reqrep conns=4 subs=0 wchurn=100 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 154285 [149405, 157427] | 1.00x | 1.06x [1.03, 1.09] | 794 | 1854 | 16946 | 784.5 | 24 | 261 | 0/0/10 | 400 | 0.158* | 0 (errors 0) |
| parta-off | 10 | 145283 [141317, 148581] | 0.94x | 1.00x | 846 | 1939 | 17577 | 792.3 | 25 | 255 | 0/0/10 | 400 | 0.161 | 0 (errors 0) |
| parta-off-noprobe | 10 | 202883 [195915, 206098] | 1.31x | 1.40x [1.35, 1.44] | 563 | 1624 | 14029 | 644.5 | 24 | 285 | 0/0/10 | 200 | 0.055 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 293312 [289427, 300867] | 1.90x | 2.02x [1.98, 2.07] | 396 | 1129 | 10636 | 756.6 | 24 | 312 | 0/0/10 | 400 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 306746 [301363, 311438] | 1.99x | 2.11x [2.07, 2.16] | 382 | 1079 | 10149 | 655.2 | 24 | 312 | 0/0/10 | 200 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 150759 [147591, 152496] | 0.98x | 1.04x [1.01, 1.06] | 818 | 1833 | 16737 | 693.9 | 24 | 252 | 0/0/10 | 400 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 148469 [144070, 151307] | 0.96x | 1.02x [0.99, 1.05] | 830 | 1870 | 17193 | 756.6 | 24 | 256 | 0/0/10 | 200 | 0.218 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 286008 [280904, 289951] | 1.85x | 1.97x [1.93, 2.02] | 402 | 1187 | 10838 | 702.6 | 24 | 310 | 0/0/10 | 400 | 0.340 | 0 (errors 0) |
| admit-noprobe | 10 | 293312 [288725, 301074] | 1.90x | 2.02x [1.98, 2.07] | 396 | 1147 | 10572 | 641.1 | 24 | 310 | 0/0/10 | 200 | 0.132 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 118157 [114687, 119897] | 0.77x | 0.81x [0.79, 0.83] | 1044 | 2371 | 20584 | 1016.3 | 25 | 243 | 0/0/10 | 400 | 0.173 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 156387 [150686, 158917] | 1.01x | 1.08x [1.04, 1.10] | 753 | 2026 | 17126 | 854.2 | 24 | 268 | 0/0/10 | 200 | 0.069 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 298388 [293926, 305452] | 1.93x | 2.05x [2.01, 2.11] | 387 | 1138 | 10241 | 561.9 | 24 | 306 | 0/0/10 | 400 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 293764 [288121, 299227] | 1.90x | 2.02x [1.98, 2.07] | 394 | 1142 | 10528 | 623.7 | 24 | 310 | 0/0/10 | 200 | 0.329 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 297961 [293503, 305275] | 1.93x | 2.05x [2.01, 2.11] | 387 | 1139 | 10265 | 561.7 | 24 | 306 | 0/0/10 | 400 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 293258 [287503, 299522] | 1.90x | 2.02x [1.97, 2.07] | 395 | 1147 | 10541 | 625.5 | 25 | 309 | 0/0/10 | 200 | 0.329 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 211474 [205845, 217856] | 1.37x | 1.46x [1.43, 1.51] | 537 | 1583 | 13552 | 642.8 | 25 | 289 | 0/0/10 | 200 | 0.053* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 292992 [289012, 298334] | 1.90x | 2.02x [1.98, 2.06] | 396 | 1130 | 10689 | 753.3 | 24 | 313 | 0/0/10 | 400 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 304860 [299985, 311071] | 1.98x | 2.10x [2.06, 2.15] | 384 | 1083 | 10191 | 656.4 | 24 | 311 | 0/0/10 | 200 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 144354 [140506, 147067] | 0.94x | 0.99x [0.97, 1.02] | 853 | 1934 | 17664 | 793.4 | 23 | 255 | 0/0/10 | 400 | 0.161 | 0 (errors 0) |
| policy-noprobe | 10 | 200456 [193072, 205658] | 1.30x | 1.38x [1.34, 1.42] | 571 | 1635 | 14185 | 644.6 | 25 | 284 | 0/0/10 | 200 | 0.055 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 154285 | 211474 | 1.37x [1.35, 1.43] |
| parta-off | 145283 | 202883 | 1.40x [1.35, 1.44] |
| nocache | 293312 | 306746 | 1.05x [1.02, 1.06] |
| lockfree | 150759 | 148469 | 0.98x [0.96, 1.01] |
| admit | 286008 | 293312 | 1.03x [1.01, 1.05] |
| trie+selrb | 118157 | 156387 | 1.32x [1.28, 1.36] |
| admit+trie+selrb+lockfree | 298388 | 293764 | 0.98x [0.96, 1.00] |
| admit+trie+selrb+lockfree+optstore | 297961 | 293258 | 0.98x [0.96, 1.00] |
| parta-nocache | 292992 | 304860 | 1.04x [1.03, 1.06] |
| policy | 144354 | 200456 | 1.39x [1.35, 1.43] |

### rr-wchurn@1000

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 133975 [130546, 136769] | 1.00x | 1.05x [1.03, 1.08] | 915 | 2101 | 18179 | 834.3 | 25 | 244 | 0/0/10 | 2200 | 0.217* | 0 (errors 0) |
| parta-off | 10 | 127146 [123964, 129022] | 0.95x | 1.00x | 965 | 2203 | 18775 | 839.8 | 25 | 239 | 0/0/10 | 2200 | 0.218 | 0 (errors 0) |
| parta-off-noprobe | 10 | 129684 [125608, 131454] | 0.97x | 1.02x [0.99, 1.04] | 948 | 2142 | 18511 | 830.6 | 25 | 240 | 0/0/10 | 2000 | 0.213 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 270576 [266201, 276307] | 2.02x | 2.13x [2.10, 2.18] | 412 | 1307 | 11187 | 871.1 | 25 | 303 | 0/0/10 | 2200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 270841 [268481, 277786] | 2.02x | 2.13x [2.11, 2.18] | 412 | 1311 | 11145 | 867.0 | 24 | 303 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 141533 [138187, 143526] | 1.06x | 1.11x [1.09, 1.14] | 866 | 1987 | 17043 | 713.2 | 24 | 242 | 0/0/10 | 2200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 142220 [139221, 145087] | 1.06x | 1.12x [1.10, 1.15] | 863 | 1948 | 17040 | 711.2 | 23 | 242 | 0/0/10 | 2000 | 0.241 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 254185 [249721, 258853] | 1.90x | 2.00x [1.97, 2.05] | 430 | 1423 | 11633 | 794.0 | 25 | 296 | 0/0/10 | 2199 | 0.445 | 0 (errors 0) |
| admit-noprobe | 10 | 256663 [251710, 261394] | 1.92x | 2.02x [1.98, 2.07] | 427 | 1400 | 11531 | 791.7 | 24 | 296 | 0/0/10 | 2000 | 0.442 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 109459 [106598, 111060] | 0.82x | 0.86x [0.84, 0.88] | 1125 | 2504 | 21334 | 1073.4 | 23 | 234 | 0/0/10 | 2200 | 0.222 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 110996 [108316, 113143] | 0.83x | 0.87x [0.85, 0.89] | 1112 | 2474 | 21043 | 1066.8 | 25 | 234 | 0/0/10 | 2000 | 0.218 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 284992 [280102, 292272] | 2.13x | 2.24x [2.21, 2.30] | 392 | 1270 | 10317 | 519.5 | 25 | 295 | 0/0/10 | 2199 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 286735 [281649, 293908] | 2.14x | 2.26x [2.22, 2.31] | 391 | 1269 | 10285 | 518.7 | 24 | 295 | 0/0/10 | 1999 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 285027 [278091, 290248] | 2.13x | 2.24x [2.19, 2.29] | 391 | 1278 | 10315 | 519.6 | 24 | 295 | 0/0/10 | 2200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 285698 [279661, 293505] | 2.13x | 2.25x [2.21, 2.30] | 391 | 1283 | 10269 | 518.8 | 25 | 294 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 135600 [131378, 137487] | 1.01x | 1.07x [1.04, 1.09] | 904 | 2082 | 17999 | 831.7 | 23 | 243 | 0/0/10 | 2000 | 0.214* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 270152 [265247, 274586] | 2.02x | 2.12x [2.09, 2.18] | 413 | 1309 | 11201 | 871.8 | 23 | 303 | 0/0/10 | 2199 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 270640 [266776, 277048] | 2.02x | 2.13x [2.11, 2.19] | 413 | 1294 | 11191 | 867.0 | 23 | 303 | 0/0/10 | 1999 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 126338 [123226, 128738] | 0.94x | 0.99x [0.97, 1.02] | 972 | 2204 | 18872 | 840.3 | 25 | 238 | 0/0/10 | 2200 | 0.220 | 0 (errors 0) |
| policy-noprobe | 10 | 127729 [124375, 131078] | 0.95x | 1.00x [0.98, 1.04] | 961 | 2167 | 18691 | 835.3 | 24 | 239 | 0/0/10 | 2000 | 0.214 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 133975 | 135600 | 1.01x [0.98, 1.04] |
| parta-off | 127146 | 129684 | 1.02x [0.99, 1.04] |
| nocache | 270576 | 270841 | 1.00x [0.99, 1.02] |
| lockfree | 141533 | 142220 | 1.00x [0.98, 1.03] |
| admit | 254185 | 256663 | 1.01x [0.99, 1.03] |
| trie+selrb | 109459 | 110996 | 1.01x [0.99, 1.04] |
| admit+trie+selrb+lockfree | 284992 | 286735 | 1.01x [0.98, 1.02] |
| admit+trie+selrb+lockfree+optstore | 285027 | 285698 | 1.00x [0.99, 1.03] |
| parta-nocache | 270152 | 270640 | 1.00x [0.99, 1.02] |
| policy | 126338 | 127729 | 1.01x [0.98, 1.04] |

### rr-wchurn@5000

traffic=reqrep conns=4 subs=0 wchurn=5000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 95584 [93934, 98130] | 1.00x | 1.03x [1.00, 1.05] | 1265 | 2993 | 20889 | 942.1 | 25 | 200 | 0/0/10 | 10198 | 0.235* | 0 (errors 0) |
| parta-off | 10 | 92942 [90838, 95445] | 0.97x | 1.00x | 1304 | 3079 | 21491 | 945.1 | 23 | 198 | 0/0/10 | 10198 | 0.235 | 0 (errors 0) |
| parta-off-noprobe | 10 | 93288 [92157, 96916] | 0.98x | 1.00x [0.98, 1.03] | 1299 | 3024 | 21235 | 942.1 | 25 | 200 | 0/0/10 | 9998 | 0.234 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 197828 [194606, 201673] | 2.07x | 2.13x [2.08, 2.18] | 499 | 1806 | 12714 | 925.0 | 24 | 251 | 0/0/10 | 10197 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 196439 [194895, 208050] | 2.06x | 2.11x [2.07, 2.17] | 504 | 1823 | 12718 | 923.7 | 23 | 250 | 0/0/10 | 9997 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 103045 [101497, 104528] | 1.08x | 1.11x [1.09, 1.13] | 1173 | 2802 | 19473 | 807.2 | 25 | 202 | 0/0/10 | 10197 | 0.240 | 0 (errors 0) |
| lockfree-noprobe | 10 | 103852 [100971, 106906] | 1.09x | 1.12x [1.09, 1.14] | 1164 | 2791 | 19382 | 805.2 | 23 | 201 | 0/0/10 | 9998 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 141671 [138150, 147032] | 1.48x | 1.52x [1.48, 1.59] | 808 | 2430 | 16267 | 877.2 | 25 | 231 | 0/0/10 | 10197 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 144988 [143133, 153267] | 1.52x | 1.56x [1.53, 1.62] | 785 | 2364 | 15967 | 871.5 | 25 | 233 | 0/0/10 | 9998 | 0.477 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 98204 [96819, 100950] | 1.03x | 1.06x [1.04, 1.09] | 1240 | 2861 | 21522 | 1158.4 | 25 | 212 | 0/0/10 | 10198 | 0.235 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 98577 [96038, 100780] | 1.03x | 1.06x [1.04, 1.08] | 1239 | 2880 | 21376 | 1154.9 | 24 | 212 | 0/0/10 | 9998 | 0.234 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 204286 [197598, 211671] | 2.14x | 2.20x [2.14, 2.29] | 479 | 1755 | 11939 | 552.9 | 25 | 246 | 0/0/10 | 10198 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 205861 [200386, 211587] | 2.15x | 2.21x [2.17, 2.29] | 475 | 1762 | 11822 | 551.1 | 25 | 244 | 0/0/10 | 9998 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 203457 [197475, 213924] | 2.13x | 2.19x [2.13, 2.25] | 484 | 1772 | 12010 | 553.1 | 25 | 245 | 0/0/10 | 10197 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 205389 [202088, 215388] | 2.15x | 2.21x [2.16, 2.27] | 477 | 1756 | 11939 | 551.6 | 24 | 246 | 0/0/10 | 9998 | 0.480 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 96588 [94512, 98624] | 1.01x | 1.04x [1.02, 1.06] | 1253 | 2972 | 20665 | 938.6 | 23 | 199 | 0/0/10 | 9998 | 0.234* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 196416 [190399, 206128] | 2.05x | 2.11x [2.05, 2.18] | 506 | 1813 | 12828 | 925.0 | 25 | 252 | 0/0/10 | 10197 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 194144 [191196, 206335] | 2.03x | 2.09x [2.04, 2.18] | 507 | 1848 | 12757 | 924.4 | 25 | 250 | 0/0/10 | 9997 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 92304 [91642, 96497] | 0.97x | 0.99x [0.98, 1.03] | 1314 | 3049 | 21546 | 945.4 | 25 | 200 | 0/0/10 | 10198 | 0.235 | 0 (errors 0) |
| policy-noprobe | 10 | 92946 [91435, 95255] | 0.97x | 1.00x [0.98, 1.02] | 1306 | 3029 | 21446 | 941.8 | 25 | 198 | 0/0/10 | 9998 | 0.234 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 95584 | 96588 | 1.01x [0.99, 1.03] |
| parta-off | 92942 | 93288 | 1.00x [0.98, 1.03] |
| nocache | 197828 | 196439 | 0.99x [0.98, 1.02] |
| lockfree | 103045 | 103852 | 1.01x [0.99, 1.02] |
| admit | 141671 | 144988 | 1.02x [0.99, 1.06] |
| trie+selrb | 98204 | 98577 | 1.00x [0.98, 1.02] |
| admit+trie+selrb+lockfree | 204286 | 205861 | 1.01x [0.97, 1.04] |
| admit+trie+selrb+lockfree+optstore | 203457 | 205389 | 1.01x [0.98, 1.04] |
| parta-nocache | 196416 | 194144 | 0.99x [0.96, 1.03] |
| policy | 92304 | 92946 | 1.01x [0.98, 1.02] |

### rr-wchurn@10000

traffic=reqrep conns=4 subs=0 wchurn=10000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 55902 [55347, 56606] | 1.00x | 1.01x [1.00, 1.02] | 2116 | 5669 | 28050 | 1097.2 | 25 | 158 | 0/0/10 | 20596 | 0.235* | 0 (errors 0) |
| parta-off | 10 | 55261 [54681, 55765] | 0.99x | 1.00x | 2133 | 5714 | 28542 | 1098.4 | 25 | 158 | 0/0/10 | 20444 | 0.235 | 0 (errors 0) |
| parta-off-noprobe | 10 | 55517 [55167, 56064] | 0.99x | 1.00x [0.99, 1.01] | 2134 | 5728 | 28133 | 1093.5 | 24 | 157 | 0/0/10 | 20121 | 0.234 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 62364 [61195, 65040] | 1.12x | 1.13x [1.11, 1.16] | 1871 | 5294 | 21928 | 1127.4 | 24 | 138 | 0/0/10 | 20759 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 61564 [60718, 62307] | 1.10x | 1.11x [1.10, 1.13] | 1900 | 5316 | 22029 | 1124.1 | 24 | 136 | 0/0/10 | 20459 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 57078 [56639, 57748] | 1.02x | 1.03x [1.02, 1.05] | 2070 | 5603 | 27258 | 958.4 | 24 | 157 | 0/0/10 | 20639 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 57084 [55910, 57794] | 1.02x | 1.03x [1.01, 1.05] | 2070 | 5599 | 26955 | 954.8 | 24 | 155 | 0/0/10 | 20257 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 55767 [55484, 56416] | 1.00x | 1.01x [1.00, 1.02] | 2133 | 5628 | 31224 | 1114.8 | 25 | 175 | 0/0/10 | 20720 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 55672 [55440, 56103] | 1.00x | 1.01x [1.00, 1.02] | 2137 | 5666 | 30919 | 1109.9 | 24 | 173 | 0/0/10 | 20353 | 0.477 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 60992 [60215, 61708] | 1.09x | 1.10x [1.09, 1.12] | 1923 | 5279 | 25167 | 1306.2 | 25 | 154 | 0/0/10 | 20887 | 0.235 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 60325 [59649, 60853] | 1.08x | 1.09x [1.08, 1.10] | 1953 | 5327 | 24972 | 1299.7 | 23 | 151 | 0/0/10 | 20339 | 0.233 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 62007 [61836, 63136] | 1.11x | 1.12x [1.11, 1.13] | 1879 | 5331 | 20848 | 740.6 | 25 | 130 | 0/0/10 | 20733 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 61884 [61126, 62134] | 1.11x | 1.12x [1.11, 1.13] | 1889 | 5311 | 20862 | 737.9 | 23 | 130 | 0/0/10 | 20418 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 62199 [61986, 62407] | 1.11x | 1.13x [1.12, 1.13] | 1870 | 5307 | 20921 | 741.6 | 23 | 131 | 0/0/10 | 20899 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 61424 [60605, 61957] | 1.10x | 1.11x [1.10, 1.12] | 1899 | 5356 | 20940 | 737.3 | 25 | 129 | 0/0/10 | 20439 | 0.482 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 55626 [54076, 56443] | 1.00x | 1.01x [0.99, 1.02] | 2124 | 5717 | 27740 | 1091.9 | 25 | 156 | 0/0/10 | 20217 | 0.233* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 61906 [61587, 63199] | 1.11x | 1.12x [1.11, 1.13] | 1884 | 5332 | 22157 | 1129.9 | 23 | 138 | 0/0/10 | 20993 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 61208 [60928, 61745] | 1.09x | 1.11x [1.10, 1.12] | 1909 | 5355 | 22235 | 1124.8 | 24 | 136 | 0/0/10 | 20369 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 55657 [54731, 55729] | 1.00x | 1.01x [0.99, 1.01] | 2128 | 5717 | 28457 | 1099.8 | 25 | 158 | 0/0/10 | 20507 | 0.235 | 0 (errors 0) |
| policy-noprobe | 10 | 55560 [54676, 56368] | 0.99x | 1.01x [0.99, 1.02] | 2130 | 5717 | 28247 | 1093.3 | 24 | 157 | 0/0/10 | 20253 | 0.234 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 55902 | 55626 | 1.00x [0.98, 1.01] |
| parta-off | 55261 | 55517 | 1.00x [0.99, 1.01] |
| nocache | 62364 | 61564 | 0.99x [0.96, 1.01] |
| lockfree | 57078 | 57084 | 1.00x [0.98, 1.01] |
| admit | 55767 | 55672 | 1.00x [0.99, 1.01] |
| trie+selrb | 60992 | 60325 | 0.99x [0.98, 1.00] |
| admit+trie+selrb+lockfree | 62007 | 61884 | 1.00x [0.99, 1.00] |
| admit+trie+selrb+lockfree+optstore | 62199 | 61424 | 0.99x [0.98, 1.00] |
| parta-nocache | 61906 | 61208 | 0.99x [0.98, 0.99] |
| policy | 55657 | 55560 | 1.00x [0.99, 1.01] |

### rr-wchurn@20000

traffic=reqrep conns=4 subs=0 wchurn=20000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 55516 [54890, 56068] | 1.00x | 1.00x [0.99, 1.01] | 2129 | 5672 | 28149 | 1097.1 | 25 | 156 | 0/0/10 | 20465 | 0.235* | 0 (errors 0) |
| parta-off | 10 | 55590 [54614, 56083] | 1.00x | 1.00x | 2124 | 5680 | 28488 | 1098.7 | 25 | 158 | 0/0/10 | 20429 | 0.235 | 0 (errors 0) |
| parta-off-noprobe | 10 | 55317 [54215, 55743] | 1.00x | 1.00x [0.99, 1.01] | 2144 | 5677 | 28125 | 1093.2 | 25 | 156 | 0/0/10 | 20078 | 0.234 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 61738 [61444, 62765] | 1.11x | 1.11x [1.10, 1.13] | 1890 | 5291 | 22068 | 1130.6 | 24 | 137 | 0/0/10 | 20782 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 61338 [60851, 62261] | 1.10x | 1.10x [1.10, 1.12] | 1909 | 5305 | 22234 | 1125.6 | 23 | 137 | 0/0/10 | 20408 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 57312 [56813, 57605] | 1.03x | 1.03x [1.02, 1.04] | 2057 | 5551 | 27425 | 959.9 | 25 | 156 | 0/0/10 | 20770 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 56913 [56614, 57338] | 1.03x | 1.02x [1.02, 1.03] | 2077 | 5580 | 27315 | 954.6 | 25 | 155 | 0/0/10 | 20193 | 0.239 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 55527 [55077, 56008] | 1.00x | 1.00x [0.99, 1.01] | 2144 | 5664 | 31470 | 1116.9 | 25 | 175 | 0/0/10 | 20771 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 55351 [54381, 56142] | 1.00x | 1.00x [0.99, 1.01] | 2149 | 5743 | 30907 | 1109.9 | 24 | 172 | 0/0/10 | 20173 | 0.478 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 60410 [59945, 61045] | 1.09x | 1.09x [1.08, 1.10] | 1938 | 5327 | 25266 | 1306.5 | 23 | 152 | 0/0/10 | 20867 | 0.235 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 59968 [59599, 61542] | 1.08x | 1.08x [1.07, 1.09] | 1955 | 5363 | 25177 | 1301.3 | 23 | 151 | 0/0/10 | 20370 | 0.233 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 62268 [61962, 62715] | 1.12x | 1.12x [1.11, 1.13] | 1873 | 5295 | 20909 | 742.3 | 25 | 131 | 0/0/10 | 20927 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 61850 [61258, 62433] | 1.11x | 1.11x [1.10, 1.13] | 1886 | 5340 | 20991 | 738.2 | 23 | 130 | 0/0/10 | 20528 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 62596 [62112, 63358] | 1.13x | 1.13x [1.12, 1.14] | 1865 | 5274 | 21101 | 742.7 | 25 | 131 | 0/0/10 | 20950 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 61649 [60741, 62120] | 1.11x | 1.11x [1.10, 1.12] | 1894 | 5355 | 21175 | 738.3 | 25 | 130 | 0/0/10 | 20439 | 0.482 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 55836 [54417, 56442] | 1.01x | 1.00x [0.99, 1.02] | 2116 | 5651 | 28032 | 1091.7 | 25 | 156 | 0/0/10 | 20138 | 0.234* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 62008 [61176, 62934] | 1.12x | 1.12x [1.10, 1.13] | 1884 | 5282 | 22097 | 1130.7 | 23 | 137 | 0/0/10 | 20856 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 61662 [61242, 62229] | 1.11x | 1.11x [1.10, 1.12] | 1898 | 5269 | 22083 | 1125.9 | 23 | 137 | 0/0/10 | 20622 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 55186 [53346, 55647] | 0.99x | 0.99x [0.97, 1.00] | 2141 | 5781 | 28614 | 1098.6 | 24 | 157 | 0/0/10 | 20329 | 0.235 | 0 (errors 0) |
| policy-noprobe | 10 | 55127 [54539, 55424] | 0.99x | 0.99x [0.99, 1.00] | 2150 | 5699 | 28553 | 1094.0 | 23 | 157 | 0/0/10 | 20136 | 0.234 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 55516 | 55836 | 1.01x [0.99, 1.02] |
| parta-off | 55590 | 55317 | 1.00x [0.99, 1.01] |
| nocache | 61738 | 61338 | 0.99x [0.98, 1.01] |
| lockfree | 57312 | 56913 | 0.99x [0.99, 1.00] |
| admit | 55527 | 55351 | 1.00x [0.99, 1.01] |
| trie+selrb | 60410 | 59968 | 0.99x [0.98, 1.01] |
| admit+trie+selrb+lockfree | 62268 | 61850 | 0.99x [0.98, 1.00] |
| admit+trie+selrb+lockfree+optstore | 62596 | 61649 | 0.98x [0.97, 0.99] |
| parta-nocache | 62008 | 61662 | 0.99x [0.99, 1.01] |
| policy | 55186 | 55127 | 1.00x [0.99, 1.02] |

### rr-cchurn@0

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 157060 [151792, 159374] | 1.00x | 1.06x [1.03, 1.09] | 782 | 1793 | 16808 | 775.3 | 25 | 264 | 0/0/10 | 200 | 0.153* | 0 (errors 0) |
| parta-off | 10 | 147909 [144149, 150118] | 0.94x | 1.00x | 834 | 1885 | 17437 | 786.0 | 24 | 258 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| parta-off-noprobe | 10 | 286164 [278787, 291043] | 1.82x | 1.93x [1.89, 1.98] | 418 | 1071 | 10942 | 580.2 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 296497 [292850, 302561] | 1.89x | 2.00x [1.99, 2.06] | 393 | 1093 | 10610 | 739.7 | 24 | 315 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 318253 [312530, 323981] | 2.03x | 2.15x [2.12, 2.21] | 373 | 1001 | 9792 | 596.8 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 151507 [148197, 153858] | 0.96x | 1.02x [1.00, 1.05] | 813 | 1822 | 16707 | 692.6 | 24 | 253 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 264985 [259627, 270352] | 1.69x | 1.79x [1.76, 1.84] | 448 | 1158 | 11638 | 651.7 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 289850 [284328, 295880] | 1.85x | 1.96x [1.93, 2.01] | 400 | 1129 | 10785 | 694.5 | 24 | 313 | 0/0/10 | 200 | 0.330 | 0 (errors 0) |
| admit-noprobe | 10 | 313365 [308634, 318084] | 2.00x | 2.12x [2.09, 2.17] | 380 | 1013 | 9989 | 595.0 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 119048 [115799, 120541] | 0.76x | 0.80x [0.79, 0.83] | 1038 | 2312 | 20565 | 1011.8 | 25 | 245 | 0/0/10 | 200 | 0.167 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 246162 [241289, 250817] | 1.57x | 1.66x [1.63, 1.71] | 481 | 1253 | 12548 | 765.6 | 25 | 309 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 300612 [295885, 306627] | 1.91x | 2.03x [2.00, 2.08] | 386 | 1103 | 10262 | 570.6 | 24 | 309 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 311248 [306559, 315322] | 1.98x | 2.10x [2.07, 2.16] | 381 | 1019 | 10058 | 599.2 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 299611 [295455, 304904] | 1.91x | 2.03x [2.00, 2.08] | 386 | 1113 | 10271 | 570.6 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 311497 [306336, 316340] | 1.98x | 2.11x [2.08, 2.16] | 381 | 1018 | 10037 | 599.6 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 288633 [283724, 294674] | 1.84x | 1.95x [1.92, 2.00] | 414 | 1067 | 10856 | 581.3 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 296641 [291140, 300197] | 1.89x | 2.01x [1.98, 2.06] | 393 | 1086 | 10600 | 739.5 | 24 | 315 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 317284 [312627, 322250] | 2.02x | 2.15x [2.11, 2.20] | 374 | 1004 | 9818 | 596.6 | 24 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 146556 [142582, 148835] | 0.93x | 0.99x [0.97, 1.02] | 838 | 1908 | 17604 | 787.5 | 24 | 258 | 0/0/10 | 200 | 0.156 | 0 (errors 0) |
| policy-noprobe | 10 | 316163 [312004, 322475] | 2.01x | 2.14x [2.11, 2.20] | 376 | 1003 | 9834 | 596.3 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 157060 | 288633 | 1.84x [1.80, 1.90] |
| parta-off | 147909 | 286164 | 1.93x [1.89, 1.98] |
| nocache | 296497 | 318253 | 1.07x [1.06, 1.09] |
| lockfree | 151507 | 264985 | 1.75x [1.71, 1.80] |
| admit | 289850 | 313365 | 1.08x [1.06, 1.10] |
| trie+selrb | 119048 | 246162 | 2.07x [2.03, 2.12] |
| admit+trie+selrb+lockfree | 300612 | 311248 | 1.04x [1.02, 1.05] |
| admit+trie+selrb+lockfree+optstore | 299611 | 311497 | 1.04x [1.02, 1.05] |
| parta-nocache | 296641 | 317284 | 1.07x [1.06, 1.09] |
| policy | 146556 | 316163 | 2.16x [2.12, 2.21] |

### rr-cchurn@50

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=50 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 155914 [151582, 160347] | 1.00x | 1.07x [1.04, 1.10] | 785 | 1844 | 16962 | 789.1 | 25 | 265 | 0/0/10 | 392 | 0.153* | 0 (errors 0) |
| parta-off | 10 | 145895 [142957, 149773] | 0.94x | 1.00x | 843 | 1937 | 17731 | 800.5 | 25 | 259 | 0/0/10 | 392 | 0.157 | 0 (errors 0) |
| parta-off-noprobe | 10 | 264805 [259448, 269699] | 1.70x | 1.82x [1.77, 1.86] | 437 | 1276 | 11617 | 599.7 | 27 | 308 | 0/0/10 | 192 | 0.012 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 295607 [292087, 303709] | 1.90x | 2.03x [1.99, 2.08] | 395 | 1098 | 10646 | 745.9 | 25 | 315 | 0/0/10 | 393 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 316047 [310803, 321737] | 2.03x | 2.17x [2.12, 2.21] | 375 | 1023 | 9888 | 613.5 | 25 | 312 | 0/0/10 | 195 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 150615 [147099, 152221] | 0.97x | 1.03x [1.01, 1.05] | 817 | 1858 | 16879 | 705.3 | 25 | 254 | 0/0/10 | 392 | 0.240 | 0 (errors 0) |
| lockfree-noprobe | 10 | 226285 [219500, 231095] | 1.45x | 1.55x [1.51, 1.58] | 495 | 1532 | 12973 | 685.0 | 26 | 294 | 0/0/10 | 194 | 0.058 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 287818 [283076, 292496] | 1.85x | 1.97x [1.93, 2.02] | 400 | 1187 | 10813 | 702.4 | 25 | 312 | 0/0/10 | 393 | 0.331 | 0 (errors 0) |
| admit-noprobe | 10 | 304394 [298700, 309913] | 1.95x | 2.09x [2.04, 2.13] | 385 | 1103 | 10220 | 612.1 | 25 | 311 | 0/0/10 | 193 | 0.021 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 119353 [116057, 120646] | 0.77x | 0.82x [0.79, 0.83] | 1032 | 2342 | 20549 | 1021.4 | 24 | 245 | 0/0/10 | 392 | 0.169 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 223161 [217819, 226756] | 1.43x | 1.53x [1.49, 1.56] | 511 | 1590 | 13371 | 788.5 | 25 | 299 | 0/0/10 | 193 | 0.014 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 301211 [295870, 305915] | 1.93x | 2.06x [2.02, 2.11] | 386 | 1109 | 10256 | 571.1 | 25 | 309 | 0/0/10 | 392 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 298167 [294106, 305117] | 1.91x | 2.04x [2.00, 2.09] | 390 | 1133 | 10407 | 612.2 | 25 | 311 | 0/0/10 | 193 | 0.092 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 300065 [294493, 304458] | 1.92x | 2.06x [2.01, 2.10] | 387 | 1114 | 10288 | 571.3 | 25 | 308 | 0/0/10 | 392 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 298954 [293212, 304123] | 1.92x | 2.05x [2.00, 2.09] | 388 | 1140 | 10409 | 612.3 | 25 | 311 | 0/0/10 | 194 | 0.092 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 269129 [265395, 276163] | 1.73x | 1.84x [1.80, 1.89] | 431 | 1240 | 11460 | 600.7 | 25 | 309 | 0/0/10 | 192 | 0.012* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 294884 [292440, 301482] | 1.89x | 2.02x [1.99, 2.07] | 396 | 1104 | 10688 | 746.1 | 25 | 315 | 0/0/10 | 392 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 313651 [309654, 319912] | 2.01x | 2.15x [2.11, 2.20] | 377 | 1020 | 9954 | 613.6 | 25 | 312 | 0/0/10 | 194 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 144983 [141580, 147228] | 0.93x | 0.99x [0.97, 1.02] | 847 | 1956 | 17847 | 801.6 | 24 | 258 | 0/0/10 | 392 | 0.157 | 0 (errors 0) |
| policy-noprobe | 10 | 313551 [309688, 319654] | 2.01x | 2.15x [2.11, 2.20] | 378 | 1024 | 9958 | 613.3 | 25 | 312 | 0/0/10 | 195 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 155914 | 269129 | 1.73x [1.69, 1.77] |
| parta-off | 145895 | 264805 | 1.82x [1.77, 1.86] |
| nocache | 295607 | 316047 | 1.07x [1.04, 1.08] |
| lockfree | 150615 | 226285 | 1.50x [1.46, 1.53] |
| admit | 287818 | 304394 | 1.06x [1.04, 1.07] |
| trie+selrb | 119353 | 223161 | 1.87x [1.83, 1.92] |
| admit+trie+selrb+lockfree | 301211 | 298167 | 0.99x [0.98, 1.01] |
| admit+trie+selrb+lockfree+optstore | 300065 | 298954 | 1.00x [0.98, 1.01] |
| parta-nocache | 294884 | 313651 | 1.06x [1.05, 1.08] |
| policy | 144983 | 313551 | 2.16x [2.14, 2.21] |

### rr-cchurn@200

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 155853 [151947, 159141] | 1.00x | 1.07x [1.04, 1.10] | 783 | 1901 | 17009 | 825.6 | 27 | 266 | 0/0/10 | 999 | 0.151* | 0 (errors 0) |
| parta-off | 10 | 146167 [142882, 147919] | 0.94x | 1.00x | 837 | 2006 | 17750 | 837.8 | 27 | 260 | 0/0/10 | 999 | 0.154 | 0 (errors 0) |
| parta-off-noprobe | 10 | 205471 [198732, 209019] | 1.32x | 1.41x [1.36, 1.44] | 559 | 1617 | 14066 | 674.1 | 27 | 289 | 0/0/10 | 801 | 0.054 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 297320 [293835, 302781] | 1.91x | 2.03x [2.00, 2.08] | 392 | 1133 | 10618 | 755.1 | 27 | 316 | 0/0/10 | 999 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 307317 [303609, 313124] | 1.97x | 2.10x [2.07, 2.15] | 383 | 1087 | 10199 | 664.2 | 27 | 314 | 0/0/10 | 801 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 149336 [146746, 151888] | 0.96x | 1.02x [1.00, 1.05] | 820 | 1942 | 17138 | 746.3 | 27 | 256 | 0/0/10 | 999 | 0.237 | 0 (errors 0) |
| lockfree-noprobe | 10 | 148498 [146176, 151208] | 0.95x | 1.02x [0.99, 1.04] | 826 | 1972 | 17511 | 807.6 | 27 | 260 | 0/0/10 | 800 | 0.213 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 267877 [263707, 274767] | 1.72x | 1.83x [1.80, 1.88] | 417 | 1355 | 11515 | 727.1 | 27 | 308 | 0/0/10 | 1002 | 0.302 | 0 (errors 0) |
| admit-noprobe | 10 | 275029 [270210, 282019] | 1.76x | 1.88x [1.84, 1.92] | 409 | 1304 | 11177 | 663.9 | 27 | 308 | 0/0/10 | 802 | 0.086 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 118095 [116065, 119972] | 0.76x | 0.81x [0.79, 0.83] | 1045 | 2396 | 20837 | 1047.8 | 27 | 246 | 0/0/10 | 999 | 0.172 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 157817 [153910, 161674] | 1.01x | 1.08x [1.05, 1.11] | 745 | 2031 | 17174 | 874.7 | 28 | 271 | 0/0/10 | 800 | 0.065 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 298722 [295817, 305429] | 1.92x | 2.04x [2.01, 2.09] | 387 | 1139 | 10364 | 580.2 | 27 | 309 | 0/0/10 | 999 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 293784 [289662, 298430] | 1.89x | 2.01x [1.98, 2.05] | 396 | 1139 | 10613 | 639.1 | 27 | 312 | 0/0/10 | 801 | 0.323 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 297437 [294845, 305106] | 1.91x | 2.03x [2.00, 2.09] | 388 | 1156 | 10343 | 580.0 | 28 | 308 | 0/0/10 | 1000 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 292813 [289131, 299960] | 1.88x | 2.00x [1.97, 2.05] | 396 | 1154 | 10637 | 639.0 | 28 | 312 | 0/0/10 | 801 | 0.325 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 215713 [210591, 218713] | 1.38x | 1.48x [1.44, 1.51] | 531 | 1556 | 13587 | 671.8 | 27 | 293 | 0/0/10 | 801 | 0.052* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 297113 [292088, 302788] | 1.91x | 2.03x [1.99, 2.08] | 393 | 1132 | 10602 | 755.5 | 27 | 316 | 0/0/10 | 1000 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 306293 [302193, 313220] | 1.97x | 2.10x [2.06, 2.14] | 384 | 1084 | 10255 | 664.6 | 27 | 314 | 0/0/10 | 801 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 146081 [141850, 148655] | 0.94x | 1.00x [0.97, 1.02] | 840 | 1992 | 17777 | 838.8 | 27 | 260 | 0/0/10 | 999 | 0.154 | 0 (errors 0) |
| policy-noprobe | 10 | 203286 [197288, 208356] | 1.30x | 1.39x [1.35, 1.42] | 564 | 1639 | 14182 | 675.1 | 27 | 288 | 0/0/10 | 800 | 0.055 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 155853 | 215713 | 1.38x [1.34, 1.41] |
| parta-off | 146167 | 205471 | 1.41x [1.36, 1.44] |
| nocache | 297320 | 307317 | 1.03x [1.02, 1.05] |
| lockfree | 149336 | 148498 | 0.99x [0.97, 1.02] |
| admit | 267877 | 275029 | 1.03x [1.01, 1.04] |
| trie+selrb | 118095 | 157817 | 1.34x [1.30, 1.38] |
| admit+trie+selrb+lockfree | 298722 | 293784 | 0.98x [0.97, 1.00] |
| admit+trie+selrb+lockfree+optstore | 297437 | 292813 | 0.98x [0.97, 1.00] |
| parta-nocache | 297113 | 306293 | 1.03x [1.02, 1.05] |
| policy | 146081 | 203286 | 1.39x [1.35, 1.43] |

### rr-cchurn@500

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=500 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 153628 [149181, 155765] | 1.00x | 1.07x [1.04, 1.10] | 792 | 1949 | 17254 | 898.9 | 31 | 265 | 0/0/10 | 2182 | 0.158* | 0 (errors 0) |
| parta-off | 10 | 144077 [140486, 147659] | 0.94x | 1.00x | 847 | 2070 | 17976 | 912.9 | 30 | 259 | 0/0/10 | 2182 | 0.161 | 0 (errors 0) |
| parta-off-noprobe | 10 | 159715 [155828, 163853] | 1.04x | 1.11x [1.08, 1.14] | 758 | 1886 | 16781 | 816.1 | 31 | 268 | 0/0/10 | 1983 | 0.118 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 295767 [292252, 302360] | 1.93x | 2.05x [2.02, 2.10] | 393 | 1174 | 10730 | 804.9 | 32 | 317 | 0/0/10 | 2182 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 299464 [295390, 304899] | 1.95x | 2.08x [2.04, 2.13] | 389 | 1150 | 10550 | 748.2 | 32 | 316 | 0/0/10 | 1984 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 148945 [146348, 150990] | 0.97x | 1.03x [1.01, 1.06] | 817 | 1974 | 17273 | 819.8 | 30 | 258 | 0/0/10 | 2182 | 0.230 | 0 (errors 0) |
| lockfree-noprobe | 10 | 148878 [147356, 151487] | 0.97x | 1.03x [1.02, 1.06] | 817 | 1994 | 17355 | 835.3 | 30 | 258 | 0/0/10 | 1983 | 0.230 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 220519 [211979, 228241] | 1.44x | 1.53x [1.48, 1.58] | 477 | 1861 | 13451 | 808.4 | 30 | 296 | 0/0/10 | 2184 | 0.277 | 0 (errors 0) |
| admit-noprobe | 10 | 223681 [218145, 232057] | 1.46x | 1.55x [1.51, 1.60] | 466 | 1846 | 13231 | 746.6 | 31 | 296 | 0/0/10 | 1985 | 0.189 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 117061 [114742, 118605] | 0.76x | 0.81x [0.79, 0.83] | 1055 | 2400 | 21024 | 1100.2 | 31 | 246 | 0/0/10 | 2182 | 0.185 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 127289 [124398, 129851] | 0.83x | 0.88x [0.86, 0.90] | 962 | 2285 | 19837 | 1012.3 | 30 | 252 | 0/0/10 | 1983 | 0.141 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 298981 [296347, 304941] | 1.95x | 2.08x [2.04, 2.13] | 387 | 1141 | 10352 | 577.7 | 32 | 309 | 0/0/10 | 2183 | 0.482 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 294360 [291769, 300063] | 1.92x | 2.04x [2.01, 2.10] | 392 | 1172 | 10541 | 628.5 | 32 | 311 | 0/0/10 | 1983 | 0.478 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 297866 [293255, 304724] | 1.94x | 2.07x [2.03, 2.12] | 387 | 1152 | 10387 | 576.9 | 32 | 309 | 0/0/10 | 2182 | 0.482 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 295089 [289584, 300723] | 1.92x | 2.05x [2.01, 2.10] | 391 | 1176 | 10547 | 628.4 | 32 | 311 | 0/0/10 | 1982 | 0.478 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 171380 [166513, 175459] | 1.12x | 1.19x [1.16, 1.23] | 701 | 1798 | 16015 | 801.4 | 31 | 275 | 0/0/10 | 1983 | 0.114* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 294846 [290233, 300574] | 1.92x | 2.05x [2.01, 2.09] | 395 | 1160 | 10756 | 805.4 | 31 | 317 | 0/0/10 | 2182 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 298889 [294016, 304141] | 1.95x | 2.07x [2.03, 2.12] | 389 | 1165 | 10591 | 747.5 | 31 | 317 | 0/0/10 | 1984 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 143193 [140436, 147598] | 0.93x | 0.99x [0.97, 1.02] | 852 | 2052 | 18072 | 912.7 | 30 | 259 | 0/0/10 | 2182 | 0.161 | 0 (errors 0) |
| policy-noprobe | 10 | 159356 [155278, 162636] | 1.04x | 1.11x [1.08, 1.14] | 759 | 1901 | 16849 | 816.9 | 31 | 268 | 0/0/10 | 1984 | 0.118 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 153628 | 171380 | 1.12x [1.08, 1.14] |
| parta-off | 144077 | 159715 | 1.11x [1.08, 1.14] |
| nocache | 295767 | 299464 | 1.01x [1.00, 1.03] |
| lockfree | 148945 | 148878 | 1.00x [0.98, 1.02] |
| admit | 220519 | 223681 | 1.01x [0.98, 1.05] |
| trie+selrb | 117061 | 127289 | 1.09x [1.06, 1.11] |
| admit+trie+selrb+lockfree | 298981 | 294360 | 0.98x [0.97, 1.00] |
| admit+trie+selrb+lockfree+optstore | 297866 | 295089 | 0.99x [0.97, 1.01] |
| parta-nocache | 294846 | 298889 | 1.01x [1.00, 1.03] |
| policy | 143193 | 159356 | 1.11x [1.08, 1.14] |

### rr-cchurn@1000

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=1000 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 146465 [141667, 150133] | 1.00x | 1.06x [1.03, 1.09] | 830 | 2036 | 18067 | 1036.0 | 38 | 264 | 0/0/10 | 4196 | 0.165* | 0 (errors 0) |
| parta-off | 10 | 137581 [134814, 140998] | 0.94x | 1.00x | 887 | 2127 | 18854 | 1052.1 | 36 | 259 | 0/0/10 | 4196 | 0.164 | 0 (errors 0) |
| parta-off-noprobe | 10 | 141816 [138053, 144023] | 0.97x | 1.03x [1.00, 1.05] | 859 | 2066 | 18407 | 1036.7 | 38 | 261 | 0/0/10 | 3997 | 0.150 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 290776 [287335, 296606] | 1.99x | 2.11x [2.07, 2.16] | 400 | 1160 | 10996 | 876.0 | 39 | 320 | 0/0/10 | 4196 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 294398 [289294, 299511] | 2.01x | 2.14x [2.09, 2.18] | 396 | 1139 | 10839 | 838.9 | 39 | 319 | 0/0/10 | 3999 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 145234 [142178, 148079] | 0.99x | 1.06x [1.03, 1.08] | 836 | 2037 | 17873 | 949.8 | 38 | 260 | 0/0/10 | 4197 | 0.223 | 0 (errors 0) |
| lockfree-noprobe | 10 | 146403 [143242, 148869] | 1.00x | 1.06x [1.04, 1.09] | 828 | 2015 | 17745 | 946.4 | 37 | 260 | 0/0/10 | 3998 | 0.222 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 147409 [142184, 152972] | 1.01x | 1.07x [1.03, 1.11] | 769 | 2343 | 18594 | 976.1 | 37 | 274 | 0/0/10 | 4197 | 0.205 | 0 (errors 0) |
| admit-noprobe | 10 | 148033 [143197, 156293] | 1.01x | 1.08x [1.04, 1.13] | 765 | 2329 | 18570 | 971.2 | 38 | 275 | 0/0/10 | 4001 | 0.183 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 113956 [111830, 115905] | 0.78x | 0.83x [0.81, 0.85] | 1085 | 2444 | 21710 | 1193.7 | 39 | 247 | 0/0/10 | 4197 | 0.204 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 116259 [113868, 118630] | 0.79x | 0.85x [0.83, 0.86] | 1063 | 2387 | 21362 | 1175.1 | 38 | 248 | 0/0/10 | 3999 | 0.190 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 296189 [291309, 301916] | 2.02x | 2.15x [2.11, 2.20] | 389 | 1163 | 10462 | 584.6 | 38 | 310 | 0/0/10 | 4197 | 0.482 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 296913 [292756, 302579] | 2.03x | 2.16x [2.12, 2.20] | 388 | 1156 | 10451 | 595.2 | 38 | 310 | 0/0/10 | 4000 | 0.483 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 295155 [291131, 300789] | 2.02x | 2.15x [2.11, 2.20] | 389 | 1181 | 10483 | 583.9 | 38 | 310 | 0/0/10 | 4198 | 0.483 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 295004 [290767, 300384] | 2.01x | 2.14x [2.10, 2.20] | 390 | 1178 | 10479 | 594.3 | 39 | 310 | 0/0/10 | 3997 | 0.483 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 150563 [146579, 153537] | 1.03x | 1.09x [1.07, 1.12] | 808 | 1976 | 17725 | 1026.1 | 38 | 266 | 0/0/10 | 3999 | 0.150* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 290151 [285886, 292811] | 1.98x | 2.11x [2.07, 2.15] | 400 | 1170 | 11000 | 876.5 | 39 | 319 | 0/0/10 | 4197 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 291776 [287890, 298040] | 1.99x | 2.12x [2.08, 2.17] | 399 | 1152 | 10919 | 840.0 | 38 | 319 | 0/0/10 | 3999 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 136386 [132633, 139197] | 0.93x | 0.99x [0.96, 1.01] | 894 | 2137 | 18937 | 1054.9 | 38 | 258 | 0/0/10 | 4197 | 0.164 | 0 (errors 0) |
| policy-noprobe | 10 | 140711 [137776, 143838] | 0.96x | 1.02x [1.00, 1.04] | 865 | 2093 | 18465 | 1038.5 | 37 | 260 | 0/0/10 | 3998 | 0.150 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 146465 | 150563 | 1.03x [1.00, 1.06] |
| parta-off | 137581 | 141816 | 1.03x [1.00, 1.05] |
| nocache | 290776 | 294398 | 1.01x [0.99, 1.03] |
| lockfree | 145234 | 146403 | 1.01x [0.99, 1.03] |
| admit | 147409 | 148033 | 1.00x [0.96, 1.06] |
| trie+selrb | 113956 | 116259 | 1.02x [1.00, 1.04] |
| admit+trie+selrb+lockfree | 296189 | 296913 | 1.00x [0.99, 1.02] |
| admit+trie+selrb+lockfree+optstore | 295155 | 295004 | 1.00x [0.98, 1.02] |
| parta-nocache | 290151 | 291776 | 1.01x [0.99, 1.03] |
| policy | 136386 | 140711 | 1.03x [1.00, 1.06] |
