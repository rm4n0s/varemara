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
# gcc-strict-sanitize) and says so when none ran, as where the tests skip them; with -from FILE it is
# read from the output of such a run instead. The exit code is 2 when there is no such file, or when
# the test itself did not run or stopped before its end (a panic, a signal, the limit of its time):
# the programs behind that place were not compared.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
. scripts/portable.sh
need go
docs=docs/qualification/strict-c

if [ "${1:-}" = "-from" ]; then
	[ $# -eq 2 ] || { echo "usage: scripts/strict-c.sh [-from FILE]" >&2; exit 2; }
	json=$2
	[ -f "$json" ] && [ -r "$json" ] || { echo "strict-c.sh: cannot read $json" >&2; exit 2; }
else
	[ $# -eq 0 ] || { echo "usage: scripts/strict-c.sh [-from FILE]" >&2; exit 2; }
	json=$(mktemp)
	at_exit 'rm -f "$json"'
	go test -json -count=1 -timeout 600m ./internal/e2e -run '^TestRun$' -args -strict-only > "$json" || true
	# A program that differs makes the test fail and is counted below; tests that do not build, or
	# that stop before the first one, are nothing to count.
	if ! grep '"Test":"TestRun' "$json" >/dev/null; then
		tail -n 20 "$json" >&2
		echo "strict-c.sh: the test of the programs did not run" >&2
		exit 2
	fi
fi

# The test of the programs has a result of its own when it came to its end; one that a panic ended
# has it too.
if grep '"Test":"TestRun["/]' "$json" >/dev/null; then
	stopped=$(grep -E '"Test":"TestRun(/[^"]*)?","Output":"(panic|signal): ' "$json" | sed -n '1s/.*"Output":"\(.*\)\\n"}.*/\1/p')
	grep -E '"Action":"(pass|fail|skip)","Package":"[^"]*","Test":"TestRun"' "$json" >/dev/null || stopped=${stopped:-no result of TestRun}
	if [ -n "$stopped" ]; then
		echo "strict-c.sh: the test of the programs stopped before its end: $stopped" >&2
		exit 2
	fi
fi

# 1. The runs of the strict variants: a leaf "TestRun/programs/<program>/<variant>".
if is_clang gcc; then
	gcc="gcc (clang by another name here)"
elif command -v gcc >/dev/null; then
	gcc="gcc $(gcc -dumpfullversion)"
else
	gcc="gcc (not installed)"
fi
clang="clang (not installed)"
if command -v clang >/dev/null; then
	clang="clang $(clang --version | sed -n 's/.*clang version \([0-9.]*\).*/\1/p' | head -1)"
fi
versions="$gcc and $clang"
grep -E '"Action":"(pass|fail)","Package":"[^"]*","Test":"TestRun/programs/[^"]*-strict(-sanitize)?"' "$json" |
	sed -E 's/.*"Action":"([a-z]+)".*"Test":"TestRun\/programs\/([^"]*)\/[a-z]+-strict[a-z-]*".*/\1 \2/' |
	awk -v v="$versions" '
		{ programs[$2] = 1; if ($1 == "fail") failed++ }
		END {
			n = 0; for (p in programs) n++
			if (n == 0) { print v " with -strict-c: no program was built and run, so nothing was compared"; exit }
			printf "%s with -strict-c: %d programs built and run, %d differences\n", v, n, failed + 0
		}'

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
if ! command -v clang-tidy > /dev/null; then
	echo "clang-tidy is not installed: the C was not read by it"
else
	tidy=$(go test -count=1 -v -timeout 600m ./internal/e2e -run '^TestStrictTidy$' 2>&1) || true
	printf '%s\n' "$tidy" | sed -n 's/.*: \(clang-tidy [0-9.]*: the C of .*\)/\1/p' | grep . || { printf '%s\n' "$tidy" | tail -20 >&2; exit 1; }
fi
finish
