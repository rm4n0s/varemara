#!/usr/bin/env bash
# smith.sh: random programs with new numbers, each built and run every way (SPEC
# §22.7).
#
#   scripts/smith.sh -minutes N [-from SEED] [-programs N] [-jobs N] [-timeout S]
#                    [-ways "native gcc"] [-android] [-keep DIR] [-- flags of varesmith...]
#
# It goes on until the time is over or -programs are done. The ways are those of
# scripts/smith-ways.txt, or the ones that -ways names; the first one is the
# reference. -android adds the NDK ways on a connected adb device.
# -ways can also name a way of scripts/smith-targets.txt, which has those
# for another target: native-windows runs under Wine, in the prefix of
# VAREMARA_WINEPREFIX or in one that the script makes and takes away again. A program that a way refuses, that prints something else there or ends
# with another code, or that runs longer than -timeout seconds (20), is kept in a
# directory of DIR with what the reference and that way did. The last line has the
# counts; the exit code is 1 when a program was kept, 2 for a wrong flag, and 77 when
# a way needs a C compiler that is not installed, or one that -ways names an emulator or
# Wine that is not. Without -ways the ways whose emulator is missing are left out.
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
need go timeout cmp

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
android=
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
	-android)
		android=1
		shift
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
prefix= # of Wine, when the script made it
wine_dir=${VAREMARA_WINEPREFIX:-$work/wine}

# Give Wine its own prefix and home, and disable its windows, .NET and browser.
wine_env=(env WINEPREFIX="$wine_dir/prefix" HOME="$wine_dir/home" WINEDEBUG=-all
	XDG_CONFIG_HOME="$wine_dir/home/.config" XDG_DATA_HOME="$wine_dir/home/.local/share" XDG_CACHE_HOME="$wine_dir/home/.cache"
	WINEDLLOVERRIDES='mscoree,mshtml,winemenubuilder.exe=' DISPLAY='' WAYLAND_DISPLAY='')
# shellcheck disable=SC2329 # the trap calls it
stop() {
	trap '' HUP INT TERM
	# Each worker waits for the timeout process to finish stopping its command.
	for worker in ${workers[@]+"${workers[@]}"}; do
		kill -TERM "$worker" 2>/dev/null || true
	done
	wait 2>/dev/null || true
	[ -z "$prefix" ] || "${wine_env[@]}" wineserver -k 2>/dev/null || true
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
if [ -n "$android" ]; then
	# shellcheck source=scripts/android-device.sh
	. "$root/scripts/android-device.sh"
	androidDevice smith.sh "$root" || exit 77
fi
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
	flags+=("${rest/PROCESSOR/${androidProcessor:-}}")
	# shellcheck disable=SC2086 # the flags are words
	runners+=("$(way_runner $rest)")
done < <(
	cat "$ways"
	[ -z "$chosen" ] || cat "$root/scripts/smith-targets.txt"
	[ -z "$android" ] || cat "$root/scripts/smith-ways-android.txt"
)
if [ ${#names[@]} -eq 0 ] && [ -z "$left" ]; then usage; fi
if [ -n "$left" ] && [ ${#names[@]} -lt 2 ]; then
	echo "smith.sh: nothing to compare: this machine has ${#names[@]} of the ways" >&2
	exit 77
fi
[ -n "$keep" ] || keep=$(mktemp -d "${TMPDIR:-/tmp}/smith.XXXXXX")
mkdir -p "$keep"
if [[ " ${flags[*]} " == *" windows/amd64 "* ]]; then
	command -v wine >/dev/null || { echo "smith.sh: wine is not installed (-ways names the ways to take)" >&2; exit 77; }
	mkdir -p "$wine_dir/prefix" "$wine_dir/home"
	if [ -z "${VAREMARA_WINEPREFIX:-}" ]; then
		prefix=made
		"${wine_env[@]}" wineserver -p >/dev/null 2>&1
		# Keep the timeout helper's traps inside a worker so the campaign
		# handles interruption while Wine starts and after it is ready.
		(limited -k 5 600 "${wine_env[@]}" wineboot -i) >/dev/null 2>&1 &
		workers=("$!")
		boot_status=0
		wait "${workers[0]}" || boot_status=$?
		workers=()
		[ "$boot_status" -eq 0 ] || exit "$boot_status"
	fi
fi

# try <seed> <flags of varesmith...>: builds and runs one program in every way, and
# prints what came of it.
try() {
	local seed=$1 dir=$work/$1 way code verdict=same differ=()
	shift
	mkdir "$dir"
	limited -k 5 0 "$work/varesmith" -seed "$seed" "$@" >"$dir/main.vare"
	for way in "${!names[@]}"; do
		local out=$dir/${names[way]}
		# shellcheck disable=SC2086 # the flags are words
		if ! limited -k 5 300 "$compiler" build -no-cache ${flags[way]} -o "$out" "$dir/main.vare" >"$out.build" 2>&1; then
			verdict=refused
			differ+=("${names[way]}")
			# A mistake of the generator is refused every way.
			[ "$way" -gt 0 ] || break
			continue
		fi
		code=0
		# shellcheck disable=SC2086 # without a runner there is no word
		case "${flags[way]}" in
		*android/*) limited -k 10 "$seconds" "${androidRunner[@]}" "$out" </dev/null ;;
		*windows/amd64*) limited -k 1 "$seconds" "${wine_env[@]}" wine "$out" ;;
		*) limited -k 1 "$seconds" ${runners[way]} "$out" ;;
		esac >"$out.stdout" 2>"$out.stderr" || code=$?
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
