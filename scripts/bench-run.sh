#!/usr/bin/env bash
# Measures how fast the programs run that each backend writes, and how long
# the builds of the programs of this repository take, and prints the tables of
# docs/BENCHMARKS.md to the standard output.
#
#   scripts/bench-run.sh
#
# The programs of testdata/bench are built and run five times in each way; the
# table has the shortest time, which is the one that something else on the
# machine disturbed least. Run it on a machine that does nothing else: it takes
# some ten minutes, nearly all of them in gcc.
set -euo pipefail
cd "$(dirname "$0")/.."
runs=5

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export XDG_CACHE_HOME="$work/cache" VAREMARA_PRINT_FD=1
go build -o "$work/varemara" ./cmd/varemara
varemara="$work/varemara"

# ms <command...>: the milliseconds that the command takes.
ms() {
    local start end
    start=$(date +%s%N)
    timeout -k 10 3600 "$@" >"$work/out" 2>"$work/err" || { cat "$work/err" "$work/out" >&2; exit 1; }
    end=$(date +%s%N)
    echo $(((end - start) / 1000000))
}

fastest() { sort -n | head -n 1; }

# The three ways, each a name and its flags.
names=("native" "C, \`gcc -O0\`" "C, \`gcc -O2\`")
flags=("-backend native" "-backend c -cc gcc" "-backend c -cc gcc -release")

# A processor that saves power is slow for its first seconds of work.
end=$((SECONDS + 10))
while [ $SECONDS -lt $end ]; do
    "$varemara" build -no-cache -no-debug -backend native -o "$work/program" testdata/bench/values
done

echo "| run time, ms | ${names[0]} | ${names[1]} | ${names[2]} |"
echo "|---|---|---|---|"
for dir in testdata/bench/*/; do
    program=$(basename "$dir")
    line="| \`$program\` |"
    want=
    for i in 0 1 2; do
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
# time as the machine has processors, without the cache.
buildAll() {
    local flags=$1
    shift
    mkdir -p "$work/all"
    # shellcheck disable=SC2086
    printf '%s\n' "$@" | xargs -P "$(nproc)" -I{} sh -c \
        '"$1" build -no-cache -no-debug $2 -o "$3/$(echo "$4" | tr / _)" "$4"' sh "$varemara" "$flags" "$work/all" {}
    rm -rf "$work/all"
}

# The kernel is no program for this machine, and a program with flags of its
# own is left out.
programs=()
for dir in testdata/run/*/; do
    [ -e "$dir/flags" ] || programs+=("${dir%/}")
done
examples=()
for dir in examples/*/; do
    [ -e "$dir/run.sh" ] || examples+=("${dir%/}")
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
echo "| time of all builds, s | ${names[0]} | ${names[1]} | ${names[2]} |"
echo "|---|---|---|---|"
line="| the ${#programs[@]} programs of \`testdata/run\` |"
for i in 0 1 2; do line+=" $(seconds buildAll "${flags[$i]}" "${programs[@]}") |"; done
echo "$line"
line="| the ${#examples[@]} examples |"
for i in 0 1 2; do line+=" $(seconds buildAll "${flags[$i]}" "${examples[@]}") |"; done
echo "$line"
line="| \`varemara test std/...\`, the tests included |"
for i in 0 1 2; do
    # shellcheck disable=SC2086
    line+=" $(seconds "$varemara" test -no-cache ${flags[$i]} std/...) |"
done
echo "$line"
