#!/usr/bin/env bash
# Builds the library into a directory of its own with the page beside it, and serves the
# directory on this machine: open http://localhost:8000. With -build it leaves the files in
# the directory given and serves nothing: run.sh -build <directory>.
set -euo pipefail
cd "$(dirname "$0")"

if [ "${1:-}" = -build ]; then
    work=$2
else
    command -v python3 >/dev/null || { echo "run.sh requires python3 to serve the page" >&2; exit 2; }
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
fi
"${VAREMARA:-varemara}" build -lib shared -target js/wasm32 -release -o "$work/words.wasm" .
cp index.html "$work"
[ "${1:-}" = -build ] || python3 -m http.server --bind 127.0.0.1 --directory "$work" 8000
