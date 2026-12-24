#!/bin/sh
# validation.sh [-from FILE] [flags of go test...]
#
# Prints what varecheck shows of the test programs and the examples (SPEC §22.5), the numbers of
# docs/qualification/VALIDATION.md. They come from "go test -v -run '^TestEvery(Program|C)$'
# ./check", which builds each program with -checked, natively and through C, and compares it; with -from FILE from the
# output of such a run. It fails with 1 when a program failed,
# and with 77 when one of the two tests was skipped (without gcc, or on another machine).
set -eu
. "$(dirname "$0")/portable.sh"
root=$(cd "$(dirname "$0")/.." && pwd)
if [ "${1:-}" = "-from" ]; then
	[ $# -eq 2 ] || { echo "usage: scripts/validation.sh [-from FILE] [flags of go test...]" >&2; exit 2; }
	out=$2
else
	need go
	out=$(mktemp)
	at_exit 'rm -f "$out"'
	(cd "$root" && go test -v -count=1 -timeout 120m "$@" -run '^TestEvery(Program|C)$' ./check) > "$out" 2>&1 || true
fi
sed -nE 's/^ *every_test\.go:[0-9]*: ((native|c): )/\1/p' "$out"
if grep -q '^--- SKIP: TestEvery' "$out" && ! grep -q '^--- FAIL' "$out"; then
	echo "validation.sh: not done: $(sed -nE 's/^ *[a-z_]*\.go:[0-9]*: (.* is not installed|.* alone.*)$/\1/p' "$out" | head -n 1)" >&2
	exit 77
fi
if ! grep -q '^--- PASS: TestEveryProgram' "$out" || ! grep -q '^--- PASS: TestEveryC' "$out"; then
	echo "validation.sh: the run did not pass:" >&2
	grep -E '^ *--- FAIL|_test\.go:[0-9]+:|^panic:' "$out" | grep -v -E ': (native|c): ' | head -40 >&2
	exit 1
fi
finish
