# Releases

A release is the compiler for each target, built from a tag, with a file of checksums and, once the owner has put a public key into the repository, a signature of that file (SPEC §22.13). This document is for the owner, who makes a release, and for anybody who wants to check one.

**Until `docs/release/allowed_signers` has a key, a release has checksums only.** It does not have one today. A checksum shows that a download is whole. It does not show who made it: whoever can change a file of a release can change its checksum too.

## Choosing an alpha version

Before the final checks, set the base and capture the UTC time once.

```sh
base=0.25.0
version="$base-alpha.$(date -u +%Y%m%d%H%M%S)"
printf 'v%s\n' "$version"
```

For example, 2 January 2027 at 09:05:03 UTC gives `v0.25.0-alpha.20270102090503`.
Use a later second than the previous alpha on that base. Keep all 14 digits so
timestamped alphas sort chronologically even in a text comparison.
Use `$version` in the compiler, validator, tests, README and release notes.
Tag the checked commit with `v$version` under [rule 14](IMPLEMENTATION.md#rules).

In the public repository, pushing the annotated alpha tag triggers Compile.
Once the archives and checksums are ready, the workflow publishes the
prerelease and uploads the files. A qualified stable tag gets a regular
release. Both are public from creation. Verify that a signed-out visitor
can [download the assets](VALIDATION.md#github-release-assets).

For a rebuild, use the version from the existing tag. The Compile workflow
also accepts earlier numbered alphas when dispatched manually.

## Making a release

You need the repository with the tag of the version, a Go toolchain, `git` and `sha256sum`; for the signature `ssh-keygen` (OpenSSH 8.1 or newer) and an agent that holds your key.

1. **Stand on the tag, with a clean tree.**

   ```sh
   git switch --detach v0.13.0
   git status --short        # prints nothing
   ```

2. **Build.** The version is written without its `v`.

   ```sh
   scripts/release.sh 0.13.0
   ```

   The files go to `release/0.13.0/`, which git ignores: `varemara-0.13.0-<system>-<processor>` for Linux and macOS on x86-64 and arm64 and for Windows on x86-64 (with `.exe`), the same for `varecheck`, the validator that a build with `-checked` starts (SPEC §22.4), and `SHA256SUMS`. Everything is built twice, the second time in a fresh clone and with nothing that Go kept from the first; the script stops when a file differs, when the tree is not that of the tag, and when the compiler or the validator says another version than the tag.

   The bytes depend on the Go toolchain. `varemara version -v` of a file names it. Say in the notes of the release which one it was, so that others can build the same.

3. **Sign, if you want to.** Give the script the public key; it refuses any other file. The private key stays in your agent, and no script reads it.

   ```sh
   scripts/release-sign.sh ~/.ssh/<your key>.pub release/0.13.0
   ```

4. **Check what you are about to give out**, with the key of the repository.

   ```sh
   scripts/release-verify.sh release/0.13.0
   ```

5. **Attach** every file of the directory to the release of the tag, `SHA256SUMS` and `SHA256SUMS.sig` too.

An assistant may run steps 1, 2 and 4. It never runs step 3, and it never makes, reads or stores a key (SPEC O31).

## The first signature

You do this once, by hand.

1. Make a key for releases, on a machine of yours: `ssh-keygen -t ed25519 -f ~/.ssh/varemara-release -C varemara-release`. Give it a passphrase, and add it to your agent with `ssh-add`.
2. Put the public half into the repository, as one line of the file `docs/release/allowed_signers`: the name `varemara-release`, what the key may sign, and the key as it stands in the `.pub` file.

   ```
   varemara-release namespaces="varemara" ssh-ed25519 AAAA…
   ```

3. Commit that file yourself, and take the sentence about checksums out of the top of this document and of `docs/release/README.md`.

A new key is one more line. Keep the old line as long as somebody may check an old release, with the end of its time: `valid-before="20280101"` in front of `ssh-ed25519`.

## Checking a download

Put the files that you downloaded into one directory with `SHA256SUMS` and, when the release has it, `SHA256SUMS.sig`. You do not need the files for the other targets. From a clone of the repository:

```sh
scripts/release-verify.sh <the directory>
```

It ends with 0 when the files are those of the checksums and the signature is good, with 1 when something is wrong, and with 3 when the files are right and there was no signature or no key to check. The same by hand:

```sh
sha256sum --check --ignore-missing SHA256SUMS
ssh-keygen -Y verify -f allowed_signers -I varemara-release -n varemara -s SHA256SUMS.sig < SHA256SUMS
```

The compiler looks for the validator beside itself, under the name `varecheck` (`varecheck.exe` on Windows), so give the two files their short names in one directory, or name the other one with `-validator`. It takes one of its own version alone.

Take `allowed_signers` from a clone of the repository that you trust, and not from where the release lies.

**Building it yourself** shows more than a signature does. With the tag and the Go toolchain that `varemara version -v` names, `scripts/build.sh` gives the bytes of the release, on any machine:

```sh
git switch --detach v0.13.0
GOOS=linux GOARCH=amd64 scripts/build.sh -o varemara
sha256sum varemara        # the line of SHA256SUMS
```

## What the files for other systems can do today

The compiler runs on all of these systems, but it does not write programs for all of them yet (SPEC §23.1, M34 to M52): `varemara version` lists the backends and the targets that a file has. The files for macOS and Windows read a program and say what is wrong with it, draw its errors and outcomes (`dev check`, `cant`, `grows`), and build a program without an operating system (`-target freestanding/amd64`). They are built from the same source as the others, and no test of this project has run them.
