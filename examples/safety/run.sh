#!/usr/bin/env bash
# Builds the controller with the native backend, in the checked mode and with the limit of
# its stack, and starts it in QEMU. The lines of readings.txt, or of the file in $READINGS,
# are what the sensor sends; what the controller writes to the serial line comes to the
# standard output, and the file in $VALVE, if there is one, gets a byte each time that the
# valve is set: 1 for open and 0 for closed. Arguments are more flags for the build, such as
# "-flow /tmp/flow.json".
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
"${VAREMARA:-varemara}" build -target freestanding/amd64 -backend native \
    -entry start32 -base 0x100000 -checked -stack-limit 6144 "$@" -o "$work/safety.elf" .

# The controller ends the emulator itself: it writes 0x10 to the device isa-debug-exit,
# and QEMU then ends with 2 * 0x10 + 1. After a panic it writes 1, which gives 3.
code=0
timeout -k 2 20 qemu-system-x86_64 -kernel "$work/safety.elf" -serial stdio \
    -parallel "file:$valve" \
    -display none -no-reboot -m 64 \
    -device isa-debug-exit,iobase=0xf4,iosize=0x04 <"$readings" || code=$?
[ "$code" = 33 ]
