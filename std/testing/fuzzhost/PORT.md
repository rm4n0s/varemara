# `testing/fuzzhost`, written for Varemara

Source: none to port from; written for Varemara (SPEC §25.4, step 42.11) after Go 1.27.3: the format of the files of inputs of `src/internal/fuzz/encoding.go` (`reference/go/src/internal/fuzz`), Copyright (c) 2009 The Go Authors, BSD 3-Clause, see `third_party/go/LICENSE`. No code of that file is copied: Go reads a file with `go/parser` and `go/ast`, which a library without the front end of Go does not have, and writes the values with `fmt`; here a line is read and written by the functions of `strconv`.

The package is what the fuzz functions of a test program need of the library, which `testing` cannot import (`testing` is imported by the tests of every package, and `reflect` and `os` import packages that those tests test). The function `main` that `varemara test` writes for a package that has a fuzz function imports it and gives `Host()` to `testing.SetFuzzers`; `tools/fuzz` imports `Marshal` and `Unmarshal` for the files that it writes and reads.

`go run ./cmd/portcheck testing/fuzzhost` prints nothing.

## What it does

- `Marshal(args, a)` writes the file of an input: the line `go test fuzz v1` and a line for each argument, `[]byte("a\x00")`, `string("b")`, `bool(true)`, `int(-3)` (and `int8` to `int64`, `uint` to `uint64`), `byte('c')` for a `uint8`, `rune('x')` for an `int32` that is a character (any other as `int32(n)`), `float64(1.5)` and `float32(2.5)`; a NaN that is not the one of `math.NaN()` is `math.Float64frombits(0x...)` (`math.Float32frombits` for a `float32`), so that its bits stay.
- `Unmarshal(data, a)` reads such a file, with Go's own files too: the lines may end with `\r\n`, an integer may be in the base of its literal (`0x1f`, `0b101`, `0o17`, a character), a float may be an integer, `+Inf`, `-Inf` or `NaN`, and the text of what is wrong is the text of Go's (`unknown encoding version: ...`, `must include version and at least one value`, `cannot unmarshal empty string`, `malformed line ...`).
- `Call(ff, t, args)` calls the function of `f.Fuzz`, whatever the types of its arguments are, with `reflect`; `Host()` is what `testing` is given: the kinds of the arguments of a function (or the text of what is wrong with it), `Call`, `Marshal`, `Unmarshal` and `corpusFiles` (the files of a directory, by name, with the names that start with `.` and the directories left out).

## Changed

| Go | Here | Why |
|---|---|---|
| `internal/fuzz.marshalCorpusFile(vals ...any) []byte`, `unmarshalCorpusFile(b []byte) ([]any, error)` | `Marshal(args []testing.FuzzValue, a)`, `Unmarshal(data, a) ([]testing.FuzzValue, string)` | the values are `testing.FuzzValue`, which carry their kind (no `any` that is then switched on); the allocator is the last parameter (SPEC §17.1); the text of what is wrong is the second result because `fail` has a constant message and the text is the metadata of the caller |
| the values are read with `go/parser`, and a line is any expression of Go that has a value of the type | a line is `type(literal)` read by `strconv` | the front end of Go is not part of the library that every test program has; the files that `go test -fuzz` writes are all of this form |
| `testing.(*F).Fuzz` checks the types with `reflect` in `testing` | `kindsOf` of this package, called through `testing.FuzzHost` | `testing` cannot import `reflect` |
| `internal/fuzz.ReadCorpus(dir, types) ([]CorpusEntry, error)` | `corpusFiles(dir) (files, wrong)`, called through `testing.FuzzHost`: a directory or a file that cannot be read has the text of Go's error, and the fuzz test fails with it before it runs an input. A file whose name starts with a dot is left out, which Go reads as an input (QUESTIONS 2103) | the text in the place of an error, as `Unmarshal` has it: `testing` cannot import `os`; a file with a dot in front is one that an editor or the system left there |

## Left out

| What | Why |
|---|---|
| a line that is an expression of Go but not a conversion of a literal (`[]byte("a" + "b")`, `int(1+2)`) | the files that are written by `go test -fuzz` are not like that, and reading them would need Go's parser; `Unmarshal` says `malformed line` |
| the corpus of `GOCACHE` and the files under `testdata/fuzz` of other packages | `varemara test -fuzz` keeps only what it writes under `testdata/fuzz/<Name>` (QUESTIONS 717) |

## Errors and their tags

None: `Unmarshal` says what is wrong with a file in its second result, which the tool and the test of the package put in their reports, and `Call` calls `t.Fatalf` when `reflect` cannot call the function. Memory that runs out is the panic `out of memory`, as everywhere in the library.

## Memory

`Marshal` and `Unmarshal` take the allocator `a`: the file is one block of it, and the bytes of the values of an `Unmarshal` are blocks of it too, which the caller frees by freeing the arena (`tools/fuzz` frees the arena of a run; the worker, the arena of an input). The functions of `Host()` make their memory in `context.temp`, which `testing` frees after the test. `TestHost` and the other tests of this package run under the tracking allocator of the framework without a leak.

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: none has a version. `Marshal`, `Unmarshal` and `parseValue` go over the lines of one file of a few lines and over the bytes of one argument to quote or unquote them, a character at a time, and the files of a corpus are small (their length is the length of an input of a fuzz function, tens of bytes); `corpusFiles` goes over the entries of a directory, one system call at a time. No row of a table is added; nothing was deleted for being slower (`docs/SIMD.md`, "Step 42.11: without a version").

## Tests

| Test | What it holds |
|---|---|
| `TestMarshal`, `TestUnmarshal` | every kind of argument written and read back, with the literal forms of Go (`rune`, `byte`, hexadecimal, an integer for a float) |
| `TestGoFiles` | files as Go writes them, among them one that has a `\r\n` end of line, a NaN with its own bits and the escapes of a string |
| `TestUnmarshalErrors` | an empty file, a file with the version only, another version, a line that is no value, a wrong literal, a value out of the range of the type, and the other wrong literals |
| `TestKinds` | the kinds of the arguments of a function, and the text for a function that is not usable (not a function, no `*testing.T` or no argument after it, a result, a variadic one, a type of its own, a struct, a slice of strings) |
| `TestCall` | the call of a function with several kinds of arguments, and what `t.Fatalf` does through it |
| `TestCorpusFiles`, `TestHost` | the files of a directory (a hidden file and a directory left out, none for a directory that is not there) and `Host()` as a whole |

## Mutation runs

Each run changes one line of `corpus.vare` or `host.vare` (an operator, a condition, the deletion of a statement), tests the package (`varemara test std/testing/fuzzhost`), and says whether a test failed; every mutant runs in a process group of its own under `timeout -k 10`, in a copy of the tree.

- First run, all 149 candidate lines: 18 do not compile, 107 were stopped by a test, **24 survived**. The survivors asked for tests (`TestNaNs`, `TestMoreForms`, `TestEveryKind`, `TestCorpusFilesOthers`) and for one repair: **a character literal of two characters (`byte('ab')`, `rune('ab')`) was read as its first character**, where Go refuses it; `Unmarshal` now says `malformed character literal, more than one character` (`TestMoreForms` fails without the line `if tail != ""` of `parseValue`, and passes with it).
- After the tests: **2 survivors**, `corpus.vare:130` and `host.vare:138` (`1 + len(...)` in the first size of a list: the size of a block and nothing else). **Neither was shown equivalent by a program**, so neither is called proven.

