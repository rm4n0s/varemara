#!/bin/bash
# The proof of step 58.5 (scripts/proof.sh 58.5-reports testdata/asan/58.5-reports -script=proof.sh):
# (1) the machine code of the function of the arena that gives out a block
# (runtime_arenaChunk_take), natively and through gcc without the sanitizer:
# the hook is behind a test that is false there, so it is jumped over; (2) the
# whole reports of the address sanitizer, as they are, for one stale access of
# each step of M58 with gcc and with clang, and for the step of the routes with
# and without -mem-history. $VAREMARA is the compiler built from this tree.
set -u
export LC_ALL=C
dir=$(dirname "$0")
asan=$(dirname "$dir")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

take() {
	objdump -d --no-show-raw-insn "$1" | awk '/<runtime_arenaChunk_take>:/{on=1} on{print} on && /^$/{exit}' |
		sed -E 's/^ *[0-9a-f]+:\t//' | grep -E 'call|^j|test|cmp|asanOn|ret' | sed -E 's/[0-9a-f]{6,} </</'
}

echo "== the code of runtime_arenaChunk_take, natively (asanOn is the constant false)"
"$VAREMARA" build -backend native -o "$work/native" "$dir" || exit 1
"$work/native"
take "$work/native"
echo
echo "== the same through gcc, without the sanitizer (asanOn is a variable, false)"
"$VAREMARA" build -backend c -cc gcc -o "$work/plain" "$dir" || exit 1
"$work/plain"
take "$work/plain"

echo
echo "== the kernel (examples/kernel), freestanding: no symbol of the sanitizer or of its hooks"
kernel=$(dirname "$(dirname "$asan")")/examples/kernel
"$VAREMARA" build -target freestanding/amd64 -backend native -entry start32 -base 0x100000 -o "$work/kernel.elf" "$kernel" || exit 1
echo "native kernel.elf: $(nm "$work/kernel.elf" | grep -c -E '__asan|vr_asan') symbols"
"$VAREMARA" build -target freestanding/amd64 -backend c -cc gcc -o "$work/kernel.o" "$kernel" || exit 1
echo "gcc kernel.o: $(nm "$work/kernel.o" | grep -c -E '__asan|vr_asan') symbols"

report() {
	echo
	echo "\$ $*"
	status=0
	"$@" > "$work/out" 2>&1 || status=$?
	cat "$work/out"
	echo "exit code $status"
}

for cc in gcc clang; do
	for step in 58.1-poison:stale-read 58.2-arena:stale-temp 58.3-scoped:stale-pool; do
		prog=${step%%:*}
		case=${step#*:}
		"$VAREMARA" build -backend c -cc "$cc" -sanitize -o "$work/$prog-$cc" "$asan/$prog" || exit 1
		report "$work/$prog-$cc" "$case"
	done
	report "$VAREMARA" test -backend c -cc "$cc" -sanitize -mem-history 4 -run TestStaleRead "$asan/58.4-routes"
done
report "$VAREMARA" test -backend c -cc gcc -sanitize -run TestStaleRead "$asan/58.4-routes"
