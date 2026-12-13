# Workload-Aware Maintenance of the NATS Subject-Match Cache

CS 7260 (Network Algorithmics), Georgia Tech, Fall 2026
Team: Ashutosh Bharadwaj, Krteyu Pillai, Manit Kapoor

This repository is a copy of [nats-server](https://github.com/nats-io/nats-server) at upstream commit `64dda80` (October 9, 2026) with our changes to its subject-match cache. The original NATS README is kept as [README-NATS.md](README-NATS.md).

**Final presentation:** [presentation/final_deck.pdf](presentation/final_deck.pdf).

## The project in one paragraph

For every published message, NATS finds all subscriptions whose patterns match the message's subject, and it caches recent results in a small shared cache (1,024 subjects per account). On a dedicated Xeon server this cache made NATS slower than no cache in 42 of 71 workloads. We built five mechanisms that remove its main costs (lock-free reads, admission control, a trie index of cached subjects, selective invalidation and an optimistic store), which make the cache 1.92x faster than stock in the median over those workloads. We then built a per-account policy that turns the cache off when it does not pay, with a sampled shadow cache, early abort of failed trials and thresholds calibrated per machine. Over 25 throughput workloads on the Xeon it beats stock NATS in all 25, by up to 4.9x, and stays within 12% of the better of cache on and cache off in every workload.

## Where things are

| Path | What it holds |
| --- | --- |
| `server/sublist*.go`, `server/sublist_cache*.go` | The five mechanisms and the cache's counters and modes |
| `server/match_cache_*.go` | The adaptive policy, the shadow veto, probe abort and calibrated thresholds |
| `docs/part-a.md` | Design and measurements of the mechanisms |
| `docs/part-b-findings.md` | Design and measurements of the policy |
| `docs/part-c.md`, `docs/part-c-results.md` | The evaluation harness and the first PACE results |
| `docs/PACE_SHADOW_HANDOFF.md` | Runbook for the final PACE experiments |
| `doc/NATS_AB_INTERFACE.md` | Interface between the mechanisms and the policy |
| `eval/harness/` | Load generator used for every experiment |
| `eval/pace/` | PACE (Xeon) launchers, including the final runner `eval/pace/shadow/` |
| `eval/mac/full-system/`, `eval/mac/policy/` | Laptop (Apple M4) experiments for the full system and the policy changes |
| `eval/part-b/`, `eval/stockb/` | Policy experiments and the fixed-load test |
| `results/` | Raw results. The final Xeon runs are `results/shadow-w3-*-2026-12-08/` and `results/shadow-tput8-2026-12-08/` |
| `presentation/` | Final slides, figures and the data behind them |
| `feasibility/` | Proposal, feasibility prototype (as a patch) and its results |

## Build and test

```bash
# Go 1.26.9 (the repo pins it; Go downloads it automatically)
go build ./...
go test ./server/ -race -count=1 -run 'TestSublist|TestCache|TestMatchCache|TestReuseThreshold'
```

Every mechanism and policy change is off by default and selected by an environment variable, so the same binary runs stock behaviour and every configuration we compare. The switches are listed in `docs/part-a.md` and in `docs/PACE_SHADOW_HANDOFF.md`. For example, our final configuration is:

```bash
NATS_SLC_ADMIT=1 NATS_SLC_LOCKFREE=1 NATS_SLC_OPTSTORE=1 NATS_SLC_SELRB=1 \
NATS_SLC_POLICY=1 NATS_SLC_POLICY_SHADOW=1 NATS_SLC_POLICY_ABORT=1 \
NATS_SLC_POLICY_OFF_BELOW=0.92 NATS_SLC_POLICY_KEEP_ABOVE=0.98 ./nats-server
```

The two thresholds are for the Xeon we used. On another machine, measure them first with `eval/pace/shadow/sweep.py <out> calibrate`.

## Reproducing the results

- **Final Xeon results** (throughput sweep and fixed-load test): `docs/PACE_SHADOW_HANDOFF.md`, using `eval/pace/shadow/run.py` and `sweep.py`.
- **Mechanisms over 71 workloads**: `results/pace-2026-11-27-followup/README.md`.

## Branches

All work is merged into `main`. The development branches are kept for history:

| Branch | What it was |
| --- | --- |
| `part-a-mechanisms` | The five mechanisms (Ashutosh) |
| `part-b-policy`, `part-b-shadow-pilot`, `part-b-mac-results`, `part-b-pace-followup`, `part-b-pace-shadow-handoff` | The policy, the shadow veto and its experiments (Krteyu) |
| `part-c-results`, `exp/stock-b-manit-mba`, `part-b-pace-w3-results` | The harness, PACE evaluation and final Xeon runs (Manit) |
| `exp/stock-a-mac`, `exp/policy-probe`, `part-b-pace-merged` | Full-system laptop runs, policy improvements and the merged final build (Ashutosh) |
| `Part-A/B-Interface` | Interface contract between the mechanisms and the policy |
| `presentation` | Slides and their figures |
| `prototype` | Feasibility prototype from October 2026 |
