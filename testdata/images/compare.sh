#!/bin/sh
# Run in the repository root with VAREMARA set to the compiler under test.
set -eu
. scripts/portable.sh
need timeout go cmp git
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
source_dir=$PWD/testdata/images
pin=$(git -C reference/x-image rev-parse HEAD)
test "$pin" = c437a9130dcb43e6df402a034160826e29fd29b8
echo "golang.org/x/image v0.47.0 $pin"
(cd reference/x-image && timeout -k 3 120 go build -o "$work/reference" "$source_dir/reference.go")
for backend in native c; do
    timeout -k 3 180 "$VAREMARA" build -backend "$backend" -o "$work/$backend" testdata/images
done

compare_format() {
    kind=$1
    shift
    timeout -k 3 120 "$work/reference" "$@" >"$work/go"
    for backend in native c; do
        timeout -k 3 180 "$work/$backend" "$@" >"$work/output"
        cmp "$work/go" "$work/output"
        echo "$kind $backend $# files, matching configs, models, bounds, palettes and all RGBA64 pixels, no live blocks"
    done
}

compare_format bmp reference/x-image/testdata/*.bmp
compare_format webp reference/x-image/testdata/*.webp
finish
