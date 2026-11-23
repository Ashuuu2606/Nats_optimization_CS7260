# Part C to-do

Combined list of the remaining Part C work and the review feedback (merge the latest Part A, harness fixes, `parta-off` baseline). Status as of 2026-11-22, branch `part-c-results`.

✅ done · 🔶 started · ⬜ not started

## 1. Branch and merge

- ✅ Part C squashed into one commit on `part-c-results`, on top of the latest `part-a-mechanisms` (`fd39439c`).
- ✅ Harness builds against the new Part A code.

## 2. Harness: use what the new Part A adds

- ✅ Read the new `/subsz` counters: lookups, hits, stores, wildcard updates and matches, candidates checked, evictions.
- ✅ Hit rate from `num_hits / num_lookups` (closes Part A open issue #4). Stock binaries keep `cache_hit_rate`, marked with `*`.
- ✅ Record `calibrateMatchCache` costs per configuration (`<stem>_calibration.jsonl`, via `server/sublist_cache_calibrate_eval_test.go`).

## 3. Harness: fixes from the review

- ✅ Per-message costs: server CPU ns/op, alloc B/op, mallocs/op, GC rate, RSS and heap.
- ✅ pprof profiles (CPU over the window, heap, allocs) with `-pprof <dir>`.
- ✅ 95% confidence intervals: medians and ratios in the tables, bands on the sweep plots.
- ✅ 10 reps by default in `eval/matrix.sh` and `eval/run_all.sh`.
- ✅ Rotate the configuration order each rep.
- ✅ Probe-off control (`stock-noprobe`) in every plan.
- ✅ `headline` plan that records the 41M msgs/s no-subscriber run as data (it was a single ad hoc check, quoted but never saved).
- ✅ Separate profiling pass in `eval/matrix.sh`, kept out of the measured results.

## 4. Baseline: Part A with every switch off

- ✅ `vs parta-off` column, with a confidence interval, next to `vs stock`.
- ✅ `parta-off` in every plan. Resolves Part A open issue #3 as struct layout (see `docs/part-a.md`, Baseline).
- ✅ `eval/plot.py`: styles for the new configurations, and a heatmap relative to `parta-off` next to the one relative to stock.

## 5. Check before the long run

- ✅ Smoke runs of `headline` (2 reps, 2 s) and `smoke` (3 reps): new fields, tables, CSV, profiles, calibration and rotation all work. Lockfree reached 40.5M msgs/s without subscribers.
- 🔶 Time estimates (`DRYRUN=1 eval/run_all.sh`) at 10 reps and 5 s windows, about 20 hours in total: headline 18 min, partA 69, lockfree 83, onetime 84, cores 112, churn 357, phase 111, jsmqtt 74, full 302. Still to decide: all of it at 10 reps, or fewer reps (`REPS=`) for some plans.

## 6. Full rerun

On PACE, on an exclusive node with the server and harness pinned to separate cores and the CPU model recorded (`eval/pace/README.md`):

- ✅ Scripts: availability check, login-node setup, Slurm jobs for the matrix, Krteyu's `eval/part-b/run.py` (pinned, without changing it) and `BenchmarkCacheServerChurn`. Harness pinning, Linux CPU time from `/proc`, CPU model and allowed-CPU records.
- ✅ `BenchmarkCacheServerChurn` has a separate-process server mode for PACE; the benchmark job pins server and clients to disjoint CPU lists and records their verified affinity. The original in-process mode remains available.
- ⬜ Run `eval/pace/check.sh` on PACE: partitions, time limits, whether `--exclusive` is granted, the node's CPU, whether pinning works.
- ⬜ `eval/pace/setup.sh`, then submit the jobs.

- ⬜ Rebuild the binaries (`eval/build.sh`).
- ⬜ Rerun the six earlier plans (`lockfree`, `partA`, `onetime`, `phase`, `jsmqtt`, `cores`); they measured old Part A code (`17eb5302`).
- ⬜ Run the plans never run: `churn`, `full`.
- ⬜ Run the new `headline` plan.
- ⬜ Run everything under `nohup`, Mac otherwise idle.

## 7. Part B policy evaluation

- ✅ `eval/build.sh` builds `nats-server-policy` from `part-b-policy` with the latest Part A merged in (temporary worktree; the merge is clean).
- ✅ Configuration `policy` (`NATS_SLC_POLICY=1`) in every plan; it runs with the full rerun.
- ⬜ Check Part B's cost model against measured CPU per op, using the calibration costs and the new counters (after the rerun).

## 8. Write-up

- ⬜ Rewrite `docs/part-c-results.md` from the new results, with intervals and the `parta-off` baseline.
- ✅ Update `docs/part-c.md`: date, branch, Part B status, Part A issues #2 and #5 done and #3 and #4 resolved, "Left to do" points here.
- ✅ Update `eval/README.md`: new flags, metrics, plans, reps, controls and the baseline.
- ⬜ Regenerate the plots (`eval/run_all.sh` does this at the end).

## 9. Wrap up

- ⬜ Commit.
- ⬜ Pull request from `part-c-results` to `main`, reviewed by a teammate. Part A merges to `main` first, or Part C is rebased onto `main`.
- ⬜ Delete the local backup branch `part-c-eval`.

## Open questions for teammates

- Three upstream tests fail on cache statistics with admission on. Is that acceptable? (Part A open issue #6)
