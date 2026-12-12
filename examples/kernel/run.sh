#!/usr/bin/env bash
# Builds the kernel with the native backend and starts it in QEMU. What the
# kernel writes to its serial port comes to the standard output.
set -euo pipefail
cd "$(dirname "$0")"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
"${VAREMARA:-varemara}" build -target freestanding/amd64 -backend native \
    -entry start32 -base 0x100000 -o "$work/kernel.elf" .

# The kernel ends the emulator itself: it writes 0x10 to the device
# isa-debug-exit, and QEMU then ends with 2 * 0x10 + 1.
code=0
timeout -k 2 20 qemu-system-x86_64 -kernel "$work/kernel.elf" -serial stdio \
    -display none -no-reboot -m 64 \
    -device isa-debug-exit,iobase=0xf4,iosize=0x04 </dev/null || code=$?
[ "$code" = 33 ]
