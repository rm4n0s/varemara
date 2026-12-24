#!/usr/bin/env bash
# mutants.sh: how many changes of the code of a package of the compiler the tests
# notice (SPEC §22.7).
#
#   scripts/mutants.sh <package> [-sample N] [-record] [-again] [-jobs N] [-memory GB] [-test COMMAND]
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
# processor, in the emulator. A mutant is killed when one of them fails.
#
# -sample N takes every N-th change. -record writes the numbers and the floor into
# docs/qualification/MUTATION.md. The verdicts are kept in <git dir>/mutants, so a run
# that was stopped goes on where it was; -again runs those that are alive again, after
# a test was written. The ones that are alive are listed in <package>.alive there.
#
# -test runs another command in place of those tests, in the root of each copy of
# the module: how much the validator alone notices is asked with
#   -test "go test -count=1 -failfast ./check -run '^TestEveryProgram$/^(3.5-wrap|5.2-defer)$'"
# There is no floor for it and no -record, and its verdicts are kept in a file of
# their own.
#
# -jobs says how many run at once (a quarter of the processors when it is left out),
# each with -memory gigabytes at most (3; 0 for no limit, which a machine without
# systemd-run needs). A whole package takes hours.
#
# The exit code is 1 when the share of the killed ones is below the floor of
# MUTATION.md, 2 when the run could not be made, and 77 when systemd-run is missing or
# cannot limit the memory, or the emulator is missing; the last line says so.
set -euo pipefail

usage() {
	sed -n '5s/^#  *//p' "$0" >&2
	exit 2
}

[ $# -ge 1 ] || usage
package=${1%/}
shift
flags=()
jobs=$(($(nproc) / 4))
memory=3
sample=
command=
while [ $# -gt 0 ]; do
	case $1 in
	-record | -again)
		flags+=("$1")
		shift
		;;
	-sample | -jobs | -memory)
		[ $# -ge 2 ] && [[ $2 =~ ^[0-9]+$ ]] || usage
		case $1 in
		-sample)
			flags+=("$1" "$2")
			sample=-sample # with verdicts of its own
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
[ -z "$command" ] || [[ " ${flags[*]} " != *' -record '* ]] || usage

below=
packages=() # what is changed, when that is not the package and what is below it
also= # a package whose tests are for this one too
quick=
variants='native|native-checked'
case $package in
internal/native) below=/... quick=1 packages=(internal/native internal/native/{amd64,fix,walk}) ;;
internal/native/arm64)
	quick=1 also=./internal/native variants='native-arm64|native-arm64-nosimd'
	if ! command -v qemu-aarch64-static >/dev/null; then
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

[ ${#packages[@]} -gt 0 ] || packages=("$package$below")

cd "$(dirname "$0")/.."
name=${package//\//-}$sample
table=(-table docs/qualification/MUTATION.md)
if [ -n "$command" ]; then
	name=$name-test-$(printf %s "$command" | sha256sum | cut -c1-8)
	table=()
fi
kept=$(git rev-parse --path-format=absolute --git-common-dir)/mutants
mkdir -p "$kept"
# On the disk, with a cache of Go's own: thousands of builds are not for the cache of
# the user, and a test that is ended leaves its files.
work=$(mktemp -d "$kept/work.XXXXXX")
trap 'chmod -R u+w "$work" && rm -rf "$work"' EXIT
mkdir "$work/tmp" "$work/copies"

programs=$(sed 's/\./\\./g' cmd/mutants/programs.txt | paste -sd '|')
if [ -n "$command" ]; then
	printf '%s\n' "$command" >"$work/test.sh"
elif [ "$package" = check ]; then
	# With -short a test looks at a part of the changes that it makes, and check
	# itself, which builds every test program, is left out. The tests beside the change
	# run first: they notice most of them.
	cat >"$work/test.sh" <<'X'
own=${MUTANT_FILE%/*}
[ -z "$own" ] || go test -vet=off -short -failfast -count=1 -timeout 0 "./$own" || exit 1
go test -vet=off -short -failfast -count=1 -timeout 0 $(go list ./check/... ./cmd/varecheck | grep -v -e '/check$' ${own:+-e "/$own\$"})
X
else
	# Most changes fail a test that takes a second, so the tests run with -short first. A
	# comparison of the encoder with the tools of others is left out: the golden files have
	# the bytes of every form, which were compared with them.
	skip="-skip '^(TestAllGNU|TestAllLLVM|TestAllReadBack|TestAgainstGNU.*)\$'"
	if [ -n "$quick" ]; then
		# Most changes of the code generator show in the listings, which one package has.
		case $package in
		internal/native) echo "go test -vet=off -count=1 -run '^TestListing\$' ./internal/native/amd64 &&" ;;
		internal/native/*) echo "go test -vet=off -count=1 -run '^TestListing\$' ./$package &&" ;;
		esac >"$work/test.sh"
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
commit=$(git rev-parse --short=8 HEAD)
[ -z "$(git status --porcelain -- "$package")" ] || commit="$commit and changes"
code=0
TMPDIR="$work/tmp" GOCACHE="$work/cache" "$work/mutants" -test "$test" -work "$work/copies" -jobs "$jobs" \
	"${table[@]}" -commit "$commit" -log "$kept/$name.log" -alive "$kept/$name.alive" \
	"${flags[@]}" "${packages[@]}" || code=$?
[ "$code" -eq 2 ] || echo "the ones that are alive: $kept/$name.alive" >&2
exit "$code"
