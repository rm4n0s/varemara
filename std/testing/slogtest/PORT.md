# `testing/slogtest`, ported

Source: Go 1.27.3, `reference/go/src/testing/slogtest/` (`slogtest.go`, `run_test.go`), and the test `reference/go/src/log/slog/slogtest_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

The test of a `slog.Handler`: 17 log calls, and what the output of each must have. All of Go's package is here.

`go run ./cmd/portcheck testing/slogtest` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func TestHandler(h slog.Handler, results func() []map[string]any) error` | `func TestHandler(h slog.Handler, results func() []map[string]any) cant ResultCount, Misbehavior` | one error for all problems: there is no `errors.Join` (SPEC §9.7) |
| `Run` leaves the handlers to the collector | it frees each handler of `newHandler` with its `Free` | |
| a check is a function made of other functions | a check is a struct: the groups, the key, the value that is wanted | a function literal that uses variables does not outlive the function that made it |
| a problem ends with the file and the line of the case in this package | it has the sentence alone, which is different for each case | `runtime.Caller` tells a function where it was called, and the table is constant data |
| the case `empty-PC` | `empty-Site` | a record has a `Site` in place of a program counter |

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| "got %d results, want %d" | the tag `ResultCount` of `TestHandler` | `got`, `want` |
| the joined errors, one for each problem | the tag `Misbehavior` of `TestHandler` | `problems`, a line for each, and `count` |

## Memory

- `TestHandler` and `Run` call `With` and `WithGroup` with `context.temp`, and do not free what those return. So a `WithAttrs` that takes memory of another allocator than the one it is given is a leak in the test.
- The maps of `results` and of `result` are read and not freed: they are the caller's.

## SIMD

Nothing: the package compares short strings.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `run_test.go` | 1 | 1 | |
| `log/slog/slogtest_test.go` | 1 | 1 | `parseText` writes the line of the text handler as JSON and reads that, where Go builds the maps: a string in a map of `any` would have to be memory of its own |
| `example_test.go` | | | an example |

Added: `TestBadHandler`, with the route and the metadata of both tags and the text of each kind of problem. 3 tests in all.
