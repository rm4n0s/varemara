#!/bin/sh
set -eu
. scripts/portable.sh
need timeout node go diff
cc=${CC:-cc}
need "$cc"
out=$(mktemp -d)
at_exit 'rm -rf "$out"'
src=examples/counter
uname -sm
go version
node --version
"$cc" --version | head -1
case $(uname -s) in
    Darwin) ext=dylib ;;
    *) ext=so ;;
esac
for backend in native c; do
    echo "$backend"
    timeout -k 3 120 "$VAREMARA" run -backend "$backend" -cc "$cc" "$src" > "$out/actual"
    diff -u "$src/want.txt" "$out/actual"
    cat "$out/actual"
    timeout -k 3 120 "$VAREMARA" build -backend "$backend" -cc "$cc" -lib shared -o "$out/libapplib.$ext" examples/applib
    timeout -k 3 120 "$VAREMARA" build -backend "$backend" -cc "$cc" -lib static -o "$out/libcounter.a" "$src/host"
    timeout -k 3 30 "$cc" -std=c11 -Wall -Wextra -Werror -I"$out" "$src/driver/main.c" "$out/libcounter.a" -lm -pthread -ldl -o "$out/driver"
    timeout -k 3 20 "$out/driver" "$out/libapplib.$ext"
done
timeout -k 3 120 "$VAREMARA" build -target js/wasm32 -lib shared -o "$out/lib.wasm" "$src/host"
cp "$src/driver/check.mjs" "$out/"
mv "$out/varemara.js" "$out/varemara.mjs"
timeout -k 3 30 node "$out/check.mjs"
echo "The page host ran in Node. No window system, GPU or Glutter dependency."
echo "Mobile device, simulator, macOS and Windows counter runs remain outstanding."
finish
