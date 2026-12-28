#!/usr/bin/env bash
# trace.sh: which rule of the specification has which tests, for the front
# end, the native backend for each processor and the C backend (SPEC §22.2, step 27.4).
#
#   scripts/trace.sh [-o FILE] [-from FILE]... [go test flags and packages...]
#
# Runs go test -json (./... and -timeout 0 when no package is given) and
# gives what it wrote to go run ./cmd/reqtrace report, which prints the
# report and writes docs/qualification/TRACE.md. A test that failed, was
# skipped or did not run covers nothing, so a run of some packages leaves the
# rules of the others without a test. With -from FILE the output of an
# earlier go test -json is read and no test runs; a second one is read behind it. With
# -o FILE the table goes there in place of docs/qualification/TRACE.md. Without packages
# the tests of every package of the library run natively for arm64 and RISC-V too, when the emulator
# is installed: a run of ./... has a part of them. The output of go test is
# kept in <git dir>/trace/go-test.json for -from. On a system that is not Linux the
# tests that need Linux are skipped and cover nothing, so TRACE.md, which is of a run
# on Linux, is left as it is without -o, and the one of this machine is written to
# <git dir>/trace/TRACE.md. The exit code is the one
# of the report: 0, 1 when a rule in force lacks a test for a backend that it
# needs and is not in docs/qualification/open.tsv, or is there and has one,
# and 2 when the report could not be made.
set -u
. "$(dirname "$0")/portable.sh"
need git go
from=()
trace=
usage() { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
if [ "${1:-}" = "-o" ]; then
	[ $# -ge 2 ] || usage
	trace=$(absolute "$2")
	shift 2
fi
while [ "${1:-}" = "-from" ]; do
	[ $# -ge 2 ] || usage
	from+=("$(absolute "$2")")
	shift 2
done
[ ${#from[@]} -eq 0 ] || [ $# -eq 0 ] || usage
# cat would go on with the other files, and the tests of this one would be missing in the table.
for file in ${from[@]+"${from[@]}"}; do
	[ -r "$file" ] || { echo "trace.sh: cannot read $file" >&2; exit 2; }
done
cd "$(git rev-parse --show-toplevel)" || exit 2
dir="$(git rev-parse --absolute-git-dir)/trace"
mkdir -p "$dir" || exit 2
if [ ${#from[@]} -eq 0 ]; then
	from=("$dir/go-test.json")
	args=("$@")
	[ ${#args[@]} -gt 0 ] || args=(-timeout 0 ./...)
	# A test that fails is a test that covers nothing: the exit code of go
	# test is not the one of this script.
	go test -json "${args[@]}" > "${from[0]}"
	echo "trace.sh: go test ended with $?; its output is in ${from[0]}" >&2
	for pair in arm64/aarch64 riscv64/riscv64; do
		p=${pair%/*}
		if [ $# -eq 0 ] && command -v "qemu-${pair#*/}-static" > /dev/null; then
			from+=("$dir/go-test-$p.json")
			go test -json -timeout 0 ./internal/e2e -run '^TestVaremaraTests$' "-$p-only" > "${from[${#from[@]}-1]}"
			echo "trace.sh: go test for $p ended with $?; its output is in ${from[${#from[@]}-1]}" >&2
		fi
	done
fi
# Built and then run: go run ends with 1 for every exit code of the program.
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
go build -o "$work/reqtrace" ./cmd/reqtrace || exit 2
if [ -z "$trace" ] && on_linux; then
	trace=docs/qualification/TRACE.md
elif [ -z "$trace" ]; then
	trace=$dir/TRACE.md
	echo "trace.sh: docs/qualification/TRACE.md is of a run on Linux and stays as it is: the one of this machine goes to $trace" >&2
fi
cat -- "${from[@]}" | "$work/reqtrace" report -json - -trace "$trace"
