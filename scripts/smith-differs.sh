#!/usr/bin/env bash
# smith-differs.sh: whether a program does something else in one way than in another
# (SPEC §22.7).
#
#   scripts/smith-differs.sh <way A> <way B> <file.vare>
#
# The ways are those of scripts/smith-ways.txt and of scripts/smith-ways-android.txt,
# whose programs run on the first device of "adb devices". The program is built and run in both;
# the exit code is 0 when it prints something else in the way B than in the way A,
# ends with another code, does not end within 10 seconds, or is refused there; 1 when
# it does the same, or when the way A refuses it or does not end; and 2 for a wrong
# argument, or when this machine cannot compare the two: it lacks what one of them
# needs, or both are the same compiler (on a Mac, gcc is clang). It is the command for
# cmd/varereduce:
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
. "$root/scripts/portable.sh"
need timeout
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
mkdir "$work/program"
cp "$3" "$work/program/main.vare"

compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	need go
	compiler=$work/varemara
	(cd "$root" && go build -o "$work/" ./cmd/varemara ./cmd/varecheck) # the validator lies beside the compiler
fi

# flags_of <way>: its flags, or the end of the script when this machine cannot build
# with them: that is neither the same nor something else.
flags_of() {
	flags=$(sed -n "s/^$1 //p" "$root/scripts/smith-ways.txt" "$root/scripts/smith-ways-android.txt")
	if [ -z "$flags" ]; then
		echo "smith-differs.sh: no way $1 in scripts/smith-ways.txt" >&2
		exit 2
	fi
	if [[ $flags == *" android/"* ]]; then
		# shellcheck source=scripts/android-device.sh
		. "$root/scripts/android-device.sh"
		androidDevice smith-differs.sh "$root" || exit 2
		flags=${flags/PROCESSOR/$androidProcessor}
	fi
	# shellcheck disable=SC2086 # the flags are words
	lacks=$(way_lacks "$compiler" $flags)
	if [ -n "$lacks" ]; then
		echo "smith-differs.sh: the way $1 needs what is not here: $lacks" >&2
		exit 2
	fi
}
flags_of "$1"
flags_a=$flags
flags_of "$2"
flags_b=$flags
if [ "$1" != "$2" ] && [ "${flags_a/-cc gcc/-cc clang}" = "${flags_b/-cc gcc/-cc clang}" ] && is_clang gcc; then
	echo "smith-differs.sh: gcc is clang here: $1 and $2 are the same way" >&2
	exit 2
fi

# run <flags> <name>: what the program does when it is built with the flags, in files
# that start with the name. It fails when the compiler refuses the program or the
# program does not end.
run() {
	local code=0
	# shellcheck disable=SC2086 # the flags are words
	limited -k 5 300 "$compiler" build -no-cache $1 -o "$work/$2" "$work/program/main.vare" >"$work/$2.build" 2>&1 || return 1
	if [[ $1 == *" android/"* ]]; then
		limited -k 10 60 "${androidRunner[@]}" "$work/$2" </dev/null
	else
		# shellcheck disable=SC2046,SC2086 # without an emulator there is no word
		limited -k 1 10 $(way_runner $1) "$work/$2"
	fi >"$work/$2.stdout" 2>"$work/$2.stderr" || code=$?
	echo "$code" >"$work/$2.exit"
	[ "$code" -ne 124 ] && [ "$code" -ne 137 ]
}

run "$flags_a" a || exit 1
run "$flags_b" b || finish
for part in exit stdout stderr; do
	cmp -s "$work/a.$part" "$work/b.$part" || finish
done
exit 1
