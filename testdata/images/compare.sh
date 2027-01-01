#!/bin/sh
# Run in the repository root with VAREMARA set to the compiler under test.
set -eu
. scripts/portable.sh
need timeout go cmp git bzip2
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
source_dir=$PWD/testdata/images
pin=$(git -C reference/x-image rev-parse HEAD)
test "$pin" = c437a9130dcb43e6df402a034160826e29fd29b8
go_pin=$(git -C reference/go rev-parse HEAD)
test "$go_pin" = 2aae1000ea1d4b28923b96db28acf4e3b99d6aff
test "$(go env GOVERSION)" = go1.27.3
echo "Go 1.27.3 $go_pin"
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
set --
for file in reference/x-image/testdata/*.tiff; do
    case "$file" in
        */invalid-palette-ref.tiff) continue ;;
    esac
    set -- "$@" "$file"
done
compare_format tiff "$@"
for tile in reference/x-image/tiff/testdata/*.tiff.bz2; do
    bzip2 -dc "$tile" >"$work/${tile##*/}.raw"
done
compare_format tiff-padded "$work"/*.raw
set -- reference/x-image/testdata/invalid-palette-ref.tiff reference/x-image/tiff/testdata/*.tiff
for decoder in reference native c; do
    timeout -k 3 60 "$work/$decoder" -reject "$@"
    echo "tiff $decoder $# malformed files rejected"
done
compare_format gif reference/go/src/image/testdata/*.gif
compare_format jpeg reference/go/src/image/testdata/*.jpeg
compare_format png reference/go/src/image/testdata/*.png
echo "Omissions: decoding only, first TIFF directory, no JPEG-compressed TIFF or animated WebP playback."
echo "SIMD decisions from docs/SIMD.md, measured on Ryzen 9 6900HX at 64 and 1024 bytes with GCC, Clang and native:"
echo "BMP indexed expansion at least 1.75x. Keep 24/32-bit rows scalar."
echo "WebP alpha extraction at least 1.99x. Keep vertical filtering and green restoration scalar."
echo "TIFF grayscale and 16-bit samples at least 2.90x. Keep CCITT packing scalar."
finish
