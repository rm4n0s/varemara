#!/usr/bin/env bash
# coverage.sh: the share of the statements of each package of the compiler
# that the tests run (SPEC §22.3, step 27.7).
#
#   scripts/coverage.sh [-module DIR] [-floor FILE] [-write-floors] [-counters DIR | -from DIR] [-json FILE]
#
# Runs go test -cover over every package of the module (the repository
# without -module), with the counters of each test program in one directory,
# and with VAREMARA_TEST_COVER=1 and VAREMARA_TEST_COVERDIR set, so that the
# compiler that internal/testutil builds for the end-to-end tests uses go build
# -cover. The wrapper gives each compiler process a private counters directory
# to avoid collisions on temporary metadata names. go test gives each test a
# GOCOVERDIR of its own, which it removes. The script adds the preserved counters up with go tool
# covdata and prints, for each package of internal/, cmd/ and check/, the
# share of its statements that ran and its floor in FILE
# (docs/qualification/coverage-floor.tsv of the repository without -floor).
# A package that no test program and no compiler counted has a share of 0.
# A package two points or more above its floor is named, so that the floor
# can be raised, and one of SPEC P47 below 90 is named too.
#
# FILE has four columns, package, statements, decisions, conditions, after a
# line with these names; this script reads the first two, and a package of the
# library (std/..., scripts/coverage-std.sh) has the other two.
#
# -write-floors writes FILE from what was measured, and keeps the lines of the
# packages of the library: 90 for the packages of
# SPEC P47 (lexer, parser, types, routes, lower, cgen, native and the packages
# below it, asm, obj) that reach it, and the share rounded down for the others
# and for a package of P47 below 90 (rule 7 of M27 to M33: the entry and
# docs/QUESTIONS.md say so). A floor only goes up: a floor of FILE above what
# was measured stays. On a system that is not Linux it needs -floor: the floors
# of the repository are of the tests on Linux, and some are skipped elsewhere.
#
# -counters DIR keeps the counters in DIR, which must be empty or not exist,
# with the output of go test in DIR/test.txt; -from DIR runs no test and adds
# up the counters that are in DIR. -json FILE runs go test with -json and keeps
# its output in FILE, which "scripts/trace.sh -from FILE" reads: one run of
# every test gives the coverage and the trace of the rules. The flags of go
# test are taken from GOFLAGS (GOFLAGS='-p=4 -parallel=8' to spare the memory).
#
# Exit code: 0; 1 when a package is below its floor or has none; 2 when the
# measure could not be made (a test that failed, a tool that failed, a usage
# that is wrong).
set -u
usage() { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
. "$(dirname "$0")/portable.sh"
need git go
root=$(git rev-parse --show-toplevel) || exit 2
module=$root
floor=
write=0
counters=""
from=""
json=""
while [ $# -gt 0 ]; do
	case $1 in
	-module) [ $# -ge 2 ] || usage; module=$2; shift 2 ;;
	-floor) [ $# -ge 2 ] || usage; floor=$2; shift 2 ;;
	-write-floors) write=1; shift ;;
	-counters) [ $# -ge 2 ] || usage; counters=$2; shift 2 ;;
	-from) [ $# -ge 2 ] || usage; from=$2; shift 2 ;;
	-json) [ $# -ge 2 ] || usage; json=$2; shift 2 ;;
	*) usage ;;
	esac
done
[ -z "$counters" ] || [ -z "$from" ] || usage
[ -z "$json" ] || [ -z "$from" ] || usage
if [ $write = 1 ] && [ -z "$floor" ] && ! on_linux; then
	echo "coverage.sh: the floors of the repository are of the tests on Linux, and here some are skipped: give -floor FILE for others" >&2
	exit 2
fi
linux_floors=
[ -n "$floor" ] || on_linux || linux_floors=1
floor=${floor:-$root/docs/qualification/coverage-floor.tsv}
abs() { case $1 in /*) printf '%s\n' "$1" ;; *) printf '%s/%s\n' "$PWD" "$1" ;; esac; }
floor=$(abs "$floor")
[ -z "$counters" ] || counters=$(abs "$counters")
[ -z "$from" ] || from=$(abs "$from")
[ -z "$json" ] || json=$(abs "$json")
cd "$module" || exit 2

# The work goes under the git directory, on the disk: the counters of a whole
# run are large, and the temporary directory may be in memory.
base=$(git rev-parse --absolute-git-dir 2>/dev/null) || base=${TMPDIR:-/tmp}
work=$(mktemp -d "$base/coverage.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT
if [ -n "$from" ]; then
	dir=$from
	[ -d "$dir" ] || { echo "coverage.sh: no directory $dir" >&2; exit 2; }
	# Without a counter every package would have a share of 0.
	[ -n "$(find "$dir" -name 'covmeta.*' -print | head -n 1)" ] || { echo "coverage.sh: no counters in $dir" >&2; exit 2; }
else
	dir=${counters:-$work/counters}
	mkdir -p "$dir" || exit 2
	if [ -n "$(ls -A "$dir")" ]; then
		echo "coverage.sh: $dir is not empty" >&2
		exit 2
	fi
	log=$dir/test.txt
	[ -n "$counters" ] || log=$work/test.txt
	[ -z "$json" ] || log=$json
	flags=(-count=1 -cover -covermode=set -timeout 0)
	[ -z "$json" ] || flags+=(-json)
	# The counters of every test program and of every compiler that a test builds.
	if ! GOCOVERDIR=$dir VAREMARA_TEST_COVER=1 VAREMARA_TEST_COVERDIR=$dir go test "${flags[@]}" ./... -args -test.gocoverdir="$dir" > "$log" 2>&1; then
		if [ -n "$json" ]; then
			grep '"Action":"fail"' "$log" | grep -o '"Package":"[^"]*","Test":"[^"]*"' >&2
		else
			grep -E '^(--- FAIL|FAIL|panic:)' "$log" >&2
			tail -n 20 "$log" >&2
		fi
		if [ -z "$counters" ] && [ -z "$json" ]; then
			mv "$log" "$base/coverage-test.txt"
			log=$base/coverage-test.txt
		fi
		echo "coverage.sh: a test failed (the whole output is in $log): what the tests ran is not measured" >&2
		exit 2
	fi
fi

# Present the test counters and the isolated compiler counters to covdata in
# one directory. A metadata file with the same name describes the same counters.
inputs=$work/inputs
mkdir "$inputs" || exit 2
shopt -s nullglob
for input in "$dir" "$dir"/varemara-coverage.*; do
	for file in "$input"/covmeta.* "$input"/covcounters.*; do
		[ -f "$file" ] || continue
		link=$inputs/${file##*/}
		[ -e "$link" ] || ln -s "$file" "$link" || exit 2
	done
done
shopt -u nullglob

path=$(go list -m) || exit 2
go list ./... > "$work/list.txt" || exit 2
sed "s|^$path/||" "$work/list.txt" | grep -E '^(internal|cmd|check)(/|$)' | sort > "$work/packages.txt"
[ -s "$work/packages.txt" ] || { echo "coverage.sh: no package of internal/, cmd/ or check/ in $module" >&2; exit 2; }
pkgs=$(sed "s|^|$path/|" "$work/packages.txt" | paste -sd, -)
# The counters of all the programs as one profile, a line for each block of
# statements: "<package>/<file>:<line>.<col>,<line>.<col> <statements> <0 or 1>".
# (go tool covdata percent writes no line end behind a package without
# statements, and its next package then stands on the same line.)
if ! go tool covdata textfmt -i="$inputs" -pkg="$pkgs" -o "$work/profile.txt" 2> "$work/covdata.txt"; then
	cat "$work/covdata.txt" >&2
	exit 2
fi
# The share of each package: its statements in blocks that ran, of all of its
# statements, with one decimal as go test prints it. A package that is not in
# the profile had no counters: none of its statements ran.
awk -v path="$path/" '
	FILENAME == ARGV[1] {
		if (FNR == 1) next
		block = $1
		file = block; sub(/:[^:]*$/, "", file)
		p = file; sub(/\/[^\/]*$/, "", p); sub("^" path, "", p)
		if (!(block in seen)) { seen[block] = 1; all[p] += $2 }
		if ($3 > 0 && !(block in ran)) { ran[block] = 1; done[p] += $2 }
		next
	}
	{ printf "%s\t%.1f\n", $1, ($1 in all && all[$1] > 0) ? 100 * done[$1] / all[$1] : 0 }
' "$work/profile.txt" "$work/packages.txt" > "$work/shares.tsv"

p47='^internal/(lexer|parser|types|routes|lower|cgen|native|asm|obj)$|^internal/native/'
if [ $write = 1 ]; then
	{
		printf 'package\tstatements\tdecisions\tconditions\n'
		awk -F'\t' -v p47="$p47" '
			FILENAME == ARGV[1] { if (FNR > 1) { old[$1] = $2; line[$1] = $0 } next }
			{
				f = int($2)
				if ($1 ~ p47 && f >= 90) f = 90
				if (($1 in old) && old[$1] + 0 > f) f = old[$1] + 0
				line[$1] = $1 "\t" f "\t\t"
			}
			END { for (p in line) print line[p] }
		' "$( [ -f "$floor" ] && echo "$floor" || echo /dev/null)" "$work/shares.tsv" | sort
	} > "$work/floor.tsv" && cp "$work/floor.tsv" "$floor" || exit 2
fi

code=0
printf '%-40s %7s %6s\n' package share floor
while IFS=$'\t' read -r p s; do
	f=$(awk -F'\t' -v p="$p" 'NR > 1 && $1 == p { print $2 }' "$floor" 2>/dev/null)
	note=""
	if [ -z "$f" ]; then
		note="  no floor"; code=1
	elif awk -v s="$s" -v f="$f" 'BEGIN { exit !(s + 0 < f + 0) }'; then
		note="  below its floor"; code=1
	elif awk -v s="$s" -v f="$f" 'BEGIN { exit !(s + 0 >= f + 2) }'; then
		note="  two points above its floor: it can be raised"
	fi
	if [[ $p =~ $p47 ]] && awk -v s="$s" 'BEGIN { exit !(s + 0 < 90) }'; then
		note="$note  under the 90 of SPEC P47"
	fi
	printf '%-40s %6s%% %6s%s\n' "$p" "$s" "${f:--}" "$note"
done < "$work/shares.tsv"
# The last line is the one that evidence.sh takes for its summary.
if [ $code = 1 ] && [ -n "$linux_floors" ]; then
	echo "a package is below a floor or has none, and the floors are of the tests on Linux: on this machine that alone is no mistake (-floor FILE compares with others)"
fi
exit $code
