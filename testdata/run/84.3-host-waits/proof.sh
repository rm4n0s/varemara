#!/bin/sh
set -eu
echo "Hosted checks on $(uname -s) $(uname -m)"
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
run() {
    cc=$1
    set -- -backend native
    if test "$cc" != native; then set -- -backend c -cc "$cc"; fi
    echo "$cc"
    timeout -k 2 105 "$VAREMARA" run "$@" testdata/run/84.3-host-waits
    timeout -k 2 115 "$VAREMARA" test "$@" -run TestAsync -v std/os/exec
    for test in TestProcess TestEvent TestHost; do
        timeout -k 2 115 "$VAREMARA" test "$@" -run "$test" -v std/io/async
    done
}
run native > "$out/native" 2>&1 & first=$!
run gcc > "$out/gcc" 2>&1 & second=$!
run clang > "$out/clang" 2>&1 & third=$!
status=0
for id in "$first" "$second" "$third"; do
    wait "$id" || status=1
done
cat "$out/native" "$out/gcc" "$out/clang"
exit "$status"
