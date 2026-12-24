#!/bin/sh
# check-faults.sh [-sample N] [-list FILE] [flags of go test...]
#
# Prints how much wrong machine code varecheck reports (SPEC §22.5), numbers of
# docs/qualification/VALIDATION.md: TestFaults of check/native changes one instruction after the
# other in the functions of the thirty test programs of cmd/mutants/programs.txt, and compares each
# result with the lowered form. -sample N makes every N-th change; all of them take hours. -list
# writes those that are not reported, and make no difference, to FILE: the kind, the instruction as
# it was and as it is, its number and the function. It fails with 1 when a change that makes a
# difference is not reported, and ends with 77 when the test was skipped: this machine does not run
# what the native backend writes. The last line says so.
set -eu
. "$(dirname "$0")/portable.sh"
usage() {
	echo "usage: scripts/check-faults.sh [-sample N] [-list FILE] [flags of go test...]" >&2
	exit 2
}
every=1
list=
while :; do
	case ${1:-} in
	-sample)
		case ${2:-} in
		'' | *[!0-9]* | 0) usage ;;
		esac
		every=$2
		;;
	-list)
		[ -n "${2:-}" ] || usage
		list=$(absolute "$2") # the test runs in the directory of its package
		;;
	*) break ;;
	esac
	shift 2
done
cd "$(dirname "$0")/.."
need go
out=$(mktemp)
at_exit 'rm -f "$out"'
code=0
go test -v -count=1 -timeout 0 "$@" ./check/native -run '^TestFaults$' -every-fault "$every" -fault-list "$list" > "$out" 2>&1 || code=1
sed -n 's/^ *faults_test\.go:[0-9]*: //p' "$out"
if grep -q '^--- SKIP: TestFaults' "$out"; then
	echo "check-faults.sh: not done: $(sed -n 's/^ *[a-z_]*\.go:[0-9]*: //p' "$out" | tail -n 1)"
	exit 77
fi
grep -q '^--- PASS: TestFaults' "$out" || { [ $code -ne 0 ] || echo "check-faults.sh: the test did not run" >&2; code=1; }
[ $code -eq 0 ] || grep -v 'faults_test\.go' "$out" >&2
[ $code -eq 0 ] || exit $code
finish
