# Phase 1 PACE experiment, 2026-11-23

This is the original **Phase 1** evaluation. The updated November 27 experiments
are recorded separately as [Phase 2](../pace-2026-11-27-followup/README.md).

This directory contains the review artifacts and Slurm logs for the raw results already
committed in `f448146a`. The reproduction scripts are in [eval/pace](../../eval/pace/README.md).

## Recorded inputs and outputs

| Item | Location | Coverage |
| --- | --- | --- |
| Matrix measurements, arguments and counters | [`../part-c/`](../part-c/), files beginning `2026-11-23_` | 7,240 measured trials, nine plans, ten repetitions |
| Matrix CPU, heap and allocation profiles | `../part-c/2026-11-23_*_pprof/` | 724 of each profile type; separate profiling pass |
| Machine and source records | `../part-c/2026-11-23_*_machine.txt` and plan `.md` headers | CPU model, NUMA, exclusivity, affinity, commits and commands |
| Calibration costs | `../part-c/2026-11-23_*_calibration.jsonl` | 45 records across the plans |
| Part B attribution study | [`../part-b-pace/2026-11-23-7250619/`](../part-b-pace/2026-11-23-7250619/) | 57 trials; full JSON, snapshots, decision logs, commands and provenance |
| Separate-process server churn benchmark | [raw benchmark](../part-a/server_churn_pace-7250429_raw.txt) | 180 timed results, 360 affinity records |
| Slurm output | [`logs/`](logs/) | Four successful jobs and the failed first Part B attempt |
| Audit | [`validation.txt`](validation.txt) | Complete expected trial coverage and zero reported error counters |
| Interpretation | [Part C results review](../../docs/part-c-results.md) | Results, confidence intervals, measurement limits and follow-ups |

`SHA256SUMS` covers the primary recorded files, profiles, original matrix plots and
Slurm logs. Paths in the checksum file are relative to the repository root. On Linux:

```sh
sha256sum -c results/pace-2026-11-23/SHA256SUMS
```

On macOS use `shasum -a 256 -c` with the same file. Part B's generated source-tree copies
remain in its recorded output directory; the checksum manifest includes its top-level
recorded files and binaries, while Git tracks those copied source trees separately.

## Reproduce the measurements

Use a full clone on a PACE login node. The [pinned invocation](../../eval/pace/README.md#one-command-replication)
prepares `../nats-part-b`, builds the recorded source combinations and submits all four
jobs. Do not run the archived Linux binaries on a different platform; the scripts rebuild
them with Go 1.26.9. Through commit `1d02434a`, the server and harness source is unchanged
from measured commit `6ef0cf053c1531093d2cf90b854c18393476cc00`; later commits add
follow-up workloads and change `matrix.sh` defaults, so reproduce from `1d02434a`.

The matrix used stock `865fba20886603c031ce8eaff6ab82771c21033e` and policy
`54bdba47f0bc99fd117f4a90160fe56c2e895ca2` merged with Part A
`fd39439cf504aaff68d3018ee5444aefa4dd52e5`. Part B separately used unmerged integrated
`54bdba47`, stock `64dda80`, Part A `2fa41fbd` and harness `9b874273` with its phase patch;
full hashes are in its `provenance.json`. Stock `865fba20` differs from `64dda80` only in
README content. These runs used Xeon Gold 6226 nodes and opposite NUMA nodes for server
and clients; the scripts record the hardware and selected physical cores for each new run.

## Reproduce validation and analysis

From the repository root, the audit requires only Python's standard library:

```sh
python3 -B eval/pace/check_results.py \
  --matrix results/part-c/2026-11-23_*.jsonl \
  --part-b results/part-b-pace/2026-11-23-7250619 \
  --bench results/part-a/server_churn_pace-7250429_raw.txt
```

The analysis also works with the standard library when `--plots` is omitted. To generate
the two diagnostic PNGs, use the matplotlib environment prepared by `setup.sh`, or create
that environment locally with `python3 -m venv eval/.venv` followed by
`eval/.venv/bin/python -m pip install matplotlib`. Then run:

```sh
eval/.venv/bin/python -B eval/pace/analyze_results.py \
  --matrix results/part-c/2026-11-23_*.jsonl \
  --part-b results/part-b-pace/2026-11-23-7250619 \
  --bench results/part-a/server_churn_pace-7250429_raw.txt \
  --out results/pace-2026-11-23 --plots
```

This regenerates the median CSVs, probe controls, achieved-churn tables and diagnostic
plots. The matrix's original `.md` tables contain its confidence intervals. The local
script checks run without Go, Slurm, network access or new measurements:

```sh
python3 -B -m unittest discover -s eval/pace -p '*_test.py'
```

Completeness and zero counters do not establish every performance claim. The review
documents the probe's effect, unmet high churn targets, one benchmark disagreement,
Part B's offered-load ceiling and the live policy's scope. Raw profiles are now tracked
and pass gzip integrity checks; causal profile analysis and cost-model validation remain
separate follow-ups.
