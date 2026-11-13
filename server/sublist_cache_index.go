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

// partIndex partitions the cached subjects by first token into dense indexes,
// so a wildcard with a literal first token scans only its partition.
type partIndex struct {
	parts map[string]*denseIndex
	n     int
	hits  []string
}

func newPartIndex() *partIndex {
	return &partIndex{parts: make(map[string]*denseIndex)}
}

func firstToken(subject string) string {
	tok, _, _ := strings.Cut(subject, tsep)
	return tok
}

func (p *partIndex) insert(subject string) {
	tok := firstToken(subject)
	d := p.parts[tok]
	if d == nil {
		d = newDenseIndex()
		p.parts[tok] = d
	}
	d.insert(subject)
	p.n++
}

func (p *partIndex) remove(subject string) {
	tok := firstToken(subject)
	d := p.parts[tok]
	if d == nil {
		return
	}
	n := d.size()
	d.remove(subject)
	if d.size() < n {
		p.n--
		if d.size() == 0 {
			delete(p.parts, tok)
		}
	}
}

func (p *partIndex) match(pattern string) []string {
	if tok := firstToken(pattern); tok != pwcs && tok != fwcs {
		if d := p.parts[tok]; d != nil {
			return d.match(pattern)
		}
		return nil
	}
	clear(p.hits)
	p.hits = p.hits[:0]
	for _, d := range p.parts {
		p.hits = append(p.hits, d.match(pattern)...)
	}
	return p.hits
}

func (p *partIndex) size() int { return p.n }

func (p *partIndex) reset() {
	p.parts = make(map[string]*denseIndex)
	p.n = 0
	clear(p.hits)
}

// trieIndex stores the cached subjects in a token trie, so a wildcard follows
// its literal tokens and fans out only at its wildcards. The trie expands
// lazily: a subject is kept as a tail at the first token where its path
// diverges from every other subject, and that token becomes a node only when
// a second subject continues with it. Nodes are not collapsed on removal.
type trieIndex struct {
	root *trieNode
	n    int
	hits []string
}

func newTrieIndex() *trieIndex {
	return &trieIndex{root: &trieNode{}}
}

type trieNode struct {
	kids  map[string]*trieNode // tokens expanded into nodes, never also in tails
	tails map[string]string    // tokens continued by a single subject
	key   string               // the subject ending at this node, if any
}

func (t *trieIndex) insert(subject string) {
	t.n++
	n, rest := t.root, subject
	for {
		tok, r, more := strings.Cut(rest, tsep)
		k := n.kids[tok]
		if k == nil {
			other, shared := n.tails[tok]
			if !shared {
				if n.tails == nil {
					n.tails = make(map[string]string)
				}
				n.tails[tok] = subject
				return
			}
			// Both subjects continue with tok, so it needs a node. The two
			// share every byte up to the end of tok.
			delete(n.tails, tok)
			k = &trieNode{}
			if n.kids == nil {
				n.kids = make(map[string]*trieNode)
			}
			n.kids[tok] = k
			if end := len(subject) - len(rest) + len(tok); end == len(other) {
				k.key = other
			} else {
				k.tails = map[string]string{firstToken(other[end+1:]): other}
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
	if other, ok := n.tails[tok]; ok {
		if other != subject {
			return false
		}
		delete(n.tails, tok)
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
	if k.key == "" && len(k.kids) == 0 && len(k.tails) == 0 {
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
	switch tok {
	case fwcs: // only valid as the last token; Insert rejects others
		t.below(n)
	case pwcs:
		for _, subject := range n.tails {
			if matchLiteral(subject, pattern) {
				t.hits = append(t.hits, subject)
			}
		}
		for _, k := range n.kids {
			t.next(k, pattern, rest, more)
		}
	default:
		if subject, ok := n.tails[tok]; ok {
			if matchLiteral(subject, pattern) {
				t.hits = append(t.hits, subject)
			}
		} else if k := n.kids[tok]; k != nil {
			t.next(k, pattern, rest, more)
		}
	}
}

func (t *trieIndex) next(k *trieNode, pattern, rest string, more bool) {
	if more {
		t.walk(k, pattern, rest)
	} else if k.key != "" {
		t.hits = append(t.hits, k.key)
	}
}

// below collects every subject with at least one token below n.
func (t *trieIndex) below(n *trieNode) {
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
