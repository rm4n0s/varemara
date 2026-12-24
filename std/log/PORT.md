# `log`, ported

Source: Go 1.27.3, `reference/go/src/log/log.go` and `log_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`. The line of JSON for an error, `ErrorJson` and its test come from `github.com/rm4n0s/errors` v0.3.2 (`errors.go`, `utils.go`, `README.md`), and `matchRoute` from `github.com/rm4n0s/destiny` v0.6.2 (`utils.go`), see `NOTICE`.

All of Go's package is here (`log.vare`), and errors as lines of JSON, which Go does not have (`error.vare`).

`go run ./cmd/portcheck log` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(out io.Writer, prefix string, flag int) *Logger` | `func New(out io.Writer, prefix string, flag int, a mem.Allocator = context.allocator) *Logger` | new memory; `var l log.Logger` with `l.SetOutput(w)` needs none |
| `func Output(calldepth int, s string) error`, `(*Logger).Output` | `func Output(calldepth int, s string) cant` | the error of the writer passes through untouched |
| `calldepth` is how far out `runtime.Caller` looks | 1 is the caller of `Output`; any other number gives `???:0` | a function is told the line of its own call (`//vare:caller`, SPEC §4.5), and the lines further out are not known. A program that wraps the logger asks for its own place and calls `OutputAt` |
| the line of a call through a function value or an interface | `???:0` | the same directive: such a call tells nothing |
| `Panic`, `Panicln` and `Panicf` can be recovered, and run the deferred calls | the panic ends the program | SPEC §4.4; the text is made in `context.temp` |
| the prefix is an `atomic.Pointer[string]` | a string under a mutex | the same for the caller; a Logger keeps the string that it was given, not a copy, so it must live as long |
| the buffers are in a `sync.Pool` | an array of 512 bytes of the function, then `context.temp` | no collector, as in `fmt` |
| `log/internal.DefaultOutput`, which `log` sets in a function `init` | `(*Logger).OutputAt` | `log/slog` writes to the default Logger with it. The port was written before `init` functions existed (SPEC §24.2) and stays as it is |
| a writer finds the place of the call on the stack | the writer of a Logger that satisfies `SiteWriter` of `log/internal` is told the place with the line | the bridge from `log` to `log/slog` needs it (`slog.SetDefault`, `slog.NewLogLogger`) |

## Not from Go

| What | Meaning |
|---|---|
| `func Error(msg string, err error)`, `func (l *Logger) Error(msg string, err error)` | one line of JSON: `time` (RFC 3339 with nanoseconds, local time), `level` (`ERROR`), `msg` and `err`, the keys of Go's `slog.JSONHandler`. `err` has the keys of the package `errors`: `Tag`, `Message`, `Route`, `Metadata` (when there is any, in the order of the `fail` statement) and `StackFrames`, from the function that failed outwards. The route is the one that the function which calls `Error` reads. The line has neither prefix nor header. A nil error is `null` |
| `func (l *Logger) OutputAt(file string, line int, s string) cant` | `Output` with a place that the program knows; `""` is a place that is not known. It fails with what the destination fails with |
| `func AppendError(b [dynamic]byte, err error, scratch mem.Allocator = context.temp) [dynamic]byte` | the object of `err` alone, for a handler of `log/slog` or any line of JSON that a program puts together |
| `type ErrorJson struct`, `type StackFrame struct` | what `json.Unmarshal` reads the value of `err` into; `json.Free` gives its memory back |
| `(*ErrorJson).Route(a)`, `HasRoute(r)` | the route built from the `StackFrames`, and the match of SPEC §8.5 |
| `(*ErrorJson).Int`, `Float`, `Bool`, `String(key, a)` | the metadata, as `err.Int(key)` and the others read it. `Metadata` is a `map[string]json.RawMessage` where the Go package has `map[string]any`: `encoding/json` reads nothing into an `any` (its `PORT.md`) |

`OriginalErr` of the Go package is not there: an error is not wrapped (SPEC P6). A tag in the metadata is logged as its full name, a NaN and an infinity as a string.

## Left out

Nothing that Go exports.

## Errors and their tags

The package makes no errors. `Output` fails with what the `Write` of its destination fails with; the `Print` family and `Error` drop it, as Go does.

## Memory

- `New(out, prefix, flag, a)` allocates the Logger, which the caller frees with `free(l, a)`.
- `Prefix` (the function and the method `Logger.Prefix`) does not allocate: it returns the string that `SetPrefix` got.
- `(*ErrorJson).Route(a)` and `(*ErrorJson).String(key, a)` allocate one block of `a`, freed with `strings.Free`.
- The `Print` and `Fatal` families, `Output` and `Error` give nothing back: a line is made on the stack, and in `context.temp` when it is longer than 512 bytes (1024 for `Error`), which gets it back when the line is written (`TestLongLinesGiveTheirMemoryBack`). `HasRoute` uses `context.temp` too. A Logger whose output is `io.Discard` takes nothing at all.

## SIMD

- `jsonwire.AppendPlain` looks at every byte for one to escape: listed with `internal/jsonwire`.
- `formatHeader` writes a few digits; no vectors.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `log_test.go` | 10 | 9 | `TestCallDepth` starts a new process for each of its 14 cases: six programs `testdata/run/11.20-fatal` to `11.20-panicln` (three through `Default()`) and `TestCaller` have them; the benchmarks |
| `example_test.go` | | | examples |

There is no `regexp` yet: the patterns of `TestAll` are matched by a function of the test. Added in `error_test.vare` (8 tests): the line of every way of writing, a writer that fails with its route, the line of an error byte for byte, the replay of a logged failure (`TestReproduceIssue482` of the README of `errors`), the readers of the metadata, the frames of a function literal, a line with a place that the program gives (`OutputAt`, `AppendError`), the match of a route. 17 tests in all; they run under the tracking allocator, and under the thread sanitizer.
