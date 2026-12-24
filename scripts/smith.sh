#!/usr/bin/env bash
# smith.sh: random programs with new numbers, each built and run every way (SPEC
# §22.7).
#
#   scripts/smith.sh -minutes N [-from SEED] [-programs N] [-jobs N] [-timeout S]
#                    [-ways "native gcc"] [-keep DIR] [-- flags of varesmith...]
#
# It goes on until the time is over or -programs are done. The ways are those of
# scripts/smith-ways.txt, or the ones that -ways names; the first one is the
# reference. A program that a way refuses, that prints something else there or ends
# with another code, or that runs longer than -timeout seconds (20), is kept in a
# directory of DIR with what the reference and that way did. The last line has the
# counts; the exit code is 1 when a program was kept, and 2 for a wrong flag.
#
# VAREMARA names the compiler, with varecheck beside it; without it those of this
# tree are built. A build takes up to a gigabyte: -jobs is half of the processors
# when it is left out.
#
# A way that this machine cannot build in, without a native backend for it, the
# compiler of C or the emulator, is left out with a note, and so are the ways of a gcc
# that is clang (on a Mac) which clang has too. One that -ways names must be there: the
# exit code is 77 otherwise, and when fewer than two are left.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/portable.sh"
need go timeout pkill cmp

usage() {
	sed -n '5,6s/^#  *//p' "$0" >&2
	exit 2
}

minutes=
from=1000000
programs=
jobs=$(($(processors) / 2))
keep=
seconds=20
chosen=
while [ $# -gt 0 ]; do
	case $1 in
	-minutes | -from | -programs | -jobs | -timeout | -ways | -keep)
		[ $# -ge 2 ] || usage
		case $1 in
		-minutes) minutes=$2 ;;
		-from) from=$2 ;;
		-programs) programs=$2 ;;
		-jobs) jobs=$2 ;;
		-timeout) seconds=$2 ;;
		-ways) chosen=$2 ;;
		-keep) keep=$2 ;;
		esac
		shift 2
		;;
	--)
		shift
		break
		;;
	*) usage ;;
	esac
done
for n in "${minutes:-0}" "$from" "${programs:-0}" "$jobs" "$seconds"; do
	[[ $n =~ ^[0-9]+$ ]] || usage
done
[ -n "$minutes$programs" ] || usage
[ "$jobs" -gt 0 ] || jobs=1

work=$(mktemp -d)
workers=()
# shellcheck disable=SC2329 # at_exit calls it
stop() {
	# A worker is held first, so that it starts nothing while what it runs ends.
	for worker in ${workers[@]+"${workers[@]}"}; do
		kill -STOP "$worker" 2>/dev/null || true
		pkill -TERM -P "$worker" 2>/dev/null || true
		kill -KILL "$worker" 2>/dev/null || true
	done
	wait 2>/dev/null || true
	rm -rf "$work"
}
at_exit stop
trap 'exit 130' HUP INT TERM

compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	compiler=$work/varemara
	(cd "$root" && go build -o "$work/" ./cmd/varemara ./cmd/varecheck) # the validator lies beside the compiler
fi
(cd "$root" && go build -o "$work/varesmith" ./cmd/varesmith)

ways=$root/scripts/smith-ways.txt
gcc_is_clang=
if is_clang gcc; then gcc_is_clang=yes; fi
names=()
flags=()
runners=() # what starts the program of each way: an emulator, or nothing
left= # the ways that are left out
while read -r name rest; do
	if [ -n "$chosen" ] && [[ " $chosen " != *" $name "* ]]; then continue; fi
	# shellcheck disable=SC2086 # the flags are words
	lacks=$(way_lacks "$compiler" $rest)
	if [ -n "$lacks" ] && [ -n "$chosen" ]; then
		echo "smith.sh: the way $name needs what is not here: $lacks" >&2
		exit 77
	elif [ -n "$lacks" ]; then
		echo "smith.sh: without the way $name, which needs $lacks" >&2
		left="$left $name"
		continue
	fi
	if [ -n "$gcc_is_clang" ] && [[ $rest == *"-cc gcc"* ]]; then
		if [ -z "$chosen" ] && grep -q "^clang${name#gcc} " "$ways"; then
			echo "smith.sh: without the way $name: gcc is clang here" >&2
			left="$left $name"
			continue
		fi
		echo "smith.sh: the way $name: gcc is clang here" >&2
	fi
	names+=("$name")
	flags+=("$rest")
	# shellcheck disable=SC2086 # the flags are words
	runners+=("$(way_runner $rest)")
done <"$ways"
if [ ${#names[@]} -eq 0 ] && [ -z "$left" ]; then usage; fi
if [ -n "$left" ] && [ ${#names[@]} -lt 2 ]; then
	echo "smith.sh: nothing to compare: this machine has ${#names[@]} of the ways" >&2
	exit 77
fi
[ -n "$keep" ] || keep=$(mktemp -d "${TMPDIR:-/tmp}/smith.XXXXXX")
mkdir -p "$keep"

# try <seed> <flags of varesmith...>: builds and runs one program in every way, and
# prints what came of it.
try() {
	local seed=$1 dir=$work/$1 way code verdict=same differ=()
	shift
	mkdir "$dir"
	"$work/varesmith" -seed "$seed" "$@" >"$dir/main.vare"
	for way in "${!names[@]}"; do
		local out=$dir/${names[way]}
		# shellcheck disable=SC2086 # the flags are words
		if ! timeout -k 5 300 "$compiler" build -no-cache ${flags[way]} -o "$out" "$dir/main.vare" >"$out.build" 2>&1; then
			verdict=refused
			differ+=("${names[way]}")
			# A mistake of the generator is refused every way.
			[ "$way" -gt 0 ] || break
			continue
		fi
		code=0
		# shellcheck disable=SC2086 # without a runner there is no word
		timeout -k 1 "$seconds" ${runners[way]} "$out" >"$out.stdout" 2>"$out.stderr" || code=$?
		echo "$code" >"$out.exit"
		rm -f "$out" "$out.build"
		if [ "$code" -eq 124 ] || [ "$code" -eq 137 ]; then
			[ $verdict = refused ] || verdict=slow
			differ+=("${names[way]}")
			[ "$way" -gt 0 ] || break
			continue
		fi
		for part in exit stdout stderr; do
			if ! cmp -s "$dir/${names[0]}.$part" "$out.$part"; then
				[ $verdict = refused ] || verdict=different
				differ+=("${names[way]}")
				break
			fi
		done
	done
	if [ $verdict != same ]; then
		mkdir -p "$keep/$seed"
		cp "$dir/main.vare" "$keep/$seed/"
		for way in "${names[0]}" "${differ[@]}"; do
			for part in build exit stdout stderr; do
				[ ! -e "$dir/$way.$part" ] || cp "$dir/$way.$part" "$keep/$seed/"
			done
		done
		echo "seed $seed: $verdict: ${differ[*]} (kept in $keep/$seed)" >&2
	fi
	rm -rf "$dir"
	echo "$verdict"
}

end=$((SECONDS + ${minutes:-0} * 60))
for ((job = 0; job < jobs; job++)); do
	(
		for ((n = job; ; n += jobs)); do
			if [ -n "$programs" ] && [ "$n" -ge "$programs" ]; then break; fi
			if [ -n "$minutes" ] && [ "$SECONDS" -ge "$end" ]; then break; fi
			try "$((from + n))" "$@"
		done
	) >"$work/verdicts.$job" &
	workers+=($!)
done
failed=0
for worker in ${workers[@]+"${workers[@]}"}; do
	wait "$worker" || failed=1
done
workers=()

count() { cat "$work"/verdicts.* | grep -c "$1" || true; }
different=$(count '^different$')
refused=$(count '^refused$')
slow=$(count '^slow$')
rmdir "$keep" 2>/dev/null || true
echo "programs: $(count .)   ways: ${#names[@]}   differences: $different   refused by the compiler: $refused   too slow: $slow"
[ "$failed" -eq 0 ] && [ "$different" -eq 0 ] && [ "$refused" -eq 0 ] && [ "$slow" -eq 0 ] || exit 1
finish
