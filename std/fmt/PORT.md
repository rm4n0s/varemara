# `fmt`, ported

Source: Go 1.27.3, `reference/go/src/fmt/` (`doc.go`, `format.go`, `print.go`, and the tests `fmt_test.go`, `stringer_test.go`, `state_test.go`; `errors.go` and `errors_test.go` read and left out), BSD 3-Clause, see `third_party/go/LICENSE`.

Formatted printing: the printing half of Go's package, all of it but `Errorf`. Scanning (`scan.go`: `Sscan`, `Fscanf` and the others) is step 11.19. Go's printer walks a value with `reflect`; here it walks the value by the shape of its type (SPEC P17), which the compiler writes for every type that a program that prints puts into an interface, and for every type that such a type is made of. The output is Go's for every verb and every flag; the program `testdata/run/11.18-fmt` prints what the same program prints in Go. The order of the keys of a map comes from `internal/fmtsort`.

`go run ./cmd/portcheck fmt` prints nothing for this package.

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
| `Stringer`, `GoStringer` | the same; a method `String(a mem.Allocator) string` or `GoString(a mem.Allocator) string`, as the library writes them (`time.Duration`, `os.FileMode`), counts too: the printer calls it with memory of its own and frees the text | the convention of the library (SPEC §17.1) |
| an `error` prints by its method `Error` | an error has no methods: `%v %s %q %x %X` format its message; `%+v` is the message, a new line and its trace for the function that prints, as `github.com/rm4n0s/errors` writes it; `%#v` is `F.Tag("message")`; another verb is `%!d(error=message)`; a nil error is `<nil>` (`error(nil)` with `%#v`), as a nil interface is in Go | SPEC §9.3, plan 11.18 |
| — | a `tag` is formatted as the string of its full name, `UserRepo.Save.UserAlreadyExists`, the zero tag as the empty string; a `route` as a string; a `place` as the string of its route (`<nil>` for none) | Varemara's own types |
| — | a `[dynamic]T` prints as a slice does: `[1 2]`, `[dynamic]int{1, 2}`, `[dynamic]int(nil)`; `&` before a pointer to one | Varemara's own type |
| a String, GoString or Format method of a nil pointer is called, and its panic printed as `<nil>` | the method is not called and the value prints as `<nil>` | a nil pointer that is read is undefined (SPEC §7.1), not a panic, and there is no `recover`; a method that handles a nil receiver prints its own text in Go |
| a panic in a method prints as `%!v(PANIC=String method: ...)` | ends the program | no `recover` |
| `%T` and `%#v` name types by `reflect.Type.String` | by the name in the description of the type, which the compiler writes as Go's reflect does (`[]uint8`, `interface {}`, `struct { a int }`, `Pair[int,string]`); a type argument from another package has the name of its package, where Go writes its import path | no reflection |
| `pp` comes from a `sync.Pool` | a `pp` is a variable of the function that prints; its memory is an array of 512 bytes of its own, then `context.temp` | no collector: a text that fits takes no memory |
| the flags of `fmt` are an embedded struct `fmtFlags` | fields of `fmt` itself, cleared one by one | no embedded fields |
| `%p` and the pointer verbs for `chan`, `func`, `map`, pointer, slice, `unsafe.Pointer` | the same without `chan`, and with `[dynamic]T` (the address of its elements) | no channels in the language |

## Left out

| What | Why |
|---|---|
| `Errorf` | an error is not made from text and not wrapped (SPEC P6); `fail` makes an error |
| `Fscan`, `Fscanf`, `Fscanln`, `Scan`, `Scanf`, `Scanln`, `Sscan`, `Sscanf`, `Sscanln`, `Scanner`, `ScanState` | scanning is step 11.19 |
| complex numbers (`fmtComplex`, the `complex64` and `complex128` cases) | Varemara has no complex numbers |
| `reflect.Value` as an argument | there is no `reflect` |
| `catchPanic`, `panicString` | there is no `recover` |
| the `%w` verb's wrapping (`wrapErrs`, `wrappedErrs`) | there is no `Errorf`; `%w` prints `%!w(...)`, as Go's `Sprintf` does |

## Errors and their tags

The package makes no errors. `Fprint`, `Fprintln` and `Fprintf` are bare `cant`: what the `Write` of their writer fails with passes through them untouched, with its route (`Fprintf->File.Write.Closed` for a closed `*os.File`).

## Memory

- `Sprint(a...)`, `Sprintln(a...)` and `Sprintf(format, a...)` allocate: the string is one block of `context.allocator`, which the caller frees with `strings.Free(s)`. `SprintIn(al, a...)`, `SprintlnIn(al, a...)` and `SprintfIn(al, format, a...)` take it from `al` (free with `strings.Free(s, al)`); `Tprintf(format, a...)` from `context.temp`. An empty text is no memory.
- `Append(b, a...)`, `Appendf(b, format, a...)` and `Appendln(b, a...)` grow `b` through the allocator that it holds, and take nothing else.
- `FormatString(state, verb, a)` allocates the directive, one block of `a`, which the caller frees with `strings.Free(s, a)`.
- `Print`, `Println`, `Printf`, `Fprint`, `Fprintln` and `Fprintf` return no memory: the text is made in an array of 512 bytes of the function, and what does not fit in memory of `context.temp`, which is given back when the program frees `context.temp`.
- A `String(a)` method of a value is called with the printer's memory and its text freed after it is written; a map is printed from a sorted list of its entries in the printer's memory (`internal/fmtsort`).

## SIMD

- `fmtSbx` (`%x` of a string or bytes): two hexadecimal digits for every byte, a table lookup that vectors do 16 or 32 bytes at a time.
- `fmtInteger` writes one digit at a time from the right; no vector form is worth it for at most 64 digits.
- `writePadding`: filling with one byte, a vector store.
- `truncate`, `truncateString`, `pad` and `padString` count runes (`utf8.RuneCount`): what `unicode/utf8` gets in M25.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fmt_test.go` | 23 | 19 | `TestComplexFormatting` (no complex numbers), `TestCountMallocs` (no `testing.AllocsPerRun`; `TestVaremaraMemory` counts blocks instead), `TestBadVerbRecursion` (needs `recover`), `TestIsSpace` (scanning, step 11.19); of `TestPanics` the 7 rows whose method panics (need `recover`), the 3 rows of a nil pointer stay and give `<nil>`; the 22 benchmarks |
| `stringer_test.go` | 1 | 1 | |
| `state_test.go` | 1 | 1 | |
| `errors_test.go`, `scan_test.go`, `example_test.go`, `gostringer_example_test.go`, `stringer_example_test.go`, `export_test.go` | | | `Errorf` is left out, scanning is step 11.19, examples are not ported |

Of the 811 rows of `fmtTests` 677 are here; left out: 91 of complex numbers, 40 of `reflect.Value`, 3 of channels. Every row that is here prints what it prints in Go, `%T` and `%#v` included. `reorderTests`, `flagtests`, `startests` and `formatterFlagTests` are whole. The rows of Go whose value is the address of a slice literal (`&[]byte{}`, `&[]any{...}`) take the address of a variable of the package with the same value: the compiler cannot lower `&[]T{...}` yet (`docs/IMPLEMENTED.md` 11.18). The row of `map[int]byte{}` with `%#v` uses `make`: an empty map literal is nil here (SPEC §5).

Added in `varemara_test.vare` (10 tests): errors with every verb, a nil error, errors in structs, slices and interfaces, tags, routes and places, dynamic arrays, `String(a)` and `GoString(a)` methods, a `time.Duration` in a struct, a slice and a map, nil receivers, the names of Varemara's types, the `Fprint` family with a writer that fails (the route `Fprintf->vtWriter.Write.Full` and its metadata), a `Formatter` that calls `Fprintf` and `FormatString`, and the memory: one block for `SprintfIn`, none for an empty text, a text longer than the printer's array, and `Append` that takes nothing but the growth of its array. 31 tests in all; they run under the tracking allocator: no leak.
