#!/usr/bin/env bash
# Builds the controller through C and starts it in QEMU, as run.sh does with the native
# backend. The C compiler is the one in $CC, or gcc. The object file has the assembly
# files in it too; ld gives everything its place.
set -euo pipefail
readings=$(realpath "${READINGS:-$(dirname "$0")/readings.txt}")
valve=${VALVE:-/dev/null}
case $valve in /*) ;; *) valve=$PWD/$valve ;; esac
if ! command -v timeout >/dev/null || ! command -v qemu-system-x86_64 >/dev/null; then
    echo "$(basename "$0"): needs timeout and qemu-system-x86_64" >&2
    exit 2
fi
cd "$(dirname "$0")"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
"${VAREMARA:-varemara}" build -target freestanding/amd64 -backend c \
    -cc "${CC:-gcc}" -checked -stack-limit 9216 "$@" -o "$work/safety.o" .
ld -T linker.ld -o "$work/safety.elf" "$work/safety.o"

code=0
timeout -k 2 20 qemu-system-x86_64 -kernel "$work/safety.elf" -serial stdio \
    -parallel "file:$valve" \
    -display none -no-reboot -m 64 \
    -device isa-debug-exit,iobase=0xf4,iosize=0x04 <"$readings" || code=$?
[ "$code" = 33 ]
