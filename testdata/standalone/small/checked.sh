#!/bin/sh
set -eu
d=$(dirname "$VAREMARA")
export REAL_VALIDATOR="$d/varecheck"
go build -o "$REAL_VALIDATOR" ./cmd/varecheck
"$VAREMARA" build -checked -backend c -cc clang -keep "$d/src" -v -o "$d/answer" testdata/standalone/small
"$d/answer"
"$REAL_VALIDATOR" -lowered "$d/src/answer.low" -c "$d/src/project.json"
for f in main/main.c main/value.c; do
    echo "$f"
    grep -E '^#include|main_answer|INT64_C\(42\)' "$d/src/$f"
done
cat >"$d/change" <<'SCRIPT'
#!/bin/sh
set -eu
"$REAL_VALIDATOR" "$@"
if [ "$1" = -json ]; then
    file=$(dirname "$5")/main/value.c
    chmod u+w "$file"
    echo '/* changed after validation */' >>"$file"
fi
SCRIPT
chmod +x "$d/change"
if "$VAREMARA" build -checked -backend c -cc clang -validator "$d/change" -o "$d/answer" testdata/standalone/small >"$d/log" 2>&1; then
    exit 1
fi
grep CheckedInputChanged "$d/log"
test ! -e "$d/answer"
echo 'No stale executable remains.'
