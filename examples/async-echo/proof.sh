#!/bin/sh
set -eu
. scripts/portable.sh
need timeout
uname -smr
echo "Loopback, 64 clients, 1000 idle polls, 96 batches of 64 simultaneous 64-byte echoes"
echo "Unoptimized, recording off, timing and allocation tracking in separate processes"
for backend in native c; do
    echo "$backend"
    program="${VAREMARA%/*}/echo-$backend"
    timeout -k 3 120 "$VAREMARA" build -backend "$backend" -o "$program" examples/async-echo
    timeout -k 3 30 "$program" "" selection
    timeout -k 3 30 "$program" "" time
    for driver in poll epoll io_uring; do
        echo "memory $driver"
        timeout -k 3 30 "$program" "$driver" memory
    done
    for order in "poll epoll io_uring" "epoll io_uring poll" "io_uring poll epoll"; do
        for driver in $order; do
            timeout -k 3 30 "$program" "$driver" time
        done
    done
done
echo "Default on capable Linux hosts is io_uring, with epoll fallback before submission."
