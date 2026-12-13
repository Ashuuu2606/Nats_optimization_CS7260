# Optimized adaptive cache: five-block Mac confirmation

On unique → reusable at matched delivered load, the unchanged adaptive controller used a median **4.36% less server CPU per delivered publish than fixed optimized OnScan**, winning **5/5**. It beat fixed Off in **3/5** blocks, with a median paired saving of **1.04%** and a range spanning wins and losses. Adaptive beat both simultaneously in **3/5**. These are incremental policy comparisons within one integrated build. The experiment has no upstream-stock arm.

All five fresh blocks were valid. The 20 arms delivered 719,999,178 application publishes in total, with zero loss or slow consumers. Achieved throughput ranged from 399,997.21 to 399,998.43 delivered publishes/s. Whole-run ingress equaled drained delivery and publisher counts in every arm. The measured sequence took 30.02 minutes end to end. The workload was one account, four publishers and one `svc.>` subscriber, with 45 s of new subjects followed by 45 s of independent uniform draws from the same 768-subject pool. There was no application subscription churn. The primary correctness probe stayed disabled as in the original optimized block.

The complete block is the unit of pairing. Each arm used a fresh server and received the same seed as its peers. A positive paired saving is fixed minus candidate CPU, in ns per delivered publish. The captured share divides the sums of the paired differences across blocks. A percentage against Off is unstable because manual won only three blocks. The manual arm actually switched at the boundary and paid warm-up and switch costs.

| Block | Off | Optimized OnScan | Manual | Adaptive | Delivered/s range | Status |
|---|---:|---:|---:|---:|---:|---|
| 1 | 1767.70 | 1812.65 | 1672.27 | 1725.86 | 399997.8 to 399998.4 | Matched, zero loss |
| 2 | 1765.57 | 1797.47 | 1724.23 | 1769.16 | 399998.0 to 399998.3 | Matched, zero loss |
| 3 | 1660.46 | 1722.66 | 1672.59 | 1635.18 | 399997.6 to 399998.1 | Matched, zero loss |
| 4 | 1666.85 | 1724.76 | 1681.64 | 1649.49 | 399997.2 to 399998.4 | Matched, zero loss |
| 5 | 1753.63 | 1804.02 | 1721.36 | 1769.62 | 399997.6 to 399998.4 | Matched, zero loss |

| Comparison | Median paired saving (ns/publish) | Median paired saving (%) | Range (ns/publish) | Range (%) | Wins |
|---|---:|---:|---|---|---:|
| adaptive vs off | +17.36 | +1.04% | -16.00 to 41.85 | -0.91 to 2.37 | 3/5 |
| manual vs off | +32.27 | +1.84% | -14.78 to 95.44 | -0.89 to 5.40 | 3/5 |
| adaptive vs scan | +75.27 | +4.36% | 28.30 to 87.48 | 1.57 to 5.08 | 5/5 |
| manual vs scan | +73.23 | +4.07% | 43.12 to 140.38 | 2.50 to 7.74 | 5/5 |

Adaptive beat both fixed arms in **3/5** valid blocks.

| Baseline | Sum of adaptive paired savings | Sum of manual paired savings | Share captured |
|---|---:|---:|---:|
| off | +64.90 | +142.14 | Manual advantage unclear (arithmetic ratio 45.7%) |
| scan | +312.24 | +389.47 | 80.2% |

| Block | Failed probes in unique half | Seconds in failed probes | Retained probe start relative to reuse (s) | Adaptive − manual unique (ns/publish) | Adaptive − manual reuse (ns/publish) |
|---|---:|---:|---|---:|---:|
| 1 | 3 | 17.00 | -2.0 to -1.0 | +57.56 | +49.63 |
| 2 | 3 | 17.00 | -1.0 to 0.0 | +83.19 | +6.67 |
| 3 | 3 | 16.00 | -1.0 to 0.0 | -37.24 | -37.58 |
| 4 | 3 | 17.00 | -1.0 to 0.0 | +12.45 | -76.74 |
| 5 | 3 | 18.00 | -1.0 to 0.0 | +92.64 | +3.89 |

Original screen (excluded above): off 1760.78, scan 1761.81, manual 1705.02, adaptive 1738.62


## Timing diagnosis

Each adaptive arm made three unsuccessful probes in the unique half, spending **16–18 seconds** there. The retained probe began in the **two seconds before reuse**, within the resolution of the per-second mode/version trace. The successful probe spans the boundary and the controller continues OnScan. The controller emits no separate acceptance timestamp, so the table gives entry into the probe that was retained. The phase medians of adaptive minus manual were **+57.56 ns/publish for unique** and **+3.89 ns/publish for reuse**. Pair directions vary, so the repeated failed probes establish an opportunity to test backoff, while the measured difference between arms also includes run-to-run CPU variation.

One next experiment is a paired comparison of the existing controller with a single capped failed-probe backoff at predeclared boundary offsets. Measure both avoided CPU in the unique half and any delayed recovery once reuse returns. The 45-second boundary happened to land near the retained probe in these runs.

## Provenance and reproducing

The existing Go 1.26.9 binaries matched the screening digests. The server revision was `8135d59a56fe05ace0492afe50c2044d07b02355`, which includes Part A `df9044811529b4f5987ca37062bb095d5d2cfe44`. Part C harness revision was `be931f0533e60b220f1bd0617b8c3e1e272c9137`. The local benchmark-only hook and phase driver are `server.go.txt` and `harness.go.txt`, with the Darwin CPU reader from `../observation/cpu.go.txt`. The runner's build stage installs them in disposable exports. Mode and version were verified from matcher snapshots. The cache settings were admission, lock-free reads and optimistic store. Dense and Trie stayed unset. The live controller was unchanged.

[Portable commands](README.md) · [Exact commands](optimized-confirmation-commands.txt) · [Provenance and digests](optimized-confirmation-provenance.json) · [Per-run CSV](optimized-confirmation-runs.csv) · [Traces](optimized-confirmation-traces.jsonl.gz)

Regenerate the tables from the packaged data:

```sh
python3 eval/part-b/changing/optimized_confirmation.py \
  eval/part-b/changing/optimized-confirmation-traces.jsonl.gz \
  --screen eval/part-b/changing/optimized-runs.jsonl.gz
```
