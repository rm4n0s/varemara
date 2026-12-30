#!/usr/bin/env bash
# Build the two arm64 slices of a static library for Xcode (SPEC §23.3).
set -euo pipefail
top=$(cd "$(dirname "$0")/.." && pwd -P)
. "$top/scripts/portable.sh"
need xcodebuild timeout
if [ "$#" != 2 ] || ! [[ $2 =~ ^[a-zA-Z_][a-zA-Z0-9_]*$ ]]; then
    echo "usage: scripts/xcframework.sh <package-directory> <name>" >&2
    exit 2
fi
package=$(cd "$1" && pwd -P)
name=$2
output="$PWD/$name.xcframework"
if [ -e "$output" ] || [ -L "$output" ]; then
    echo "$output already exists" >&2
    exit 2
fi
work=$(mktemp -d "$PWD/.xcframework.XXXXXX")
at_exit 'rm -rf "$work"'
compiler=${VAREMARA:-}
if [ -z "$compiler" ]; then
    need go
    compiler="$work/varemara"
    (cd "$top" && timeout -k 5 180 go build -o "$compiler" ./cmd/varemara)
fi
args=()
for system in ios ios-simulator; do
    dir="$work/$system"
    mkdir -p "$dir/Headers"
    timeout -k 5 300 "$compiler" build -target "$system/arm64" -lib static -backend native -no-debug -o "$dir/lib$name.a" "$package"
    mv "$dir/$name.h" "$dir/Headers/"
    printf 'module %s { header "%s.h" export * }\n' "$name" "$name" > "$dir/Headers/module.modulemap"
    args+=(-library "$dir/lib$name.a" -headers "$dir/Headers")
done
cmp "$work/ios/Headers/$name.h" "$work/ios-simulator/Headers/$name.h"
timeout -k 5 180 xcodebuild -create-xcframework ${args[@]+"${args[@]}"} -output "$work/$name.xcframework"
mv "$work/$name.xcframework" "$output"
finish
