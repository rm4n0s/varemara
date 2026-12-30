#!/usr/bin/env bash
# Measures how long varemara takes to build programs of three sizes, and
# prints the tables of docs/BENCHMARKS.md to the standard output.
#
#   scripts/bench-compile.sh [-runs n] [-warmup seconds] [functions...]
#   scripts/bench-compile.sh -targets [-runs n] [-warmup seconds] [functions...]
#   scripts/bench-compile.sh -debug [-runs n] [-c-runs n] [-ways list] [-warmup seconds] [functions...]
#   scripts/bench-compile.sh -target t [-runs n] [-c-runs n] [-ways list] [-warmup seconds] [functions...]
#
# The sizes are 1000 10000 50000 functions. Each program is written by
# "varemara dev gen-bench" and built -runs times in each way (3 by default; the
# table has the median). Everything is done in a temporary directory, with a
# cache of its own. Run it on a machine that does nothing else.
#
# With -targets it compares the processors that the native backend writes programs for:
# each program is built for each of them in turn, without a cache and without debug
# information, and the table has the median of the time of the processor (user and
# system), which the load of the machine changes less than the time of the wall, the
# smallest and the largest, and what the stage that writes the machine code takes. The
# programs for another processor run in its emulator, to see that all print the same.
#
# With -debug it measures what debug information costs (SPEC §25.5, step 43.3)
# and prints other tables: for each program and each way of building (native
# with a cold cache, and through gcc at -O0 and at -O2), the size of the
# executable and the time of a build with -no-debug and with -debug, and the
# stages of the native build. The two ways are built one after the other, in
# turn, so that a change of the load of the machine hits both; every row has
# the median of its runs and their smallest and largest, the time of the
# processor besides the time of the wall (which the load of the machine does not
# change as much), the load average of the machine before each run, and a
# verdict on whether the row is noisy. -runs is the number of builds of the
# native ways (5 by default) and -c-runs of the ways through C (3, because one
# build of 50,000 functions with -O2 takes minutes). -ways is a list, with
# commas, of the ways to measure among native, arm64, riscv64, o0 and o2 (native, o0 and o2 by
# default: the native build, gcc -O0 and gcc -O2; the stages are of the native one).
# arm64 and riscv64 are the native builds for linux/arm64 and linux/riscv64, whose programs
# run in the emulator to see that they print the same.
# -warmup is the seconds of
# building before the first measurement (10): a processor that saves power is
# slow for its first seconds of work.
#
# Where the native backend has no programs for the machine its rows are left
# out, and where gcc is clang (a Mac) the names say clang. -debug reads the
# sections of the executables with readelf, which macOS lacks, and needs
# /usr/bin/time.
# With -target it compares a build for another target with one for this machine
# (step 49.4): the native build for each, in turn, and the builds for the target
# through its C compiler, with the same numbers of runs, -ways and columns. No
# program is run.
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/portable.sh

debug=0 targets=0 target="" runs="" crun=3 warmup=10 ways=native,o0,o2
usage() {
    echo "usage: scripts/bench-compile.sh [-targets | -target t | -debug] [-runs n] [-c-runs n] [-ways native,arm64,riscv64,o0,o2] [-warmup seconds] [functions...]" >&2
    exit 2
}
while [ $# -gt 0 ]; do
    case $1 in
    -debug) debug=1; shift ;;
    -targets) targets=1; shift ;;
    -target)
        [ $# -ge 2 ] && [[ $2 =~ ^[a-z0-9-]+/[a-z0-9]+$ ]] || usage
        target=$2
        shift 2 ;;
    -ways)
        [ $# -ge 2 ] && [[ $2 =~ ^(native|arm64|riscv64|o0|o2)(,(native|arm64|riscv64|o0|o2))*$ ]] || usage
        ways=$2
        shift 2 ;;
    -runs | -c-runs | -warmup)
        [ $# -ge 2 ] && [[ $2 =~ ^[0-9]+$ ]] || usage
        case $1 in -runs) runs=$2 ;; -c-runs) crun=$2 ;; *) warmup=$2 ;; esac
        shift 2 ;;
    -*) usage ;;
    *) break ;;
    esac
done
others=$((debug + targets)) # which of the other tables are asked for: one at most
[ -z "$target" ] || others=$((others + 1))
[ $others -lt 2 ] || usage
[ -n "$runs" ] || { [ $others = 1 ] && runs=5 || runs=3; }
[ "$runs" -ge 1 ] && [ "$crun" -ge 1 ] || usage

need go timeout gcc
need_clock
[ $debug = 0 ] || need readelf /usr/bin/time

sizes=("$@")
[ ${#sizes[@]} -gt 0 ] || sizes=(1000 10000 50000)

work=$(mktemp -d)
at_exit 'rm -rf "$work"'
own_cache "$work/cache"
export VAREMARA_PRINT_FD=1
go build -o "$work/varemara" ./cmd/varemara

cc=gcc
if is_clang gcc; then cc=clang; fi
native=1
if ! has_native "$work/varemara"; then
    native=0
    echo "bench-compile.sh: the native backend writes no programs for this machine: no rows of it" >&2
    [ "$ways" != native ] || { echo "bench-compile.sh: -ways native leaves nothing to measure here" >&2; exit 2; }
fi

# ms <command...>: the tenths of a millisecond that the command takes.
ms() {
    local start end
    start=$(date +%s%N)
    limited -k 10 3600 "$@" >"$work/out" 2>"$work/err" || { cat "$work/err" >&2; exit 1; }
    end=$(date +%s%N)
    echo $(((end - start) / 100000))
}

# median: the middle one of the numbers on the standard input, which are
# tenths of a millisecond, in milliseconds.
median() {
    sort -n | sed -n "$(((runs + 1) / 2))p" | sed -E 's/^(.)$/0\1/; s/(.)$/.\1/'
}

# A processor that saves power is slow for its first seconds of work.
warm_up() {
    "$work/varemara" dev gen-bench -funcs 10000 -o "$work/warm"
    local end=$((SECONDS + warmup)) way=(-backend native)
    [ $native = 1 ] || way=(-backend c -cc $cc)
    while [ $SECONDS -lt $end ]; do
        "$work/varemara" build -no-cache -no-debug "${way[@]}" -o "$work/program" "$work/warm"
    done
}

# ---- the tables of step 14.7: how long a build takes

# row <size> <name> <before each build> <build flags...>
row() {
    local size=$1 name=$2 before=$3
    shift 3
    local times="" i
    for ((i = 0; i < runs; i++)); do
        [ "$before" = warm ] || rm -rf "$cache"
        times+=$(ms "$work/varemara" build -no-debug "$@" -o "$work/program" "$work/bench$size")$'\n'
    done
    local build run
    build=$(printf %s "$times" | median)
    run=$(for ((i = 0; i < runs; i++)); do ms "$work/program"; done | median)
    local sum
    sum=$(cat "$work/out")
    echo "$sum" >>"$work/sums$size"
    echo "| $size | $name | $build | $(($(file_size "$work/program") / 1024)) | $run | \`$sum\` |"
}

compile_tables() {
    warm_up
    echo "| functions | build | build time, ms | executable, KB | run time, ms | prints |"
    echo "|---|---|---|---|---|---|"
    for size in "${sizes[@]}"; do
        "$work/varemara" dev gen-bench -funcs "$size" -o "$work/bench$size"
        if [ $native = 1 ]; then
            row "$size" "native, cold cache" cold -backend native
            row "$size" "native, warm cache" warm -backend native
        fi
        row "$size" "C, \`$cc -O0\`" cold -backend c -cc $cc
        row "$size" "C, \`$cc -O2\`" cold -backend c -cc $cc -release
        if [ "$(sort -u "$work/sums$size" | count_lines)" != 1 ]; then
            echo "the programs of $size functions do not print the same" >&2
            exit 1
        fi
    done
    [ $native = 1 ] || return 0

    echo
    echo "| stage of the native build, ms |$(printf ' %s functions |' "${sizes[@]}")"
    echo "|---|$(printf -- '---|%.0s' "${sizes[@]}")"
    for size in "${sizes[@]}"; do
        "$work/varemara" build -no-cache -no-debug -timings -backend native -o "$work/program" "$work/bench$size" 2>"$work/stages$size"
    done
    while read -r stage _; do
        line="| $stage |"
        for size in "${sizes[@]}"; do
            line+=" $(awk -v s="$stage" '$1 == s { print $2 }' "$work/stages$size") |"
        done
        echo "$line"
    done <"$work/stages${sizes[0]}"
}

# ---- the table of steps 36.8 and 47.5: the processors

# emulator_for <processor>: the command that runs a program for it; nothing for this machine.
emulator_for() {
    case $1 in
    arm64) echo qemu-aarch64-static ;;
    riscv64) echo qemu-riscv64-static ;;
    esac
}

target_tables() {
    local processors=(amd64 arm64 riscv64) p i size middle least most
    for p in "${processors[@]}"; do
        [ -z "$(emulator_for "$p")" ] || command -v "$(emulator_for "$p")" >/dev/null || { echo "bench-compile.sh: -targets needs $(emulator_for "$p")" >&2; exit 1; }
    done
    warm_up
    echo "| functions | for | time of the processor, ms | from, to | machine code, ms | executable, KB | prints |"
    echo "|---|---|---|---|---|---|---|"
    for size in "${sizes[@]}"; do
        "$work/varemara" dev gen-bench -funcs "$size" -o "$work/bench$size"
        for ((i = 0; i < runs; i++)); do
            for p in "${processors[@]}"; do
                measure "$work/times.$size.$p" "$work/varemara" build -no-cache -no-debug -timings -backend native -target "linux/$p" -o "$work/program.$p" "$work/bench$size"
                awk '$1 == "generate" { print $2 }' "$work/err" >>"$work/generate.$size.$p"
            done
        done
        for p in "${processors[@]}"; do
            read -r middle least most < <(column "$work/times.$size.$p" 2 | stats)
            # shellcheck disable=SC2046 # without an emulator there is no word
            sum=$(limited -k 10 600 $(emulator_for "$p") "$work/program.$p")
            echo "$sum" >>"$work/sums$size"
            echo "| $size | \`linux/$p\` | $middle | $least, $most | $(median1 <"$work/generate.$size.$p") | $(($(file_size "$work/program.$p") / 1024)) | \`$sum\` |"
        done
        if [ "$(sort -u "$work/sums$size" | count_lines)" != 1 ]; then
            echo "the programs of $size functions do not print the same" >&2
            exit 1
        fi
    done
    echo
    echo "Builds of each: $runs, in turn. The load of the machine: $(column "$work/times.${sizes[0]}.amd64" 4 | head -n 1) at the start, $(load) at the end."
}

# ---- the tables of step 43.3: what debug information costs

# load: the load average of the last minute, as a number with two decimals.
load() { load_average | cut -d' ' -f1; }

# stats: the median, the smallest and the largest of the numbers on the
# standard input (the mean of the two middle ones when there are two).
stats() {
    sort -n | awk '{ a[NR] = $1 } END { m = (NR % 2) ? a[(NR + 1) / 2] : (a[NR / 2] + a[NR / 2 + 1]) / 2; printf "%d %d %d\n", m, a[1], a[NR] }'
}

# median1: the median of the numbers on the standard input, with a decimal.
median1() {
    sort -n | awk '{ a[NR] = $1 } END { printf "%.1f\n", (NR % 2) ? a[(NR + 1) / 2] : (a[NR / 2] + a[NR / 2 + 1]) / 2 }'
}

# debug_bytes <executable>: the bytes of its sections .debug_*.
debug_bytes() {
    local total=0 name _ size
    while read -r name _ _ _ size _; do
        case $name in .debug_*) total=$((total + 0x$size)) ;; esac
    done < <(readelf -SW "$1" | sed -E 's/\[ *[0-9]+\] *//')
    echo $total
}

# measure <output file> <command...>: runs the command, and appends one line to
# the file: the milliseconds of the wall, the milliseconds of the processor
# (user and system, the children too), the peak of memory in KB and the load
# average before the run.
measure() {
    local out=$1 start end user sys peak l
    shift
    l=$(load)
    start=$(date +%s%N)
    measured "$work/time" timeout -k 10 7200 "$@" >"$work/out" 2>"$work/err" || { cat "$work/err" >&2; exit 1; }
    end=$(date +%s%N)
    read -r _ user sys peak <"$work/time"
    echo "$(((end - start) / 1000000)) $(awk -v u="$user" -v s="$sys" 'BEGIN { printf "%d", (u + s) * 1000 }') $peak $l" >>"$out"
}

# column <file> <n>: the column n of the lines of the file.
column() { awk -v n="$2" '{ print $n }' "$1"; }

# verdict <runs> <median without> <min> <max> <median with> <min> <max>: "no",
# or what makes a row noisy: fewer than three runs (a spread cannot be known),
# a spread of more than a fifth of the median on one side, or ranges that
# overlap, in which case the difference of the medians says nothing.
verdict() {
    awk -v n="$1" -v m1="$2" -v lo1="$3" -v hi1="$4" -v m2="$5" -v lo2="$6" -v hi2="$7" 'BEGIN {
        s1 = (hi1 - lo1) * 100 / m1; s2 = (hi2 - lo2) * 100 / m2
        msg = ""
        if (n < 3) msg = sprintf("only %d run%s", n, n == 1 ? "" : "s")
        if (s1 > 20 || s2 > 20) msg = msg (msg == "" ? "" : ", ") sprintf("spread %d%%", (s1 > s2 ? s1 : s2))
        if (n >= 2 && lo2 <= hi1 && lo1 <= hi2) msg = msg (msg == "" ? "" : ", ") "ranges overlap"
        print (msg == "" ? "no" : "**yes**: " msg)
    }'
}

# start <program>: runs it, in the emulator when it is one for another processor.
start() {
    case $(readelf -h "$1") in
    *AArch64*) qemu-aarch64-static "$1" ;;
    *RISC-V*) qemu-riscv64-static "$1" ;;
    *) "$1" ;;
    esac
}

# cost_row <size> <name> <runs> <build flags...>: builds the program of the size
# <runs> times with -no-debug and with -debug, in turn, each from a cold cache,
# and adds a row to the table of sizes and to the one of times.
cost_row() {
    local size=$1 name=$2 n=$3 i v
    shift 3
    local files="$work/cost"
    rm -rf "$files" && mkdir -p "$files"
    for ((i = 0; i < n; i++)); do
        # The one that comes first changes with every run.
        for v in $([ $((i % 2)) = 0 ] && echo "no yes" || echo "yes no"); do
            rm -rf "$cache"
            local flag=-no-debug
            [ $v = yes ] && flag=-debug
            measure "$files/$v" "$work/varemara" build "$@" "$flag" -o "$work/program.$v" "$work/bench$size"
            file_size "$work/program.$v" >>"$files/$v.size"
            debug_bytes "$work/program.$v" >>"$files/$v.dbg"
        done
    done
    # The two programs print the same (the debug information is no code).
    local a b
    a=$(start "$work/program.no") b=$(start "$work/program.yes")
    [ "$a" = "$b" ] || { echo "the programs of $size functions, $name, do not print the same with and without debug information" >&2; exit 1; }
    echo "$a" >>"$work/sums$size"

    local w0 w0lo w0hi w1 w1lo w1hi c0 c1 m0 m1 s0 s1 d0 d1 l
    read -r w0 w0lo w0hi < <(column "$files/no" 1 | stats)
    read -r w1 w1lo w1hi < <(column "$files/yes" 1 | stats)
    read -r c0 _ _ < <(column "$files/no" 2 | stats)
    read -r c1 _ _ < <(column "$files/yes" 2 | stats)
    read -r m0 _ _ < <(column "$files/no" 3 | stats)
    read -r m1 _ _ < <(column "$files/yes" 3 | stats)
    read -r s0 _ _ < <(column "$files/no.size" 1 | stats)
    read -r s1 _ _ < <(column "$files/yes.size" 1 | stats)
    read -r d0 _ _ < <(column "$files/no.dbg" 1 | stats)
    read -r d1 _ _ < <(column "$files/yes.dbg" 1 | stats)
    l=$(cat "$files/no" "$files/yes" | awk '{ print $4 }' | sort -n | awk '{ a[NR] = $1 } END { printf "%s to %s", a[1], a[NR] }')
    awk -v size="$size" -v name="$name" -v s0="$s0" -v s1="$s1" -v d0="$d0" -v d1="$d1" 'BEGIN {
        printf "| %s | %s | %.0f | %.0f | %+.0f | %+.0f%% | %.0f |\n", size, name, s0 / 1024, s1 / 1024, (s1 - s0) / 1024, (s1 - s0) * 100 / s0, (d1 - d0) / 1024
    }' >>"$work/size-rows"
    awk -v size="$size" -v name="$name" -v n="$n" -v w0="$w0" -v w0lo="$w0lo" -v w0hi="$w0hi" -v w1="$w1" -v w1lo="$w1lo" -v w1hi="$w1hi" \
        -v c0="$c0" -v c1="$c1" -v m0="$m0" -v m1="$m1" -v l="$l" -v v="$(verdict "$n" "$w0" "$w0lo" "$w0hi" "$w1" "$w1lo" "$w1hi")" 'BEGIN {
        printf "| %s | %s | %d | %d (%d to %d) | %d (%d to %d) | %+.1f%% | %d / %d | %.0f / %.0f | %s | %s |\n", size, name, n, w0, w0lo, w0hi, w1, w1lo, w1hi, (w1 - w0) * 100 / w0, c0, c1, m0 / 1024, m1 / 1024, l, v
    }' >>"$work/time-rows"
}

# stage_rows: the stages of the native build with -no-debug and -debug, the
# median of -runs builds each, one table for each size of program.
stage_tables() {
    local size i v stage
    for size in "${sizes[@]}"; do
        rm -f "$work/stage."*
        for ((i = 0; i < runs; i++)); do
            for v in $([ $((i % 2)) = 0 ] && echo "no yes" || echo "yes no"); do
                local flag=-no-debug
                [ $v = yes ] && flag=-debug
                "$work/varemara" build -no-cache -timings -backend native "$flag" -o "$work/program.$v" "$work/bench$size" 2>"$work/stage.run"
                awk -v v="$v" '{ print $1, $2 >> ("'"$work"'/stage." v "." $1) }' "$work/stage.run"
            done
        done
        echo
        echo "The stages of the native build of $size functions, ms (the median of $runs builds without a cache):"
        echo
        echo "| stage | without debug information | with | difference |"
        echo "|---|---|---|---|"
        while read -r stage _; do
            local a b
            a=$(column "$work/stage.no.$stage" 2 | median1)
            b=$(column "$work/stage.yes.$stage" 2 | median1)
            awk -v s="$stage" -v a="$a" -v b="$b" 'BEGIN { printf "| %s | %.1f | %.1f | %+.1f |\n", s, a, b, b - a }'
        done <"$work/stage.run"
    done
}

# way <name>: whether the way is one of those that -ways asks for.
way() { [[ ",$ways," == *",$1,"* ]] && [ "$1$native" != native0 ]; }

cost_tables() {
    warm_up
    : >"$work/size-rows" && : >"$work/time-rows"
    for size in "${sizes[@]}"; do
        "$work/varemara" dev gen-bench -funcs "$size" -o "$work/bench$size"
        : >"$work/sums$size"
        way native && cost_row "$size" "native, cold cache" "$runs" -backend native
        way arm64 && cost_row "$size" "native for arm64, cold cache" "$runs" -backend native -target linux/arm64
        way riscv64 && cost_row "$size" "native for RISC-V, cold cache" "$runs" -backend native -target linux/riscv64
        way o0 && cost_row "$size" "C, \`$cc -O0\`" "$crun" -backend c -cc $cc
        way o2 && cost_row "$size" "C, \`$cc -O2\`" "$crun" -backend c -cc $cc -release
        if [ "$(sort -u "$work/sums$size" | count_lines)" != 1 ]; then
            echo "the programs of $size functions do not print the same" >&2
            exit 1
        fi
    done
    echo "| functions | build | executable without, KB | with, KB | added, KB | added | of which in .debug_* sections, KB |"
    echo "|---|---|---|---|---|---|---|"
    cat "$work/size-rows"
    echo
    echo "| functions | build | runs | wall without, ms: median (smallest to largest) | wall with, ms | wall, difference of the medians | processor without / with, ms | peak memory without / with, MB | load average before the runs | noisy |"
    echo "|---|---|---|---|---|---|---|---|---|---|"
    cat "$work/time-rows"
    if way native; then stage_tables; fi
}

# ---- the table of step 49.4: a build for another target

# target_rows <size> <runs> <way> <flags> [<way> <flags>]...: builds the program of
# the size <runs> times in each of the ways, in turn, without debug information and
# from a cold cache, and prints a row for each.
target_rows() {
    local size=$1 n=$2 i k
    shift 2
    local ways=("$@") files="$work/target"
    rm -rf "$files" && mkdir -p "$files"
    for ((i = 0; i < n; i++)); do
        for ((k = 0; k < ${#ways[@]}; k += 2)); do
            rm -rf "$XDG_CACHE_HOME"
            # shellcheck disable=SC2086 # the flags are words
            measure "$files/$k" "$work/varemara" build -no-debug ${ways[k + 1]} -o "$work/program" "$work/bench$size"
            file_size "$work/program" >"$files/$k.size"
        done
    done
    for ((k = 0; k < ${#ways[@]}; k += 2)); do
        local w lo hi c m l
        read -r w lo hi < <(column "$files/$k" 1 | stats)
        read -r c _ _ < <(column "$files/$k" 2 | stats)
        read -r m _ _ < <(column "$files/$k" 3 | stats)
        l=$(column "$files/$k" 4 | sort -n | sed -n '1p;$p' | paste -sd' ' | sed 's/ / to /')
        echo "| $size | ${ways[k]} | $n | $w ($lo to $hi) | $c | $((m / 1024)) | $(($(cat "$files/$k.size") / 1024)) | $l |"
    done
}

target_table() {
    warm_up
    echo "| functions | build | runs | wall, ms: median (smallest to largest) | processor, ms | peak memory, MB | executable, KB | load average before the runs |"
    echo "|---|---|---|---|---|---|---|---|"
    local size
    for size in "${sizes[@]}"; do
        "$work/varemara" dev gen-bench -funcs "$size" -o "$work/bench$size"
        if way native; then target_rows "$size" "$runs" "native, this machine" "-backend native" "native, \`$target\`" "-backend native -target $target"; fi
        if way o0; then target_rows "$size" "$crun" "C for \`$target\`, \`-O0\`" "-backend c -target $target"; fi
        if way o2; then target_rows "$size" "$crun" "C for \`$target\`, \`-O2\`" "-backend c -target $target -release"; fi
    done
}

if [ -n "$target" ]; then target_table; elif [ $debug = 1 ]; then cost_tables; elif [ $targets = 1 ]; then target_tables; else compile_tables; fi
finish
