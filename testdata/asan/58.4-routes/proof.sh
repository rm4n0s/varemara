#!/bin/bash
# The proof of step 58.4 (scripts/proof.sh 58.4-routes testdata/asan/58.4-routes -script=proof.sh):
# each test of the package run alone with "varemara test -sanitize
# -mem-history 4", with gcc and with clang: the heading and the first frame of
# the report of the address sanitizer (addresses and numbers of processes as
# ADDR and PID), and the lines that follow it; then one test without
# -mem-history, whose report has nothing more. $VAREMARA is the compiler built
# from this tree.
set -u
export LC_ALL=C
dir=$(dirname "$0")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

clean() {
	sed -E -e 's/0x[0-9a-f]+/ADDR/g' -e 's/==[0-9]+==/==PID==/g' -e "s|$(pwd)/||g"
}

for cc in gcc clang; do
	for t in TestClean TestStaleRead TestViewWrite TestThreads TestEvicted TestFreeAll TestReuse TestGrowth TestUntracked; do
		echo "\$ varemara test -backend c -cc $cc -sanitize -mem-history 4 -run $t $dir"
		status=0
		timeout -k 5 600 "$VAREMARA" test -backend c -cc "$cc" -sanitize -mem-history 4 -run "$t" "$dir" > "$work/out" 2>&1 || status=$?
		grep -E '^(ok|FAIL|PASS)|ERROR: AddressSanitizer|^(READ|WRITE) of size|^    #0 |^use after|^    (allocated|released|accessed) ' "$work/out" | grep -v -E 'in (calloc|free|malloc)' | head -8 | clean
		echo "exit code $status"
	done
	echo
done

echo "\$ varemara test -backend c -cc gcc -sanitize -run TestStaleRead $dir"
status=0
timeout -k 5 600 "$VAREMARA" test -backend c -cc gcc -sanitize -run TestStaleRead "$dir" > "$work/out" 2>&1 || status=$?
grep -E 'ERROR: AddressSanitizer|^use after|^    (allocated|released|accessed) ' "$work/out" | clean
echo "lines after the report: $(grep -c -E '^use after|^    (allocated|released|accessed) ' "$work/out")"
echo "exit code $status"
