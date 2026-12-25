#!/usr/bin/env bash
# smith.sh: random programs with new numbers, each built and run every way (SPEC
# §22.7).
#
#   scripts/smith.sh -minutes N [-from SEED] [-programs N] [-jobs N] [-timeout S]
#                    [-ways "native gcc"] [-keep DIR] [-- flags of varesmith...]
#
# It goes on until the time is over or -programs are done. The ways are those of
# scripts/smith-ways.txt, or the ones that -ways names; the first one is the
# reference. -ways can also name a way of scripts/smith-targets.txt, which has those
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
set -euo pipefail

usage() {
	sed -n '5,6s/^#  *//p' "$0" >&2
	exit 2
}

minutes=
from=1000000
programs=
jobs=$(($(nproc) / 2))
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

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
workers=()
prefix= # of Wine, when the script made it
wine_dir=${VAREMARA_WINEPREFIX:-$work/wine}

# wine_run <command...>: runs it with a prefix and a home of its own, so that Wine
# leaves the ones of the user alone, and without a window, .NET and a browser.
wine_run() {
	env WINEPREFIX="$wine_dir/prefix" HOME="$wine_dir/home" WINEDEBUG=-all \
		XDG_CONFIG_HOME="$wine_dir/home/.config" XDG_DATA_HOME="$wine_dir/home/.local/share" XDG_CACHE_HOME="$wine_dir/home/.cache" \
		WINEDLLOVERRIDES='mscoree,mshtml,winemenubuilder.exe=' DISPLAY='' WAYLAND_DISPLAY='' "$@"
}
# shellcheck disable=SC2329 # the trap calls it
finish() {
	[ -z "$prefix" ] || wine_run wineserver -k 2>/dev/null || true
	# A worker is held first, so that it starts nothing while what it runs ends.
	for worker in "${workers[@]}"; do
		kill -STOP "$worker" 2>/dev/null || true
		pkill -TERM -P "$worker" 2>/dev/null || true
		kill -KILL "$worker" 2>/dev/null || true
	done
	wait 2>/dev/null || true
	rm -rf "$work"
}
trap finish EXIT
trap 'exit 130' INT TERM

compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	compiler=$work/varemara
	(cd "$root" && go build -o "$work/" ./cmd/varemara ./cmd/varecheck) # the validator lies beside the compiler
fi
(cd "$root" && go build -o "$work/varesmith" ./cmd/varesmith)
[ -n "$keep" ] || keep=$(mktemp -d -t smith.XXXXXX)
mkdir -p "$keep"

names=()
flags=()
runners=() # what starts the program of each way: an emulator, or nothing
while read -r name rest; do
	if [ -z "$chosen" ] || [[ " $chosen " == *" $name "* ]]; then
		case " $rest " in
		*' -target linux/arm64 '*) runner=qemu-aarch64-static ;;
		*' -target linux/riscv64 '*) runner=qemu-riscv64-static ;;
		*) runner= ;;
		esac
		if [ -n "$runner" ] && ! command -v "$runner" >/dev/null; then
			if [ -n "$chosen" ]; then
				echo "smith.sh: $runner is not installed (-ways names the ways to take)" >&2
				exit 77
			fi
			echo "smith.sh: without $name: $runner is not installed" >&2
			continue
		fi
		runners+=("$runner")
		names+=("$name")
		flags+=("$rest")
	fi
done < <(cat "$root/scripts/smith-ways.txt"; [ -z "$chosen" ] || cat "$root/scripts/smith-targets.txt")
if [ ${#names[@]} -eq 0 ]; then usage; fi
for cc in gcc clang; do
	if [[ " ${flags[*]} " == *" -cc $cc "* ]] && ! command -v "$cc" >/dev/null; then
		echo "smith.sh: $cc is not installed (-ways names the ways to take)" >&2
		exit 77
	fi
done
if [[ " ${flags[*]} " == *" windows/amd64 "* ]]; then
	command -v wine >/dev/null || { echo "smith.sh: wine is not installed (-ways names the ways to take)" >&2; exit 77; }
	mkdir -p "$wine_dir/prefix" "$wine_dir/home"
	if [ -z "${VAREMARA_WINEPREFIX:-}" ]; then
		prefix=made
		wine_run wineserver -p >/dev/null 2>&1
		wine_run timeout -k 5 600 wineboot -i >/dev/null 2>&1
	fi
fi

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
		case "${flags[way]}" in
		*windows/amd64*) wine_run timeout -k 1 "$seconds" wine "$out" ;;
		*) timeout -k 1 "$seconds" ${runners[way]} "$out" ;;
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
for worker in "${workers[@]}"; do
	wait "$worker" || failed=1
done
workers=()

count() { cat "$work"/verdicts.* | grep -c "$1" || true; }
different=$(count '^different$')
refused=$(count '^refused$')
slow=$(count '^slow$')
rmdir "$keep" 2>/dev/null || true
echo "programs: $(count .)   ways: ${#names[@]}   differences: $different   refused by the compiler: $refused   too slow: $slow"
[ "$failed" -eq 0 ] && [ "$different" -eq 0 ] && [ "$refused" -eq 0 ] && [ "$slow" -eq 0 ]
