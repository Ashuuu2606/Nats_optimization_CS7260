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
// its literal tokens and fans out only at its wildcards. The last token of
// each subject is a leaf holding the subject rather than a node, which saves
// an allocation per insert.
type trieIndex struct {
	root *trieNode
	n    int
	hits []string
}

type trieNode struct {
	kids   map[string]*trieNode // subjects continuing past this token
	leaves map[string]string    // subjects ending with this token
}

func (t *trieIndex) insert(subject string) {
	n := t.root
	rest := subject
	for {
		tok, r, more := strings.Cut(rest, tsep)
		if !more {
			if n.leaves == nil {
				n.leaves = make(map[string]string)
			}
			n.leaves[tok] = subject
			t.n++
			return
		}
		k := n.kids[tok]
		if k == nil {
			if n.kids == nil {
				n.kids = make(map[string]*trieNode)
			}
			k = &trieNode{}
			n.kids[tok] = k
		}
		n, rest = k, r
	}
}

func (t *trieIndex) remove(subject string) {
	if t.unlink(t.root, subject) {
		t.n--
	}
}

// unlink removes the subject below n and prunes nodes left empty. It reports
// whether the subject was present.
func (t *trieIndex) unlink(n *trieNode, rest string) bool {
	tok, rest, more := strings.Cut(rest, tsep)
	if !more {
		if _, ok := n.leaves[tok]; !ok {
			return false
		}
		delete(n.leaves, tok)
		return true
	}
	k := n.kids[tok]
	if k == nil || !t.unlink(k, rest) {
		return false
	}
	if len(k.kids) == 0 && len(k.leaves) == 0 {
		delete(n.kids, tok)
	}
	return true
}

func (t *trieIndex) match(pattern string) []string {
	clear(t.hits)
	t.hits = t.hits[:0]
	t.walk(t.root, pattern)
	return t.hits
}

func (t *trieIndex) walk(n *trieNode, pattern string) {
	tok, rest, more := strings.Cut(pattern, tsep)
	switch {
	case tok == fwcs: // only valid as the last token; Insert rejects others
		t.all(n)
	case tok == pwcs && more:
		for _, k := range n.kids {
			t.walk(k, rest)
		}
	case tok == pwcs:
		for _, subject := range n.leaves {
			t.hits = append(t.hits, subject)
		}
	case more:
		if k := n.kids[tok]; k != nil {
			t.walk(k, rest)
		}
	default:
		if subject, ok := n.leaves[tok]; ok {
			t.hits = append(t.hits, subject)
		}
	}
}

func (t *trieIndex) all(n *trieNode) {
	for _, subject := range n.leaves {
		t.hits = append(t.hits, subject)
	}
	for _, k := range n.kids {
		t.all(k)
	}
}

func (t *trieIndex) size() int { return t.n }

func (t *trieIndex) reset() {
	t.root = &trieNode{}
	t.n = 0
	clear(t.hits)
}
