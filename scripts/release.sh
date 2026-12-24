#!/bin/sh
# release.sh [-o directory] [-targets "linux/amd64 ..."] <version>
#
# Builds the commands of a release from its tag, and writes SHA256SUMS beside them
# (SPEC §22.13): the compiler, and the validator varecheck when the repository has
# it, for each target, with scripts/build.sh. The version is the one of the tag
# without its v: "scripts/release.sh 0.13.0" builds the tag v0.13.0. The files go to
# release/<version>/ without -o, a directory that must not be there yet.
#
# The tree must stand on the tag and have no changes, and the compiler and
# varecheck must say that they have the version. Everything is built twice, the second time in a fresh
# clone in another directory and with nothing that Go kept from the first; when a
# file is not the same both times the script stops and writes no release.
#
# It signs nothing, fetches nothing and publishes nothing: scripts/release-sign.sh
# is the owner's, and docs/RELEASING.md has every step.
#
# The variable GO names the Go command, as for scripts/build.sh.
set -eu
. "$(dirname "$0")/portable.sh"

usage() {
    echo 'usage: scripts/release.sh [-o directory] [-targets "linux/amd64 ..."] <version>' >&2
    exit 2
}
fail() {
    echo "release.sh: $1" >&2
    exit 1
}

out=
targets="linux/amd64 linux/arm64 darwin/arm64 darwin/amd64 windows/amd64"
while [ $# -gt 0 ]; do
    case $1 in
    -o)
        [ $# -ge 2 ] || usage
        out=$2
        shift 2
        ;;
    -targets)
        [ $# -ge 2 ] || usage
        targets=$2
        shift 2
        ;;
    -*) usage ;;
    *) break ;;
    esac
done
[ $# -eq 1 ] || usage
version=$1
case $version in
[0-9]*.[0-9]*.[0-9]*) ;;
*) fail "the version is written as 0.13.0, without a v" ;;
esac
case $out in
'' | /*) ;;
*) out=$PWD/$out ;;
esac

need git
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
out=${out:-$root/release/$version}
[ ! -e "$out" ] || fail "$out is there already"

tagged=$(git rev-parse -q --verify "refs/tags/v$version^{commit}") || fail "there is no tag v$version"
[ "$(git rev-parse HEAD)" = "$tagged" ] || fail "the tree does not stand on the tag v$version"
[ -z "$(git status --porcelain)" ] || fail "the tree has changes"

work=$(mktemp -d)
# The directory of Go's cache has files that cannot be written to.
at_exit 'chmod -R u+w "$work"; rm -rf "$work"'
trap 'exit 1' INT TERM

commands=varemara
[ ! -d cmd/varecheck ] || commands="varemara varecheck"

# build <repository> <directory>: every command for every target.
build() {
    mkdir -p "$2"
    for target in $targets; do
        os=${target%/*} cpu=${target#*/}
        ending=
        [ "$os" != windows ] || ending=.exe
        for command in $commands; do
            GOOS=$os GOARCH=$cpu "$1/scripts/build.sh" -o "$2/$command-$version-$os-$cpu$ending" "./cmd/$command"
        done
    done
}

(cd "$root" && env -u GOOS -u GOARCH ./scripts/build.sh -o "$work/here" ./cmd/varemara)
says=$("$work/here" version | head -n 1)
[ "$says" = "varemara $version" ] || fail "the compiler says \"$says\", and the tag is v$version"
if [ -d cmd/varecheck ]; then
    # The compiler takes a validator of its own version alone.
    (cd "$root" && env -u GOOS -u GOARCH ./scripts/build.sh -o "$work/validator" ./cmd/varecheck)
    says=$("$work/validator" -version)
    [ "$says" = "varecheck $version" ] || fail "the validator says \"$says\", and the tag is v$version"
fi

build "$root" "$work/first"

git clone -q --no-checkout "$root" "$work/another place"
git -C "$work/another place" -c advice.detachedHead=false checkout -q "$tagged"
(
    export GOCACHE="$work/cache"
    build "$work/another place" "$work/second"
)
for file in "$work/first"/*; do
    name=${file##*/}
    cmp -s "$file" "$work/second/$name" || fail "$name is not the same when it is built twice: there is no release"
done

(cd "$work/first" && sha256 -- * > SHA256SUMS)
mkdir -p "$(dirname "$out")"
mv "$work/first" "$out"
chmod 755 "$out"
echo "release $version: $(ls "$out" | grep -vc SHA256SUMS) files, each built twice with the same bytes, in $out"
finish
