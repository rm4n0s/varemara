#!/bin/sh
set -eu
. scripts/portable.sh
need timeout python3 go gcc
uname -smr
go version
gcc --version | head -1
python3 --version
echo "Plain HTTP/1.1 on loopback, 4 warmed clients x 96 health requests, 64 connections allowed."
echo "Idle adds 32 keep-alives. Slow holds two 4 MiB replies. Block holds two handlers."
echo "Async uses 2 loops and 8 handlers. Unoptimized, median of three timing runs."
echo "Separate tracking run counts server allocator and recording tree calls and peak live bytes."
for backend in native c; do
    echo "$backend"
    program="${VAREMARA%/*}/http-$backend"
    timeout -k 3 120 "$VAREMARA" build -backend "$backend" -cc gcc -o "$program" examples/http
    for dir in examples/http testdata/run/73.3-workers testdata/run/73.5-drain; do
        if [ "$dir" = examples/http ]; then
            timeout -k 3 30 "$program" > "$program.out"
        else
            timeout -k 3 120 "$VAREMARA" run -backend "$backend" -cc gcc "$dir" > "$program.out"
        fi
        cat "$program.out"
        diff -u "$dir/want.txt" "$program.out"
    done
    timeout -k 3 180 python3 -B examples/http/bench.py "$program"
done
echo "Outstanding for this comparison: Apple, Android, Windows hardware and other Linux architectures."
echo "WASI has no TCP sockets. Full qualification is deferred to 0.25.0."
