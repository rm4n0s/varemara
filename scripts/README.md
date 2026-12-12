# Scripts

The scripts of this repository, one line each.

- `bench-compile.sh [functions...]`: builds programs of `varemara dev gen-bench` with each backend, three times each, and prints the tables of `docs/BENCHMARKS.md`. Run it on a machine that does nothing else; with the sizes of the document it takes the better part of an hour, nearly all of it in `gcc`.
- `bench-run.sh`: measures how fast the programs of `testdata/bench` run with each backend, and how long the builds of the test programs, the examples and the tests of the library take. Run it on a machine that does nothing else.
- `fetch-reference.sh`: fetches the pinned sources that Varemara ports from (`rm4n0s/errors`, `rm4n0s/destiny`, Go's `src`) into `reference/`, which is git-ignored. The first run writes `reference/VERSION`; later runs check out the commits recorded there.
- `proof.sh <proof-name> <program-dir> [flags]`: writes the proof of a step, `docs/implemented-proofs/<proof-name>.txt`: the command, the source of the program, with `-keep` the C of the package `main` (at most 200 lines), and what the program prints with its exit code. With `-tests=<dir>` it ends with the sources and the report of `varemara test` on a package, and with `-disasm=<symbol>` it shows the instructions of a function. With `-script=<file>` the program is built and run by a script of its own, as the kernel is (`examples/kernel/run.sh`).
