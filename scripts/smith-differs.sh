#!/usr/bin/env bash
# smith-differs.sh: whether a program does something else in one way than in another
# (SPEC §22.7).
#
#   scripts/smith-differs.sh <way A> <way B> <file.vare>
#
# The ways are those of scripts/smith-ways.txt. The program is built and run in both;
# the exit code is 0 when it prints something else in the way B than in the way A,
# ends with another code, does not end within 10 seconds, or is refused there; 1 when
# it does the same, or when the way A refuses it or does not end; and 2 for a wrong
# argument. It is the command for cmd/varereduce:
#
#   go run ./cmd/varereduce -keep 'scripts/smith-differs.sh native gcc-release' main.vare
#
# VAREMARA names the compiler, with varecheck beside it; without it those of this
# tree are built, which takes a moment each time.
set -euo pipefail

if [ $# -ne 3 ] || [ ! -r "$3" ]; then
	sed -n '5s/^#  *//p' "$0" >&2
	exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/program"
cp "$3" "$work/program/main.vare"

compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	compiler=$work/varemara
	(cd "$root" && go build -o "$work/" ./cmd/varemara ./cmd/varecheck) # the validator lies beside the compiler
fi

# run <way> <name>: what the way makes of the program, in files that start with the
# name. It fails when the way refuses the program or the program does not end.
run() {
	local flags code=0
	flags=$(sed -n "s/^$1 //p" "$root/scripts/smith-ways.txt")
	if [ -z "$flags" ]; then
		echo "smith-differs.sh: no way $1 in scripts/smith-ways.txt" >&2
		exit 2
	fi
	# shellcheck disable=SC2086 # the flags are words
	timeout -k 5 300 "$compiler" build -no-cache $flags -o "$work/$2" "$work/program/main.vare" >"$work/$2.build" 2>&1 || return 1
	local runner=
	case " $flags " in
	*' -target linux/arm64 '*) runner=qemu-aarch64-static ;;
	*' -target linux/riscv64 '*) runner=qemu-riscv64-static ;;
	esac
	if [ -n "$runner" ] && ! command -v "$runner" >/dev/null; then
		echo "smith-differs.sh: $runner is not installed" >&2
		exit 2
	fi
	timeout -k 1 10 $runner "$work/$2" >"$work/$2.stdout" 2>"$work/$2.stderr" || code=$?
	echo "$code" >"$work/$2.exit"
	[ "$code" -ne 124 ] && [ "$code" -ne 137 ]
}

run "$1" a || exit 1
run "$2" b || exit 0
for part in exit stdout stderr; do
	cmp -s "$work/a.$part" "$work/b.$part" || exit 0
done
exit 1
