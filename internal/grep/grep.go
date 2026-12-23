// Package grep is spoke's grep: a line-oriented searcher with a literal fast
// path, a regex path accelerated on the required literal prefix, GNU's option
// surface and GNU's exact colour sequences.
package grep

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/Unanimous-Inc/spoke/internal/pat"
)

const chunkSize = 1 << 20

type options struct {
	patterns   [][]byte
	files      []string
	fixed      bool
	extended   bool
	perl       bool
	fold       bool
	invert     bool
	lineNumber bool
	count      bool
	withMatch  bool // -l
	without    bool // -L
	onlyMatch  bool // -o
	word       bool
	wholeLine  bool
	after      int
	before     int
	maxCount   int64
	recursive  bool
	deref      bool
	withName   int // -1 auto, 0 no, 1 yes
	noMessages bool
	quiet      bool
	text       bool
	binaryMode byte // 'b' default, 't' -a, 'w' -I
	color      string
	colorSet   bool
	noIgnore   bool
	include    []string
	exclude    []string
	excludeDir []string
	help       bool
	version    bool
	hadE       bool
}

// Main runs grep and returns its exit status.
func Main(argv []string, stdin io.Reader, stdout, stderr io.Writer, prog string) int {
	o, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return 2
	}
	if o.help {
		usage(stdout)
		return 0
	}
	if o.version {
		fmt.Fprintf(stdout, "%s (spoke) 0.1.0\n", prog)
		return 0
	}
	m, err := buildMatcher(o)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return 2
	}
	w := bufio.NewWriterSize(stdout, 64<<10)
	r := &runner{o: o, m: m, out: w, col: newColours(o, stdout), errw: stderr, prog: prog}
	if len(o.files) == 0 {
		r.multi = o.withName > 0
		r.searchReader(stdin, &fileState{name: "(standard input)", showName: r.multi})
	} else {
		multi := len(o.files) > 1 || o.recursive
		if o.withName >= 0 {
			multi = o.withName > 0
		}
		r.multi = multi
		for _, f := range o.files {
			if f == "-" {
				r.searchReader(stdin, &fileState{name: "(standard input)", showName: r.multi})
			} else {
				r.searchPath(f)
			}
			if o.quiet && r.any {
				break
			}
		}
	}
	w.Flush()
	switch {
	case o.quiet && r.any:
		return 0
	case r.anyErr:
		return 2
	case r.any:
		return 0
	}
	return 1
}

type runner struct {
	o      *options
	m      pat.Matcher
	out    *bufio.Writer
	col    *colours
	errw   io.Writer
	prog   string
	multi  bool
	any    bool
	anyErr bool
	wrote  bool
	inWalk bool
}

func (r *runner) errorf(format string, args ...any) {
	if r.o.noMessages {
		return
	}
	fmt.Fprintf(r.errw, r.prog+": "+format+"\n", args...)
}

func buildMatcher(o *options) (pat.Matcher, error) {
	if len(o.patterns) == 0 {
		return nil, fmt.Errorf("no pattern given")
	}
	var pats [][]byte
	for _, p := range o.patterns {
		for _, part := range bytes.Split(p, []byte{'\n'}) {
			pats = append(pats, part)
		}
	}
	if o.fixed {
		return pat.NewLiteral(pats, o.fold), nil
	}
	bre := !o.extended && !o.perl
	if len(pats) == 1 {
		return pat.NewRegex(string(pats[0]), bre, o.perl, o.fold)
	}
	parts := make([]string, 0, len(pats))
	for _, p := range pats {
		expr := string(p)
		if bre {
			var err error
			if expr, err = pat.BREToERE(expr); err != nil {
				return nil, err
			}
		}
		parts = append(parts, "("+expr+")")
	}
	return pat.NewRegex(strings.Join(parts, "|"), false, o.perl, o.fold)
}

// ---- file discovery -------------------------------------------------------

func (r *runner) searchPath(name string) {
	fi, err := os.Lstat(name)
	if err != nil {
		r.anyErr = true
		r.errorf("%s: %s", name, pathErrText(err))
		return
	}
	if fi.IsDir() {
		if !r.o.recursive {
			r.anyErr = true
			r.errorf("%s: Is a directory", name)
			return
		}
		r.walkDir(name)
		return
	}
	r.searchFile(name)
}

func pathErrText(err error) string {
	if pe, ok := err.(*os.PathError); ok {
		return errText(pe.Err)
	}
	return errText(err)
}

func errText(err error) string {
	switch {
	case errors.Is(err, syscall.ENOENT):
		return "No such file or directory"
	case errors.Is(err, syscall.EACCES):
		return "Permission denied"
	case errors.Is(err, syscall.ENOTDIR):
		return "Not a directory"
	case errors.Is(err, syscall.ELOOP):
		return "Too many levels of symbolic links"
	case errors.Is(err, syscall.EISDIR):
		return "Is a directory"
	case errors.Is(err, syscall.ENAMETOOLONG):
		return "File name too long"
	}
	return err.Error()
}

type dirEntry struct {
	name  string
	isDir bool
	typ   os.FileMode
}

func (r *runner) walkDir(dir string) {
	entries, err := readDirOrder(dir)
	if err != nil {
		r.anyErr = true
		r.errorf("%s: %s", dir, pathErrText(err))
		return
	}
	for _, e := range entries {
		name := filepath.Join(dir, e.name)
		if e.isDir {
			if !r.o.noIgnore && ignoredDir(e.name) {
				continue
			}
			if r.matchesAny(r.o.excludeDir, e.name) {
				continue
			}
			r.walkDir(name)
			continue
		}
		if e.typ&os.ModeSymlink != 0 {
			if !r.o.deref {
				continue
			}
			fi, err := os.Stat(name)
			if err != nil {
				r.anyErr = true
				r.errorf("%s: %s", name, pathErrText(err))
				continue
			}
			if fi.IsDir() {
				r.walkDir(name)
				continue
			}
		} else if !e.typ.IsRegular() {
			continue
		}
		if len(r.o.include) > 0 && !r.matchesAny(r.o.include, e.name) {
			continue
		}
		if r.matchesAny(r.o.exclude, e.name) {
			continue
		}
		prev := r.inWalk
		r.inWalk = true
		r.searchFile(name)
		r.inWalk = prev
	}
}

func readDirOrder(dir string) ([]dirEntry, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil && len(names) == 0 {
		return nil, err
	}
	out := make([]dirEntry, 0, len(names))
	for _, n := range names {
		fi, err := os.Lstat(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		out = append(out, dirEntry{name: n, isDir: fi.IsDir(), typ: fi.Mode()})
	}
	return out, nil
}

func ignoredDir(name string) bool {
	switch name {
	case ".git", ".hg", ".svn", ".jj", "node_modules", "__pycache__", ".venv", "venv", ".tox", ".mypy_cache", ".pytest_cache":
		return true
	}
	return false
}

func (r *runner) matchesAny(globs []string, name string) bool {
	for _, g := range globs {
		if ok, _ := filepath.Match(g, name); ok {
			return true
		}
	}
	return false
}

func (r *runner) searchFile(name string) {
	f, err := os.Open(name)
	if err != nil {
		r.anyErr = true
		r.errorf("%s: %s", name, pathErrText(err))
		return
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.IsDir() {
		r.anyErr = true
		r.errorf("%s: Is a directory", name)
		return
	}
	show := r.multi
	if r.o.recursive && !r.inWalk {
		show = r.o.withName > 0
	}
	r.searchReader(f, &fileState{name: name, showName: show})
}

// ---- the search loop ------------------------------------------------------

type fileState struct {
	name     string
	showName bool
	count    int64
	printed  int64 // file offset just past the last line written, 0 when none
}

type lineSpan struct{ start, end int }

func (r *runner) searchReader(rd io.Reader, st *fileState) {
	f := &fileSearch{r: r, st: st, buf: make([]byte, chunkSize)}
	if m, ok := r.m.(interface{ NeedsLower() bool }); ok && m.NeedsLower() {
		f.folding = true
	}
	f.run(rd)
	f.finish()
}

type fileSearch struct {
	r   *runner
	st  *fileState
	buf []byte

	work       []byte // pre-context lines from the last chunk, then complete lines
	asm        []byte // assembly buffer used when pre-context is carried
	low        []byte // ASCII-lowered copy of work, when the matcher folds case
	folding    bool
	base       int64 // file offset of work[0]
	scanFrom   int   // offset in work where fresh bytes begin
	preBase    int64
	pre        []byte
	line       []byte // carry + chunk, for splitting
	carry      []byte
	linesSeen  int64 // newlines before work[0]
	afterOwed  int
	binary     bool
	stop       bool
	tailOnly   bool
	spans      []lineSpan
	curAbs     int64
	curNo      int64
	curInit    bool
	outStarted bool
}

func (f *fileSearch) run(rd io.Reader) {
	carry := 0
	for {
		if carry == len(f.buf) {
			grown := make([]byte, len(f.buf)*2)
			copy(grown, f.buf)
			f.buf = grown
		}
		n, err := rd.Read(f.buf[carry:])
		if n == 0 {
			if err != nil {
				if carry > 0 && !f.stop && !f.tailOnly {
					f.processN(f.buf[:carry], true)
				}
				return
			}
			continue
		}
		data := f.buf[:carry+n]
		if f.r.o.binaryMode != 't' && bytes.IndexByte(data, 0) >= 0 {
			f.binary = true
			if f.r.o.binaryMode == 'w' {
				return
			}
		}
		eof := err == io.EOF
		nl := bytes.LastIndexByte(data, '\n')
		var complete []byte
		switch {
		case nl >= 0:
			complete = data[:nl+1]
		case eof:
			complete = data
		default:
			carry += n
			continue
		}
		f.processN(complete, eof)
		left := copy(f.buf, data[len(complete):])
		carry = left
		if eof || f.done() {
			return
		}
	}
}

// done reports whether the search is over: a stop with no context owed.
func (f *fileSearch) done() bool {
	if !f.stop {
		return false
	}
	if f.wantsContext() && f.afterOwed > 0 {
		f.tailOnly = true
		return false
	}
	return true
}

func (f *fileSearch) wantsContext() bool {
	o := f.r.o
	if o.count || o.withMatch || o.without || o.quiet || o.onlyMatch {
		return false
	}
	return (o.after > 0 || o.before > 0) && !(f.binary && o.binaryMode == 'b')
}

// processN frames one read: the kept tail lines of the previous read followed
// by this read's complete lines.
func (f *fileSearch) processN(complete []byte, eof bool) {
	if len(f.pre) == 0 && len(complete) == 0 {
		return
	}
	if len(f.pre) == 0 {
		// complete aliases the read buffer, which is not touched again until
		// after this chunk has been scanned, printed and measured.
		f.work = complete
		f.base = f.preBase
		f.scanFrom = 0
	} else {
		f.asm = append(f.asm[:0], f.pre...)
		f.asm = append(f.asm, complete...)
		f.work = f.asm
		f.base = f.preBase
		f.scanFrom = len(f.pre)
	}
	if f.folding {
		f.low = pat.FoldASCII(f.low, f.work)
	}
	f.spans = f.spans[:0]
	if !f.tailOnly {
		f.spans = f.scan(f.spans)
	}
	f.emit()
	if f.stop && !f.wantsContext() {
		return
	}
	keep := f.r.o.before
	if f.r.o.after > keep {
		keep = f.r.o.after
	}
	f.pre = f.pre[:0]
	ps := 0
	if keep > 0 {
		ps = preOffset(f.work, keep)
	}
	if ps > 0 {
		f.pre = append(f.pre, f.work[ps:]...)
		f.preBase = f.base + int64(ps)
		if f.r.o.lineNumber {
			f.linesSeen += int64(bytes.Count(f.work[:ps], []byte{'\n'}))
		}
	} else {
		f.preBase = f.base + int64(len(f.work))
		if f.r.o.lineNumber {
			f.linesSeen += int64(bytes.Count(f.work, []byte{'\n'}))
		}
	}
}

// mb is the buffer the matcher reads: work itself, or its folded copy.
func (f *fileSearch) mb() []byte {
	if f.folding {
		return f.low
	}
	return f.work
}

func preOffset(work []byte, keep int) int {
	i := len(work)
	if i > 0 && work[i-1] == '\n' {
		i--
	}
	for k := 0; k < keep; k++ {
		j := bytes.LastIndexByte(work[:i], '\n')
		if j < 0 {
			return 0
		}
		i = j
	}
	return i + 1
}

// scan collects the selected lines in work[scanFrom:].
func (f *fileSearch) scan(spans []lineSpan) []lineSpan {
	o, work, mb := f.r.o, f.work, f.mb()
	if o.maxCount == 0 {
		f.stop = true
		return spans
	}
	if o.invert {
		for pos := f.scanFrom; pos < len(work); {
			le := pat.Memchr(work[pos:], '\n')
			end := len(work)
			if le >= 0 {
				end = pos + le
			}
			if !f.lineMatches(mb[pos:end]) {
				spans = append(spans, lineSpan{pos, end})
				f.st.count++
				if o.maxCount >= 0 && f.st.count >= o.maxCount {
					f.stop = true
					return spans
				}
			}
			pos = end + 1
		}
		return spans
	}
	wantSpan := !(o.count || o.withMatch || o.without || o.quiet)
	if sc, ok := f.r.m.(pat.LineScanner); ok && !o.word && !o.wholeLine {
		return f.scanBulk(sc, spans, wantSpan)
	}
	pos := f.scanFrom
	for pos < len(work) {
		s, e := f.r.m.Index(mb, pos)
		if s < 0 || s >= len(work) {
			return spans
		}
		le := len(work)
		if i := pat.Memchr(work[s:], '\n'); i >= 0 {
			le = s + i
		}
		if o.word || o.wholeLine {
			if !f.lineMatches(mb[lineStartAt(work, s):le]) {
				pos = le + 1
				continue
			}
		}
		_ = e
		if wantSpan {
			spans = append(spans, lineSpan{lineStartAt(work, s), le})
		}
		f.st.count++
		pos = le + 1
		if o.maxCount >= 0 && f.st.count >= o.maxCount {
			f.stop = true
			return spans
		}
		if o.withMatch || o.without || o.quiet || (f.binary && o.binaryMode == 'b' && !o.count) {
			f.stop = true
			return spans
		}
	}
	return spans
}

// scanBulk lets the matcher walk the buffer, which keeps the candidate loop in
// one function instead of paying a call per candidate byte.
func (f *fileSearch) scanBulk(sc pat.LineScanner, spans []lineSpan, wantSpan bool) []lineSpan {
	o, work := f.r.o, f.work
	sc.ScanLines(work, f.scanFrom, func(ls, le int) bool {
		if wantSpan {
			spans = append(spans, lineSpan{ls, le})
		}
		f.st.count++
		if o.maxCount >= 0 && f.st.count >= o.maxCount {
			f.stop = true
			return false
		}
		if o.withMatch || o.without || o.quiet || (f.binary && o.binaryMode == 'b' && !o.count) {
			f.stop = true
			return false
		}
		return true
	})
	return spans
}

func (f *fileSearch) lineMatches(line []byte) bool {
	pos := 0
	for {
		s, e := f.r.m.Index(line, pos)
		if s < 0 {
			return false
		}
		if ok, _ := f.acceptInLine(line, s, e); ok {
			return true
		}
		pos = s + 1
		if pos > len(line) {
			return false
		}
	}
}

func (f *fileSearch) acceptInLine(line []byte, s, e int) (ok, next bool) {
	if f.r.o.wholeLine && (s != 0 || e != len(line)) {
		return false, true
	}
	if f.r.o.word {
		if s > 0 && isWordByte(line[s-1]) {
			return false, true
		}
		if e < len(line) && isWordByte(line[e]) {
			return false, true
		}
	}
	return true, false
}

func isWordByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

func lineStartAt(b []byte, at int) int {
	if at > len(b) {
		at = len(b)
	}
	i := bytes.LastIndexByte(b[:at], '\n')
	return i + 1
}

func lineEndAt(b []byte, at int) int {
	if at >= len(b) {
		return len(b)
	}
	if i := bytes.IndexByte(b[at:], '\n'); i >= 0 {
		return at + i
	}
	return len(b)
}

func walkBack(b []byte, at, n int) int {
	i := at
	for k := 0; k < n; k++ {
		if i == 0 {
			return 0
		}
		j := bytes.LastIndexByte(b[:i-1], '\n')
		if j < 0 {
			return 0
		}
		i = j + 1
	}
	return i
}

// walkForward returns the offset just past the newline ending the nth line that
// begins at start, or len(b) when the buffer runs out first.
func walkForward(b []byte, start, n int) int {
	i := start
	for k := 0; k < n; k++ {
		if i >= len(b) {
			return len(b)
		}
		j := bytes.IndexByte(b[i:], '\n')
		if j < 0 {
			return len(b)
		}
		i += j + 1
	}
	return i
}

// emit writes the selected lines and their context for the current chunk.
func (f *fileSearch) emit() {
	r, o := f.r, f.r.o
	if o.count || o.withMatch || o.without || o.quiet {
		return
	}
	if f.binary && o.binaryMode == 'b' {
		return
	}
	if o.onlyMatch {
		for _, sp := range f.spans {
			line := f.work[sp.start:sp.end]
			ml := f.mb()[sp.start:sp.end]
			pos := 0
			for {
				s, e := r.m.Index(ml, pos)
				if s < 0 {
					break
				}
				if ok, _ := f.acceptInLine(line, s, e); ok && e > s {
					r.writeMatchLine(f, f.base+int64(sp.start), line[s:e])
				}
				if e == s {
					pos = s + 1
				} else {
					pos = e
				}
				if pos > len(line) {
					break
				}
			}
		}
		f.afterOwed = 0
		return
	}
	if o.before == 0 && o.after == 0 {
		for _, sp := range f.spans {
			f.writeSelected(sp.start, f.work[sp.start:sp.end])
		}
		f.afterOwed = 0
		return
	}
	type region struct{ start, end int }
	var regs []region
	add := func(start, end int) {
		if start > len(f.work) {
			return
		}
		if end > len(f.work) {
			end = len(f.work)
		}
		if n := len(regs); n > 0 && start <= regs[n-1].end {
			if end > regs[n-1].end {
				regs[n-1].end = end
			}
			return
		}
		regs = append(regs, region{start, end})
	}
	if f.afterOwed > 0 {
		add(f.scanFrom, walkForward(f.work, f.scanFrom, f.afterOwed))
	}
	for _, sp := range f.spans {
		start := sp.start
		if o.before > 0 {
			start = walkBack(f.work, sp.start, o.before)
		}
		end := sp.end + 1
		if o.after > 0 {
			end = walkForward(f.work, sp.end+1, o.after)
		}
		add(start, end)
	}
	selected := make(map[int]bool, len(f.spans))
	for _, sp := range f.spans {
		selected[sp.start] = true
	}
	if len(regs) > 0 && f.st.printed > 0 && f.base+int64(regs[0].start) > f.st.printed {
		// the group continues from an earlier read: keep GNU's separator
		f.writeGroupSep()
	}
	for gi, rg := range regs {
		if gi > 0 {
			f.writeGroupSep()
		}
		for pos := rg.start; pos < rg.end; {
			le := bytes.IndexByte(f.work[pos:], '\n')
			end := len(f.work)
			if le >= 0 {
				end = pos + le
			}
			abs := f.base + int64(pos)
			if abs >= f.st.printed {
				if selected[pos] {
					f.writeSelected(pos, f.work[pos:end])
				} else {
					f.writeContext(pos, f.work[pos:end])
				}
			}
			if le < 0 {
				break
			}
			pos = end + 1
		}
	}
	f.afterOwed = 0
	if o.after > 0 && len(f.spans) > 0 {
		last := f.spans[len(f.spans)-1]
		avail, pos := 0, last.end+1
		for avail < o.after && pos < len(f.work) {
			j := bytes.IndexByte(f.work[pos:], '\n')
			if j < 0 {
				break
			}
			avail++
			pos += j + 1
		}
		if avail < o.after {
			f.afterOwed = o.after - avail
		}
	}
}

func (f *fileSearch) outStart() {
	if f.outStarted {
		return
	}
	f.outStarted = true
	if f.r.wrote && f.wantsContext() {
		f.writeGroupSep()
	}
	f.r.wrote = true
}

func (f *fileSearch) writeSelected(start int, line []byte) {
	f.outStart()
	abs := f.base + int64(start)
	f.writePrefix(abs, ':')
	f.writeBody(line, f.mb()[start:start+len(line)], true)
	f.st.printed = abs + int64(len(line)) + 1
}

func (f *fileSearch) writeContext(start int, line []byte) {
	f.outStart()
	abs := f.base + int64(start)
	f.writePrefix(abs, '-')
	f.writeBody(line, f.mb()[start:start+len(line)], false)
	f.st.printed = abs + int64(len(line)) + 1
}

func (f *fileSearch) writeGroupSep() {
	f.r.out.WriteString(f.r.col.wrap(f.r.col.se, "--"))
	f.r.out.WriteByte('\n')
	f.r.wrote = true
}

func (f *fileSearch) writePrefix(abs int64, sep byte) {
	o, col := f.r.o, f.r.col
	if f.st.showName {
		f.r.out.WriteString(col.wrap(col.fn, f.st.name))
		f.r.out.WriteString(col.wrap(col.se, string(sep)))
	}
	if o.lineNumber {
		f.r.out.WriteString(col.wrap(col.ln, strconv.FormatInt(f.lineNo(abs), 10)))
		f.r.out.WriteString(col.wrap(col.se, string(sep)))
	}
}

// lineNo converts a file offset into a 1-based line number, advancing a cursor
// so a run of output lines costs one bytes.Count per line at most.
func (f *fileSearch) lineNo(abs int64) int64 {
	if !f.curInit {
		f.curAbs, f.curNo, f.curInit = f.base, f.linesSeen+1, true
	}
	if abs >= f.curAbs && abs <= f.base+int64(len(f.work)) {
		lo := f.curAbs - f.base
		hi := abs - f.base
		if lo >= 0 && hi >= lo {
			f.curNo += int64(bytes.Count(f.work[lo:hi], []byte{'\n'}))
			f.curAbs = abs
			return f.curNo
		}
	}
	if abs < f.base {
		return f.curNo
	}
	n := f.linesSeen + int64(bytes.Count(f.work[:abs-f.base], []byte{'\n'})) + 1
	f.curAbs, f.curNo = abs, n
	return n
}

func (f *fileSearch) writeBody(line, ml []byte, selected bool) {
	col, out := f.r.col, f.r.out
	if !col.enabled || !selected {
		out.Write(line)
		out.WriteByte('\n')
		return
	}
	pos := 0
	for {
		s, e := f.r.m.Index(ml, pos)
		if s < 0 {
			break
		}
		if ok, _ := f.acceptInLine(line, s, e); ok && e > s {
			out.Write(line[pos:s])
			out.WriteString(col.wrap(col.ms, string(line[s:e])))
			pos = e
			continue
		}
		pos = s + 1
		if pos > len(line) {
			break
		}
	}
	out.Write(line[pos:])
	out.WriteByte('\n')
}

func (r *runner) writeMatchLine(f *fileSearch, abs int64, m []byte) {
	f.writePrefix(abs, ':')
	r.out.WriteString(r.col.wrap(r.col.ms, string(m)))
	r.out.WriteByte('\n')
}

func (f *fileSearch) finish() {
	r, o, st := f.r, f.r.o, f.st
	if st.count > 0 {
		r.any = true
	}
	if f.binary && o.binaryMode == 'w' {
		st.count = 0
	}
	switch {
	case o.quiet:
		return
	case o.count:
		if st.showName {
			r.out.WriteString(r.col.wrap(r.col.fn, st.name))
			r.out.WriteString(r.col.wrap(r.col.se, ":"))
		}
		fmt.Fprintf(r.out, "%d\n", st.count)
	case o.withMatch:
		if st.count > 0 {
			r.out.WriteString(r.col.wrap(r.col.fn, st.name))
			r.out.WriteByte('\n')
		}
	case o.without:
		if st.count == 0 {
			r.out.WriteString(r.col.wrap(r.col.fn, st.name))
			r.out.WriteByte('\n')
		}
	case f.binary && o.binaryMode == 'b' && st.count > 0:
		fmt.Fprintf(r.errw, "%s: %s: binary file matches\n", r.prog, st.name)
	}
}

// ---- colours --------------------------------------------------------------

type colours struct {
	enabled bool
	erase   bool
	ms, mc  string
	sl, cx  string
	fn, ln  string
	bn, se  string
}

func newColours(o *options, stdout io.Writer) *colours {
	c := &colours{erase: true, ms: "01;31", mc: "01;31", fn: "35", ln: "32", bn: "32", se: "36"}
	if env := os.Getenv("GREP_COLORS"); env != "" {
		for _, item := range strings.Split(env, ":") {
			kv := strings.SplitN(item, "=", 2)
			key := kv[0]
			val := ""
			if len(kv) == 2 {
				val = kv[1]
			}
			switch key {
			case "ms":
				c.ms = val
			case "mc":
				c.mc = val
			case "sl":
				c.sl = val
			case "cx":
				c.cx = val
			case "fn":
				c.fn = val
			case "ln":
				c.ln = val
			case "bn":
				c.bn = val
			case "se":
				c.se = val
			case "ne":
				c.erase = false
			}
		}
	} else if v := os.Getenv("GREP_COLOR"); v != "" {
		c.ms, c.mc = v, v
	}
	switch o.color {
	case "always":
		c.enabled = true
	case "never":
		c.enabled = false
	default:
		c.enabled = isTerminal(stdout)
	}
	return c
}

func (c *colours) wrap(code, text string) string {
	if !c.enabled || code == "" {
		return text
	}
	start := "\x1b[" + code + "m"
	if c.erase {
		start += "\x1b[K"
	}
	end := "\x1b[m"
	if c.erase {
		end += "\x1b[K"
	}
	return start + text + end
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	var t syscall.Termios
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&t)), 0, 0, 0)
	return errno == 0
}
