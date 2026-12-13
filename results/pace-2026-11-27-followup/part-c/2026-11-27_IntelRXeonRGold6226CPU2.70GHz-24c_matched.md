# Part C: matched

- Date: 2026-11-27 09:44 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-03-007-26-2, Slurm job 7376546 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_matched_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh matched` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_matched_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_matched_calibration.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_matched_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### rr-sat

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 157988 [152109, 161453] | 1.00x | 1.06x [1.04, 1.09] | 778 | 1789 | 16695 | 775.1 | 25 | 264 | 0/0/10 | 200 | 0.151* | 0 (errors 0) |
| parta-off | 10 | 148570 [144929, 152863] | 0.94x | 1.00x | 829 | 1873 | 17365 | 785.4 | 24 | 258 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| parta-off-noprobe | 10 | 286730 [282271, 293760] | 1.81x | 1.93x [1.90, 1.99] | 417 | 1064 | 10889 | 580.1 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 297821 [295179, 305378] | 1.89x | 2.00x [1.97, 2.06] | 392 | 1091 | 10521 | 739.1 | 24 | 314 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 319984 [314660, 328859] | 2.03x | 2.15x [2.11, 2.22] | 371 | 995 | 9732 | 596.4 | 25 | 311 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 151968 [149757, 154991] | 0.96x | 1.02x [1.01, 1.05] | 811 | 1816 | 16664 | 692.3 | 25 | 253 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 265345 [261113, 272721] | 1.68x | 1.79x [1.76, 1.84] | 448 | 1145 | 11574 | 651.8 | 25 | 308 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 290433 [285390, 298795] | 1.84x | 1.95x [1.92, 2.02] | 399 | 1138 | 10688 | 694.0 | 25 | 312 | 0/0/10 | 200 | 0.329 | 0 (errors 0) |
| admit-noprobe | 10 | 314117 [309546, 322196] | 1.99x | 2.11x [2.08, 2.19] | 378 | 1004 | 9937 | 595.2 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 304287 [301530, 313081] | 1.93x | 2.05x [2.01, 2.12] | 382 | 1078 | 10102 | 565.1 | 25 | 309 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 313870 [309785, 322682] | 1.99x | 2.11x [2.07, 2.18] | 379 | 1006 | 9947 | 596.0 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 301615 [296614, 310145] | 1.91x | 2.03x [1.99, 2.10] | 385 | 1096 | 10184 | 570.7 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 313403 [308403, 319447] | 1.98x | 2.11x [2.07, 2.17] | 379 | 1014 | 9967 | 598.9 | 25 | 313 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 302430 [298150, 309465] | 1.91x | 2.04x [2.00, 2.10] | 382 | 1109 | 10159 | 571.9 | 25 | 308 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 313451 [308255, 321582] | 1.98x | 2.11x [2.07, 2.18] | 379 | 1011 | 9927 | 599.4 | 24 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 290355 [287125, 297775] | 1.84x | 1.95x [1.92, 2.02] | 411 | 1058 | 10740 | 581.1 | 25 | 313 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 297574 [292803, 305773] | 1.88x | 2.00x [1.97, 2.07] | 392 | 1092 | 10546 | 738.8 | 24 | 314 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 319209 [313482, 327839] | 2.02x | 2.15x [2.11, 2.22] | 372 | 990 | 9716 | 596.5 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 147992 [144297, 149803] | 0.94x | 1.00x [0.97, 1.02] | 832 | 1876 | 17378 | 785.7 | 25 | 258 | 0/0/10 | 200 | 0.155 | 0 (errors 0) |
| policy-noprobe | 10 | 319010 [313412, 325404] | 2.02x | 2.15x [2.11, 2.22] | 373 | 994 | 9741 | 596.8 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 157988 | 290355 | 1.84x [1.80, 1.90] |
| parta-off | 148570 | 286730 | 1.93x [1.90, 1.99] |
| nocache | 297821 | 319984 | 1.07x [1.05, 1.09] |
| lockfree | 151968 | 265345 | 1.75x [1.72, 1.79] |
| admit | 290433 | 314117 | 1.08x [1.06, 1.11] |
| admit+lockfree | 304287 | 313870 | 1.03x [1.01, 1.06] |
| admit+trie+selrb+lockfree | 301615 | 313403 | 1.04x [1.01, 1.06] |
| admit+trie+selrb+lockfree+optstore | 302430 | 313451 | 1.04x [1.01, 1.06] |
| parta-nocache | 297574 | 319209 | 1.07x [1.05, 1.09] |
| policy | 147992 | 319010 | 2.16x [2.12, 2.22] |

### rr-load@0.5

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="19133" offered=76532/s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 163 | 717 | 32025 | 809.0 | 25 | 245 | 0/0/10 | 200 | 0.187* | 0 (errors 0) |
| parta-off | 10 | 76532 [76532, 76535] | 1.00x | 1.00x | 165 | 764 | 32011 | 809.2 | 25 | 245 | 0/0/10 | 200 | 0.186 | 0 (errors 0) |
| parta-off-noprobe | 10 | 76532 [76531, 76532] | 1.00x | 1.00x [1.00, 1.00] | 153 | 476 | 31371 | 590.2 | 25 | 240 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 76532 [76532, 76533] | 1.00x | 1.00x [1.00, 1.00] | 154 | 514 | 32025 | 838.0 | 23 | 245 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 152 | 460 | 31178 | 589.9 | 24 | 239 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 167 | 710 | 31725 | 713.6 | 24 | 243 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 156 | 508 | 31318 | 665.0 | 25 | 240 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 152 | 517 | 31711 | 767.4 | 24 | 243 | 0/0/10 | 200 | 0.435 | 0 (errors 0) |
| admit-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 149 | 459 | 31117 | 589.9 | 25 | 238 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 149 | 468 | 31077 | 503.6 | 24 | 238 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 76532 [76532, 76533] | 1.00x | 1.00x [1.00, 1.00] | 152 | 466 | 31281 | 591.6 | 25 | 239 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 76532 [76531, 76532] | 1.00x | 1.00x [1.00, 1.00] | 152 | 464 | 31016 | 511.0 | 25 | 237 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 151 | 471 | 31212 | 594.5 | 25 | 239 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 76532 [76531, 76532] | 1.00x | 1.00x [1.00, 1.00] | 150 | 459 | 31151 | 511.4 | 24 | 238 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 76532 [76532, 76533] | 1.00x | 1.00x [1.00, 1.00] | 152 | 466 | 31292 | 594.6 | 25 | 239 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 151 | 482 | 31414 | 589.8 | 25 | 240 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 156 | 513 | 31804 | 838.5 | 24 | 243 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 150 | 456 | 31279 | 589.6 | 25 | 239 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 76532 [76532, 76533] | 1.00x | 1.00x [1.00, 1.00] | 168 | 771 | 32105 | 809.0 | 25 | 246 | 0/0/10 | 200 | 0.186 | 0 (errors 0) |
| policy-noprobe | 10 | 76532 [76531, 76533] | 1.00x | 1.00x [1.00, 1.00] | 151 | 456 | 31321 | 589.9 | 25 | 240 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 76532 | 76532 | 1.00x [1.00, 1.00] |
| parta-off | 76532 | 76532 | 1.00x [1.00, 1.00] |
| nocache | 76532 | 76532 | 1.00x [1.00, 1.00] |
| lockfree | 76532 | 76532 | 1.00x [1.00, 1.00] |
| admit | 76532 | 76532 | 1.00x [1.00, 1.00] |
| admit+lockfree | 76532 | 76532 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree | 76532 | 76532 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree+optstore | 76532 | 76532 | 1.00x [1.00, 1.00] |
| parta-nocache | 76532 | 76532 | 1.00x [1.00, 1.00] |
| policy | 76532 | 76532 | 1.00x [1.00, 1.00] |

Matched offered load (req/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 76532 | 76532 | 1.000 | 32025 | 15951 | 245 |
| parta-off | 76532 | 76532 | 1.000 | 32011 | 15944 | 245 |
| parta-off-noprobe | 76532 | 76532 | 1.000 | 31371 | 15686 | 240 |
| nocache | 76532 | 76532 | 1.000 | 32025 | 15950 | 245 |
| nocache-noprobe | 76532 | 76532 | 1.000 | 31178 | 15589 | 239 |
| lockfree | 76532 | 76532 | 1.000 | 31725 | 15801 | 243 |
| lockfree-noprobe | 76532 | 76532 | 1.000 | 31318 | 15660 | 240 |
| admit | 76532 | 76532 | 1.000 | 31711 | 15794 | 243 |
| admit-noprobe | 76532 | 76532 | 1.000 | 31117 | 15560 | 238 |
| admit+lockfree | 76532 | 76532 | 1.000 | 31077 | 15478 | 238 |
| admit+lockfree-noprobe | 76532 | 76532 | 1.000 | 31281 | 15641 | 239 |
| admit+trie+selrb+lockfree | 76532 | 76532 | 1.000 | 31016 | 15448 | 237 |
| admit+trie+selrb+lockfree-noprobe | 76532 | 76532 | 1.000 | 31212 | 15606 | 239 |
| admit+trie+selrb+lockfree+optstore | 76532 | 76532 | 1.000 | 31151 | 15515 | 238 |
| admit+trie+selrb+lockfree+optstore-noprobe | 76532 | 76532 | 1.000 | 31292 | 15647 | 239 |
| stock-noprobe | 76532 | 76532 | 1.000 | 31414 | 15707 | 240 |
| parta-nocache | 76532 | 76532 | 1.000 | 31804 | 15840 | 243 |
| parta-nocache-noprobe | 76532 | 76532 | 1.000 | 31279 | 15640 | 239 |
| policy | 76532 | 76532 | 1.000 | 32105 | 15991 | 246 |
| policy-noprobe | 76532 | 76532 | 1.000 | 31321 | 15661 | 240 |

### rr-load@0.8

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="30613" offered=122452/s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 122451 [122446, 122454] | 1.00x | 1.00x [1.00, 1.00] | 282 | 1460 | 22340 | 818.3 | 25 | 274 | 0/0/10 | 200 | 0.166* | 0 (errors 0) |
| parta-off | 10 | 122449 [122433, 122459] | 1.00x | 1.00x | 333 | 1632 | 22070 | 817.6 | 25 | 270 | 0/0/10 | 200 | 0.166 | 0 (errors 0) |
| parta-off-noprobe | 10 | 122452 [122451, 122455] | 1.00x | 1.00x [1.00, 1.00] | 189 | 758 | 22755 | 586.4 | 25 | 279 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 122452 [122451, 122462] | 1.00x | 1.00x [1.00, 1.00] | 191 | 830 | 23058 | 845.1 | 23 | 282 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 122452 [122452, 122453] | 1.00x | 1.00x [1.00, 1.00] | 180 | 718 | 22659 | 586.3 | 25 | 277 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 122457 [122451, 122474] | 1.00x | 1.00x [1.00, 1.00] | 308 | 1423 | 21847 | 707.4 | 23 | 268 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 122452 [122450, 122459] | 1.00x | 1.00x [1.00, 1.00] | 193 | 820 | 22872 | 661.1 | 25 | 280 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 122452 [122445, 122453] | 1.00x | 1.00x [1.00, 1.00] | 190 | 864 | 22889 | 781.2 | 24 | 280 | 0/0/10 | 200 | 0.411 | 0 (errors 0) |
| admit-noprobe | 10 | 122452 [122450, 122452] | 1.00x | 1.00x [1.00, 1.00] | 183 | 728 | 22659 | 586.0 | 25 | 277 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 122452 [122451, 122453] | 1.00x | 1.00x [1.00, 1.00] | 182 | 744 | 22478 | 499.6 | 24 | 275 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 122452 [122451, 122455] | 1.00x | 1.00x [1.00, 1.00] | 184 | 734 | 22652 | 587.2 | 25 | 277 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 122453 [122452, 122453] | 1.00x | 1.00x [1.00, 1.00] | 182 | 749 | 22522 | 506.8 | 25 | 276 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 122453 [122451, 122453] | 1.00x | 1.00x [1.00, 1.00] | 185 | 728 | 22683 | 590.6 | 25 | 278 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 122452 [122450, 122454] | 1.00x | 1.00x [1.00, 1.00] | 182 | 760 | 22512 | 506.9 | 23 | 276 | 0/0/10 | 200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 122452 [122451, 122454] | 1.00x | 1.00x [1.00, 1.00] | 185 | 744 | 22626 | 590.7 | 25 | 277 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 122452 [122451, 122454] | 1.00x | 1.00x [1.00, 1.00] | 188 | 757 | 22750 | 586.6 | 25 | 279 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 122452 [122451, 122453] | 1.00x | 1.00x [1.00, 1.00] | 192 | 839 | 22994 | 845.2 | 25 | 282 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 122452 [122451, 122454] | 1.00x | 1.00x [1.00, 1.00] | 185 | 726 | 22497 | 586.2 | 25 | 275 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 122450 [122441, 122453] | 1.00x | 1.00x [1.00, 1.00] | 343 | 1656 | 21973 | 817.0 | 23 | 269 | 0/0/10 | 200 | 0.166 | 0 (errors 0) |
| policy-noprobe | 10 | 122452 [122451, 122453] | 1.00x | 1.00x [1.00, 1.00] | 182 | 726 | 22595 | 586.3 | 25 | 277 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 122451 | 122452 | 1.00x [1.00, 1.00] |
| parta-off | 122449 | 122452 | 1.00x [1.00, 1.00] |
| nocache | 122452 | 122452 | 1.00x [1.00, 1.00] |
| lockfree | 122457 | 122452 | 1.00x [1.00, 1.00] |
| admit | 122452 | 122452 | 1.00x [1.00, 1.00] |
| admit+lockfree | 122452 | 122452 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree | 122453 | 122453 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree+optstore | 122452 | 122452 | 1.00x [1.00, 1.00] |
| parta-nocache | 122452 | 122452 | 1.00x [1.00, 1.00] |
| policy | 122450 | 122452 | 1.00x [1.00, 1.00] |

Matched offered load (req/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 122452 | 122451 | 1.000 | 22340 | 11144 | 274 |
| parta-off | 122452 | 122449 | 1.000 | 22070 | 11008 | 270 |
| parta-off-noprobe | 122452 | 122452 | 1.000 | 22755 | 11378 | 279 |
| nocache | 122452 | 122452 | 1.000 | 23058 | 11501 | 282 |
| nocache-noprobe | 122452 | 122452 | 1.000 | 22659 | 11330 | 277 |
| lockfree | 122452 | 122457 | 1.000 | 21847 | 10898 | 268 |
| lockfree-noprobe | 122452 | 122452 | 1.000 | 22872 | 11437 | 280 |
| admit | 122452 | 122452 | 1.000 | 22889 | 11417 | 280 |
| admit-noprobe | 122452 | 122452 | 1.000 | 22659 | 11330 | 277 |
| admit+lockfree | 122452 | 122452 | 1.000 | 22478 | 11212 | 275 |
| admit+lockfree-noprobe | 122452 | 122452 | 1.000 | 22652 | 11326 | 277 |
| admit+trie+selrb+lockfree | 122452 | 122453 | 1.000 | 22522 | 11234 | 276 |
| admit+trie+selrb+lockfree-noprobe | 122452 | 122453 | 1.000 | 22683 | 11342 | 278 |
| admit+trie+selrb+lockfree+optstore | 122452 | 122452 | 1.000 | 22512 | 11229 | 276 |
| admit+trie+selrb+lockfree+optstore-noprobe | 122452 | 122452 | 1.000 | 22626 | 11313 | 277 |
| stock-noprobe | 122452 | 122452 | 1.000 | 22750 | 11375 | 279 |
| parta-nocache | 122452 | 122452 | 1.000 | 22994 | 11469 | 282 |
| parta-nocache-noprobe | 122452 | 122452 | 1.000 | 22497 | 11249 | 275 |
| policy | 122452 | 122450 | 1.000 | 21973 | 10960 | 269 |
| policy-noprobe | 122452 | 122452 | 1.000 | 22595 | 11298 | 277 |

### rr-wchurn1k-sat

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 132877 [129991, 135507] | 1.00x | 1.05x [1.03, 1.08] | 926 | 2093 | 18249 | 847.8 | 23 | 242 | 0/0/10 | 2200 | 0.228* | 0 (errors 0) |
| parta-off | 10 | 126463 [123454, 128885] | 0.95x | 1.00x | 974 | 2203 | 18898 | 851.1 | 24 | 238 | 0/0/10 | 2199 | 0.228 | 0 (errors 0) |
| parta-off-noprobe | 10 | 126479 [124680, 130705] | 0.95x | 1.00x [0.98, 1.03] | 974 | 2176 | 18821 | 849.9 | 23 | 238 | 0/0/10 | 2000 | 0.228 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 275243 [269798, 280942] | 2.07x | 2.18x [2.13, 2.24] | 407 | 1268 | 11032 | 883.0 | 24 | 304 | 0/0/10 | 2199 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 275360 [272481, 283569] | 2.07x | 2.18x [2.14, 2.24] | 408 | 1260 | 11019 | 881.9 | 24 | 305 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 140977 [138744, 144537] | 1.06x | 1.11x [1.09, 1.14] | 872 | 1964 | 17201 | 713.5 | 24 | 242 | 0/0/10 | 2199 | 0.240 | 0 (errors 0) |
| lockfree-noprobe | 10 | 143099 [140392, 145702] | 1.08x | 1.13x [1.11, 1.16] | 860 | 1948 | 16992 | 711.3 | 24 | 243 | 0/0/10 | 2000 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 257083 [251665, 263942] | 1.93x | 2.03x [1.99, 2.08] | 430 | 1352 | 11581 | 807.2 | 23 | 298 | 0/0/10 | 2200 | 0.464 | 0 (errors 0) |
| admit-noprobe | 10 | 260626 [255385, 265692] | 1.96x | 2.06x [2.01, 2.11] | 426 | 1326 | 11460 | 805.9 | 25 | 298 | 0/0/10 | 2000 | 0.464 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 286085 [280398, 294301] | 2.15x | 2.26x [2.21, 2.33] | 392 | 1240 | 10372 | 513.3 | 25 | 297 | 0/0/10 | 2199 | 0.481 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 289415 [284324, 296252] | 2.18x | 2.29x [2.23, 2.35] | 390 | 1215 | 10277 | 512.4 | 24 | 297 | 0/0/10 | 1999 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 288410 [283007, 294558] | 2.17x | 2.28x [2.22, 2.35] | 389 | 1244 | 10278 | 519.4 | 25 | 297 | 0/0/10 | 2199 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 290079 [285752, 299039] | 2.18x | 2.29x [2.24, 2.36] | 388 | 1229 | 10220 | 518.7 | 25 | 297 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 288885 [281992, 295240] | 2.17x | 2.28x [2.22, 2.34] | 388 | 1250 | 10261 | 519.5 | 25 | 296 | 0/0/10 | 2199 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 290678 [282839, 296640] | 2.19x | 2.30x [2.24, 2.35] | 387 | 1229 | 10191 | 518.6 | 24 | 296 | 0/0/10 | 1999 | 0.481 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 132908 [130633, 137174] | 1.00x | 1.05x [1.03, 1.09] | 924 | 2111 | 18206 | 847.0 | 23 | 242 | 0/0/10 | 2000 | 0.227* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 275057 [269159, 280402] | 2.07x | 2.18x [2.12, 2.23] | 408 | 1265 | 11067 | 883.6 | 25 | 304 | 0/0/10 | 2199 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 275159 [271995, 282871] | 2.07x | 2.18x [2.14, 2.23] | 409 | 1254 | 11056 | 881.8 | 25 | 305 | 0/0/10 | 2000 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 125114 [122466, 127895] | 0.94x | 0.99x [0.97, 1.02] | 985 | 2203 | 19015 | 851.1 | 24 | 238 | 0/0/10 | 2199 | 0.228 | 0 (errors 0) |
| policy-noprobe | 10 | 126863 [123755, 130013] | 0.95x | 1.00x [0.98, 1.03] | 972 | 2182 | 18799 | 849.7 | 24 | 238 | 0/0/10 | 2000 | 0.228 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 132877 | 132908 | 1.00x [0.98, 1.03] |
| parta-off | 126463 | 126479 | 1.00x [0.98, 1.03] |
| nocache | 275243 | 275360 | 1.00x [0.98, 1.03] |
| lockfree | 140977 | 143099 | 1.02x [0.99, 1.04] |
| admit | 257083 | 260626 | 1.01x [0.99, 1.04] |
| admit+lockfree | 286085 | 289415 | 1.01x [0.98, 1.04] |
| admit+trie+selrb+lockfree | 288410 | 290079 | 1.01x [0.98, 1.04] |
| admit+trie+selrb+lockfree+optstore | 288885 | 290678 | 1.01x [0.98, 1.04] |
| parta-nocache | 275057 | 275159 | 1.00x [0.98, 1.03] |
| policy | 125114 | 126863 | 1.01x [0.99, 1.03] |

### rr-wchurn1k-load@0.5

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="16237" offered=64948/s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 64947 [64945, 64953] | 1.00x | 1.00x [1.00, 1.00] | 173 | 975 | 34151 | 865.6 | 24 | 222 | 0/0/10 | 2200 | 0.235* | 0 (errors 0) |
| parta-off | 10 | 64948 [64947, 64953] | 1.00x | 1.00x | 175 | 1011 | 34194 | 866.2 | 25 | 222 | 0/0/10 | 2200 | 0.234 | 0 (errors 0) |
| parta-off-noprobe | 10 | 64947 [64942, 64953] | 1.00x | 1.00x [1.00, 1.00] | 173 | 967 | 34153 | 864.6 | 24 | 222 | 0/0/10 | 2000 | 0.233 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 64948 [64947, 64949] | 1.00x | 1.00x [1.00, 1.00] | 158 | 799 | 34164 | 902.6 | 25 | 222 | 0/0/10 | 2199 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 64948 [64948, 64953] | 1.00x | 1.00x [1.00, 1.00] | 157 | 791 | 33999 | 901.8 | 23 | 221 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 64948 [64948, 64950] | 1.00x | 1.00x [1.00, 1.00] | 170 | 932 | 33902 | 728.7 | 23 | 220 | 0/0/10 | 2199 | 0.240 | 0 (errors 0) |
| lockfree-noprobe | 10 | 64947 [64945, 64948] | 1.00x | 1.00x [1.00, 1.00] | 168 | 919 | 33965 | 726.1 | 25 | 221 | 0/0/10 | 2000 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 64949 [64946, 64951] | 1.00x | 1.00x [1.00, 1.00] | 161 | 824 | 34226 | 821.7 | 23 | 222 | 0/0/10 | 2200 | 0.476 | 0 (errors 0) |
| admit-noprobe | 10 | 64948 [64947, 64948] | 1.00x | 1.00x [1.00, 1.00] | 160 | 809 | 34104 | 821.0 | 24 | 221 | 0/0/10 | 2000 | 0.478 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 64949 [64948, 64954] | 1.00x | 1.00x [1.00, 1.00] | 157 | 803 | 33185 | 516.7 | 24 | 216 | 0/0/10 | 2200 | 0.480 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 64948 [64948, 64953] | 1.00x | 1.00x [1.00, 1.00] | 157 | 786 | 33105 | 513.7 | 25 | 215 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 64948 [64948, 64952] | 1.00x | 1.00x [1.00, 1.00] | 153 | 787 | 32934 | 524.5 | 24 | 214 | 0/0/10 | 2199 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 64948 [64948, 64948] | 1.00x | 1.00x [1.00, 1.00] | 153 | 786 | 32931 | 520.1 | 24 | 214 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 64948 [64947, 64949] | 1.00x | 1.00x [1.00, 1.00] | 155 | 791 | 33010 | 523.2 | 23 | 214 | 0/0/10 | 2199 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 64948 [64948, 64953] | 1.00x | 1.00x [1.00, 1.00] | 152 | 789 | 32923 | 520.2 | 23 | 214 | 0/0/10 | 2000 | 0.481 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 64948 [64948, 64950] | 1.00x | 1.00x [1.00, 1.00] | 172 | 952 | 34073 | 864.0 | 23 | 221 | 0/0/10 | 2000 | 0.233* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 64948 [64945, 64952] | 1.00x | 1.00x [1.00, 1.00] | 159 | 809 | 33810 | 903.8 | 24 | 220 | 0/0/10 | 2199 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 64948 [64948, 64950] | 1.00x | 1.00x [1.00, 1.00] | 157 | 799 | 34198 | 902.5 | 24 | 222 | 0/0/10 | 2000 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 64948 [64947, 64952] | 1.00x | 1.00x [1.00, 1.00] | 176 | 1019 | 34304 | 866.0 | 24 | 223 | 0/0/10 | 2200 | 0.234 | 0 (errors 0) |
| policy-noprobe | 10 | 64948 [64942, 64949] | 1.00x | 1.00x [1.00, 1.00] | 176 | 976 | 34089 | 865.0 | 25 | 221 | 0/0/10 | 2000 | 0.233 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 64947 | 64948 | 1.00x [1.00, 1.00] |
| parta-off | 64948 | 64947 | 1.00x [1.00, 1.00] |
| nocache | 64948 | 64948 | 1.00x [1.00, 1.00] |
| lockfree | 64948 | 64947 | 1.00x [1.00, 1.00] |
| admit | 64949 | 64948 | 1.00x [1.00, 1.00] |
| admit+lockfree | 64949 | 64948 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree | 64948 | 64948 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree+optstore | 64948 | 64948 | 1.00x [1.00, 1.00] |
| parta-nocache | 64948 | 64948 | 1.00x [1.00, 1.00] |
| policy | 64948 | 64948 | 1.00x [1.00, 1.00] |

Matched offered load (req/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 64948 | 64947 | 1.000 | 34151 | 16997 | 222 |
| parta-off | 64948 | 64948 | 1.000 | 34194 | 17020 | 222 |
| parta-off-noprobe | 64948 | 64947 | 1.000 | 34153 | 17076 | 222 |
| nocache | 64948 | 64948 | 1.000 | 34164 | 17004 | 222 |
| nocache-noprobe | 64948 | 64948 | 1.000 | 33999 | 17000 | 221 |
| lockfree | 64948 | 64948 | 1.000 | 33902 | 16875 | 220 |
| lockfree-noprobe | 64948 | 64947 | 1.000 | 33965 | 16982 | 221 |
| admit | 64948 | 64949 | 1.000 | 34226 | 17035 | 222 |
| admit-noprobe | 64948 | 64948 | 1.000 | 34104 | 17052 | 221 |
| admit+lockfree | 64948 | 64949 | 1.000 | 33185 | 16516 | 216 |
| admit+lockfree-noprobe | 64948 | 64948 | 1.000 | 33105 | 16554 | 215 |
| admit+trie+selrb+lockfree | 64948 | 64948 | 1.000 | 32934 | 16393 | 214 |
| admit+trie+selrb+lockfree-noprobe | 64948 | 64948 | 1.000 | 32931 | 16467 | 214 |
| admit+trie+selrb+lockfree+optstore | 64948 | 64948 | 1.000 | 33010 | 16429 | 214 |
| admit+trie+selrb+lockfree+optstore-noprobe | 64948 | 64948 | 1.000 | 32923 | 16463 | 214 |
| stock-noprobe | 64948 | 64948 | 1.000 | 34073 | 17037 | 221 |
| parta-nocache | 64948 | 64948 | 1.000 | 33810 | 16827 | 220 |
| parta-nocache-noprobe | 64948 | 64948 | 1.000 | 34198 | 17099 | 222 |
| policy | 64948 | 64948 | 1.000 | 34304 | 17074 | 223 |
| policy-noprobe | 64948 | 64948 | 1.000 | 34089 | 17045 | 221 |

### rr-wchurn1k-load@0.8

traffic=reqrep conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="25980" offered=103920/s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 103924 [103918, 103935] | 1.00x | 1.00x [1.00, 1.00] | 328 | 1712 | 23983 | 851.9 | 25 | 249 | 0/0/10 | 2199 | 0.231* | 0 (errors 0) |
| parta-off | 10 | 103919 [103914, 103928] | 1.00x | 1.00x | 399 | 1844 | 23610 | 852.3 | 24 | 245 | 0/0/10 | 2200 | 0.231 | 0 (errors 0) |
| parta-off-noprobe | 10 | 103930 [103917, 103936] | 1.00x | 1.00x [1.00, 1.00] | 370 | 1776 | 23667 | 850.3 | 25 | 246 | 0/0/10 | 2000 | 0.230 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 103921 [103916, 103930] | 1.00x | 1.00x [1.00, 1.00] | 185 | 1111 | 24923 | 886.0 | 24 | 259 | 0/0/10 | 2199 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 103920 [103920, 103925] | 1.00x | 1.00x [1.00, 1.00] | 185 | 1080 | 24978 | 883.8 | 24 | 260 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 103920 [103910, 103934] | 1.00x | 1.00x [1.00, 1.00] | 290 | 1527 | 23986 | 726.0 | 24 | 249 | 0/0/10 | 2199 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 103919 [103918, 103928] | 1.00x | 1.00x [1.00, 1.00] | 285 | 1528 | 23910 | 724.2 | 25 | 248 | 0/0/10 | 2000 | 0.240 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 103920 [103920, 103929] | 1.00x | 1.00x [1.00, 1.00] | 194 | 1147 | 24781 | 805.2 | 23 | 258 | 0/0/10 | 2200 | 0.475 | 0 (errors 0) |
| admit-noprobe | 10 | 103920 [103919, 103923] | 1.00x | 1.00x [1.00, 1.00] | 192 | 1133 | 24669 | 803.5 | 24 | 256 | 0/0/10 | 2000 | 0.475 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 103922 [103920, 103931] | 1.00x | 1.00x [1.00, 1.00] | 180 | 1083 | 24370 | 516.1 | 25 | 253 | 0/0/10 | 2200 | 0.480 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 103920 [103919, 103938] | 1.00x | 1.00x [1.00, 1.00] | 183 | 1072 | 24283 | 513.9 | 25 | 252 | 0/0/10 | 1999 | 0.481 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 103921 [103919, 103923] | 1.00x | 1.00x [1.00, 1.00] | 181 | 1072 | 24288 | 523.1 | 23 | 252 | 0/0/10 | 2200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 103921 [103919, 103929] | 1.00x | 1.00x [1.00, 1.00] | 179 | 1072 | 24314 | 520.8 | 24 | 253 | 0/0/10 | 2000 | 0.482 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 103921 [103919, 103929] | 1.00x | 1.00x [1.00, 1.00] | 180 | 1072 | 24284 | 522.8 | 25 | 252 | 0/0/10 | 2200 | 0.480 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 103920 [103919, 103933] | 1.00x | 1.00x [1.00, 1.00] | 180 | 1061 | 24353 | 520.4 | 25 | 253 | 0/0/10 | 2000 | 0.482 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 103919 [103914, 103927] | 1.00x | 1.00x [1.00, 1.00] | 308 | 1668 | 24013 | 850.1 | 23 | 250 | 0/0/10 | 2000 | 0.230* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 103921 [103919, 103927] | 1.00x | 1.00x [1.00, 1.00] | 186 | 1094 | 24961 | 885.3 | 23 | 259 | 0/0/10 | 2199 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 103921 [103916, 103933] | 1.00x | 1.00x [1.00, 1.00] | 188 | 1094 | 24775 | 884.0 | 23 | 257 | 0/0/10 | 2000 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 103926 [103917, 103942] | 1.00x | 1.00x [1.00, 1.00] | 420 | 1904 | 23626 | 852.2 | 25 | 246 | 0/0/10 | 2200 | 0.231 | 0 (errors 0) |
| policy-noprobe | 10 | 103920 [103913, 103936] | 1.00x | 1.00x [1.00, 1.00] | 392 | 1842 | 23650 | 850.6 | 24 | 246 | 0/0/10 | 2000 | 0.230 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 103924 | 103919 | 1.00x [1.00, 1.00] |
| parta-off | 103919 | 103930 | 1.00x [1.00, 1.00] |
| nocache | 103921 | 103920 | 1.00x [1.00, 1.00] |
| lockfree | 103920 | 103919 | 1.00x [1.00, 1.00] |
| admit | 103920 | 103920 | 1.00x [1.00, 1.00] |
| admit+lockfree | 103922 | 103920 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree | 103921 | 103921 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree+optstore | 103921 | 103920 | 1.00x [1.00, 1.00] |
| parta-nocache | 103921 | 103921 | 1.00x [1.00, 1.00] |
| policy | 103926 | 103920 | 1.00x [1.00, 1.00] |

Matched offered load (req/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 103920 | 103924 | 1.000 | 23983 | 11957 | 249 |
| parta-off | 103920 | 103919 | 1.000 | 23610 | 11772 | 245 |
| parta-off-noprobe | 103920 | 103930 | 1.000 | 23667 | 11835 | 246 |
| nocache | 103920 | 103921 | 1.000 | 24923 | 12426 | 259 |
| nocache-noprobe | 103920 | 103920 | 1.000 | 24978 | 12489 | 260 |
| lockfree | 103920 | 103920 | 1.000 | 23986 | 11959 | 249 |
| lockfree-noprobe | 103920 | 103919 | 1.000 | 23910 | 11956 | 248 |
| admit | 103920 | 103920 | 1.000 | 24781 | 12355 | 258 |
| admit-noprobe | 103920 | 103920 | 1.000 | 24669 | 12335 | 256 |
| admit+lockfree | 103920 | 103922 | 1.000 | 24370 | 12151 | 253 |
| admit+lockfree-noprobe | 103920 | 103920 | 1.000 | 24283 | 12142 | 252 |
| admit+trie+selrb+lockfree | 103920 | 103921 | 1.000 | 24288 | 12110 | 252 |
| admit+trie+selrb+lockfree-noprobe | 103920 | 103921 | 1.000 | 24314 | 12158 | 253 |
| admit+trie+selrb+lockfree+optstore | 103920 | 103921 | 1.000 | 24284 | 12108 | 252 |
| admit+trie+selrb+lockfree+optstore-noprobe | 103920 | 103920 | 1.000 | 24353 | 12177 | 253 |
| stock-noprobe | 103920 | 103919 | 1.000 | 24013 | 12007 | 250 |
| parta-nocache | 103920 | 103921 | 1.000 | 24961 | 12445 | 259 |
| parta-nocache-noprobe | 103920 | 103921 | 1.000 | 24775 | 12388 | 257 |
| policy | 103920 | 103926 | 1.000 | 23626 | 11779 | 246 |
| policy-noprobe | 103920 | 103920 | 1.000 | 23650 | 11825 | 246 |

### pub-nosub-sat

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5465228 [5081233, 5826401] | 1.00x | 1.23x [1.17, 1.31] | - | - | 721 | 16.0 | 24 | 393 | 10/0/0 | 38 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4441724 [4284304, 4515405] | 0.81x | 1.00x | - | - | 885 | 16.0 | 24 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3167239 [3062020, 3456482] | 0.58x | 0.71x [0.70, 0.77] | - | - | 1237 | 64.0 | 24 | 392 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 13429505 [13327482, 13584215] | 2.46x | 3.02x [2.98, 3.13] | - | - | 289 | 15.7 | 23 | 388 | 10/0/0 | 68 | 1.000 | 0 (errors 0) |
| admit | 10 | 4424561 [4286461, 4700683] | 0.81x | 1.00x [0.97, 1.06] | - | - | 882 | 16.0 | 23 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 13472737 [13186606, 13573859] | 2.47x | 3.03x [2.98, 3.14] | - | - | 288 | 15.7 | 23 | 389 | 10/0/0 | 67 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 13285387 [13116258, 13465786] | 2.43x | 2.99x [2.95, 3.11] | - | - | 292 | 15.7 | 24 | 388 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 13348376 [13246287, 13416495] | 2.44x | 3.01x [2.96, 3.10] | - | - | 292 | 15.7 | 23 | 388 | 10/0/0 | 69 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 5341370 [5107133, 5565690] | 0.98x | 1.20x [1.16, 1.26] | - | - | 738 | 16.0 | 23 | 395 | 10/0/0 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3494849 [3249472, 3597602] | 0.64x | 0.79x [0.74, 0.82] | - | - | 1120 | 64.0 | 23 | 391 | 10/0/0 | 78 | 0.000 | 0 (errors 0) |
| policy | 10 | 4440364 [4291280, 4653809] | 0.81x | 1.00x [0.97, 1.05] | - | - | 883 | 16.0 | 24 | 392 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 5465228 | 5341370 | 0.98x [0.92, 1.04] |

### pub-nosub-load@0.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="717303" offered=2869212/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 2869734 [2869508, 2869971] | 1.00x | 1.00x [1.00, 1.00] | - | - | 535 | 46.6 | 24 | 153 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 2869671 [2869289, 2869889] | 1.00x | 1.00x | - | - | 650 | 46.2 | 22 | 187 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| nocache | 10 | 2869736 [2869082, 2869940] | 1.00x | 1.00x [1.00, 1.00] | - | - | 913 | 91.6 | 23 | 262 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 2869730 [2869254, 2869814] | 1.00x | 1.00x [1.00, 1.00] | - | - | 320 | 43.6 | 23 | 92 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 2869784 [2869182, 2869945] | 1.00x | 1.00x [1.00, 1.00] | - | - | 659 | 46.3 | 24 | 189 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 2869654 [2869439, 2869808] | 1.00x | 1.00x [1.00, 1.00] | - | - | 321 | 43.7 | 25 | 92 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 2869740 [2869520, 2869840] | 1.00x | 1.00x [1.00, 1.00] | - | - | 321 | 43.4 | 23 | 92 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2869733 [2869413, 2869876] | 1.00x | 1.00x [1.00, 1.00] | - | - | 320 | 43.4 | 23 | 92 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 2869111 [2868685, 2869263] | 1.00x | 1.00x [1.00, 1.00] | - | - | 486 | 39.2 | 23 | 140 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 2869783 [2869216, 2869978] | 1.00x | 1.00x [1.00, 1.00] | - | - | 865 | 91.8 | 24 | 248 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 2869820 [2869687, 2869895] | 1.00x | 1.00x [1.00, 1.00] | - | - | 653 | 46.2 | 24 | 187 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 2869734 | 2869111 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 2869212 | 2869734 | 1.000 | 535 | 535 | 153 |
| parta-off | 2869212 | 2869671 | 1.000 | 650 | 650 | 187 |
| nocache | 2869212 | 2869736 | 1.000 | 913 | 913 | 262 |
| lockfree | 2869212 | 2869730 | 1.000 | 320 | 320 | 92 |
| admit | 2869212 | 2869784 | 1.000 | 659 | 659 | 189 |
| admit+lockfree | 2869212 | 2869654 | 1.000 | 321 | 321 | 92 |
| admit+trie+selrb+lockfree | 2869212 | 2869740 | 1.000 | 321 | 321 | 92 |
| admit+trie+selrb+lockfree+optstore | 2869212 | 2869733 | 1.000 | 320 | 320 | 92 |
| stock-noprobe | 2869212 | 2869111 | 1.000 | 486 | 486 | 140 |
| parta-nocache | 2869212 | 2869783 | 1.000 | 865 | 865 | 248 |
| policy | 2869212 | 2869820 | 1.000 | 653 | 653 | 187 |

### pub-nosub-load@0.8

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="1147684" offered=4590736/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 4591345 [4591084, 4591549] | 1.00x | 1.07x [1.03, 1.08] | - | - | 566 | 32.5 | 23 | 260 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4281115 [4208456, 4578160] | 0.93x | 1.00x | - | - | 914 | 16.0 | 24 | 392 | 10/0/0 | 35 | 1.000 | 0 (errors 0) |
| nocache | 10 | 3287896 [3168534, 3475096] | 0.72x | 0.77x [0.73, 0.81] | - | - | 1194 | 64.0 | 24 | 392 | 10/0/0 | 74 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 4591313 [4590928, 4591444] | 1.00x | 1.07x [1.03, 1.08] | - | - | 312 | 36.0 | 23 | 143 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 4456768 [4231413, 4555245] | 0.97x | 1.04x [0.98, 1.06] | - | - | 878 | 16.0 | 24 | 390 | 10/0/0 | 36 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 4591295 [4590966, 4591427] | 1.00x | 1.07x [1.03, 1.08] | - | - | 312 | 36.1 | 23 | 143 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 4591239 [4590744, 4591396] | 1.00x | 1.07x [1.03, 1.08] | - | - | 315 | 35.9 | 24 | 144 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 4591073 [4590172, 4591625] | 1.00x | 1.07x [1.03, 1.08] | - | - | 314 | 35.9 | 24 | 144 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 4590489 [4588885, 4590964] | 1.00x | 1.07x [1.03, 1.08] | - | - | 559 | 30.7 | 24 | 257 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3571281 [3242450, 3641031] | 0.78x | 0.83x [0.76, 0.85] | - | - | 1099 | 64.0 | 24 | 391 | 10/0/0 | 78 | 0.000 | 0 (errors 0) |
| policy | 10 | 4489111 [4414043, 4589943] | 0.98x | 1.05x [1.01, 1.07] | - | - | 871 | 16.0 | 24 | 391 | 8/0/2 | 38 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 4591345 | 4590489 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 4590736 | 4591345 | 1.000 | 566 | 566 | 260 |
| parta-off | 4590736 | 4281115 | 0.916 | 914 | 914 | 392 |
| nocache | 4590736 | 3287896 | 0.679 | 1194 | 1194 | 392 |
| lockfree | 4590736 | 4591313 | 1.000 | 312 | 312 | 143 |
| admit | 4590736 | 4456768 | 0.919 | 878 | 878 | 390 |
| admit+lockfree | 4590736 | 4591295 | 1.000 | 312 | 312 | 143 |
| admit+trie+selrb+lockfree | 4590736 | 4591239 | 1.000 | 315 | 315 | 144 |
| admit+trie+selrb+lockfree+optstore | 4590736 | 4591073 | 1.000 | 314 | 314 | 144 |
| stock-noprobe | 4590736 | 4590489 | 0.998 | 559 | 559 | 257 |
| parta-nocache | 4590736 | 3571281 | 0.705 | 1099 | 1099 | 391 |
| policy | 4590736 | 4489111 | 0.937 | 871 | 871 | 391 |

### pub-onetime50-sat

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.5 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1542509 [1529818, 1550648] | 1.00x | 1.04x [1.03, 1.05] | - | - | 788 | 52.5 | 24 | 121 | 0/0/10 | 200 | 0.244* | 0 (errors 0) |
| parta-off | 10 | 1485817 [1468685, 1491217] | 0.96x | 1.00x | - | - | 803 | 52.5 | 23 | 119 | 0/0/10 | 200 | 0.244 | 0 (errors 0) |
| nocache | 10 | 3330464 [3140192, 3464118] | 2.16x | 2.24x [2.12, 2.34] | - | - | 1176 | 64.0 | 23 | 391 | 10/0/0 | 75 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1154891 [1149029, 1180122] | 0.75x | 0.78x [0.77, 0.79] | - | - | 1044 | 106.1 | 23 | 121 | 0/0/10 | 200 | 0.244 | 0 (errors 0) |
| admit | 10 | 2541638 [2481276, 2586676] | 1.65x | 1.71x [1.67, 1.74] | - | - | 902 | 41.0 | 24 | 229 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+lockfree | 10 | 2808115 [2763714, 2836626] | 1.82x | 1.89x [1.86, 1.91] | - | - | 745 | 39.7 | 24 | 210 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 2659118 [2629255, 2688008] | 1.72x | 1.79x [1.77, 1.81] | - | - | 780 | 43.0 | 23 | 207 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2780440 [2761682, 2808311] | 1.80x | 1.87x [1.86, 1.90] | - | - | 690 | 43.1 | 23 | 192 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 1573697 [1552556, 1582016] | 1.02x | 1.06x [1.05, 1.07] | - | - | 760 | 52.3 | 24 | 120 | 0/0/10 | 0 | 0.244* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 3547863 [3210620, 3652010] | 2.30x | 2.39x [2.16, 2.44] | - | - | 1099 | 64.0 | 24 | 391 | 10/0/0 | 77 | 0.000 | 0 (errors 0) |
| policy | 10 | 1470664 [1466200, 1488336] | 0.95x | 0.99x [0.99, 1.00] | - | - | 811 | 52.5 | 23 | 119 | 0/0/10 | 200 | 0.244 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1542509 | 1573697 | 1.02x [1.01, 1.03] |

### pub-onetime50-load@0.5

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.5 phase=0s procs=4 dur=5s rate="192241" offered=768964/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 769554 [769526, 769583] | 1.00x | 1.00x [1.00, 1.00] | - | - | 856 | 65.8 | 23 | 66 | 0/0/10 | 200 | 0.243* | 0 (errors 0) |
| parta-off | 10 | 769555 [769515, 769601] | 1.00x | 1.00x | - | - | 882 | 65.2 | 23 | 68 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| nocache | 10 | 769541 [769513, 769567] | 1.00x | 1.00x [1.00, 1.00] | - | - | 933 | 76.4 | 22 | 72 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 769575 [769551, 769599] | 1.00x | 1.00x [1.00, 1.00] | - | - | 1109 | 117.7 | 24 | 85 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| admit | 10 | 769517 [769382, 769548] | 1.00x | 1.00x [1.00, 1.00] | - | - | 870 | 54.1 | 24 | 67 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+lockfree | 10 | 769496 [769387, 769558] | 1.00x | 1.00x [1.00, 1.00] | - | - | 756 | 45.6 | 22 | 58 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 769513 [769411, 769541] | 1.00x | 1.00x [1.00, 1.00] | - | - | 764 | 48.6 | 23 | 59 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 769524 [769479, 769562] | 1.00x | 1.00x [1.00, 1.00] | - | - | 712 | 48.6 | 23 | 55 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 768931 [768906, 768974] | 1.00x | 1.00x [1.00, 1.00] | - | - | 800 | 54.6 | 24 | 62 | 0/0/10 | 0 | 0.243* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 769520 [769376, 769556] | 1.00x | 1.00x [1.00, 1.00] | - | - | 930 | 76.4 | 22 | 72 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 769559 [769523, 769581] | 1.00x | 1.00x [1.00, 1.00] | - | - | 882 | 65.0 | 23 | 68 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 769554 | 768931 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 768964 | 769554 | 1.001 | 856 | 856 | 66 |
| parta-off | 768964 | 769555 | 1.001 | 882 | 882 | 68 |
| nocache | 768964 | 769541 | 1.001 | 933 | 933 | 72 |
| lockfree | 768964 | 769575 | 1.001 | 1109 | 1109 | 85 |
| admit | 768964 | 769517 | 1.001 | 870 | 870 | 67 |
| admit+lockfree | 768964 | 769496 | 1.001 | 756 | 756 | 58 |
| admit+trie+selrb+lockfree | 768964 | 769513 | 1.001 | 764 | 764 | 59 |
| admit+trie+selrb+lockfree+optstore | 768964 | 769524 | 1.001 | 712 | 712 | 55 |
| stock-noprobe | 768964 | 768931 | 1.000 | 800 | 800 | 62 |
| parta-nocache | 768964 | 769520 | 1.001 | 930 | 930 | 72 |
| policy | 768964 | 769559 | 1.001 | 882 | 882 | 68 |

### pub-onetime50-load@0.8

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.5 phase=0s procs=4 dur=5s rate="307585" offered=1230340/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1230920 [1230854, 1230971] | 1.00x | 1.00x [1.00, 1.00] | - | - | 822 | 71.7 | 24 | 101 | 0/0/10 | 200 | 0.243* | 0 (errors 0) |
| parta-off | 10 | 1230942 [1230875, 1230991] | 1.00x | 1.00x | - | - | 850 | 72.0 | 24 | 105 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| nocache | 10 | 1230896 [1230686, 1231134] | 1.00x | 1.00x [1.00, 1.00] | - | - | 877 | 85.2 | 22 | 108 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1146017 [1142686, 1151017] | 0.93x | 0.93x [0.93, 0.93] | - | - | 1057 | 106.2 | 24 | 121 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |
| admit | 10 | 1230911 [1230863, 1230941] | 1.00x | 1.00x [1.00, 1.00] | - | - | 808 | 61.3 | 24 | 100 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+lockfree | 10 | 1230915 [1230875, 1230991] | 1.00x | 1.00x [1.00, 1.00] | - | - | 715 | 56.8 | 23 | 88 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 1230930 [1230878, 1230957] | 1.00x | 1.00x [1.00, 1.00] | - | - | 735 | 60.4 | 23 | 91 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1230899 [1230874, 1230937] | 1.00x | 1.00x [1.00, 1.00] | - | - | 681 | 60.4 | 23 | 84 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 1230312 [1230258, 1230391] | 1.00x | 1.00x [1.00, 1.00] | - | - | 784 | 71.9 | 24 | 96 | 0/0/10 | 0 | 0.243* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1230900 [1230793, 1230938] | 1.00x | 1.00x [1.00, 1.00] | - | - | 869 | 85.4 | 22 | 107 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| policy | 10 | 1230958 [1230890, 1230995] | 1.00x | 1.00x [1.00, 1.00] | - | - | 851 | 72.2 | 24 | 105 | 0/0/10 | 200 | 0.243 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1230920 | 1230312 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 1230340 | 1230920 | 1.000 | 822 | 822 | 101 |
| parta-off | 1230340 | 1230942 | 1.000 | 850 | 850 | 105 |
| nocache | 1230340 | 1230896 | 1.000 | 877 | 877 | 108 |
| lockfree | 1230340 | 1146017 | 0.920 | 1057 | 1057 | 121 |
| admit | 1230340 | 1230911 | 1.000 | 808 | 808 | 100 |
| admit+lockfree | 1230340 | 1230915 | 1.000 | 715 | 715 | 88 |
| admit+trie+selrb+lockfree | 1230340 | 1230930 | 1.000 | 735 | 735 | 91 |
| admit+trie+selrb+lockfree+optstore | 1230340 | 1230899 | 1.000 | 681 | 681 | 84 |
| stock-noprobe | 1230340 | 1230312 | 1.000 | 784 | 784 | 96 |
| parta-nocache | 1230340 | 1230900 | 1.000 | 869 | 869 | 107 |
| policy | 1230340 | 1230958 | 1.000 | 851 | 851 | 105 |

### pub-8sub-lchurn10k-sat

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1612290 [1550325, 1657885] | 1.00x | 1.00x [0.96, 1.05] | - | - | 2083 | 204.8 | 23 | 336 | 0/0/10 | 8061 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1611480 [1539615, 1653272] | 1.00x | 1.00x | - | - | 2090 | 202.5 | 24 | 337 | 0/0/10 | 8274 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1400507 [1363900, 1458521] | 0.87x | 0.87x [0.84, 0.92] | - | - | 2421 | 254.7 | 24 | 340 | 0/0/10 | 8378 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1998452 [1923357, 2105854] | 1.24x | 1.24x [1.19, 1.32] | - | - | 1705 | 137.3 | 24 | 341 | 0/0/10 | 8194 | 1.000 | 0 (errors 0) |
| admit | 10 | 1592871 [1550695, 1661648] | 0.99x | 0.99x [0.96, 1.05] | - | - | 2113 | 202.7 | 24 | 336 | 0/0/10 | 8282 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 1989963 [1933254, 2112299] | 1.23x | 1.23x [1.20, 1.32] | - | - | 1710 | 137.4 | 24 | 341 | 0/0/10 | 8102 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 2004733 [1915857, 2107577] | 1.24x | 1.24x [1.20, 1.31] | - | - | 1697 | 137.4 | 25 | 340 | 0/0/10 | 8205 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2006293 [1913155, 2077188] | 1.24x | 1.25x [1.19, 1.31] | - | - | 1697 | 137.4 | 24 | 340 | 0/0/10 | 8118 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1589023 [1542153, 1658827] | 0.99x | 0.99x [0.95, 1.05] | - | - | 2120 | 213.5 | 23 | 337 | 0/0/10 | 7914 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1408471 [1372803, 1464174] | 0.87x | 0.87x [0.85, 0.92] | - | - | 2419 | 251.5 | 24 | 340 | 0/0/10 | 8396 | 0.000 | 0 (errors 0) |
| policy | 10 | 1596095 [1554540, 1655390] | 0.99x | 0.99x [0.96, 1.05] | - | - | 2106 | 201.0 | 24 | 336 | 0/0/10 | 8221 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1612290 | 1589023 | 0.99x [0.95, 1.05] |

### pub-8sub-lchurn10k-load@0.5

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="191823" offered=767292/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 767849 [767798, 767897] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3374 | 277.7 | 24 | 259 | 0/0/10 | 9060 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 767868 [767697, 767896] | 1.00x | 1.00x | - | - | 3402 | 277.8 | 24 | 261 | 0/0/10 | 9096 | 1.000 | 0 (errors 0) |
| nocache | 10 | 767838 [767744, 767910] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3638 | 328.7 | 24 | 279 | 0/0/10 | 9134 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 767843 [767815, 767879] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2935 | 167.0 | 24 | 225 | 0/0/10 | 9039 | 1.000 | 0 (errors 0) |
| admit | 10 | 767864 [767752, 767905] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3400 | 277.8 | 23 | 261 | 0/0/10 | 9086 | 0.999 | 0 (errors 0) |
| admit+lockfree | 10 | 767826 [767783, 767875] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2943 | 167.0 | 24 | 226 | 0/0/10 | 8974 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 767817 [767796, 767875] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2952 | 167.1 | 24 | 227 | 0/0/10 | 9036 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 767857 [767805, 767878] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2945 | 167.1 | 24 | 226 | 0/0/10 | 9065 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 767238 [767171, 767301] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3366 | 277.7 | 23 | 258 | 0/0/10 | 9337 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 767836 [767760, 767855] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3642 | 328.6 | 23 | 280 | 0/0/10 | 9096 | 0.000 | 0 (errors 0) |
| policy | 10 | 767831 [767700, 767871] | 1.00x | 1.00x [1.00, 1.00] | - | - | 3402 | 277.6 | 24 | 261 | 0/0/10 | 9067 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 767849 | 767238 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 767292 | 767849 | 1.001 | 3374 | 3374 | 259 |
| parta-off | 767292 | 767868 | 1.000 | 3402 | 3402 | 261 |
| nocache | 767292 | 767838 | 1.001 | 3638 | 3638 | 279 |
| lockfree | 767292 | 767843 | 1.001 | 2935 | 2935 | 225 |
| admit | 767292 | 767864 | 1.001 | 3400 | 3400 | 261 |
| admit+lockfree | 767292 | 767826 | 1.001 | 2943 | 2943 | 226 |
| admit+trie+selrb+lockfree | 767292 | 767817 | 1.001 | 2952 | 2952 | 227 |
| admit+trie+selrb+lockfree+optstore | 767292 | 767857 | 1.001 | 2945 | 2945 | 226 |
| stock-noprobe | 767292 | 767238 | 1.000 | 3366 | 3366 | 258 |
| parta-nocache | 767292 | 767836 | 1.000 | 3642 | 3642 | 280 |
| policy | 767292 | 767831 | 1.001 | 3402 | 3402 | 261 |

### pub-8sub-lchurn10k-load@0.8

traffic=pub conns=4 subs=8 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="306916" offered=1227664/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1228196 [1228074, 1228399] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2572 | 262.8 | 23 | 316 | 0/0/10 | 8990 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 1228121 [1228064, 1228261] | 1.00x | 1.00x | - | - | 2580 | 262.6 | 24 | 317 | 0/0/10 | 8774 | 1.000 | 0 (errors 0) |
| nocache | 10 | 1228128 [1227673, 1228223] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2714 | 307.8 | 24 | 333 | 0/0/10 | 8792 | 0.000* | 0 (errors 0) |
| lockfree | 10 | 1228215 [1228064, 1228312] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2289 | 157.5 | 24 | 281 | 0/0/10 | 8933 | 1.000 | 0 (errors 0) |
| admit | 10 | 1228162 [1228014, 1228294] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2573 | 262.7 | 24 | 316 | 0/0/10 | 8857 | 1.000 | 0 (errors 0) |
| admit+lockfree | 10 | 1228165 [1228082, 1228239] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2288 | 157.7 | 24 | 281 | 0/0/10 | 8822 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 1228150 [1228005, 1228265] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2304 | 157.9 | 24 | 283 | 0/0/10 | 8935 | 1.000 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1228175 [1228123, 1228270] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2306 | 157.8 | 24 | 283 | 0/0/10 | 8834 | 1.000 | 0 (errors 0) |
| stock-noprobe | 10 | 1227583 [1227272, 1227721] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2569 | 262.3 | 23 | 315 | 0/0/10 | 8687 | 1.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1228093 [1227806, 1228294] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2718 | 306.9 | 24 | 334 | 0/0/10 | 8935 | 0.000 | 0 (errors 0) |
| policy | 10 | 1228045 [1227982, 1228149] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2575 | 262.8 | 24 | 316 | 0/0/10 | 8823 | 1.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1228196 | 1227583 | 1.00x [1.00, 1.00] |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 1227664 | 1228196 | 1.000 | 2572 | 2572 | 316 |
| parta-off | 1227664 | 1228121 | 1.000 | 2580 | 2580 | 317 |
| nocache | 1227664 | 1228128 | 1.000 | 2714 | 2714 | 333 |
| lockfree | 1227664 | 1228215 | 1.000 | 2289 | 2289 | 281 |
| admit | 1227664 | 1228162 | 1.000 | 2573 | 2573 | 316 |
| admit+lockfree | 1227664 | 1228165 | 1.000 | 2288 | 2288 | 281 |
| admit+trie+selrb+lockfree | 1227664 | 1228150 | 1.000 | 2304 | 2304 | 283 |
| admit+trie+selrb+lockfree+optstore | 1227664 | 1228175 | 1.000 | 2306 | 2306 | 283 |
| stock-noprobe | 1227664 | 1227583 | 1.000 | 2569 | 2569 | 315 |
| parta-nocache | 1227664 | 1228093 | 1.000 | 2718 | 2718 | 334 |
| policy | 1227664 | 1228045 | 1.000 | 2575 | 2575 | 316 |
