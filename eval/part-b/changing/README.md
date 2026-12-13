# Mac phase-switch experiment

The timed comparison uses one integrated server binary from `8135d59a56fe05ace0492afe50c2044d07b02355`, which includes Part A `df9044811529b4f5987ca37062bb095d5d2cfe44`. The Part C harness is `be931f0533e60b220f1bd0617b8c3e1e272c9137`. The runner exports both revisions into the output directory, attaches the two benchmark-only Go files, and reuses the observation runner's Darwin process CPU reader. Its monitor handler and manual mode hook exist only in the disposable server export. The production controller is the pinned code.

## Reproduce

Run on macOS with Go 1.26.9, Python 3 and the Xcode command-line tools. Use a fresh output directory and leave the Mac on AC power. No PACE jobs or external services are involved in timing.

```sh
out="$(mktemp -d "${TMPDIR:-/tmp}/nats-changing.XXXXXXXX")"
export GO=/path/to/go1.26.9/bin/go
export PYTHONDONTWRITEBYTECODE=1
python3 eval/part-b/changing/run.py "$out" build
caffeinate -i python3 eval/part-b/changing/run.py "$out" pilot --rate 100000 --first-churn 500
caffeinate -i python3 eval/part-b/changing/run.py "$out" study --opposite-blocks 1
python3 eval/part-b/changing/report.py "$out/runs.jsonl" --plot "$out/confirmed.svg"
```

Use `study --stop-at <Unix epoch seconds>` to reserve reporting time. A block starts only if all remaining arms in that block are expected to fit. A resumed study reuses already recorded arms. Primary settings are saved to `settings.json` before screening. `commands.sh` in the output directory records each child invocation. The harness launches a fresh server each trial, clears inherited cache flags, sets server GOMAXPROCS to four, and uses 16-byte payloads. Fixed Off uses `-nocache`, fixed OnScan uses defaults, manual uses the temporary matcher hook, and adaptive sets only `NATS_SLC_POLICY=1`. The adaptive process receives no boundary or target mode. The primary run has no warm-up outside timing and no correctness probe. The separate correctness replay uses the Part C probe at 10 iterations/s on both sides of the boundary.

Each of the four publishers draws from the full pool. Unique subjects are qualified by publisher ID and monotonically increasing sequence. For mix 5, one churn connection alternates between unrelated literal churn and short-lived matching group subscriptions at the boundary. A flush after each SUB and UNSUB makes completed pairs explicit, and the server insert/remove counters independently verify applied operations. The intended subscriber listens on `svc.>` across the run. For the drained primary mix 5 runs, server egress above ingress counts additional churn deliveries and is excluded from the CPU denominator.

## Read the measurements

Per-second samples include elapsed monotonic time, cumulative server user+system CPU, published and application-delivered counts, ingress and egress, mode/version, and the complete account matcher counter snapshot. There is an extra sample at the boundary before any manual switch, a POST response with the resulting mode/version for manual, and a final sample after flushing and draining. The load phase changes immediately after the boundary read, and in manual after the synchronous switch returns. The exact offsets are in `phase_ns` and the manual switch sample. Adaptive transition wall timestamps and reasons are preserved in the compact trace rows. Mode steps in the plot use the sample at which the mode first appeared.

Whole-run CPU/publish divides the CPU delta by actual application deliveries after draining. Phase CPU is approximate to the small publish/delivery queue present at the measurement edge. The report flags any loss, slow consumers, ingress/delivery disagreement across a complete timed trial, phase rate outside 1% of offered load, or a mix 5 mode that misses the operation-rate match by more than 2%. A phase-best fixed reference weights the lower fixed CPU/publish from each half by manual's actual delivery counts. This reference pays no switch cost. Savings are positive when the candidate uses less CPU. Confirmation summaries use within-block differences, with separate medians for absolute and relative savings. The plot uses the confirmation block nearest the median adaptive savings against each block's better global arm and compares cumulative CPU at equal delivered work.

The archived study is in [findings.md](findings.md). Regenerate its paired summary and plot with:

```sh
python3 eval/part-b/changing/report.py eval/part-b/changing/runs.jsonl.gz --plot /tmp/confirmed.svg
```

## Optimized follow-up

After `build` and `pilot` have completed in the output directory, run one fresh four-arm block on unique → reusable:

```sh
caffeinate -i python3 eval/part-b/changing/run.py "$out" optimized
```

The `optimized` stage pins seed 501 and the same 45+45 s schedule. It enables admission, lock-free reads, and optimistic store. Dense and Trie stay unset because an explicit index disables the controller. Selective invalidation stays unset for this no-application-churn workload. Fixed Off still uses the hard opt-out, so its matcher bypasses the shared cache. The full exact commands and result rows are archived with the follow-up.

### Five-block confirmation

Reuse the original binaries in the same output directory, or rebuild from the pinned export above with the two benchmark-only source files and the existing Darwin CPU reader. The actual confirmation reused both original executable digests in `provenance.json`.

```sh
caffeinate -i python3 eval/part-b/changing/run.py "$out" optimized-confirm
python3 eval/part-b/changing/optimized_confirmation.py "$out/runs.jsonl" --screen "$out/runs.jsonl"
```

This stage attempts exactly five blocks at seeds 511–515. It rotates the arm order from Off, OnScan, manual, adaptive and keeps the seed fixed among the four arms of each block. The original optimized screen (seed 501) is separate. If the runner encounters a process or decoding error, it writes `optimized-confirm-failures.jsonl` beside the timing data. Pass it to the report as `--failures "$out/optimized-confirm-failures.jsonl"` when it exists. The report keeps invalid and incomplete blocks in the five-row table and takes paired statistics only from valid complete blocks.

Probe duration uses the server's transition log timestamps. Recovery delay brackets the start of the probe that leaves the matcher in OnScan through the end of the trial. The brackets come from the 1 Hz mode/version trace relative to the actual workload boundary. A negative bound means probing had already begun. The controller does not emit a separate acceptance event after the good windows.
