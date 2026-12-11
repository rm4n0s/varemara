# `path`, ported

Source: Go 1.27.3, `reference/go/src/path` (`path.go`, `match.go`, and the tests `path_test.go`, `match_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package works on paths that are separated by slashes, such as the paths of URLs: `Clean`, `Split`, `Join`, `Ext`, `Base`, `Dir`, `IsAbs`, and `Match` with the patterns of a shell. All of Go's package is here. Its one error variable is a tag.

`go run ./cmd/portcheck path` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Clean(path string) string` | `func Clean(path string, a mem.Allocator = context.allocator) string` | new memory, in every case: Go returns its argument, or a part of it, when the path is clean already |
| `func Join(elem ...string) string` | `func Join(elem ...string) string`, with the memory of `context.allocator`, and `func JoinIn(a mem.Allocator, elem ...string) string` | a function with a `...` parameter has no default value (`std/README.md`, convention 2) |
| `func Dir(path string) string` | `func Dir(path string, a mem.Allocator = context.allocator) string` | new memory: it is `Clean` of the directory |
| `func Match(pattern, name string) (matched bool, err error)` | `func Match(pattern, name string) (matched bool) cant BadPattern` | the error is a tag |

- *`lazybuf`, the buffer of `Clean`, has its allocator*, and its `string` returns new memory in both cases: the buffer itself when one was made (the string starts where the block starts, which is what frees it), or a copy of the start of the path. A buffer that ends empty (`./a/..`, which is `.`) is freed.
- *`Join` gathers the elements in a `strings.Builder`* of the same allocator, cleans what it holds and frees it; Go appends to a slice of bytes.
- *`matchChunk` and `getEsc` return a bool `bad`* where Go's return `ErrBadPattern`: an error is memory, and the two are helpers that `Match` asks many times. `Match` fails with its tag when one of them says `bad`.

## Left out

| What | Why |
|---|---|
| `ErrBadPattern` | it is the tag `BadPattern` of `Match` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrBadPattern`, "syntax error in pattern" | the tag `BadPattern` of `Match`, with the same message | `pattern`, the whole pattern |

## Memory

- `Clean(path, a)` allocates: the path is one block of `a`, also when it is equal to the argument, which the caller frees with `strings.Free(path, a)`.
- `Join(elem...)` allocates from `context.allocator`, and `JoinIn(a, elem...)` from `a`: the path is one block, which the caller frees with `strings.Free`. When all the elements are empty the path is "" and no memory. What it joins before it cleans is a second block of the same allocator, freed before it returns.
- `Dir(path, a)` allocates: the path is one block of `a`, which the caller frees with `strings.Free(dir, a)`.
- `Split` does not allocate: the two strings are parts of the path.
- `Ext` does not allocate: the extension is a part of the path.
- `Base` does not allocate: the element is a part of the path, or one of the constants "." and "/".
- `Match` allocates only when it fails: the error, with a copy of the pattern, which is freed with its variable.

## SIMD

- `Split` and `Base` look for the last slash with `bytealg.LastIndexByteString`, and `Match` for a slash in the rest of the name with `bytealg.IndexByteString`: the two are in the list of `internal/bytealg`.
- `Clean` reads the path byte by byte and decides at each; `Ext` walks back to the last dot. A path is short, and neither is a loop that vectors would help.

Go has no assembly for the package.

## Tests

9 tests: the 8 of `path_test.go` and the one of `match_test.go`.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `path_test.go` | 8 | 8 | the benchmark `BenchmarkJoin` |
| `match_test.go` | 1 | 1 | the benchmark `BenchmarkMatch` |
| `example_test.go` | 8 examples | | their cases are lines of the program `testdata/run/11.16-path` |

- `TestCleanMallocs` asks in Go that `Clean` of a clean path allocates nothing. Here it asks for what the comment of `Clean` says: one block for every call, counted with `mem.NewFailing(-1)`, which the test frees.
- `TestJoin` calls `JoinIn` with the temporary allocator and `Join`, whose path it frees.
- `TestMatch` asserts the tag by its route, which `varemara test` asks for, and the metadata `pattern`.

The tests run under the tracking allocator: no leak. The program `testdata/run/11.16-path` prints what the same program prints in Go, for this package and for `path/filepath`.
