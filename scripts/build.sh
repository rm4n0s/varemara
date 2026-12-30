#!/bin/sh
# build.sh [-o file] [package]
#
# Builds the compiler (or another command of this repository, such as
# ./cmd/varesmith) so that the same commit and the same Go toolchain give the
# same bytes in any directory and on any machine (SPEC §22.12). The file is
# ./varemara without -o, or the last part of the package.
#
# The variables of the environment that it reads:
#
#   GO              the Go command, go without it
#   GCFLAGS         flags for the Go compiler (-gcflags), none without it
#   GOOS, GOARCH    the machine that the command is for, this one without them
#
# Every other setting of Go that changes what it writes is set here, and the
# ones that say where Go keeps its files and where modules come from are left as
# they are. "varemara version -v" prints the commit, the toolchain and the
# settings.
set -eu
. "$(dirname "$0")/portable.sh"

usage() {
    echo "usage: scripts/build.sh [-o file] [package]" >&2
    exit 2
}

out=
package=
while [ $# -gt 0 ]; do
    case $1 in
    -o)
        [ $# -ge 2 ] || usage
        out=$2
        shift 2
        ;;
    -*) usage ;;
    *)
        [ -z "$package" ] || usage
        package=$1
        shift
        ;;
    esac
done
package=${package:-./cmd/varemara}
out=${out:-$(basename "$package")}
case $out in
/*) ;;
*) out=$PWD/$out ;;
esac

cd "$(dirname "$0")/.."
go=${GO:-go}
if ! command -v "$go" >/dev/null 2>&1; then
    echo "build.sh: there is no Go command $go" >&2
    exit 2
fi

# The toolchain is the one that was asked for: no other is taken in its place,
# and none is fetched.
export GOTOOLCHAIN=local
# What a person has set with "go env -w" does not count, but for the places.
for name in GOCACHE GOMODCACHE GOPATH GOPROXY GOSUMDB GOPRIVATE GONOPROXY GONOSUMDB GOINSECURE; do
    value=$("$go" env "$name")
    export "$name=$value"
done
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOFIPS140=off GOAMD64=v1 GOARM64=v8.0 CGO_ENABLED=0

# The commit, and whether a file differs from it. Go can write both by itself
# (-buildvcs=true), but it adds the version of the nearest tag, so that a clone
# without the tags would give other bytes than one with them.
commit=
changes=
if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
    commit=$(git rev-parse HEAD)
    changes=no
    if [ -n "$(git status --porcelain --untracked-files=normal)" ]; then
        changes=yes
    fi
fi

# The number that Go gives to what it built is another one in another directory of
# Go. This one says the same as the lines of "version -v", so it is the same when
# the bytes are; the cache of programs tells one compiler from another by it (SPEC
# §16.2), and hashes the file, which takes longer, when there is none: for a tree
# with changes the script does not know what else there is to say.
id=
if [ "$changes" = no ]; then
    id=$("$go" env GOVERSION GOOS GOARCH | tr '\n' '/')
    id=scripts/build.sh/$commit/$id$(printf '%s' "${GCFLAGS:-}" | sha256 | cut -c 1-16)
fi

exec "$go" build -trimpath -buildvcs=false ${GCFLAGS:+"-gcflags=$GCFLAGS"} \
    -ldflags "-buildid=$id -X main.builtBy=scripts/build.sh -X main.commit=$commit -X main.changes=$changes" \
    -o "$out" "$package"
