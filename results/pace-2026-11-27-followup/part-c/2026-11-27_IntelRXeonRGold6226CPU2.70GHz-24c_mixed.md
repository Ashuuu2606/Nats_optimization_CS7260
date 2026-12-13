# Part C: mixed

- Date: 2026-11-27 08:55 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-4-1, Slurm job 7376548 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_mixed_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh mixed` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_mixed_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_mixed_calibration.jsonl`.
- Subject reuse distances from a separate unmeasured pass (`reuse` field): `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_mixed_reuse.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_mixed_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### mixed

traffic=mixed conns=4 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 178163 [176200, 179640] | 1.00x | 1.06x [1.05, 1.06] | 671 | 1752 | 16135 | 743.1 | 25 | 288 | 0/0/10 | 200 | 0.089* | 0 (errors 0) |
| parta-off | 10 | 168390 [167886, 168798] | 0.95x | 1.00x | 714 | 1821 | 16836 | 751.9 | 25 | 284 | 0/0/10 | 200 | 0.092 | 0 (errors 0) |
| parta-off-noprobe | 10 | 282677 [282196, 283245] | 1.59x | 1.68x [1.67, 1.68] | 419 | 1140 | 11106 | 601.6 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 293433 [292789, 294790] | 1.65x | 1.74x [1.74, 1.75] | 392 | 1178 | 10661 | 718.4 | 25 | 313 | 0/0/10 | 200 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 311088 [310145, 312575] | 1.75x | 1.85x [1.84, 1.85] | 378 | 1081 | 10033 | 613.8 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 167665 [167181, 168397] | 0.94x | 1.00x [0.99, 1.00] | 723 | 1763 | 16592 | 691.7 | 25 | 278 | 0/0/10 | 200 | 0.398 | 0 (errors 0) |
| lockfree-noprobe | 10 | 263614 [262568, 264408] | 1.48x | 1.57x [1.56, 1.57] | 446 | 1218 | 11789 | 675.8 | 26 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 280122 [279087, 282120] | 1.57x | 1.66x [1.66, 1.67] | 409 | 1251 | 11205 | 698.1 | 25 | 313 | 0/0/10 | 200 | 0.192 | 0 (errors 0) |
| admit-noprobe | 10 | 306280 [305420, 307573] | 1.72x | 1.82x [1.81, 1.83] | 385 | 1089 | 10247 | 612.7 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 292916 [292139, 294207] | 1.64x | 1.74x [1.73, 1.74] | 395 | 1190 | 10626 | 580.9 | 25 | 311 | 0/0/10 | 200 | 0.492 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 305370 [302469, 306168] | 1.71x | 1.81x [1.80, 1.82] | 385 | 1098 | 10284 | 613.8 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 132775 [132380, 133458] | 0.75x | 0.79x [0.79, 0.79] | 908 | 2312 | 20238 | 975.7 | 24 | 269 | 0/0/10 | 200 | 0.108 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 245732 [244927, 246064] | 1.38x | 1.46x [1.46, 1.46] | 478 | 1316 | 12628 | 791.4 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 289262 [288126, 289502] | 1.62x | 1.72x [1.71, 1.72] | 399 | 1205 | 10749 | 587.0 | 25 | 311 | 0/0/10 | 200 | 0.493 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 304383 [302350, 305002] | 1.71x | 1.81x [1.80, 1.81] | 387 | 1106 | 10337 | 617.0 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 287163 [286613, 287867] | 1.61x | 1.71x [1.70, 1.71] | 400 | 1222 | 10797 | 586.7 | 24 | 310 | 0/0/10 | 200 | 0.493 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 304597 [303529, 305329] | 1.71x | 1.81x [1.80, 1.82] | 386 | 1098 | 10302 | 617.4 | 25 | 314 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 285873 [284944, 286584] | 1.60x | 1.70x [1.69, 1.70] | 414 | 1138 | 10990 | 602.6 | 25 | 314 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 292118 [291433, 293866] | 1.64x | 1.73x [1.73, 1.74] | 393 | 1189 | 10708 | 718.9 | 25 | 313 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 310653 [309396, 311593] | 1.74x | 1.84x [1.84, 1.85] | 378 | 1085 | 10035 | 613.8 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 167293 [166207, 168556] | 0.94x | 0.99x [0.99, 1.00] | 720 | 1829 | 16894 | 753.4 | 25 | 283 | 0/0/10 | 200 | 0.093 | 0 (errors 0) |
| policy-noprobe | 10 | 311200 [309464, 311939] | 1.75x | 1.85x [1.84, 1.85] | 379 | 1079 | 10056 | 613.5 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 178163 | 285873 | 1.60x [1.59, 1.61] |
| parta-off | 168390 | 282677 | 1.68x [1.67, 1.68] |
| nocache | 293433 | 311088 | 1.06x [1.06, 1.06] |
| lockfree | 167665 | 263614 | 1.57x [1.57, 1.58] |
| admit | 280122 | 306280 | 1.09x [1.09, 1.10] |
| admit+lockfree | 292916 | 305370 | 1.04x [1.04, 1.05] |
| trie+selrb | 132775 | 245732 | 1.85x [1.84, 1.86] |
| admit+trie+selrb+lockfree | 289262 | 304383 | 1.05x [1.05, 1.06] |
| admit+trie+selrb+lockfree+optstore | 287163 | 304597 | 1.06x [1.06, 1.06] |
| parta-nocache | 292118 | 310653 | 1.06x [1.06, 1.07] |
| policy | 167293 | 311200 | 1.86x [1.85, 1.87] |

### mixed-cchurn200

traffic=mixed conns=4 subs=4 wchurn=0 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 177704 [177099, 178540] | 1.00x | 1.06x [1.06, 1.07] | 668 | 1847 | 16209 | 788.2 | 27 | 288 | 0/0/10 | 999 | 0.093* | 0 (errors 0) |
| parta-off | 10 | 167601 [165755, 168033] | 0.94x | 1.00x | 712 | 1933 | 16935 | 799.0 | 27 | 284 | 0/0/10 | 999 | 0.097 | 0 (errors 0) |
| parta-off-noprobe | 10 | 203049 [202344, 204713] | 1.14x | 1.21x [1.21, 1.22] | 579 | 1666 | 14692 | 689.9 | 27 | 298 | 0/0/10 | 801 | 0.033 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 296592 [295483, 298053] | 1.67x | 1.77x [1.76, 1.78] | 390 | 1192 | 10586 | 733.4 | 27 | 314 | 0/0/10 | 999 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 302649 [301814, 303255] | 1.70x | 1.81x [1.80, 1.82] | 384 | 1154 | 10358 | 674.4 | 29 | 313 | 0/0/10 | 801 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 166097 [165839, 167022] | 0.93x | 0.99x [0.99, 1.00] | 723 | 1908 | 16804 | 740.5 | 27 | 279 | 0/0/10 | 999 | 0.395 | 0 (errors 0) |
| lockfree-noprobe | 10 | 163608 [162871, 164302] | 0.92x | 0.98x [0.97, 0.98] | 735 | 1931 | 17233 | 792.1 | 27 | 283 | 0/0/10 | 801 | 0.327 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 267089 [266326, 267635] | 1.50x | 1.59x [1.59, 1.60] | 422 | 1413 | 11643 | 729.6 | 27 | 311 | 0/0/10 | 1001 | 0.167 | 0 (errors 0) |
| admit-noprobe | 10 | 275208 [274026, 277178] | 1.55x | 1.64x [1.64, 1.65] | 413 | 1349 | 11340 | 678.6 | 27 | 312 | 0/0/10 | 804 | 0.051 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 279920 [278247, 281089] | 1.58x | 1.67x [1.66, 1.68] | 406 | 1316 | 11050 | 599.6 | 27 | 309 | 0/0/10 | 1001 | 0.472 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 273478 [272886, 274298] | 1.54x | 1.63x [1.63, 1.64] | 417 | 1329 | 11403 | 657.8 | 28 | 312 | 0/0/10 | 801 | 0.312 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 133068 [132496, 133963] | 0.75x | 0.79x [0.79, 0.80] | 906 | 2342 | 20273 | 1007.6 | 27 | 269 | 0/0/10 | 1000 | 0.116 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 159851 [159320, 160742] | 0.90x | 0.95x [0.95, 0.96] | 744 | 2075 | 17793 | 888.4 | 27 | 284 | 0/0/10 | 802 | 0.043 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 290658 [289643, 291944] | 1.64x | 1.73x [1.73, 1.75] | 398 | 1196 | 10727 | 598.4 | 28 | 312 | 0/0/10 | 999 | 0.493 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 283506 [282867, 285741] | 1.60x | 1.69x [1.69, 1.71] | 408 | 1220 | 11055 | 651.1 | 28 | 313 | 0/0/10 | 800 | 0.333 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 288793 [288202, 289973] | 1.63x | 1.72x [1.72, 1.74] | 399 | 1205 | 10755 | 597.9 | 28 | 311 | 0/0/10 | 1000 | 0.493 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 282798 [281845, 283588] | 1.59x | 1.69x [1.68, 1.70] | 409 | 1231 | 11047 | 652.4 | 27 | 312 | 0/0/10 | 802 | 0.334 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 213814 [213090, 214365] | 1.20x | 1.28x [1.27, 1.28] | 548 | 1587 | 14090 | 685.6 | 27 | 301 | 0/0/10 | 800 | 0.031* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 295331 [293479, 296193] | 1.66x | 1.76x [1.75, 1.77] | 392 | 1194 | 10635 | 734.2 | 27 | 314 | 0/0/10 | 1000 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 301116 [299933, 301691] | 1.69x | 1.80x [1.79, 1.81] | 387 | 1152 | 10431 | 674.1 | 27 | 314 | 0/0/10 | 800 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 166417 [166047, 167314] | 0.94x | 0.99x [0.99, 1.00] | 718 | 1939 | 17040 | 799.0 | 28 | 284 | 0/0/10 | 1000 | 0.095 | 0 (errors 0) |
| policy-noprobe | 10 | 300882 [300329, 301544] | 1.69x | 1.80x [1.79, 1.81] | 387 | 1152 | 10429 | 674.5 | 28 | 314 | 0/0/10 | 801 | 0.001 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 177704 | 213814 | 1.20x [1.20, 1.21] |
| parta-off | 167601 | 203049 | 1.21x [1.21, 1.22] |
| nocache | 296592 | 302649 | 1.02x [1.02, 1.02] |
| lockfree | 166097 | 163608 | 0.99x [0.98, 0.99] |
| admit | 267089 | 275208 | 1.03x [1.03, 1.03] |
| admit+lockfree | 279920 | 273478 | 0.98x [0.97, 0.98] |
| trie+selrb | 133068 | 159851 | 1.20x [1.20, 1.21] |
| admit+trie+selrb+lockfree | 290658 | 283506 | 0.98x [0.97, 0.98] |
| admit+trie+selrb+lockfree+optstore | 288793 | 282798 | 0.98x [0.97, 0.98] |
| parta-nocache | 295331 | 301116 | 1.02x [1.02, 1.02] |
| policy | 166417 | 300882 | 1.81x [1.80, 1.81] |

### mixed-wchurn1k

traffic=mixed conns=4 subs=4 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 133590 [131060, 136622] | 1.00x | 1.05x [1.04, 1.07] | 909 | 2251 | 19431 | 860.3 | 24 | 260 | 0/0/10 | 2200 | 0.264* | 0 (errors 0) |
| parta-off | 10 | 127301 [124911, 128253] | 0.95x | 1.00x | 957 | 2346 | 20165 | 865.1 | 25 | 256 | 0/0/10 | 2200 | 0.266 | 0 (errors 0) |
| parta-off-noprobe | 10 | 130294 [127007, 130842] | 0.98x | 1.02x [1.00, 1.04] | 936 | 2285 | 19787 | 857.5 | 25 | 258 | 0/0/10 | 2000 | 0.246 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 269431 [267911, 271521] | 2.02x | 2.12x [2.09, 2.15] | 408 | 1364 | 11264 | 845.5 | 25 | 304 | 0/0/10 | 2199 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 271131 [270026, 273207] | 2.03x | 2.13x [2.11, 2.16] | 407 | 1345 | 11220 | 840.9 | 24 | 304 | 0/0/10 | 2000 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 154106 [153682, 154714] | 1.15x | 1.21x [1.20, 1.23] | 784 | 1958 | 17227 | 715.0 | 25 | 266 | 0/0/10 | 2199 | 0.401 | 0 (errors 0) |
| lockfree-noprobe | 10 | 155551 [155379, 156103] | 1.16x | 1.22x [1.21, 1.24] | 776 | 1930 | 17083 | 712.6 | 25 | 266 | 0/0/10 | 2000 | 0.401 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 243351 [242471, 244394] | 1.82x | 1.91x [1.89, 1.94] | 449 | 1493 | 12303 | 802.7 | 25 | 299 | 0/0/10 | 2200 | 0.346 | 0 (errors 0) |
| admit-noprobe | 10 | 246460 [245296, 247966] | 1.84x | 1.94x [1.92, 1.97] | 443 | 1464 | 12168 | 799.8 | 24 | 300 | 0/0/10 | 2000 | 0.338 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 272488 [271420, 273414] | 2.04x | 2.14x [2.12, 2.17] | 409 | 1349 | 10973 | 537.9 | 25 | 299 | 0/0/10 | 2200 | 0.494 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 274512 [272829, 275447] | 2.05x | 2.16x [2.14, 2.19] | 407 | 1330 | 10897 | 536.8 | 24 | 299 | 0/0/10 | 2000 | 0.494 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 109046 [108508, 109256] | 0.82x | 0.86x [0.85, 0.87] | 1117 | 2675 | 23065 | 1081.9 | 25 | 252 | 0/0/10 | 2200 | 0.278 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 110228 [108817, 111114] | 0.83x | 0.87x [0.85, 0.88] | 1106 | 2642 | 22801 | 1076.4 | 23 | 251 | 0/0/10 | 2000 | 0.269 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 275289 [274230, 276606] | 2.06x | 2.16x [2.14, 2.20] | 406 | 1324 | 10850 | 544.5 | 25 | 299 | 0/0/10 | 2199 | 0.494 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 277516 [276085, 278681] | 2.08x | 2.18x [2.16, 2.21] | 403 | 1306 | 10786 | 543.4 | 24 | 299 | 0/0/10 | 2000 | 0.494 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 272635 [271575, 273946] | 2.04x | 2.14x [2.12, 2.17] | 409 | 1330 | 10949 | 545.5 | 25 | 298 | 0/0/10 | 2199 | 0.494 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 274011 [273177, 275475] | 2.05x | 2.15x [2.13, 2.19] | 407 | 1329 | 10869 | 544.4 | 25 | 299 | 0/0/10 | 2000 | 0.494 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 137693 [134506, 138813] | 1.03x | 1.08x [1.06, 1.10] | 884 | 2188 | 19046 | 849.3 | 24 | 262 | 0/0/10 | 2000 | 0.243* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 268880 [267328, 269882] | 2.01x | 2.11x [2.09, 2.14] | 409 | 1361 | 11330 | 846.8 | 24 | 304 | 0/0/10 | 2199 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 270217 [269128, 271791] | 2.02x | 2.12x [2.11, 2.15] | 407 | 1356 | 11252 | 839.6 | 25 | 304 | 0/0/10 | 2000 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 126685 [125421, 127606] | 0.95x | 1.00x [0.98, 1.01] | 962 | 2331 | 20227 | 865.5 | 25 | 256 | 0/0/10 | 2200 | 0.266 | 0 (errors 0) |
| policy-noprobe | 10 | 128579 [127110, 130948] | 0.96x | 1.01x [0.99, 1.03] | 950 | 2294 | 20005 | 861.4 | 23 | 257 | 0/0/10 | 2000 | 0.256 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 133590 | 137693 | 1.03x [1.01, 1.04] |
| parta-off | 127301 | 130294 | 1.02x [1.00, 1.04] |
| nocache | 269431 | 271131 | 1.01x [1.00, 1.01] |
| lockfree | 154106 | 155551 | 1.01x [1.01, 1.01] |
| admit | 243351 | 246460 | 1.01x [1.01, 1.02] |
| admit+lockfree | 272488 | 274512 | 1.01x [1.00, 1.01] |
| trie+selrb | 109046 | 110228 | 1.01x [1.00, 1.02] |
| admit+trie+selrb+lockfree | 275289 | 277516 | 1.01x [1.00, 1.01] |
| admit+trie+selrb+lockfree+optstore | 272635 | 274011 | 1.01x [1.00, 1.01] |
| parta-nocache | 268880 | 270217 | 1.00x [1.00, 1.01] |
| policy | 126685 | 128579 | 1.01x [1.00, 1.03] |

### mixed-oldreq

traffic=mixed conns=4 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s zipf="1.1"

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 72174 [71850, 72343] | 1.00x | 1.05x [1.05, 1.06] | 1730 | 3531 | 34540 | 2165.8 | 24 | 249 | 0/0/10 | 144534 | 0.584* | 0 (errors 0) |
| parta-off | 10 | 68566 [68232, 68914] | 0.95x | 1.00x | 1825 | 3664 | 35855 | 2176.6 | 24 | 246 | 0/0/10 | 137301 | 0.588 | 0 (errors 0) |
| parta-off-noprobe | 10 | 69785 [69586, 70070] | 0.97x | 1.02x [1.01, 1.02] | 1798 | 3581 | 35276 | 2167.5 | 24 | 246 | 0/0/10 | 139552 | 0.599 | probe off: 0 undelivered (errors 0) |
| nocache | 10 | 72174 [71893, 72503] | 1.00x | 1.05x [1.05, 1.06] | 1732 | 3459 | 34721 | 2295.6 | 23 | 251 | 0/0/10 | 144512 | 0.000* | 0 (errors 0) |
| nocache-noprobe | 10 | 72501 [72208, 72836] | 1.00x | 1.06x [1.05, 1.06] | 1728 | 3447 | 34482 | 2290.7 | 24 | 250 | 0/0/10 | 144979 | 0.000* | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 98472 [97958, 98567] | 1.36x | 1.44x [1.43, 1.44] | 1263 | 2700 | 27586 | 1520.9 | 25 | 271 | 0/0/10 | 197115 | 0.569 | 0 (errors 0) |
| lockfree-noprobe | 10 | 100497 [100275, 100699] | 1.39x | 1.47x [1.46, 1.47] | 1237 | 2638 | 27103 | 1514.7 | 25 | 273 | 0/0/10 | 200965 | 0.577 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 72204 [71945, 72321] | 1.00x | 1.05x [1.05, 1.06] | 1736 | 3449 | 34536 | 2171.1 | 25 | 250 | 0/0/10 | 144591 | 0.580 | 0 (errors 0) |
| admit-noprobe | 10 | 73609 [73309, 73776] | 1.02x | 1.07x [1.07, 1.08] | 1702 | 3390 | 34006 | 2159.9 | 24 | 250 | 0/0/10 | 147199 | 0.597 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 96703 [96435, 96851] | 1.34x | 1.41x [1.40, 1.42] | 1289 | 2704 | 27209 | 1441.0 | 25 | 263 | 0/0/10 | 193579 | 0.566 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 98934 [98645, 99760] | 1.37x | 1.44x [1.44, 1.45] | 1261 | 2606 | 26662 | 1433.4 | 25 | 264 | 0/0/10 | 197830 | 0.580 | probe off: 0 undelivered (errors 0) |
| trie+selrb | 10 | 63321 [63053, 63530] | 0.88x | 0.92x [0.92, 0.93] | 1985 | 3926 | 38265 | 2229.8 | 25 | 242 | 0/0/10 | 126828 | 0.594 | 0 (errors 0) |
| trie+selrb-noprobe | 10 | 64247 [64184, 64561] | 0.89x | 0.94x [0.93, 0.94] | 1957 | 3875 | 37729 | 2213.5 | 25 | 243 | 0/0/10 | 128464 | 0.606 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree | 10 | 95352 [94953, 95457] | 1.32x | 1.39x [1.38, 1.40] | 1307 | 2725 | 27561 | 1445.2 | 25 | 263 | 0/0/10 | 190863 | 0.567 | 0 (errors 0) |
| admit+trie+selrb+lockfree-noprobe | 10 | 97606 [97520, 98086] | 1.35x | 1.42x [1.42, 1.43] | 1278 | 2644 | 26976 | 1434.3 | 25 | 264 | 0/0/10 | 195178 | 0.581 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 101300 [100736, 101534] | 1.40x | 1.48x [1.47, 1.48] | 1230 | 2589 | 26377 | 1437.0 | 25 | 267 | 0/0/10 | 202778 | 0.566 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 103552 [103189, 103807] | 1.43x | 1.51x [1.50, 1.52] | 1202 | 2529 | 25864 | 1429.6 | 25 | 268 | 0/0/10 | 207063 | 0.576 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 72948 [72716, 73193] | 1.01x | 1.06x [1.06, 1.07] | 1712 | 3477 | 34153 | 2158.6 | 23 | 249 | 0/0/10 | 145880 | 0.595* | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 69730 [69627, 70127] | 0.97x | 1.02x [1.01, 1.02] | 1795 | 3543 | 35679 | 2303.2 | 24 | 249 | 0/0/10 | 139639 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 70292 [70105, 70538] | 0.97x | 1.03x [1.02, 1.03] | 1783 | 3549 | 35318 | 2298.1 | 25 | 248 | 0/0/10 | 140563 | 0.000 | probe off: 0 undelivered (errors 0) |
| policy | 10 | 68587 [68036, 68800] | 0.95x | 1.00x [1.00, 1.01] | 1826 | 3660 | 35802 | 2177.3 | 24 | 246 | 0/0/10 | 137356 | 0.588 | 0 (errors 0) |
| policy-noprobe | 10 | 69466 [69243, 69733] | 0.96x | 1.01x [1.01, 1.02] | 1806 | 3629 | 35349 | 2168.8 | 23 | 246 | 0/0/10 | 138912 | 0.600 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 72174 | 72948 | 1.01x [1.01, 1.02] |
| parta-off | 68566 | 69785 | 1.02x [1.01, 1.02] |
| nocache | 72174 | 72501 | 1.00x [1.00, 1.01] |
| lockfree | 98472 | 100497 | 1.02x [1.02, 1.02] |
| admit | 72204 | 73609 | 1.02x [1.02, 1.02] |
| admit+lockfree | 96703 | 98934 | 1.02x [1.02, 1.03] |
| trie+selrb | 63321 | 64247 | 1.01x [1.01, 1.02] |
| admit+trie+selrb+lockfree | 95352 | 97606 | 1.02x [1.02, 1.03] |
| admit+trie+selrb+lockfree+optstore | 101300 | 103552 | 1.02x [1.02, 1.03] |
| parta-nocache | 69730 | 70292 | 1.01x [1.00, 1.01] |
| policy | 68587 | 69466 | 1.01x [1.01, 1.02] |
