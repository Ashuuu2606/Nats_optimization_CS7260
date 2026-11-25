# NATS cache interface agreement

**Part A:** Ashutosh (`part-a-mechanisms`) · **Part B:** Krteyu (`part-b-policy`)

**Initial contract for review.** Part A implements the shared cache mechanisms and safe transitions. Part B measures the workload and decides when to switch. This agreement covers the account's shared subject-match cache at the `64dda80` baseline. The connection-local cache and authorization checks stay in place.

## First milestone

| Mode | Behavior |
| --- | --- |
| `Off` | Bypass the shared cache. Lookups that reach the account matcher still use the subscription trie. |
| `OnScan` | Use stock shared caching. Wildcard subscription changes scan cached subjects for entries to update or invalidate. |
| `OnDense` | Shared caching with a dense index of the cached subjects. Wildcard changes scan the index instead of the cache map. |
| `OnTrie` | Shared caching with a token trie of the cached subjects. Wildcard changes visit only the subjects sharing their literal tokens. |

Switching between `OnScan`, `OnDense` and `OnTrie` keeps the cached results and only builds or drops the index. Building one holds the sublist write lock for about 55 us (dense) or 95 us (trie) with 1,024 cached subjects (`results/part-a/modes.txt` on `part-a-mechanisms`), so the controller should not switch on every interval. The indexes add a cost to every stored miss and save work on wildcard changes; `docs/part-a.md` on `part-a-mechanisms` gives the measured break-even rates.

All modes must be runnable with the controller disabled for fixed-mode tests and benchmarks. Adaptive `Off` must allow a later switch to `OnScan`; `no_sublist_cache: true` remains an explicit opt-out from adaptation.

## Interface

Proposed internal Go contract in package `server`:

```go
type matchCacheMode uint8

const (
    matchCacheOff matchCacheMode = iota
    matchCacheOnScan
    matchCacheOnDense
    matchCacheOnTrie
)

type matchCacheCounters struct {
    Lookups, Hits, Stores uint64
    WildcardUpdates      uint64
    CandidatesChecked    uint64
    WildcardMatches      uint64
    Evictions            uint64

    WriteLocks, WriteLockWait, WriteLockHeld uint64

    ShadowLookups, ShadowHits uint64
}

type matchCacheSnapshot struct {
    Mode        matchCacheMode
    ModeVersion uint64
    Entries     int
    Counters    matchCacheCounters
}

type matchCachePolicyTarget interface {
    snapshotMatchCache() matchCacheSnapshot
    applyMatchCacheMode(next matchCacheMode) error
}
```

- **`snapshotMatchCache()`** returns the active mode, mode version, current entry count, and cumulative counters for one account matcher. Part B reads it once per measurement interval.
- **`applyMatchCacheMode(next)`** applies the requested mode synchronously and owns the locking. A successful change advances the mode version. A request for the current mode is a no-op; a rejected request leaves the state intact.

The controller calls both methods without holding the sublist lock. It has no direct access to the cache map or index. Mode version is separate from subscription `genid`: switching modes alone does not change subscription membership.

| Counter | Definition |
| --- | --- |
| `Lookups` | Full `Match` / `MatchBytes` calls reaching the account matcher, including in `Off`. Excludes local hits, interest-only checks, and `matchNoLock`. |
| `Hits` | Those lookups that return a cached result, including a cached empty result. |
| `Stores` | New cache keys inserted by lookups. |
| `WildcardUpdates` | Successful wildcard subscription additions and removals, including batch removals and updates in `Off`. |
| `CandidatesChecked` | Cached subjects examined during wildcard cache maintenance. |
| `WildcardMatches` | Cached subjects that wildcard cache maintenance updated or invalidated, so a cost model can price work per matched subject. |
| `Evictions` | Entries removed for capacity or replacement. Excludes subscription invalidation and cache clears during switches. |
| `WriteLocks` | Sublist write locks taken by subscription changes, stored misses, sweeps and mode switches. |
| `WriteLockWait` | Nanoseconds those write locks waited to be acquired, behind readers or other writers; only contended locks wait. Readers waiting behind a writer are not counted. |
| `WriteLockHeld` | Estimated nanoseconds those write locks were held, from one lock in 64 on average timed and scaled up. Lookups outside the lock-free path wait while it is held, so the share of an interval spent held reflects contention that single-threaded costs miss. Reflects only subscription changes while the cache is off. |
| `ShadowLookups`, `ShadowHits` | While the cache is off and the shadow is started (`NATS_SLC_SHADOW=1` or `setMatchCacheShadow`), lookups and hits of a cache scaled down to follow one subject in 8. Over an interval spent entirely with the cache off (same `ModeVersion` at both ends), the estimated hit rate of the cache is max(0, 1 - 8 × (`ShadowLookups` - `ShadowHits`) / `Lookups`). It ignores admission, frequency-based eviction and invalidation by unsubscribes, so it is optimistic under unsubscribe churn. Zero until first started; cumulative after. |

A matcher that also implements `matchCacheShadowTarget` lets the policy start and stop the shadow cache with `setMatchCacheShadow(on)`, for example to sample one second in ten. The counts stay cumulative and stop moving once a stop has taken effect, so estimate only over intervals during which it ran throughout. A start empties it; skip the first interval after one, and restart it when switching the cache off so the sample holds no subjects from an earlier time off. It may be called with or without the sublist lock. It is a separate interface so existing implementations of `matchCachePolicyTarget` need not change.

Counters remain cumulative across switches. Part B computes deltas and excludes intervals that span a mode change when estimating steady-state costs. Use dedicated `Lookups` and `Hits` counters: the stock hit counter can include interest-only checks.

## What each part delivers

| Part | Deliverables for the first integration |
| --- | --- |
| **A: mechanisms** | Implement the two methods on the account matcher. Provide a way to obtain the real target and run each mode fixed, with exact test or benchmark commands. Own tests for equivalent matching across modes, concurrent switches, and sweeps left pending by a switch. |
| **B: policy** | Provide the mode and counter definitions, the controller loop, fake-target tests, and decision logs. Test interval deltas, rejected switches, hysteresis, and recovery from `Off`. Use fixed-mode benchmark measurements to calibrate costs. |

Part B can start immediately against a fake target. Live testing needs Part A's implementation and fixed-mode setup. An off cache reports no hits, so Part B will start with short `OnScan` probes to measure reuse, accounting for warm-up and switching costs. The first version needs no shadow-cache hooks.

On a switch, Part A must ensure an in-flight lookup cannot install a result into the wrong cache instance, and any deferred sweep must act only on its original cache instance. If matching and insertion use separate lock acquisitions, also check the subscription generation before storing. The trie remains authoritative, and results already returned to readers stay immutable.

## Follow-up experiments

- Evaluate admission control, indexed wildcard maintenance, and selective invalidation as fixed configurations before exposing them as controller choices.
- Test smaller sweep batches as a setting. At the baseline, crossing 1,024 entries schedules a sweep toward 256. Keep the trigger fixed and compare targets such as 256, 768, and 896. Measure sweep frequency, hit rate, tail latency, and throughput to see whether smaller batches help.

## Reviewing changes on the shared branch

Use `ab-interface` as the shared branch for this document, starting from `main`. Keep implementation work on the two development branches. Both owners review changes to the contract before relying on them. Each change should say what changed, who owns it, and how to verify it.

From a clean working tree, fetch and review changes to the agreement:

```sh
git switch part-a-mechanisms  # For Part B, use part-b-policy.
git fetch origin
git diff HEAD...origin/ab-interface -- NATS_AB_INTERFACE.md
```

Once reviewed, rebase your own development branch:

```sh
git rebase origin/ab-interface
```

Keep the shared branch history intact so both branches have a stable base. Coordinate with anyone using your development branch before rebasing published commits.
