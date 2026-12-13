# Part C: Phase 1 PACE results, 2026-11-23

This review covers the original **Phase 1** evaluation. The updated **Phase 2**
follow-up results from November 27 are indexed in
[the Phase 2 archive](../results/pace-2026-11-27-followup/README.md).

All nine matrix plans completed with **7,240/7,240 expected trials**. The successful Part B rerun has **57/57 trials**, and `BenchmarkCacheServerChurn` has **180/180 timed results**. All reported stale/missed-delivery, probe-error, undelivered-message, request-error, client-churn-error and slow-consumer counters are zero. This is evidence for the tested workloads, not a proof for all possible executions.

LOCKFREE improves publishing without subscribers by **2.58x [2.53, 2.69]** over Part A with switches off. Admission plus LOCKFREE gives **3.41x [3.39, 3.43]** at 10% one-time subjects. The policy leaves much of these gains unused. Two measurement limits qualify other conclusions: the probe changes quiet request/reply substantially, and high churn targets plateau below their requested rates.

## Run record and validation

| Job | Work | Recorded wall time | Reviewed output |
| --- | --- | --- | --- |
| 7250429 | Separate-process server churn benchmark | 00:05:36 | 18 configurations x 10 repetitions; PASS |
| 7250477 | headline, partA, lockfree, onetime, cores, phase, jsmqtt | 08:50:25 | All 2,990 expected trials |
| 7250478 | churn, full | 10:09:46 | All 4,250 expected trials |
| 7250619 | Krteyu's Part B attribution runner | 00:41:32 | All 57 expected trials |

The first Part B attempt, 7250480, failed before measuring because `../nats-part-b` was absent. It is excluded; 7250619 is its successful replacement. Logs are preserved in [the run archive](../results/pace-2026-11-23/logs/).

The [audit output](../results/pace-2026-11-23/validation.txt) checks exact workload/configuration/repetition identities, error counters, CPU models and masks, and companion files. Matrix runs completed **4,526,813 probe iterations**; Part B completed **22,950**, for **4,549,763 total**, including warm-up. Probe-off controls are excluded from that probe coverage. All 45 matrix calibration records contain finite, nonnegative costs for Off, OnScan, OnDense and OnTrie. Logs show no individual measurement or profiling-command failures. The full results commit `f448146a` adds 2,172 raw pprof files omitted from the earlier attachment; all pass gzip integrity checks. Their causal interpretation has not been reviewed. The [recorded-run index](../results/pace-2026-11-23/README.md) provides checksums and pinned reproduction commands.

Reproduce the audit from the repository root:

```sh
python3 eval/pace/check_results.py \
  --matrix results/part-c/2026-11-23_*.jsonl \
  --part-b results/part-b-pace/2026-11-23-7250619 \
  --bench results/part-a/server_churn_pace-7250429_raw.txt
```

## Hardware, code and methods

The matrix and benchmark ran on `atl1-1-02-010-1-2`; Part B ran on `atl1-1-03-007-19-2`. Both nodes report **Intel Xeon Gold 6226 @ 2.70 GHz**, two sockets with 12 physical cores each, one hardware thread per core, 187 GiB RAM, RHEL 9.8 and Go 1.26.9. Matrix records confirm `SLURM_JOB_EXCLUSIVE=NODE` and `SLURM_JOB_OVERSUBSCRIBE=NO`.

The server pool is CPUs `0-7`, on NUMA node 0; the harness uses `12-19`, on NUMA node 1. The matrix normally uses four server cores (`0-3`); headline and Part A replication use eight, and the core sweep uses 1, 2, 4 and 8. Actual masks agree with requests in every matrix trial and benchmark affinity record. Part B's wrapper enforces the same separation, but its older harness records intended pools rather than actual masks per trial.

| Component | Recorded source |
| --- | --- |
| Matrix stock | `865fba20`; only README content differs from upstream `64dda80`, with production source unchanged |
| Matrix Part A and harness; benchmark | `6ef0cf05` |
| Matrix policy | `54bdba47` merged with Part A `fd39439c` |
| Part B runner | stock `64dda80`, Part A `2fa41fbd`, integrated policy `54bdba47`, harness `9b874273` plus the runner's phase patch |

Part B's integrated binary and the matrix policy binary are different source combinations; their measurements are kept separate. Full Part B hashes and commands are in [provenance](../results/part-b-pace/2026-11-23-7250619/provenance.json) and [commands.sh](../results/part-b-pace/2026-11-23-7250619/commands.sh).

Matrix settings were `REPS=10 DUR=5s WARMUP=2s PROCS=4 BURNIN=60s`, with 40 s phase windows and rotated configuration order. Each raw table records its command and workload arguments. Throughput means completed requests for request/reply, acknowledged publishes for JetStream and MQTT QoS 1, and server ingress for ordinary publishing and MQTT QoS 0. Ratios below use **`parta-off`**, the same Part A binary with switches off; stock is shown separately in the raw tables. Brackets quote those tables' 95% bootstrap intervals for ratios of medians. These are per-comparison intervals, without a multiple-comparison adjustment.

## Measurement limits

### The probe changes quiet traffic

In the [full plan][full], stock request/reply reaches **153,064 req/s with the probe** and **283,797 without it**, a 1.85x difference. Median p99 falls from 1,833 to 1,073 us. The roughly 2x improvements against the probed baseline therefore do not establish a 2x improvement for an account without subscription churn.

The probe subscribes and unsubscribes in the workload account despite using a separate subject namespace. Subscription changes increment the account's sublist generation; `processInboundClientMsg` resets its private result cache when that generation changes. This source behavior provides a plausible explanation for the effect; profiles would be needed to quantify its contribution. All probed configurations face the same probe, so their ratios describe that instrumented workload.

With genuine **1,000 wildcard subscribe/unsubscribe pairs/s**, stock's probe-off control is only **1.008x** its probed run. The large gains there hold with an existing source of subscription churn. Quiet-traffic claims need paired probe-off mechanism runs. JetStream and MQTT controls also show probe effects, roughly 10-17% in the full plan.

![Probe controls](../results/pace-2026-11-23/probe_effect.png)

### Requested churn differs from achieved churn

The [churn plan][churn] reaches its 1k/s targets, but the 10k and 20k labels often produce almost the same actual rate. Stock medians illustrate the plateau:

| Workload | Requested pairs/s | Issued pairs/s | Server-applied inserts + removes/s |
| --- | ---: | ---: | ---: |
| Request/reply, wildcard | 10,000 | 7,862 | 15,923 |
| Request/reply, wildcard | 20,000 | 7,773 | 15,744 |
| Publish, 8 subscribers, matching wildcard | 10,000 | 4,322 | 8,844 |
| Publish, 8 subscribers, matching wildcard | 20,000 | 4,324 | 8,847 |
| Publish, 8 subscribers, literal | 10,000 | 4,043 | 8,281 |
| Publish, 8 subscribers, literal | 20,000 | 3,988 | 8,171 |

One pair is a subscribe and an unsubscribe; the server counter counts both, plus probe traffic. Actual rates also vary by configuration. These runs do not establish scaling to 20k pairs/s or isolate mechanisms at exactly equal high churn. [Derived rates](../results/pace-2026-11-23/churn_rates.csv) keep requested, issued and server-applied rates separate.

![Requested and issued churn](../results/pace-2026-11-23/churn_targets.png)

The `bound=neither` label means neither process consumed 90% of its entire CPU allowance. It does not rule out a serial client bottleneck, waiting, or server contention. These data do not justify treating every such throughput as maximum server capacity.

## LOCKFREE and the Part A benchmark

The [headline plan][headline], on eight server cores, measures **5.54M -> 14.28M messages/s**, **2.58x [2.53, 2.69]**, with server CPU cost **723 -> 286 ns/message**. With both probes disabled, LOCKFREE is 13.64M versus stock's 5.52M, or 2.47x. The gain holds without the probe; the laptop's earlier 41M absolute rate does not reproduce on this CPU and placement.

From the [full plan][full], on four server cores:

| Workload | LOCKFREE / parta-off [95% interval] | Interpretation |
| --- | --- | --- |
| Publish, no subscribers | 2.38 [2.29, 2.43] | Large gain |
| Request/reply, probe enabled | 1.02 [1.01, 1.02] | Small gain; not a quiet-account result |
| Request/reply + 1k wildcard pairs/s | 1.11 [1.10, 1.12] | Moderate gain at an achieved target |
| Old request style, one subscription per request | 1.23 [1.23, 1.24] | Clear gain under subscription changes |
| Publish, 8 subscribers, literal target 10k | 1.23 [1.22, 1.24] | Gain at approximately 3.8-3.9k issued pairs/s |

In the [core sweep][cores], LOCKFREE's no-subscriber ratio rises from 1.04x on one core to 1.44x on two, 2.41x on four and 2.55x on eight. Its principal benefit is parallel publishing rather than a universal improvement to matching.

The separate-process [benchmark][bench] and [Part A matrix][parta] agree on several broad trends, but not every cell. Benchmark `config=stock` means Part A with switches off, comparable to matrix `parta-off` as a source baseline.

| Subscribers | Target literal pairs/s | Benchmark LOCKFREE ratio | Matrix LOCKFREE ratio |
| --- | ---: | ---: | ---: |
| 0 | 0 | 2.10 | 2.51 |
| 0 | 1,000 | 2.22 | 2.74 |
| 1 | 0 | 1.00 | 1.01 |
| 1 | 10,000 | 1.31 | **0.90 [0.87, 0.91]** |
| 8 | 0 | 1.00 | 1.01 |
| 8 | 1,000 | 1.09 | 1.26 |
| 8 | 10,000 | 1.45 | 1.37 |

The one-subscriber, high-target cell disagrees beyond the matrix interval's uncertainty. The benchmark times a fixed two-million-message batch with flush-based completion; the matrix measures steady windows and includes the probe. The benchmark does not record actual applied churn. A matched follow-up is needed to explain this cell; the runs do not demonstrate complete replication of the benchmark table.

## Admission, bypass and indexing

The [one-time-subject sweep][onetime] uses four server cores and publishing without subscribers:

| One-time fraction | LOCKFREE | admit+LOCKFREE | nocache | policy |
| --- | ---: | ---: | ---: | ---: |
| 0% | 2.40x | 2.41x | 0.57x | 1.01x |
| 10% | 1.11x | **3.41x [3.39, 3.43]** | 1.49x | 1.00x |
| 30% | 0.83x | **2.32x [2.30, 2.33]** | 1.89x | 1.01x |
| 50% | 0.78x | 1.87x | **2.20x [2.08, 2.24]** | 1.01x |
| 70% | 0.76x | 1.59x | **2.39x** | 1.02x |
| 90% | 0.75x | 1.39x | 2.50x | 2.51x |

Admission plus LOCKFREE handles moderate subject turnover well; LOCKFREE alone loses from 30% in this sweep. Bypass wins by 50%, earlier than in the laptop run. This is a throughput crossover: at 50%, `nocache` consumes **1,174 CPU ns/message**, against **793** for parta-off and **738** for admit+LOCKFREE. Greater parallel utilization can raise throughput while using more CPU per message. Probe progress differs under saturation, so precise crossover estimates need matched probe-off runs.

![One-time sweep](../results/part-c/plots/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_onetime_pub0-onetime.png)

At 1k wildcard pairs/s, request/reply improves from **129,182** to **270,453 req/s** with `nocache` (2.09x [2.08, 2.10]) and **283,512** with all mechanisms (2.19x [2.19, 2.20]). The latter also reduces median p99 from **2,140 to 1,236 us**, CPU cost from **18,927 to 10,510 ns/request**, and allocation from **849.5 to 519.5 B/request**. This achieved-churn workload gives a stronger conclusion than the quiet-account comparison.

Indexing alone has no universal win. In full-plan request/reply at target 10k wildcard pairs/s (roughly 7.7k issued), dense gives **1.16x [1.14, 1.18]** and trie **1.13x [1.11, 1.16]**. Both lose at 1k, and neither beats bypass in those cells. All mechanisms give 1.74x at the high target, but actual churn differs, so that ratio does not isolate an index effect at a fixed rate.

In full-plan JetStream memory, admit+LOCKFREE gives **1.33x [1.33, 1.34]**; MQTT QoS 1 gives **1.17x [1.16, 1.18]**. MQTT QoS 0 gains are small (about 1.04x for admit+LOCKFREE); with 200 session changes/s, all mechanisms give **1.18x [1.16, 1.21]**. These are probe-enabled measurements; the protocol controls show probe-off comparisons matter here too. File-backed JetStream is in [jsmqtt][jsmqtt].

## Policy evaluation

At recorded commit `54bdba47`, the live controller chooses **Off or OnScan using hit-rate thresholds and hysteresis**. It does not use calibrated costs or select dense/trie online. It samples once per second, disables after two windows below 5% reuse, and periodically probes for recovery. This evaluates that controller, rather than the README's intended calibrated multi-mode policy.

The matrix exposes missed opportunities. At 50% one-time subjects, policy is near baseline (1.01x) while bypass reaches 2.20x. At 90%, policy reaches 2.51x, matching bypass. At 10%, policy is near 1.00x while admit+LOCKFREE reaches 3.41x; admission and LOCKFREE are outside its action set.

In [40 s alternating phases][phase], policy gives **1.32x [1.26, 1.36]** on publishing versus bypass's **1.76x [1.67, 1.79]**. On request/reply it remains near 1.00x versus bypass's 2.16x. The phase request/reply probe-off control itself improves stock by 1.51x, so that case needs the probe qualification too.

Krteyu's attribution run offers **800k messages/s** (four publishers at 200k each). [Part B medians](../results/pace-2026-11-23/part_b_medians.csv) are:

| Phase duration | Integrated scan msgs/s | Adaptive msgs/s | Off msgs/s | Scan CPU us/publish | Adaptive CPU us/publish | Off CPU us/publish |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 5 s | 762,475 | 777,569 | 800,063 | 2.2720 | 2.3136 | 2.3317 |
| 15 s | 743,111 | 780,960 | 800,060 | 2.2436 | 2.2795 | 2.3117 |
| 8 s | 745,845 | 800,055 | 800,052 | 2.2614 | 2.2642 | 2.3034 |

Adaptive raises achieved throughput over integrated scan by about 2.0%, 5.1% and 7.3%, respectively. Its median CPU cost per delivered publish is not lower than integrated scan in these cells. Results near 800k hit the offered-load ceiling, rather than measuring capacity. There are three repetitions, and the old Linux harness measures CPU in whole seconds; small CPU differences do not establish an efficiency win.

In indexed churn, all modes reach that ceiling. CPU medians are scan **2.4967**, dense **2.4137**, trie **2.3305**, and Off **2.3304 us/publish**. Trie is descriptively 6.7% below scan while matching Off. This supports neither a capacity claim nor a claim that trie beats bypass. Decision logs confirm switching, for example [phase-5 adaptive repetition 0](../results/part-b-pace/2026-11-23-7250619/phase-5-0-adaptive.log).

The archive contains the attribution study, not Part B's separate calibration/model-validation study. Matrix calibration records provide isolated mechanism costs; comparing these directly with whole-server CPU cost does not validate a model that also needs workload counters, switching costs and contention. Model accuracy remains an explicit follow-up.

## Remaining work

The full measurement jobs do not need a blanket rerun. Existing data support the qualified findings above. Additional claims require narrower work:

1. For quiet-account performance, run paired probe-off baseline/mechanism comparisons, especially request/reply, JetStream and MQTT. Keep correctness testing separate, or explicitly evaluate the probed account as its own workload.
2. For 10k/20k churn pairs/s claims, make the load generator reach and verify those rates, then compare modes at matched achieved churn. Otherwise report the existing actual rates.
3. Before claiming every Part A benchmark cell reproduces, investigate the one-subscriber/high-churn disagreement under matched timing, probe settings and measured churn.
4. Review the tracked pprof files before using profile-based explanations. Review Part B's model-validation study before claiming a calibrated online policy.
5. Commit reviewed results and open the teammate-reviewed PR required by the README.

The [2026-11-15 laptop write-up](part-c-results-2026-11-15.md) is preserved as historical data. Its hardware, revisions, repetition counts and baselines differ; it is not pooled with PACE.

Diagnostic tables and figures can be regenerated with:

```sh
eval/.venv/bin/python eval/pace/analyze_results.py \
  --matrix results/part-c/2026-11-23_*.jsonl \
  --part-b results/part-b-pace/2026-11-23-7250619 \
  --bench results/part-a/server_churn_pace-7250429_raw.txt \
  --out results/pace-2026-11-23 --plots
```

[headline]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_headline.md
[full]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.md
[churn]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_churn.md
[cores]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_cores.md
[parta]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_partA.md
[onetime]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_onetime.md
[phase]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_phase.md
[jsmqtt]: ../results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_jsmqtt.md
[bench]: ../results/part-a/server_churn_pace-7250429_raw.txt
