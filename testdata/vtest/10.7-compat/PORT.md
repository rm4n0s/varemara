# Recordings of the Go package, read here

Step 10.7 asks that Varemara and the Go package `github.com/rm4n0s/destiny` v0.6.2 read each other's recordings, and step 10.8 adds the tape to them. This directory is the first half; `internal/destinycompat` is the test in Go that holds both halves to the Go package itself.

| File | What it is |
|---|---|
| `go-game.destiny` | a recording of the game of the library's tests: five frames, dumped after the second and at the end (two lines, ten leaves) |
| `go-zoo.destiny` | a recording with what else a file can hold: names that `Branch` gave, one with `&`, `<` and `>`, a function literal, and metadata of every kind, a struct, a list, `nil`, a `float32`, an `int64` above 2^53 and strings with quotes, a tab and a letter that is not ASCII (one line, seven leaves) |
| `go-walk.destiny` | a recording with a tape (step 10.8): a walk of two rounds, each begun with `Start`, two ticks before the first of them, the input of every tick, equal inputs stored once, a list in two of them, a seed above 2^53 and a level with quotes and `<`; dumped in the middle of the first round and at the end (two lines, 19 leaves, three takes) |
| `recordings_test.vare` | the three files as constants: a test in Varemara has no file to open before step 11.12 |
| `compat_test.vare` | the tests |

The first four are **made by the Go package** and committed: `go run . make ../../../testdata/vtest/10.7-compat` in `internal/destinycompat/gen` writes them, with `reference/destiny` in place. Do not edit them. The Go package is BSD 3-Clause (`third_party/destiny/LICENSE`); the recordings are its output for a program of this repository.

## What is checked

- `report` in `compat_test.vare` writes what a tree answers in the form in which `gen read` writes it for the Go package: the number of leaves, the next tick, the routes with their counts, the tags, the values under every key, every leaf with its tick and route, and the drawing.
- `TestLoad_AGameOfTheGoPackage`: the answers for `go-game.destiny` are those of the Go package to the letter (`internal/destinycompat/testdata/go-game.txt`), and stay so after the tree is written with `Dump` and read again.
- `TestLoad_AZooOfTheGoPackage`: the answers for `go-zoo.destiny` are those of the Go package but for three lines (below); `Find`, `Where` and the getters of a leaf give what the recording holds; and `Dump` writes the loaded tree back byte for byte.
- `TestLoad_AWalkOfTheGoPackage`: the answers for `go-walk.destiny` are those of the Go package to the letter, the takes with their start values and the input of every tick included (`internal/destinycompat/testdata/go-walk.txt`); a start value and an input are read into the types of the game; and the tree answers the same after `Dump` wrote it, tape and all, and `Load` read it again.
- `TestRecordings` of `internal/destinycompat` (Go, skipped when `reference/destiny` is not there) makes the recordings again and compares them with these files; compares what `gen read` prints with the text that the tests here expect; and has the Go package load `testdata/run/10.7-recording/want.txt`, the recording that a Varemara program writes, and answer for it (`internal/destinycompat/testdata/varemara.txt`). For the tape it does the same with `testdata/run/10.8-tape/want.txt`, the walk of `go-walk.destiny` written in Varemara (`varemara-tape.txt`): the takes, the start values and the inputs that the Go package reads from it are, line for line, those of its own recording. The members `"Starts"` and `"Inputs"` of the two recordings are the same bytes.

## Where the two differ

Three lines of the 43 that the Go package answers for `go-zoo.destiny`:

| The Go package | Here | Why |
|---|---|---|
| `by big: 1 1.152921504606847e+18` | `by big: 1 1152921504606846976` | a whole number of a recording is an integer here, and is counted as its digits; the Go package reads every number as a `float64` and counts it in the form `%g` |
| `by small: 1 1e-07` | `by small: 1 1e-7` | `CountsBy` writes a number as JSON has it (step 10.5), which is what the library's comment says; its code uses `%g` |
| `[Escaped] big=1.152921504606847e+18 … ids=[4 5] … seen=<nil> …` | `[Escaped] big=1152921504606846976 … ids=[4,5] … seen=null …` | the drawing writes the integer, and a value that metadata cannot hold as the JSON that it is kept as; the Go package prints its map, slice and nil with `%v` |

`go-game.destiny` is not written back byte for byte, since the Go package writes a path once for each of its handles (`Here`), and a tree here holds equal steps once. Its answers are the same.
