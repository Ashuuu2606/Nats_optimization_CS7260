# Part A: cache mechanisms

Part A changes how the account sublist maintains and reads its subject-match cache (`server/sublist.go`, `server/sublist_cache.go`, `server/sublist_cache_index.go`, `server/sublist_cache_lockfree.go`, `server/sublist_cache_shadow.go`, `server/sublist_cache_calibrate.go`, and one condition in `server/client.go`). Every mechanism is off by default and selected by an environment variable, so with nothing set the server behaves as stock nats-server (its throughput can differ through the struct layout; see Baseline). The policy interface agreed with Part B is in [doc/NATS_AB_INTERFACE.md](../doc/NATS_AB_INTERFACE.md).

All numbers below are from `results/part-a/`, measured on an Apple M4 with Go 1.26.9, except pace_replication.txt, which recomputes them from Part C's PACE runs. Microbenchmarks of the sublist alone use ten runs each. The request/reply, write-lock, optimistic store, combined and ablation results run a server through Part C's harness, with three to nine interleaved repetitions as each file states. PACE's Xeon results are Part C's.

## Mechanisms

| Switch | Mechanism | Main cost |
| --- | --- | --- |
| `NATS_SLC_ADMIT=1` | Admission control | 8 KiB filter per cached sublist |
| `NATS_SLC_REBUILD=1` | Map rebuild after each sweep | Copy and allocation on every sweep |
| `NATS_SLC_INDEX=dense` | Cached subjects kept in a slice (starting mode `OnDense`) | 20 ns per stored miss |
| `NATS_SLC_INDEX=trie` | Cached subjects kept in a lazily expanded token trie (starting mode `OnTrie`) | 82 to 107 ns per stored miss |
| `NATS_SLC_SELRB=1` | Selective invalidation on small batch removals | One removal per subscription; falls back to stock for wildcards without an index |
| `NATS_SLC_SWEEP=n` | Entries left by a sweep (stock 256) | More frequent sweeps |
| `NATS_SLC_LOCKFREE=1` | Lock-free cache hits; clients skip their private cache while subscriptions change | 73 ns per stored miss, 13% on single-core hits |
| `NATS_SLC_EVICT=lfu` | Sweeps evict the least hit entries first (enables the lock-free mirror) | A few writes per hot entry between sweeps |
| `NATS_SLC_OPTSTORE=1` | Stored misses are matched under the read lock and only stored under the write lock | None measured; a result is dropped if subscriptions change during its match |
| `NATS_SLC_SHADOW=1` | While the cache is off, estimate the hit rate it would have | A hash per lookup while off, 13% on one core |

### Admission control

A subject is stored in the cache only on its second miss within a window of 8,192 first misses, tracked by a 64 Kbit lock-free filter (a TinyLFU doorkeeper). The admission decision is made before locking, so a rejected miss is matched under the read lock and not stored.

With 30 to 50% one-time subjects, as from reply inboxes and JetStream acks, admission cuts time per match by 28 to 36% on one goroutine and by 56 to 67% on two or four, i.e. 2.3x to 3.0x throughput. With no one-time subjects every match is a hit and the filter is never consulted. ([admission.txt](../results/part-a/admission.txt))

Reply subjects explain why caching halves request/reply on PACE's Xeon (Part C: 153k vs 294k requests/s without a cache), and admission removes the loss. Requesters answer requests from their private caches, which every subscription change in the account discards; Part C's correctness probe alone makes 200 changes/s. Requests then fall through to the shared cache, where unique reply subjects and the sweeps they trigger have displaced the service subjects. On the M4, only 12.5% of lookups hit and each miss is matched and stored under the write lock; the probe costs the cached builds 16 to 19% and no cache 2%, and a build that never discards private caches loses nothing to it. With admission, stores fall from 347k to 12k/s and the cache matches no cache. The loss grows with cores on PACE, to 0.52x at eight. ([reqrep.txt](../results/part-a/reqrep.txt))

With admission on, three upstream tests fail on cache statistics, not on match results, because they expect the first match to fill the cache: `TestSublistAddCacheHitRate`, `TestSublistHasInterest`, `TestSublistNumInterest`.

### Map rebuild after sweep

Go maps never release storage, so a cache that overflowed far past its limit before a sweep ran keeps that storage, and every full scan of it pays. With rebuild on, a sweep copies the survivors into a map sized for the cache limit.

After long one-time churn, a wildcard subscribe and unsubscribe on a full cache drops from 21.1 to 14.7 us, but every refill and sweep cycle costs 6.9 us and 53 KiB more. Rebuild pays off above roughly one wildcard change pair per sweep. ([rebuild.txt](../results/part-a/rebuild.txt))

### Cache indexes

Every wildcard subscribe or unsubscribe updates or invalidates the cached results it matches. Stock finds them by iterating the whole cache under the write lock. An index finds them directly, at a cost on every stored miss. After a sweep the index is rebuilt from the survivors; removing each evicted subject instead cost 81 rather than 20 ns per stored miss for dense (`results/part-a/index.txt` at commit 13d861ef).

- **dense** keeps the subjects in a slice with a position map. It is the constant-factor baseline.
- **trie** keeps them in a token trie that a wildcard follows literal token by literal token, fanning out at `*` and collecting a subtree at `>`. It expands lazily: a subject stays a single entry at the token where its path diverges from all others until a second subject continues with that token.
- **part** partitioned them by first token into dense indexes. It was removed after these measurements, as no case favored it.

| Wildcard change on a full cache | stock | dense | part | trie |
| --- | --- | --- | --- | --- |
| Matches no entry | 13.9 us | 4.85 us | 0.28 us | 0.28 us |
| 24 matches, shared first token | 30.4 us | 19.6 us | 20.2 us | 9.0 us |
| 24 matches, leading `*` | 27.1 us | 17.2 us | 17.6 us | 9.0 us |
| 24 matches, varied first tokens | 21.1 us | 12.5 us | 8.6 us | 9.1 us |
| Cost per stored miss, shared / varied first tokens | 148 / 150 ns | 168 / 170 ns | 231 / 352 ns | 255 / 232 ns |

The trie is the only index that helps when cached subjects share a first token, which is common (`$JS.ACK`, `_INBOX`), and it handles a leading `*` as well as a literal first token, so no fallback to a flat scan was needed. Partitioning has no case where it clearly wins: it is no better than dense when first tokens are shared, at most 5% faster than the trie when they vary, and the costliest on misses with varied first tokens. Lazy expansion halved the trie's cost on misses with varied first tokens, from 447 to 232 ns, at 4% more on misses sharing a deep prefix and 9 to 13% more on wildcard updates with matches. The lazy trie first kept subjects that end at a token together with those that continue past it, so a `*` followed by another token checked every subject under the prefix: with 1,024 two-token subjects under one prefix, as old-style reply inboxes are, a non-matching wildcard change cost 19.2 us, more than the dense index. Keeping the two apart brought it to 0.52 us ([trie_ends.txt](../results/part-a/trie_ends.txt)). From the 24-match, shared-first-token row, dense beats stock above roughly one wildcard change pair per 540 stored misses, and the trie beats dense above roughly one per 120. ([index.txt](../results/part-a/index.txt), [trie_lazy.txt](../results/part-a/trie_lazy.txt))

### Selective invalidation

Stock `RemoveBatch`, called when a client disconnects, drops the whole cache. With `NATS_SLC_SELRB=1`, a batch of at most 16 subscriptions is removed through the regular remove path, invalidating only the entries it affects. Without an index a wildcard in the batch would scan the whole cache, so such a batch still drops it; since nearly every client has an inbox wildcard, the mechanism is effective together with an index.

With the trie, a disconnect followed by 16 or 256 lookups costs 1.7 vs 4.0 us (2.3x) and 3.8 vs 41.2 us (10.9x) against stock. Whether scanning without an index would pay depends on how much of the cache is reused before the next disconnect, which a policy can estimate from the hit rate. ([disconnect.txt](../results/part-a/disconnect.txt))

### Sweep target

Under Zipf lookups over 4,096 subjects, raising the sweep target from 256 to 896 lifts the hit rate from 78.4% to 80.8% at 13% more time per lookup; 512 gains one point at no measurable cost. An ideal cache of 1,024 entries would hit 89.6%; frequency-based eviction (below) closes about a third of that gap. ([sweep.txt](../results/part-a/sweep.txt))

### Lock-free read path

Every stock cache hit takes the sublist read lock and increments two shared counters. Those cache lines move between cores on every lookup, so hits get slower as cores are added: 8.6 ns on one core, 54 ns on two, 62 ns on four and 114 ns on eight, i.e. four cores give 7x less hit throughput than one.

With `NATS_SLC_LOCKFREE=1` the cache is mirrored in an open-addressing table that lookups probe without the lock. All writes already happen under the write lock, so the table has a single writer; a lookup that starts after a write's lock is released sees it. Hits are counted in a striped counter whose stripe comes from the calling goroutine's stack address, so counts stay exact with little contention. Hits cost 9.7, 5.0, 3.0 and 2.3 ns at one, two, four and eight cores: 11x, 21x and 48x stock from two cores up, and 13% slower on one. Each stored miss costs 73 ns more. ([lockfree.txt](../results/part-a/lockfree.txt))

Each client also keeps a private result cache that is discarded whenever any subscription in the account changes; routes, gateways and leaf nodes keep their own and are unchanged. With the mirror on, a client instead matches against the shared cache after a change and rebuilds its private cache only after 1,024 messages without one (untuned). Through a running server with four publishers:

| Subscribers | Churn (subscribe and unsubscribe pairs/s) | stock | lockfree |
| --- | --- | --- | --- |
| 0 | 0 | 14.1 Mmsgs/s | 40.9 Mmsgs/s |
| 0 | 10,000 | 10.0 | 35.1 |
| 1 | 10,000 | 2.77 | 3.24 |
| 8 | 0 | 6.10 | 6.04 |
| 8 | 10,000 | 4.41 | 5.71 |

Without subscribers every message reaches the shared sublist, because private caches never store empty results, and ingestion is bound by matching. With subscribers delivery bounds throughput, and the gain appears under churn. ([server_churn.txt](../results/part-a/server_churn.txt)) Under churn that gain matches what discarding private caches costs: through Part C's harness, with 8 subscribers and unrelated churn, a build that never discards them is 23% faster and the lock-free path 24%. In request/reply the lock-free path does not help, because the mirror misses for the reasons given under admission control. ([reqrep.txt](../results/part-a/reqrep.txt))

### Optimistic store

Stock takes the write lock before matching a miss it will store, so every lookup outside the lock-free mirror waits for the whole trie match. With `NATS_SLC_OPTSTORE=1` a miss keeps the read lock it checked the cache under, matches under it, and takes the write lock only to store the result, which is dropped if a subscription changed in between; a miss still takes at most two lock rounds. Through Part C's harness this halves the time a stored miss holds the write lock in request/reply and is 29% faster with 8 subscribers and matching wildcard churn, 1 to 9% faster in request/reply, and 1 to 7% faster with one-time subjects; no workload was slower in the median, though gains of 1 to 2% are within noise. A first version that took the read lock again to match was 5% slower with one-time subjects. ([optstore.txt](../results/part-a/optstore.txt))

With every other mechanism on (admission, trie, selective invalidation, lock-free), optimistic store adds 0 to 4%, since lookups answered by the lock-free mirror do not wait for the write lock. That combination, against no cache in the same binary, is 3.8x faster without subscribers, 1.5x with subscribers under literal churn, 1.2x under matching wildcard churn, equal in request/reply and 9% slower (5% with optimistic store) with half the subjects used once. ([combined.txt](../results/part-a/combined.txt)) On PACE's Xeon, with optimistic store, it is faster than no cache in 32 of 71 workload and placement combinations, within 2% in 26 and slower in 13: up to 7.4x faster without subscribers on 16 connections, and up to 3.4x slower with pools of 16,384 subjects, where admission lets through misses that churn the cache. Optimistic store is within 2% there except for three workloads, which it speeds up by about 5%. ([pace_replication.txt](../results/part-a/pace_replication.txt))

Removing one mechanism at a time from that combination shows where its gain comes from. The lock-free path is the largest single contributor (without it, 57% less throughput without subscribers and 71% less under matching wildcard churn, far below no cache); admission limits the harm from unique subjects (without it, 28% less in request/reply and 67% less with half the subjects used once; with it, within 4% of no cache); the trie matters only under matching wildcard churn (13%); optimistic store adds about 5% with one-time subjects and is within noise elsewhere; selective invalidation needs client disconnects, which these workloads lack. ([ablation.txt](../results/part-a/ablation.txt))

### Frequency-based eviction

With `NATS_SLC_EVICT=lfu` each mirror entry counts its hits up to three, starting at one, and a sweep evicts the least hit entries first and halves the survivors' counts. Under Zipf lookups the hit rate rises from 78.3 to 81.8% at the stock sweep target and from 80.3 to 83.3% at 768 (random eviction measured 78.3% here and 78.4% in the separate sweep run), by similar margins when popularity shifts, and lookups get 3 to 12% faster. The starting count, cap and halving were chosen in short trial runs that are not recorded. ([eviction.txt](../results/part-a/eviction.txt))

## Policy interface

`Sublist` implements `matchCachePolicyTarget` from `server/match_cache_policy.go`: `snapshotMatchCache` returns the mode, mode version, entry count and cumulative counters, and `applyMatchCacheMode` switches at runtime between `Off`, `OnScan`, `OnDense` and `OnTrie`. Switching between the three caching modes keeps the cached results and only builds or drops the index, which holds the write lock for about 55 us (dense) or 95 us (trie) with 1,024 cached subjects; switching off drops the cache. ([modes.txt](../results/part-a/modes.txt)) A lookup or sweep that spans a switch is discarded through the mode version. `Lookups` and `Hits` are derived from the stock counters, with match hits counted apart from interest-check hits, so the match path gained no atomic operations.

The measurements above suggest what a policy can choose: no index, dense or trie from the ratio of wildcard changes to stored misses; rebuild from wildcard changes per sweep; selective invalidation when an index is on; the lock-free path on machines with several cores once hits outnumber stored misses. Admission lowers the number of stored misses and so the cost of any index and of the lock-free mirror. `CandidatesChecked` counts the entries a full scan examines even with an index, so a policy can estimate scan cost independently of the index in use.

For a cost model, `calibrateMatchCache` measures on the running host, for each mode, the cost of a hit, a stored miss, a rejected miss, a wildcard change on a full cache plus its cost per matched subject, and entering the mode. It interleaves the modes over three rounds after a discarded warm-up round and takes about a tenth of a second. Its costs are single-threaded overheads on a small sublist, to compare modes with each other; they exclude lock contention between cores and the matching cost of a large account. With the snapshot's interval deltas, a mode's cost is roughly `Hits` × Hit + `Stores` × Store + (`Lookups` − `Hits` − `Stores`) × Reject + `WildcardUpdates` × WildcardBase + `WildcardMatches` × WildcardPerMatch. `WildcardMatches` counts the cached subjects that wildcard changes updated or invalidated. WildcardBase is measured on a full cache; for scans it grows with the cache, which `CandidatesChecked` tracks, so it should be scaled by the cache's fill rather than taken whole.

Those costs miss contention between cores. `WriteLocks`, `WriteLockWait` and `WriteLockHeld` count the sublist write locks taken by subscription changes, stored misses, sweeps and mode switches, the nanoseconds contended ones waited, and an estimate of the nanoseconds all were held: one lock in 64 on average, at random gaps, is timed while held and the total scaled up, which keeps the overhead below measurement noise. Across ten workloads through Part C's harness, comparing the same binary with and without the cache, the share of time the write lock is held ranks the workloads by the cache's gain or loss (Spearman -0.96); the hit rate ranks them weakly (+0.57). With matching wildcard churn the cache answers 84% of lookups and is 3.6x slower than no cache, holding the lock 29% of the time; in request/reply without the probe it answers none and loses 6%. With the cache off the counters only see subscription changes, so they cannot tell a policy when to switch it back on. ([locks.txt](../results/part-a/locks.txt)) On PACE's Xeon, over 71 workload and placement combinations from Part C's second run, held time ranks them about as well (-0.78), but so does the hit rate (+0.79): both separate publishing from request/reply, and within request/reply neither ranks the workloads. Held time is a signal to read next to the hit rate, not instead of it. ([pace_replication.txt](../results/part-a/pace_replication.txt))

For that, `NATS_SLC_SHADOW=1` follows one subject in 8, chosen by hash, through a cache scaled down by the same rate while the real cache is off, and reports `ShadowLookups` and `ShadowHits`. The estimated hit rate of the real cache is 1 - 8 × (shadow misses) / lookups: scaling the sample's misses, rather than taking its own hit rate, removes the error from whether the hottest subjects fall in the sample, as in SHARDS. Over twelve workloads and ten samples each, the median error is about 4 points or less; the worst of ten samples is 3.5 points under Zipf and 12.5 elsewhere, except just under the cache's limit, where a sample can hold too many subjects and read far too low. The shadow models neither admission, frequency-based eviction nor invalidation by unsubscribes, so it is optimistic under unsubscribe churn, and the estimate should be clamped at zero. It costs 13% per lookup on one core while the cache is off and no slowdown on four or eight (-0.6%, -1.8%). A policy can also start and stop it at runtime through `setMatchCacheShadow` (interface `matchCacheShadowTarget`), so that it samples only part of the time; it starts empty, so the first interval after a start should be skipped, it should be restarted when the cache is switched off, and its counts stop moving while it is stopped. ([shadow.txt](../results/part-a/shadow.txt))

The same counters appear in `/subsz`, summed over accounts, and per account in `/accountz`, as `num_lookups`, `num_hits`, `num_stores`, `num_wildcard_updates`, `num_candidates_checked`, `num_wildcard_matches`, `num_evictions`, `num_write_locks`, `write_lock_wait_ns` and `write_lock_held_ns`. The hit rate should be taken as `num_hits / num_lookups`: the stock `cache_hit_rate` divides hits from both `Match` and interest checks (`HasInterest`, `NumInterest`) by `Match` calls only, so it can exceed one, in stock as well, on interest-heavy workloads such as JetStream.

## Baseline

Part A enlarges the `Sublist` struct, which moves it to a different allocation size class and changes how its lock and counters fall on cache lines. With no subscribers, where every message takes the shared read lock, Part A with all switches off is 11 to 14% faster than stock; padding only stock's struct to the same size closes about three quarters of the gap, so the difference is mostly layout rather than code. Mechanisms should therefore be compared against Part A with all switches off. ([layout.txt](../results/part-a/layout.txt))

## Findings in stock nats-server

- `NumInterest`, and through it `Account.Interest`, returns different counts for the same subject depending on whether it is cached: on a miss it stops at the first matching level of the trie (subscriptions `foo.>` and `foo.bar`: 1 uncached, 2 cached). This is still present upstream; most callers only test for zero, but Raft's `SufficientInterest` compares the count with a quorum.
- Inserting a weighted remote queue subscription into a subject that is already cached added it once, while an uncached match added it once per unit of weight. Upstream fixed this after our base commit (89c01e76).
- Several fixes upstream since our base change how a wildcard character inside a token is matched; the indexes follow the base's matching rules and would need rechecking after a rebase.

## Testing

`server/sublist_cache_test.go` and `server/sublist_cache_server_test.go`:

Tests run under a set of switch configurations that covers stock, every switch on, each switch on alone, and every pair of settings of any two switches (12 configurations instead of 384 combinations).

- **Differential:** 200,000 random operations, checking every match against an uncached sublist, and the index and the lock-free mirror against the cache.
- **Index:** each index driven directly over prefix-heavy subjects and checked structurally after every operation.
- **Concurrency:** stale results under concurrent subscription changes and batch removals, stability under wildcard churn, and mode switches during sweeps with counters that must never decrease.
- **Server:** deliveries through a running server follow subscription changes while clients skip and after they rebuild their private caches.
- **Optimistic store:** cached results must include a covering wildcard exactly while it is subscribed, under concurrent stores, alone and with the trie, the lock-free mirror and admission; invalid subjects must release the lock.
- **Shadow cache:** the mean estimate of four samples against a running cache on four workloads, and starting and stopping it while lookups run.
- **Unit tests** for counters, write-lock counts and the timing of blocked and held locks, mode switches, pending sweeps, admission, rebuild, selective removal, the sweep target and eviction order, including victims chosen during concurrent hits.

```sh
go test ./server/ -race -run 'TestSublist|TestCache' -count=1
GOTOOLCHAIN=go1.26.9 go test ./server/ -run XXX -bench 'BenchmarkCache' -benchmem -count=10
```
