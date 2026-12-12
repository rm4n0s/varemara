# `destiny/cmd/destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2, `cmd/destiny/main.go` and `main_test.go` (`reference/destiny`), BSD 3-Clause, see `third_party/destiny/LICENSE`.

The command that prints what is in a recording, `varemara destiny`. It is a package `main` in the library: the compiler builds it from the source inside itself (`cmd/varemara/destiny.go`, SPEC §16.1). Every flag of the library's command is here. No package of Go has the name, so `portcheck` has nothing to compare it with.

## Changed

| The Go package | Here | Why |
|---|---|---|
| `read(name)` returns the tree and the error of a broken line | `read(name, tree, a)` fills a tree | a function returns its results or an error (SPEC §9.1): the tree has the lines before the broken one |
| the trees are left to the collector | each file has an arena, with every tree that was cut from it; what is counted is in a second one, for the whole run | the memory of one recording goes before the next is read |
| `errors.NewErr(TagUsage, err)`, and the error is printed with its text | the tags `Usage`, `OpenFailed` and `WriteFailed`, whose metadata `why` has the text; `explain` writes it | the message of an error is a constant (SPEC §9.2) |
| `-where KEY=VALUE` with a list or an object | `canonical` compares the JSON of both | a leaf gives such a value as its JSON (`std/destiny/rawvalue.vare`) |

What it prints is what the library's command prints, but for this:

- **A whole number is written with its digits**: `big=1152921504606846976`, where Go reads every number as a `float64` and prints `1.152921504606847e+18`. So with `-by`, which also writes a small number as JSON does, `1e-7` for Go's `1e-07`.
- **A list, an object and null** of a recording of the Go package are printed as JSON, `ids=[4,5] seen=null`, where Go prints `ids=[4 5] seen=<nil>`.
- **What is wrong with a recording** (on the standard error output) has the number of the line and the words of `destiny.Tree.Load`. A packed file with a wrong header is named.

The first two are what `std/destiny` does with such values since step 10.7 (`testdata/vtest/10.7-compat/PORT.md`).

`-where KEY=VALUE` with a list also keeps a leaf whose value is the string with the same JSON as its text: the two look the same to the command.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `TagUsage` | `parse.Usage` | `why` for a mistake in the flags; `where`, `during` |
| `flag.ErrHelp` | `flag.FlagSet.Parse.Help`, which `run` answers with the usage | |
| `TagOpenFailed` | `read.OpenFailed` | `name`, `why` |
| `TagWriteFailed` | `run.WriteFailed` | `why` |
| `destiny.TagLoadDecodeFailed` | `destiny.Tree.Load.LoadDecodeFailed`, after what could be read was printed | `line`, `why` |

The exit code is 1 for each of them.

## SIMD

- `byCount` sorts the names that were counted, and compares them as strings. Everything else that reads many bytes is in `destiny` and `compress/gzip`, and is listed there.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `main_test.go` | 5 | 5 | |

The tests make the recordings that they read. 3 tests are added: `TestExplain` (what is printed for each kind of mistake), `TestTheValuesOfARecording` (values that only a recording of the Go package has) and `TestUnfinished` (a packed file that was flushed and never closed, and one that is cut).

Step 19.15 compared the command with the one of the Go package on 7,371 command lines: five recordings (three of the Go package, the one of `examples/outcomes` and the one of `testdata/run/10.7-recording`), every flag, several files, packed, flushed, cut and broken files, and wrong flags. They differ in what is listed above and in nothing else.
