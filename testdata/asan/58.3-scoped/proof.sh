#!/bin/bash
# The proof of step 58.3 (scripts/proof.sh 58.3-scoped testdata/asan/58.3-scoped -script=proof.sh):
# each case of the program as a child under the address sanitizer with gcc
# and clang: the clean ones and the misuses with what they print, the stale ones
# with the operation that released the memory (printed by the case) and the
# first lines of the report (addresses and numbers of processes as ADDR and
# PID); and the clean cases and the misuses built natively, which print the
# same. $VAREMARA is the compiler built from this tree.
set -u
export LC_ALL=C
dir=$(dirname "$0")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

clean() {
	sed -E -e 's/0x[0-9a-f]+/ADDR/g' -e 's/==[0-9]+==/==PID==/g' -e 's/BuildId: [0-9a-f]+/BuildId: ID/g' \
		-e "s|$work|WORK|g" -e "s|$(pwd)/||g"
}

cleanCases="pool-links pool-resize pool-freeall fixed-blocks fallback early-return heap-after unchecked begin-late-pool begin-late-fixed begin-twice"
staleCases="stale-pool stale-pool-fresh stale-pool-link stale-pool-all stale-fixed stale-fixed-fresh stale-tail stale-view stale-fallback"

for cc in gcc clang; do
	echo "== $cc -sanitize"
	"$VAREMARA" build -backend c -cc "$cc" -sanitize -o "$work/$cc" "$dir" || exit 1
	for c in $cleanCases $staleCases; do
		echo "\$ program $c"
		status=0
		timeout -k 5 60 "$work/$cc" "$c" > "$work/out" 2>&1 || status=$?
		grep -E -v '^\s*#([2-9]|[1-9][0-9]) |^=+$' "$work/out" | head -7 | clean
		echo "exit code $status"
	done
	echo
done

echo "== -backend native"
"$VAREMARA" build -backend native -o "$work/native" "$dir" || exit 1
for c in $cleanCases; do
	echo "\$ program $c"
	status=0
	timeout -k 5 60 "$work/native" "$c" 2>&1 || status=$?
	echo "exit code $status"
done
