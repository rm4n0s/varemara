#!/bin/sh
# release-verify.sh <directory> [-signers <file>]
#
# Checks a release that was downloaded into the directory (SPEC §22.13): the files
# against SHA256SUMS, and SHA256SUMS against its signature, SHA256SUMS.sig, with
# the public keys of docs/release/allowed_signers or of another file. A file that
# is not in the directory is named and is no mistake, since nobody needs every
# target; one that has other bytes is.
#
# The exit code is 0 when the files are right and the signature is good, 1 when one
# of them is not, and 3 when the files are right and no signature was checked: the
# release has none, or there is no key to check it with. That is said and never
# counts as a good signature.
set -eu

usage() {
    echo "usage: scripts/release-verify.sh <directory> [-signers <file>]" >&2
    exit 2
}
[ $# -eq 1 ] || { [ $# -eq 3 ] && [ "$2" = -signers ]; } || usage
dir=$1
signers=${3:-$(dirname "$0")/../docs/release/allowed_signers}
if [ ! -f "$dir/SHA256SUMS" ]; then
    echo "release-verify.sh: $dir has no SHA256SUMS" >&2
    exit 1
fi

(
    cd "$dir"
    sha256sum --check --strict --ignore-missing SHA256SUMS
) || exit 1

if [ ! -f "$dir/SHA256SUMS.sig" ]; then
    echo "not checked: the release has no signature (SHA256SUMS.sig)"
    exit 3
fi
if ! grep -q '^[^#]' "$signers" 2>/dev/null; then
    echo "not checked: $signers has no public key"
    exit 3
fi
ssh-keygen -Y verify -f "$signers" -I varemara-release -n varemara -s "$dir/SHA256SUMS.sig" < "$dir/SHA256SUMS"
