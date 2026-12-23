package grep

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Unanimous-Inc/spoke/internal/compat"
)

// bigTree builds inputs that cross the 1 MiB read boundary in every position
// that matters: a match on the boundary, a line spanning it, context across it
// and line numbers that must keep counting.
func bigTree() compat.Tree {
	const mb = 1 << 20
	var b bytes.Buffer
	for b.Len() < mb {
		b.WriteString("filler line with nothing special in it\n")
	}
	front := b.String()
	b.WriteString("needle on the boundary\n")
	for b.Len() < 2*mb {
		b.WriteString("second block of filler\n")
	}
	b.WriteString("needle after the boundary\n")
	for b.Len() < 3*mb {
		b.WriteString("third block of filler\n")
	}
	tail := b.String()

	longLine := strings.Repeat("a", mb+100) + "needle" + strings.Repeat("b", 100) + "\nshort needle\n"

	binary := strings.Repeat("x", 40000) + "\x00" + "needle\n"

	ctx := strings.Repeat("filler\n", 100) + "alpha\n" + strings.Repeat("middle\n", 5) + "alpha\n" + strings.Repeat("tail\n", 3)

	return compat.Tree{
		"big.txt":      tail,
		"front.txt":    front,
		"longline.txt": longLine,
		"late.bin":     binary,
		"ctx.txt":      ctx,
		"nul-early":    "a\x00b needle\n",
		"crlf.txt":     "foo\r\nbar\r\nfoo bar\r\n",
		"one.txt":      "only\n",
		"blank.txt":    "\n\n\n",
		"trail.txt":    "foo\n\n\n",
	}
}

func TestCompatBig(t *testing.T) {
	cases := []compat.Case{
		{Name: "big count", Args: []string{"-c", "needle", "big.txt"}},
		{Name: "big line numbers", Args: []string{"-n", "needle", "big.txt"}},
		{Name: "big fixed", Args: []string{"-F", "needle", "big.txt"}},
		{Name: "big context", Args: []string{"-nA2", "needle", "big.txt"}},
		{Name: "big context before", Args: []string{"-nB2", "needle", "big.txt"}},
		{Name: "big context both", Args: []string{"-nC1", "needle", "big.txt"}},
		{Name: "big only matching", Args: []string{"-o", "needle", "big.txt"}},
		{Name: "big invert", Args: []string{"-vn", "needle", "big.txt"}},
		{Name: "front count", Args: []string{"-c", "filler", "front.txt"}},
		{Name: "long line match", Args: []string{"-n", "needle", "longline.txt"}},
		{Name: "long line count", Args: []string{"-c", "needle", "longline.txt"}},
		{Name: "long line only", Args: []string{"-o", "needle", "longline.txt"}},
		{Name: "long line colour", Args: []string{"--color=always", "-n", "needle", "longline.txt"}},
		{Name: "nul after 32k", Args: []string{"needle", "late.bin"}, CheckStderr: true},
		{Name: "nul early", Args: []string{"needle", "nul-early"}, CheckStderr: true},
		{Name: "nul early count", Args: []string{"-c", "needle", "nul-early"}, CheckStderr: true},
		{Name: "crlf", Args: []string{"-n", "foo", "crlf.txt"}},
		{Name: "crlf anchored", Args: []string{"-n", "^foo$", "crlf.txt"}},
		{Name: "crlf only matching", Args: []string{"-o", "foo$", "crlf.txt"}},
		{Name: "blank lines invert", Args: []string{"-vn", "^$", "blank.txt"}},
		{Name: "blank lines count", Args: []string{"-c", "^$", "blank.txt"}},
		{Name: "trailing blank", Args: []string{"-n", "foo", "trail.txt"}},
		{Name: "trailing blank invert", Args: []string{"-vn", "foo", "trail.txt"}},
		{Name: "one line file", Args: []string{"-n", "only", "one.txt"}},
		{Name: "one line file count", Args: []string{"-c", "only", "one.txt"}},
		{Name: "missing file stderr", Args: []string{"foo", "nope.txt"}, CheckStderr: true},
		{Name: "unreadable directory", Args: []string{"foo", "adir"}, CheckStderr: true},
		{Name: "context group spacing", Args: []string{"-nA1", "alpha", "ctx.txt"}},
		{Name: "context group merge", Args: []string{"-nC1", "alpha", "ctx.txt"}},
		{Name: "context separator between files", Args: []string{"-A1", "foo", "crlf.txt", "trail.txt"}},
		{Name: "context no filename", Args: []string{"-hA1", "foo", "crlf.txt", "trail.txt"}},
		{Name: "max count context", Args: []string{"-m1", "-A2", "needle", "big.txt"}},
		{Name: "max count invert", Args: []string{"-vm2", "needle", "big.txt"}},
		{Name: "word boundary punctuation", Args: []string{"-w", "foo", "crlf.txt"}},
		{Name: "no filename flag", Args: []string{"-h", "foo", "crlf.txt", "trail.txt"}},
		{Name: "always filename flag", Args: []string{"-H", "foo", "crlf.txt"}},
	}
	for _, c := range cases {
		c.Tree = bigTree()
		if c.Name == "unreadable directory" {
			c.Tree["adir/keep.txt"] = "foo\n"
		}
		compat.Check(t, "grep", Main, c)
	}
}

func TestCompatRegexShapes(t *testing.T) {
	tree := compat.Tree{
		"r.txt": "abc123\nabc\na1b2c3\naaa\nbbb\nccc\n2024-01-31\n2024-13-01\nfoo.bar\nfoobar\n[literal]\nback\\slash\nx=y\n",
		"u.txt": "café\ncafe\nnaïve\n",
	}
	cases := []compat.Case{
		{Name: "digits", Args: []string{"[0-9]\\{3\\}", "r.txt"}},
		{Name: "digits ere", Args: []string{"-E", "[0-9]{3}", "r.txt"}},
		{Name: "plus bre", Args: []string{"a\\+", "r.txt"}},
		{Name: "question bre", Args: []string{"a\\?bc", "r.txt"}},
		{Name: "interval ere", Args: []string{"-E", "a{2,3}", "r.txt"}},
		{Name: "alternation bre", Args: []string{"aaa\\|bbb", "r.txt"}},
		{Name: "optional group", Args: []string{"\\(abc\\)\\{1,2\\}", "r.txt"}},
		{Name: "escaped dot", Args: []string{"foo\\.bar", "r.txt"}},
		{Name: "unescaped dot", Args: []string{"foo.bar", "r.txt"}},
		{Name: "literal brackets", Args: []string{"\\[literal\\]", "r.txt"}},
		{Name: "backslash literal", Args: []string{"back\\\\slash", "r.txt"}},
		{Name: "char class range", Args: []string{"[a-c]\\{4\\}", "r.txt"}},
		{Name: "negated class", Args: []string{"[^a-z0-9-]", "r.txt"}},
		{Name: "caret in class", Args: []string{"[\\^]", "r.txt"}},
		{Name: "dollar literal", Args: []string{"x=y$", "r.txt"}},
		{Name: "date pattern", Args: []string{"-E", "^[0-9]{4}-[0-9]{2}-[0-9]{2}$", "r.txt"}},
		{Name: "posix digit", Args: []string{"[[:digit:]]\\{4\\}", "r.txt"}},
		{Name: "posix punct", Args: []string{"[[:punct:]]", "r.txt"}},
		{Name: "utf8 literal", Args: []string{"café", "u.txt"}},
		{Name: "utf8 ignore case", Args: []string{"-i", "CAFÉ", "u.txt"}, Note: "spoke folds ASCII only, like GNU in a C locale"},
		{Name: "utf8 dot", Args: []string{"caf.", "u.txt"}},
		{Name: "word boundary escape", Args: []string{"\\bfoo\\b", "r.txt"}},
		{Name: "multiple e one line", Args: []string{"-e", "aaa", "-e", "ccc", "r.txt"}},
		{Name: "only matching alternation", Args: []string{"-oE", "aaa|bbb", "r.txt"}},
		{Name: "only matching interval", Args: []string{"-oE", "a{2}", "r.txt"}},
		{Name: "empty match with o", Args: []string{"-o", "z*", "r.txt"}},
		{Name: "empty match with o ere", Args: []string{"-oE", "(z)*", "r.txt"}},
		{Name: "whole line with o", Args: []string{"-ox", "abc", "r.txt"}},
	}
	for _, c := range cases {
		c.Tree = tree
		compat.Check(t, "grep", Main, c)
	}
}

func TestCompatFlags(t *testing.T) {
	tree := compat.Tree{
		"f.txt":         "Foo bar\nfoo bar\nFOO BAR\nzzz\n",
		"g.txt":         "foo\n",
		"dir/a.txt":     "foo\n",
		"dir/b.md":      "foo\n",
		"dir/sub/c.txt": "foo\n",
		"dash.txt":      "-foo\n",
	}
	cases := []compat.Case{
		{Name: "count with context", Args: []string{"-c", "-A1", "foo", "f.txt"}},
		{Name: "files with matches and context", Args: []string{"-l", "-A1", "foo", "f.txt", "g.txt"}},
		{Name: "max count zero", Args: []string{"-m0", "foo", "f.txt"}},
		{Name: "context zero", Args: []string{"-C0", "foo", "f.txt"}},
		{Name: "after zero", Args: []string{"-A0", "foo", "f.txt"}},
		{Name: "ignore case only matching", Args: []string{"-io", "foo", "f.txt"}},
		{Name: "ignore case word", Args: []string{"-iw", "foo", "f.txt"}},
		{Name: "fix search color", Args: []string{"--color=always", "-Fio", "Foo", "f.txt"}},
		{Name: "color auto piped", Args: []string{"--color=auto", "foo", "f.txt"}},
		{Name: "grep color env", Args: []string{"foo", "f.txt"}, Env: map[string]string{"GREP_COLOR": "01;35"}},
		{Name: "color env with flag", Args: []string{"--color=always", "foo", "f.txt"}, Env: map[string]string{"GREP_COLORS": "ms=01;33:se=31:fn=32:ln=33"}},
		{Name: "colour spelling", Args: []string{"--colour=always", "-n", "foo", "f.txt"}},
		{Name: "recursive on file argument", Args: []string{"-r", "foo", "f.txt"}},
		{Name: "recursive exclude dir", Args: []string{"-r", "--no-ignore", "--exclude-dir=sub", "foo", "dir"}, ArgsGNU: []string{"-r", "--exclude-dir=sub", "foo", "dir"}},
		{Name: "recursive exclude file", Args: []string{"-r", "--no-ignore", "--exclude=*.md", "foo", "dir"}, ArgsGNU: []string{"-r", "--exclude=*.md", "foo", "dir"}},
		{Name: "recursive include two", Args: []string{"-r", "--no-ignore", "--include=*.txt", "--include=*.md", "foo", "dir"}, ArgsGNU: []string{"-r", "--include=*.txt", "--include=*.md", "foo", "dir"}},
		{Name: "dash leading file", Args: []string{"foo", "--", "dash.txt"}},
		{Name: "pattern looks like option", Args: []string{"-e", "-foo", "dash.txt"}},
		{Name: "whole line multiple patterns", Args: []string{"-x", "-e", "Foo bar", "-e", "zzz", "f.txt"}},
		{Name: "word regex alternation", Args: []string{"-wE", "foo|zzz", "f.txt"}},
		{Name: "extended interval", Args: []string{"-E", "o{2}", "f.txt"}},
		{Name: "basic interval", Args: []string{"o\\{2\\}", "f.txt"}},
		{Name: "clustered flags", Args: []string{"-inv", "foo", "f.txt"}},
		{Name: "attached context", Args: []string{"-A2fn", "-e", "zzz", "f.txt"}},
		{Name: "count invert", Args: []string{"-cv", "foo", "f.txt"}},
		{Name: "files without match invert", Args: []string{"-Lv", "foo", "f.txt", "g.txt"}},
		{Name: "empty stdin", Args: []string{"foo"}, Stdin: []byte{}},
		{Name: "stdin no trailing newline", Args: []string{"-c", "foo"}, Stdin: []byte("foo")},
		{Name: "quiet with missing file", Args: []string{"-q", "foo", "nope.txt", "f.txt"}},
	}
	for _, c := range cases {
		c.Tree = tree
		compat.Check(t, "grep", Main, c)
	}
}
