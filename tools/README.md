# The module `tools`

The tools of SPEC §25 are programs in Varemara, each a package `main` under `tools/` (`tools/fmt`, `tools/vet`, ...), in the module `tools` (`vare.mod`). The compiler carries the files of the module inside itself, as it carries `std/`: the list is `embed_gen.go`, which `go generate ./tools` writes (`cmd/stdembed`) and `embed_test.go` holds to the tree. A file ending in `_test.vare`, a directory `testdata` and the documents are not carried.

`varemara <tool>` builds the package of the tool the first time it is asked for, keeps the program in the cache of the user under the hash of the compiler, and runs it with the arguments of the command, in the current directory, with `VAREMARA` (the path of the compiler) and `VAREMARA_STD` (a directory with the source files of the library) in its environment. The table of the tools is `tools` in `cmd/varemara/tool.go`: a name, the package under `tools/`, and the arguments that go in front of the user's. Each step that writes a tool adds its row. How it works is SPEC §25; `internal/build/tool.go` is the code.

The packages that stand on `std/vare/...` (the front end in Varemara, SPEC §25) are imported as the library is, `import "vare/scanner"`.

## Packages

| Package | What it is | Step |
|---|---|---|
| `fmt` | `varemara fmt [-l] [-d] [path ...]` (SPEC §25.1): the formatter. `varemara fmt -l` over the repository prints nothing (`internal/frontcompat.TestFmtOfTheRepository`) | 42.4 |
| `vet` | `varemara vet [-checks a,b] [pattern ...]` (SPEC §25.2): finds what compiles and is probably wrong. `varemara vet std/... tools/...` finds nothing (`internal/frontcompat.TestVetOfTheRepository`). The checks are the package `vet/checks` (`Run(program, names)`), which `lsp` and `play` import | 42.9 |
| `doc` | `varemara doc [-all] <name>` and `varemara doc -html <dir>` (SPEC §25.3): the comment and the declaration of a package, a name or a method, with the last line `can't:` of what a function can fail with (`vare/routes`), and the pages of a module. The package `vare/doc` reads the comments | 42.10 |
| `fuzz` | what `varemara test -fuzz <regexp>` starts (SPEC §25.4), with a row in the table that no user can call (`fuzz -program <path> -func <Name> -dir <directory> -fuzztime <time> -fuzzseed <n>`): it starts the program of the tests, built with the counters, as a worker, sends it inputs, keeps the ones that reached a counter that was zero to make the next, and makes a failing input small and writes it under `testdata/fuzz/<Name>`. Written after Go's `internal/fuzz` (`NOTICE`). See `fuzz/README.md` | 42.11 |
| `coverage/internal/model` | not a tool yet: what route coverage counts (SPEC §28.1). The four kinds of item, the structural key of each (kind, steps by import path and name, tag; no line), its sites, the tests that executed it and the checks that asserted it, and the counts of a row; `Parse` and `Text` read and write the inventory of `testdata/coverage/basic/inventory.txt`, written by hand. Steps 60.2 to 62.1 build the searches, the evidence and the command `varemara coverage` on it | 60.1 |
| `coverage/internal/inventory` | not a tool yet: finds the possible items of route coverage (SPEC §28.1–2). `Errors` adds the error tags of the selected packages and the error routes of every function of them, by their declarations, from `EachRoute` of `vare/routes` (the search of `cant -routes`), with the places of the calls and of the fails; `Outcomes` does the same for the outcomes, from `EachGrowsRoute` (the search of `grows -routes`), and marks the candidate routes `uncertain` with their reasons; both report a search that stopped at the limit | 60.2, 60.3 |
| `internal/dump` | not a tool: the program that the tests of the front end in Varemara run. `dump tokens <file>` writes the tokens of a file as `varemara dev tokens` does, and the diagnostics to the standard error output, with the same exit codes; `dump each [-grows] <dir> <Func>` writes the routes of `EachRoute` and `EachGrowsRoute` (steps 60.2 and 60.3). `internal/frontcompat` compares the two over every `.vare` file of the repository. `varemara dev tool dump` builds it | 42.1 |

`internal/record` is the recording of a tool (`record.Start`, `Recording.End`: the variable `VAREMARA_RECORD`), which `fmt` and every later tool that a user starts have in its `main` (SPEC §25).

The packages under `tools/internal` are no commands; `varemara dev tool <name>` builds them for the tests.
