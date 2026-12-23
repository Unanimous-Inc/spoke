// Package pat holds the matching engines grep is built on.
//
// Two engines, kept apart on purpose: a literal matcher that runs at memchr
// speed (bytes.Index over a whole buffer, with a Boyer-Moore-Horspool skip
// table when case folding is on), and a regular-expression matcher that
// accelerates on the expression's required literal prefix and only runs the
// engine on the line that could contain a match.
package pat

import (
	"bytes"
	"encoding/binary"
)

// Matcher finds non-overlapping matches in a buffer. Index returns the bounds
// of the first match at or after pos, or -1, -1 when there is none.
type Matcher interface {
	Index(b []byte, pos int) (start, end int)
	// Empty reports whether the pattern can match the empty string.
	Empty() bool
}

// Literal matches one or more fixed strings.
type Literal struct {
	pat  []byte // single pattern
	ac   *ac    // more than one pattern
	fold bool
	empt bool
	skip [256]int // Boyer-Moore-Horspool shift for the single-pattern path
}

// NewLiteral builds a matcher over the given fixed strings. Duplicates are
// harmless: the first match wins.
func NewLiteral(pats [][]byte, fold bool) *Literal {
	uniq := pats[:0:0]
	seen := make(map[string]bool, len(pats))
	for _, p := range pats {
		if seen[string(p)] {
			continue
		}
		seen[string(p)] = true
		uniq = append(uniq, p)
	}
	l := &Literal{fold: fold}
	for _, p := range uniq {
		if len(p) == 0 {
			l.empt = true
		}
	}
	switch len(uniq) {
	case 0:
		l.empt = true
	case 1:
		l.pat = uniq[0]
		l.buildSkip()
	default:
		l.ac = newAC(uniq, fold)
	}
	return l
}

// buildSkip fills the Horspool shift table: on a mismatch the window moves to
// the next position where the pattern's last byte can line up.
func (l *Literal) buildSkip() {
	m := len(l.pat)
	for i := range l.skip {
		l.skip[i] = m
	}
	for i := 0; i < m-1; i++ {
		c := l.pat[i]
		if l.fold {
			l.skip[lower(c)] = m - 1 - i
			l.skip[upper(c)] = m - 1 - i
		} else {
			l.skip[c] = m - 1 - i
		}
	}
}

// Empty reports whether any pattern matches the empty string.
func (l *Literal) Empty() bool { return l.empt }

// Index returns the first literal match at or after pos.
func (l *Literal) Index(b []byte, pos int) (int, int) {
	if pos > len(b) {
		return -1, -1
	}
	if l.ac != nil {
		s, e := l.ac.index(b, pos)
		return s, e
	}
	p := l.pat
	if len(p) == 0 {
		return pos, pos
	}
	if len(p) > len(b)-pos {
		return -1, -1
	}
	if l.fold {
		i := indexFold(b[pos:], p)
		if i < 0 {
			return -1, -1
		}
		return pos + i, pos + i + len(p)
	}
	m := len(p)
	if pos+m > len(b) {
		return -1, -1
	}
	if m == 1 {
		i := Memchr(b[pos:], p[0])
		if i < 0 {
			return -1, -1
		}
		return pos + i, pos + i + 1
	}
	last := p[m-1]
	i := pos
	for i+m <= len(b) {
		c := b[i+m-1]
		if c == last && bytes.Equal(b[i:i+m-1], p[:m-1]) {
			return i, i + m
		}
		i += l.skip[c]
	}
	return -1, -1
}

func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func upper(c byte) byte {
	if 'a' <= c && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}

// indexFold is Boyer-Moore-Horspool over ASCII-folded bytes. It returns the
// index of the first case-insensitive occurrence of pat in b.
func indexFold(b, pat []byte) int {
	n := len(pat)
	if n == 0 {
		return 0
	}
	if n > len(b) {
		return -1
	}
	var skip [256]int
	for i := range skip {
		skip[i] = n
	}
	for i := 0; i < n-1; i++ {
		c := pat[i]
		skip[lower(c)] = n - 1 - i
		skip[upper(c)] = n - 1 - i
	}
	last := lower(pat[n-1])
	i := 0
	for i <= len(b)-n {
		if lower(b[i+n-1]) == last {
			j := n - 1
			for j >= 0 && lower(b[i+j]) == lower(pat[j]) {
				j--
			}
			if j < 0 {
				return i
			}
		}
		i += skip[lower(b[i+n-1])]
	}
	return -1
}

// ac is an Aho-Corasick automaton over a handful of fixed strings, used only
// when grep is given several -e patterns and no regex engine is needed.
type ac struct {
	next []int32 // dense transition table, 256 per node
	fail []int32
	out  []int32 // pattern index ending at this node, -1 if none
	lens []int32
	fold bool
}

func newAC(pats [][]byte, fold bool) *ac {
	a := &ac{next: make([]int32, 256), fail: make([]int32, 1), out: []int32{-1}, fold: fold}
	for i, p := range pats {
		if len(p) == 0 {
			continue
		}
		cur := int32(0)
		for _, c := range p {
			if fold {
				c = lower(c)
			}
			n := a.next[int(cur)*256+int(c)]
			if n == 0 {
				n = int32(len(a.out))
				a.next = append(a.next, make([]int32, 256)...)
				a.fail = append(a.fail, 0)
				a.out = append(a.out, -1)
				a.next[int(cur)*256+int(c)] = n
			}
			cur = n
		}
		a.out[cur] = int32(i)
		a.lens = append(a.lens, int32(len(p)))
	}
	// Breadth-first fail links. order records BFS order, which is also the
	// order the goto function below must be completed in: a node's fail link
	// can name a node created later, so index order is not depth order.
	order := make([]int32, 0, len(a.out))
	queue := make([]int32, 0, len(a.out))
	for c := 0; c < 256; c++ {
		if n := a.next[c]; n != 0 {
			a.fail[n] = 0
			queue = append(queue, n)
		}
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		order = append(order, r)
		if a.out[r] < 0 {
			a.out[r] = a.out[a.fail[r]]
		}
		for c := 0; c < 256; c++ {
			n := a.next[int(r)*256+c]
			if n == 0 {
				continue
			}
			if t := a.next[int(a.fail[r])*256+c]; t != n {
				a.fail[n] = t
			} else {
				a.fail[n] = 0
			}
			queue = append(queue, n)
		}
	}
	// Complete the transition function so the scan loop never walks fail links.
	for _, r := range order {
		fr := int(a.fail[r]) * 256
		rr := int(r) * 256
		for c := 0; c < 256; c++ {
			if a.next[rr+c] == 0 {
				a.next[rr+c] = a.next[fr+c]
			}
		}
	}
	return a
}

func (a *ac) index(b []byte, pos int) (int, int) {
	state := int32(0)
	for i := pos; i < len(b); i++ {
		c := b[i]
		if a.fold {
			c = lower(c)
		}
		state = a.next[int(state)*256+int(c)]
		if o := a.out[state]; o >= 0 {
			return i + 1 - int(a.lens[o]), i + 1
		}
	}
	return -1, -1
}

// LineScanner is implemented by matchers that can walk a buffer themselves and
// hand back matching line bounds. grep uses it for the common case because a
// per-candidate function call costs more than the scan when matches are dense.
type LineScanner interface {
	// ScanLines reports the bounds of each line in b[from:] that contains a
	// match, in order, and stops early when yield returns false.
	ScanLines(b []byte, from int, yield func(start, end int) bool)
}

// ScanLines walks b reporting matching lines for a single fixed string.
func (l *Literal) ScanLines(b []byte, from int, yield func(start, end int) bool) {
	if l.ac != nil || l.fold || len(l.pat) == 0 {
		scanByIndex(l, b, from, yield)
		return
	}
	p := l.pat
	m := len(p)
	pos := from
	if m == 1 {
		c := p[0]
		mask := uint64(c) * swarOnes
		for {
			i := pos
			found := -1
			for ; i+8 <= len(b); i += 8 {
				x := binary.LittleEndian.Uint64(b[i:]) ^ mask
				if (x-swarOnes)&^x&swarHigh != 0 {
					for j := i; j < i+8; j++ {
						if b[j] == c {
							found = j
							break
						}
					}
					if found >= 0 {
						break
					}
				}
			}
			if found < 0 {
				for ; i < len(b); i++ {
					if b[i] == c {
						found = i
						break
					}
				}
			}
			if found < 0 {
				return
			}
			le := len(b)
			if k := bytes.IndexByte(b[found:], '\n'); k >= 0 {
				le = found + k
			}
			ls := patLineStart(b, found)
			if !yield(ls, le) {
				return
			}
			pos = le + 1
			if pos > len(b) {
				return
			}
		}
	}
	last := p[m-1]
	skip := &l.skip
	for pos+m <= len(b) {
		i := pos
		for i+m <= len(b) {
			c := b[i+m-1]
			if c == last && bytes.Equal(b[i:i+m-1], p[:m-1]) {
				break
			}
			i += skip[c]
		}
		if i+m > len(b) {
			return
		}
		le := len(b)
		if k := bytes.IndexByte(b[i:], '\n'); k >= 0 {
			le = i + k
		}
		ls := patLineStart(b, i)
		if !yield(ls, le) {
			return
		}
		pos = le + 1
	}
}

func patLineStart(b []byte, at int) int {
	return bytes.LastIndexByte(b[:at], '\n') + 1
}

func scanByIndex(m Matcher, b []byte, from int, yield func(start, end int) bool) {
	pos := from
	for pos < len(b) {
		s, _ := m.Index(b, pos)
		if s < 0 || s >= len(b) {
			return
		}
		le := len(b)
		if k := bytes.IndexByte(b[s:], '\n'); k >= 0 {
			le = s + k
		}
		ls := patLineStart(b, s)
		if !yield(ls, le) {
			return
		}
		pos = le + 1
	}
}

// ScanLines walks b reporting matching lines for a regular expression.
func (r *Regex) ScanLines(b []byte, from int, yield func(start, end int) bool) {
	scanByIndex(r, b, from, yield)
}
