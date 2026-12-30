#!/bin/bash
# The proof of step 58.1 (scripts/proof.sh 58.1-poison testdata/asan/58.1-poison -script=proof.sh):
# the C of the hooks that the C backend writes, each case of the program run
# as a child under the address sanitizer with gcc and clang (the reports are
# cut to their first lines, the addresses and the numbers of processes written
# as ADDR and PID), and the same program built without the sanitizer, where
# the cases that read poisoned memory read it and the executable has no symbol
# of the sanitizer. $VAREMARA is the compiler built from this tree.
set -u
export LC_ALL=C
dir=$(dirname "$0")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

clean() {
	sed -E -e 's/0x[0-9a-f]+/ADDR/g' -e 's/==[0-9]+==/==PID==/g' -e 's/BuildId: [0-9a-f]+/BuildId: ID/g' \
		-e "s|$work|WORK|g" -e "s|$(pwd)/||g"
}

echo "== the C of the hooks (varemara build -backend c -keep)"
"$VAREMARA" build -backend c -keep "$work/kept" -o "$work/plain" "$dir" || exit 1
awk '/The address sanitizer.s view of a range/ { on = 1 } on { print } on && /^int32_t vr_asan_active\(void\) \{/ { n = 1 } n && /^}/ { exit }' "$work/kept/support/entry.c"

for cc in gcc clang; do
	echo
	echo "== $cc -sanitize"
	"$VAREMARA" build -backend c -cc "$cc" -sanitize -o "$work/$cc" "$dir" || exit 1
	for c in restored neighbours zero stale-read stale-write inside; do
		echo "\$ program $c"
		status=0
		timeout -k 5 60 "$work/$cc" "$c" > "$work/out" 2>&1 || status=$?
		grep -E -v '^\s*#([4-9]|[1-9][0-9]) ' "$work/out" | head -12 | clean
		echo "exit code $status"
	done
done

for way in "-backend c -cc gcc" "-backend c -cc clang -sanitize-threads" "-backend native"; do
	echo
	echo "== $way"
	# shellcheck disable=SC2086
	"$VAREMARA" build $way -o "$work/off" "$dir" || exit 1
	for c in stale-read inside; do
		echo "\$ program $c"
		status=0
		timeout -k 5 60 "$work/off" "$c" 2>&1 || status=$?
		echo "exit code $status"
	done
	echo "symbols of the sanitizer: $( (nm "$work/off" 2>/dev/null; nm -D "$work/off" 2>/dev/null) | grep -c __asan)"
done
