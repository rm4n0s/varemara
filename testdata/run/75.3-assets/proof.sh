#!/bin/sh
set -eu
. scripts/portable.sh
need go timeout cmake cmp
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
dir=testdata/run/75.3-assets
cp -R "$dir" "$work/src"
echo 'module example.org/assets' > "$work/src/vare.mod"
timeout -k 2 120 go test -count=1 -v ./internal/build -run '^TestAsset(CacheC?|Snapshot|Roots)$'
go build -o "$work/varecheck" ./cmd/varecheck
for backend in native c; do
    timeout -k 2 60 "$VAREMARA" build -checked -validator "$work/varecheck" -backend "$backend" -o "$work/$backend" "$work/src"
done
timeout -k 2 60 "$VAREMARA" transpile -o "$work/project" "$work/src"
rm -rf "$work/src"
echo "Deleted input tree"
timeout -k 2 60 cmake -S "$work/project" -B "$work/out" >/dev/null
timeout -k 2 90 cmake --build "$work/out" --parallel 4 >/dev/null
for program in native c out/program; do
    timeout -k 2 10 "$work/$program" > "$work/result"
    cmp "$dir/want.txt" "$work/result"
    echo "$program matched all bytes"
    cat "$work/result"
done
finish
