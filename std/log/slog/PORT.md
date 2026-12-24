# `log/slog`, ported

Source: Go 1.27.3, `reference/go/src/log/slog/` (`attr.go`, `doc.go`, `handler.go`, `json_handler.go`, `level.go`, `logger.go`, `multi_handler.go`, `record.go`, `text_handler.go`, `value.go` and their tests; `internal/buffer` and `internal/ignorepc.go` were read), BSD 3-Clause, see `third_party/go/LICENSE`. An error as the value of an attribute follows `LogValue` of `github.com/rm4n0s/errors` v0.3.2 (`errors.go`), and `TestLogValue_ReplaysAsErrorJson` is ported from its `tests/path_test.go`, MIT, see `NOTICE`.

All of Go's package is here. The methods and functions with `Context` in their names are merged with the ones without (SPEC P33). The test of a handler that a program writes is `testing/slogtest`.

`go run ./cmd/portcheck log/slog` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `Enabled(context.Context, Level) bool`, `Handle(context.Context, Record) error` of `Handler` | `Enabled(level Level) bool`, `Handle(r Record) cant` | the context is the implicit one (SPEC P33), and the tags of `Handle` are those of the handler |
| `WithAttrs(attrs []Attr) Handler`, `WithGroup(name string) Handler` of `Handler` | `WithAttrs(attrs []Attr, a mem.Allocator = context.allocator) Handler`, `WithGroup(name string, a mem.Allocator = context.allocator) Handler` | new memory. The slice stays the caller's: in Go the handler owns it |
| | `Free()` of `Handler` | gives a handler back ("Who owns what", below) |
| `func New(h Handler) *Logger` | `func New(h Handler, a mem.Allocator = context.allocator) *Logger` | new memory |
| `func (l *Logger) With(args ...any) *Logger`, `func With(args ...any) *Logger` | the same, with memory of `context.allocator`; `func (l *Logger) WithIn(a mem.Allocator, args ...any) *Logger` | a function with `...` has no default values. Without arguments it is a new `Logger` with the same handler, and not the receiver, so that each is freed in the same way |
| `func (l *Logger) WithGroup(name string) *Logger` | `func (l *Logger) WithGroup(name string, a mem.Allocator = context.allocator) *Logger` | new memory. With an empty name as `With` without arguments |
| `func (l *Logger) Log(ctx context.Context, level Level, msg string, args ...any)`, `LogAttrs`, `Enabled`, and the functions | the same without `ctx` | SPEC P33 |
| `func NewTextHandler(w io.Writer, opts *HandlerOptions) *TextHandler`, `NewJSONHandler` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func NewMultiHandler(handlers ...Handler) *MultiHandler` | the same, and `func NewMultiHandlerIn(a mem.Allocator, handlers ...Handler) *MultiHandler` | new memory |
| `(*MultiHandler).Handle` joins the errors | it fails with the first of them, after all handlers were called; the others are freed | there is no `errors.Join` (SPEC §9.7) |
| `func NewLogLogger(h Handler, level Level) *log.Logger` | the same with `a mem.Allocator = context.allocator` | one block, freed with `free(l, a)` as the one of `log.New` |
| `PC uintptr` of `Record` | `Site Site` | `type Site struct { Func *runtime.FuncDesc; File string; Line int }`: a program counter says nothing here. A call knows its file and its line (`//vare:caller`, SPEC §4.5), and the route knows the function (`runtime.CallerFunc`). A call through a function value has no file and no line |
| `func NewRecord(t time.Time, level Level, msg string, pc uintptr) Record` | `func NewRecord(t time.Time, level Level, msg string, site Site = Site{}, a mem.Allocator = context.temp) Record` | the place, and where the Attrs after the fifth go |
| `func (r Record) Clone() Record` | `func (r Record) Clone(a mem.Allocator = context.temp) Record` | the same |
| `func (r Record) Source() *Source` | `func (r Record) Source(a mem.Allocator = context.temp) *Source` | new memory |
| `func (v Value) Any() any` | `func (v Value) Any(a mem.Allocator = context.temp) any` | an interface holds the address of a value that is no pointer: a number, a string, a time and a group are copied to a block of `a` |
| `func (v Value) String() string`, `Attr.String`, `Level.String`, `(*LevelVar).String` | the same with `a mem.Allocator = context.allocator` | new memory. Go gives the string itself for a `Value` of kind `String`; here it is a copy, so that every result is freed |
| | `func (v Value) AppendString(b [dynamic]byte) [dynamic]byte`, `func (l Level) AppendString(b [dynamic]byte) [dynamic]byte` | the same text without a string in between, as `time.Duration` has it. A handler of a program writes a `Value` with it |
| | `func GroupValueIn(a mem.Allocator, as ...Attr) Value` | the list in memory of `a` |
| `MarshalJSON`, `MarshalText`, `AppendText`, `UnmarshalJSON`, `UnmarshalText` of `Level` and `LevelVar` | with the allocators and the dynamic array of `encoding` | its interfaces |
| a `Value` of a time that an `int64` of nanoseconds does not reach holds the `time.Time` | it has the time in units of 100 ns | no memory. A time before 1678 or after 2262 loses what is below 100 ns. One that is more than 29000 years from 1970, which that unit does not reach, is kept in seconds |
| `Resolve` gives an `error` when `LogValue` is called too often | a string with the same text | an error is made by `fail` only (SPEC §9.2) |
| `Handle` recovers from a panic of `LogValue`, `MarshalText`, `String` and the others, and writes it | the panic ends the program | SPEC §4.4. The common case in Go, a method that does not expect a nil pointer, is looked for: the text is `<nil>` (Go's text for it) and the JSON `null`, and the method is not called. This holds for `AppendText`, `MarshalText` and `MarshalJSON`; `LogValue` of a nil pointer is called |
| an `error` is written with its `Error` method | see "An error as a value" | |
| a byte of a string that is no UTF-8: the JSON handler of Go 1.27.3 as it is installed writes the character U+FFFD itself | it writes the six characters `\ufffd`, which are the same string in JSON | the handler is Go's without `goexperiment.jsonv2`, as `encoding/json` is here (`docs/QUESTIONS.md` 135) |
| a `MarshalJSON` that fails is `!ERROR:json: error calling MarshalJSON for type T: text` | `!ERROR:text` | `encoding/json` passes the error on as it is (its `PORT.md`) |
| a group of which `ReplaceAttr` leaves nothing stays open when other attributes follow it: the text has `g.b=2` for a `b` outside of `g`, and the JSON `{"x":1"b":2}` | the group is closed | a mistake of Go 1.27.3 (`handleState.appendAttr` goes back in the buffer, but not in the prefix, the groups and the separator) |
| `SetDefault` gives the default Logger of `log` a new writer each time | it has one writer, a variable of the package, and stores the Logger in it | no memory that nobody could free |
| the default Logger is made in a function `init` | `Default` returns a variable of the package until `SetDefault` was called | the port was written before `init` functions existed (SPEC §24.2) and stays as it is |
| `Attr`, `Record` and the others are safe to keep | see "Who owns what" | no collector |

## Who owns what

- **An `Attr` and a `Value` own nothing.** The strings are the ones that they were given. A number, a bool, a duration and a time are in the `Value` itself, which has 24 bytes as in Go. A value of kind `Any` is the interface that it was given: for a pointer and an error that is the value, and for anything else the address of a variable of the function that wrote it (SPEC §5.1). Such a `Value` is good for a log call.
- **The list of a group** (`Group`, `GroupAttrs`, `GroupValue`, and a `[]Attr` in `AnyValue`) is a copy in `context.temp`, so that a method `LogValue` can return it; Go shares the slice. `GroupValueIn(a, ...)` is for one that lives longer.
- **A `Record`** has five Attrs in itself. The list of the others is memory of the allocator of `NewRecord`, and is never freed by the `Record`: several copies may have it. In a log call that is an array of the call with room for 12 more, then `context.temp`.
- **A handler that `WithAttrs` or `WithGroup` made** has copies of the strings that it needs, in memory of `a`, and its `Free` gives them back. It shares the writer and the mutex of the handler that `NewTextHandler` or `NewJSONHandler` returned, which is therefore freed last. A handler that wraps another one frees what the `WithAttrs` or the `WithGroup` of the inner one returned to it, and not what it was given.
- **A `Logger` of `New`** does not own its handler: `l.Free()` gives the `Logger` back. One of `With` and `WithGroup` owns the handler that was made for it, and frees both. The handler of `Default` before `SetDefault` is no memory, and `Free` of it does nothing.
- **`SetDefault(l)`** keeps `l`, which stays the caller's.
- **`HandlerOptions`** are copied. A `Level` in the field `Level` is copied into the handler, since the interface holds its address; anything else there is a pointer. A function literal in `ReplaceAttr` lives as long as what it uses.

## An error as a value

An attribute with an `error` is written so by the handlers of this package, also in a group, in `With`, and as what a `LogValue` gives:

- `JSONHandler`: the object of `log.ErrorJson` (`Tag`, `Message`, `Route`, `Metadata`, `StackFrames`), through `log.AppendError`, so that it is the one of `log.Error`. `json.Unmarshal` reads it back, and a test replays the failure.
- `TextHandler`, and the default handler: the route, `: ` and the message, as `println` writes an error: `err="pay->Account.Withdraw.NotEnough: the balance is too low"`. The `LogValue` of the package `errors` is a group, which the text handler would write as `err.Tag=... err.Message=... err.Route=... err.StackFrames=...`.
- The route is the one that the function which logs reads (SPEC §8.5).
- A variable of the type `error` without an error is `null` and `<nil>`.
- An error inside of a struct, a slice or a map is what `encoding/json` and `fmt` make of it.

A handler of a program looks at an error with a type switch or with `err, ok := v.Any().(error)`. The function that logs holds the error: what the handler keeps is `err.Clone()` (SPEC §9.6).

## Handlers of a program

- A handler runs on the thread of the log call with its implicit context. `runtime.CaptureRoute(a, 3)`, or `here()`, gives the route of the function that logs; `Logger.Info`, `Logger.log` and `Handle` are the last three steps of it. The program `testdata/run/23.1-slog` has such a handler.
- **A handler reads `context.cancel`** where Go's reads the `context.Context` that `Handle` gets: a `Logger` hands its context on as it is (`TestHandlerSeesCancel`).
- `context.temp` is another one while a handler of this package puts a line together: an array of 1024 bytes, then the one of the caller. So what `LogValue` and `ReplaceAttr` make for the line takes no memory of the program. They must not keep it. The `Write` of the destination has the `context.temp` of the caller.
- A handler that keeps Attrs copies them: Go's handlers may keep the slice of `WithAttrs`.

## Left out

| What | Why |
|---|---|
| `DebugContext`, `InfoContext`, `WarnContext`, `ErrorContext`, and the methods `Logger.DebugContext`, `Logger.InfoContext`, `Logger.WarnContext`, `Logger.ErrorContext` | merged with `Debug`, `Info`, `Warn` and `Error` (SPEC P33) |
| `internal/buffer`, `internal.IgnorePC` | a buffer is an array of the function; there is no program counter |
| `internal/benchmarks` | not part of the step; benchmarks come with step 25.1 |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| the error "slog: level string %q: unknown name" of `Level.UnmarshalJSON`, `Level.UnmarshalText` and `LevelVar.UnmarshalText` | the tag `UnknownName` of the method `Level.parse`, which they all call | `level` |
| the same for a bad number after the name | `Syntax` and `Range` of `strconv.Atoi`, passed on | `fn`, `num` |

`Handle` fails with what the `Write` of the destination fails with. The methods of a `Logger` drop that, as in Go.

## Memory

- A log call that the level switches off takes no memory, and one that is written takes none for an ordinary line: up to 17 Attrs, a line of 1024 bytes, and 1024 bytes for what the line needs beside itself. What is longer takes memory of `context.temp`, and gives the line back when it is written (`TestLongLinesGiveTheirMemoryBack`). `TestAlloc`, `TestLineAllocs`, `TestTextHandlerAlloc` and `TestJSONAllocs` count the blocks of both allocators. The arguments are worked out by the caller before the level is looked at: a `Group` among them takes its list of `context.temp` in any case.
- The first line of a program reads the local time zone (`time.Now`), which takes memory once.
- A value with a method `MarshalJSON` of its own takes 10 KB of `context.temp`, which `encoding/json` needs to check what the method returned. A `Level` is written without it.
- `New`, `Logger.With`, `WithIn`, `Logger.WithGroup`, `NewTextHandler`, `NewJSONHandler`, `NewMultiHandler`, and `WithAttrs` and `WithGroup` of the handlers: given back with `Free`. `NewLogLogger`: with `free(l, a)`.
- `Value.String`, `Attr.String`, `Level.String`, `LevelVar.String`: with `strings.Free(s, a)`. `MarshalJSON`, `MarshalText`: with `free(data, a)`. `Record.Source`: with `free(s, a)`, the name of the function is in the same block. `Value.Any`: meant for `context.temp`.
- `Kind.String` does not allocate: it returns a constant.
- `Value.Group` does not allocate: it returns a view of the list.

## SIMD

- `needsQuoting` looks at every byte of every key and string of the text handler for one that needs quotes: from 64 bytes on, the blocks of 16 at the start that are plain ASCII are passed at once (`simd.vare`, step 25.10); Go's loop reads the rest. `simd_test.vare` compares the two; the numbers are in `docs/SIMD.md`.
- `jsonwire.AppendPlain`, the escapes of a JSON string: listed with `internal/jsonwire`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `attr_test.go` | 1 | 1 | the benchmark |
| `handler_test.go` | 9 | 9 | the benchmarks |
| `json_handler_test.go` | 5 | 5 | the benchmarks; the case of an error with a `MarshalJSON`, since an error has no methods of the program |
| `level_test.go` | 12 | 12 | the benchmark |
| `logger_test.go` | 15 | 14 | `TestPanics`: there is no `recover` (SPEC §4.4). Its nil pointers are cases of `TestTextHandler` and `TestJSONAppendAttrValueSpecial`. The benchmark |
| `multi_handler_test.go` | 2 | 2 | |
| `record_test.go` | 3 | 3 | the benchmarks |
| `text_handler_test.go` | 4 | 4 | |
| `value_test.go` | 10 | 10 | the part of `TestLogValue` with a method that panics; the benchmark |
| `slogtest_test.go` | 1 | 1 | it is in `testing/slogtest`: a test is in the package that it tests, and that one imports this |
| `example_*_test.go`, `value_access_benchmark_test.go` | | | examples and benchmarks |

What changed in the ported tests: a line is compared with a pattern that has words for the time and the line number, since there is no `regexp` yet; `testing.AllocsPerRun` is a `mem.NewFailing(-1)` as both allocators of the context (`wantAllocs`), and the numbers that Go allows are 0 here; `TestCallDepthConnection` calls the functions of `log` that return, where Go starts a program for each function that ends it, and looks at the `Site` of the record; `TestContext` asks the handler for the allocator and the route of the caller; `TestConcurrentWrites` has 8 threads with 125 records each for Go's 1000 goroutines; `TestSetDefault` has no deadline; `TestLoggerNoOps` expects another `Logger` with the same handler; `TestReplaceAttrGroups` writes the calls into one text.

Added: 12 tests. `TestHandlerSeesCancel`, `TestAttrString`, `TestGroupValueLives` (a group that a function returns), `TestRecordAlloc`, and in `error_test.vare`: `TestLogValue_ReplaysAsErrorJson` (of the package `errors`), `TestErrorAttr`, `TestFailingWriter` (the route of an error of the destination), `TestLineAllocs`, `TestLongLine`, `TestHandlerKeepsCopies`, `TestTempOfLine`, `TestThreads`; and cases in the ported ones, which say so. 73 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`). They run under the tracking allocator, and under the thread sanitizer.
