package server

import "sync/atomic"

// cacheIndex indexes the literal subjects held in Sublist.cache so that a
// wildcard insert or remove can find the affected entries without scanning
// the whole cache. Implementations are accessed under the sublist write lock.
//
//nolint:unused // Agreed interface; implemented by the cache indexes.
type cacheIndex interface {
	insert(subject string)
	remove(subject string)
	// match calls fn for every indexed subject that pattern matches.
	match(pattern string, fn func(subject string))
	size() int
}

// cacheStats are cumulative cache maintenance counters, sampled by the cache
// policy at each epoch. Plain fields are written under the sublist write lock.
type cacheStats struct {
	stores          uint64        // results stored in the cache
	evictions       uint64        // entries dropped by reduceCacheCount
	wildcardUpdates uint64        // wildcard inserts and removes applied to the cache
	entriesScanned  uint64        // cache size summed over wildcard updates, i.e. the cost of a full scan
	admitRejects    atomic.Uint64 // misses not admitted to the cache
}
