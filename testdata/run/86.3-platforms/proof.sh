#!/bin/sh
set -eu
d=testdata/run/86.3-platforms
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
echo "Live loopback, timer, cancellation and ownership on $(uname -sm)"
run() {
    label=$1
    shift
    echo "$label"
    timeout -k 2 110 "$VAREMARA" build "$@" -o "$out/$label" "$d"
    for driver in poll epoll io_uring; do
        timeout -k 2 15 "$out/$label" "$driver"
    done
    timeout -k 2 160 "$VAREMARA" test "$@" -run TestPlatform -v std/io/async
}
run native -backend native > "$out/a" 2>&1 & first=$!
run gcc -backend c -cc gcc > "$out/b" 2>&1 & second=$!
run clang -backend c -cc clang > "$out/c" 2>&1 & third=$!
status=0
for id in "$first" "$second" "$third"; do
    wait "$id" || status=1
done
cat "$out/a" "$out/b" "$out/c"
test "$status" = 0
for test in TestReadinessParity TestRing TestScriptedWait TestEmbed TestConsumer; do
    timeout -k 2 60 "$VAREMARA" test -run "$test" -v std/io/async
done
for t in android/arm64 windows/amd64 wasip1/wasm32 linux/arm64 linux/riscv64 darwin/arm64 freestanding/amd64; do
    if timeout -k 2 65 "$VAREMARA" build -target "$t" -o "$out/${t%/*}.exe" "$d" > "$out/build" 2>&1; then
        test "$t" != freestanding/amd64
        echo "$t compiled"
    elif test "$t" = freestanding/amd64; then
        grep 'package io/async is not available for freestanding' "$out/build"
    else
        grep -q 'NoSysroot' "$out/build" || { cat "$out/build";exit 1; }
        echo "$t missing sysroot, no execution"
    fi
done
echo "Windows under Wine (compatibility layer)"
(
 export WINEPREFIX="$out/prefix" HOME="$out/home" WINEDEBUG=-all DISPLAY='' WAYLAND_DISPLAY='' WINEDLLOVERRIDES='mscoree,mshtml,winemenubuilder.exe='
 export XDG_CONFIG_HOME="$HOME/.config" XDG_DATA_HOME="$HOME/.local/share" XDG_CACHE_HOME="$HOME/.cache"
 if [ -n "${ASYNC_WINE:-}" ]; then
    echo "Temporary copy of initialized test prefix"
    cp -a "$ASYNC_WINE" "$WINEPREFIX"
 fi
 mkdir -p "$WINEPREFIX" "$HOME"
 trap 'wineserver -k 2>/dev/null || true; timeout -k 2 10 wineserver -w' EXIT
 timeout -k 3 260 wine wineboot.exe -i > "$out/boot" 2>&1 || { tail "$out/boot";exit 1; }
 for backend in poll iocp;do timeout -k 2 40 wine "$out/windows.exe" "$backend";done
)
echo "WASI preview 1 with Node $(node -v)"
timeout -k 2 20 node --input-type=module --disable-warning=ExperimentalWarning - "$out/wasip1.exe" <<'JS'
import { WASI } from "node:wasi"
import {readFileSync} from "node:fs"
let w = new WASI({version:"preview1"})
const {instance}=await WebAssembly.instantiate(readFileSync(process.argv[2]),w.getImportObject())
process.exitCode=w.start(instance)
JS
echo "Browser callbacks: ${BROWSER_MODE:-default sandbox}"
examples/async-host/browser/check.sh
