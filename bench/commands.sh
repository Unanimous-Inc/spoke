#!/usr/bin/env bash
# Time every spoke applet on a real workload against the two-second bar.
#
#   bench/commands.sh <big-file> <tree-dir> [runs] [timeout-seconds]
#
# big-file is a large single file (bench/mkcorpus.py writes one); tree-dir is
# a deep tree (bench/mktree.py writes one). Each case runs `runs` times and the
# table carries the median wall time in milliseconds, the workload size, and
# whether it finished under the bar. A case that exceeds the timeout is printed
# as ">timeout s" instead of being turned into a number it never ran in.
set -u

big=${1:?usage: commands.sh <big-file> <tree-dir> [runs] [timeout-seconds]}
tree=${2:?usage: commands.sh <big-file> <tree-dir> [runs] [timeout-seconds]}
runs=${3:-3}
cap=${4:-30}
here=$(cd "$(dirname "$0")/.." && pwd)
spoke=${SPOKE:-$here/bin/spoke}

big_bytes=$(stat -c %s "$big")
tree_bytes=$(du -sb "$tree" | awk '{print $1}')
tree_files=$(find "$tree" -type f | wc -l)

now_ms() { date +%s%N; }

median_ms() {
  sort -n | awk '{ v[NR]=$1 } END {
    if (NR % 2) print v[(NR + 1) / 2];
    else printf "%.1f", (v[NR / 2] + v[NR / 2 + 1]) / 2
  }'
}

echo "big: $big ($big_bytes bytes)  tree: $tree ($tree_bytes bytes, $tree_files files)  runs: $runs  timeout: ${cap}s  load: $(awk '{print $1}' /proc/loadavg)"
echo
echo "| case | workload | median ms | under 2 s |"
echo "|------|----------|-----------|-----------|"
run_case() {
  local name="$1" workload="$2"; shift 2
  local times=()
  local i t0 t1 ms rc
  for i in $(seq 1 "$runs"); do
    t0=$(now_ms)
    timeout "$cap" "$spoke" "$@" > /dev/null 2>&1
    rc=$?
    t1=$(now_ms)
    ms=$(( (t1 - t0) / 1000000 ))
    if [ "$rc" -eq 124 ]; then
      printf "| %-24s | %s | >%s s (killed) | no |\n" "$name" "$workload" "$cap"
      return
    fi
    times+=("$ms")
  done
  local med
  med=$(printf '%s\n' "${times[@]}" | median_ms)
  local verdict="yes"
  awk -v m="$med" 'BEGIN { exit (m < 2000) ? 0 : 1 }' || verdict="no"
  printf "| %-24s | %s | %8s | %s |\n" "$name" "$workload" "$med" "$verdict"
}

run_stdin_case() {
  local name="$1" workload="$2" input="$3"; shift 3
  local times=()
  local i t0 t1 ms rc
  for i in $(seq 1 "$runs"); do
    t0=$(now_ms)
    timeout "$cap" "$spoke" "$@" < "$input" > /dev/null 2>&1
    rc=$?
    t1=$(now_ms)
    ms=$(( (t1 - t0) / 1000000 ))
    if [ "$rc" -eq 124 ]; then
      printf "| %-24s | %s | >%s s (killed) | no |\n" "$name" "$workload" "$cap"
      return
    fi
    times+=("$ms")
  done
  local med
  med=$(printf '%s\n' "${times[@]}" | median_ms)
  local verdict="yes"
  awk -v m="$med" 'BEGIN { exit (m < 2000) ? 0 : 1 }' || verdict="no"
  printf "| %-24s | %s | %8s | %s |\n" "$name" "$workload" "$med" "$verdict"
}

run_case "grep -c literal"     "big"  grep -c class "$big"
run_case "grep -cE regex"      "big"  grep -cE '^the.*dog' "$big"
run_case "grep -n literal"     "big"  grep -n class "$big"
run_case "grep -o literal"     "big"  grep -o class "$big"
run_case "wc"                  "big"  wc "$big"
run_case "head -n 5"           "big"  head -n 5 "$big"
run_case "tail -n 5"           "big"  tail -n 5 "$big"
run_case "cut -d' ' -f1"       "big"  cut -d ' ' -f1 "$big"
run_case "cut -c1-5"           "big"  cut -c 1-5 "$big"
run_case "sed s///g"           "big"  sed 's/the/THE/g' "$big"
run_case "sed -n 1,5p"         "big"  sed -n '1,5p' "$big"
run_case "od -t x1 -N 4M"      "big"  od -A n -t x1 -N 4194304 "$big"
run_case "od -t x8 -N 4M"      "big"  od -t x8 -N 4194304 "$big"
run_case "od -t fD -N 1M"      "big"  od -t fD -N 1048576 "$big"
run_case "od --strings -N 4M"  "big"  od --strings -N 4194304 "$big"
run_case "awk print \$1"       "big"  awk '{print $1}' "$big"
run_case "awk regex count"     "big"  awk '/class/{n++} END{print n}' "$big"
run_case "awk NF sum"          "big"  awk '{n+=NF} END{print n}' "$big"
run_case "grep -rc class"      "tree" grep -rc class "$tree"
run_case "grep -rl class"      "tree" grep -rl class "$tree"
run_case "grep -rn class"      "tree" grep -rn class "$tree"
run_stdin_case "tr a-z A-Z"    "big"  "$big"  tr a-z A-Z
run_stdin_case "tee /dev/null" "big"  "$big"  tee /dev/null
run_case "uniq"                "big"  uniq "$big"
run_case "uniq -c"             "big"  uniq -c "$big"
run_case "sort"                "big"  sort "$big"
run_case "find -type f"        "tree" find "$tree" -type f
xargs_input=$(mktemp)
head -n 20000 "$big" > "$xargs_input"
run_stdin_case "xargs echo"    "20k lines" "$xargs_input" xargs echo
rm -f "$xargs_input"

# diff needs a second file: a copy of the corpus with two lines changed.
diff_copy=$(mktemp)
sed -e '1000s/.*/changed line one/' -e '500000s/.*/changed line two/' "$big" > "$diff_copy"
run_case "diff identical"      "big"  diff "$big" "$big"
run_case "diff 2 lines"        "big"  diff "$big" "$diff_copy"
run_case "diff -u 2 lines"     "big"  diff -u "$big" "$diff_copy"
run_case "diff -q 2 lines"     "big"  diff -q "$big" "$diff_copy"
run_case "diff -r tree"        "tree" diff -r "$tree" "$tree"
rm -f "$diff_copy"

# tar needs an archive of the corpus tree and a scratch directory to unpack into.
tar_dir=$(mktemp -d)
tar_arc="$tar_dir/corpus.tar"
tar_parent=$(dirname "$tree")
tar_base=$(basename "$tree")
run_case "tar create tree"     "tree" tar -cf "$tar_arc" -C "$tar_parent" "$tar_base"
run_case "tar list tree"       "tree" tar -tf "$tar_arc"
run_case "tar list -tv tree"   "tree" tar -tvf "$tar_arc"
mkdir -p "$tar_dir/ex"
run_case "tar extract tree"    "tree" tar -xf "$tar_arc" -C "$tar_dir/ex"
run_case "tar diff tree"       "tree" tar -df "$tar_arc" -C "$tar_parent"
rm -rf "$tar_dir"

run_case "ls tree"             "tree" ls "$tree"
run_case "ls -l tree"          "tree" ls -l "$tree"
run_case "ls -R tree"          "tree" ls -R "$tree"
run_case "ls -lR tree"         "tree" ls -lR "$tree"

cp_dir=$(mktemp -d)
run_case "cp one file"         "big"  cp "$big" "$cp_dir/big.copy"
run_case "cp -r tree"          "tree" cp -r "$tree" "$cp_dir/tree1"
rm -rf "$cp_dir/tree1"
run_case "cp -a tree"          "tree" cp -a "$tree" "$cp_dir/tree2"
rm -rf "$cp_dir/tree2"
rm -rf "$cp_dir"

echo
echo "load after: $(awk '{print $1}' /proc/loadavg)"
