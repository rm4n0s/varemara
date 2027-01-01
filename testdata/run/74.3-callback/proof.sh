#!/bin/sh
set -eu
. scripts/portable.sh
need cc timeout
work=${VAREMARA%/*}
uname -sm
case $(uname -s) in
Darwin) flags=-dynamiclib ;;
*) flags=-shared ;;
esac
cat testdata/dynlib/library.c
cat examples/dynlib/calls.c
cat examples/dynlib/main.vare
cat testdata/run/74.3-callback/host.c
timeout -k 3 35 cc -std=c11 -Wall -Wextra -Werror -fPIC "$flags" -o "$work/probe.so" testdata/dynlib/library.c
for backend in native c; do
    for dir in examples/dynlib testdata/run/74.3-callback; do
        for flag in "" "-no-fate"; do
            echo "$backend $dir${flag:+ $flag}"
            timeout -k 3 90 "$VAREMARA" run -backend "$backend" $flag "$dir" -- "$work/probe.so" > "$work/result"
            cat "$work/result"
            diff -u "$dir/want.txt" "$work/result"
        done
    done
done
