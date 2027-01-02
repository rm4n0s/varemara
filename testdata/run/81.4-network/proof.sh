#!/bin/sh
set -eu
dir=testdata/run/81.4-network
echo "Live host $(uname -s) $(uname -m)"
timeout -k 2 65 "$VAREMARA" run "$dir"
for test in TestPacket TestLocal TestLookup TestDial; do
    timeout -k 2 70 "$VAREMARA" test -run "$test" -v std/io/async
done
timeout -k 2 70 "$VAREMARA" test -run TestLocalHTTP -v std/net/http
echo 'Raw IP success and permission errors are scripted.'
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
for target in linux/arm64 linux/riscv64 windows/amd64; do
    timeout -k 2 50 "$VAREMARA" build -backend native -target "$target" -o "$out/check" "$dir"
    echo "$target cross-build only"
done
for target in darwin/arm64 android/arm64; do
    echo "$target profile only"
    timeout -k 2 40 "$VAREMARA" dev profile -target "$target" io/async net
done
echo 'Darwin amd64 uses C and requires a separate host or SDK. No live test here.'
