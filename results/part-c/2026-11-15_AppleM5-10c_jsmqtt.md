# Part C: jsmqtt

- Date: 2026-11-15 22:51 EST
- Machine: Apple M5, 10 cores (4 performance + 6 efficiency), 32 GiB, macOS 26.6
- Binaries: stock 865fba20, parta 6160dfe3, go1.26.9
- Command: `REPS=3 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s eval/matrix.sh jsmqtt` (harness commit 6160dfe3)
- Server GOMAXPROCS=4 unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned (macOS has no CPU affinity).
- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 3 cores / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s).
- Violations = stale-result probe failures + undelivered messages; must be 0.

### js-ack

traffic=js conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 87461 | 1.00x | 348 | 878 | 175208 | 275 | 0/0/3 | 200 | 0.382 | 0 (errors 0) |
| parta-off | 3 | 85672 | 0.98x | 355 | 891 | 171641 | 274 | 0/0/3 | 200 | 0.420 | 0 (errors 0) |
| nocache | 3 | 104777 | 1.20x | 292 | 776 | 209839 | 263 | 0/0/3 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 84819 | 0.97x | 358 | 892 | 169927 | 270 | 0/0/3 | 200 | 0.778 | 0 (errors 0) |
| admit | 3 | 95675 | 1.09x | 301 | 1010 | 191653 | 249 | 0/0/3 | 200 | 1.059 | 0 (errors 0) |
| trie+selrb | 3 | 79521 | 0.91x | 381 | 934 | 159337 | 271 | 0/0/3 | 200 | 0.395 | 0 (errors 0) |

### js-ack-wchurn1k

traffic=js conns=4 subs=0 wchurn=1000 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 87603 | 1.00x | 338 | 952 | 175503 | 267 | 0/0/3 | 2199 | 0.810 | 0 (errors 0) |
| parta-off | 3 | 82505 | 0.94x | 356 | 979 | 165303 | 266 | 0/0/3 | 2199 | 0.805 | 0 (errors 0) |
| nocache | 3 | 103620 | 1.18x | 288 | 848 | 207531 | 270 | 0/0/3 | 2200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 86083 | 0.98x | 346 | 924 | 172467 | 267 | 0/0/3 | 2200 | 0.890 | 0 (errors 0) |
| admit | 3 | 102673 | 1.17x | 288 | 864 | 205636 | 266 | 0/0/3 | 2200 | 1.079 | 0 (errors 0) |
| trie+selrb | 3 | 76641 | 0.87x | 388 | 1018 | 153583 | 270 | 0/0/3 | 2200 | 0.817 | 0 (errors 0) |

### js-ack-file

traffic=js conns=4 subs=0 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 57834 | 1.00x | 491 | 1749 | 106527 | 216 | 0/0/3 | 200 | 0.589 | 0 (errors 0) |
| parta-off | 3 | 54386 | 0.94x | 503 | 1946 | 97953 | 206 | 0/0/3 | 200 | 0.642 | 0 (errors 0) |
| nocache | 3 | 58478 | 1.01x | 456 | 1952 | 103486 | 193 | 0/0/3 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 56346 | 0.97x | 504 | 1750 | 104156 | 214 | 0/0/3 | 200 | 1.093 | 0 (errors 0) |
| admit | 3 | 58339 | 1.01x | 451 | 1949 | 104900 | 196 | 0/0/3 | 200 | 1.409 | 0 (errors 0) |
| trie+selrb | 3 | 57891 | 1.00x | 507 | 1671 | 112528 | 231 | 0/0/3 | 200 | 0.516 | 0 (errors 0) |

### mqtt-qos0

traffic=mqtt conns=8 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2251724 | 1.00x | - | - | 2250615 | 234 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |
| parta-off | 3 | 2185933 | 0.97x | - | - | 2189969 | 231 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |
| nocache | 3 | 2273798 | 1.01x | - | - | 2264987 | 246 | 0/3/0 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2193235 | 0.97x | - | - | 2198743 | 217 | 0/3/0 | 200 | 1.000 | 0 (errors 0) |
| admit | 3 | 2248168 | 1.00x | - | - | 2240924 | 235 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |
| trie+selrb | 3 | 2328091 | 1.03x | - | - | 2323612 | 232 | 0/3/0 | 200 | 0.999 | 0 (errors 0) |

### mqtt-qos1

traffic=mqtt conns=32 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=0 onetime=0 phase=0s procs=4 dur=5s

| config | n | acked pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 77355 | 1.00x | 400 | 848 | 77656 | 297 | 0/0/3 | 200 | 0.174 | 0 (errors 0) |
| parta-off | 3 | 76421 | 0.99x | 405 | 864 | 76717 | 292 | 0/0/3 | 200 | 0.174 | 0 (errors 0) |
| nocache | 3 | 83144 | 1.07x | 373 | 809 | 83438 | 291 | 0/0/3 | 200 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 76022 | 0.98x | 408 | 844 | 76318 | 296 | 0/0/3 | 200 | 0.253 | 0 (errors 0) |
| admit | 3 | 80409 | 1.04x | 385 | 865 | 80710 | 291 | 0/0/3 | 200 | 0.406 | 0 (errors 0) |
| trie+selrb | 3 | 73168 | 0.95x | 421 | 937 | 73464 | 294 | 0/0/3 | 200 | 0.174 | 0 (errors 0) |

### mqtt-qos0-sess200

traffic=mqtt conns=8 subs=4 wchurn=0 lchurn=0 cchurn=0 mqttchurn=200 onetime=0 phase=0s procs=4 dur=5s

| config | n | pubs/s | vs stock | p50 us | p99 us | out msgs/s | server CPU % | bound (server/client/neither) | sub changes/s | hit rate | violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stock | 3 | 2266671 | 1.00x | - | - | 2268298 | 244 | 0/3/0 | 1003 | 0.941 | 0 (errors 0) |
| parta-off | 3 | 2218515 | 0.98x | - | - | 2213195 | 253 | 0/3/0 | 999 | 0.944 | 0 (errors 0) |
| nocache | 3 | 2270357 | 1.00x | - | - | 2270031 | 285 | 0/3/0 | 999 | 0.000 | 0 (errors 0) |
| lockfree | 3 | 2144264 | 0.95x | - | - | 2140341 | 232 | 0/3/0 | 999 | 0.976 | 0 (errors 0) |
| admit | 3 | 2059269 | 0.91x | - | - | 2047104 | 248 | 0/3/0 | 1003 | 0.941 | 0 (errors 0) |
| trie+selrb | 3 | 2184660 | 0.96x | - | - | 2188372 | 265 | 0/3/0 | 1001 | 0.996 | 0 (errors 0) |
