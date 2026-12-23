package pat

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Regex matches a regular expression. grep's regexes are line-oriented, so the
// engine never lets a match cross a newline and always reports bounds inside one
// line. When the expression has a required literal prefix the search walks the
// buffer for that prefix (memchr speed) and runs the engine only on the line
// that could hold a match.
type Regex struct {
	re           *regexp.Regexp
	src          string
	prefix       []byte
	fold         bool
	lineLocal    bool // anchors or a newline-capable construct: scan line by line
	anchoredHead bool // expression starts with ^
	empty        bool
	lit          *Literal // set when the expression is a plain literal
}

// NewRegex compiles src. bre selects POSIX basic syntax (grep's default), perl
// selects Go's syntax as-is (grep -P). fold makes matching case-insensitive.
func NewRegex(src string, bre, perl, fold bool) (*Regex, error) {
	ere := src
	if bre && !perl {
		var err error
		ere, err = BREToERE(src)
		if err != nil {
			return nil, err
		}
	}
	if !perl {
		if i := backref(ere); i >= 0 {
			return nil, fmt.Errorf("back-reference \\%c is not supported", ere[i+1])
		}
	}
	expr := ere
	if fold {
		// GNU greps fold ASCII only in a C locale; Go's (?i) would also fold
		// non-ASCII letters, so the source and the haystack are folded here
		// instead and the engine stays case-sensitive.
		expr = foldASCII(expr)
	}
	re, err := regexp.CompilePOSIX(expr)
	if err != nil {
		re, err = regexp.Compile(expr)
		if err != nil {
			return nil, errors.New(cleanErr(err))
		}
	}
	r := &Regex{re: re, src: ere, fold: fold}
	if p, complete := re.LiteralPrefix(); complete {
		// A pattern with no metacharacters: the literal engine is exact and
		// runs at memchr speed, so the regexp engine never sees the buffer.
		r.lit = NewLiteral([][]byte{[]byte(p)}, false)
		return r, nil
	}
	if p, _ := re.LiteralPrefix(); p != "" {
		r.prefix = []byte(p)
	}
	r.lineLocal = hasLineAnchor(expr) || canMatchNewline(expr)
	r.anchoredHead = strings.HasPrefix(expr, "^")
	r.empty = re.MatchString("")
	return r, nil
}

func cleanErr(err error) string {
	s := err.Error()
	s = strings.TrimPrefix(s, "error parsing regexp: ")
	return s
}

// Empty reports whether the expression matches the empty string.
func (r *Regex) Empty() bool { return r.empty }

// NeedsLower reports that the matcher expects an ASCII-lowercased haystack.
func (r *Regex) NeedsLower() bool { return r.fold }

// FoldASCII lowercases ASCII letters in place-compatible fashion, leaving
// every other byte alone. It is exported for callers that must hand the
// matcher a folded buffer.
func FoldASCII(dst, src []byte) []byte {
	dst = dst[:0]
	dst = append(dst, src...)
	for i, c := range dst {
		if 'A' <= c && c <= 'Z' {
			dst[i] = c + 'a' - 'A'
		}
	}
	return dst
}

// foldASCII lowercases the literal ASCII letters of a regex source while
// leaving escapes and class syntax intact.
func foldASCII(src string) string {
	out := make([]byte, len(src))
	copy(out, src)
	inClass := false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if c == '\\' {
			i++
			continue
		}
		if inClass {
			if c == ']' {
				inClass = false
			}
			continue
		}
		if c == '[' {
			inClass = true
			if i+1 < len(out) && out[i+1] == '^' {
				i++
			}
			if i+1 < len(out) && out[i+1] == ']' {
				i++
			}
			continue
		}
		if 'A' <= c && c <= 'Z' {
			out[i] = c + 'a' - 'A'
		}
	}
	return string(out)
}

// Index returns the first match at or after pos.
func (r *Regex) Index(b []byte, pos int) (int, int) {
	if pos > len(b) {
		return -1, -1
	}
	if r.lit != nil {
		return r.lit.Index(b, pos)
	}
	if len(r.prefix) > 0 {
		return r.indexPrefix(b, pos)
	}
	if r.lineLocal {
		return r.indexLines(b, pos)
	}
	m := r.re.FindIndex(b[pos:])
	if m == nil {
		return -1, -1
	}
	return pos + m[0], pos + m[1]
}

// indexPrefix walks prefix occurrences and verifies each candidate line.
func (r *Regex) indexPrefix(b []byte, pos int) (int, int) {
	from := pos
	for {
		if from > len(b) {
			return -1, -1
		}
		var i int
		if r.fold {
			i = indexFold(b[from:], r.prefix)
		} else {
			i = bytes.Index(b[from:], r.prefix)
		}
		if i < 0 {
			return -1, -1
		}
		hit := from + i
		ls := lineStart(b, hit)
		le := lineEnd(b, hit)
		line := b[ls:le]
		if r.anchoredHead && hit != ls {
			// a ^-anchored pattern can only start at the line's first byte
			from = le + 1
			continue
		}
		m := r.matchInLine(line, pos-ls)
		if m != nil {
			return ls + m[0], ls + m[1]
		}
		from = le + 1
	}
}

// matchInLine applies the engine to one line, skipping matches that end at or
// before skipAt (an offset into the line) so callers moving forward never see
// the same match twice.
func (r *Regex) matchInLine(line []byte, skipAt int) []int {
	if skipAt <= 0 {
		if m := r.re.FindIndex(line); m != nil {
			return m
		}
		return nil
	}
	if skipAt >= len(line) {
		return nil
	}
	if r.anchoredHead {
		return nil
	}
	if m := r.re.FindIndex(line); m != nil && m[1] > skipAt {
		if m[0] >= skipAt {
			return m
		}
	}
	m := r.re.FindIndex(line[skipAt:])
	if m == nil {
		return nil
	}
	return []int{skipAt + m[0], skipAt + m[1]}
}

func (r *Regex) indexLines(b []byte, pos int) (int, int) {
	from := pos
	for from <= len(b) {
		le := lineEnd(b, from)
		ls := from
		if from > 0 && b[from-1] != '\n' {
			ls = lineStart(b, from)
		}
		m := r.matchInLine(b[ls:le], from-ls)
		if m != nil {
			return ls + m[0], ls + m[1]
		}
		if le >= len(b) {
			return -1, -1
		}
		from = le + 1
	}
	return -1, -1
}

func lineStart(b []byte, at int) int {
	if at > len(b) {
		at = len(b)
	}
	i := bytes.LastIndexByte(b[:at], '\n')
	return i + 1
}

// lineEnd returns the offset of the newline ending the line containing at, or
// len(b) when that line runs to the end of the buffer.
func lineEnd(b []byte, at int) int {
	if at >= len(b) {
		return len(b)
	}
	if i := bytes.IndexByte(b[at:], '\n'); i >= 0 {
		return at + i
	}
	return len(b)
}

// LineBounds returns the bounds of the line containing at.
func LineBounds(b []byte, at int) (start, end int) {
	return lineStart(b, at), lineEnd(b, at)
}

// backref reports the index of a back-reference escape in an ERE, or -1.
func backref(ere string) int {
	for i := 0; i+1 < len(ere); i++ {
		if ere[i] != '\\' {
			continue
		}
		c := ere[i+1]
		if c >= '1' && c <= '9' {
			return i
		}
		i++
	}
	return -1
}

// hasLineAnchor reports whether ^ or $ appears outside a bracket expression.
func hasLineAnchor(ere string) bool {
	inClass := false
	for i := 0; i < len(ere); i++ {
		switch c := ere[i]; c {
		case '\\':
			i++
		case '[':
			if !inClass {
				inClass = true
				if i+1 < len(ere) && ere[i+1] == '^' {
					i++
				}
				if i+1 < len(ere) && ere[i+1] == ']' {
					i++
				}
			}
			continue
		case ']':
			inClass = false
		case '^', '$':
			if !inClass {
				return true
			}
		}
		if !inClass && (ere[i] == '[') {
			inClass = true
		}
	}
	return false
}

// canMatchNewline reports whether the expression has a construct that matches a
// newline byte, in which case a match could span lines and the engine must run
// per line.
func canMatchNewline(ere string) bool {
	inClass := false
	for i := 0; i < len(ere); i++ {
		c := ere[i]
		if inClass {
			switch c {
			case '\\':
				i++
			case ']':
				inClass = false
			}
			continue
		}
		switch c {
		case '\\':
			if i+1 < len(ere) {
				switch ere[i+1] {
				case 'n', 's', 'S', 'W', 'D', 'v':
					return true
				}
				i++
			}
		case '[':
			inClass = true
			if i+1 < len(ere) && ere[i+1] == '^' {
				return true
			}
			if i+1 < len(ere) && ere[i+1] == ']' {
				i++
			}
			if strings.HasPrefix(ere[i+1:], "[:space:]") || strings.HasPrefix(ere[i+1:], "[:^") {
				return true
			}
		}
	}
	return false
}

// escapeClass keeps a bracket expression's meaning: in BRE a backslash inside
// brackets is a literal backslash, which Go's parser needs escaped.
func escapeClass(inner string) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			b.WriteString(`\\`)
			continue
		}
		b.WriteByte(inner[i])
	}
	b.WriteByte(']')
	return b.String()
}

// BREToERE rewrites a POSIX basic regular expression into the extended syntax
// Go compiles, keeping GNU's meanings for the escapes grep accepts.
func BREToERE(src string) (string, error) {
	var out strings.Builder
	out.Grow(len(src) + 8)
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch c {
		case '\\':
			if i+1 >= len(src) {
				return "", errors.New("trailing backslash")
			}
			i++
			e := src[i]
			switch e {
			case '(', ')', '{', '}', '|', '+', '?':
				out.WriteByte(e)
			case '<', '>':
				out.WriteString(`\b`)
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				return "", fmt.Errorf("back-reference \\%c is not supported", e)
			default:
				out.WriteByte('\\')
				out.WriteByte(e)
			}
		case '(', ')', '{', '}', '|', '+', '?':
			out.WriteByte('\\')
			out.WriteByte(c)
		case '[':
			j := i + 1
			if j < len(src) && src[j] == '^' {
				j++
			}
			if j < len(src) && src[j] == ']' {
				j++
			}
			for j < len(src) && src[j] != ']' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(src) {
				return "", errors.New("unmatched [")
			}
			out.WriteString(escapeClass(src[i+1 : j]))
			i = j
		default:
			out.WriteByte(c)
		}
	}
	return out.String(), nil
}
