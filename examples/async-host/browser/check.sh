#!/bin/sh
set -eu
if ! command -v timeout >/dev/null || ! command -v python3 >/dev/null || ! command -v node >/dev/null; then
    echo "The browser check requires timeout, python3 and node." >&2
    exit 2
fi
src=$(cd "$(dirname "$0")" && pwd)
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
timeout -k 3 120 "$VAREMARA" build -target js/wasm32 -lib shared -o "$out/lib.wasm" "$src"
cp "$src/check.mjs" "$out/"
cd "$out"
mv varemara.js varemara.mjs
timeout -k 2 25 node --input-type=module <<'JS'
import {readFile} from 'node:fs/promises';
import {load,dispose} from './varemara.mjs';
import {check} from './check.mjs';
console.log('Node',await check(load,dispose,await readFile('lib.wasm')));
JS
python3 - <<'PY'
import base64
from pathlib import Path
src = Path('varemara.mjs').read_text() + '\n' + Path('check.mjs').read_text()
data = base64.b64encode(Path('lib.wasm').read_bytes()).decode()
Path('check.html').write_text('<!doctype html><body>pending<script type="module">\n' +
    src + '\nconst binary=Uint8Array.from(atob("' + data + '"), c=>c.charCodeAt(0));\n' +
    'check(load,dispose,binary).then(s=>document.body.textContent=s, e=>document.body.textContent="FAIL "+e.message);</script>')
PY
browser=${BROWSER:-chromium-browser}
"$browser" --version
timeout -k 3 50 "$browser" --headless --disable-gpu --disable-background-networking \
    --no-first-run --user-data-dir="$out/profile" --virtual-time-budget=5000 \
    --dump-dom "file://$out/check.html" > result.html 2>browser.log ||
    { tail -12 browser.log; exit 1; }
grep -o '<body>PASS [^<]*' result.html || { head -c 200 result.html; exit 1; }
