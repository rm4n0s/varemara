# `tools/mod`

`varemara mod download|tidy|verify|vendor` and `varemara get <path>[@<version>]`, SPEC §25.7 (steps 44.2 and 44.3): fetches the modules that the program in the current directory needs, with git, into the directory of modules, and adds their lines to `vare.sum`; adds a module at a version (`get`), the modules that the imports need (`tidy`), compares the hashes (`verify`) and copies the modules into `vendor/` (`vendor`).

| File | What it is |
|---|---|
| `main.vare` | the command: the call, the variables `VAREMARA` and `VAREMARA_MOD_TEST_ROOT`, and the exit codes |
| `download.vare` | `download`: rounds of `$VAREMARA dev modgraph` (the list of the modules of the build, as JSON) and of fetching what is missing, until a round fetches nothing; `fetch` (into a directory beside the place, the hash checked against `vare.sum` or added to it, the rename), `vare.sum` read and written (through a file beside it that is renamed), and the outcome `Downloaded` |
| `git.vare` | where the repository of a path is (`https://<path>` without its part `/vN`, or `<root>/<path>` for the tests), `git clone --depth 1 --branch <version>`, the versions of a repository (`git ls-remote --tags`), whether there is one (`git ls-remote --heads`), and the latest version by Go's rule |
| `get.vare` | `get`: the version (`latest` of `git.vare`, or the one asked for, and the rule of `/vN`), the line of `vare.mod`, the download, the line of `vare.sum`, and what is printed; `readFile` and `writeFile` (through a file beside it that is renamed) |
| `tidy.vare` | `tidy`: the imports of the program (`vare/parser.ParseImports` of every `.vare` file, without the library and the program's own module), the module of each (in the build, or found by asking git for a repository at each shorter path), the lines added and removed, and `vare.sum` with exactly the modules of the build |
| `verify.vare` | `verify`: the hash of each module of the build, worked out with `vare/mod.HashDir`, against `vare.sum` |
| `vendor.vare` | `vendor`: the copy of each module into a new directory beside `vendor`, `modules.txt`, and the rename |
| `get_test.vare` | each of the four commands over the repositories of the tests, with `vare.mod`, `vare.sum` and `modules.txt` after it compared with the golden files of `testdata/golden` (`MOD_UPDATE=1` writes them), a program built from `vendor` with the directory of modules removed, and every tag with its route |
| `main_test.vare` | over git repositories that each test makes under a temporary root, with the directory of modules in a temporary `$XDG_CACHE_HOME`: three modules, one of which needs another and one of a version 2; a second run that does nothing; a hash that `vare.sum` knows; a tag that is not there; a hash in `vare.sum` that is wrong; every other tag with its route, some with a program in place of the compiler |

Exit codes: 0; 1 when a module could not be fetched or checked, or `verify` found one that differs (a line `mod: ...` says which and why, with both hashes when they differ); 2 for a call that is wrong. Nothing is left beside the directory of modules when a fetch fails, and a module whose hash differs from `vare.sum` is removed again. A module that a line `replace` takes from a directory is never fetched.

The `main` has the lines of every tool (`tools/internal/record`): with `VAREMARA_RECORD=<file>` the run is recorded; each module that is fetched is a `Downloaded`, whose leaf says only whether a line of `vare.sum` was added.
