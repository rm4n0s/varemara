#!/usr/bin/env bash
# Keep each successful coverage/trace stage until the runner's input key changes.
set -eu
. "$(dirname "$0")/portable.sh"
need go
dir=$1
mkdir -p "$dir"
export VAREMARA_EVIDENCE=1
if [ ! -s "$dir/go-test.json" ]; then
    mkdir -p "$dir/tools"
    go build -cover -covermode=set -o "$dir/tools/varemara-coverage" ./cmd/varemara
    go build -cover -covermode=set -o "$dir/tools/varecheck" ./cmd/varecheck
    VAREMARA_TEST_COVER_TOOLS="$dir/tools" scripts/coverage.sh -json "$dir/go-test.tmp"
    mv "$dir/go-test.tmp" "$dir/go-test.json"
else
    echo "Reusing measured coverage for this release session"
fi
sources=(-from "$dir/go-test.json")
if command -v qemu-aarch64-static >/dev/null; then
    log=$dir/arm64.json
    if [ ! -s "$log" ]; then
        go test -count=1 -json -timeout 0 ./internal/e2e -run '^TestVaremaraTests$' -arm64-only > "$log.tmp"
        mv "$log.tmp" "$log"
    fi
    sources+=(-from "$log")
else
    echo "not done: no emulator for arm64"
fi
scripts/trace.sh -o "$dir/TRACE.md" "${sources[@]}"
