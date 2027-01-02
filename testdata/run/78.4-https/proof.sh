#!/bin/sh
set -eu
dir=testdata/run/78.4-https
for backend in native c; do
    echo "$backend"
    program="${VAREMARA%/*}/https-$backend"
    timeout -k 3 120 "$VAREMARA" build -backend "$backend" -cc gcc -o "$program" "$dir"
    timeout -k 3 30 "$program" > "$program.out"
    diff -u "$dir/want.txt" "$program.out"
    timeout -k 3 30 "$program" measure
done
