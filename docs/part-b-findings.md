# Part B adaptive subject-match cache

Part B adds an opt-in per-account Off/OnScan controller. Set `NATS_SLC_POLICY=1` to enable it. Default caching stays fixed OnScan, and `no_sublist_cache: true` stays a hard opt-out. Decisions use same-version cumulative lookup and hit deltas. The original probe timing and hit-rate thresholds are retained.

## Measurements

| Comparison | Result |
|---|---|
| 512 repeated subjects with literal churn | OnScan used about 8% less CPU per inbound publish than fixed Off. All ten confirmation pairs agreed. |
| Unique subjects with wildcard churn | Off used about 33% less CPU per publish than OnScan. All ten confirmation pairs agreed. |
| Cost score versus fitted hit-rate rule | Both selected the cheaper mode in 10 of 10 eligible held-out workload settings. |
| Earlier probe versus original timing | CPU per publish fell about 8% with 5-second phases, then rose about 1.5% with 15-second phases and 10% with held-out 8-second phases. With literal churn held constant, the paired CPU penalty was 0.031–0.059 µs per publish. |
| Original timing versus fixed Off | In the alternating workload, fixed Off led at the 5- and 15-second phase lengths by median paired gaps of 0.204 and 0.128 µs per publish. |

Screening used 440 runs and confirmation used 90 runs. All four additional correctness trials reported zero errors. The timing study alternated repeated subjects with literal churn and unique subjects with wildcard churn. Baseline diagnostics showed delayed and unsuccessful recovery probes. Shorter Off dwell helped only on one schedule, so the submission uses the original timing.

### Upstream comparison

Each row is the median of three interleaved runs. CPU values are in µs per inbound publish.

| Phase length | Stock CPU | Adaptive CPU | Integrated Off CPU | Adaptive CPU reduction versus stock, paired median (range) | Achieved publishes/s, range | Delivery errors |
|---|---:|---:|---:|---:|---:|---:|
| 5 s | 1.531 | 1.488 | 1.295 | 2.6% (2.3% to 4.3%) | 800,046–800,062 | 0 |
| 15 s | 1.525 | 1.413 | 1.287 | 7.2% (6.8% to 8.7%) | 800,025–800,060 | 0 |
| 8 s | 1.525 | 1.316 | 1.287 | 13.7% (12.8% to 13.7%) | 800,051–800,058 | 0 |

All configurations used the same offered load and delivery probe settings. Integrated fixed Off used the least CPU across all three schedules. The adaptive controller achieved a double-digit CPU reduction versus stock only on the eight-second schedule.

In the steady publish check, original timing used 1.181 µs per inbound publish, compared with 1.159 for fixed OnScan and 1.161 for earlier probing. The steady request-reply check measured median p99 of 491 µs with original timing and 485 µs with earlier probing. Both reported zero request errors.

Both timing variants measured a median p99 of 605 µs on changing request-reply, with zero request errors.

The proposal’s 10% throughput figure describes an earlier combined-mechanism observation at 200 connections/s. The matched-load comparison here measures CPU per inbound publish. The proposal states project-level evaluation criteria separately.

## Reproduction

Use Go 1.26.9. The intended PR base is Part A at `0500f8f15cb90f8e01ee4343b9a21dd050196e44`. Upstream stock is `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`. Part C’s harness is pinned at `0d603e6aa7860b2105ad35ba2d2b9989c0699d38`. The temporary harness diff gives phase A literal churn, phase B wildcard churn, unique subjects in phase B, and boundary snapshots. It is stored with the raw results rather than in the submission.

```sh
repo=$PWD
artifact=/private/tmp/nats-part-b-final
go version
go build -o "$artifact/nats-final" .
mkdir -p "$artifact/stock"
git archive 64dda80 | tar -x -C "$artifact/stock"
(cd "$artifact/stock" && go build -o "$artifact/nats-stock" .)
git archive 0d603e6a eval/harness | tar -x -C "$artifact"
(cd "$artifact" && patch -p1 < harness.diff)
go build -o "$artifact/harness" "$artifact"/eval/harness/*.go
python3 "$artifact/confirm.py"
cd "$repo"
go test -race ./server -run '^(TestMatchCacheController|TestCacheModeSwitch|TestCachePendingSweep|TestCacheConcurrent|TestCacheServerSubscriptionChanges|TestSublistRaceOn)' -count=1 -v
```

The confirmation runner rotates stock defaults, integrated adaptive, and integrated fixed Off over three repeats per schedule. It offers 800,000 publishes/s across four publishers, uses one subscriber, requests 500 subscription pairs/s per phase, and runs the delivery probe at 10 iterations/s. Windows are 30, 60, and 32 seconds for 5-, 15-, and 8-second phases, respectively, after a five-second warm-up.

The five-second adaptive invocation is shown below. For stock, select `nats-stock`, use `-config stock`, and omit the environment flag. For fixed Off, keep `nats-final`, use `-config off`, and replace the environment flag with `-nocache`.

```sh
"$artifact/harness" -bin "$artifact/nats-final" -port 14337 -mport 18337 \
  -traffic pub -conns 4 -subs 1 -pool 512 -procs 4 -wchurn 500 -lchurn 500 \
  -phase 5s -dur 30s -warmup 5s -interval 1s -rate 200000 -probe 10 \
  -label upstream-comparison -rep 0 -config adaptive -env=NATS_SLC_POLICY=1 \
  -log "$artifact/adaptive-example.log"
```

All 16 top-level focused tests passed under the race detector, including the policy, opt-out, live delivery, and sublist race tests.

[Exact stock comparison invocations](/private/tmp/nats-part-b-final/commands.sh) · [Harness diff](/private/tmp/nats-part-b-final/harness.diff) · [Confirmation results](/private/tmp/nats-part-b-final/results.txt) · [Race-test output](/private/tmp/nats-part-b-final/tests.txt) · [Timing validation](/private/tmp/nats-timing/validation-summary.txt) · [Crossover results](/private/tmp/nats-crossover/summary.txt)
