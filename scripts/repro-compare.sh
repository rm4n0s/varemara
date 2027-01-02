#!/usr/bin/env bash
# repro-compare.sh: does a compiler on this machine write the same Linux
# programs, byte for byte, as the one on Linux did (SPEC §22.12, step 50.1)?
#
#   scripts/repro-compare.sh [-baseline FILE] [-commit REV] [-script FILE] [-keep FILE] [-target TARGET]
#
# The hashes of Linux are in testdata/repro/linux.sha256 (-baseline), which
# scripts/repro-hashes.sh writes there (step 36.8) with the commit in its first
# line. They are good for that commit only, since the library is an input of
# every program. So this script makes a clone of the repository at that commit
# in a temporary directory, runs its scripts/repro-hashes.sh there, on this
# machine, and compares the lines behind the first of the two files, in any order.
# Nothing in the repository is changed.
#
# -commit is for a file whose first line does not name the commit, -script runs
# another repro-hashes.sh in the clone (one that was made to run on this system
# after that commit), and -keep keeps the hashes of this machine in FILE. -target
# linux/arm64 compares the programs for that target alone, for a compiler that cannot
# write those for the other one here. A line with a # is a remark, as repro-hashes.sh
# writes it for a program with functions in C, and is no hash.
# VAREMARA_REPRO_TIMEOUT is the limit of the run in seconds (1800).
#
# Exit code: 0 when every line is the same; 1 when a line differs or is in one
# of the files only, and each is printed; 2 when the two could not be compared
# (no file of hashes, no such commit, a script that failed), or not all of them:
# a line without a SHA-256, as for a program that could not be built on this
# machine, is printed and is never the same as another.
set -euo pipefail
top=$(git rev-parse --show-toplevel) || exit 2
. "$(dirname "$0")/portable.sh"
need git go timeout

usage() { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
fail() { echo "repro-compare.sh: $*" >&2; exit 2; }
hashes=testdata/repro/linux.sha256
baseline=$top/$hashes commit='' script='' keep='' target=''
while [ $# -gt 0 ]; do
	[ $# -ge 2 ] || usage
	case $1 in
	-baseline) baseline=$2 ;;
	-commit) commit=$2 ;;
	-script) script=$2 ;;
	-keep) keep=$2 ;;
	-target)
		case $2 in linux/amd64 | linux/arm64) target=$2 ;; *) usage ;; esac
		;;
	*) usage ;;
	esac
	shift 2
done
[ -f "$baseline" ] || fail "no hashes of Linux in $baseline: scripts/repro-hashes.sh writes them on Linux (steps 36.8 and 49.4)"
[ -z "$script" ] || [ -f "$script" ] || fail "no script $script"

if [ -z "$commit" ]; then
	commit=$(sed -n 1p "$baseline" | grep -oE '\b[0-9a-f]{12,40}\b' | head -n 1) || fail "the first line of $baseline names no commit: give -commit"
fi
commit=$(git -C "$top" rev-parse --verify --quiet "$commit^{commit}") || fail "the repository has no commit $commit: fetch it first"

work=$(mktemp -d)
at_exit 'rm -rf "$work"'
# lines: what is compared of a file of hashes. The first line is the commit.
lines() { sed 1d "$1" | sed -e '/^[[:space:]]*$/d' -e '/^#/d' | { [ -z "$target" ] && cat || grep -F "  $target/" || true; } | LC_ALL=C sort; }
lines "$baseline" >"$work/linux"
[ -s "$work/linux" ] || fail "$baseline has no hash${target:+ for $target}"
# split <name>: moves the lines of the file without a SHA-256 to <name>.none.
split() {
	grep -vwE '[0-9a-f]{64}' "$work/$1" >"$work/$1.none" || true
	grep -wE '[0-9a-f]{64}' "$work/$1" >"$work/$1.hashes" || true
	mv "$work/$1.hashes" "$work/$1"
}
split linux
if [ -s "$work/linux.none" ]; then
	sed 's/^/no hash: /' "$work/linux.none" >&2
	fail "$baseline has lines without a hash"
fi

git clone --quiet --shared --no-checkout "$top" "$work/tree" || fail "cannot clone $top"
git -C "$work/tree" -c advice.detachedHead=false checkout --quiet "$commit" || fail "cannot check out $commit"
if [ -n "$script" ]; then
	cp "$script" "$work/tree/scripts/repro-hashes.sh"
	cp "$(dirname "$0")/portable.sh" "$work/tree/scripts/portable.sh"
fi
[ -f "$work/tree/scripts/repro-hashes.sh" ] || fail "the commit $commit has no scripts/repro-hashes.sh: give -script"
# What the script does not write must not be taken for what it wrote.
rm -f "$work/tree/$hashes"
echo "commit $commit, $(go env GOHOSTOS)/$(go env GOHOSTARCH), $(go version)"
# An older checkout may include retired processors by default.
targets=(linux/amd64 linux/arm64)
if [ -n "$target" ]; then targets=("$target"); fi
if ! limited -k 10 "${VAREMARA_REPRO_TIMEOUT:-1800}" sh -c 'cd "$1" && shift && exec bash scripts/repro-hashes.sh "$@"' sh "$work/tree" "${targets[@]}" >"$work/log" 2>&1; then
	tail -n 20 "$work/log" >&2
	fail "scripts/repro-hashes.sh failed on this machine"
fi
[ -f "$work/tree/$hashes" ] || fail "scripts/repro-hashes.sh wrote no $hashes"
[ -z "$keep" ] || cp "$work/tree/$hashes" "$keep"
lines "$work/tree/$hashes" >"$work/here"
split here

sed 's/^/no hash: /' "$work/here.none"
none=$(count_lines <"$work/here.none")
if cmp -s "$work/linux" "$work/here"; then
	[ "$none" = 0 ] || fail "$none lines of this machine have no hash"
	echo "the same: $(count_lines <"$work/linux") hashes"
	finish
fi
LC_ALL=C comm -23 "$work/linux" "$work/here" | sed 's/^/on Linux: /'
LC_ALL=C comm -13 "$work/linux" "$work/here" | sed 's/^/here:     /'
different=$(LC_ALL=C comm -23 "$work/linux" "$work/here" | count_lines)
echo "not the same: $different of $(count_lines <"$work/linux") hashes of Linux are not those of this machine"
# Programs that could not be built here are not programs that differ: when they
# are all that lacks, nothing was found to be wrong.
if [ "$none" -ge "$different" ] && [ "$none" -gt 0 ] && [ -z "$(LC_ALL=C comm -13 "$work/linux" "$work/here")" ]; then
	echo "the same: $(($(count_lines <"$work/linux") - different)) hashes"
	fail "$none programs could not be compared: they have no hash on this machine"
fi
exit 1
