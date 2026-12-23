# spoke

A rewrite of `grep` and the core unix utilities **in tandem**, installable with
`loki add spoke`.

One repository, one binary called `spoke` that dispatches on the name it was
invoked under, busybox style, plus the real names installed as symlinks by
`loki`, so `grep`, `sort` and `wc` on the `PATH` can be ours.

## Status

In progress: the tandem implementation is being ported now. `grep` is first
because it is the hard one — the flag surface (`-r -n -i -v -c -l -o -w -x -F
-E -A -B -C -m --color`), the literal fast path kept apart from the regex path,
GNU's exit codes, and GNU's exact colour sequences, all held to a differential
test against the real GNU tool on the same inputs.

The specification and the test are portable artefacts: 108 cases that run GNU
grep 3.12 and coreutils 9.12 and require identical stdout bytes and identical
exit status, including the awkward ones (`-c` on a file with no trailing
newline, context across a read boundary, binary detection per read buffer,
`-o` with empty matches, BRE `\|` and `\{n,m\}`, the exact stderr shape).

## Layout (as it lands)

```
package.tdm      manifest, the shape loki reads
src/main.tdm     multicall dispatch
src/grep.tdm     the searcher
src/pattern.tdm  literal and regex engines
tests/           one .tdm case per behaviour, plus the GNU diff suite
```

## Build and test

```sh
make            # tandem build src/main.tdm -o bin/spoke
make test       # every tests/*.tdm under that binary, 1 on the first failed assert
```

## Installing the tool names

`spoke` installs as one file; `loki` creates the symlinks. The manifest asks for
them with `bin` and `links`, which loki v1 does not yet read (spec decision 8
leaves binary packages out of v1) — that gap is reported, not worked around.
