#!/usr/bin/env bash
# coverage-std.sh: the shares of the statements, the decisions and the
# conditions (MC/DC) of each package of the standard library that its tests
# reach (SPEC §22.3, step 27.11).
#
#   scripts/coverage-std.sh [-root DIR] [-floor FILE] [-write-floors] [-runs N] [-keep DIR | -from DIR]
#
# Runs varemara test -covermode mcdc over every package below DIR (std of the
# repository without -root), with the compiler in $VAREMARA or one built from
# the repository, and prints for each package that has tests its three shares
# and its floors in FILE (docs/qualification/coverage-floor.tsv of the
# repository without -floor), where a package of the library is named std/ and
# its import path. A package below one of its floors is named, and so is one
# two points above one, so that the floor can be raised. The numbers are what
# the tests reach: no package is brought to a number.
#
# The tests of some packages reach more or less of them from one run to the
# next (threads, time): -runs N runs them N times (1 without it), and a share is
# the lowest of the N. -write-floors writes the three shares into FILE as the
# floors of each package, rounded down, a point lower, and lower by as many
# whole points more as the N shares lay apart (rounded up), and keeps the lines
# of the other packages; a floor of FILE above that stays: a floor only goes
# up. On a system that is not Linux -write-floors needs -floor: the floors of
# the repository are of the tests on Linux. -keep DIR
# keeps the output of each run in DIR/test-<n>.txt, and -from DIR reads such
# outputs, every DIR/test-*.txt, without running a test.
#
# The flags of varemara test can be given in $VAREMARA_TEST_FLAGS (-backend c,
# for one).
#
# Exit code: 0; 1 when a package is below a floor or has none; 2 when the
# measure could not be made (a test that failed, a usage that is wrong).
set -u
usage() { sed -n '6p' "$0" | sed 's/^# *//' >&2; exit 2; }
repo=$(cd "$(dirname "$0")/.." && pwd) || exit 2
. "$repo/scripts/portable.sh"
need git
root=$repo/std
floor=
write=0
runs=1
keep=""
from=""
while [ $# -gt 0 ]; do
	case $1 in
	-root) [ $# -ge 2 ] || usage; root=$2; shift 2 ;;
	-floor) [ $# -ge 2 ] || usage; floor=$2; shift 2 ;;
	-write-floors) write=1; shift ;;
	-runs) [ $# -ge 2 ] || usage; runs=$2; shift 2 ;;
	-keep) [ $# -ge 2 ] || usage; keep=$2; shift 2 ;;
	-from) [ $# -ge 2 ] || usage; from=$2; shift 2 ;;
	*) usage ;;
	esac
done
case $runs in '' | *[!0-9]* | 0) usage ;; esac
[ -z "$keep" ] || [ -z "$from" ] || usage
if [ $write = 1 ] && [ -z "$floor" ] && ! on_linux; then
	echo "coverage-std.sh: the floors of the repository are of the tests on Linux, and here some are skipped: give -floor FILE for others" >&2
	exit 2
fi
linux_floors=
[ -n "$floor" ] || on_linux || linux_floors=1
floor=${floor:-$repo/docs/qualification/coverage-floor.tsv}
abs() { case $1 in /*) printf '%s\n' "$1" ;; *) printf '%s/%s\n' "$PWD" "$1" ;; esac; }
floor=$(abs "$floor")
root=$(abs "$root")
[ -z "$keep" ] || { keep=$(abs "$keep"); mkdir -p "$keep" || exit 2; }
[ -z "$from" ] || from=$(abs "$from")
base=$(git rev-parse --absolute-git-dir 2>/dev/null) || base=${TMPDIR:-/tmp}
work=$(mktemp -d "$base/coverage-std.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT

# A package that passed: "coverage: 87.5% of statements, 75.0% of decisions,
# 50.0% of conditions (MC/DC)" and then "ok  	<path>". One without
# statements has "coverage: [no statements]", and no number.
shares() {
	awk '
		/^coverage: [0-9.]+% of statements/ {
			s = $2; d = $5; c = $8
			gsub(/[%,]/, "", s); gsub(/[%,]/, "", d); gsub(/[%,]/, "", c)
			have = 1
			next
		}
		/^ok  \t/ && have { split($0, f, "\t"); print "std/" f[2] "\t" s "\t" d "\t" c }
		{ have = 0 }
	' "$1"
}
if [ -n "$from" ]; then
	set -- "$from"/test-*.txt
	[ -f "$1" ] || { echo "coverage-std.sh: no test-*.txt in $from" >&2; exit 2; }
	for f in "$@"; do shares "$f"; done > "$work/all.tsv"
	runs=$#
else
	compiler=${VAREMARA:-}
	if [ -z "$compiler" ]; then
		need go
		compiler=$work/varemara
		(cd "$repo" && go build -o "$compiler" ./cmd/varemara) || exit 2
	fi
	for ((n = 1; n <= runs; n++)); do
		out=$work/test-$n.txt
		[ -z "$keep" ] || out=$keep/test-$n.txt
		# shellcheck disable=SC2086 # the flags are words
		if ! (cd "$root" && "$compiler" test ${VAREMARA_TEST_FLAGS:-} -covermode mcdc ./...) > "$out" 2>&1; then
			grep -E '^(--- FAIL|FAIL|panic:)' "$out" >&2
			tail -n 20 "$out" >&2
			echo "coverage-std.sh: a test failed: what the tests reach is not measured" >&2
			exit 2
		fi
		shares "$out"
	done > "$work/all.tsv"
fi
# The lowest of the runs, and how far the runs lay apart, of each share. A
# package that is not in every run is a mistake of the runs.
awk -F'\t' -v runs="$runs" '
	{
		seen[$1]++
		for (k = 2; k <= 4; k++) {
			if (!(($1, k) in lo) || $k + 0 < lo[$1, k]) lo[$1, k] = $k + 0
			if (!(($1, k) in hi) || $k + 0 > hi[$1, k]) hi[$1, k] = $k + 0
		}
	}
	END {
		for (p in seen) {
			if (seen[p] != runs) { print "coverage-std.sh: " p " is not in every run" > "/dev/stderr"; bad = 1 }
			printf "%s", p > "'"$work"'/shares.tsv"
			printf "%s", p > "'"$work"'/spread.tsv"
			for (k = 2; k <= 4; k++) {
				printf "\t%.1f", lo[p, k] > "'"$work"'/shares.tsv"
				printf "\t%.1f", hi[p, k] - lo[p, k] > "'"$work"'/spread.tsv"
			}
			print "" > "'"$work"'/shares.tsv"
			print "" > "'"$work"'/spread.tsv"
		}
		exit bad
	}
' "$work/all.tsv" || exit 2
[ -f "$work/shares.tsv" ] || : > "$work/shares.tsv"
sort -o "$work/shares.tsv" "$work/shares.tsv"
[ -s "$work/shares.tsv" ] || { echo "coverage-std.sh: no package with tests in $root" >&2; exit 2; }

if [ $write = 1 ]; then
	{
		printf 'package\tstatements\tdecisions\tconditions\n'
		awk -F'\t' '
			FILENAME == ARGV[1] {
				if (FNR > 1) { line[$1] = $0; for (k = 2; k <= 4; k++) old[$1, k] = $k }
				next
			}
			FILENAME == ARGV[2] { for (k = 2; k <= 4; k++) spread[$1, k] = $k; next }
			{
				out = $1
				for (k = 2; k <= 4; k++) {
					# A point below the lowest share, rounded down, and as
					# many more as the runs lay apart.
					f = int($k) - 1
					d = spread[$1, k] + 0
					if (d > 0) f -= (d == int(d)) ? d : int(d) + 1
					if (f < 0) f = 0
					if (old[$1, k] != "" && old[$1, k] + 0 > f) f = old[$1, k] + 0
					out = out "\t" f
				}
				line[$1] = out
			}
			END { for (p in line) print line[p] }
		' "$( [ -f "$floor" ] && echo "$floor" || echo /dev/null)" "$work/spread.tsv" "$work/shares.tsv" | sort
	} > "$work/floor.tsv" && cp "$work/floor.tsv" "$floor" || exit 2
fi

code=0
printf '%-36s %21s %21s %21s\n' package statements decisions conditions
while IFS=$'\t' read -r p s d c; do
	line=$(awk -F'\t' -v p="$p" 'NR > 1 && $1 == p { print $2 "\t" $3 "\t" $4 }' "$floor" 2>/dev/null)
	note=""
	if [ -z "$line" ]; then
		note="  no floor"; code=1
	fi
	IFS=$'\t' read -r fs fd fc <<< "$line"
	cells=""
	for pair in "$s:${fs:-}" "$d:${fd:-}" "$c:${fc:-}"; do
		v=${pair%%:*} f=${pair#*:}
		cells="$cells $(printf '%7s%% (floor %3s)' "$v" "${f:--}")"
		[ -n "$f" ] || continue
		if awk -v v="$v" -v f="$f" 'BEGIN { exit !(v + 0 < f + 0) }'; then
			note="  below a floor"; code=1
		elif [ -z "$note" ] && awk -v v="$v" -v f="$f" 'BEGIN { exit !(v + 0 >= f + 2) }'; then
			note="  two points above a floor: it can be raised"
		fi
	done
	printf '%-36s%s%s\n' "$p" "$cells" "$note"
done < "$work/shares.tsv"
# The last line is the one that evidence.sh takes for its summary.
if [ $code = 1 ] && [ -n "$linux_floors" ]; then
	echo "a package is below a floor or has none, and the floors are of the tests on Linux: on this machine that alone is no mistake (-floor FILE compares with others)"
fi
exit $code
