# Off-mode shadow gate pilot

On `part-b-shadow-pilot`, build on macOS with Go 1.26.9, Python 3 and the Xcode command-line tools. Fetch Part C first if its pinned harness commit is absent. The controller and benchmark hook are built into a disposable export. The baseline and gate run in the same binary.

```sh
git fetch origin part-b-shadow-pilot part-c-results
git switch --track origin/part-b-shadow-pilot
out="$(mktemp -d "${TMPDIR:-/tmp}/nats-shadow-pilot.XXXXXXXX")"
export GO=/path/to/go1.26.9/bin/go PYTHONDONTWRITEBYTECODE=1
"$GO" test -race -count=1 ./server -run 'TestMatchCache(Controller|ShadowGate)'
python3 eval/part-b/shadow-pilot/pilot.py "$out" build
caffeinate -i python3 eval/part-b/shadow-pilot/pilot.py "$out" smoke
caffeinate -i python3 eval/part-b/shadow-pilot/pilot.py "$out" screen
caffeinate -i python3 eval/part-b/shadow-pilot/pilot.py "$out" run
# After interruption, resume the same output directory and rate:
caffeinate -i python3 eval/part-b/shadow-pilot/pilot.py "$out" resume
```

Use `--stop-at UNIX_SECONDS` for a deadline. `--repeats 2` requests two paired blocks per schedule and can reuse completed first blocks. The output directory contains exact commands, binary and source checksums, compact interval traces, and the fixed-only ranking. The harness pin is `be931f0533e60b220f1bd0617b8c3e1e272c9137` and the Part A pin is `df9044811529b4f5987ca37062bb095d5d2cfe44`. The server build uses the current checkout's controller files on the exported HEAD, and records both digests. All checked-in dependencies are in this tree.

## Frozen protocol

Set `NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1` for the gate. Baseline adaptive sets only the first flag. Continuous `NATS_SLC_SHADOW=1` takes precedence over the policy-managed sampler. Admission, lock-free reads, and optimistic store are enabled for all comparisons. Explicit indexes are unset. Fixed Off remains a hard opt-out.

The gate runs the sampled cache in the last two controller intervals before an active Off account's usual probe. It discards the first interval and only accepts the next same-version Off interval. Reuse is `max(0, 1 - 8*(delta ShadowLookups-delta ShadowHits)/delta Lookups)`. With 100 or more sampled lookups and reuse strictly below 5%, skip the probe. The third eligible opportunity probes even with negative evidence. Sparse, stale, or invalid observations fall back to the existing rule. The idle guard and OnScan behavior are unchanged.

At 100k publishes/s per publisher, screen fixed Off and optimized OnScan for reuse, unique, and twice-used subjects on each of two identical-throughout-trial subscription topologies. The expensive topology adds overlapping literal and wildcard prefixes that fail on a fourth token. The application subscription is the sole match. Twice-used subjects are first sent by one publisher and replayed by the next publisher in the next batch; an edge can truncate a batch. Rank each compatible pair by its smaller phase saving, require both savings positive, and freeze the winner before timing any adaptive arm. The screen uses two 8 s sections at the same workload. Report all cases.

Use two five-arm blocks with hostile → reuse schedules of 37+37 s and 53+53 s. The manual arm knows the boundary. The other arms receive no phase label. Deliveries are drained and verified after each run. Headroom qualification requires manual to beat each fixed arm in both pilot blocks, with at least 3% savings against each. Preserve all results even if it fails. The performance probe is disabled; the separate smoke enables it.
