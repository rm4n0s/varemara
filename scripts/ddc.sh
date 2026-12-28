#!/bin/bash
# ddc.sh [-programs FILE] [-jobs N] [-keep DIR] <go A> [<go B>]
#
# Two toolchains (SPEC §22.13). The compiler is written in Go, so the Go toolchain
# could put a mistake, or something worse, into it. This script builds the compiler
# with two Go toolchains, and a third time with the first one and Go's optimizer
# off (-gcflags=all=-N -l). Each of the three then builds every test program
# natively and through C, and what they wrote, the native executables and the C
# files, is compared byte for byte.
#
# What it shows: the toolchains made compilers that write the same. A mistake or a
# change in one of them that reaches what Varemara writes would be a difference.
#
# What it does not show: anything about a fault that both toolchains have. The
# whole method of diverse double-compiling (David A. Wheeler, "Countering Trusting
# Trust through Diverse Double-Compiling", 2005) needs a compiler that builds
# itself, and Varemara's is built by Go. Both toolchains here are also releases of
# the same Go compiler, since no second Go compiler builds this code today; the
# script takes any two commands.
#
# <go A> and <go B> are Go commands: names in the path, or files. Without <go B>
# the two builds with <go A> are compared, and the script says so. None is
# fetched. The programs are those of testdata/run and of examples; -programs names
# a file with the names of some of testdata/run, one a line. -jobs is how many are
# built at a time (4), and -keep keeps the compilers, and the files that differ, in
# a directory. VAREMARA_DDC_A, VAREMARA_DDC_B and VAREMARA_DDC_PLAIN name compilers
# to take in place of the ones that the script would build, for its test.
#
# The exit code is 0 when nothing differs, 1 when a file does, or when one of the
# compilers builds a program and another does not, 2 when the script could not do its
# work, and 77 when nothing differs and there was no second toolchain: what was asked
# for was not done.
set -euo pipefail
. "$(dirname "$0")/portable.sh"

usage() {
    echo "usage: scripts/ddc.sh [-programs FILE] [-jobs N] [-keep DIR] <go A> [<go B>]" >&2
    exit 2
}
programs= jobs=4 keep=
while [ $# -gt 0 ]; do
    case $1 in
    -programs) [ $# -ge 2 ] || usage; programs=$(realpath "$2"); shift 2 ;;
    -jobs) [ $# -ge 2 ] || usage; jobs=$2; shift 2 ;;
    -keep) [ $# -ge 2 ] || usage; mkdir -p "$2"; keep=$(realpath "$2"); shift 2 ;;
    -*) usage ;;
    *) break ;;
    esac
done
[ $# -eq 1 ] || [ $# -eq 2 ] || usage
goA=$1 goB=${2:-}
need timeout
cd "$(dirname "$0")/.."
root=$PWD

work=$(mktemp -d)
at_exit 'rm -rf "$work"'
trap 'exit 2' INT TERM

# goversion <go>: what the toolchain says its version is, "go1.27.3".
goversion() { GOTOOLCHAIN=local "$1" env GOVERSION; }

# compiler <letter> <go> <GCFLAGS> <what it is>: builds a compiler, or takes the
# one that the test gives, and says which it is.
compiler() {
    local given=VAREMARA_DDC_$1
    if [ -n "${!given:-}" ]; then
        cp "${!given}" "$work/$1"
    else
        GO=$2 GCFLAGS=$3 scripts/build.sh -o "$work/$1" ./cmd/varemara || {
            echo "ddc.sh: $2 does not build the compiler" >&2
            exit 2
        }
    fi
    echo "compiler $4, sha256 $(sha256 "$work/$1" | cut -d ' ' -f 1)"
}
for go in "$goA" ${goB:+"$goB"}; do
    goversion "$go" > /dev/null || { echo "ddc.sh: $go is no Go command" >&2; exit 2; }
done
letters="A"
compiler A "$goA" "" "A: $(goversion "$goA")"
if [ -n "$goB" ]; then
    compiler B "$goB" "" "B: $(goversion "$goB")"
    letters="A B"
fi
compiler PLAIN "$goA" "all=-N -l" "A without Go's optimizer: $(goversion "$goA") -gcflags=all=-N -l"
letters="$letters PLAIN"

# On a machine that the native backend does not write programs for, both backends write
# those for Linux on arm64, which it does on every machine: they are compared and not run.
cross=
on_linux || has_native "$work/A" || cross=linux/arm64

# The C files are what is compared, and not what a C compiler makes of them: this
# one is started in its place and writes an empty line. Do not ask for debug
# symbols from that placeholder: on a Mac there is no linked C program for
# dsymutil to read. The native executable and its debug files are compared.
printf '#!/bin/sh\nwhile [ $# -gt 0 ]; do [ "$1" != -o ] || echo > "$2"; shift; done\n' > "$work/no-cc"
chmod +x "$work/no-cc"

# program <name>: builds testdata/run/<name>, or examples/<name>, with every
# compiler and both backends, and writes a line "same <files>", "differs <file>
# <compiler>", "refused <way>" (by all of them) or "refuses <way> <compiler>".
program() {
    local name=$1 dir out flags letter way state first
    dir=testdata/run/$name
    [ -d "$dir" ] || dir=examples/$name
    out=$work/out/$name
    flags=()
    [ ! -f "$dir/flags" ] || read -r -d '' -a flags < "$dir/flags" || true
    # An example with a script of its own is a program without an operating system.
    [ ! -f "$dir/run.sh" ] || flags+=(-target freestanding/amd64)
    for way in native c; do
        first=
        for letter in $letters; do
            mkdir -p "$out/$letter/$way"
            local args=(-backend native)
            if [ "$way" = c ]; then
                args=(-backend c -cc "$work/no-cc" -keep "$out/$letter/c")
                if [ -z "$cross" ] && [ "$(uname -s)" = Darwin ]; then
                    args+=(-no-debug)
                fi
            fi
            [ -z "$cross" ] || [ -f "$dir/run.sh" ] || args+=(-target "$cross")
            state=built
            timeout -k 5 300 "$work/$letter" build -no-cache "${args[@]}" ${flags[@]+"${flags[@]}"} -o "$out/$letter/$way/program" "$dir" \
                > "$out/$letter/$way.said" 2>&1 || state=refused
            first=${first:-$state}
            if [ "$state" != "$first" ]; then
                echo "refuses $way/$name $letter"
            fi
        done
        if [ "$first" = refused ]; then
            echo "refused $way/$name"
        fi
    done
    local files=0 file
    while read -r file; do
        files=$((files + 1))
        for letter in $letters; do
            # A file that neither has is one that the third compiler wrote.
            [ "$letter" != A ] && { [ -e "$out/A/$file" ] || [ -e "$out/$letter/$file" ]; } || continue
            if ! cmp -s "$out/A/$file" "$out/$letter/$file"; then
                echo "differs $name/$file $letter"
                if [ -n "$keep" ]; then
                    mkdir -p "$keep/$name"
                    cp "$out/A/$file" "$keep/$name/A-${file//\//-}" 2>/dev/null || true
                    cp "$out/$letter/$file" "$keep/$name/$letter-${file//\//-}" 2>/dev/null || true
                fi
            fi
        done
    done < <(cd "$out" && for letter in $letters; do (cd "$letter" && find native c -type f); done | sort -u)
    echo "same $files"
    rm -rf "$out"
}
export -f program
export work letters keep cross

if [ -n "$programs" ]; then
    names=$(grep -v '^$' "$programs")
else
    # An example with an index.html is a library for a web page, for which neither way below is.
    names=$( (cd testdata/run && ls -d -- */; cd "$root/examples" && for dir in */; do [ -f "$dir/index.html" ] || echo "$dir"; done) | tr -d /)
fi
if ! xargs -P "$jobs" -n 1 bash -c 'set -uo pipefail; program "$1"' ddc.sh <<< "$names" > "$work/lines"; then
    echo "ddc.sh: a program was not looked at" >&2
    exit 2
fi

count=$(grep -c '^same ' "$work/lines" || true)
files=$(awk '$1 == "same" { n += $2 } END { print n + 0 }' "$work/lines")
different=$(grep -c '^differs ' "$work/lines" || true)
refuses=$(grep -c '^refuses ' "$work/lines" || true)
refused=$(grep -c '^refused ' "$work/lines" || true)
[ "$count" = "$(count_lines <<< "$names")" ] || { echo "ddc.sh: $count programs were looked at" >&2; exit 2; }
grep -E '^(differs|refuses) ' "$work/lines" | sort || true
[ -z "$keep" ] || for letter in $letters; do cp "$work/$letter" "$keep/compiler-$letter"; done
echo "programs: $count   files compared: $files (native executables, C files)   different: $different"
[ "$refused" = 0 ] || echo "builds that every compiler refused: $refused"
[ -z "$cross" ] || echo "the files are those for $cross: the native backend writes no program for this machine"
if [ "$files" = 0 ]; then
    echo "ddc.sh: no compiler built a program, so nothing was compared" >&2
    exit 2
fi
if [ -z "$goB" ]; then
    echo "no second Go toolchain (set VAREMARA_GO2): only the build without Go's optimizer was compared"
fi
[ "$different" = 0 ] && [ "$refuses" = 0 ] || exit 1
[ -n "$goB" ] || exit 77
finish
