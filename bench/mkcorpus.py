#!/usr/bin/env python3
"""Write a deterministic text corpus for bench/bench.sh.

    bench/mkcorpus.py <out-file> [megabytes]

Words come from a fixed list and a fixed-seed LCG, so every machine and every
run gets the same bytes. About one line in twenty carries "class" and about
one line in fifty reads "the <word> dog", which is what the bench cases look
for.
"""
import sys

words = (
    "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi "
    "omicron pi rho sigma tau upsilon phi chi psi omega red green blue cyan "
    "magenta yellow black white north south east west spring summer autumn winter"
).split()


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        return 2
    out = sys.argv[1]
    mb = int(sys.argv[2]) if len(sys.argv) > 2 else 60
    target = mb * 1024 * 1024
    state = 12345
    written = 0
    lines = []
    n = 0
    with open(out, "w") as fh:
        while written < target:
            state = (state * 1103515245 + 12345) & 0x7FFFFFFF
            nlines = 12 + (state % 9)
            chunk = []
            for i in range(nlines):
                state = (state * 1103515245 + 12345) & 0x7FFFFFFF
                length = 4 + (state % 7)
                parts = []
                for j in range(length):
                    state = (state * 1103515245 + 12345) & 0x7FFFFFFF
                    parts.append(words[(state >> 8) % len(words)])
                n += 1
                if n % 20 == 0:
                    parts.insert(n % length, "class")
                if n % 50 == 0:
                    parts = ["the"] + parts[:3] + parts[4:] + ["dog"]
                chunk.append(" ".join(parts))
            text = "\n".join(chunk) + "\n"
            fh.write(text)
            written += len(text)
    print(f"{out}: {written} bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main())
