# `fmt`, ported

Source: Go 1.27.3, `reference/go/src/fmt/` (`doc.go`, `format.go`, `print.go`, `scan.go`, and the tests `fmt_test.go`, `stringer_test.go`, `state_test.go`, `scan_test.go`; `errors.go` and `errors_test.go` read and left out), BSD 3-Clause, see `third_party/go/LICENSE`.

Formatted printing (step 11.18) and scanning (step 11.19): all of Go's package but `Errorf`. The complex numbers (`fmtComplex`, `scanComplex`, `complexTokens`, and the cases of `complex64` and `complex128`) came with step 39.3, when the language got them. Go's printer walks a value with `reflect`; here it walks the value by the shape of its type (SPEC P17), which the compiler writes for every type that a program that prints puts into an interface, and for every type that such a type is made of. The output is Go's for every verb and every flag; the program `testdata/run/11.18-fmt` prints what the same program prints in Go. The order of the keys of a map comes from `internal/fmtsort`.

`go run ./cmd/portcheck fmt` prints nothing for this package.

The functions over the standard output and the standard input (`Print`, `Printf`, `Println`, `Scan`, `Scanf`, `Scanln`) are in `print_hosted.vare` and `scan_hosted.vare`: a freestanding program (SPEC §13.1) has the rest of the package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Sprintf(format string, a ...any) string` | the same, and `func SprintfIn(al mem.Allocator, format string, a ...any) string`, `func Tprintf(format string, a ...any) string` | new memory: of `context.allocator`, of `al`, of `context.temp` (SPEC §17.1: a function with `...` has no default values) |
| `func Sprint(a ...any) string`, `func Sprintln(a ...any) string` | the same, and `SprintIn(al, a...)`, `SprintlnIn(al, a...)` | new memory |
| `func Append(b []byte, a ...any) []byte`, `Appendf`, `Appendln` | `func Append(b [dynamic]byte, a ...any) [dynamic]byte`, `Appendf`, `Appendln` | a function that appends works on a dynamic array (SPEC §17.1) |
| `func Fprintf(w io.Writer, format string, a ...any) (n int, err error)`, `Fprint`, `Fprintln` | `func Fprintf(w io.Writer, format string, a ...any) (n int) cant`, `Fprint`, `Fprintln` | the error of `w.Write` passes through untouched (a bare `cant`) |
| `func Printf(format string, a ...any) (n int, err error)`, `Print`, `Println` | `func Printf(format string, a ...any) (n int)`, `Print`, `Println` | they do not fail, so that a program prints with a statement (the spec's first example does); a write error of the standard output is dropped, and `Fprintf(os.Stdout, ...)` gives it (question 68) |
| `State.Write(b []byte) (n int, err error)` | `State.Write(b []byte) (n int) cant` | an `io.Writer`; the printer's `Write` never fails |
| `func FormatString(state State, verb rune) string` | `func FormatString(state State, verb rune, a mem.Allocator = context.allocator) string` | new memory |
| `Stringer`, `GoStringer` | the same; a method `String(a mem.Allocator) string` or `GoString(a mem.Allocator) string`, as the library writes them (`time.Duration`, `os.FileMode`), counts too: the printer calls it with memory of its own and takes the memory back whole when it has written the text | the convention of the library (SPEC §17.1) |
| an `error` prints by its method `Error` | an error has no methods: `%v %s %q %x %X` format its message; `%+v` is the message, a new line and its trace for the function that prints, as `github.com/rm4n0s/errors` writes it; `%#v` is `F.Tag("message")`; another verb is `%!d(error=message)`; a nil error is `<nil>` (`error(nil)` with `%#v`), as a nil interface is in Go | SPEC §9.3, plan 11.18 |
| — | a `tag` is formatted as the string of its full name, `UserRepo.Save.UserAlreadyExists`, the zero tag as the empty string; a `route` as a string; a `place` as the string of its route (`<nil>` for none) | Varemara's own types |
| — | a `[dynamic]T` prints as a slice does: `[1 2]`, `[dynamic]int{1, 2}`, `[dynamic]int(nil)`; `&` before a pointer to one | Varemara's own type |
| a String, GoString or Format method of a nil pointer is called, and its panic printed as `<nil>` | the method is not called and the value prints as `<nil>` | a nil pointer that is read is undefined (SPEC §7.1), not a panic, and there is no `recover`; a method that handles a nil receiver prints its own text in Go |
| a panic in a method prints as `%!v(PANIC=String method: ...)` | ends the program | no `recover` |
| `%T` and `%#v` name types by `reflect.Type.String` | by the name in the description of the type, which the compiler writes as Go's reflect does (`[]uint8`, `interface {}`, `struct { a int }`, `Pair[int,string]`); a type argument from another package has the name of its package, where Go writes its import path | no reflection |
| `pp` comes from a `sync.Pool` | a `pp` is a variable of the function that prints; its memory is an array of 512 bytes of its own, then `context.allocator`, which gets every block back before the function that prints returns | no collector: a text that fits takes no memory |
| the flags of `fmt` are an embedded struct `fmtFlags` | fields of `fmt` itself, cleared one by one | the embedding is inside the package: it stays as it was written (step 38.4 looked at it) |
| `printValue` reads the name of a struct field with `reflect` and asks `CanInterface` of its value, which the embedded field that is not exported has set apart (`flagEmbedRO`, which its fields do not inherit, where `flagStickyRO` of a field with a name is inherited) | the shape of a struct has the flag `FieldEmbedded` (SPEC §21); the name of an embedded field is the name of its type, and `getField` (`value.ro` and `value.emb`) keeps the exported fields of an embedded field that is not exported within reach of the methods that print | step 38.3 |
| `printValue` is one function that calls itself for each level | `printValue`, `printMap`, `printStruct` and `printElems` call each other, with nothing in them but what a level needs; what holds no other values, what stands around them and what an interface holds is the work of functions that have ended before the next level begins (`printLeaf`, `openMap`, `openField`, `openElems`) | Go's stack grows, a thread here has the stack that it was given: 10000 levels, the deepest JSON that `encoding/json` takes into an `any`, fit in the 8 MB of the main thread with both backends, in strict C, in the checked mode and under the address sanitizer (at most 680 bytes a level). Printing has no limit of its own, as in Go: a value that is deeper than the stack ends the program |
| `Scan`, `Fscan`, `Sscan`, `Scanln`, `Fscanln`, `Sscanln`, `Scanf`, `Fscanf`, `Sscanf` return `(n int, err error)`, n beside an error | `(n int) cant`: `n` when every argument was scanned, or an error whose metadata `scanned` is the n of Go | a function returns its results or an error, never both (SPEC §9.1) |
| the scanner panics where it fails and `errorHandler` recovers | the state keeps its first failure, reads nothing more after it, and `Fscan`, `Fscanln` or `Fscanf` fails with a tag of its own (below) | no `recover`; a failure still stops at the rune where Go stops |
| `interface { Scan(state ScanState, verb rune) error }` (`Scanner`) | `Scan(state ScanState, verb rune) cant` | what it fails with is the error of the function that scans, untouched; an error with a tag named `EOF` becomes `UnexpectedEOF`, as Go's `io.EOF` becomes `io.ErrUnexpectedEOF` |
| `ScanState.ReadRune() (r rune, size int, err error)`, `UnreadRune() error`, `SkipSpace()`, `Token(...) (token []byte, err error)`, `Read(buf []byte) (n int, err error)` | `ReadRune() (r rune, size int) cant EOF`, `UnreadRune() cant`, `SkipSpace()`, `Token(...) (token []byte)`, `Read(buf []byte) (n int) cant` | `SkipSpace` (which panics in Go) and `Token` do not fail: what they cannot do is the error of the function that scans, after the Scan method returns |
| a scanned `string` or `[]byte` belongs to the collector | new memory of `context.allocator` | SPEC §17.1 |
| `%p` and the pointer verbs for `chan`, `func`, `map`, pointer, slice, `unsafe.Pointer` | the same without `chan`, and with `[dynamic]T` (the address of its elements) | no channels in the language |

## Left out

| What | Why |
|---|---|
| `Errorf` | an error is not made from text and not wrapped (SPEC P6); `fail` makes an error |
| `reflect.Value` as an argument | there is no `reflect` |
| `catchPanic`, `panicString` | there is no `recover` |
| the `%w` verb's wrapping (`wrapErrs`, `wrappedErrs`) | there is no `Errorf`; `%w` prints `%!w(...)`, as Go's `Sprintf` does |

## Errors and their tags

Printing makes no errors. `Fprint`, `Fprintln` and `Fprintf` are bare `cant`: what the `Write` of their writer fails with passes through them untouched, with its route (`Fprintf->File.Write.Closed` for a closed `*os.File`).

Scanning fails with tags of `Fscan`, `Fscanln` and `Fscanf`, which `Scan`, `Sscan` and the others call (`Sscan->Fscan.EOF`). Every one carries the metadata `scanned`, the number of items that were scanned before. An error of the reader, and one of a `Scan` method, is passed on as it is.

| Go's error | Tag | Functions | Metadata |
|---|---|---|---|
| `io.EOF` | `EOF` | all three | |
| `io.ErrUnexpectedEOF` | `UnexpectedEOF` | all three | |
| `unexpected newline` | `UnexpectedNewline` | `Fscanln`, `Fscanf` | |
| `expected newline` | `ExpectedNewline` | `Fscanln` | |
| `syntax error scanning boolean` | `BadBool` | all three | |
| `syntax error scanning complex number` | `BadComplex` | all three | |
| `bad verb '%c' for type` | `BadVerb` | `Fscanf` | `verb` (the rune, a number), `typeName` |
| `expected integer` | `ExpectedInteger` | all three | |
| `*strconv.NumError` with `ErrSyntax`, `strconv.ErrSyntax` of `Unquote` | `Syntax` | all three | `fn` (`ParseInt`, `ParseUint`, `ParseFloat`, `Atoi`, `Unquote`), `num` |
| `*strconv.NumError` with `ErrRange` | `Range` | all three | `fn`, `num` |
| `integer overflow on token`, `unsigned integer overflow on token` | `IntegerOverflow` | all three | `token` |
| `overflow on character value` | `CharOverflow` | `Fscanf` | `char` (a number) |
| `bad unicode format ` | `BadUnicode` | `Fscanf` | |
| `expected quoted string` | `ExpectedQuotedString` | `Fscanf` | |
| `illegal hex digit` | `IllegalHexDigit` | `Fscanf` | |
| `no hex data for %x string` | `NoHexData` | `Fscanf` | |
| `missing literal %` | `MissingPercent` | `Fscanf` | |
| `type not a pointer: T` | `NotAPointer` | all three | `typeName` |
| `can't scan type: T` | `BadType` | all three | `typeName` |
| `input does not match format`, `newline in format does not match input`, `expected space in input to match format`, `newline in input does not match format` | `InputMismatch`, with Go's message | `Fscanf` | |
| `missing verb: % at end of format string` | `MissingVerb` | `Fscanf` | |
| `too few operands for format '%...'` | `TooFewOperands` | `Fscanf` | `format`, the rest of it |
| `too many operands` | `TooManyOperands` | `Fscanf` | |
| `fmt: scanning called UnreadRune with no rune available` | `readRune.UnreadRune.NoRuneToUnread` (not exported) | | |
| `ScanState's Read should not be called. Use ReadRune` | `ss.Read.ReadNotSupported` (not exported) | | |

## Memory

- `Sprint(a...)`, `Sprintln(a...)` and `Sprintf(format, a...)` allocate: the string is one block of `context.allocator`, which the caller frees with `strings.Free(s)`. `SprintIn(al, a...)`, `SprintlnIn(al, a...)` and `SprintfIn(al, format, a...)` take it from `al` (free with `strings.Free(s, al)`); `Tprintf(format, a...)` from `context.temp`. An empty text is no memory.
- `Append(b, a...)`, `Appendf(b, format, a...)` and `Appendln(b, a...)` grow `b` through the allocator that it holds, and take nothing else.
- `FormatString(state, verb, a)` allocates the directive, one block of `a`, which the caller frees with `strings.Free(s, a)`.
- `Print`, `Println`, `Printf`, `Fprint`, `Fprintln` and `Fprintf` return no memory: the text is made in an array of 512 bytes of the function, and what does not fit in memory of `context.allocator`, which is given back before they return. So is what the functions above take beside their result while they run.
- A `String(a)` or `GoString(a)` method of a value is called with an arena over the printer's memory (`textBytes`, 128 bytes a chunk), which is reset when the text is written and destroyed with the printer. `Free` of one block does nothing there, so the method may return a constant or a part of a string, and what it takes from `a` and does not free is no leak. A short text takes no block: the first chunk is in the array of 512 bytes. A method that others call returns memory of `a`, since they free it; what a method takes from another allocator is the method's to give back. A map is printed from a sorted list of its entries in the printer's memory (`internal/fmtsort`).
- The scanning functions allocate only for the arguments: a string scanned into a `*string` and a slice of bytes scanned into a `*[]byte` is one block of `context.allocator`, which the caller frees with `strings.Free(s)` and `free(b)`; what the argument held before is not freed. A scan that fails leaves no memory behind. The token that is being read stands in an array of 256 bytes of the function, then in `context.temp`, which gets it back at the end (`TestScanGivesItsBufferBack`).

## SIMD

Scanning has no such function: it reads one rune at a time from its reader.

- `fmtSbx` (`%x` of a string or bytes): two hexadecimal digits for every byte. From 64 bytes on and without the flag for spaces, `writeHex` in `simd.vare` looks the digits of 16 bytes up at once (step 25.10, SSSE3 or NEON); `simd_test.vare` compares the two, and `docs/SIMD.md` has the numbers.
- `fmtInteger` writes one digit at a time from the right; no vector form is worth it for at most 64 digits.
- `writePadding`: filling with one byte, a vector store.
- `truncate`, `truncateString`, `pad` and `padString` count runes (`utf8.RuneCount`): which have vectors (step 25.4).

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fmt_test.go` | 23 | 21 | `TestCountMallocs` (no `testing.AllocsPerRun`; `TestVaremaraMemory` counts blocks instead), `TestBadVerbRecursion` (needs `recover`); of `TestPanics` the 7 rows whose method panics (need `recover`), the 3 rows of a nil pointer stay and give `<nil>`; the 22 benchmarks |
| `stringer_test.go` | 1 | 1 | |
| `state_test.go` | 1 | 1 | |
| `scan_test.go` | 25 | 25 | the 3 benchmarks; of the 4 `readers` the `DataErrReader`, which returns data and EOF from one call: a function here returns one of the two |
| `errors_test.go`, `example_test.go`, `gostringer_example_test.go`, `stringer_example_test.go`, `export_test.go` | | | `Errorf` is left out, examples are not ported |

Of the 811 rows of `fmtTests` 768 are here, the 91 of complex numbers among them; left out: 40 of `reflect.Value`, 3 of channels. `TestComplexFormatting` builds its formats with `Tprintf` where Go uses `+=` on strings. Every row of `scanTests`, `scanfTests`, `overflowTests`, `multiTests` and `eofTests` is here; `TestScanOverflow` says of a complex row that the error is about a part of the text (`1e100` of `(1e100+0i)`), as the parts are read one by one. Every row that is here prints what it prints in Go, `%T` and `%#v` included. `reorderTests`, `flagtests`, `startests` and `formatterFlagTests` are whole. The rows of Go whose value is the address of a slice literal (`&[]byte{}`, `&[]any{...}`) take the address of a variable of the package with the same value: the compiler cannot lower `&[]T{...}` yet (`docs/IMPLEMENTED.md` 11.18). The row of `map[int]byte{}` with `%#v` uses `make`: an empty map literal is nil here (SPEC §5).

Added in `varemara_test.vare` (14 tests): errors with every verb, a nil error, errors in structs, slices and interfaces, tags, routes and places, dynamic arrays, `String(a)` and `GoString(a)` methods, a `time.Duration` in a struct, a slice and a map, nil receivers, the names of Varemara's types, the `Fprint` family with a writer that fails (the route `Fprintf->vtWriter.Write.Full` and its metadata), a `Formatter` that calls `Fprintf` and `FormatString`, and the memory: one block for `SprintfIn`, none for an empty text, a text longer than the printer's array (one that takes `context.allocator`, gives it back, and leaves `context.temp` alone), `String(a)` methods that return constants and parts of strings in every function of the printing families, and `Append` that takes nothing but the growth of its array; and values of 9999 levels (`TestVaremaraDeepValues`). 

`TestVaremaraComplex` (step 39.3): complex numbers alone, in a slice, a struct, an interface and a map (sorted by `internal/fmtsort`), the verb that a complex number does not have, and the blocks that a text, a scan and a failed scan take. The programs `testdata/run/39.3-complex-fmt` (409 lines: every verb, flag and width for 11 numbers, both sizes, types of their own, `%T`, `%#v`, maps, `Sprint`, `Sprintln` and argument indexes) and `39.3-complex-parse` (302 lines: `ParseComplex`, `FormatComplex`, `Sscan`, `Sscanf` and `Sscanln`) print what the same programs print in Go (`internal/complexcompat`).

`scan_test.vare` reads Go's `n` beside an error from the metadata `scanned`, and builds Go's text of an error from the message and the metadata, so that Go's checks of the text stay. Added in `varemara_scan_test.vare` (5 tests): every tag of scanning, `BadComplex` included, with its route, the four messages of `InputMismatch`, the readers of the package, an error of the reader that passes through, and the memory of a scanned string.

`C` of `fmt_test.go` embeds `B` again, as Go's does, and prints as Go does (`{i:1 B:{I:<2> j:3}}`). Added in `embed_test.vare` (3 tests, step 38.3, written after the rule of Go's printer and checked against Go 1.27.3's output): structs with embedded fields in every verb and form, promoted `String`, `GoString` and `Format` methods, an embedded interface, a pointer, an embedded type that is not exported and what it hands to a method.

70 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`); they run under the tracking allocator: no leak.
