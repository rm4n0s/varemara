#!/bin/sh
set -eu
"$VAREMARA" version
go version
clang --version
cmake --version | head -1
echo 'Apple silicon, 24 GiB RAM. Each job is budgeted 512 MiB or 1024 MiB with LTO.'
echo 'Each measured build and each prebuilt runtime sample was checked against its expected output and exit status.'
python3 -B scripts/bench_c.py docs/c-release-70.4.json
echo 'Check aggregate copies, indirect calls and function addresses on the host.'
timeout -k 5 120 go test -count=1 -run '^Test(ReleaseCalls|ReleaseResults)$' ./internal/build
echo 'Repeat all seven programs from moved CMake exports using Clang. Check exit, stdout and stderr.'
timeout -k 10 450 python3 -B scripts/check_c_exports.py "$VAREMARA"
