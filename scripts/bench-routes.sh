#!/bin/bash
# bench-routes.sh [-runs n] [compiler] [package dir...]
#
# The costs of route coverage (SPEC §28.7, step 63.4), for each package: "varemara test" as it is
# and with -evidence (the time on the wall, the time of the processor and the peak of memory of
# the whole command, building included, the median of the runs), the size of the program of the
# tests built natively without and with evidence (its sections .text, .rodata and .data, from
# -keep), the size of the stream, and "varemara routes -json -html" with a warm cache (its time,
# its peak and the size of the two reports). Then the command once with an empty cache, where it
# builds the tool first. The load average before each package is in its row: a row with a load
# above the number of processors is noisy. A command that ends with 1 (a test that failed) is
# measured and named; after any other exit code but 0 there is nothing to measure, and the script
# prints what the command wrote and ends with 2. A machine that the native backend has no programs
# for has "-" for their sizes. It needs /usr/bin/time (GNU's, or the one of macOS). The compiler is
# ./varemara.out by default (go build -o varemara.out ./cmd/varemara), the packages those of
# testdata/coverage/matrix.
set -euo pipefail
. "$(dirname "$0")/portable.sh"
need go /usr/bin/time
runs=3
if [ "${1:-}" = "-runs" ]; then
	if ! [[ "${2:-}" =~ ^[1-9][0-9]*$ ]]; then
		echo "usage: scripts/bench-routes.sh [-runs n] [compiler] [package dir...]" >&2
		exit 2
	fi
	runs=$2
	shift 2
fi
compiler=$(readlink -f "${1:-./varemara.out}")
shift || true
if [ $# -eq 0 ]; then
	set -- testdata/coverage/matrix/small testdata/coverage/matrix/dense testdata/coverage/matrix/recursive testdata/coverage/matrix/threaded
fi
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
own_cache "$work/cache"

# measure prints "wall cpu peak" of the command: seconds, seconds and megabytes.
measure() {
	local code=0
	measured "$work/time" "$@" >"$work/log" 2>&1 || code=$?
	if [ "$code" -gt 1 ]; then
		tail -n 20 "$work/log" >&2
		echo "bench-routes.sh: exit code $code, so nothing was measured: $*" >&2
		exit 2
	fi
	[ "$code" = 0 ] || echo "bench-routes.sh: exit code 1, measured as it is: $*" >&2
	read -r wall user sys peak <"$work/time"
	awk -v w="$wall" -v u="$user" -v s="$sys" -v p="$peak" 'BEGIN { printf "%.2f %.2f %.0f\n", w, u + s, p / 1024 }'
}

# median prints the median of each column of the lines on its input.
median() {
	awk '{ for (i = 1; i <= NF; i++) v[i, NR] = $i; n = NR; f = NF }
	END {
		for (i = 1; i <= f; i++) {
			for (a = 1; a <= n; a++) c[a] = v[i, a]
			for (a = 1; a <= n; a++) for (b = a + 1; b <= n; b++) if (c[b] + 0 < c[a] + 0) { x = c[a]; c[a] = c[b]; c[b] = x }
			printf "%s%s", c[int((n + 1) / 2)], (i < f ? " " : "\n")
		}
	}'
}

# repeat measures the command as many times as -runs says.
repeat() {
	local i
	for ((i = 0; i < runs; i++)); do measure "$@"; done
}

# size prints the bytes of the sections of a native program that -keep kept in the directory, and
# "-" when there is none.
size() {
	local total=0
	[ -f "$1/text.bin" ] || { echo -; return; }
	for f in text.bin rodata.bin data.bin; do
		[ -f "$1/$f" ] && total=$((total + $(file_size "$1/$f")))
	done
	echo "$total B"
}

echo "compiler $("$compiler" version | head -1), $runs runs, $(processors) processors"
echo
echo "| package | load | test: wall, cpu, peak | -evidence: wall, cpu, peak | program | with evidence | stream | routes: wall, cpu, peak | JSON | page |"
echo "|---|---|---|---|---|---|---|---|---|---|"
"$compiler" test "$1" >/dev/null 2>&1 || true # the library, built once into the cache
for dir in "$@"; do
	load=$(load_average | cut -d' ' -f1)
	plain=$(repeat "$compiler" test "$dir" | median)
	evid=$(repeat "$compiler" test -evidence "$work/tests.evidence" "$dir" | median)
	rm -rf "$work/k0" "$work/k1"
	"$compiler" test -backend native -keep "$work/k0" "$dir" >/dev/null 2>&1 || true
	"$compiler" test -backend native -keep "$work/k1" -evidence "$work/tests.evidence" "$dir" >/dev/null 2>&1 || true
	cov=$(repeat "$compiler" routes -json "$work/r.json" -html "$work/r.html" "$dir" | median)
	read -r pw pc pp <<<"$plain"
	read -r ew ec ep <<<"$evid"
	read -r cw cc cp <<<"$cov"
	echo "| $(basename "$dir") | $load | $pw s, $pc s, $pp MB | $ew s, $ec s, $ep MB | $(size "$work/k0") | $(size "$work/k1") | $(file_size "$work/tests.evidence") B | $cw s, $cc s, $cp MB | $(file_size "$work/r.json") B | $(file_size "$work/r.html") B |"
done
echo
rm -rf "$cache"
cold=$(measure "$compiler" routes -json "$work/r.json" "$@")
warm=$(measure "$compiler" routes -json "$work/r.json" "$@")
echo "all the packages at once: an empty cache $cold, a warm cache $warm (wall s, cpu s, peak MB)"
finish
