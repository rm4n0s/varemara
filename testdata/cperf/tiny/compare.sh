#!/bin/sh
set -eu
"$VAREMARA" version
go version
clang --version
echo 'The development target is 90% cold, 25% warm, 50% on a private edit, tiny cold +100 ms.'
echo 'This host has 12 logical CPUs and 24 GiB RAM. Each compiler job is budgeted 512 MiB.'
python3 -B scripts/bench_c.py docs/c-builds-69.5.json
echo 'Check clean and incremental executions, private edits, shared layouts and warm plan invalidation.'
timeout -k 5 150 go test -count=1 -run '^Test(IncrementalC|CPlanWarm)$' ./internal/build
