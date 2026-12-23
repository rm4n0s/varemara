#!/bin/sh
# strict-c.sh [-from FILE]
#
# Prints the three lines of SPEC §22.11 about strict C (M28):
#   1. the C compilers and how many test programs were built with -strict-c and run, and how many
#      of those runs differed from want.txt;
#   2. how many rules a test checks and how many the C compilers do (a rule counts under the kind of
#      its first row of docs/qualification/strict-c/RULES.tsv, once none of its rows is open), and
#      the number of the exceptions of EXCEPTIONS.md;
#   3. what clang-tidy found in the C of every program (TestStrictTidy), a few minutes of work.
# The first line comes from "go test -json ./internal/e2e -run '^TestRun$' -args -strict-only",
# which builds every test program in the strict variants only (gcc-strict, clang-strict,
# gcc-strict-sanitize); with -from FILE it is read from the output of such a run instead.
# The exit code is 1 when a run differed, when no program was built or when clang-tidy found
# something, 2 for a wrong usage, and 77 when gcc, clang or clang-tidy is not installed; the last
# line says which.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
docs=docs/qualification/strict-c
code=0

if [ "${1:-}" = "-from" ]; then
	[ $# -eq 2 ] || { echo "usage: scripts/strict-c.sh [-from FILE]" >&2; exit 2; }
	json=$2
else
	[ $# -eq 0 ] || { echo "usage: scripts/strict-c.sh [-from FILE]" >&2; exit 2; }
	json=$(mktemp)
	trap 'rm -f "$json"' EXIT
	go test -json -count=1 -timeout 600m ./internal/e2e -run '^TestRun$' -args -strict-only > "$json" || true
fi

# 1. The runs of the strict variants: a leaf "TestRun/programs/<program>/<variant>".
versions="gcc $(gcc -dumpfullversion 2>/dev/null || echo '(not installed)') and clang $(clang --version 2>/dev/null | sed -n 's/.*clang version \([0-9.]*\).*/\1/p' | head -1)"
grep -E '"Action":"(pass|fail)","Package":"[^"]*","Test":"TestRun/programs/[^"]*-strict(-sanitize)?"' "$json" |
	sed -E 's/.*"Action":"([a-z]+)".*"Test":"TestRun\/programs\/([^"]*)\/[a-z]+-strict[a-z-]*".*/\1 \2/' |
	awk -v v="$versions" '
		{ programs[$2] = 1; if ($1 == "fail") failed++ }
		END { n = 0; for (p in programs) n++; printf "%s with -strict-c: %d programs built and run, %d differences\n", v, n, failed + 0; exit failed > 0 ? 1 : n == 0 ? 3 : 0 }' || code=$?

# 2. The rules by the kind of their first row, once no row is open.
exceptions=$(grep -c '^### E-' "$docs/EXCEPTIONS.md" || true)
awk -F'\t' -v exceptions="$exceptions" '
	NR == 1 { next }
	!($1 in first) { first[$1] = $2; order[++n] = $1 }
	$4 == "open" { open[$1] = 1 }
	END {
		for (i = 1; i <= n; i++) {
			r = order[i]
			if (r in open) { o++ }
			else if (first[r] == "test") { t++ }
			else if (first[r] == "compiler" || first[r] == "sanitizer") { c++ }
		}
		line = sprintf("rules checked by a test: %d of %d; by the C compilers: %d of %d; exceptions: %d", t, n, c, n, exceptions)
		if (o > 0) { line = line sprintf("; still open: %d", o) }
		print line
	}' "$docs/RULES.tsv"

# 3. clang-tidy, with the checks of the rows of kind tidy: TestStrictTidy runs it and says what it found.
missing=
for tool in gcc clang clang-tidy; do
	command -v "$tool" > /dev/null || missing="$missing $tool"
done
case $missing in
*clang-tidy) echo "clang-tidy is not installed: the C was not read by it" ;;
*)
	tidy=$(go test -count=1 -v -timeout 600m ./internal/e2e -run '^TestStrictTidy$' 2>&1) || code=1
	echo "$tidy" | sed -n 's/.*: \(clang-tidy [0-9.]*: the C of .*\)/\1/p' | grep . || code=1
	[ $code -ne 1 ] || echo "$tidy" | tail -20 >&2
	;;
esac
if [ $code -ne 1 ] && [ -n "$missing" ]; then
	echo "strict-c.sh: not all of it was done: not installed:$missing"
	exit 77
fi
[ $code -eq 0 ] || exit 1
