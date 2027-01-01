#!/bin/sh
# Build the sample library separately and pass its absolute path.
set -eu
. scripts/portable.sh
need cc timeout
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
work=$(cd "$work" && pwd)
if [ -z "${VAREMARA:-}" ]; then
    need go
    VAREMARA="$work/varemara"
    timeout -k 3 90 go build -o "$VAREMARA" ./cmd/varemara
fi
case $(uname -s) in
Darwin) flags=-dynamiclib ;;
*) flags=-shared ;;
esac
timeout -k 3 30 cc -std=c11 -Wall -Wextra -Werror -fPIC "$flags" -o "$work/probe.so" testdata/dynlib/library.c
timeout -k 3 90 "$VAREMARA" run examples/dynlib -- "$work/probe.so"
finish
