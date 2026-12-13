## Saturation (uncapped publishers, 15 s unique then 15 s reuse)

| arm | round | unique half in msgs/s | reuse half in msgs/s | undelivered | server CPU % | harness CPU % | bound |
|---|---|---|---|---|---|---|---|
| STOCK | 1 | 921,139 | 2,438,994 | 0 | 276 | 141 | neither |
| STOCK | 2 | 916,779 | 2,212,601 | 0 | 274 | 138 | neither |
| LIVE | 1 | 2,045,221 | 2,572,363 | 0 | 306 | 142 | neither |
| LIVE | 2 | 1,749,118 | 2,291,125 | 0 | 311 | 142 | neither |
| SAME-ON | 1 | 1,585,460 | 2,535,174 | 0 | 304 | 138 | neither |
| SAME-ON | 2 | 1,600,900 | 2,484,965 | 0 | 307 | 140 | neither |
| FULL | 1 | 1,643,368 | 2,423,364 | 0 | 306 | 139 | neither |
| FULL | 2 | 1,586,533 | 2,340,641 | 0 | 303 | 137 | neither |

Slowest arm/half: STOCK at a median 918,959 msgs/s. 70% of it: RATE=80000 per connection, 640,000 msgs/s total.

## PLAIN-DIAG pilot (shared matcher reach)

- pool 896, offered 640,000 msgs/s, invalid: no
  - unique half: 1.000 lookups/msg, hit 0.00%, 0.000 hits/msg, 639,995 stores/s, 639,996 evictions/s, 0 candidates/s, 640,813 write locks/s, wait 70,649.8 ms, held 6,462.9 ms, entries 312
  - reuse half: 0.709 lookups/msg, hit 99.98%, 0.709 hits/msg, 82 stores/s, 69 evictions/s, 0 candidates/s, 82 write locks/s, wait 21.6 ms, held 0.8 ms, entries 915
  - reuse half after 5 s warm-up: hit rate median 100.00% (per-second samples)

## W3 per run (server CPU ns per delivered message)

| block | pos | arm | seed | offered/s | achieved/s | whole | unique half | reuse half | server CPU % | harness CPU % | policy switches (s after window start) | invalid |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 0 | LIVE | 1001 | 640,000 | 639,999 | 2038.8 | 2350.2 | 1727.4 | 130 | 87 | -0.0 OnScan->Off; 7.0 Off->OnScan; 13.0 OnScan->Off; 18.9 Off->OnScan; 24.9 OnScan->Off; 30.9 Off->OnScan; 36.9 OnScan->Off; 43.9 Off->OnScan | valid |
| 1 | 1 | SAME-ON | 1001 | 640,000 | 639,999 | 2110.2 | 2551.5 | 1668.8 | 135 | 89 |  | valid |
| 1 | 2 | FULL | 1001 | 640,000 | 639,999 | 2109.5 | 2539.0 | 1679.9 | 135 | 89 |  | valid |
| 1 | 3 | STOCK | 1001 | 640,000 | 639,999 | 2551.3 | 3444.1 | 1658.3 | 163 | 111 |  | valid |
| 2 | 0 | SAME-ON | 1002 | 640,000 | 640,000 | 2048.7 | 2461.3 | 1636.1 | 131 | 87 |  | valid |
| 2 | 1 | FULL | 1002 | 640,000 | 639,999 | 2050.3 | 2457.4 | 1643.1 | 131 | 86 |  | valid |
| 2 | 2 | STOCK | 1002 | 640,000 | 640,000 | 2489.3 | 3324.4 | 1654.2 | 159 | 109 |  | valid |
| 2 | 3 | LIVE | 1002 | 640,000 | 639,999 | 1925.1 | 2220.7 | 1629.5 | 123 | 82 | -0.1 OnScan->Off; 5.9 Off->OnScan; 11.9 OnScan->Off; 18.9 Off->OnScan; 24.9 OnScan->Off; 30.9 Off->OnScan; 35.9 OnScan->Off; 41.9 Off->OnScan | valid |
| 3 | 0 | FULL | 1003 | 640,000 | 639,999 | 2007.4 | 2357.8 | 1656.9 | 128 | 84 |  | valid |
| 3 | 1 | STOCK | 1003 | 640,000 | 639,999 | 2448.7 | 3276.4 | 1620.8 | 157 | 107 |  | valid |
| 3 | 2 | LIVE | 1003 | 640,000 | 640,000 | 1896.6 | 2159.6 | 1633.7 | 121 | 81 | -0.1 OnScan->Off; 6.9 Off->OnScan; 11.9 OnScan->Off; 17.9 Off->OnScan; 23.9 OnScan->Off; 29.9 Off->OnScan; 35.9 OnScan->Off; 41.9 Off->OnScan; 46.9 OnScan->Off; 52.9 Off->OnScan | valid |
| 3 | 3 | SAME-ON | 1003 | 640,000 | 639,999 | 1979.1 | 2338.4 | 1619.8 | 127 | 83 |  | valid |

## W3 paired savings vs STOCK (100 × (1 − treatment/stock), per block)

| treatment | interval | per-block savings % | median % | range % | wins | mean, 95% t-interval % | median CPU ns/msg stock → treatment |
|---|---|---|---|---|---|---|---|
| LIVE | whole run | +20.1, +22.7, +22.5 | +22.5 | +20.1 to +22.7 | 3/3 | +21.8 (+18.2 to +25.4) | 2489.3 → 1925.1 |
| LIVE | unique half | +31.8, +33.2, +34.1 | +33.2 | +31.8 to +34.1 | 3/3 | +33.0 (+30.1 to +35.9) | 3324.4 → 2220.7 |
| LIVE | reuse half | -4.2, +1.5, -0.8 | -0.8 | -4.2 to +1.5 | 1/3 | -1.2 (-8.2 to +5.9) | 1654.2 → 1633.7 |
| SAME-ON | whole run | +17.3, +17.7, +19.2 | +17.7 | +17.3 to +19.2 | 3/3 | +18.1 (+15.6 to +20.5) | 2489.3 → 2048.7 |
| SAME-ON | unique half | +25.9, +26.0, +28.6 | +26.0 | +25.9 to +28.6 | 3/3 | +26.8 (+23.0 to +30.7) | 3324.4 → 2461.3 |
| SAME-ON | reuse half | -0.6, +1.1, +0.1 | +0.1 | -0.6 to +1.1 | 2/3 | +0.2 (-2.0 to +2.3) | 1654.2 → 1636.1 |
| FULL | whole run | +17.3, +17.6, +18.0 | +17.6 | +17.3 to +18.0 | 3/3 | +17.7 (+16.8 to +18.5) | 2489.3 → 2050.3 |
| FULL | unique half | +26.3, +26.1, +28.0 | +26.3 | +26.1 to +28.0 | 3/3 | +26.8 (+24.1 to +29.5) | 3324.4 → 2457.4 |
| FULL | reuse half | -1.3, +0.7, -2.2 | -1.3 | -2.2 to +0.7 | 1/3 | -1.0 (-4.6 to +2.7) | 1654.2 → 1656.9 |

LIVE vs SAME-ON (incremental effect of switching; not a stock comparison):

- whole run: per block +3.4, +6.0, +4.2%, median +4.2%
- unique half: per block +7.9, +9.8, +7.6%, median +7.9%
- reuse half: per block -3.5, +0.4, -0.9%, median -0.9%

## Shared matcher diagnostics per half (median over valid blocks)

- LIVE unique: 1.000 lookups/msg, hit 0.00%, 0.000 hits/msg, 5,113 stores/s, 5,062 evictions/s, 0 candidates/s, 5,120 write locks/s, wait 497.7 ms, held 71.3 ms, entries 261
- LIVE reuse: 0.708 lookups/msg, hit 86.64%, 0.614 hits/msg, 55 stores/s, 34 evictions/s, 0 candidates/s, 56 write locks/s, wait 8.4 ms, held 0.4 ms, entries 900
- SAME-ON unique: 1.000 lookups/msg, hit 0.00%, 0.000 hits/msg, 11,503 stores/s, 11,492 evictions/s, 0 candidates/s, 11,518 write locks/s, wait 1,125.1 ms, held 200.8 ms, entries 1016
- SAME-ON reuse: 0.709 lookups/msg, hit 99.98%, 0.709 hits/msg, 32 stores/s, 34 evictions/s, 0 candidates/s, 32 write locks/s, wait 2.6 ms, held 0.2 ms, entries 933
- FULL unique: 1.000 lookups/msg, hit 0.00%, 0.000 hits/msg, 11,486 stores/s, 11,492 evictions/s, 0 candidates/s, 11,501 write locks/s, wait 1,257.6 ms, held 337.8 ms, entries 387
- FULL reuse: 0.709 lookups/msg, hit 99.98%, 0.708 hits/msg, 35 stores/s, 34 evictions/s, 0 candidates/s, 35 write locks/s, wait 9.3 ms, held 1.2 ms, entries 900
- STOCK: N/A (upstream has no equivalent counters; not patched)

## Correctness replay (probe on, 100 iterations/s, both halves)

| arm | probe iterations | missed | stale | probe errors | undelivered | policy switches |
|---|---|---|---|---|---|---|
| LIVE | 9200 | 0 | 0 | 0 | 0 | -0.0 OnScan->Off; 7.0 Off->OnScan; 13.0 OnScan->Off; 20.0 Off->OnScan; 25.9 OnScan->Off; 32.9 Off->OnScan; 38.9 OnScan->Off; 44.9 Off->OnScan |
| STOCK | 9200 | 0 | 0 | 0 | 0 | none |
| SAME-ON | 9200 | 0 | 0 | 0 | 0 | none |
| FULL | 9200 | 0 | 0 | 0 | 0 | none |
