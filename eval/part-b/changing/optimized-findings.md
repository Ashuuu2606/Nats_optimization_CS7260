# Optimized OnScan follow-up

One fresh four-arm Mac block compared Off, optimized OnScan, manual and adaptive on 45 s unique → 45 s reusable. Each arm delivered about 399,998 application publishes/s, with zero loss. The common server was the same Go 1.26.9 build at `8135d59a` (Part A `df904481`) and the harness was `be931f05`. See [provenance](provenance.json) for the reused binary digests.

| Arm | Whole-run CPU ns/delivered publish | Unique half | Reuse half |
|---|---:|---:|---:|
| Fixed Off | 1,760.78 | 1,877.04 | 1,644.53 |
| Fixed optimized OnScan | 1,761.81 | 2,049.79 | 1,473.83 |
| Manual | 1,705.02 | 1,876.40 | 1,533.64 |
| Adaptive | 1,738.62 | 1,929.19 | 1,548.04 |

Adaptive used 22.17 ns/publish (1.26%) less CPU than Off and 23.19 ns/publish (1.32%) less than optimized OnScan. Manual saved 55.76 ns/publish (3.17%) versus Off and 56.78 (3.22%) versus optimized OnScan. These are single-block observations.

The optimized settings were admission, lock-free reads and optimistic store. Fixed Off stayed at Off/version 0, optimized OnScan stayed at OnScan/version 0, and manual switched Off/version 1 to OnScan/version 2. Adaptive started in OnScan/version 0 and ended in OnScan/version 8. It spent about 17 s in three failed probes before retaining OnScan near the boundary. The timed correctness probe was disabled.

[Reproduction](README.md) · [Exact commands](optimized-commands.txt) · [Raw traces](optimized-runs.jsonl.gz)
