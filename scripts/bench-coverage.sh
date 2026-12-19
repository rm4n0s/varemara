#!/bin/bash
# bench-coverage.sh [-runs n] [compiler] [package dir...]
#
# The costs of route coverage (SPEC §28.7, step 63.4), for each package: "varemara test" as it is
# and with -evidence (the time on the wall, the time of the processor and the peak of memory of
# the whole command, building included, the median of the runs), the size of the program of the
# tests built natively without and with evidence (its sections .text, .rodata and .data, from
# -keep), the size of the stream, and "varemara coverage -json -html" with a warm cache (its time,
# its peak and the size of the two reports). Then the command once with an empty cache, where it
# builds the tool first. The load average before each package is in its row: a row with a load
# above the number of processors is noisy. The compiler is ./varemara.out by default (go build
# -o varemara.out ./cmd/varemara), the packages those of testdata/coverage/matrix.
set -euo pipefail
runs=3
if [ "${1:-}" = "-runs" ]; then
	runs=$2
	shift 2
fi
compiler=$(readlink -f "${1:-./varemara.out}")
shift || true
if [ $# -eq 0 ]; then
	set -- testdata/coverage/matrix/small testdata/coverage/matrix/dense testdata/coverage/matrix/recursive testdata/coverage/matrix/threaded
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export XDG_CACHE_HOME=$work/cache

# measure prints "wall cpu peak" of the command: seconds, seconds and megabytes.
measure() {
	/usr/bin/time -f "%e %U %S %M" -o "$work/time" "$@" >/dev/null 2>&1 || true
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

# size prints the bytes of the sections of a native program that -keep kept in the directory.
size() {
	local total=0
	for f in text.bin rodata.bin data.bin; do
		[ -f "$1/$f" ] && total=$((total + $(stat -c %s "$1/$f")))
	done
	echo "$total"
}

echo "compiler $("$compiler" version | head -1), $runs runs, $(nproc) processors"
echo
echo "| package | load | test: wall, cpu, peak | -evidence: wall, cpu, peak | program | with evidence | stream | coverage: wall, cpu, peak | JSON | page |"
echo "|---|---|---|---|---|---|---|---|---|---|"
"$compiler" test "$1" >/dev/null 2>&1 || true # the library, built once into the cache
for dir in "$@"; do
	load=$(cut -d' ' -f1 /proc/loadavg)
	plain=$(for _ in $(seq "$runs"); do measure "$compiler" test "$dir"; done | median)
	evid=$(for _ in $(seq "$runs"); do measure "$compiler" test -evidence "$work/tests.evidence" "$dir"; done | median)
	rm -rf "$work/k0" "$work/k1"
	"$compiler" test -backend native -keep "$work/k0" "$dir" >/dev/null 2>&1 || true
	"$compiler" test -backend native -keep "$work/k1" -evidence "$work/tests.evidence" "$dir" >/dev/null 2>&1 || true
	cov=$(for _ in $(seq "$runs"); do measure "$compiler" coverage -json "$work/r.json" -html "$work/r.html" "$dir"; done | median)
	read -r pw pc pp <<<"$plain"
	read -r ew ec ep <<<"$evid"
	read -r cw cc cp <<<"$cov"
	echo "| $(basename "$dir") | $load | $pw s, $pc s, $pp MB | $ew s, $ec s, $ep MB | $(size "$work/k0") B | $(size "$work/k1") B | $(stat -c %s "$work/tests.evidence") B | $cw s, $cc s, $cp MB | $(stat -c %s "$work/r.json") B | $(stat -c %s "$work/r.html") B |"
done
echo
rm -rf "$work/cache"
cold=$(measure "$compiler" coverage -json "$work/r.json" "$@")
warm=$(measure "$compiler" coverage -json "$work/r.json" "$@")
echo "all the packages at once: an empty cache $cold, a warm cache $warm (wall s, cpu s, peak MB)"
