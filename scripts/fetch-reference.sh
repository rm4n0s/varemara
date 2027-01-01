#!/usr/bin/env bash
# Fetches the pinned sources that Varemara ports from into reference/ (git-ignored):
#   reference/errors   github.com/rm4n0s/errors
#   reference/destiny  github.com/rm4n0s/destiny
#   reference/go       the Go repository (src, LICENSE, PATENTS, VERSION only)
#   reference/x-image  golang.org/x/image
#   reference/x-text   golang.org/x/text
# The first run clones the tags below and writes reference/VERSION. Later runs
# check out exactly the commits recorded there.
set -euo pipefail
. "$(dirname "$0")/portable.sh"
need git

ERRORS_TAG=v0.3.2
DESTINY_TAG=v0.6.2
GO_TAG=go1.27.3
TEXT_TAG=v0.43.0
TEXT_COMMIT=ac40b0f06c159afb5bfca4d1860f8b4b60dbc160
IMAGE_TAG=v0.47.0
IMAGE_COMMIT=c437a9130dcb43e6df402a034160826e29fd29b8

root="$(cd "$(dirname "$0")/.." && pwd)"
ref="$root/reference"
version="$ref/VERSION"
export GIT_TERMINAL_PROMPT=0

# clone <dir> <tag> <sparse: yes|no> <url>...   (the urls are tried in order)
clone() {
    local dir="$1" tag="$2" sparse="$3"
    shift 3
    if [ -d "$ref/$dir/.git" ]; then
        return 0
    fi
    rm -rf "${ref:?}/$dir"
    local url
    for url in "$@"; do
        if [ "$sparse" = yes ]; then
            if git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$tag" --filter=blob:none --sparse "$url" "$ref/$dir"; then
                git -C "$ref/$dir" sparse-checkout set --no-cone /src /LICENSE /PATENTS /VERSION
                return 0
            fi
        elif git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$tag" "$url" "$ref/$dir"; then
            return 0
        fi
        rm -rf "${ref:?}/$dir"
    done
    echo "fetch-reference: cannot clone $dir at $tag (tried: $*)" >&2
    return 1
}

# recorded <name> prints the commit recorded for <name> in VERSION, or nothing.
recorded() {
    [ -f "$version" ] || return 0
    awk -v n="$1" '$1 == n { print $3 }' "$version"
}

# pin <dir> <name>: check out the commit recorded in VERSION, when there is one.
pin() {
    local dir="$1" name="$2" want have
    want="$(recorded "$name")"
    [ -n "$want" ] || return 0
    have="$(git -C "$ref/$dir" rev-parse HEAD)"
    if [ "$have" != "$want" ]; then
        git -C "$ref/$dir" fetch --quiet --depth 1 origin "$want"
        git -C "$ref/$dir" checkout --quiet "$want"
    fi
}

mkdir -p "$ref"
clone errors "$ERRORS_TAG" no https://github.com/rm4n0s/errors git@github.com:rm4n0s/errors.git
clone destiny "$DESTINY_TAG" no https://github.com/rm4n0s/destiny git@github.com:rm4n0s/destiny.git
clone go "$GO_TAG" yes https://go.googlesource.com/go https://github.com/golang/go

clone x-image "$IMAGE_TAG" no https://github.com/golang/image.git https://go.googlesource.com/image
if [ "$(git -C "$ref/x-image" rev-parse HEAD)" != "$IMAGE_COMMIT" ]; then
    echo "fetch-reference: expected golang.org/x/image at $IMAGE_COMMIT" >&2
    exit 1
fi

clone x-text "$TEXT_TAG" no https://github.com/golang/text.git https://go.googlesource.com/text
if [ "$(git -C "$ref/x-text" rev-parse HEAD)" != "$TEXT_COMMIT" ]; then
    echo "fetch-reference: expected golang.org/x/text at $TEXT_COMMIT" >&2
    exit 1
fi

pin errors errors
pin destiny destiny
pin go go

if [ ! -f "$version" ]; then
    {
        echo "errors  $ERRORS_TAG  $(git -C "$ref/errors" rev-parse HEAD)"
        echo "destiny $DESTINY_TAG  $(git -C "$ref/destiny" rev-parse HEAD)"
        echo "go      $GO_TAG  $(git -C "$ref/go" rev-parse HEAD)"
    } > "$version"
fi

for f in errors/AI_GUIDE.md destiny/SPEC.md go/src/strings/strings.go go/LICENSE x-image/math/fixed/fixed.go x-image/LICENSE x-text/unicode/bidi/core.go x-text/LICENSE; do
    if [ ! -f "$ref/$f" ]; then
        echo "fetch-reference: reference/$f is missing" >&2
        exit 1
    fi
done
echo "reference/ is ready:"
cat "$version"
