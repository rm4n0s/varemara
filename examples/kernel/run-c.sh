#!/usr/bin/env bash
# Builds the kernel through C and starts it in QEMU, as run.sh does with the
# native backend. The C compiler is the one in $CC, or gcc. The object file
# has the assembly files in it too; the linker, $LD or ld, gives everything its
# place. Both must be for ELF and x86-64, which gcc and ld on a Mac are not: there
# it takes a pair such as CC=x86_64-elf-gcc LD=x86_64-elf-ld.
set -euo pipefail
cd "$(dirname "$0")"

# A missing tool is no kernel that failed: it ends the script with 2.
if ! command -v timeout >/dev/null || ! command -v qemu-system-x86_64 >/dev/null; then
    echo "${0##*/}: needs timeout and qemu-system-x86_64" >&2
    exit 2
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
"${VAREMARA:-varemara}" build -target freestanding/amd64 -backend c \
    -cc "${CC:-gcc}" "$@" -o "$work/kernel.o" .
"${LD:-ld}" -T linker.ld -o "$work/kernel.elf" "$work/kernel.o"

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
