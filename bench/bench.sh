#!/usr/bin/env bash
# Measure spoke's grep against GNU grep on the same bytes and the same flags.
#
#   bench/bench.sh <corpus-file> [runs]
#
# Alternates GNU and spoke run by run (ABBA), takes the median of each, and
# prints both times and both throughputs plus the ratio of the medians (above
# 1.0 means spoke is slower). It
# refuses to report a number while the load average is above 6: a timing taken
# under another lane's compile measures the compiler, not the tool.
set -u

corpus=${1:?usage: bench.sh <corpus-file> [runs]}
runs=${2:-5}
here=$(cd "$(dirname "$0")/.." && pwd)
spoke=${SPOKE:-$here/bin/spoke}
gnu=${GNU:-/usr/bin/grep}

bytes=$(stat -c %s "$corpus")
load=$(awk '{print $1}' /proc/loadavg)
awk -v l="$load" 'BEGIN { exit (l > 6.0) ? 1 : 0 }' || {
  echo "bench: load average $load is above 6 — not measuring (house rule)"
  exit 3
}

median() {
  sort -n | awk '{ v[NR]=$1 } END { if (NR%2) print v[(NR+1)/2]; else print (v[NR/2]+v[NR/2+1])/2 }'
}

now_ms() { date +%s%N; }

run_case() {
  local name="$1"; shift
  local g_times=() s_times=()
  local i
  for i in $(seq 1 "$runs"); do
    local t0 t1
    t0=$(now_ms); "$gnu" "$@" > /dev/null 2>&1 || true; t1=$(now_ms)
    g_times+=($(( (t1 - t0) / 1000 )))
    t0=$(now_ms); "$spoke" "$@" > /dev/null 2>&1 || true; t1=$(now_ms)
    s_times+=($(( (t1 - t0) / 1000 )))
    # and back the other way, so neither tool gets the warm side of every pair
    t0=$(now_ms); "$spoke" "$@" > /dev/null 2>&1 || true; t1=$(now_ms)
    s_times+=($(( (t1 - t0) / 1000 )))
    t0=$(now_ms); "$gnu" "$@" > /dev/null 2>&1 || true; t1=$(now_ms)
    g_times+=($(( (t1 - t0) / 1000 )))
  done
  local gm sm
  gm=$(printf '%s\n' "${g_times[@]}" | median)
  sm=$(printf '%s\n' "${s_times[@]}" | median)
  awk -v name="$name" -v gm="$gm" -v sm="$sm" -v bytes="$bytes" '
    BEGIN {
      gb = bytes / gm
      sb = bytes / sm
      printf "| %-34s | %8.2f | %8.2f | %8.2f | %8.2f | %6.2f |\n", name, gm/1000, sm/1000, gb, sb, sm/gm
    }'
}

echo "corpus: $corpus ($bytes bytes), runs: $runs, load: $load"
echo "| case                               | gnu ms   | spoke ms | gnu MB/s   | spoke MB/s | ratio |"
echo "|------------------------------------|----------|----------|------------|------------|-------|"
run_case "fixed string, dense (-c)" -c class "$corpus"
run_case "fixed string, absent (-c)" -c zzqq "$corpus"
run_case "regex ^the.*dog\$ (-c)" -cE "^the.*dog$" "$corpus"
run_case "case-insensitive literal (-ci)" -ci class "$corpus"
run_case "count with -n (-cn)" -cn class "$corpus"
load_end=$(awk '{print $1}' /proc/loadavg)
echo "load after: $load_end"
