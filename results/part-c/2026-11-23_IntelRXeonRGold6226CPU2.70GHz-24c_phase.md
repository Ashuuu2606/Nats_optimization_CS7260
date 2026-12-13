# Part C: phase

- Date: 2026-11-23 11:23 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_phase_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh phase` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_phase_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_phase_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### phase-pub

traffic=pub conns=4 subs=4 wchurn=5000 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=5s procs=4 dur=40s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 907352 [863612, 969473] | 1.00x | 1.02x [0.97, 1.06] | - | - | 2861 | 209.5 | 32 | 258 | 0/0/10 | 4952 | 0.304* | 0 (errors 0) |
| parta-off | 10 | 887301 [869700, 947121] | 0.98x | 1.00x | - | - | 2883 | 210.2 | 31 | 256 | 0/0/10 | 4973 | 0.325 | 0 (errors 0) |
| nocache | 10 | 1560045 [1550735, 1572301] | 1.72x | 1.76x [1.67, 1.79] | - | - | 2238 | 221.1 | 33 | 349 | 0/0/10 | 4505 | 0.000* | 0 (errors 0) |
| trie+selrb | 10 | 756557 [683492, 807698] | 0.83x | 0.85x [0.78, 0.89] | - | - | 3203 | 272.0 | 32 | 242 | 0/0/10 | 5000 | 0.350 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 1492590 [1479861, 1503417] | 1.64x | 1.68x [1.61, 1.71] | - | - | 2256 | 173.3 | 32 | 337 | 0/0/10 | 4588 | 0.443 | 0 (errors 0) |
| stock-noprobe | 10 | 998466 [940183, 1026674] | 1.10x | 1.13x [1.07, 1.16] | - | - | 2662 | 187.9 | 32 | 265 | 0/0/10 | 4841 | 0.218* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1169051 [1121593, 1205318] | 1.29x | 1.32x [1.26, 1.36] | - | - | 2541 | 221.8 | 32 | 298 | 0/0/10 | 4706 | 0.100 | 0 (errors 0) |

### phase-rr

traffic=reqrep conns=4 subs=0 wchurn=5000 lchurn=0 cchurn=200 mqttchurn=0 onetime=0 phase=5s procs=4 dur=40s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 134311 [134010, 135174] | 1.00x | 1.01x [1.00, 1.01] | 881 | 2366 | 18285 | 847.9 | 33 | 246 | 0/0/10 | 5595 | 0.185* | 0 (errors 0) |
| parta-off | 10 | 133268 [131944, 134148] | 0.99x | 1.00x | 888 | 2380 | 18325 | 849.7 | 32 | 244 | 0/0/10 | 5595 | 0.186 | 0 (errors 0) |
| nocache | 10 | 287717 [286793, 288319] | 2.14x | 2.16x [2.15, 2.17] | 402 | 1234 | 10871 | 827.5 | 33 | 313 | 0/0/10 | 5595 | 0.000* | 0 (errors 0) |
| trie+selrb | 10 | 116729 [116195, 117159] | 0.87x | 0.88x [0.87, 0.88] | 1046 | 2400 | 20623 | 1076.5 | 32 | 241 | 0/0/10 | 5596 | 0.200 | 0 (errors 0) |
| admit+trie+selrb+lockfree | 10 | 294472 [293057, 295608] | 2.19x | 2.21x [2.20, 2.22] | 391 | 1215 | 10349 | 563.5 | 33 | 305 | 0/0/10 | 5596 | 0.481 | 0 (errors 0) |
| stock-noprobe | 10 | 202554 [201395, 203884] | 1.51x | 1.52x [1.51, 1.53] | 469 | 2159 | 13443 | 682.0 | 32 | 272 | 0/0/10 | 5395 | 0.098* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 133104 [132483, 133547] | 0.99x | 1.00x [0.99, 1.00] | 890 | 2382 | 18342 | 849.8 | 33 | 244 | 0/0/10 | 5596 | 0.186 | 0 (errors 0) |
