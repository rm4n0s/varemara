#!/usr/bin/env bash
# Measures the functions of the library that have a SIMD version against the
# code ported from Go, and prints the tables of docs/SIMD.md to the standard
# output.
#
#   scripts/bench-simd.sh [-benchtime 1s] [-count 1] [-bench regexp] [directory...]
#
# Without a directory it takes every package of std whose test files have such a
# pair. A pair is two benchmarks of one function with the same cases,
#
#   BenchmarkIndexByte/64  and  BenchmarkIndexByteGeneric/64
#
# the second one of the ported code; a case is a number of bytes, or a text. The
# script runs them through gcc and through clang with -release, and with the
# native backend, one after the other, -count times over, and takes the least
# time of each. Run it on a machine that does nothing else; where that is not to
# be had, a -count of 5 or more keeps most of what the others do out of the
# numbers, and the load that is printed says what they were measured under.
set -euo pipefail
cd "$(dirname "$0")/.."

time=1s
count=1
bench=.
while true; do
    case "${1:-}" in
    -benchtime) time=$2 ;;
    -count) count=$2 ;;
    -bench) bench=$2 ;;
    *) break ;;
    esac
    shift 2
done
packages=("$@")
if [ ${#packages[@]} = 0 ]; then
    mapfile -t packages < <(grep -rlE --include='*_test.vare' '^func Benchmark[A-Za-z0-9_]+Generic\(' std | xargs -r -n1 dirname | sort -u)
fi
if [ ${#packages[@]} = 0 ]; then
    echo "no package of std has a benchmark of a SIMD version" >&2
    exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/varemara" ./cmd/varemara

names=("gcc" "clang" "native")
flags=("-cc gcc -release" "-cc clang -release" "-backend native")
# The load average, where the system says it.
load() { cut -d' ' -f1-3 /proc/loadavg 2>/dev/null || echo unknown; }

before=$(load)
: >"$work/0"
: >"$work/1"
: >"$work/2"
for ((run = 0; run < count; run++)); do
    for i in 0 1 2; do
        for dir in "${packages[@]}"; do
            # shellcheck disable=SC2086
            "$work/varemara" test ${flags[$i]} -run NoTestHasThisName -bench "$bench" -benchtime "$time" "$dir" >"$work/out" || { cat "$work/out" >&2; exit 1; }
            cat "$work/out" >>"$work/$i"
        done
    done
done

# A line for each function and case: the nanoseconds of the reference and of the
# SIMD version, and how many times as fast that one is, for each of the three.
awk -v names="${names[*]}" -v note="Each number is the least of $count runs of $time each. The load average was $before at the start and $(load) at the end." '
function base(n) { sub(/-[0-9]+$/, "", n); sub(/^Benchmark/, "", n); return n }
FNR == 1 { file++ }
/^cpu: / { cpu = substr($0, 6) }
/^pkg: / { pkg = substr($0, 6) }
/ ns\/op/ {
    n = base($1)
    fn = n; kase = ""
    if (i = index(n, "/")) { fn = substr(n, 1, i - 1); kase = substr(n, i + 1) }
    generic = sub(/Generic$/, "", fn)
    key = pkg SUBSEP fn SUBSEP kase
    if (!(key in seen)) { seen[key] = 1; order[++count] = key }
    if (!((key, file, generic) in ns) || $3 + 0 < ns[key, file, generic] + 0) ns[key, file, generic] = $3
}
END {
    split(names, name, " ")
    print "Measured on: " cpu ". " note "\n"
    printf "| function | size |"
    for (f = 1; f <= file; f++) printf " %s: ported, ns | SIMD, ns | times as fast |", name[f]
    printf "\n|---|---|"
    for (f = 1; f <= file; f++) printf "---|---|---|"
    print ""
    for (k = 1; k <= count; k++) {
        key = order[k]
        pair = 0
        for (f = 1; f <= file; f++) if ((key, f, 0) in ns && (key, f, 1) in ns) pair = 1
        if (!pair) continue
        split(key, part, SUBSEP)
        printf "| `%s.%s` | %s |", part[1], part[2], part[3]
        for (f = 1; f <= file; f++) {
            a = ns[key, f, 1]; b = ns[key, f, 0]
            if (a == "" || b == "" || b == 0) printf " | | |"
            else printf " %s | %s | %.2f |", a, b, a / b
        }
        print ""
    }
}' "$work/0" "$work/1" "$work/2"
