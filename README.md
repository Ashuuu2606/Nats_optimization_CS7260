# Workload-Aware Maintenance of the NATS Subject-Match Cache

CS 7260 (Network Algorithmics), Georgia Tech, Fall 2026
Team: Ashutosh Bharadwaj, Krteyu Pillai, Manit Kapoor

This repository is a private copy of [nats-server](https://github.com/nats-io/nats-server), pinned at upstream commit `64dda80` (October 9, 2026). The original NATS README is preserved as [README-NATS.md](README-NATS.md).

## What the project is about

For every published message, NATS must find all subscriptions whose patterns match the message subject (`*` matches one token, `>` matches the rest). The server keeps a small cache of recent match results (up to 1,024 subjects per account) in front of its subscription trie, in `server/sublist.go`. Keeping that cache correct is expensive:

- A cache miss takes the sublist write lock to store its result, even for subjects that never recur (request-reply inboxes, JetStream acks).
- Adding or removing a wildcard subscription scans every cached subject under that lock.
- A client disconnect clears the whole cache.

We are building and evaluating:

1. **Admission control** that keeps one-time subjects out of the cache.
2. **An inverse index** over cached subjects, so a wildcard change touches only the entries it can affect.
3. **Selective invalidation** on client disconnect.
4. **An online policy** that chooses between scanning, indexing and bypassing the cache using costs calibrated on the host.

Correctness rule: no message may ever be delivered using a stale match result.

## Branches

| Branch | Purpose | Owner |
| --- | --- | --- |
| `main` | Stock nats-server at `64dda80`, plus merged team work. Changes only through reviewed pull requests | Everyone |
| `prototype` | Feasibility prototype and all results from October 2026. Reference only, do not merge | Ashutosh |
| `part-a-mechanisms` | Admission control, inverse index, selective invalidation in `server/sublist.go` | Ashutosh |
| `part-b-policy` | Online policy: epoch counters, cost calibration, hit-rate sampling, hysteresis | Krteyu |
| `part-c-eval` | Workloads (request-reply, JetStream, MQTT, churn sweeps) and measurement scripts | Manit |

The feasibility material (code patch, scripts, raw logs, proposal, full written record) lives in the `feasibility/` folder on the `prototype` branch.

## PACE evaluation results

| Phase | Date | Results |
| --- | --- | --- |
| Phase 1: original evaluation | 2026-11-23 | [Run archive and reproduction](results/pace-2026-11-23/README.md), [results review](docs/part-c-results.md) |
| **Phase 2: follow-up evaluation** | **2026-11-27** | **[Results, findings, validation and reproduction](results/pace-2026-11-27-followup/README.md)** |

Phase 2 contains 12,530 Part C trials and 190 Part B trials using the updated
mechanisms and policy, including the combined optimistic-store configuration,
write-lock counters, probe-off comparisons and NUMA experiments. The phases use
different source revisions and workload sets; their measurements are kept separate.

## Setup (macOS)

```bash
# 1. Install Go (Homebrew). The repo pins Go 1.26.9 and Go downloads it automatically.
brew install go

# 2. Clone and pick your branch
git clone https://github.com/Ashuuu2606/Nats_optimization_CS7260.git
cd Nats_optimization_CS7260
git checkout part-a-mechanisms     # Ashutosh
# git checkout part-b-policy       # Krteyu
# git checkout part-c-eval         # Manit

# 3. Build and run the sublist tests (first run downloads the toolchain)
go build ./...
go test ./server/ -run TestSublist -count=1
```

You should see `ok  github.com/nats-io/nats-server/v2/server`. On Linux, install Go from https://go.dev/dl instead of Homebrew.

To look at the prototype:

```bash
git checkout prototype
ls feasibility/
```

## Working agreement

1. Work only on your own branch. Pull `main` into it regularly:
   ```bash
   git checkout <your-branch>
   git pull origin main
   ```
2. Commit small, push often:
   ```bash
   git add -A
   git commit -m "short description"
   git push
   ```
3. Merge into `main` only through a pull request on GitHub, reviewed by one teammate.
4. Every change to `server/sublist.go` must pass, before review:
   ```bash
   go test ./server/ -race -run TestSublist -count=1
   ```
5. New mechanisms go behind a switch (environment variable or option) so stock behavior stays available for comparison.
6. Benchmark results go in `results/` with the date, machine (CPU, cores) and exact command in the file name or header.

## Interface between Part A and Part B

The contract is in [doc/NATS_AB_INTERFACE.md](doc/NATS_AB_INTERFACE.md) and its Go definitions are in `server/match_cache_policy.go`, both on the shared branch `Part-A/B-Interface`. Both development branches are rebased onto it.

Part B starts with a two-state policy (cache off, or on with wildcard scans) and adds further mechanisms as Part A delivers them.

## Useful upstream references

- `server/sublist.go`: `match`, `addToCache`, `removeFromCache`, `reduceCacheCount`, `RemoveBatch`
- `server/client.go`: `processInboundClientMsg` (per-client L1 result cache), `clearAccountSubs`
- Server option `no_sublist_cache: true` disables the cache entirely (useful baseline)
