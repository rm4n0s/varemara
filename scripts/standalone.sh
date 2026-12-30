#!/bin/sh
# Exercise a delivered project on macOS, where sandbox-exec can deny both
# network access and the exact checkout, compiler and cache paths.
set -eu
. scripts/portable.sh
need cmake clang sandbox-exec timeout
repo=$(pwd -P)
cmake=$(command -v cmake)
tools=$(cd "$(dirname "$cmake")/.." && pwd -P)
compiler=$(cd "$(dirname "$VAREMARA")" && pwd -P)/$(basename "$VAREMARA")
work=$(mktemp -d)
at_exit 'rm -rf "$work"'
work=$(cd "$work" && pwd -P)
mkdir "$work/home" "$work/cache" "$work/receive" "$work/ref"
export XDG_CACHE_HOME="$work/cache" VAREMARA_MODCACHE="$work/modcache"
fixture=$1
case "$fixture" in
small) dir=testdata/standalone/small; set -- ;;
regexp) dir=testdata/run/19.4-regexp; set -- ;;
lib) dir=testdata/standalone/lib; set -- -lib static ;;
*) exit 2 ;;
esac
echo "varemara transpile -o export ${*:+$* }$dir"
"$compiler" transpile -o "$work/export" "$@" "$dir"
mv "$work/export" "$work/receive/project"
if [ "$fixture" = lib ]; then
    "$compiler" build -backend c -no-cache "$@" -o "$work/ref/libprogram.a" "$dir"
    cat >"$work/ref/caller.c" <<'C'
#include <stdio.h>
#include "program.h"
int main(void) {
    printf("%lld\n", (long long)add(40));
    return 0;
}
C
    clang "$work/ref/caller.c" "$work/ref/libprogram.a" -lm -pthread -o "$work/ref/program"
    cp "$work/ref/caller.c" "$work/receive/project/"
else
    "$compiler" build -backend c -no-cache -o "$work/ref/program" "$dir"
fi
cd "$work"
unset VAREMARA_PRINT_FD
status=0
./ref/program >ref/stdout 2>ref/stderr || status=$?
echo "$status" >ref/status
profile='(version 1)
(allow default)
(deny network*)
(deny file-read* file-write* (subpath (param "REPO")) (literal (param "COMPILER"))
     (subpath (param "REF")) (subpath (param "CACHE")) (subpath (param "MODCACHE")))
(allow file-read* (subpath (param "TOOLS")))
(deny process-exec (regex #"/(go|varemara)$"))'
cd receive/project
result=0
sandbox-exec -D REPO="$repo" -D COMPILER="$compiler" -D TOOLS="$tools" \
    -D CACHE="$work/cache" -D MODCACHE="$work/modcache" -D REF="$work/ref" -p "$profile" \
    /usr/bin/env -i HOME="$work/home" TMPDIR="$work/home/" PATH="/usr/bin:/bin" \
    /bin/sh -seu -- "$cmake" "$fixture" "$repo" "$compiler"  >../offline.log 2>&1 <<'OFFLINE' || result=$?
cmake=$1
fixture=$2
if command -v go || command -v varemara || cat "$3/go.mod" >/dev/null 2>&1 || cat "$4" >/dev/null 2>&1; then
    echo "unisolated build" >&2
    exit 1
fi
echo "Offline, empty HOME, checkout and compiler inaccessible"
uname -sm
"$cmake" --version | head -1
clang --version | head -1
make --version | head -1
ls -1
echo "C sources: $(find . -name '*.c' | awk 'END { print NR }')"
echo "Headers: $(find . -name '*.h' | awk 'END { print NR }')"
if [ "$fixture" = small ]; then
    find main -type f | LC_ALL=C sort
    cat main/value.c
fi
echo 'cmake -S . -B build'
"$cmake" -S . -B build >configure.log || { cat configure.log; exit 1; }
echo 'cmake --build build --parallel 6'
"$cmake" --build build --parallel 6 >build.log || { tail build.log; exit 1; }
tail -2 build.log
if [ "$fixture" = lib ]; then
    clang -Iinclude caller.c build/libprogram.a -lm -pthread -o build/program
fi
status=0
./build/program >stdout 2>stderr || status=$?
echo "$status" >status
if [ "$fixture" = small ]; then
    echo "Original output"
    cat stderr
    grep -qx 42 stderr
    # Apple's GNU Make 3.81 compares timestamps at whole-second precision.
    # Let the edit happen in a distinct second from the first link.
    sleep 1
    sed 's/return 42;/return 73;/' main/value.c >main/edit
    mv main/edit main/value.c
    grep 'return 73;' main/value.c
    "$cmake" --build build --parallel 6
    echo "Edited output"
    ./build/program 2>edited
    cat edited
    grep -qx 73 edited
fi
OFFLINE
cat ../offline.log
test "$result" = 0
for file in stdout stderr status; do
    cmp "$file" "$work/ref/$file"
done
test "$status" = 0
echo "$fixture matches original stdout, stderr and status $status"
finish
