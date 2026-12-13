# Part C: accounts

- Date: 2026-11-27 06:55 EST
- Machine: Intel(R) Xeon(R) Gold 6226 CPU @ 2.70GHz, 24 CPUs (2 sockets, 12 cores per socket, 1 threads per core), 187 GiB, Red Hat Enterprise Linux 9.8 (Plow), kernel 5.14.0-687.64.1.el9_8.x86_64, host atl1-1-02-010-4-1, Slurm job 7376548 (full record: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_accounts_machine.txt`)
- Binaries: stock 865fba20, parta cb90e58b, policy 8135d59a+df904481, go1.26.9
- Command: `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s PROBE_TWINS=rr CHURN_CONNS=4 MATCHED_FROM=results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl eval/matrix.sh accounts` (harness commit cb90e58b)
- Pinned: server on the first -procs CPUs of 0-7 (all of them for -procs 0), harness on 12-19; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=4 unless a workload sets -procs. Each run records the CPUs both processes were allowed (`server_cpus_allowed`, `harness_cpus_allowed`).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- 10 repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0.
- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_accounts_pprof/`.
- calibrateMatchCache costs (ns) per configuration: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_accounts_calibration.jsonl`.
- Subject reuse distances from a separate unmeasured pass (`reuse` field): `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_accounts_reuse.jsonl`.
- Expected trials: `results/part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_accounts_expected.tsv`.

Throughput is the median with a 95% confidence interval of the median in brackets; ratios are of medians, with a 95% bootstrap interval. `parta-off` (Part A, every switch off) is the baseline for mechanisms; `stock` shows the layout difference. Configurations ending in `-noprobe` run without the correctness probe, as a control for its cost. CPU ns/op is server CPU time per operation of the headline throughput; alloc B/op is server heap allocation per operation; RSS is the server's resident memory at the end of the window. Hit rate is hits/lookups from Part A's counters; a `*` marks stock's `cache_hit_rate`, which counts interest checks too and can exceed one.

### acct-reuse+rr

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s acctb="traffic=reqrep,inflight=32"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1556494 [1547134, 1564682] | 1.00x | 0.98x [0.97, 0.99] | - | - | 1940 | 203.6 | 28 | 338 | 0/0/10 | 200 | 0.566* | 0 (errors 0) |
| parta-off | 10 | 1588684 [1581965, 1595593] | 1.02x | 1.00x | - | - | 1915 | 201.8 | 28 | 339 | 0/0/10 | 200 | 0.571 | 0 (errors 0) |
| parta-off-noprobe | 10 | 1750467 [1738029, 1756813] | 1.12x | 1.10x [1.10, 1.11] | - | - | 1751 | 180.2 | 27 | 339 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1495933 [1489627, 1504950] | 0.96x | 0.94x [0.94, 0.95] | - | - | 2004 | 215.3 | 27 | 339 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 1719095 [1709951, 1730098] | 1.10x | 1.08x [1.08, 1.09] | - | - | 1763 | 183.6 | 28 | 339 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 1617032 [1602975, 1619749] | 1.04x | 1.02x [1.01, 1.02] | - | - | 1898 | 203.4 | 29 | 340 | 0/0/10 | 200 | 0.793 | 0 (errors 0) |
| lockfree-noprobe | 10 | 1745092 [1724948, 1756984] | 1.12x | 1.10x [1.09, 1.10] | - | - | 1768 | 185.2 | 27 | 340 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 1578523 [1569273, 1587802] | 1.01x | 0.99x [0.99, 1.00] | - | - | 1912 | 204.2 | 28 | 338 | 0/0/10 | 200 | 0.562 | 0 (errors 0) |
| admit-noprobe | 10 | 1733901 [1721564, 1748352] | 1.11x | 1.09x [1.08, 1.10] | - | - | 1753 | 182.5 | 28 | 339 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 1605315 [1593176, 1607706] | 1.03x | 1.01x [1.00, 1.01] | - | - | 1885 | 200.5 | 28 | 338 | 0/0/10 | 200 | 0.779 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 1732102 [1728176, 1743600] | 1.11x | 1.09x [1.09, 1.10] | - | - | 1760 | 182.5 | 28 | 340 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1610582 [1604728, 1616877] | 1.03x | 1.01x [1.01, 1.02] | - | - | 1881 | 200.6 | 28 | 339 | 0/0/10 | 200 | 0.776 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 1734241 [1718852, 1746018] | 1.11x | 1.09x [1.08, 1.10] | - | - | 1756 | 182.8 | 28 | 339 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 1723030 [1718322, 1731673] | 1.11x | 1.08x [1.08, 1.09] | - | - | 1767 | 181.4 | 28 | 338 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1569442 [1564261, 1585442] | 1.01x | 0.99x [0.98, 0.99] | - | - | 1915 | 205.1 | 27 | 338 | 0/0/10 | 200 | 0.558 | 0 (errors 0) |
| policy-noprobe | 10 | 1732892 [1725301, 1738283] | 1.11x | 1.09x [1.08, 1.09] | - | - | 1751 | 183.1 | 27 | 338 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1556494 | 1723030 | 1.11x [1.10, 1.11] |
| parta-off | 1588684 | 1750467 | 1.10x [1.10, 1.11] |
| parta-nocache | 1495933 | 1719095 | 1.15x [1.14, 1.16] |
| lockfree | 1617032 | 1745092 | 1.08x [1.07, 1.09] |
| admit | 1578523 | 1733901 | 1.10x [1.09, 1.11] |
| admit+lockfree | 1605315 | 1732102 | 1.08x [1.08, 1.09] |
| admit+trie+selrb+lockfree+optstore | 1610582 | 1734241 | 1.08x [1.07, 1.08] |
| policy | 1569442 | 1732892 | 1.10x [1.10, 1.11] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1556494 | 0 | 0.999* | 0 | 200 | 826 | 0 |
| stock | B | reqrep | 186968 | 2437 | 0.000* | 0 | 0 | 534 | 0 |
| parta-off | A | pub | 1588684 | 0 | 0.999 | 245404 | 200 | 832 | 0 |
| parta-off | B | reqrep | 184267 | 2462 | 0.000 | 184268 | 0 | 448 | 0 |
| parta-off-noprobe | A | pub | 1750467 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| parta-off-noprobe | B | reqrep | 189163 | 2327 | 0.000 | 189175 | 0 | 461 | 0 |
| parta-nocache | A | pub | 1495933 | 0 | 0.000 | 241341 | 200 | 0 | 0 |
| parta-nocache | B | reqrep | 192015 | 2408 | 0.000 | 192016 | 0 | 0 | 0 |
| parta-nocache-noprobe | A | pub | 1719095 | 0 | 0.000 | 0 | 0 | 0 | 0 |
| parta-nocache-noprobe | B | reqrep | 200495 | 2253 | 0.000 | 200490 | 0 | 0 | 0 |
| lockfree | A | pub | 1617032 | 0 | 1.000 | 675815 | 200 | 832 | 0 |
| lockfree | B | reqrep | 176504 | 2574 | 0.000 | 176495 | 0 | 779 | 0 |
| lockfree-noprobe | A | pub | 1745092 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| lockfree-noprobe | B | reqrep | 180452 | 2481 | 0.000 | 180456 | 0 | 752 | 0 |
| admit | A | pub | 1578523 | 0 | 0.998 | 246391 | 200 | 827 | 0 |
| admit | B | reqrep | 191763 | 2417 | 0.000 | 191766 | 0 | 702 | 0 |
| admit-noprobe | A | pub | 1733901 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit-noprobe | B | reqrep | 198045 | 2258 | 0.000 | 198047 | 0 | 420 | 0 |
| admit+lockfree | A | pub | 1605315 | 0 | 0.999 | 678855 | 200 | 828 | 0 |
| admit+lockfree | B | reqrep | 191604 | 2380 | 0.000 | 191600 | 0 | 484 | 0 |
| admit+lockfree-noprobe | A | pub | 1732102 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit+lockfree-noprobe | B | reqrep | 196647 | 2224 | 0.000 | 196652 | 0 | 738 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 1610582 | 0 | 0.999 | 672303 | 200 | 831 | 0 |
| admit+trie+selrb+lockfree+optstore | B | reqrep | 192592 | 2348 | 0.000 | 192576 | 0 | 462 | 0 |
| admit+trie+selrb+lockfree+optstore-noprobe | A | pub | 1734241 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit+trie+selrb+lockfree+optstore-noprobe | B | reqrep | 196322 | 2240 | 0.000 | 196319 | 0 | 712 | 0 |
| stock-noprobe | A | pub | 1723030 | 0 | 0.000* | 0 | 0 | 512 | 0 |
| stock-noprobe | B | reqrep | 191773 | 2305 | 0.000* | 0 | 0 | 768 | 0 |
| policy | A | pub | 1569442 | 0 | 0.999 | 246116 | 200 | 826 | 0 |
| policy | B | reqrep | 194651 | 2428 | 0.000 | 194652 | 0 | 0 | 0 |
| policy-noprobe | A | pub | 1732892 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| policy-noprobe | B | reqrep | 199658 | 2285 | 0.000 | 199658 | 0 | 0 | 0 |

### acct-reuse+onetime90

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s acctb="traffic=pub,subs=0,onetime=0.9"

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1824167 [1817785, 1850390] | 1.00x | 0.98x [0.98, 0.99] | - | - | 1145 | 116.3 | 26 | 353 | 0/0/10 | 200 | 0.180* | 0 (errors 0) |
| parta-off | 10 | 1863599 [1840914, 1867211] | 1.02x | 1.00x | - | - | 1148 | 117.1 | 27 | 354 | 0/0/10 | 200 | 0.185 | 0 (errors 0) |
| parta-nocache | 10 | 1099729 [1066616, 1166034] | 0.60x | 0.59x [0.58, 0.61] | - | - | 932 | 91.0 | 26 | 371 | 10/0/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 10 | 1861917 [1850789, 1868291] | 1.02x | 1.00x [0.99, 1.01] | - | - | 1283 | 143.8 | 27 | 354 | 0/0/10 | 200 | 0.438 | 0 (errors 0) |
| admit | 10 | 1750745 [1743844, 1763399] | 0.96x | 0.94x [0.94, 0.95] | - | - | 1064 | 109.8 | 25 | 354 | 0/0/10 | 200 | 0.190 | 0 (errors 0) |
| admit+lockfree | 10 | 1801834 [1794713, 1807332] | 0.99x | 0.97x [0.96, 0.98] | - | - | 1082 | 111.2 | 26 | 353 | 0/0/10 | 200 | 0.357 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1817930 [1801696, 1823708] | 1.00x | 0.98x [0.97, 0.98] | - | - | 1086 | 113.9 | 26 | 353 | 0/0/10 | 200 | 0.361 | 0 (errors 0) |
| stock-noprobe | 10 | 1989069 [1970445, 2000747] | 1.09x | 1.07x [1.06, 1.08] | - | - | 1083 | 106.7 | 26 | 353 | 0/0/10 | 0 | 0.023* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1170109 [1125932, 1227936] | 0.64x | 0.63x [0.61, 0.65] | - | - | 897 | 89.6 | 26 | 370 | 10/0/0 | 162 | 0.045 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1824167 | 1989069 | 1.09x [1.08, 1.10] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1824167 | 0 | 0.999* | 0 | 200 | 827 | 0 |
| stock | B | pub | 1257207 | 0 | 0.022* | 0 | 0 | 832 | 0 |
| parta-off | A | pub | 1863599 | 0 | 0.999 | 243536 | 200 | 830 | 0 |
| parta-off | B | pub | 1213961 | 0 | 0.023 | 1213712 | 0 | 1181 | 0 |
| parta-nocache | A | pub | 1099729 | 0 | 0.000 | 140431 | 200 | 0 | 0 |
| parta-nocache | B | pub | 2913787 | 0 | 0.000 | 2914593 | 0 | 0 | 0 |
| lockfree | A | pub | 1861917 | 0 | 1.000 | 668939 | 200 | 826 | 0 |
| lockfree | B | pub | 901627 | 0 | 0.021 | 901577 | 0 | 856 | 0 |
| admit | A | pub | 1750745 | 0 | 0.998 | 241000 | 200 | 830 | 0 |
| admit | B | pub | 1569974 | 0 | 0.066 | 1569694 | 0 | 670 | 0 |
| admit+lockfree | A | pub | 1801834 | 0 | 0.999 | 664854 | 200 | 830 | 0 |
| admit+lockfree | B | pub | 1465593 | 0 | 0.066 | 1465387 | 0 | 638 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 1817930 | 0 | 0.999 | 664437 | 200 | 831 | 0 |
| admit+trie+selrb+lockfree+optstore | B | pub | 1435235 | 0 | 0.066 | 1434979 | 0 | 657 | 0 |
| stock-noprobe | A | pub | 1989069 | 0 | 0.000* | 0 | 0 | 512 | 0 |
| stock-noprobe | B | pub | 1268092 | 0 | 0.023* | 0 | 0 | 884 | 0 |
| policy | A | pub | 1170109 | 0 | 0.998 | 140636 | 163 | 742 | 0 |
| policy | B | pub | 2997751 | 0 | 0.000 | 3001520 | 0 | 0 | 0 |

### acct-reuse+rr-ratelimited

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="250000" acctb="traffic=reqrep,inflight=32" offered=1000000/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1000359 [1000145, 1000469] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2742 | 259.9 | 27 | 327 | 0/0/10 | 200 | 0.553* | 0 (errors 0) |
| parta-off | 10 | 1000336 [1000158, 1000536] | 1.00x | 1.00x | - | - | 2742 | 259.7 | 27 | 327 | 0/0/10 | 200 | 0.555 | 0 (errors 0) |
| parta-off-noprobe | 10 | 999735 [999606, 999850] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2690 | 234.3 | 27 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 1000360 [1000090, 1000541] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2757 | 273.5 | 27 | 329 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 999790 [999623, 999855] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2668 | 238.7 | 26 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 1000363 [1000264, 1000562] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2763 | 264.5 | 28 | 328 | 0/0/10 | 200 | 0.776 | 0 (errors 0) |
| lockfree-noprobe | 10 | 999793 [999577, 999882] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2719 | 243.6 | 27 | 325 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 1000317 [1000056, 1000447] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2726 | 262.3 | 27 | 327 | 0/0/10 | 200 | 0.546 | 0 (errors 0) |
| admit-noprobe | 10 | 999780 [999664, 999920] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2678 | 237.5 | 27 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 1000431 [1000354, 1000536] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2715 | 257.8 | 27 | 326 | 0/0/10 | 200 | 0.764 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 999814 [999620, 999893] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2680 | 237.5 | 27 | 325 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1000283 [999929, 1000433] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2717 | 258.5 | 27 | 326 | 0/0/10 | 200 | 0.762 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 999816 [999680, 999845] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2680 | 237.9 | 28 | 324 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 999787 [999644, 999927] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2688 | 234.8 | 27 | 324 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1000381 [1000178, 1000461] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2711 | 263.1 | 27 | 325 | 0/0/10 | 200 | 0.543 | 0 (errors 0) |
| policy-noprobe | 10 | 999605 [999433, 999767] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2661 | 238.9 | 27 | 323 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1000359 | 999787 | 1.00x [1.00, 1.00] |
| parta-off | 1000336 | 999735 | 1.00x [1.00, 1.00] |
| parta-nocache | 1000360 | 999790 | 1.00x [1.00, 1.00] |
| lockfree | 1000363 | 999793 | 1.00x [1.00, 1.00] |
| admit | 1000317 | 999780 | 1.00x [1.00, 1.00] |
| admit+lockfree | 1000431 | 999814 | 1.00x [1.00, 1.00] |
| admit+trie+selrb+lockfree+optstore | 1000283 | 999816 | 1.00x [1.00, 1.00] |
| policy | 1000381 | 999605 | 1.00x [1.00, 1.00] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1000359 | 0 | 0.999* | 0 | 200 | 828 | 0 |
| stock | B | reqrep | 191726 | 2246 | 0.000* | 0 | 0 | 726 | 0 |
| parta-off | A | pub | 1000336 | 0 | 0.999 | 238497 | 200 | 832 | 0 |
| parta-off | B | reqrep | 191299 | 2263 | 0.000 | 191308 | 0 | 686 | 0 |
| parta-off-noprobe | A | pub | 999735 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| parta-off-noprobe | B | reqrep | 203552 | 2049 | 0.000 | 203556 | 0 | 420 | 0 |
| parta-nocache | A | pub | 1000360 | 0 | 0.000 | 238228 | 200 | 0 | 0 |
| parta-nocache | B | reqrep | 194178 | 2264 | 0.000 | 194184 | 0 | 0 | 0 |
| parta-nocache-noprobe | A | pub | 999790 | 0 | 0.000 | 0 | 0 | 0 | 0 |
| parta-nocache-noprobe | B | reqrep | 215552 | 1964 | 0.000 | 215553 | 0 | 0 | 0 |
| lockfree | A | pub | 1000363 | 0 | 1.000 | 645205 | 200 | 830 | 0 |
| lockfree | B | reqrep | 186191 | 2315 | 0.000 | 186189 | 0 | 602 | 0 |
| lockfree-noprobe | A | pub | 999793 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| lockfree-noprobe | B | reqrep | 195815 | 2133 | 0.000 | 195807 | 0 | 586 | 0 |
| admit | A | pub | 1000317 | 0 | 0.998 | 238864 | 200 | 830 | 0 |
| admit | B | reqrep | 198291 | 2173 | 0.000 | 198282 | 0 | 584 | 0 |
| admit-noprobe | A | pub | 999780 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit-noprobe | B | reqrep | 211958 | 1981 | 0.000 | 211968 | 0 | 666 | 0 |
| admit+lockfree | A | pub | 1000431 | 0 | 0.999 | 646168 | 200 | 828 | 0 |
| admit+lockfree | B | reqrep | 199053 | 2203 | 0.000 | 199058 | 0 | 678 | 0 |
| admit+lockfree-noprobe | A | pub | 999814 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit+lockfree-noprobe | B | reqrep | 211260 | 1980 | 0.000 | 211272 | 0 | 514 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 1000283 | 0 | 0.999 | 643783 | 200 | 828 | 0 |
| admit+trie+selrb+lockfree+optstore | B | reqrep | 200361 | 2141 | 0.000 | 200366 | 0 | 780 | 0 |
| admit+trie+selrb+lockfree+optstore-noprobe | A | pub | 999816 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| admit+trie+selrb+lockfree+optstore-noprobe | B | reqrep | 210855 | 1979 | 0.000 | 210872 | 0 | 420 | 0 |
| stock-noprobe | A | pub | 999787 | 0 | 0.000* | 0 | 0 | 512 | 0 |
| stock-noprobe | B | reqrep | 205111 | 2032 | 0.000* | 0 | 0 | 557 | 0 |
| policy | A | pub | 1000381 | 0 | 0.999 | 238481 | 200 | 829 | 0 |
| policy | B | reqrep | 200103 | 2185 | 0.000 | 200118 | 0 | 0 | 0 |
| policy-noprobe | A | pub | 999605 | 0 | 0.000 | 0 | 0 | 512 | 0 |
| policy-noprobe | B | reqrep | 215049 | 1966 | 0.000 | 215043 | 0 | 0 | 0 |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 1000000 | 1000359 | 1.000 | 2742 | 2361 | 327 |
| parta-off | 1000000 | 1000336 | 1.000 | 2742 | 2362 | 327 |
| parta-off-noprobe | 1000000 | 999735 | 0.999 | 2690 | 2299 | 324 |
| parta-nocache | 1000000 | 1000360 | 1.000 | 2757 | 2369 | 329 |
| parta-nocache-noprobe | 1000000 | 999790 | 1.000 | 2668 | 2266 | 324 |
| lockfree | 1000000 | 1000363 | 1.000 | 2763 | 2387 | 328 |
| lockfree-noprobe | 1000000 | 999793 | 0.999 | 2719 | 2336 | 325 |
| admit | 1000000 | 1000317 | 1.000 | 2726 | 2339 | 327 |
| admit-noprobe | 1000000 | 999780 | 1.000 | 2678 | 2279 | 324 |
| admit+lockfree | 1000000 | 1000431 | 1.000 | 2715 | 2328 | 326 |
| admit+lockfree-noprobe | 1000000 | 999814 | 1.000 | 2680 | 2282 | 325 |
| admit+trie+selrb+lockfree+optstore | 1000000 | 1000283 | 1.000 | 2717 | 2328 | 326 |
| admit+trie+selrb+lockfree+optstore-noprobe | 1000000 | 999816 | 1.000 | 2680 | 2282 | 324 |
| stock-noprobe | 1000000 | 999787 | 0.999 | 2688 | 2297 | 324 |
| policy | 1000000 | 1000381 | 1.000 | 2711 | 2322 | 325 |
| policy-noprobe | 1000000 | 999605 | 0.999 | 2661 | 2258 | 323 |

### acct-reuse-alone

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1976980 [1969524, 1988877] | 1.00x | 0.99x [0.98, 0.99] | - | - | 1691 | 150.8 | 24 | 335 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 2005817 [1989013, 2019249] | 1.01x | 1.00x | - | - | 1681 | 150.6 | 24 | 337 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| parta-nocache | 10 | 1931081 [1909428, 1944677] | 0.98x | 0.96x [0.95, 0.97] | - | - | 1752 | 157.8 | 24 | 338 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 10 | 2017471 [2004688, 2026224] | 1.02x | 1.01x [1.00, 1.01] | - | - | 1671 | 148.6 | 24 | 337 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 1998773 [1982696, 2021090] | 1.01x | 1.00x [0.99, 1.01] | - | - | 1684 | 150.6 | 24 | 337 | 0/0/10 | 200 | 0.998 | 0 (errors 0) |
| admit+lockfree | 10 | 2015157 [2004587, 2025866] | 1.02x | 1.00x [1.00, 1.01] | - | - | 1673 | 148.6 | 24 | 336 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 2019325 [2000594, 2040386] | 1.02x | 1.01x [1.00, 1.02] | - | - | 1664 | 148.6 | 25 | 337 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 2131754 [2099789, 2146082] | 1.08x | 1.06x [1.05, 1.07] | - | - | 1569 | 134.4 | 24 | 334 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 2003135 [1982198, 2010007] | 1.01x | 1.00x [0.99, 1.01] | - | - | 1679 | 150.5 | 24 | 336 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1976980 | 2131754 | 1.08x [1.07, 1.09] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1976980 | 0 | 0.999* | 0 | 200 | 830 | 0 |
| parta-off | A | pub | 2005817 | 0 | 0.999 | 235114 | 200 | 828 | 0 |
| parta-nocache | A | pub | 1931081 | 0 | 0.000 | 232277 | 200 | 0 | 0 |
| lockfree | A | pub | 2017471 | 0 | 1.000 | 656563 | 200 | 829 | 0 |
| admit | A | pub | 1998773 | 0 | 0.998 | 234695 | 200 | 832 | 0 |
| admit+lockfree | A | pub | 2015157 | 0 | 0.999 | 656928 | 200 | 832 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 2019325 | 0 | 0.999 | 649433 | 200 | 828 | 0 |
| stock-noprobe | A | pub | 2131754 | 0 | 0.000* | 0 | 0 | 512 | 0 |
| policy | A | pub | 2003135 | 0 | 0.999 | 234572 | 200 | 834 | 0 |

### acct-reuse-alone-ratelimited

traffic=pub conns=4 subs=8 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s rate="250000" offered=1000000/s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1000448 [1000349, 1000470] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2587 | 186.9 | 23 | 259 | 0/0/10 | 200 | 0.999* | 0 (errors 0) |
| parta-off | 10 | 1000470 [1000416, 1000529] | 1.00x | 1.00x | - | - | 2584 | 186.8 | 23 | 259 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| parta-nocache | 10 | 1000451 [1000282, 1000527] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2672 | 198.7 | 24 | 267 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 10 | 1000420 [1000326, 1000504] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2559 | 184.3 | 24 | 256 | 0/0/10 | 200 | 1.000 | 0 (errors 0) |
| admit | 10 | 1000450 [1000322, 1000470] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2588 | 186.5 | 24 | 259 | 0/0/10 | 200 | 0.998 | 0 (errors 0) |
| admit+lockfree | 10 | 1000417 [1000316, 1000479] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2579 | 184.0 | 24 | 258 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1000413 [1000365, 1000465] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2579 | 184.2 | 24 | 258 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |
| stock-noprobe | 10 | 999873 [999762, 999924] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2424 | 157.4 | 24 | 242 | 0/0/10 | 0 | 1.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 1000417 [1000198, 1000513] | 1.00x | 1.00x [1.00, 1.00] | - | - | 2588 | 186.8 | 24 | 259 | 0/0/10 | 200 | 0.999 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1000448 | 999873 | 1.00x [1.00, 1.00] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1000448 | 0 | 0.999* | 0 | 200 | 829 | 0 |
| parta-off | A | pub | 1000470 | 0 | 0.999 | 219935 | 200 | 830 | 0 |
| parta-nocache | A | pub | 1000451 | 0 | 0.000 | 219610 | 200 | 0 | 0 |
| lockfree | A | pub | 1000420 | 0 | 1.000 | 623821 | 200 | 828 | 0 |
| admit | A | pub | 1000450 | 0 | 0.998 | 219770 | 200 | 830 | 0 |
| admit+lockfree | A | pub | 1000417 | 0 | 0.999 | 623589 | 200 | 828 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 1000413 | 0 | 0.999 | 621960 | 200 | 830 | 0 |
| stock-noprobe | A | pub | 999873 | 0 | 0.000* | 0 | 0 | 512 | 0 |
| policy | A | pub | 1000417 | 0 | 0.999 | 219826 | 200 | 824 | 0 |

Matched offered load (in msgs/s): achieved / offered, and server CPU per operation and per message in:

| config | offered | achieved | achieved / offered (min over reps) | CPU ns/op | CPU ns/in msg | server CPU % |
| --- | --- | --- | --- | --- | --- | --- |
| stock | 1000000 | 1000448 | 1.000 | 2587 | 2587 | 259 |
| parta-off | 1000000 | 1000470 | 1.000 | 2584 | 2584 | 259 |
| parta-nocache | 1000000 | 1000451 | 1.000 | 2672 | 2672 | 267 |
| lockfree | 1000000 | 1000420 | 1.000 | 2559 | 2559 | 256 |
| admit | 1000000 | 1000450 | 1.000 | 2588 | 2587 | 259 |
| admit+lockfree | 1000000 | 1000417 | 1.000 | 2579 | 2579 | 258 |
| admit+trie+selrb+lockfree+optstore | 1000000 | 1000413 | 1.000 | 2579 | 2579 | 258 |
| stock-noprobe | 1000000 | 999873 | 1.000 | 2424 | 2424 | 242 |
| policy | 1000000 | 1000417 | 1.000 | 2588 | 2588 | 259 |

### acct-rr-alone

traffic=reqrep conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | req/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 159331 [158757, 160276] | 1.00x | 1.05x [1.04, 1.06] | 769 | 1805 | 16335 | 773.4 | 24 | 261 | 0/0/10 | 200 | 0.151* | 0 (errors 0) |
| parta-off | 10 | 151846 [150637, 152368] | 0.95x | 1.00x | 810 | 1844 | 16878 | 781.1 | 24 | 256 | 0/0/10 | 200 | 0.154 | 0 (errors 0) |
| parta-off-noprobe | 10 | 293653 [292011, 294641] | 1.84x | 1.93x [1.92, 1.94] | 407 | 1047 | 10623 | 579.4 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| parta-nocache | 10 | 305238 [303386, 306084] | 1.92x | 2.01x [2.00, 2.02] | 382 | 1073 | 10275 | 736.4 | 24 | 313 | 0/0/10 | 200 | 0.000 | 0 (errors 0) |
| parta-nocache-noprobe | 10 | 326828 [325149, 330159] | 2.05x | 2.15x [2.14, 2.17] | 364 | 973 | 9483 | 597.0 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| lockfree | 10 | 154543 [153887, 155371] | 0.97x | 1.02x [1.01, 1.02] | 796 | 1792 | 16216 | 692.4 | 25 | 251 | 0/0/10 | 200 | 0.241 | 0 (errors 0) |
| lockfree-noprobe | 10 | 271487 [270995, 272352] | 1.70x | 1.79x [1.78, 1.80] | 437 | 1130 | 11280 | 651.5 | 26 | 306 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit | 10 | 299869 [297779, 300139] | 1.88x | 1.97x [1.96, 1.98] | 386 | 1105 | 10383 | 691.4 | 25 | 311 | 0/0/10 | 200 | 0.326 | 0 (errors 0) |
| admit-noprobe | 10 | 323705 [321332, 325284] | 2.03x | 2.13x [2.12, 2.14] | 367 | 986 | 9631 | 595.3 | 25 | 311 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+lockfree | 10 | 312990 [311571, 314207] | 1.96x | 2.06x [2.05, 2.07] | 373 | 1049 | 9806 | 568.3 | 25 | 307 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+lockfree-noprobe | 10 | 321964 [319254, 323823] | 2.02x | 2.12x [2.11, 2.14] | 369 | 989 | 9676 | 596.3 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 310779 [308799, 311810] | 1.95x | 2.05x [2.03, 2.06] | 373 | 1075 | 9878 | 573.6 | 25 | 307 | 0/0/10 | 200 | 0.481 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore-noprobe | 10 | 321715 [319521, 324054] | 2.02x | 2.12x [2.11, 2.13] | 369 | 991 | 9670 | 599.7 | 25 | 312 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |
| stock-noprobe | 10 | 296879 [296071, 299049] | 1.86x | 1.96x [1.95, 1.97] | 402 | 1046 | 10520 | 580.7 | 25 | 312 | 0/0/10 | 0 | 0.000* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 151016 [150469, 151768] | 0.95x | 0.99x [0.99, 1.00] | 815 | 1866 | 16974 | 782.6 | 25 | 256 | 0/0/10 | 200 | 0.154 | 0 (errors 0) |
| policy-noprobe | 10 | 327112 [325055, 328536] | 2.05x | 2.15x [2.14, 2.17] | 363 | 978 | 9477 | 597.0 | 25 | 310 | 0/0/10 | 0 | 0.000 | probe off: 0 undelivered (errors 0) |

Probe-off controls (req/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 159331 | 296879 | 1.86x [1.85, 1.87] |
| parta-off | 151846 | 293653 | 1.93x [1.92, 1.94] |
| parta-nocache | 305238 | 326828 | 1.07x [1.07, 1.08] |
| lockfree | 154543 | 271487 | 1.76x [1.75, 1.76] |
| admit | 299869 | 323705 | 1.08x [1.07, 1.09] |
| admit+lockfree | 312990 | 321964 | 1.03x [1.02, 1.04] |
| admit+trie+selrb+lockfree+optstore | 310779 | 321715 | 1.04x [1.03, 1.04] |
| policy | 151016 | 327112 | 2.17x [2.16, 2.17] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | reqrep | 159305 | 1805 | 0.151* | 0 | 200 | 805 | 0 |
| parta-off | A | reqrep | 151808 | 1844 | 0.154 | 260971 | 200 | 553 | 0 |
| parta-off-noprobe | A | reqrep | 293600 | 1047 | 0.000 | 293602 | 0 | 652 | 0 |
| parta-nocache | A | reqrep | 305184 | 1073 | 0.000 | 469363 | 200 | 0 | 0 |
| parta-nocache-noprobe | A | reqrep | 326748 | 973 | 0.000 | 326751 | 0 | 0 | 0 |
| lockfree | A | reqrep | 154510 | 1792 | 0.241 | 309610 | 200 | 607 | 0 |
| lockfree-noprobe | A | reqrep | 271431 | 1130 | 0.000 | 271430 | 0 | 650 | 0 |
| admit | A | reqrep | 299812 | 1105 | 0.325 | 461921 | 200 | 882 | 0 |
| admit-noprobe | A | reqrep | 323636 | 986 | 0.000 | 323633 | 0 | 528 | 0 |
| admit+lockfree | A | reqrep | 312938 | 1049 | 0.481 | 626484 | 200 | 804 | 0 |
| admit+lockfree-noprobe | A | reqrep | 321933 | 989 | 0.000 | 321933 | 0 | 705 | 0 |
| admit+trie+selrb+lockfree+optstore | A | reqrep | 310749 | 1075 | 0.481 | 622103 | 200 | 895 | 0 |
| admit+trie+selrb+lockfree+optstore-noprobe | A | reqrep | 321688 | 991 | 0.000 | 321688 | 0 | 528 | 0 |
| stock-noprobe | A | reqrep | 296831 | 1046 | 0.000* | 0 | 0 | 763 | 0 |
| policy | A | reqrep | 150994 | 1866 | 0.154 | 259827 | 200 | 570 | 0 |
| policy-noprobe | A | reqrep | 327042 | 978 | 0.000 | 327036 | 0 | 0 | 0 |

### acct-onetime90-alone

traffic=pub conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0.9 phase=0s procs=4 dur=5s

| config | n | in msgs/s [95% CI] | vs stock | vs parta-off [95% CI] | p50 us | p99 us | CPU ns/op | alloc B/op | RSS MiB | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 10 | 1386292 [1379411, 1404319] | 1.00x | 1.04x [1.04, 1.05] | - | - | 877 | 63.7 | 24 | 122 | 0/0/10 | 200 | 0.012* | 0 (errors 0) |
| parta-off | 10 | 1330947 [1323514, 1339329] | 0.96x | 1.00x | - | - | 909 | 63.7 | 25 | 121 | 0/0/10 | 200 | 0.012 | 0 (errors 0) |
| parta-nocache | 10 | 3100739 [2950683, 3690299] | 2.24x | 2.33x [2.22, 2.56] | - | - | 1262 | 64.0 | 24 | 390 | 10/0/0 | 75 | 0.000 | 0 (errors 0) |
| lockfree | 10 | 991893 [984581, 1023363] | 0.72x | 0.75x [0.74, 0.76] | - | - | 1225 | 135.4 | 24 | 122 | 0/0/10 | 200 | 0.012 | 0 (errors 0) |
| admit | 10 | 1892196 [1862637, 1967917] | 1.36x | 1.42x [1.40, 1.45] | - | - | 1014 | 61.1 | 25 | 192 | 0/0/10 | 200 | 0.065 | 0 (errors 0) |
| admit+lockfree | 10 | 1817619 [1807215, 1831968] | 1.31x | 1.37x [1.36, 1.37] | - | - | 1029 | 59.5 | 23 | 187 | 0/0/10 | 200 | 0.065 | 0 (errors 0) |
| admit+trie+selrb+lockfree+optstore | 10 | 1827287 [1818343, 1832644] | 1.32x | 1.37x [1.36, 1.38] | - | - | 929 | 64.5 | 23 | 170 | 0/0/10 | 200 | 0.065 | 0 (errors 0) |
| stock-noprobe | 10 | 1408515 [1399348, 1415452] | 1.02x | 1.06x [1.05, 1.06] | - | - | 854 | 63.5 | 24 | 120 | 0/0/10 | 0 | 0.012* | probe off: 0 undelivered (errors 0) |
| policy | 10 | 2984456 [2927941, 3582884] | 2.15x | 2.24x [2.20, 2.50] | - | - | 1311 | 64.1 | 23 | 390 | 10/0/0 | 75 | 0.000 | 0 (errors 0) |

Probe-off controls (in msgs/s):

| config | with probe | without probe | without / with [95% CI] |
| --- | --- | --- | --- |
| stock | 1386292 | 1408515 | 1.02x [1.01, 1.02] |

Per account (A: main workload, churn and probe; B: -acctb). Throughput is requests/s for reqrep and mixed, messages in/s for pub:

| config | account | traffic | throughput | p99 us | hit rate | lookups/s | sub changes/s | cache entries | undelivered |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | A | pub | 1386292 | 0 | 0.012* | 0 | 200 | 699 | 0 |
| parta-off | A | pub | 1330947 | 0 | 0.012 | 1330888 | 200 | 698 | 0 |
| parta-nocache | A | pub | 3100739 | 0 | 0.000 | 3101422 | 74 | 0 | 0 |
| lockfree | A | pub | 991893 | 0 | 0.012 | 992040 | 200 | 546 | 0 |
| admit | A | pub | 1892196 | 0 | 0.065 | 1892509 | 200 | 594 | 0 |
| admit+lockfree | A | pub | 1817619 | 0 | 0.065 | 1817268 | 200 | 772 | 0 |
| admit+trie+selrb+lockfree+optstore | A | pub | 1827287 | 0 | 0.065 | 1827083 | 200 | 726 | 0 |
| stock-noprobe | A | pub | 1408515 | 0 | 0.012* | 0 | 0 | 358 | 0 |
| policy | A | pub | 2984456 | 0 | 0.000 | 2987656 | 74 | 0 | 0 |
