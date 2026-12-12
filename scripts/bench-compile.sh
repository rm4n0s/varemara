#!/usr/bin/env bash
# Measures how long varemara takes to build programs of three sizes, and
# prints the tables of docs/BENCHMARKS.md to the standard output.
#
#   scripts/bench-compile.sh [functions...]     (1000 10000 50000)
#
# Each program is written by "varemara dev gen-bench" and built three times in
# each way; the table has the median. Everything is done in a temporary
# directory, with a cache of its own. Run it on a machine that does nothing
# else.
set -euo pipefail
cd "$(dirname "$0")/.."

sizes=("$@")
[ ${#sizes[@]} -gt 0 ] || sizes=(1000 10000 50000)
runs=3

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export XDG_CACHE_HOME="$work/cache" VAREMARA_PRINT_FD=1
go build -o "$work/varemara" ./cmd/varemara

# ms <command...>: the milliseconds that the command takes.
ms() {
    local start end
    start=$(date +%s%N)
    timeout -k 10 3600 "$@" >"$work/out" 2>"$work/err" || { cat "$work/err" >&2; exit 1; }
    end=$(date +%s%N)
    echo $(((end - start) / 100000))
}

# median: the middle one of the numbers on the standard input, which are
# tenths of a millisecond, in milliseconds.
median() {
    sort -n | sed -n "$(((runs + 1) / 2))p" | sed -E 's/^(.)$/0\1/; s/(.)$/.\1/'
}

# row <size> <name> <before each build> <build flags...>
row() {
    local size=$1 name=$2 before=$3
    shift 3
    local times="" i
    for ((i = 0; i < runs; i++)); do
        [ "$before" = warm ] || rm -rf "$XDG_CACHE_HOME"
        times+=$(ms "$work/varemara" build "$@" -o "$work/program" "$work/bench$size")$'\n'
    done
    local build run
    build=$(printf %s "$times" | median)
    run=$(for ((i = 0; i < runs; i++)); do ms "$work/program"; done | median)
    local sum
    sum=$(cat "$work/out")
    echo "$sum" >>"$work/sums$size"
    echo "| $size | $name | $build | $(($(stat -c %s "$work/program") / 1024)) | $run | \`$sum\` |"
}

# A processor that saves power is slow for its first seconds of work.
"$work/varemara" dev gen-bench -funcs 10000 -o "$work/warm"
end=$((SECONDS + 10))
while [ $SECONDS -lt $end ]; do
    "$work/varemara" build -no-cache -backend native -o "$work/program" "$work/warm"
done

echo "| functions | build | build time, ms | executable, KB | run time, ms | prints |"
echo "|---|---|---|---|---|---|"
for size in "${sizes[@]}"; do
    "$work/varemara" dev gen-bench -funcs "$size" -o "$work/bench$size"
    row "$size" "native, cold cache" cold -backend native
    row "$size" "native, warm cache" warm -backend native
    row "$size" "C, \`gcc -O0\`" cold -backend c -cc gcc
    row "$size" "C, \`gcc -O2\`" cold -backend c -cc gcc -release
    if [ "$(sort -u "$work/sums$size" | wc -l)" != 1 ]; then
        echo "the programs of $size functions do not print the same" >&2
        exit 1
    fi
done

echo
echo "| stage of the native build, ms |$(printf ' %s functions |' "${sizes[@]}")"
echo "|---|$(printf -- '---|%.0s' "${sizes[@]}")"
for size in "${sizes[@]}"; do
    "$work/varemara" build -no-cache -timings -backend native -o "$work/program" "$work/bench$size" 2>"$work/stages$size"
done
while read -r stage _; do
    line="| $stage |"
    for size in "${sizes[@]}"; do
        line+=" $(awk -v s="$stage" '$1 == s { print $2 }' "$work/stages$size") |"
    done
    echo "$line"
done <"$work/stages${sizes[0]}"
