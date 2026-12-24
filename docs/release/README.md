# The key of the releases

`allowed_signers` in this directory has the public keys that may sign a release of Varemara, in the format of `ssh-keygen` (SPEC §22.13). `scripts/release-verify.sh` checks a release with it.

**The file is not there yet, so releases have checksums and no signature.** The owner of the project puts it there; `docs/RELEASING.md` says how. Nobody else does, and no script and no assistant makes, reads or stores a key.
