#!/bin/sh
# proof.sh <proof-name> <program-dir> [flags]
#
# Writes docs/implemented-proofs/<proof-name>.txt, the proof of a step
# (docs/IMPLEMENTATION.md, rule 11): the command that built the program,
# every .vare file of the program, with -keep the C that the compiler
# wrote for the package main (at most 200 lines), and what the program
# prints, with its exit code. The flags go to "varemara build", except
# -tests=<dir>: the proof ends with the sources of the package <dir> and the
# report of "varemara test" on it, and -disasm=<symbol>: the proof has the
# instructions of that function, as objdump shows them.
#
# With -script=<file>, once or more, the program is built and run by these
# scripts of its directory instead, which find the compiler in $VAREMARA: the
# proof has the sources, .s files included, each script and what it prints.
#
# It needs go, timeout and, for -disasm, objdump (GNU's, or LLVM's, which
# is the one of macOS).
#
# Run it from the root of the repository. A proof file is never edited by
# hand: run the script again.
set -eu

if [ $# -lt 2 ]; then
    echo "usage: scripts/proof.sh <proof-name> <program-dir> [flags]" >&2
    exit 2
fi
name=$1
dir=${2%/}
shift 2

if [ ! -f go.mod ] || [ ! -d docs/implemented-proofs ]; then
    echo "proof.sh: run it from the root of the repository" >&2
    exit 2
fi
if [ ! -d "$dir" ]; then
    echo "proof.sh: $dir is not a directory" >&2
    exit 2
fi

. scripts/portable.sh
need go timeout

work=$(mktemp -d)
at_exit 'rm -rf "$work"'

# -keep, when it is among the flags, gets a directory of the script.
keep=
flags=
tests=
disasm=
scripts=
for flag in "$@"; do
    case $flag in
    -keep) keep=$work/kept ;;
    -tests=*) tests=${flag#-tests=} ;;
    -disasm=*) disasm=${flag#-disasm=} ;;
    -script=*) scripts="$scripts ${flag#-script=}" ;;
    *) flags="$flags $flag" ;;
    esac
done
[ -z "$disasm" ] || need objdump
shown="varemara build$flags"
if [ -n "$keep" ]; then
    case $flags in
    *-backend*) ;;
    *) flags="$flags -backend c" shown="$shown -backend c" ;; # the C is what is kept
    esac
    flags="$flags -keep $keep"
    shown="$shown -keep <dir>"
fi

go build -o "$work/varemara" ./cmd/varemara

out=docs/implemented-proofs/$name.txt
if [ -n "$scripts" ]; then
    {
        first=
        find "$dir" -name '*.vare' -o -name '*.s' -o -name '*.ld' | LC_ALL=C sort | while read -r file; do
            echo "$first== $file"
            cat "$file"
            first="
"
        done
        for script in $scripts; do
            echo
            echo "== $dir/$script"
            cat "$dir/$script"
            echo
            echo "\$ $dir/$script"
            status=0
            (
                own_cache "$work/cache"
                VAREMARA=$work/varemara "$dir/$script" 2>&1
            ) || status=$?
            echo "exit code $status"
        done
    } > "$out"
    echo "wrote $out"
    finish
fi
{
    echo "\$ $shown -o program $dir"
    status=0
    # shellcheck disable=SC2086
    "$work/varemara" build $flags -o "$work/program" "$dir" 2>&1 || status=$?
    if [ "$status" -ne 0 ]; then
        echo "exit code $status"
    fi

    find "$dir" -name '*.vare' | LC_ALL=C sort | while read -r file; do
        echo
        echo "== $file"
        cat "$file"
    done

    if [ -n "$keep" ] && [ -f "$keep/program.c" ]; then
        echo
        echo "== the C of the package main (program.c, from the first function of $dir)"
        # The functions of the package main are the last of the file: they
        # start at the first #line directive that names a file of it.
        awk -v dir="$dir/" '
            !found && /^#line / && index($0, "\"" dir) { found = 1 }
            found { n++; if (n <= 200) print; }
            END { if (n > 200) printf "[cut: %d more lines]\n", n - 200 }
        ' "$keep/program.c"
    fi

    if [ -n "$disasm" ] && [ -x "$work/program" ]; then
        echo
        echo "== the instructions of $disasm"
        # LLVM's has another flag for one function, whose name has a "_" before
        # it in an executable of macOS; it warns of the name that is not there.
        if objdump --version | grep LLVM >/dev/null; then
            objdump -d -M intel --no-show-raw-insn --disassemble-symbols="$disasm,_$disasm" "$work/program" 2>/dev/null
        else
            objdump -d -M intel --no-show-raw-insn --disassemble="$disasm" "$work/program"
        fi |
            awk '/^[0-9a-f]+ </ { found = 1 } found && NF { print }'
    fi

    if [ -x "$work/program" ]; then
        echo
        echo "\$ ./program"
        status=0
        limited -k 5 60 "$work/program" 2>&1 || status=$?
        echo "exit code $status"
    fi

    if [ -n "$tests" ]; then
        find "$tests" -name '*.vare' | LC_ALL=C sort | while read -r file; do
            echo
            echo "== $file"
            cat "$file"
        done
        echo
        echo "\$ varemara test $tests"
        status=0
        limited -k 5 300 "$work/varemara" test "$tests" 2>&1 || status=$?
        echo "exit code $status"
    fi
} > "$out"
echo "wrote $out"
finish
