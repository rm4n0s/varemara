# `tools/mod`

`varemara mod download`, SPEC §25.7 (step 44.2): fetches the modules that the program in the current directory needs, with git, into the directory of modules, and adds their lines to `vare.sum`. Steps 44.3 and 44.4 add `get`, `tidy`, `verify` and `vendor`.

| File | What it is |
|---|---|
| `main.vare` | the command: the call, the variables `VAREMARA` and `VAREMARA_MOD_TEST_ROOT`, and the exit codes |
| `download.vare` | `download`: rounds of `$VAREMARA dev modgraph` (the list of the modules of the build, as JSON) and of fetching what is missing, until a round fetches nothing; `fetch` (into a directory beside the place, the hash checked against `vare.sum` or added to it, the rename), `vare.sum` read and written (through a file beside it that is renamed), and the outcome `Downloaded` |
| `git.vare` | where the repository of a path is (`https://<path>` without its part `/vN`, or `<root>/<path>` for the tests), and `git clone --depth 1 --branch <version>` |
| `main_test.vare` | over git repositories that each test makes under a temporary root, with the directory of modules in a temporary `$XDG_CACHE_HOME`: three modules, one of which needs another and one of a version 2; a second run that does nothing; a hash that `vare.sum` knows; a tag that is not there; a hash in `vare.sum` that is wrong; every other tag with its route, some with a program in place of the compiler |

Exit codes: 0; 1 when a module could not be fetched or checked (a line `mod: ...` says which and why, with both hashes when they differ); 2 for a call that is wrong. Nothing is left beside the directory of modules when a fetch fails, and a module whose hash differs from `vare.sum` is removed again. A module that a line `replace` takes from a directory is never fetched.

The `main` has the lines of every tool (`tools/internal/record`): with `VAREMARA_RECORD=<file>` the run is recorded; each module that is fetched is a `Downloaded`, whose leaf says only whether a line of `vare.sum` was added.
