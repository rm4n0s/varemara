#!/usr/bin/env bash
# Builds the kernel with the native backend and starts it in QEMU. What the
# kernel writes to its serial port comes to the standard output.
set -euo pipefail
cd "$(dirname "$0")"

# A missing tool is no kernel that failed: it ends the script with 2.
if ! command -v timeout >/dev/null || ! command -v qemu-system-x86_64 >/dev/null; then
    echo "${0##*/}: needs timeout and qemu-system-x86_64" >&2
    exit 2
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
"${VAREMARA:-varemara}" build -target freestanding/amd64 -backend native \
    -entry start32 -base 0x100000 "$@" -o "$work/kernel.elf" .

# The kernel ends the emulator itself: it writes 0x10 to the device
# isa-debug-exit, and QEMU then ends with 2 * 0x10 + 1.
# $KERNEL_ELF, when set, gets a copy of the executable: "varemara cover -raw"
# reads the table of the counters of a kernel built with -cover from it.
if [ -n "${KERNEL_ELF:-}" ]; then
    cp "$work/kernel.elf" "$KERNEL_ELF"
fi

code=0
timeout -k 2 20 qemu-system-x86_64 -kernel "$work/kernel.elf" -serial stdio \
    -display none -no-reboot -m 64 \
    -device isa-debug-exit,iobase=0xf4,iosize=0x04 </dev/null || code=$?
[ "$code" = 33 ]
