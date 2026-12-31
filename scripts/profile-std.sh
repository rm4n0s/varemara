#!/usr/bin/env bash
# profile-std.sh: which packages of the standard library keep the rules of the
# safety profile (SPEC §22.8, step 31.8).
#
#   scripts/profile-std.sh [-check] [-jobs N] [-readme FILE] [-platform linux|darwin] [regexp]
#
# Asks varemara dev profile about each package that has a row in the table of
# std/README.md, or only about those whose import path matches the regexp, with
# the compiler in $VAREMARA or one built from the repository, and writes what it
# says into the column "Safety profile" of the row: yes, or the first rule that
# the package breaks and where (SP-2 sort.vare:214). The place is a line of the
# package itself when it has one that breaks a rule, and else one of a package
# that it imports, with its import path (SP-2 std:io/io.vare:414). A program of
# the library, which no program imports, has "a program" there.
#
# A package is looked at whole: every function of it is part of a program that
# keeps the rules, for the operating system of this machine, once natively and
# once over the C library.
#
# -check writes nothing: it prints the rows whose column says something else,
# as a difference. -jobs N asks about N packages at a time, 2 without it.
# -platform selects the expected table entries if VAREMARA was configured
# to use a different host. It does not change the compiler's target.
#
# Exit code: 0; 1 when -check finds a difference; 2 when a package could not be
# looked at, or the usage is wrong; 77 on a machine that the native backend does
# not write programs for, which cannot be asked.
set -u
. "$(dirname "$0")/portable.sh"
need go git
usage() { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
repo=$(cd "$(dirname "$0")/.." && pwd) || exit 2
readme=$repo/std/README.md
check=0
jobs=2
profile_platform=
while [ $# -gt 0 ]; do
	case $1 in
	-check) check=1; shift ;;
	-jobs) [ $# -ge 2 ] || usage; jobs=$2; shift 2 ;;
	-readme) [ $# -ge 2 ] || usage; readme=$2; shift 2 ;;
	-platform) [ $# -ge 2 ] || usage; profile_platform=$2; shift 2 ;;
	-*) usage ;;
	*) break ;;
	esac
done
[ $# -le 1 ] || usage
only=${1:-.}
case $jobs in '' | *[!0-9]* | 0) usage ;; esac
[ -r "$readme" ] || { echo "profile-std.sh: cannot read $readme" >&2; exit 2; }

base=$(git -C "$repo" rev-parse --absolute-git-dir 2>/dev/null) || base=${TMPDIR:-/tmp}
work=$(mktemp -d "$base/profile-std.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT
compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
	compiler=$work/varemara
	(cd "$repo" && go build -o "$compiler" ./cmd/varemara) || exit 2
fi
if ! on_linux && ! has_native "$compiler"; then
	echo "profile-std.sh: not done: the native backend writes no programs for this machine" >&2
	exit 77
fi

[ -n "$profile_platform" ] || profile_platform=$(go env GOHOSTOS) || exit 2
case $profile_platform in linux|darwin) ;; *) usage ;; esac

# The rows of the packages end in the column of the rule.
sed -n 's/^| `\([^`]*\)` | .* | `VL-[0-9]*`: .*|$/\1/p' "$readme" | grep -E -- "$only" >"$work/packages"
[ -s "$work/packages" ] || { echo "profile-std.sh: no package of the table matches $only" >&2; exit 2; }
awk '/\/cmd\// { print $0 "\ta program" }' "$work/packages" >"$work/found"
grep -v /cmd/ "$work/packages" |
	xargs -r -P "$jobs" -n 4 "$compiler" dev profile >"$work/said" 2>"$work/failed" ||
	{ echo "profile-std.sh: a package could not be looked at:" >&2; cat "$work/failed" >&2; exit 2; }
cat "$work/said" >>"$work/found"
if [ "$(count_lines <"$work/found")" -ne "$(count_lines <"$work/packages")" ]; then
	echo "profile-std.sh: the compiler did not speak of every package" >&2
	exit 2
fi

# Find the column by its heading so target columns can be added independently.
awk -F'|' -v OFS='|' -v platform="$profile_platform" -v before="$work/before" -v after="$work/after" '
	NR == FNR { split($0, a, "\t"); said[a[1]] = a[2]; next }
	/^\| Package \|/ {
		for (i = 1; i <= NF; i++) {
			if ($i == " Safety profile ") profile = i
		}
	}
	/^\| `[^`]*` \| .*`VL-[0-9]*`: / {
		if (!profile || profile >= NF) {
			print "profile-std.sh: cannot find the Safety profile column" > "/dev/stderr"
			exit 2
		}
		split($2, name, "`")
		if (name[2] in said) {
			# The Linux value stands on its own when both hosts agree.
			value = $profile
			sub(/^ +/, "", value)
			sub(/ +$/, "", value)
			marker = "<br>macOS "
			pos = index(value, marker)
			linux = pos ? substr(value, 1, pos - 1) : value
			mac = pos ? substr(value, pos + length(marker)) : linux
			if (platform == "darwin") {
				old = mac
				mac = said[name[2]]
			} else {
				old = linux
				linux = said[name[2]]
				if (!pos) mac = linux
			}
			print "|" $2 "| " old " |" > before
			print "|" $2 "| " said[name[2]] " |" > after
			$profile = " " linux (mac == linux ? "" : marker mac) " "
		}
	}
	{ print }' "$work/found" "$readme" >"$work/readme"
if [ $check = 1 ]; then
	diff "$work/before" "$work/after" && exit 0
	echo "profile-std.sh: the column \"Safety profile\" of $readme is another one: run scripts/profile-std.sh" >&2
	exit 1
fi
cmp -s "$work/readme" "$readme" || cat "$work/readme" >"$readme"
