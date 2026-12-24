#!/bin/sh
# release-sign.sh <public key file> [directory]
#
# Signs the file SHA256SUMS of a release (SPEC §22.13): writes SHA256SUMS.sig
# beside it. Only the owner of the key runs it, never a test and never an
# assistant.
#
# The script is given the public key, a file that ends in .pub, and reads no other
# file of a key: ssh-keygen asks the agent of the system, which holds the private
# one, for the signature. The directory is the current one when left out.
set -eu

if [ $# -lt 1 ] || [ $# -gt 2 ]; then
    echo "usage: scripts/release-sign.sh <public key file> [directory]" >&2
    exit 2
fi
case $1 in
*.pub) ;;
*)
    echo "release-sign.sh: $1 is refused: name the public key, a file that ends in .pub" >&2
    exit 2
    ;;
esac
sums=${2:-.}/SHA256SUMS
if [ ! -f "$sums" ]; then
    echo "release-sign.sh: there is no $sums: scripts/release.sh writes it" >&2
    exit 2
fi
if ! command -v ssh-keygen >/dev/null 2>&1; then
    echo "release-sign.sh: not installed: ssh-keygen" >&2
    exit 2
fi
exec ssh-keygen -Y sign -f "$1" -n varemara "$sums"
