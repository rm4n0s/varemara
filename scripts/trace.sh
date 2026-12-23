#!/usr/bin/env bash
# trace.sh: which rule of the specification has which tests, for the front
# end, the native backend and the C backend (SPEC §22.2, step 27.4).
#
#   scripts/trace.sh [-o FILE] [-from FILE] [go test flags and packages...]
#
# Runs go test -json (./... and -timeout 0 when no package is given) and
# gives what it wrote to go run ./cmd/reqtrace report, which prints the
# report and writes docs/qualification/TRACE.md. A test that failed, was
# skipped or did not run covers nothing, so a run of some packages leaves the
# rules of the others without a test. With -from FILE the output of an
# earlier go test -json is read and no test runs, and with -o FILE the table goes
# there in place of docs/qualification/TRACE.md. The output of go test is
# kept in <git dir>/trace/go-test.json for -from. The exit code is the one
# of the report: 0, 1 when a rule in force lacks a test for a backend that it
# needs and is not in docs/qualification/open.tsv, or is there and has one,
# and 2 when the report could not be made.
set -u
cd "$(git rev-parse --show-toplevel)" || exit 2
from=""
trace=()
usage() { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
if [ "${1:-}" = "-o" ]; then
	[ $# -ge 2 ] || usage
	trace=(-trace "$2")
	shift 2
fi
if [ "${1:-}" = "-from" ]; then
	[ $# -eq 2 ] || usage
	from=$2
	shift 2
fi
if [ -z "$from" ]; then
	dir="$(git rev-parse --git-dir)/trace"
	mkdir -p "$dir" || exit 2
	from="$dir/go-test.json"
	args=("$@")
	[ ${#args[@]} -gt 0 ] || args=(-timeout 0 ./...)
	# A test that fails is a test that covers nothing: the exit code of go
	# test is not the one of this script.
	go test -json "${args[@]}" > "$from"
	echo "trace.sh: go test ended with $?; its output is in $from" >&2
fi
go run ./cmd/reqtrace report "${trace[@]}" -json "$from"
