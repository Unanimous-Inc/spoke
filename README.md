# spoke

A rewrite of `grep` and the core unix utilities **in tandem**, installable with
`loki add spoke`.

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

The next tiers (`sort`, `wc`, `head`/`tail`, `cut`, `tr`, `uniq`, `find`,
`xargs`, `tee`) follow the same shape.

## Layout

```
package.tdm        manifest, the shape loki reads
src/main.tdm       multicall dispatch
src/grep.tdm       the searcher
src/pattern.tdm    BRE -> ERE translation, POSIX classes, literal and regex engines
tests/compat.tdm   the GNU differential suite (stdout bytes + exit status)
tests/pattern.tdm  the pattern engine on its own
bench/bench.sh     grep against GNU grep on the same bytes, load-gated, ABBA medians
bench/mkcorpus.py  the deterministic corpus the bench reads
```

## Build and test

```sh
make                      # tandem build src/main.tdm -o bin/spoke
make test                  # tandem run on every tests/*.tdm
bench/mkcorpus.py /tmp/corpus/text.txt 60
bench/bench.sh /tmp/corpus/text.txt 5
```

## Known differences

- `--no-ignore` is the default flipped: spoke skips `.git`, `node_modules` and
  similar directories when recursing unless `--no-ignore` is given. GNU has no
  such default. The compat suite prints this case as a known difference rather
  than passing it.
- `spoke` reads a file whole into a string, so a match for a very large file
  costs memory in proportion to the file. GNU streams. The throughput table in
  the pull request shows what that costs.

## Installing the tool names

`spoke` installs as one file; `loki` creates the symlinks. The manifest asks for
them with `bin` and `links`, which loki v1 does not yet read (spec decision 8
leaves binary packages out of v1) — that gap is reported, not worked around.
