#!/usr/bin/env bash
# mutants.sh: how many changes of the code of a package of the compiler the tests
# notice (SPEC §22.7).
#
#   scripts/mutants.sh <package> [-only PATTERN] [-sample N] [-record] [-again] [-jobs N] [-memory GB] [-test COMMAND]
#
# The package is internal/native (with the packages below it, but for the generators of
# other processors than x86-64), internal/native/arm64
# and internal/native/riscv64 (each of those by itself), internal/asm,
# internal/obj (with those below it), internal/cgen or check (the validator, with
# all of its packages, whose tests alone run). cmd/mutants changes one place
# at a time, and the tests of a change are those of the package and then the thirty
# test programs that cmd/mutants/programs.txt lists, natively, or through gcc for the
# C backend, also as strict C and in the checked mode; for the generator of
# another processor those of internal/native too, and the programs natively for that
# processor, directly on Apple silicon for arm64 or in the emulator. A mutant is killed when one of them fails.
#
# -only takes the files with such a name (-only 'macho*.go') and -sample N every N-th
# change, with the floor of the package. Neither goes with -record, which writes the
# numbers and the floor of a whole package into docs/qualification/MUTATION.md. The
# verdicts are kept in <git dir>/mutants, so a run that was stopped goes on where it
# was; -again runs those that are alive again, after a test was written, and those whose tests
# did not end in time, as on a machine with other work. The ones that
# are alive are listed in <package>.alive there.
#
# -test runs another command in place of those tests, in the root of each copy of
# the module: how much the validator alone notices is asked with
#   -test "go test -count=1 -failfast ./check -run '^TestEveryProgram$/^(3.5-wrap|5.2-defer)$'"
# There is no floor for it and no -record, and its verdicts are kept in a file of
# their own.
#
# -jobs says how many run at once (a quarter of the processors when it is left out),
# each with -memory gigabytes at most (3; 0 for no limit, which a Linux without
# systemd-run needs). A whole package takes hours.
#
# The exit code is 1 when the share of the killed ones is below the floor of
# MUTATION.md, 2 when the run could not be made, and 77 when systemd-run is missing or
# cannot limit the memory, or the emulator is missing; the last line says so.
#
# On a system that is not Linux there is no -record, since the table is of runs on
# Linux, and -memory is the limit of each process of a change and not of all of them.
# internal/cgen needs -memory 0 there: some of its tests are built with the address
# sanitizer, which takes terabytes of addresses. What the tests skip there they do not notice, so a
# share can be below the floor. Where gcc is clang, internal/cgen is tested with clang.
set -euo pipefail
. "$(dirname "$0")/portable.sh"
need go git timeout

usage() {
	sed -n '5s/^#  *//p' "$0" >&2
	exit 2
}

[ $# -ge 1 ] || usage
package=${1%/}
shift
flags=()
jobs=$(($(processors) / 4))
memory=3
part=
command=
while [ $# -gt 0 ]; do
	case $1 in
	-record | -again)
		flags+=("$1")
		shift
		;;
	-only)
		[ $# -ge 2 ] && [ -n "$2" ] || usage
		flags+=("$1" "$2")
		part=$part-only # with verdicts of its own
		shift 2
		;;
	-sample | -jobs | -memory)
		[ $# -ge 2 ] && [[ $2 =~ ^[0-9]+$ ]] || usage
		case $1 in
		-sample)
			flags+=("$1" "$2")
			part=$part-sample # as above
			;;
		-jobs) jobs=$2 ;;
		-memory) memory=$2 ;;
		esac
		shift 2
		;;
	-test)
		[ $# -ge 2 ] && [ -n "$2" ] || usage
		command=$2
		shift 2
		;;
	*) usage ;;
	esac
done
[ "$jobs" -gt 0 ] || jobs=1
if [[ " ${flags[*]-} " == *' -record '* ]]; then
	[ -z "$command" ] || usage
	if ! on_linux; then
		echo "mutants.sh: the table of docs/qualification/MUTATION.md is of runs on Linux, and here some tests are skipped: no -record" >&2
		exit 2
	fi
fi

below=
packages=() # what is changed, when that is not the package and what is below it
also= # a package whose tests are for this one too
quick=
variants='native|native-checked'
if [ "$(host_target)" = darwin/arm64 ]; then variants=native; fi
case $package in
internal/native) below=/... quick=1 packages=(internal/native internal/native/{amd64,fix,walk}) ;;
internal/native/arm64)
	quick=1 also=./internal/native variants='native-arm64|native-arm64-nosimd'
	if [ "$(host_target)" = darwin/arm64 ]; then
		variants='native|native-nosimd'
	elif ! command -v qemu-aarch64-static >/dev/null; then
		echo "mutants.sh: qemu-aarch64-static is not installed" >&2
		exit 77
	fi
	;;
internal/native/riscv64)
	quick=1 also=./internal/native variants=native-riscv64
	if ! command -v qemu-riscv64-static >/dev/null; then
		echo "mutants.sh: qemu-riscv64-static is not installed" >&2
		exit 77
	fi
	;;
internal/obj | check) below=/... ;;
internal/asm) ;;
internal/cgen) quick=1 variants='gcc|gcc-strict|gcc-checked' ;;
*) usage ;;
esac

if is_clang gcc; then variants=${variants//gcc/clang}; fi
[ ${#packages[@]} -gt 0 ] || packages=("$package$below")

cd "$(dirname "$0")/.."
name=${package//\//-}$part
table=(-table docs/qualification/MUTATION.md)
if [ -n "$command" ]; then
	name=$name-test-$(printf %s "$command" | sha256 - | cut -c1-8)
	table=()
fi
kept=$(git rev-parse --path-format=absolute --git-common-dir)/mutants
mkdir -p "$kept"
# On the disk, with a cache of Go's own: thousands of builds are not for the cache of
# the user, and a test that is ended leaves its files.
# A run that SIGKILL ended leaves them, some 200 MB, with the number of its process in the
# name. They are named and not removed: a test may still run in there.
for old in "$kept"/work.*.*; do
	pid=${old##*/work.} pid=${pid%%.*}
	[ -d "$old" ] && ! ps -p "$pid" >/dev/null 2>&1 || continue
	echo "mutants.sh: a run that was killed left $old: remove it when no test runs there" >&2
done
work=$(mktemp -d "$kept/work.$$.XXXXXX")
at_exit 'chmod -R u+w "$work" && rm -rf "$work"'
mkdir "$work/tmp" "$work/copies"

: >"$work/test.sh"
if [ "$memory" -gt 0 ] && ! on_linux; then
	if [ "$package" = internal/cgen ]; then
		echo "mutants.sh: the address sanitizer in the tests of internal/cgen cannot run with a limit on memory here: -memory 0 runs without one" >&2
		exit 2
	fi
	if ! has_memory_limit; then
		echo "mutants.sh: this system does not hold a command to a limit on its memory: -memory 0 runs without one" >&2
		exit 2
	fi
	memory_limit $((memory * 1024)) >"$work/test.sh"
	memory=0 # the limit is in the script of the tests
fi

programs=$(sed 's/\./\\./g' cmd/mutants/programs.txt | paste -sd '|' -)
if [ -n "$command" ]; then
	printf '%s\n' "$command" >>"$work/test.sh"
elif [ "$package" = check ]; then
	# With -short a test looks at a part of the changes that it makes, and check
	# itself, which builds every test program, is left out. The tests beside the change
	# run first: they notice most of them.
	cat >>"$work/test.sh" <<'X'
own=${MUTANT_FILE%/*}
[ -z "$own" ] || go test -vet=off -short -failfast -count=1 -timeout 0 "./$own" || exit 1
go test -vet=off -short -failfast -count=1 -timeout 0 $(go list ./check/... ./cmd/varecheck | grep -v -e '/check$' ${own:+-e "/$own\$"})
X
else
	# Most changes fail a test that takes a second, so the tests run with -short first. A
	# comparison of the encoder with the tools of others is left out: the golden files have
	# the bytes of every form, which were compared with them.
	skip="-skip '^(TestAllGNU|TestAllLLVM|TestAllApple|TestAllReadBack|TestAgainstGNU.*)\$'"
	if [ -n "$quick" ]; then
		# Most changes of the code generator show in the listings, which one package has.
		case $package in
		internal/native) echo "go test -vet=off -count=1 -run '^TestListing\$' ./internal/native/amd64 &&" ;;
		internal/native/*) echo "go test -vet=off -count=1 -run '^TestListing\$' ./$package &&" ;;
		esac >>"$work/test.sh"
		echo "go test -vet=off -short -failfast -count=1 -timeout 0 $skip ./$package$below $also &&" >>"$work/test.sh"
	fi
	cat >>"$work/test.sh" <<X
go test -vet=off -failfast -count=1 -timeout 0 $skip ./$package$below $also &&
go test -vet=off -failfast -count=1 -timeout 0 -parallel 4 -run '^TestRun\$/^programs\$/^($programs)\$/^($variants)\$' ./internal/e2e
X
fi
test="sh '$work/test.sh'"
if [ "$memory" -gt 0 ]; then
	if ! systemd-run --user --scope --quiet --collect -p MemoryMax=64M true 2>/dev/null; then
		echo "mutants.sh: systemd-run cannot limit the memory of a command here: -memory 0 runs without a limit" >&2
		exit 77
	fi
	test="exec systemd-run --user --scope --quiet --collect -p MemoryMax=${memory}G -p MemorySwapMax=0 -p OOMPolicy=kill -- $test"
fi

go build -o "$work/mutants" ./cmd/mutants
case $variants in
native*)
	go build -o "$work/varemara" ./cmd/varemara
	has_native "$work/varemara" ||
		echo "mutants.sh: no native backend for this machine: the test programs do not run, and the tests of the package alone notice a change" >&2
	;;
esac
commit=$(git rev-parse --short=8 HEAD)
[ -z "$(git status --porcelain -- "$package")" ] || commit="$commit and changes"
code=0
# With a signal to the script alone cmd/mutants ends too, and what it runs. There is no limit (0).
export TMPDIR="$work/tmp" GOCACHE="$work/cache"
limited 0 "$work/mutants" -test "$test" -work "$work/copies" -jobs "$jobs" \
	${table[@]+"${table[@]}"} -commit "$commit" -log "$kept/$name.log" -alive "$kept/$name.alive" \
	${flags[@]+"${flags[@]}"} "${packages[@]}" || code=$?
[ "$code" -eq 2 ] || echo "the ones that are alive: $kept/$name.alive" >&2
[ "$code" -eq 0 ] || exit "$code"
finish
