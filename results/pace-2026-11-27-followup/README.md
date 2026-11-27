# Phase 2 PACE results, 2026-11-27

**Phase 2 is the follow-up evaluation of the updated Part A mechanisms and Part B
policy.** It is separate from the [November 23 Phase 1 evaluation](../pace-2026-11-23/README.md).
All seven jobs completed with exit code `0:0`: **12,530/12,530 Part C trials and
190/190 Part B trials**, with no missing or duplicate trials and zero reported
correctness, delivery, request, churn or slow-consumer errors.

The [audit summary](summary.txt) records the validation and interpretation limits.
The measurements, tables, logs, profiles and source provenance are archived here.

## Jobs and coverage

| Study | Slurm job | Measured trials | Output |
| --- | --- | ---: | --- |
| Matched offered load and saturation | 7376546 | 2,190 | `part-c/*_matched.*` |
| Zipf subject popularity | 7376547 | 2,520 | `part-c/*_zipf.*` |
| Two accounts and mixed microservice traffic | 7376548 | 1,720 | `part-c/*_accounts.*`, `part-c/*_mixed.*` |
| 4/8/16 connections with eight server cores | 7376549 | 900 | `part-c/*_conns.*` |
| Same/cross NUMA placement with four server cores | 7376550 | 1,800 | `part-c/*_conns-same4.*`, `part-c/*_conns-cross4.*` |
| Request/reply probe controls and churn | 7376551 | 3,400 | `part-c/*_rrcontrols.*` |
| Part B attribution, ten repeats, no rate cap | 7376552 | 190 | `part-b/` |

The jobs ran on exclusive Intel Xeon Gold 6226 @ 2.70 GHz nodes, constrained with
`SBATCH_CONSTRAINT=gold6226`, in `coc-cpu` under account `coc`, using Go 1.26.9.
Server and harness use separate physical cores. Part C's actual CPU masks match
the requested masks in every trial; both NUMA placements were verified against
the recorded topology.

Part C uses ten repetitions, 5 s measurement windows, 2 s warm-ups and a discarded
60 s burn-in per plan. Configuration order rotates between repetitions. The
connection sweep uses eight server cores; the NUMA study uses four server and
eight client cores. Other follow-up plans default to four server cores and an
eight-core harness pool. Part B retains its own longer phase windows.

## Main findings

The following are ratios of median throughput over ten repetitions, comparing
the five-switch combination with **`parta-off` from the same binary**, with probe
settings matched between numerator and denominator:

| Workload | Baseline | Combined mechanisms | Ratio |
| --- | ---: | ---: | ---: |
| Publishing without subscribers, 16 connections / eight server cores | 4.55M msgs/s | 25.39M msgs/s | **5.58x** |
| Request/reply, 1k wildcard change pairs/s, probe off | 128,268 req/s | 285,897 req/s | **2.23x** |
| Quiet request/reply, probe off | 286,781 req/s | 312,353 req/s | **1.09x** |

The publishing result is **4.89x upstream stock** (5.20M msgs/s). Its recorded
95% bootstrap interval against `parta-off` is [5.52, 5.70]. The request/reply
churn comparison achieves the 1k/s churn target in both configurations. See the
[connection table](part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_conns.md)
and [request/reply measurements](part-c/2026-11-27_IntelRXeonRGold6226CPU2.70GHz-24c_rrcontrols.jsonl).

Part B's adaptive controller improves median throughput over integrated scan by
approximately 15-23% across its three phase workloads, but always-off remains
faster there. The matrix policy also misses gains available to fixed mechanisms
on some workloads. These results support workload-specific mechanism gains and
expose limits in automatic selection; they do not establish one configuration
as best for every workload.

The generated Markdown tables compare all configurations with the probed
`parta-off` baseline. For a probe-off mechanism claim, use `parta-off-noprobe` as
the denominator in the raw JSON or CSV, as done above.

## Changes from Phase 1

- Part A was merged through `df904481`; policy and Part B were pinned to `8135d59a`.
- Every follow-up matrix plan includes `admit+trie+selrb+lockfree+optstore`, with
  `NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1`.
  The configuration and its probe-off twins account for 1,330 measured trials.
- Part C saves measurement-window deltas of `num_write_locks`, `write_lock_wait_ns`
  and `write_lock_held_ns` in JSONL and CSV, with per-account fields for account runs.
- Follow-up plans add matched load, Zipf popularity, two accounts, mixed traffic,
  connection counts, NUMA placement, and paired request/reply probe controls.
- Part B uses ten repeats with `PARTB_RATE=0`, removing Phase 1's 800k msgs/s cap.

## Recorded source and artifacts

| Component | Source |
| --- | --- |
| Phase 2 Part C server and harness | `cb90e58bb5d91529d91f47b0cd2b1ec986990a73` |
| Part A merge | `df9044811529b4f5987ca37062bb095d5d2cfe44` |
| Policy and Part B integrated source | `8135d59a56fe05ace0492afe50c2044d07b02355` |
| Matrix stock | `865fba20886603c031ce8eaff6ab82771c21033e` |

[Launch settings](launch/launch.json), [run provenance](launch/run.json),
[Part B provenance](part-b/provenance.json) and [binary commit records](provenance/)
retain the exact source combinations. Part B's fixed historical stock and Part A
comparisons and patched harness are identified separately in its provenance.

| Artifact | Location / coverage |
| --- | --- |
| Measured JSONL, CSV, expected trials and tables | `part-c/`, eight result sets |
| CPU, heap and allocation profiles | `part-c/*_pprof/`, 3,759 gzip files from 1,253 unmeasured profiling trials |
| Calibration costs | `part-c/*_calibration.jsonl`, 55 records with all four modes |
| Subject reuse | `part-c/*_reuse.jsonl`, 29 unmeasured passes |
| Machine, topology and Slurm environment | `part-c/*_machine.txt` |
| Part B results | `part-b/`, 190 full trial JSONs plus compact results, logs and provenance |
| Job logs and scheduler accounting | `logs/`, [scheduler record](audit/scheduler.txt) |
| Detailed validation | [core audit](audit/validation.json), [extended audit](audit/extra_validation.json) |
| Repository artifact checksums | `SHA256SUMS`, paths relative to the repository root |

Generated measurement headers retain the original PACE output paths. Their files
are archived under `part-c/` and `part-b/` here. `bundle_manifest.json` records the
checksums of the initial measurement download; `SHA256SUMS` also covers the
subsequently collected profiles and Phase 2 documentation.

## Interpretation limits

- **Matched load:** 50 of 1,460 offered-load trials achieve less than 98% of their
  target. All misses are at the 80% target in `pub-nosub` or `pub-onetime50`.
  Every 50% target trial meets the threshold. Filter the missed targets before
  comparing CPU efficiency at equal achieved load.
- **Churn:** 1,243 per-trial churn streams fall below 95% of the requested rate.
  Some 10k/s literal targets reach about 4.3-7.9k/s, and the 20k/s wildcard target
  reaches about 10.2k/s. Compare measured churn, not requested labels; see
  [churn diagnostics](audit/churn_summary.json).
- **Probe controls:** quiet request/reply is strongly affected by the probe.
  The probe-off comparison above gives about 9% improvement, not the roughly 2x
  comparison against a probed baseline.
- **Part B harness:** it records intended CPU pools rather than actual masks per
  trial, uses whole-second Linux `ps` CPU accounting, and does not export the new
  Part C lock metrics.
- Zero reported failures and complete artifacts validate the tested runs. Profiles
  have passed gzip integrity checks; their causal interpretation remains separate.

## Validate this archive

From the repository root, using Python's standard library:

```sh
python3 -B eval/pace/check_results.py \
  --matrix results/pace-2026-11-27-followup/part-c/*.jsonl \
  --plans matched zipf accounts mixed conns conns-same4 conns-cross4 rrcontrols \
  --part-b results/pace-2026-11-27-followup/part-b --part-b-reps 10

python3 -B results/pace-2026-11-27-followup/audit/extra_audit_script.py

shasum -a 256 -c results/pace-2026-11-27-followup/SHA256SUMS
```

The first audit ignores ancillary JSONL files when counting measurements. The
extended audit checks configuration switches, lock fields and CSV agreement,
profile coverage and gzip CRCs, calibration costs, reuse passes, NUMA topology,
source records and job logs. It reports unmet offered-load and churn targets as
interpretation warnings.

## Reproduce Phase 2 on PACE

Use a clean checkout of measured commit `cb90e58b`, not the Phase 1 source revision:

```sh
git worktree add --detach ../nats-phase2 cb90e58b
cd ../nats-phase2
mkdir -p eval/bin/tmp

PARTITION=coc-cpu ACCOUNT=coc SBATCH_CONSTRAINT=gold6226 \
GOFLAGS=-buildvcs=false TMPDIR="$PWD/eval/bin/tmp" \
PARTB_DIR="$PWD/../nats-part-b-phase2" \
eval/pace/followup.sh
```

The measured launcher pins stock, policy, Part A merge and Part B to the commits
listed above. `GOFLAGS` disables automatic Go VCS stamping, which failed in a
temporary checkout during initial setup; the build's explicit `.commit` files and
run provenance still record the sources. Temporary worktrees use shared storage.
The Gold 6226 constraint matches the CPU used for the stock saturation reference.
