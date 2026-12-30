#!/usr/bin/env bash
# Measures how fast the programs run that each backend writes, and how long
# the builds of the programs of this repository take, and prints the tables of
# docs/BENCHMARKS.md to the standard output.
#
#   scripts/bench-run.sh [-warmup seconds]
#
# The programs of testdata/bench are built and run five times in each way; the
# table has the shortest time, which is the one that something else on the
# machine disturbed least. Run it on a machine that does nothing else: it takes
# some ten minutes, nearly all of them in gcc. Where the native backend has no programs for the
# machine that column is left out, and where gcc is clang (a Mac) the names say clang.
# -warmup is the seconds of building before the first measurement (10): a
# processor that saves power is slow for its first seconds of work.
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/portable.sh
warmup=10
if [ $# -gt 0 ]; then
    if [ $# -ne 2 ] || [ "$1" != -warmup ] || ! [[ $2 =~ ^[0-9]+$ ]]; then
        echo "usage: scripts/bench-run.sh [-warmup seconds]" >&2
        exit 2
    fi
    warmup=$2
fi
need go timeout gcc
need_clock
runs=5

work=$(mktemp -d)
at_exit 'rm -rf "$work"'
own_cache "$work/cache"
export VAREMARA_PRINT_FD=1
go build -o "$work/varemara" ./cmd/varemara
varemara="$work/varemara"

# ms <command...>: the milliseconds that the command takes.
ms() {
    local start end
    start=$(date +%s%N)
    limited -k 10 3600 "$@" >"$work/out" 2>"$work/err" || { cat "$work/err" "$work/out" >&2; exit 1; }
    end=$(date +%s%N)
    echo $(((end - start) / 1000000))
}

fastest() { sort -n | head -n 1; }

# The three ways, each a name and its flags.
cc=gcc
if is_clang gcc; then cc=clang; fi
names=("native" "C, \`$cc -O0\`" "C, \`$cc -O2\`")
flags=("-backend native" "-backend c -cc $cc" "-backend c -cc $cc -release")
if ! has_native "$varemara"; then
    echo "bench-run.sh: the native backend writes no programs for this machine: no column of it" >&2
    names=("${names[@]:1}") flags=("${flags[@]:1}")
fi
# header <title>: the first two lines of a table, with a column for each way.
header() {
    printf '| %s |' "$1"
    printf ' %s |' "${names[@]}"
    printf '\n|---|'
    printf -- '---|%.0s' "${names[@]}"
    echo
}

end=$((SECONDS + warmup))
while [ $SECONDS -lt $end ]; do
    # shellcheck disable=SC2086
    "$varemara" build -no-cache -no-debug ${flags[0]} -o "$work/program" testdata/bench/values
done

header "run time, ms"
for dir in testdata/bench/*/; do
    program=$(basename "$dir")
    line="| \`$program\` |"
    want=
    for i in "${!names[@]}"; do
        # shellcheck disable=SC2086
        "$varemara" build -no-debug ${flags[$i]} -o "$work/program" "$dir"
        line+=" $(for ((n = 0; n < runs; n++)); do ms "$work/program"; done | fastest) |"
        [ -n "$want" ] || want=$(cat "$work/out")
        if [ "$(cat "$work/out")" != "$want" ]; then
            echo "$program does not print the same when it is built as ${names[$i]}" >&2
            exit 1
        fi
    done
    echo "$line"
done

# buildAll <flags> <directories...>: builds each program, as many at the same
# time as the machine has processors, without the cache. It fails when one of
# them does not build: the time of an error is not that of a build. (set -e does
# not hold in here, since the caller asks for the exit code.)
buildAll() {
    local flags=$1 code=0
    shift
    mkdir -p "$work/all"
    # shellcheck disable=SC2086
    printf '%s\0' "$@" | xargs -0 -n 1 -P "$(processors)" sh -c \
        '"$1" build -no-cache -no-debug $2 -o "$3/$(echo "$4" | tr / _)" "$4"' sh "$varemara" "$flags" "$work/all" || code=1
    rm -rf "$work/all"
    return $code
}

# The kernel is no program for this machine, and a program with flags of its
# own is left out.
programs=()
for dir in testdata/run/*/; do
    [ -e "$dir/flags" ] || programs+=("${dir%/}")
done
examples=()
for dir in examples/*/; do
    # A library and the app that loads it are no programs either.
    if [ ! -e "$dir/run.sh" ] && grep -qs '^func main()' "$dir"/*.vare; then examples+=("${dir%/}"); fi
done
# seconds <command...>: how long the command takes.
seconds() {
    local start end
    start=$(date +%s%N)
    "$@" >"$work/out" 2>"$work/err" || { tail -n 20 "$work/err" "$work/out" >&2; exit 1; }
    end=$(date +%s%N)
    echo "$(((end - start) / 100000000))" | sed -E 's/^(.)$/0\1/; s/(.)$/.\1/'
}

echo
header "time of all builds, s"
line="| the ${#programs[@]} programs of \`testdata/run\` |"
for i in "${!names[@]}"; do line+=" $(seconds buildAll "${flags[$i]}" "${programs[@]}") |"; done
echo "$line"
line="| the ${#examples[@]} examples |"
for i in "${!names[@]}"; do line+=" $(seconds buildAll "${flags[$i]}" "${examples[@]}") |"; done
echo "$line"
line="| \`varemara test std/...\`, the tests included |"
for i in "${!names[@]}"; do
    # shellcheck disable=SC2086
    line+=" $(seconds "$varemara" test -no-cache ${flags[$i]} std/...) |"
done
echo "$line"
finish
