#!/bin/sh
set -eu
d=$(dirname "$VAREMARA")
src=testdata/standalone/small
go build -o "$d/varecheck" ./cmd/varecheck
"$VAREMARA" version | head -1
"$d/varecheck" -version
clang --version | head -1
wasm-ld --version
ld.lld --version
mkdir "$d/one" "$d/two"
cp "$src/main.vare" "$src/value.vare" "$d/one/"
cp "$src/value.vare" "$src/main.vare" "$d/two/"
build() (
    cd "$d/$1"
    shift
    echo 'module example.org/project' >vare.mod
    "$VAREMARA" build -backend c -cc clang -no-debug -manifest manifest.json -keep kept -o app "$@" .
    "$VAREMARA" manifest check manifest.json
    ./app >result 2>&1
    grep -qx 42 result
)
build one -j 1 -no-cache
build two -j 5 -cache local
cmp "$d/one/manifest.json" "$d/two/manifest.json"
diff -qr "$d/one/kept" "$d/two/kept"
python3 - "$d" <<'PY'
import hashlib, json, pathlib, sys
def sha(data):
    return hashlib.sha256(data).hexdigest()
for name in ("one", "two"):
    root = pathlib.Path(sys.argv[1]) / name
    raw = (root / "manifest.json").read_bytes()
    units = json.loads(raw)["generated"]
    files = root / "kept"
    assert [u["path"] for u in units] == sorted(p.relative_to(files).as_posix() for p in files.rglob("*") if p.is_file())
    for u in units:
        path = u["path"]
        assert sha((files / path).read_bytes()) == u["sha256"]
        assert bool(u.get("flags")) == path.endswith(".c")
        if path.startswith("main/") and path.endswith(".c"):
            print(name, path, u["sha256"])
    print(name, len(units), "per-file hashes verified, manifest", sha(raw))
PY
for mode in 'native' 'c -strict-c' 'c -checked -release' 'c -target wasip1/wasm32 -checked' 'c -target js/wasm32 -release'; do
    echo "run -backend $mode"
    "$VAREMARA" run -j 4 -backend $mode "$src" >"$d/result" 2>&1
    grep -x 42 "$d/result"
    cmp "$d/one/result" "$d/result"
done
cat >"$d/elf-cc" <<'CC'
#!/bin/sh
case " $* " in *" -r "*) set -- -fuse-ld=lld "$@";; esac
exec clang --target=x86_64-unknown-linux-gnu "$@"
CC
chmod +x "$d/elf-cc"
"$VAREMARA" build -j 4 -backend c -cc "$d/elf-cc" -target freestanding/amd64 -checked -v -o "$d/kernel.o" examples/kernel
file -b "$d/kernel.o" | grep 'ELF 64-bit LSB relocatable, x86-64'
echo 'Object only. No kernel boot.'
timeout -k 5 120 scripts/standalone.sh small
