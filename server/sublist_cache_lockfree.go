package server

import (
	"hash/maphash"
	"sync/atomic"
	"unsafe"
)

// lfCache mirrors Sublist.cache in an open-addressing table that lookups read
// without the sublist lock. Every write to the table happens under the sublist
// write lock, so it has a single writer and needs no compare-and-swap. A lookup
// that overlaps a write may see the entry before or after it; one that starts
// after the write's lock is released sees it.
type lfCache struct {
	seed maphash.Seed
	tab  atomic.Pointer[lfTable] // nil while the cache is off
	lfu  bool                    // count hits per entry and evict the least hit first
	_    [128]byte               // keeps what lookups read off lines others write

	n      int // live entries
	used   int // slots holding an entry or a tombstone
	bucket [freqMax + 1][]string
	_      [128]byte

	hits stripedCounter // lookups answered without the sublist lock
}

type lfTable struct {
	slots []atomic.Pointer[lfEntry]
	mask  uint64
}

type lfEntry struct {
	key  string
	r    atomic.Pointer[SublistResult]
	freq atomic.Uint32 // recent hits, saturating at freqMax; counted only under lfu
}

// lfTomb marks a deleted slot, so probes for keys placed after it continue.
var lfTomb = &lfEntry{}

// lfMinSlots is the size of an empty table. Tables grow as the cache fills,
// so a sublist that caches little stays small.
const lfMinSlots = 64

func newLFCache() *lfCache {
	c := &lfCache{seed: maphash.MakeSeed()}
	c.reset()
	return c
}

func newLFTable(slots int) *lfTable {
	return &lfTable{slots: make([]atomic.Pointer[lfEntry], slots), mask: uint64(slots - 1)}
}

func (c *lfCache) get(key string) (*SublistResult, bool) {
	t := c.tab.Load()
	if t == nil {
		return nil, false
	}
	for i := maphash.String(c.seed, key) & t.mask; ; i = (i + 1) & t.mask {
		e := t.slots[i].Load()
		if e == nil {
			return nil, false
		}
		if e != lfTomb && e.key == key {
			if c.lfu {
				if f := e.freq.Load(); f < freqMax {
					e.freq.CompareAndSwap(f, f+1)
				}
			}
			return e.r.Load(), true
		}
	}
}

// An entry's hit count starts at freqStart, so a new entry outranks those not
// hit lately, and saturates at freqMax, so a hot entry is written only a few
// times between sweeps. Each sweep halves the counts of the survivors.
const (
	freqStart = 1
	freqMax   = 3
)

// victims returns n cached subjects to evict, the least hit first. Each count
// is read once, so hits during the scan cannot select a subject twice.
// Assumes write lock is held and the cache is on.
func (c *lfCache) victims(n int) []string {
	if n == 0 {
		return nil
	}
	t := c.tab.Load()
	for f := range c.bucket {
		clear(c.bucket[f])
		c.bucket[f] = c.bucket[f][:0]
	}
	for i := range t.slots {
		if e := t.slots[i].Load(); e != nil && e != lfTomb {
			f := e.freq.Load()
			c.bucket[f] = append(c.bucket[f], e.key)
		}
	}
	keys := make([]string, 0, n)
	for _, b := range c.bucket {
		keys = append(keys, b[:min(len(b), n-len(keys))]...)
	}
	return keys
}

// set inserts or updates key. Assumes write lock is held and the cache is on.
func (c *lfCache) set(key string, r *SublistResult) {
	t := c.tab.Load()
	free := -1
	i := maphash.String(c.seed, key) & t.mask
	for ; ; i = (i + 1) & t.mask {
		e := t.slots[i].Load()
		if e == nil {
			break
		}
		if e == lfTomb {
			if free < 0 {
				free = int(i)
			}
		} else if e.key == key {
			e.r.Store(r)
			return
		}
	}
	e := &lfEntry{key: key}
	e.r.Store(r)
	e.freq.Store(freqStart)
	if free >= 0 {
		t.slots[free].Store(e)
	} else {
		t.slots[i].Store(e)
		c.used++
	}
	c.n++
	if 2*c.used > len(t.slots) {
		c.rehash(max(lfMinSlots, 4*c.n))
	}
}

// del removes key. Assumes write lock is held and the cache is on.
func (c *lfCache) del(key string) {
	t := c.tab.Load()
	for i := maphash.String(c.seed, key) & t.mask; ; i = (i + 1) & t.mask {
		e := t.slots[i].Load()
		if e == nil {
			return
		}
		if e != lfTomb && e.key == key {
			t.slots[i].Store(lfTomb)
			c.n--
			return
		}
	}
}

// rehash publishes a new table of at least the given size holding the live
// entries. The tables share entries, so a lookup still probing the old one
// sees later result updates but not later deletes.
func (c *lfCache) rehash(size int) {
	old, t := c.tab.Load(), newLFTable(lfSlots(size))
	for i := range old.slots {
		if e := old.slots[i].Load(); e != nil && e != lfTomb {
			c.place(t, e)
		}
	}
	c.used = c.n
	c.tab.Store(t)
}

// retain publishes a table holding only the entries whose subjects are still
// in m, after a sweep. It reuses their entries, halves their hit counts,
// clears tombstones, and sizes the table for a full cache, which the cache
// refills toward.
// Assumes write lock is held.
func (c *lfCache) retain(m map[string]*SublistResult) {
	old, t := c.tab.Load(), newLFTable(lfSlots(4*slCacheMax))
	for i := range old.slots {
		if e := old.slots[i].Load(); e != nil && e != lfTomb {
			if _, ok := m[e.key]; ok {
				if c.lfu {
					e.freq.Store(e.freq.Load() / 2)
				}
				c.place(t, e)
			}
		}
	}
	c.n, c.used = len(m), len(m)
	c.tab.Store(t)
}

func (c *lfCache) place(t *lfTable, e *lfEntry) {
	i := maphash.String(c.seed, e.key) & t.mask
	for t.slots[i].Load() != nil {
		i = (i + 1) & t.mask
	}
	t.slots[i].Store(e)
}

func lfSlots(n int) int {
	slots := lfMinSlots
	for slots < n {
		slots *= 2
	}
	return slots
}

// reset publishes an empty table. Assumes write lock is held.
func (c *lfCache) reset() {
	c.tab.Store(newLFTable(lfMinSlots))
	c.n, c.used = 0, 0
}

// off removes the table, so lookups fall through to the locked path.
func (c *lfCache) off() {
	c.tab.Store(nil)
	c.n, c.used = 0, 0
}

// stripedCounter is an exact counter that concurrent goroutines increment
// with little contention. Each increment picks a stripe from the address of a
// variable on the calling goroutine's stack, so a goroutine calling from the
// same place usually writes the same 128-byte stripe (the cache line size on
// Apple silicon), which then stays in one core's cache. Goroutines can share a
// stripe; a moved stack only switches stripes.
type stripedCounter [32]struct {
	n atomic.Uint64
	_ [120]byte
}

func (c *stripedCounter) add() {
	var x byte
	h := uint64(uintptr(unsafe.Pointer(&x))) * 0x9e3779b97f4a7c15
	c[h>>59].n.Add(1)
}

func (c *stripedCounter) load() uint64 {
	var n uint64
	for i := range c {
		n += c[i].n.Load()
	}
	return n
}
