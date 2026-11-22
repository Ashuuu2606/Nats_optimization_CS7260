package server

import "strings"

// denseIndex keeps the cached subjects in a slice, so a wildcard change scans
// the slice instead of iterating the map. pos maps each subject to its slot
// for swap-delete.
type denseIndex struct {
	keys []string
	pos  map[string]int
	hits []string
}

func (d *denseIndex) insert(subject string) {
	d.pos[subject] = len(d.keys)
	d.keys = append(d.keys, subject)
}

func (d *denseIndex) remove(subject string) {
	i, ok := d.pos[subject]
	if !ok {
		return
	}
	last := len(d.keys) - 1
	d.keys[i] = d.keys[last]
	d.pos[d.keys[i]] = i
	d.keys[last] = ""
	d.keys = d.keys[:last]
	delete(d.pos, subject)
}

func (d *denseIndex) match(pattern string) []string {
	clear(d.hits)
	d.hits = d.hits[:0]
	for _, k := range d.keys {
		if matchLiteral(k, pattern) {
			d.hits = append(d.hits, k)
		}
	}
	return d.hits
}

func (d *denseIndex) size() int { return len(d.keys) }

// reset keeps the storage of keys and pos. pos is never iterated, so unlike
// the cache map its peak size adds no cost to scans.
func (d *denseIndex) reset() {
	clear(d.keys)
	d.keys = d.keys[:0]
	clear(d.pos)
	clear(d.hits)
}

func newDenseIndex() *denseIndex {
	return &denseIndex{pos: make(map[string]int)}
}

func firstToken(subject string) string {
	tok, _, _ := strings.Cut(subject, tsep)
	return tok
}

// trieIndex stores the cached subjects in a token trie, so a wildcard follows
// its literal tokens and fans out only at its wildcards. The trie expands
// lazily: a subject is kept as an end or a tail at the first token where its
// path diverges from every other subject, and that token becomes a node only
// when a second subject needs it. Ends and tails are kept apart so that a
// wildcard skips the subjects that cannot have its remaining tokens. Nodes
// are not collapsed on removal.
type trieIndex struct {
	root *trieNode
	n    int
	hits []string
}

func newTrieIndex() *trieIndex {
	return &trieIndex{root: &trieNode{}}
}

// A token is in at most one of a node's kids, ends and tails.
type trieNode struct {
	kids  map[string]*trieNode // tokens expanded into nodes
	ends  map[string]string    // tokens a single subject ends with
	tails map[string]string    // tokens a single subject continues past
	key   string               // the subject ending at this node, if any
}

func (n *trieNode) put(tok, subject string, more bool) {
	m := &n.ends
	if more {
		m = &n.tails
	}
	if *m == nil {
		*m = make(map[string]string)
	}
	(*m)[tok] = subject
}

func (t *trieIndex) insert(subject string) {
	t.n++
	n, rest := t.root, subject
	for {
		tok, r, more := strings.Cut(rest, tsep)
		k := n.kids[tok]
		if k == nil {
			other, ended := n.ends[tok]
			if !ended {
				var continued bool
				if other, continued = n.tails[tok]; !continued {
					n.put(tok, subject, more)
					return
				}
			}
			// Both subjects use tok, so it needs a node. The two share every
			// byte up to the end of tok.
			delete(n.ends, tok)
			delete(n.tails, tok)
			k = &trieNode{}
			if n.kids == nil {
				n.kids = make(map[string]*trieNode)
			}
			n.kids[tok] = k
			if ended {
				k.key = other
			} else {
				next, _, more := strings.Cut(other[len(subject)-len(rest)+len(tok)+1:], tsep)
				k.put(next, other, more)
			}
		}
		if !more {
			k.key = subject
			return
		}
		n, rest = k, r
	}
}

func (t *trieIndex) remove(subject string) {
	if t.unlink(t.root, subject, subject) {
		t.n--
	}
}

// unlink removes subject, whose remaining tokens below n are rest, and prunes
// nodes left empty. It reports whether the subject was present.
func (t *trieIndex) unlink(n *trieNode, subject, rest string) bool {
	tok, rest, more := strings.Cut(rest, tsep)
	m := n.ends
	if more {
		m = n.tails
	}
	if other, ok := m[tok]; ok {
		if other != subject {
			return false
		}
		delete(m, tok)
		return true
	}
	k := n.kids[tok]
	switch {
	case k == nil:
		return false
	case more:
		if !t.unlink(k, subject, rest) {
			return false
		}
	case k.key != subject:
		return false
	default:
		k.key = ""
	}
	if k.key == "" && len(k.kids) == 0 && len(k.ends) == 0 && len(k.tails) == 0 {
		delete(n.kids, tok)
	}
	return true
}

func (t *trieIndex) match(pattern string) []string {
	clear(t.hits)
	t.hits = t.hits[:0]
	t.walk(t.root, pattern, pattern)
	return t.hits
}

// walk collects the matches below n, where rest is what remains of pattern.
// Tails are checked against the whole pattern.
func (t *trieIndex) walk(n *trieNode, pattern, rest string) {
	tok, rest, more := strings.Cut(rest, tsep)
	switch {
	case tok == fwcs: // only valid as the last token; Insert rejects others
		t.below(n)
	case tok == pwcs && more:
		for _, subject := range n.tails {
			if matchLiteral(subject, pattern) {
				t.hits = append(t.hits, subject)
			}
		}
		for _, k := range n.kids {
			t.walk(k, pattern, rest)
		}
	case tok == pwcs:
		for _, subject := range n.ends {
			t.hits = append(t.hits, subject)
		}
		for _, k := range n.kids {
			if k.key != "" {
				t.hits = append(t.hits, k.key)
			}
		}
	case more:
		if subject, ok := n.tails[tok]; ok {
			if matchLiteral(subject, pattern) {
				t.hits = append(t.hits, subject)
			}
		} else if k := n.kids[tok]; k != nil {
			t.walk(k, pattern, rest)
		}
	default:
		if subject, ok := n.ends[tok]; ok {
			t.hits = append(t.hits, subject)
		} else if k := n.kids[tok]; k != nil && k.key != "" {
			t.hits = append(t.hits, k.key)
		}
	}
}

// below collects every subject with at least one token below n.
func (t *trieIndex) below(n *trieNode) {
	for _, subject := range n.ends {
		t.hits = append(t.hits, subject)
	}
	for _, subject := range n.tails {
		t.hits = append(t.hits, subject)
	}
	for _, k := range n.kids {
		if k.key != "" {
			t.hits = append(t.hits, k.key)
		}
		t.below(k)
	}
}

func (t *trieIndex) size() int { return t.n }

func (t *trieIndex) reset() {
	t.root = &trieNode{}
	t.n = 0
	clear(t.hits)
}
