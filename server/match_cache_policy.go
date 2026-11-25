package server

// Contract between the cache mechanisms (Part A) and the cache policy
// (Part B). Definitions and semantics are in doc/NATS_AB_INTERFACE.md.

// matchCacheMode is the maintenance mode of an account's shared match cache.
type matchCacheMode uint8

const (
	matchCacheOff     matchCacheMode = iota // shared cache bypassed
	matchCacheOnScan                        // stock caching; wildcard changes scan the cache
	matchCacheOnDense                       // caching with a dense index of cached subjects
	matchCacheOnTrie                        // caching with a token trie of cached subjects
)

// matchCacheCounters are cumulative over the life of a sublist, across mode
// changes. The policy computes deltas between snapshots.
type matchCacheCounters struct {
	Lookups, Hits, Stores uint64
	WildcardUpdates       uint64
	CandidatesChecked     uint64
	WildcardMatches       uint64
	Evictions             uint64

	// Write locks taken by subscription changes, stored misses, sweeps and
	// mode switches, and the nanoseconds they waited for the lock and held it.
	WriteLocks, WriteLockWait, WriteLockHeld uint64

	// Lookups and hits of the shadow cache, which follows one subject in 8
	// through a scaled-down cache while the cache is off; zero until it is
	// started by NATS_SLC_SHADOW or setMatchCacheShadow. Over an interval spent entirely with the cache
	// off, the estimated hit rate of the cache is
	// max(0, 1 - 8 * (ShadowLookups - ShadowHits) / Lookups).
	ShadowLookups, ShadowHits uint64
}

// matchCacheSnapshot is the state of one account matcher at a point in time.
type matchCacheSnapshot struct {
	Mode        matchCacheMode
	ModeVersion uint64
	Entries     int
	Counters    matchCacheCounters
}

// matchCacheShadowTarget is implemented by account matchers that can start
// and stop the shadow cache at runtime, so that a policy can sample while the
// cache is off only part of the time. It may be called with or without the
// sublist lock. It is separate from matchCachePolicyTarget so that existing
// implementations need not change.
type matchCacheShadowTarget interface {
	setMatchCacheShadow(on bool)
}

// matchCachePolicyTarget is implemented by the account matcher. Both methods
// take the sublist lock themselves and must be called without it.
type matchCachePolicyTarget interface {
	snapshotMatchCache() matchCacheSnapshot
	applyMatchCacheMode(next matchCacheMode) error
}
