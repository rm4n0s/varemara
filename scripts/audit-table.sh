#!/usr/bin/env bash
# audit-table.sh: write the table of the packages of an audit of the standard
# library (SPEC §28.8) from the results of scripts/audit-std.sh, in Markdown.
#
#   scripts/audit-table.sh TESTS-DIR [ROUTES-DIR]
#
# TESTS-DIR is a directory that audit-std.sh wrote. The routes are read from
# ROUTES-DIR when it is given: a later run of the routes modes alone. Every
# package of TESTS-DIR has one row, and one without a result says so: the
# script fails with 1 when a package or a result is missing. A vet of the
# ownership that ended with neither 0 nor 1 (findings) is no result.
#
# The columns: the files of the package; the modes of tests that passed, of
# those that ran ("none" for a package without tests); the thread sanitizer
# ("-" when the package uses no threads); vet; the declarations of ownership
# that are missing; the routes of errors and of outcomes with the native
# backend, as checked/ran only/not run/not reached; and the modes that did not
# pass, each with its state.
set -u
. "$(dirname "$0")/portable.sh"
[ $# -ge 1 ] && [ $# -le 2 ] && [ -f "$1/index.tsv" ] || { sed -n '5p' "$0" | sed 's/^# *//' >&2; exit 2; }
tests=$1
routes=${2:-$1}
[ -f "$routes/packages.tsv" ] || { echo "audit-table.sh: no run in $routes" >&2; exit 2; }

counts() { # json kind : checked/ran/notRun/unreached
	sed -n '/^ *"summary": *{/,$p;/"routes": *\[/q' "$1" | tr -d ' \n' | grep -oE "\"$2\":\{[^}]*\}" | head -1 | grep -oE '[0-9]+' | paste -sd/ -
}

bad=0
# What the reconciliation of the run did not find has no place in a table.
for d in "$tests" "$routes"; do
	[ -s "$d/missing.txt" ] && { sed 's/^/audit-table.sh: no result: /' "$d/missing.txt" >&2; bad=1; }
done
echo '| Package | Files | Tests | Threads | vet | Ownership | Errors | Outcomes | Not passed |'
echo '|---|---|---|---|---|---|---|---|---|'
# The fields are split at a byte that is no white space: read joins tabs, and
# an empty field would be lost.
while IFS=$'\x1f' read -r pkg tested _ _ files _; do
	name=${pkg//\//__}
	ran=0 passed=0 tsan=- vet='?' notpassed='' audited=yes
	while IFS=$'\t' read -r _ mode state code _; do
		case $mode in
		*-tsan) [ "$state" = pass ] && tsan=pass
			[ "$state" = fail ] && tsan=fail ;;
		vet) vet=$state ;;
		# 1 is a finding; any other failure is an audit that was not made, and no finding is
		# not what it says.
		vet-ownership) case $code in 0 | 1) ;; *) audited=no ;; esac ;;
		routes-*) ;;
		*) if [ "$state" != untested ]; then
			ran=$((ran + 1))
			[ "$state" = pass ] && passed=$((passed + 1))
		fi ;;
		esac
		case $mode:$state in
		vet-ownership:* | routes-*:* | *:pass | *:untested | *:skipped | *:unsupported) ;;
		*) notpassed="$notpassed$mode $state, " ;;
		esac
	done < <(awk -F'\t' -v p="$pkg" '$1 == p' "$tests/index.tsv")
	for st in "$routes"/routes-*/"$name.status"; do
		[ -f "$st" ] || { echo "audit-table.sh: $pkg has no result of routes" >&2; bad=1; continue; }
		state=$(cut -f3 "$st")
		case $state in pass | untested) ;; *) notpassed="$notpassed$(cut -f2 "$st") $state, " ;; esac
	done
	if [ $audited = yes ] && [ -f "$tests/vet-ownership/$name.log" ]; then
		gaps=$(grep -cE 'vet\((missingownership|ownership)\)' "$tests/vet-ownership/$name.log")
	else
		echo "audit-table.sh: $pkg has no result of the ownership" >&2
		gaps='?' bad=1
	fi
	json=$routes/routes-native/$name.json
	if [ "$tested" != yes ]; then
		modes=none errors=- outcomes=-
	else
		modes=$passed/$ran
		errors='?' outcomes='?'
		[ -s "$json" ] && errors=$(counts "$json" errors) && outcomes=$(counts "$json" outcomes)
	fi
	[ "$vet" = '?' ] && { echo "audit-table.sh: $pkg has no result of vet" >&2; bad=1; }
	notpassed=${notpassed%, }
	echo "| \`$pkg\` | $files | $modes | $tsan | $vet | $gaps | ${errors:-?} | ${outcomes:-?} | ${notpassed:--} |"
done < <(tr '\t' '\037' <"$tests/packages.tsv")
exit $bad
