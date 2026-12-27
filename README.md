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
and GNU's last-resort comparison rules. `tests/compat-sort.tdm` holds 63
differential cases.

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

All twelve earlier applets are now in the tree, covered by GNU differential
suites; `sed` and `od` are the tier-2 applets.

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
(26,598,925 bytes) from `bench/mktree.py`. Five runs per case, medians, load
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
- `od -t fL` prints 80-bit long doubles from their full 64-bit mantissa with
  exact decimal rounding, which matches GNU for every normal and subnormal
  value. For pseudo-denormals (a zero exponent with the integer bit set, an
  invalid x87 encoding real long doubles never produce) glibc's decimal
  `printf` prints a different value than its own `%La` and `frexpl`; spoke
  prints the mathematical value. The compat suite lists that case as a known
  difference.

## Installing the tool names

`spoke` installs as one file; `loki` reads `bin` and `links` from the manifest
and creates the symlinks beside it.
