#!/usr/bin/env bash
# repro-hashes.sh: the hashes of what the native backend writes, for a comparison with
# another machine (SPEC §22.12).
#
#   scripts/repro-hashes.sh [-o FILE | -check FILE] [target...]
#
# It builds the thirty programs of cmd/mutants/programs.txt natively for linux/amd64,
# linux/arm64 and linux/riscv64, or for the targets that are named, and writes a line for
# each to testdata/repro/linux.sha256, or to FILE:
#
#   # commit 3f2c9a1e5b0c…
#   9b1d…  linux/amd64/3.5-wrap
#
# The first line has the commit, with "(with changes)" behind it when the tree has some:
# the library is an input of every program, so the file is good for that commit alone. A
# program with functions in C is linked by the C compiler of the machine: it has a line
# with a # and the reason in place of a hash.
#
# -check builds the same and compares: the lines that differ are printed, with a < for
# those of FILE. Another commit is said, and is no difference by itself.
#
# VAREMARA names the compiler; without it scripts/build.sh builds the one of this tree.
# The exit code is 1 when a hash differs or a program is not built, and 2 for a wrong
# argument.
set -euo pipefail

usage() {
	sed -n '5s/^#  *//p' "$0" >&2
	exit 2
}

out= check= targets=()
while [ $# -gt 0 ]; do
	case $1 in
	-o | -check)
		[ $# -ge 2 ] && [ -z "$out$check" ] || usage
		if [ "$1" = -o ]; then out=$2; else check=$2; fi
		case $2 in /*) ;; *) if [ "$1" = -o ]; then out=$PWD/$2; else check=$PWD/$2; fi ;; esac
		shift 2
		;;
	linux/amd64 | linux/arm64 | linux/riscv64)
		targets+=("$1")
		shift
		;;
	*) usage ;;
	esac
done
[ -z "$check" ] || [ -r "$check" ] || usage
[ ${#targets[@]} -gt 0 ] || targets=(linux/amd64 linux/arm64 linux/riscv64)
cd "$(dirname "$0")/.."
[ -n "$out$check" ] || out=$PWD/testdata/repro/linux.sha256

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	compiler=$work/varemara
	scripts/build.sh -o "$compiler"
fi
# A Mac has another command for it.
sum() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1; }

# usesC <directory> <processor>: whether the program declares functions that no assembly
# file for the processor has.
usesC() {
	local file
	grep -rq '^//vare:extern' --include='*.vare' "$1" || return 1
	for file in "$1"/*_"$2".s; do
		[ ! -e "$file" ] || return 1
	done
}

changes=$(git status --porcelain)
echo "# commit $(git rev-parse HEAD)${changes:+ (with changes)}" >"$work/hashes"
code=0
for target in "${targets[@]}"; do
	while read -r program; do
		dir=testdata/run/$program
		flags=()
		[ ! -e "$dir/flags" ] || read -r -d '' -a flags <"$dir/flags" || true
		if usesC "$dir" "${target#*/}"; then
			echo "# $target/$program: some of its functions are in C, or in assembly for another processor" >>"$work/hashes"
		elif timeout -k 5 600 "$compiler" build -no-cache -backend native -target "$target" "${flags[@]}" -o "$work/program" "$dir" >"$work/said" 2>&1; then
			echo "$(sum "$work/program")  $target/$program" >>"$work/hashes"
		else
			echo "repro-hashes.sh: $target/$program is not built:" >&2
			cat "$work/said" >&2
			code=1
		fi
	done <cmd/mutants/programs.txt
done
[ "$code" -eq 0 ] || exit 1

built=$(grep -vc '^#' "$work/hashes")
if [ -z "$check" ]; then
	mkdir -p "$(dirname "$out")"
	mv "$work/hashes" "$out"
	echo "programs: $built   targets: ${#targets[@]}   written: $out"
	exit 0
fi
first=$(head -n 1 "$check")
[ "$first" = "$(head -n 1 "$work/hashes")" ] || echo "the file is of another commit: ${first#\# }"
grep -v '^#' "$check" | grep -F "$(printf '  %s/\n' "${targets[@]}")" | sort -k 2 >"$work/theirs" || true
grep -v '^#' "$work/hashes" | sort -k 2 >"$work/ours"
diff "$work/theirs" "$work/ours" | grep '^[<>]' || true
differ=$(comm -3 <(sort "$work/theirs") <(sort "$work/ours") | awk '{ print $2 }' | sort -u | wc -l | tr -d ' ')
echo "programs: $built   targets: ${#targets[@]}   differences: $differ"
[ "$differ" -eq 0 ]
