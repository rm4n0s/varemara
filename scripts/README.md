# Scripts

The scripts of this repository, one line each.

- `fetch-reference.sh`: fetches the pinned sources that Varemara ports from (`rm4n0s/errors`, `rm4n0s/destiny`, Go's `src`) into `reference/`, which is git-ignored. The first run writes `reference/VERSION`; later runs check out the commits recorded there.
- `proof.sh <proof-name> <program-dir> [flags]`: writes the proof of a step, `docs/implemented-proofs/<proof-name>.txt`: the command, the source of the program, with `-keep` the C of the package `main` (at most 200 lines), and what the program prints with its exit code. With `-tests=<dir>` it ends with the sources and the report of `varemara test` on a package, and with `-disasm=<symbol>` it shows the instructions of a function.
