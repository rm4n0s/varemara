#!/bin/bash
# The proof of step 55.3 (scripts/proof.sh 55.3-corpus testdata/vtest/55.3-corpus -script=proof.sh):
# for each of the six memory fixes of SPEC §27.2, the test that holds it, run
# on the compiler (or the library) with the source of that fix taken out of
# a copy of this tree, and on this tree; and the table for step 59.5.
# $VAREMARA is the compiler built from this tree. The copies are made in a
# temporary directory, which is removed at the end.
set -u
export LC_ALL=C
root=$(pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cap=${CAP:-}

# prefix <name> <commit> <path>...: a copy of this tree with the source part
# of <commit> reverted, and its compiler in $work/<name>/varemara.
prefix() {
	name=$1
	commit=$2
	shift 2
	mkdir -p "$work/$name"
	git ls-files -co --exclude-standard -z | xargs -0 cp --parents -t "$work/$name"
	git diff "$commit^" "$commit" -- "$@" | (cd "$work/$name" && patch -R -p1 -s)
	(cd "$work/$name" && go build -o varemara ./cmd/varemara)
}

# show <title> <command...>: the command, its first lines (addresses and
# times are written as ADDR and TIME) and its exit code.
show() {
	title=$1
	shift
	echo "--- $title"
	echo "\$ $*" | sed -e "s|$work|WORK|g" -e "s|$VAREMARA|varemara|g"
	out=$("$@" 2>&1)
	status=$?
	printf '%s\n' "$out" | head -${LINES_SHOWN:-8} | sed -e 's/0x[0-9a-f]\{6,\}/ADDR/g' -e 's/([0-9.]*s)/(TIME)/g' -e 's/==[0-9][0-9]*==/==PID==/g' -e 's/varemara-run-[0-9]*/varemara-run-N/g' -e "s|$work|WORK|g"
	echo "exit code $status"
	echo
}

# showgrep <pattern> <title> <command...>: show, but only the lines that match.
showgrep() {
	pattern=$1
	title=$2
	shift 2
	echo "--- $title"
	echo "\$ $*" | sed -e "s|$work|WORK|g" -e "s|$VAREMARA|varemara|g"
	out=$("$@" 2>&1)
	status=$?
	printf '%s\n' "$out" | grep -E "$pattern" | head -${LINES_SHOWN:-6} | sed -e 's/0x[0-9a-f]\{6,\}/ADDR/g' -e 's/==[0-9][0-9]*==/==PID==/g' -e "s|$work|WORK|g"
	echo "exit code $status"
	echo
}

# same <golden> <title> <command...>: the output of the command against a golden file.
same() {
	golden=$1
	title=$2
	shift 2
	echo "--- $title"
	echo "\$ $*" | sed -e "s|$work|WORK|g" -e "s|$VAREMARA|varemara|g"
	out=$("$@" 2>&1)
	status=$?
	if [ "$out" = "$(cat "$golden")" ]; then echo "the output is $golden, byte for byte"; else echo "the output differs from $golden:"; printf '%s\n' "$out" | head -8; fi
	echo "exit code $status"
	echo
}

echo "The six fixes of SPEC 27.2 (the commits are in the history of this repository)."
echo "Each section runs a test on a copy of this tree with the source of the fix taken out"
echo "(\"before\") and on this tree (\"after\"). A run that ends in a crash has no report: the"
echo "program is gone before the runner can say anything (exit code 139 is a segmentation fault)."
echo

# 1. 46061393 M23 review: a converted error has one holder.
echo "=========== 1. 46061393 M23 review: give a converted error one holder (lowering, internal/lower; checker, internal/types)"
prefix lent-all 46061393 internal/lower internal/types
prefix lent-lower 46061393 internal/lower
cd "$work/lent-all"
show "before, checker and lowering: the program of M23 is refused" ./varemara run testdata/run/23.1-lent
cd "$work/lent-lower"
show "before, lowering only: the error is freed twice (the count of double frees grows)" ./varemara run testdata/run/23.1-lent
show "before, lowering only, in the corpus on the guarded tracker (the program ends)" ./varemara test -v -mem-history 16 -run TestConvertedErrors testdata/vtest/55.3-corpus
showgrep "ERROR|#[0-3] " "before, lowering only, through C with the address sanitizer" ./varemara test -backend c -sanitize -mem-history 16 -run TestConvertedErrors testdata/vtest/55.3-corpus
cd "$root"
same testdata/run/23.1-lent/want.txt "after: the same program" "$VAREMARA" run testdata/run/23.1-lent
show "after: the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestConvertedErrors testdata/vtest/55.3-corpus

# 2. f112fc5e M53 review: package variables move an error from a place.
echo "=========== 2. f112fc5e M53 review: move an error that a variable of a package takes from a place (lowering, internal/lower)"
prefix pkginit f112fc5e internal/lower
cd "$work/pkginit"
show "before: the places keep the error (false where true is wanted)" ./varemara run testdata/run/53.1-package-move
showgrep "ERROR|#[0-3] " "before, through C with the address sanitizer" ./varemara run -backend c -sanitize testdata/run/53.1-package-move
show "before, the corpus test" ./varemara test -v -mem-history 16 -run TestPackageInit testdata/vtest/55.3-corpus
cd "$root"
same testdata/run/53.1-package-move/want.txt "after: the same program" "$VAREMARA" run testdata/run/53.1-package-move
show "after: the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestPackageInit testdata/vtest/55.3-corpus

# 3. ab709ee4 M38 review: json.Free of an embedded struct frees what JSON reaches.
echo "=========== 3. ab709ee4 M38 review: free only what the JSON fields of an embedded struct reach (library, std/encoding/json)"
prefix hidden ab709ee4 std/encoding/json/free.vare
cd "$work/hidden"
show "before: the program (double frees 2 where 0 is wanted)" ./varemara run testdata/run/38.3-free-hidden
showgrep "free\\(\\)|invalid pointer|double" "before, through C with gcc: the C library aborts" ./varemara run -backend c -cc gcc testdata/run/38.3-free-hidden
show "before, the test of the package" ./varemara test -run TestFreeHiddenFields std/encoding/json
show "before, the corpus test: the report of the history with the position of each bad free" ./varemara test -v -mem-history 16 -run TestHiddenFields testdata/vtest/55.3-corpus
cd "$root"
same testdata/run/38.3-free-hidden/want.txt "after: the program" "$VAREMARA" run testdata/run/38.3-free-hidden
show "after: the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestHiddenFields testdata/vtest/55.3-corpus

# 4. 2328fe64 M40 review: reflect.Free gives back the block of a result, never the callee's map.
echo "=========== 4. 2328fe64 M40 review: give back the block of a result and never the map in it (library, std/reflect)"
prefix results 2328fe64 std/reflect/call.vare std/reflect/value.vare
cd "$work/results"
show "before: the program" ./varemara run testdata/run/40.R-call-free-results
show "before, the test of the package" ./varemara test -v -run TestCallResultIsAMap std/reflect
showgrep "ERROR|#[0-1] " "before, the test through C with the address sanitizer" ./varemara test -backend c -sanitize -run TestCallResultIsAMap std/reflect
show "before, the corpus test (the program is gone before the report)" ./varemara test -v -mem-history 16 -run TestReflectMapResult testdata/vtest/55.3-corpus
cd "$root"
same testdata/run/40.R-call-free-results/want.txt "after: the program" "$VAREMARA" run testdata/run/40.R-call-free-results
show "after: the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestReflectMapResult testdata/vtest/55.3-corpus

# 5. bc2c67f1 M40 review: MapKeys gives copies of the keys.
echo "=========== 5. bc2c67f1 M40 review: give copies of the keys in MapKeys (library, std/reflect)"
prefix keys bc2c67f1 std/reflect/map.vare
cd "$work/keys"
show "before, the test of the package" ./varemara test -run TestMapKeysAreCopies std/reflect
showgrep "ERROR|#[0-1] " "before, the test of the package through C with the address sanitizer" ./varemara test -backend c -sanitize -run TestMapKeysAreCopies std/reflect
show "before, the corpus test" ./varemara test -v -mem-history 16 -run TestMapKeysSurviveGrowth testdata/vtest/55.3-corpus
cd "$root"
show "after: the test of the package" "$VAREMARA" test -v -run TestMapKeysAreCopies std/reflect
show "after: the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestMapKeysSurviveGrowth testdata/vtest/55.3-corpus

# 6. 0ca8e218 M38 review: the counter of a tracker without routes.
echo "=========== 6. 0ca8e218 M38 review: check the double frees of the embedded JSON program (the test, not the code)"
echo "The program printed len(BadFrees()) of a tracker made without routes, which has no entry"
echo "whatever happens: \"bad frees: 0\" could not fail. The same double free on both kinds of tracker:"
mkdir -p "$work/counter"
cat > "$work/counter/main.vare" <<'EOF'
package main

import "mem"

func main() {
	count := mem.NewTracking(mem.Heap(), false)
	routed := mem.NewTracking(mem.Heap(), true)
	for _, tr := range [...]*mem.Tracking{count, routed} {
		p := tr.Alloc(8, 8)
		tr.Free(p)
		tr.Free(p)
	}
	println("without routes: double frees", count.DoubleFrees(), "listed", len(count.BadFrees()))
	println("with routes:    double frees", routed.DoubleFrees(), "listed", len(routed.BadFrees()))
	count.Destroy()
	routed.Destroy()
}
EOF
printf 'module example.com/counter\n' > "$work/counter/vare.mod"
show "the same double free on a tracker without routes and on one with them (the old line of 38.3-embedded-json looked at the number listed, which is 0 for the first)" "$VAREMARA" run "$work/counter"
show "the corpus test" "$VAREMARA" test -v -mem-history 16 -run TestCounterWithoutRoutes testdata/vtest/55.3-corpus

# The closure of thread.Start (QUESTIONS 522).
echo "=========== thread.Start and &x (QUESTIONS 522): a rule of SPEC 12.3, not a bug"
mkdir -p "$work/clos"
cp "$root/testdata/run/55.3-thread-copy/main.vare" "$work/clos/main.vare"
printf 'module example.com/clos\n' > "$work/clos/vare.mod"
cat "$work/clos/main.vare"
echo
show "native" "$VAREMARA" run "$work/clos"
show "through C" "$VAREMARA" run -backend c "$work/clos"

# The table for step 59.5.
cat <<'EOF'
=========== The table for step 59.5 (SPEC 27.6): which regression each check should catch
Layer is the one that had the mistake. "Tracker" is the tracking allocator of a test (its counts and, with
-mem-history N, its report); "sanitizer" is the address sanitizer through C; "vet" is a column for 59.5 to fill.
Observed above: what a run without the fix gives.

| fix | milestone | layer | the mistake | tests that hold it | seen without the fix by | in the history report | vet (59.5) |
|---|---|---|---|---|---|---|---|
| 46061393 | M23 review | checker + lowering | `error(err)` and `any(err)` taken for a call that makes an error: the holder is not left nil and the error is freed twice; `var err error = v.(error)` was not lent | testdata/run/23.1-lent, testdata/errors/23.1-lent.vare, corpus TestConvertedErrors | the checker (a diagnostic on a right program); the counter DoubleFrees() and the output (`freed twice: 1`); in the corpus the exit code 139 and the address sanitizer (see the section) | none: the program ends before it can write one | to fill in |
| f112fc5e | M53 review | lowering | variables of a package took an error from a map element, a field or an element and left it in its place: two holders, a use after free | testdata/run/53.1-package-move, corpus TestPackageInit | the output (the places are not nil); the address sanitizer (see the section) | none: the corpus test stops at the check of the places | to fill in |
| ab709ee4 | M38 review | library | json.Free freed the fields that embedding hides: a constant, memory of another allocator | std/encoding/json TestFreeHiddenFields, testdata/run/38.3-free-hidden, corpus TestHiddenFields | the counter (double frees 2); the test of the package (frees of what is no block); the C library under gcc (see the section) | bad free at std/encoding/json/free.vare:62:3, twice, with the route from the test | to fill in |
| 2328fe64 | M40 review | library | reflect.Free freed the map that a result holds and left the block of the result; a failing call left a block | std/reflect TestCallResultIsAMap, testdata/run/40.R-call-free-results, corpus TestReflectMapResult | the counter (a block left after the failing call); a panic (a nil interface, exit code 2); the address sanitizer (see the section) | none: the panic ends the test | to fill in |
| bc2c67f1 | M40 review | library | MapKeys gave views of the entries of the map, and a growth of the map gave their block back | std/reflect TestMapKeysAreCopies, corpus TestMapKeysSurviveGrowth | the sum of the keys, with an allocator that wipes what it frees; the address sanitizer (see the section) | none: a read through a freed pointer calls no allocator (SPEC 27.2) | to fill in |
| 0ca8e218 | M38 review | test | the check of the double frees of a program looked at the list of a tracker without routes, which is always empty | testdata/run/38.3-embedded-json, corpus TestCounterWithoutRoutes | the counter DoubleFrees() and not the list | a tracker without routes has no report; with routes and a history: the positions of the two frees | to fill in |
EOF
