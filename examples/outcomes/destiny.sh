#!/bin/sh
# Records the game in a directory of its own and asks the recording with
# "varemara destiny" how often each route grew (-counts) and how often each
# value stands under a key (-by). scripts/proof.sh runs it for the proof of
# step 19.15.
set -eu
dir=$(cd "$(dirname "$0")" && pwd)
varemara=${VAREMARA:-varemara}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"

# What the game prints is not what is asked for here.
"$varemara" run "$dir" -- game.destiny >/dev/null 2>&1

for ask in "-counts" "-by orc" "-by hp"; do
    echo "\$ varemara destiny $ask game.destiny"
    # shellcheck disable=SC2086
    "$varemara" destiny $ask game.destiny
done
