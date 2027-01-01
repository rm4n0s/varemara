#!/bin/sh
set -eu
. scripts/portable.sh
need timeout
for backend in native c; do
    echo "$backend"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" testdata/run/73.3-workers
done
