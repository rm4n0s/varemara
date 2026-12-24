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
. "$(dirname "$0")/portable.sh"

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

# The files that are here, in a list of their own: the sha256sum of a Mac cannot leave
# out those that are not. A line that is no hash with a name fails, wherever it is.
if ! grep -q . "$dir/SHA256SUMS" || grep -qvE '^[0-9a-f]{64} [ *].' "$dir/SHA256SUMS"; then
    echo "release-verify.sh: $dir/SHA256SUMS is not a list of SHA-256 hashes" >&2
    exit 1
fi
list=$(mktemp)
at_exit 'rm -f "$list"'
while IFS= read -r line || [ -n "$line" ]; do
    name=${line#*" "}
    name=${name#?}
    if [ -e "$dir/$name" ]; then
        printf '%s\n' "$line" >> "$list"
    else
        echo "$name: is not here, and was not checked"
    fi
done < "$dir/SHA256SUMS"
if [ ! -s "$list" ]; then
    echo "release-verify.sh: $dir/SHA256SUMS: no file was verified" >&2
    exit 1
fi
if ! (cd "$dir" && sha256_check "$list"); then
    echo "release-verify.sh: a file has another hash: a computed checksum did NOT match" >&2
    exit 1
fi

if [ ! -f "$dir/SHA256SUMS.sig" ]; then
    echo "not checked: the release has no signature (SHA256SUMS.sig)"
    exit 3
fi
if ! grep -q '^[^#]' "$signers" 2>/dev/null; then
    echo "not checked: $signers has no public key"
    exit 3
fi
need ssh-keygen
ssh-keygen -Y verify -f "$signers" -I varemara-release -n varemara -s "$dir/SHA256SUMS.sig" < "$dir/SHA256SUMS" || exit 1
finish
