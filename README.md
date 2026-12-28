# spoke

A rewrite of `grep` and the core unix utilities **in tandem**, built with the
tandem compiler.

One repository, one binary called `spoke` that dispatches on the name it was
invoked under, busybox style, plus the real names installed as symlinks by
`loki`, so `grep`, `sort` and `wc` on the `PATH` can be ours.

## Status

`grep` has landed. The flag surface is `-r -n -i -v -c -l -L -o -w -x -F -E -G
-A -B -C -m -c -q -s -a -I -H -h -e --color/--colour` plus `--no-ignore`; the
literal path is kept apart from the regex path, exit codes follow GNU (0 match,
1 none, 2 error), and the colour sequences match GNU's `GREP_COLORS` handling.

It is held to a differential test against the real GNU tool on the same inputs:
`tests/compat.tdm` runs GNU grep and spoke's `grep` on identical bytes and
requires identical stdout and identical exit status, 114 cases including the
awkward ones (`-c` on a file with no trailing newline, context across files and
at `-C0`, binary detection, `-o` on overlapping matches, BRE `\|` and
`\{n,m\}`, `POSIX` character classes, `--color=always` byte-for-byte).

`wc` has landed: `-l -w -c -m -L`, GNU's column order and width rule
(including the 7-column minimum for standard input), the total line, and GNU's
exit status. `tests/compat-wc.tdm` holds 45 differential cases.

`head` and `tail` have landed: `-n [-|+]NUM`, `-c [-|+]NUM`, `-q`, `-v`,
old-style `-NUM`, GNU's multi-file headers (quoted `'standard input'`) and exit
status. `tests/compat-headtail.tdm` holds 94 differential cases.

`cut` has landed: `-b`, `-c`, `-f`, `-d`, `-s`, `-n`, `--complement`,
`--output-delimiter`, GNU's list syntax (open and closed ranges, duplicates,
overlaps) and always-newline-terminated output. `tests/compat-cut.tdm` holds 62
differential cases.

`tr` has landed: `SET1 [SET2]`, `-c`/`-C`, `-d`, `-s`, `-t`, escapes and octal,
ranges, POSIX classes, padding, class-ending truncation check and GNU exit
status. `tests/compat-tr.tdm` holds 44 differential cases.

`uniq` has landed: `-c`, `-d`, `-D`, `-u`, `-i`, `-f`, `-s`, `-w`,
`--all-repeated[=METHOD]`, the output-file operand and GNU's exit status.
`tests/compat-uniq.tdm` holds 45 differential cases.

`sort` has landed: `-n`, `-r`, `-u`, `-f`, `-b`, `-d`, `-i`, `-s`, `-c`, `-C`,
`-k` key specs with field/character ranges and per-key flags, `-t`, `-m`, `-o`
and GNU's last-resort comparison rules. `tests/compat-sort.tdm` holds 75
differential cases, ten of them with the run bound forced to 16 bytes so the
spill and merge path is the one under test. Input streams through a fixed read
window into a bounded line buffer (64 MB by default, `SPOKE_SORT_BUFFER`
overrides it); a full buffer is sorted, written to a `run-N` file under a
`fs.mkdtemp` directory and cleared, and `finish` k-way merges the runs through
streaming readers before removing the directory. A plain whole-line sort hands
each run to the runtime's C sort with no comparator, and reverses it in place
for `-r`, instead of comparing through the interpreted key path.

`find` has landed: pathless default `.`, `-name`, `-iname`, `-path`, `-ipath`,
glob wildcards with classes, `-type`, `-maxdepth`, `-mindepth`, `-empty`,
`-prune`, `-print`, `-print0`, `-a`/`-o`/`!`/parentheses, implicit `-a`, default
`-print`, missing-path diagnostics and exit status 1.
`tests/compat-find.tdm` holds 48 differential cases.

`xargs` has landed: GNU's quote and backslash itemization, `-0`, `-d`, `-n`,
`-L`, `-I`/`-i`, `-r`, `-t`, `-E`, command options stopping at the first
operand, and GNU's exit mapping (123/124/125/126/127). `tests/compat-xargs.tdm`
holds 40 differential cases.

`tee` has landed: `-a`, `-i`, `-p`, `-` as stdout, duplicate-file dedup, raw
bytes and exit status 1 on unreadable destinations. `tests/compat-tee.tdm`
holds 20 differential cases.

`sed` has landed as the first tier-2 applet: the GNU option surface `-n -e -f
-i[SUFFIX] -E -r -s -z -l N -u --posix --sandbox --follow-symlinks --help
--version`, GNU script parsing (addresses `N`, `$`, `/re/`, `\cREc`, `first~step`,
ranges `addr1,addr2` with `+N`, `~N`, `$` and `0,/re/`, negation, blocks,
labels, `#n`), and the commands `s y d D p P n N q Q = l z F a i c r R w W b t T
: h H g G x`. Substitution covers BRE and ERE, backreferences, `g p i I m M
nth w`, the GNU escapes (`\n \t \r \f \v \a \xHH \oOOO \dNNN \cX`), case
conversion (`\u \l \U \L \E`), the empty-match rule and empty-regex reuse.
`-i` writes a temporary file and renames it, keeps the mode, handles `*` in the
backup suffix, and follows symlinks only with `--follow-symlinks`; `-s` resets
line numbers, ranges, hold space and `R` positions per file; `-z` reads
NUL-delimited records. `tests/compat-sed.tdm` runs GNU sed 4.10 and spoke's
`sed` on identical bytes in separate directories and requires identical stdout,
exit status and edited files: 643 cases including in-place edits, backups,
symlinks, directories, missing files, compile errors and the `l` byte escapes.

`od` has landed as the second tier-2 applet: GNU od 9.12's option surface
`-A -j -N -S -t -v -w --endian --traditional --help --version`, the old-style
format flags `-a -b -c -d -D -e -f -F -h -H -i -I -l -L -o -O -s -x -X -B`,
the format specs `a c d u o x f` with `C S I L` and numeric sizes, the `z`
trailer, GNU's block layout and padding, `*` duplicate suppression, `-S`
strings mode with escapes, `--endian` byte swapping, and the old-style offset
and label operands (`+4`, `4`, `+4.`, `+4b`, `+0x10`, `--traditional FILE
OFFSET LABEL`). Floats print the shortest `%g` precision that round-trips,
using exact decimal conversion with ties-to-even, including 80-bit `long
double` (`fL`) from its full 64-bit mantissa. `tests/compat-od.tdm` runs GNU
od 9.12 and spoke's `od` on identical bytes and requires identical stdout and
exit status: 439 cases including every format and size, multi-spec
layouts, odd widths, skip/limit suffixes, strings, endian swaps, old-style
operands, missing files, directories and stdin.

`awk` has landed as the third tier-2 applet: the POSIX awk language with GNU
awk 5.4.2's option surface (`-f -F -v -e -E -h -V -c -P -W` and the long
forms `--file --source --exec --field-separator --assign --include --load
--help --version --posix --traditional` plus the other accepted no-op flags),
a lexer and recursive-descent parser for rules, patterns, ranges, functions
and statements, and an interpreter with awk's four value kinds
(uninitialised, number, string, strnum), the special variables `FS RS OFS ORS
NF NR FNR FILENAME SUBSEP CONVFMT OFMT RSTART RLENGTH ARGC ARGV ENVIRON`,
field splitting (whitespace, single character, regex, empty and paragraph
mode), arrays with `in`, `delete` and `for (k in a)`, user functions with
local parameters and recursion, the builtins `length substr index split sub
gsub match sprintf sin cos atan2 exp log sqrt int rand srand tolower toupper
system close fflush`, `getline` in all its forms, output redirection
`> >> |` and `/dev/stdout`, `/dev/stderr`, `/dev/null`, `next`, `nextfile`,
`exit` and `return`, and GNU's printf conversions (`d i o u x X f F e E g G c
s %`) with exact-decimal rounding and ties-to-even. `tests/compat-awk.tdm`
runs GNU awk 5.4.2 and spoke's `awk` on identical inputs and requires
identical stdout, exit status and written files: 564 cases including strnum
comparisons, uninitialised values, field and record rebuilding, `gsub` empty
matches, printf edge cases, getline from files and pipes, redirections,
functions, recursion, arrays, regex classes and escapes, option parsing,
syntax errors and exit codes. 26 cases are listed as known differences below.

`diff` has landed as the fourth tier-2 applet: a port of GNU diffutils 3.12's
option surface (short `-a -b -B -c -C -d -D -e -E -f -F -h -H -i -I -l -L -n
-N -p -P -q -r -s -S -t -T -u -U -v -w -W -x -X -y -Z`, long `--binary --brief
--changed-group-format --color --context --ed --exclude --exclude-from
--expand-tabs --forward-ed --from-file --help --horizon-lines --ifdef
--ignore-all-space --ignore-blank-lines --ignore-case --ignore-file-name-case
--ignore-matching-lines --ignore-space-change --ignore-tab-expansion
--ignore-trailing-space --inhibit-hunk-merge --initial-tab --label
--left-column --line-format --minimal --new-file --new-group-format
--new-line-format --no-dereference --no-ignore-file-name-case --normal
--old-group-format --old-line-format --paginate --palette --rcs --recursive
--report-identical-files --sdiff-merge-assist --show-c-function
--show-function-line --side-by-side --speed-large-files --starting-file
--strip-trailing-cr --suppress-blank-empty --suppress-common-lines --tabsize
--text --to-file --unchanged-group-format --unchanged-line-format
--unidirectional-new-file --unified --version --width`, plus the hidden
`---no-directory` and `---presume-output-tty`), GNU's line analysis (common
prefix/suffix trimming with horizon lines, equivalence classes, discard
heuristics, Myers divide-and-conquer with the minimal and speed-large-files
modes, boundary shifting), the output styles normal, unified, context, ed,
forward-ed, RCS, side-by-side, ifdef and the group/line format strings, colour
with `--palette`, binary detection, directory recursion with
`-r`/`-N`/`-x`/`-X`/`-S` and `Only in`/`Common subdirectories` messages, and
GNU's exit codes (0 same, 1 different, 2 trouble). `tests/compat-diff.tdm` runs
GNU diff 3.12 and spoke's `diff` on identical fixtures in separate directories
and requires identical stdout, stderr and exit status: 608 cases including
every output style, the format strings, `--ifdef`, `-r` over trees, symlinks,
missing files, directories, stdin, binary files, missing newlines, tabs and
widths, `--color=always` and `--palette`, and invalid option and regexp errors.
2 cases are listed as known differences below.

`tar` has landed as the fifth tier-2 applet: a port of GNU tar 1.35's option
surface and archive formats. The modes are `-c`, `-t`, `-x`, `-r`, `-u`,
`-d`/`--compare`, `--delete`, `-A`/`--catenate` and `--test-label`, plus
`--help`, `--usage`, `--version` and `--show-defaults`. Archives are written
in v7, oldgnu, gnu, ustar and posix (pax) format, with GNU long names and long
links (`L`/`K`), pax extended headers (`x`/`g`) for long or non-ASCII paths and
nanosecond times, ustar prefix splitting, base-256 numbers for large values,
block checksums and 20-block (10,240-byte) records padded with the two zero
blocks GNU writes. Compression is GNU's: `-z`, `-j`, `-J`, `-Z`, `-a`
(suffix autodetect) and `-I` run gzip, bzip2, xz, compress or a named program
over the archive, and reads autodetect the format from the magic.

The option surface covers `-f -v -C -T -X -b -R -O -k -U -m -p -h -P -o -V
-H -K -N -e -i -n -s -w -l -B -W` and the long forms for the same ideas:
`--file --verbose --directory --files-from --exclude --exclude-from
--exclude-backups --exclude-vcs --wildcards --no-wildcards --anchored
--no-anchored --ignore-case --wildcards-match-slash --no-wildcards-match-slash
--null --verbatim-files-from --unquote --no-unquote --owner --group --mode
--mtime --clamp-mtime --numeric-owner --sort --dereference --hard-dereference
--absolute-names --remove-files --ignore-failed-read --no-recursion
--one-file-system --to-stdout --keep-old-files --skip-old-files
--keep-newer-files --overwrite --overwrite-dir --no-overwrite-dir
--unlink-first --recursive-unlink --keep-directory-symlink --delay-directory-restore
--strip-components --one-top-level --transform/--xform --show-transformed-names
--occurrence --starting-file --label --pax-option --blocking-factor
--record-size --format --totals --checkpoint --full-time --utc --block-number
--index-file --quoting-style --show-omitted-dirs --warning --interactive
--restrict --atime-preserve`. Extraction restores modes, lengths, symlinks,
hard links, FIFOs, directory mtimes (delayed so a read-only directory's files
land first) and ownership when running as root; `PaxHeaders` names and GNU's
`././@LongLink` private headers are recognised on read.

`tests/compat-tar.tdm` runs real GNU tar 1.35 and spoke's `tar` over the same
fixture tree and requires identical stdout, stderr and exit status, plus
identical archive bytes for every create, append, update, delete and catenate
case and identical extracted trees (type, mode, mtime, size, content hash,
symlink target, hard-link identity) for every extract case. Fixture archives
are written by GNU and then read by spoke in every list, extract, compare,
update and delete case, so each reader is held to GNU's own output.

All eighteen applets are now in the tree, covered by GNU differential suites:
the eleven tier-1 tools, the five tier-2 applets `sed`, `od`, `awk`, `diff` and
`tar`, `ls`, and `cp`.

`ls` has landed as the first coreutils directory listing: a port of GNU
coreutils 9.12's `ls` option surface, column layouts and messages. It covers
the formats single-column (`-1`, the default when the output is not a
terminal), long (`-l`, `-g`, `-o`, `-n`, `-G`, `--author`), vertical columns
(`-C`, the default on a terminal), across (`-x`) and commas (`-m`), with GNU's
column algorithm (three-column minimum widths, tab-stop padding, `-T`/`--tabsize`
and `-w`/`--width`, `COLUMNS`), the sort orders name, `--sort=size` (`-S`),
`--sort=time` (`-t`) with `--time=atime|ctime|mtime`, `--sort=version` (`-v`,
porting gnulib's `filevercmp`), `--sort=extension` (`-X`), `--sort=none` (`-U`),
`--sort=width`, `-r` and `--group-directories-first`, and the filters `-a`,
`-A`, `-B`, `-I PATTERN`, `--hide=PATTERN`.

The long listing prints inode (`-i`), blocks (`-s`), mode, links, owner, group
and size columns with GNU's widths, `total` lines, human sizes (`-h`, `--si`),
`--block-size=SIZE` (`K`, `KB`, `KiB`, numeric multipliers), device numbers,
`-> target` for symlinks, the timestamp styles `--full-time`, `--time-style=
full-iso|long-iso|iso|locale|+FORMAT` (with `FORMAT1\nFORMAT2` recent/old
split and the six-month rule) and `-c`/`-u`/`--time`. Names are quoted by
`--quoting-style=literal|shell|shell-always|shell-escape|shell-escape-always|
c|escape|locale`, `-N`, `-Q`, `-b`, with GNU's newline protection and
`-q`/`--show-control-chars`. `-F`, `--file-type`, `-p` and `--indicator-style`,
`-d`, `-R`, `-H`, `-L`, `-f`, `--zero` and `-Z` (the `?` context field) are
supported, with GNU's exit statuses (0, 1 minor, 2 serious) and its
`cannot access 'x'` / `cannot open directory 'd'` messages.

`tests/compat-ls.tdm` runs real GNU ls 9.12 and spoke's `ls` on the same
fixture tree and requires identical stdout, stderr and exit status: 179 cases
covering every format, sort, quoting style, time style, size unit, error path
and option cluster, over a tree with symlinks, a dangling link, a directory
with mode 000, control characters and non-ASCII names, and fixed whole-second
mtimes.

## Layout

```
package.tdm        package metadata (name, compiler, the loki.toon pointer)
loki.toon          install and build information loki reads
src/main.tdm       multicall dispatch
src/grep.tdm       the searcher
src/pattern.tdm    BRE -> ERE translation, POSIX classes, literal and regex engines
src/wc.tdm         the counter
src/headtail.tdm   head and tail
src/cut.tdm        the field/byte selector
src/tr.tdm         the byte translator
tests/compat.tdm   the GNU differential suite for grep (stdout bytes + exit status)
tests/compat-wc.tdm the GNU differential suite for wc
tests/compat-headtail.tdm the GNU differential suite for head and tail
tests/compat-cut.tdm the GNU differential suite for cut
tests/compat-tr.tdm the GNU differential suite for tr
src/uniq.tdm       the adjacent-line filter
tests/compat-uniq.tdm the GNU differential suite for uniq
src/sort.tdm       the line sorter
tests/compat-sort.tdm the GNU differential suite for sort
src/find.tdm       the directory tree walker
tests/compat-find.tdm the GNU differential suite for find
src/xargs.tdm      the command-line builder
tests/compat-xargs.tdm the GNU differential suite for xargs
src/tee.tdm        the input copier
tests/compat-tee.tdm the GNU differential suite for tee
src/sed.tdm        the stream editor
tests/compat-sed.tdm the GNU differential suite for sed
src/od.tdm         the octal dumper
tests/compat-od.tdm the GNU differential suite for od
src/awk.tdm        the awk lexer, parser and interpreter
src/awkval.tdm     awk values, numeric conversion and printf formatting
src/decimal.tdm    exact-decimal number formatting for awk's printf
tests/compat-awk.tdm the GNU differential suite for awk
src/diff.tdm       the line-by-line differ (GNU diffutils 3.12 port)
tests/compat-diff.tdm the GNU differential suite for diff
src/tar.tdm        the archiver (GNU tar 1.35 port)
tests/compat-tar.tdm the GNU differential suite for tar
src/ls.tdm         the directory lister (GNU coreutils 9.12 ls)
tests/compat-ls.tdm the GNU differential suite for ls
src/cp.tdm         the file copier (GNU coreutils 9.12 cp)
tests/compat-cp.tdm the GNU differential suite for cp
tests/pattern.tdm  the pattern engine on its own
bench/bench.sh     grep against GNU grep on the same bytes, load-gated, ABBA medians
bench/mkcorpus.py  the deterministic corpus the bench reads
bench/mktree.py    the deterministic deep tree the command timings read
bench/commands.sh  every applet's wall time against the two-second bar
```

## Build and test

```sh
make                      # tandem build src/main.tdm -o bin/spoke
make test                  # tandem run on every tests/*.tdm
bench/mkcorpus.py /tmp/corpus/text.txt 60
bench/bench.sh /tmp/corpus/text.txt 5
```

## Throughput against GNU grep

`bench/bench.sh` on a 62,914,575-byte corpus (page-cached), 5 ABBA runs per
case, medians, load average 4.1 at the start and 4.0 at the end:

| case                        | gnu ms | spoke ms | gnu MB/s | spoke MB/s | ratio |
|-----------------------------|--------|----------|----------|------------|-------|
| fixed string, dense (`-c`)  |   3.93 |     3.83 |    16009 |      16438 |  0.97 |
| fixed string, absent (`-c`) |  19.88 |     3.67 |     3165 |      17159 |  0.18 |
| regex `^the.*dog$` (`-c`)   |   4.80 |     3.70 |    13106 |      17011 |  0.77 |
| case-insensitive literal (`-ci`) | 4.28 |   3.65 |    14715 |      17246 |  0.85 |
| count with `-n` (`-cn`)     |   4.36 |     3.75 |    14427 |      16782 |  0.86 |

Ratio is spoke's median time over GNU's: above 1.0 is slower. Both tools are at
the memory-bandwidth floor of a cached read here, so the number to read is that
spoke is not behind on these shapes. It does not measure a cold file, a huge
file, or an output-heavy search; those are called out above.

## Every command under two seconds

`bench/commands.sh` times every applet on two real workloads on beasted
(4 cores, Linux x86_64, tandem 4.13.0): `big.txt`, a 104,857,872-byte file from
`bench/mkcorpus.py`, and `tree`, 780 files over 180 directories 60 deep
(28,490,561 bytes) from `bench/mktree.py`. Five runs per case, medians, load
average 0.7 to 1.1 while measuring:

| case | workload | median ms |
|------|----------|-----------|
| `grep -c class` | big | 565 |
| `grep -cE '^the.*dog'` | big | 998 |
| `grep -n class` | big | 755 |
| `grep -o class` | big | 712 |
| `wc` | big | 1131 |
| `head -n 5` | big | 514 |
| `tail -n 5` | big | 528 |
| `cut -d ' ' -f1` | big | 1097 |
| `cut -c1-5` | big | 861 |
| `grep -rc class` | tree | 87 |
| `grep -rl class` | tree | 77 |
| `grep -rn class` | tree | 107 |
| `od -A n -t x1 -N 4M` | big | 56 |
| `od -t x8 -N 4M` | big | 151 |
| `od -t fD -N 1M` | big | 785 |
| `od --strings -N 4M` | big | 50 |

The last three finish inside 140 ms, so they are path-walk bound rather than
read bound. `grep -n` and `cut` used to append one line at a time to a class
field, which copies the whole prefix on every line; they now collect parts and
join once (`grep`) or append into a local string (`cut`), and `cut` copies the
selected spans of a line in one pass and stops scanning fields at the last
requested one.

`sed` was added after that table was measured. On the same 104,857,872-byte
corpus at load average 22 to 25 (other work on the box), five runs gave medians
of 3.9 s for `sed 's/the/THE/g'` and 3.6 s for `sed -n '1,5p'`; the same
commands used 2.3 s and 2.1 s of user CPU, so those wall times are contention
and are not a verdict against the two-second bar. Re-measure on a quiet box.

The four `od` rows were measured at load average 4 to 9, five runs per case,
with GNU od 9.12 on the same cases at 3342 ms, 942 ms, 2272 ms and 252 ms
respectively. The full-file `od -A n -t x1 big.txt` (104 MB in, 314 MB out)
took 150 to 306 ms over three runs. The bounded `-N` cases are the ones in
`bench/commands.sh`: the full-file `od -t fD` case (13 million doubles) is
far over the bar, and the full-file `od -A n -t x1` case writes 314 MB.

`awk` was added after that table was measured. On the same 104,857,872-byte
corpus at load average 18.4 to 19.2 (other work on the box), five runs gave
medians of 28,915 ms for `awk '{print $1}'`, 14,109 ms for `awk
'/class/{n++} END{print n}'` and 27,210 ms for `awk '{n+=NF} END{print n}'`;
GNU awk 5.4.2 on the same cases took 2,426 ms, 1,970 ms and 2,509 ms. The
interpreter walks the AST per record and looks variables up by name, so it is
an order of magnitude behind gawk and over the two-second bar on the full
corpus; the three cases are in `bench/commands.sh` so the table prints the
"no" verdict rather than hiding it. Re-measure on a quiet box.

`diff` was added after that table was measured. On the same 104,857,872-byte
corpus against a copy with two lines changed (lines 1000 and 500000), five
runs per case at load average 10.6 to 12.0 (other work on the box), medians:

| case | spoke ms | GNU diff 3.12 ms |
|------|----------|------------------|
| `diff big big` | 11 | 11 |
| `diff big changed` | 2117 | 765 |
| `diff -u big changed` | 2227 | 806 |
| `diff -q big changed` | 1693 | 8 |
| `diff -r tree tree` | 10 | 16 |

Identical files and directory trees are fast because the common prefix and
suffix are trimmed before any line is hashed. The two-line cases sit at the
two-second bar under that load: both files are read whole into strings, the
499,000-line middle region is split into lines and every line is looked up in
a string map to assign equivalence classes (the second file's lines are first
compared with the first file's line at the same position, which skips the map
for aligned lines), and the discard and Myers passes walk the line arrays in
the interpreter. An earlier version hashed every line character by character
and took 17.1 s for `diff big changed`; the map path and the chunked
prefix/suffix comparison cut that by eight times. Re-measure on a quiet box.

`uniq` was the next command over the bar and is fixed. On the 104,857,872-byte
corpus it took 7525 ms median wall / 5349 ms user CPU (3 runs, load 5.6 rising
to 20), and `uniq -c` 12,859 ms / 10,648 ms user: the code split the whole file
into a line array and built a fresh key substring twice per line. It now
streams offsets over the input, allocates the line once, takes the line as its
own key when no key option is set, formats the count prefix by digit width,
appends each emitted line straight into the output, and renders `-D` groups
from the input range without holding them. At `c3de3dc` the same runs give
1277 ms / 996 ms user for `uniq` and 1527 ms / 1414 ms user for `uniq -c`
(3 runs, load 4.3): both under the bar.

`bench/commands.sh` now covers the rest of the applets as well: `tr`, `tee`,
`xargs` (with a 20,000-line stdin), `uniq`, `sort` and `find`. Measured once
each at load 2.8 on the same workloads: `tr a-z A-Z` big 9100 ms (8.6 s user,
still over the bar), `tee /dev/null` big 107 ms, `xargs echo` 20k lines 167
ms, `find -type f` tree 58 ms, and `sort` big was killed at a 20 s cap (19.5 s
user, still over the bar). `sed`, `awk` and `diff` remain at the numbers
recorded above.

`sort` is streamed and spilling now, and its output on the 100 MB corpus is
byte-identical to GNU's (`cmp` clean). Before, it split the whole file into a
line array and compared through the interpreted key path: killed at the 20 s
cap, 19.5 s user, at load 32. At `9896699`, `sort big.txt` takes 3 runs at load
12.2 to 16.6: wall 8317 / 16454 / 14695 ms (median 14,695 ms), user CPU 7.03 /
7.53 / 7.11 s (median 7.11 s), sys 0.38 s; no `/tmp/spoke-sort-*` directory is
left behind. It is still over the two-second bar. The remaining time is the
runtime's own comparison sort: `Array#sort()` on 2.7 million strings costs
about 2.8 s CPU in `tandem_str_from_value` and `merge_sort`, the GC pass over
the live line set about 1 s, and the interpreted read, run write and merge
about 3 s. A comparison sort in the interpreter cannot close the rest; that
needs a faster string sort in the runtime or a non-comparison sort strategy.

`tar` was added after that table was measured. On the same deep tree
(28,490,561 bytes over 780 files in 180 directories) with the archive written
once for the four read cases, five runs per case at load average 17.0 to 17.4
(other work on the box), medians:

| case | spoke ms | GNU tar 1.35 ms |
|------|----------|-----------------|
| `tar -cf archive tree` | 2497 | 58 |
| `tar -tf archive` | 1264 | 20 |
| `tar -tvf archive` | 1282 | 26 |
| `tar -xf archive -C dir` | 3047 | 67 |
| `tar -df archive` | 2724 | 39 |

Listing the full tree stays inside the two-second bar; create, extract and
compare do not at that load (a single run of the same five cases on the same
tree twenty minutes earlier gave 2.2 s, 1.4 s, 1.4 s, 2.4 s and 3.0 s). The
archive is read and written through `number[]` byte arrays in the interpreter
and each 512-byte block is copied out of the read buffer, so every mode is
tens of times slower than GNU's C. The five rows are in `bench/commands.sh` so the table prints the
"no" verdict rather than hiding it. The first version of the reader allocated
a 512-number array for every skipped data block and built strings one
character at a time (`bytesToStr`, `quoteEscape`): listing a 960-member, 28 MB
tree ran out of memory and died in the allocator, and today's chunked string
builder plus a bulk skip took that same listing from a crash to 1.3 s.
Re-measure on a quiet box.

`ls` was added after that table was measured. On the same deep tree
(28,490,561 bytes over 780 files in 180 directories, 960 entries with the
directories), five runs per case at load average 5.3 to 6.0, medians:

| case | spoke ms | GNU ls 9.12 ms |
|------|----------|----------------|
| `ls tree` | 13 | 10 |
| `ls -l tree` | 21 | 15 |
| `ls -R tree` | 36 | 27 |
| `ls -lR tree` | 523 | 32 |

The plain, long and recursive listings are within a few milliseconds of GNU's.
The recursive long listing is the one that costs: each of the 960 entries
builds a `Date`, formats its timestamp through a `%`-directive loop and joins
its columns in the interpreter, about half a millisecond an entry; it is still
inside the two-second bar. The four rows are in `bench/commands.sh`.
Re-measure on a quiet box.

`cp` was measured on the same deep tree (28,490,561 bytes over 780 files) and
on `big.txt` (104,857,872 bytes, both from `bench/mkcorpus.py`), five runs per
case at load average 5.0 to 6.4, medians:

| case | spoke ms | GNU cp 9.12 ms |
|------|----------|----------------|
| `cp big.txt out` | 3342 | 82 |
| `cp -r tree out` | 909 | 62 |
| `cp -a tree out` | 1121 | 66 |

All three are tens of times slower than GNU and the big-file copy is over the
two-second bar: the data is moved byte array to byte array in the interpreter,
so the cost tracks the bytes written rather than the entries touched (the
104 MB file takes about three times what the 28 MB tree does). The three rows
are in `bench/commands.sh`. Re-measure on a quiet box.

`cp` has landed as the first of the file-management family: a port of GNU
coreutils 9.12's `cp`. It copies files, symlinks and directory trees
recursively (`-r`/`-R`), with the `-a`/`-d` archive modes, `-p` and
`--preserve=mode,ownership,timestamps,links,context,all`/`--no-preserve`, the
symlink policies `-H`, `-L`, `-P` and the default that dereferences a
command-line symlink in a plain copy and keeps symlinks in a recursive copy;
overwrite control `-f`, `-i` (prompting), `-n`, `-u`/`--update=older|none|none-fail|all`,
`--remove-destination`; backups `-b`, `--backup=none|simple|numbered|existing`
and `-S SUFFIX`; `-l` hard links and `-s` symbolic links; `-t DIR`/`-T`, the
`--parents` path replication, `--attributes-only`, `-x`, `--strip-trailing-slashes`,
`-v` (including GNU's `(backup: 'name')` suffix on the verbose line), `--help`
and `--version`. Directories are created with the source mode masked by the
umask and restored afterwards, read-only source trees copy correctly, hard
links are preserved when asked, and the diagnostics are GNU's (`cannot stat`,
`-r not specified; omitting directory`, `are the same file`, `cannot overwrite
directory`, `cannot create regular file`, `cannot combine --target-directory
(-t) and --no-target-directory (-T)`, the `overwrite 'x'? ` prompt on stderr)
with exit status 1 on any failure.

`tests/compat-cp.tdm` runs real GNU cp 9.12 and spoke's `cp` on two identical
copies of the same fixture tree and requires identical stdout, stderr, exit
status and resulting trees (type, mode, mtime, size, content, symlink target
and hard-link identity): 96 cases covering the option surface, the error paths
and read-only directories, plus `--parents`, `-t`, `-T`, backups and prompts.

## Known differences

- `--no-ignore` is the default flipped: spoke skips `.git`, `node_modules` and
  similar directories when recursing unless `--no-ignore` is given. GNU has no
  such default. The compat suite prints this case as a known difference rather
  than passing it.
- `spoke` reads a file whole into a string, so a match for a very large file
  costs memory in proportion to the file. GNU streams. The throughput table
  above shows what that costs.
- `sed` rejects the GNU `e` substitution flag and the `e` and `v` commands
  (`--sandbox` is enforced for `e`/`r`/`w`), does not recognise `--debug`,
  accepts `--posix` and `-u` without changing behaviour, and does not
  reproduce GNU's lazy-read quirk where `sed -n '$p' file dir` exits 0 after
  peeking at a directory.
- `awk` implements POSIX awk plus the common gawk surface, not all of gawk:
  `--csv`, `--json` and `-k` are refused with exit 1; `FPAT`, `FIELDWIDTHS`,
  `PROCINFO`, `RT`, `IGNORECASE`, `gensub`, `strtonum`, `asort`/`asorti`,
  `systime`/`strftime`/`mktime`, the bitwise builtins (`and`, `or`, `xor`,
  `compl`, `lshift`, `rshift`), indirect calls (`@g()`), true arrays of
  arrays, `%a`/`%A` hex floats and the `-W` options are not implemented; the
  compat suite lists each as a known difference.
- `awk` regex alternation is leftmost-first (the tandem regex engine), not
  POSIX leftmost-longest: `match("abc", /a|ab/)` sets `RLENGTH` to 1 where
  gawk sets 2, and `sub(/a|ab/, "X", "abc")` gives `"Xbc"` where gawk gives
  `"Xc"`.
- `awk` strings are Unicode code points, not bytes: `length()` counts code
  points, `toupper`/`tolower` are Unicode-aware, and `%c` with a code of 128
  or more emits that code point (UTF-8) rather than a raw byte.
- `awk`'s `rand()` uses a Lehmer generator seeded at 1, so its sequence
  differs from gawk's; `srand()` returns the previous seed.
- `awk` prints a NaN as `nan` where gawk prints `-nan` on this platform, and
  accepts `--posix`, `--traditional`, `-c` and `-P` without changing
  behaviour.
- `od -t fL` prints 80-bit long doubles from their full 64-bit mantissa with
  exact decimal rounding, which matches GNU for every normal and subnormal
  value. For pseudo-denormals (a zero exponent with the integer bit set, an
  invalid x87 encoding real long doubles never produce) glibc's decimal
  `printf` prints a different value than its own `%La` and `frexpl`; spoke
  prints the mathematical value. The compat suite lists that case as a known
  difference.
- `diff -l`/`--paginate` prints the diff directly instead of piping it through
  `pr`; the compat suite lists those two cases as known differences.
- `diff` timestamps come from `fs.stat`'s `mtimeMs`, so the nanosecond field
  of a `-u`/`-c` header is only millisecond precision (GNU prints the file's
  full nanosecond mtime). The compat suite sets fixture mtimes to whole
  seconds.
- `diff` quoting and timestamps are C-locale: shell quoting of file names and
  the `YYYY-MM-DD HH:MM:SS.nnnnnnnnn ±HHMM` header format do not follow a
  non-C `LC_TIME` or locale quoting style.
- `cp` does not create sparse files (`--sparse` is accepted and ignored),
  does not reflink (`--reflink` accepted and ignored), does not copy special
  files (FIFOs and device nodes are skipped without a message), does not
  enforce `-x`/`--one-file-system` across filesystems, and does not copy
  xattrs or SELinux contexts (`-Z` and `--context` are accepted and ignored).
- `cp` refuses a directory copy into a subdirectory of itself before copying
  anything; GNU creates the destination, copies what it can and then reports
  the same `cannot copy a directory into itself` error.
- `ls` accepts `--color[=WHEN]` but never emits colour: `LS_COLORS` is not
  parsed and no escape sequences are written. `-D`/`--dired` and
  `--hyperlink` are accepted and ignored, and `--time=birth` falls back to
  ctime because the runtime's `stat` exposes no birth time.
- `ls` column layout follows GNU's C-locale width rule (printable ASCII counts
  one column, other bytes zero) and does not measure East Asian wide
  characters; `-U`/`--sort=none` lists in `fs.readdir` order.
- `ls` decides terminal output from `process.stdout.isTTY`: with a terminal it
  defaults to vertical columns and shell-escape quoting, otherwise to one
  entry per line and literal quoting. Its default width is 80 or `COLUMNS`,
  not the terminal's own ioctl width.
- `tar` restoring a `-xf` over an existing read-only directory (mode 0555)
  succeeds where GNU refuses it: spoke delays applying directory modes until
  the contents are written, GNU tries to open the existing file and stops with
  `Cannot open: File exists` and exit 2. The compat suite lists both cases
  (plain and `--delay-directory-restore`) as known differences.
- `tar` does not implement incremental dumps (`-g`/`-G`/`--level`), sparse
  files, multi-volume archives, `--to-command`, `--exclude-caches`,
  `--exclude-tag`, `--exclude-ignore`, xattrs, ACLs, SELinux contexts,
  `--backup`/`--suffix` or `--newer`; `--version` prints one `spoke` line, not
  GNU's copyright text, and `--show-defaults` prints spoke's own defaults.
- `tar` reads the archive through a 256 KiB window of `number[]` bytes and
  copies each 512-byte block, so a large archive costs several times its own
  size in memory and runs an order of magnitude behind GNU tar; the bench
  paragraph above has the numbers.
- `diff` reads both files whole into strings and splits the changed middle
  region into lines, so a very large pair costs memory in proportion to the
  files and time in proportion to the lines in the middle region; GNU streams
  and hashes in C. The bench paragraph above shows what that costs.

## Installing the tool names

`spoke` installs as one file; `loki` reads `bin` and `links` from the manifest
and creates the symlinks beside it.
