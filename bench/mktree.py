#!/usr/bin/env python3
"""Write a deterministic deep directory tree for bench/commands.sh.

    bench/mktree.py <out-dir> [depth]

Each level has five 400-line files and two branch directories of four 300-line
files, one of which continues the deep spine. At the default depth of 59 that
is 780 files, 180 directories, a path 60 directories deep and about 26 MB of
text, with roughly one file in seven carrying lines that say "class".
"""
import os
import sys

words = (
    "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi "
    "omicron pi rho sigma tau upsilon phi chi psi omega red green blue cyan "
    "magenta yellow black white north south east west spring summer autumn winter"
).split()


def fill(path, lines, salt):
    state = 12345 + salt
    out = []
    for i in range(lines):
        state = (state * 1103515245 + 12345) & 0x7FFFFFFF
        length = 10 + (state % 20)
        parts = [words[((state >> 8) + j) % len(words)] for j in range(length)]
        if salt % 7 == 0 and i % 5 == 0:
            parts.append("class")
        out.append(" ".join(parts))
    with open(path, "w") as fh:
        fh.write("\n".join(out) + "\n")


def walk(root, path, depth, salt):
    os.makedirs(path, exist_ok=True)
    count = 0
    for k in range(5):
        fill(os.path.join(path, "f%d.txt" % k), 400, salt * 31 + k)
        count += 1
    for b in range(2):
        branch = os.path.join(path, "branch%d" % b)
        os.makedirs(branch, exist_ok=True)
        for k in range(4):
            fill(os.path.join(branch, "g%d.txt" % k), 300, salt * 53 + k + b)
            count += 1
    if depth > 0:
        count += walk(root, os.path.join(path, "deep"), depth - 1, salt + 1)
    return count


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        return 2
    root = sys.argv[1]
    depth = int(sys.argv[2]) if len(sys.argv) > 2 else 59
    os.makedirs(root, exist_ok=True)
    files = walk(root, root, depth, 1)
    print("%s: %d files" % (root, files))
    return 0


if __name__ == "__main__":
    sys.exit(main())
