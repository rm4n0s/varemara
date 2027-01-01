#!/bin/sh
set -eu
. scripts/portable.sh
need timeout
for backend in native c; do
    echo "$backend"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" testdata/run/74.6-events
    echo "$backend -no-fate"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" -no-fate testdata/run/74.6-events
done
