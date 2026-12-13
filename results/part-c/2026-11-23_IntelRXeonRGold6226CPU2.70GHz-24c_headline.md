# Part C: headline

- Date: 2026-11-23 04:06 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-1-2, Slurm job 7250477 (full record: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_headline_machine.txt`)
- Binaries: stock 865fba20, parta 6ef0cf05, policy 54bdba47+fd39439c, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh headline` (harness commit 6ef0cf05)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_headline_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_headline_calibration.jsonl`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### headline-pub-nosub

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5532488 [5418249, 5649120] | 1.00x | 1.00x [0.98, 1.05] | - | - | 723 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 5540921 [5271030, 5660954] | 1.00x | 1.00x | - | - | 723 | 16.1 | 23 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 14277761 [13752769, 14312820] | 2.58x | 2.58x [2.53, 2.69] | - | - | 286 | 15.2 | 23 | 408 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| lockfree-noprobe | 10 | 13641404 [13359517, 13806237] | 2.47x | 2.46x [2.38, 2.57] | - | - | 297 | 16.0 | 25 | 405 | 0/0/10 | 0 | 1.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 5522578 [5411355, 5635423] | 1.00x | 1.00x [0.97, 1.05] | - | - | 726 | 16.0 | 24 | 401 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5548109 [5398251, 5658213] | 1.00x | 1.00x [0.98, 1.05] | - | - | 722 | 16.1 | 24 | 400 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |

### headline-pub-nosub-lchurn10k

traffic=pub conns=4 subs=0 wchurn=0 lchurn=10000 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=0 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 5065678 [4892320, 5143751] | 1.00x | 1.03x [1.00, 1.05] | - | - | 729 | 17.3 | 24 | 370 | 0/0/10 | 10287 | 1.000* | 0 (errors 0) |
| parta-off | 10 | 4913603 [4813275, 5054916] | 0.97x | 1.00x | - | - | 751 | 17.4 | 23 | 369 | 0/0/10 | 10561 | 1.000 | 0 (errors 0) |
| lockfree | 10 | 15221068 [14857549, 15325987] | 3.00x | 3.10x [2.98, 3.13] | - | - | 270 | 9.6 | 23 | 410 | 0/0/10 | 8680 | 1.000 | 0 (errors 0) |
| lockfree-noprobe | 10 | 14968697 [14719770, 15039846] | 2.95x | 3.05x [2.96, 3.08] | - | - | 272 | 8.4 | 23 | 407 | 0/0/10 | 7634 | 1.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 5175519 [5070077, 5217914] | 1.02x | 1.05x [1.02, 1.07] | - | - | 718 | 17.2 | 24 | 372 | 0/0/10 | 9775 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 5042684 [4877872, 5106262] | 1.00x | 1.03x [0.99, 1.04] | - | - | 733 | 17.3 | 24 | 369 | 0/0/10 | 10474 | 1.000 | 0 (errors 0) |
