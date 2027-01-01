#!/bin/sh
set -eu
. scripts/portable.sh
need timeout
for backend in native c; do
    echo "$backend"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" testdata/run/72.5-routes
    echo "$backend -no-fate"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" -no-fate testdata/run/72.5-routes
done
