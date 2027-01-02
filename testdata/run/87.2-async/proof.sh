#!/usr/bin/env bash
set -euo pipefail
d=testdata/run/87.2-async
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
base=1aba68bb1d77023d06e40992fd74ae6dcbba6e94
echo "Current source based on $(git rev-parse HEAD), prior HTTP $base"
"$VAREMARA" --version
uname -smr
go version
gcc --version | sed -n 1p
clang --version | sed -n 1p
lscpu | grep -m1 'Model name' || true
mkdir "$out/source" "$out/bin"
git archive "$base" | tar -xf - -C "$out/source"
(cd "$out/source" && timeout -k 3 120 go build -buildvcs=false -o "$out/prior" ./cmd/varemara)
"$out/prior" --version
# Use lld for the final LLVM link, including on hosts without LLVMgold.
clang=$(command -v clang)
cat > "$out/bin/clang" <<WRAP
#!/usr/bin/env bash
if [[ " \$* " == *" -flto "* && " \$* " != *" -c "* ]]; then
    exec "$clang" -fuse-ld=lld "\$@"
fi
exec "$clang" "\$@"
WRAP
chmod +x "$out/bin/clang"
export PATH="$out/bin:$PATH" VAREMARA_C_JOBS=2 GOMAXPROCS=2
build() {
    label=$1
    shift
    echo "$label $*"
    timeout -k 4 320 "$VAREMARA" build "$@" -o "$out/mixed-$label" "$d"
    timeout -k 4 320 "$VAREMARA" build "$@" -o "$out/new-$label" "$d/measure/main.vare"
    timeout -k 4 320 "$out/prior" build "$@" -o "$out/old-$label" "$d/measure/main.vare"
}
build native -backend native > "$out/native" 2>&1 & first=$!
build gcc -cc gcc -release -lto > "$out/gcc" 2>&1 & second=$!
build clang -cc clang -release -lto > "$out/clang" 2>&1 & third=$!
status=0
for id in "$first" "$second" "$third"; do
    wait "$id" || status=1
done
cat "$out/native" "$out/gcc" "$out/clang"
test "$status" = 0
for label in native gcc clang;do
    echo "Mixed, $label"
    timeout -k 3 60 "$out/mixed-$label" > "$out/$label.txt"
    diff -u "$d/want.txt" "$out/$label.txt"
    cat "$out/$label.txt"
done
echo "SQL is a no-wait connector. Stream verifies a 64 KiB memory read. One operation at a time."
echo "Small 32 bytes, large 32768, h2 32. Prior supports only plain HTTP/1 async."
echo "Each row checks all response bytes and status. No timing threshold."
echo "Host matrix in 86.3-platforms.txt. This performance run covers Linux amd64 only."
echo "python3 $d/measure.py BUILD_DIRECTORY"
timeout -k 5 300 python3 "$d/measure.py" "$out"
