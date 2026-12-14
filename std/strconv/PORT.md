# `strconv`, ported

Source: Go 1.27.3, `reference/go/src/strconv` (`doc.go`, `number.go`, `quote.go`, `isprint.go`, `bytealg.go`, and the tests `number_test.go`, `quote_test.go`, `strconv_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package converts the basic types to and from text: numbers and truth values (`number.vare`, which calls `internal/strconv` as Go's does) and quoted strings and characters (`quote.vare`, with the tables of `isprint.vare`). All of it is here, the complex numbers (`ParseComplex`, `FormatComplex`, step 39.3) included, except the error type `NumError`, which is tags.

`go run ./cmd/portcheck strconv` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `isprint.vare` is Go's file unchanged: its five tables are constant data (SPEC §16.5).

## Changed

Beyond the conventions of SPEC §17.1 (`std/README.md`):

| Go | Here | Why |
|---|---|---|
| `func ParseBool(str string) (bool, error)` | `func ParseBool(str string) bool cant Syntax` | `cant` in place of an `error` result |
| `func ParseFloat(s string, bitSize int) (float64, error)` | `func ParseFloat(s string, bitSize int) float64 cant Syntax, Range` | the same |
| `func ParseComplex(s string, bitSize int) (complex128, error)` | `func ParseComplex(s string, bitSize int) complex128 cant Syntax, Range` | the same |
| `func FormatComplex(c complex128, fmt byte, prec, bitSize int) string` | `func FormatComplex(c complex128, fmt byte, prec, bitSize int, a mem.Allocator = context.allocator) string` | new memory |
| `func ParseUint(s string, base int, bitSize int) (uint64, error)` | `func ParseUint(s string, base int, bitSize int) uint64 cant Syntax, Range, Base, BitSize` | the same |
| `func ParseInt(s string, base int, bitSize int) (i int64, err error)` | `func ParseInt(s string, base int, bitSize int) int64 cant Syntax, Range, Base, BitSize` | the same |
| `func Atoi(s string) (int, error)` | `func Atoi(s string) int cant Syntax, Range` | the same |
| `func FormatFloat(f float64, fmt byte, prec, bitSize int) string` | `func FormatFloat(f float64, fmt byte, prec, bitSize int, a mem.Allocator = context.allocator) string` | new memory |
| `func FormatUint(i uint64, base int) string`, `FormatInt`, `Itoa` | each with `a mem.Allocator = context.allocator` as its last parameter | new memory |
| `func Quote(s string) string`, `QuoteToASCII`, `QuoteToGraphic`, `QuoteRune(r rune) string`, `QuoteRuneToASCII`, `QuoteRuneToGraphic` | each with `a mem.Allocator = context.allocator` as its last parameter | new memory |
| `func AppendBool(dst []byte, b bool) []byte`, `AppendFloat`, `AppendInt`, `AppendUint`, `AppendQuote`, `AppendQuoteToASCII`, `AppendQuoteToGraphic`, `AppendQuoteRune`, `AppendQuoteRuneToASCII`, `AppendQuoteRuneToGraphic` | `dst [dynamic]byte`, and the result is a `[dynamic]byte` | they append to a dynamic array, which grows through its own allocator |
| `func UnquoteChar(s string, quote byte) (value rune, multibyte bool, tail string, err error)` | `func UnquoteChar(s string, quote byte) (value rune, multibyte bool, tail string) cant Syntax` | `cant` |
| `func QuotedPrefix(s string) (string, error)` | `func QuotedPrefix(s string) string cant Syntax` | `cant` |
| `func Unquote(s string) (string, error)` | `func Unquote(s string, a mem.Allocator = context.allocator) string cant Syntax` | `cant`, and new memory |

And what the conventions do not say:

- **A function that fails returns no result** (SPEC §9), and Go's parse functions return one beside `ErrRange`: the largest number of the size with the sign of the input, or ±Inf. Here that value is the metadata `value` of the error: `err.Int("value")` for `ParseInt` and `Atoi`, `err.Float("value")` for `ParseFloat`. For `ParseUint` it is the largest number of the size as the bits of an `int64`, since the metadata has no unsigned integer: `uint64(v)` of the `v` that `err.Int("value")` gives. For `ParseComplex` it is two floats, the metadata `real` and `imag`, since the metadata has no complex number: `complex(err.Float("real"), err.Float("imag"))` (a part that is in range is its value, the other is ±Inf). The keys `real` and `imag` are no conflict with the built-in functions of those names: a key is a name of the metadata, not an identifier of the program.
- **`toError`, `syntaxError`, `rangeError`, `baseError` and `bitSizeError` are not here.** In Go they make the `NumError` of an `Error` of `internal/strconv`; here each parse function has a `switch` over that `Error` with a `fail` statement for each of its tags, because a function fails only with its own tags (SPEC §6) and a helper that fails would be a step of the route.
- **`Unquote` always returns new memory**, one block of `a` that the caller frees. Go returns a part of `s` when the literal has no escape, and a new string when it has one; a caller here could not know which, and so could not free. The empty string has no block (freeing it does nothing). When more text follows the literal, the string that was unquoted is given back before the function fails.
- **`QuotedPrefix` and `UnquoteChar` return parts of `s`**, as in Go, and allocate nothing.
- **`UnquoteChar` is two functions.** Go's body is `unquoteChar`, whose last result is a `bool` where Go's is `ErrSyntax`; `UnquoteChar` calls it and fails. `unquote` calls `unquoteChar` for every character, so a string that is no literal costs one error, that of the function that the program called.
- **`unquote` has the allocator as a parameter** and returns a `bool` for Go's error; `quoteWith` and `quoteRuneWith` have the allocator too. Two small functions are new: `stringOf`, which returns the bytes of a dynamic array as a string without a copy (Go's `string(buf)`, which copies), and `cloneString`, which copies a part of `s` into a block.
- **`quoteWith` and `quoteRuneWith` format into a dynamic array of `a`** and return a view of its bytes: the string is the start of one block, which may be longer than the string. `quoteRuneWith` starts with 12 bytes, the longest literal of a character, where Go starts with nil.
- **`appendQuotedWith` grows the array once** (`runtime.GrowDynamic`) where Go makes a new slice with the room it expects and copies.
- **`index` calls `internal/bytealg.IndexByteString`**, as Go's `bytealg.go` does (`bytealg.vare`), since step 11.11, which brought that package; until then it was the loop of Go's `bytealg_bootstrap.go`. The function there is Go's loop for a processor without assembly. See "SIMD".
- **The line `//go:generate go run makeisprint.go -output isprint.go`** of `quote.go` is not here: see "Left out".
- **The package comment** (`doc.vare`) has two paragraphs more than Go's: what an error is here, and who frees a string.

## Left out

| What | Why |
|---|---|
| `NumError`, with `NumError.Error` and `NumError.Unwrap` | a type with a method `Error() string` is a tag with the fields of the type as metadata (SPEC §17.1): see "Errors and their tags". An error is not wrapped (SPEC P6), so there is nothing to unwrap |
| `ErrRange`, `ErrSyntax` | they are the tags `Range` and `Syntax` of each function that reports them |
| `makeisprint.go` | a Go program (`//go:build ignore`) that writes `isprint.go` from the tables of `unicode`; the file is ported as it is, and `TestIsPrint` and `TestIsGraphic` compare its tables with `unicode.IsPrint` and `unicode.IsGraphic` for every character |
| `bytealg_bootstrap.go` | Go's second file for `index`, a loop, for the compiler that builds Go itself; `bytealg.go` is the one that is ported |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `&NumError{Func, Num, ErrSyntax}` | the tag `Syntax` of `ParseBool`, `ParseFloat`, `ParseComplex`, `ParseUint`, `ParseInt` and `Atoi`, message `"invalid syntax"` | `fn`, `num` |
| `&NumError{Func, Num, ErrRange}` | the tag `Range` of `ParseFloat`, `ParseComplex`, `ParseUint`, `ParseInt` and `Atoi`, message `"value out of range"` | `fn`, `num`, `value` (the result that Go returns with the error); for `ParseComplex` `real` and `imag` instead of `value` |
| `&NumError{Func, Num, errors.New("invalid base " + Itoa(base))}` | the tag `Base` of `ParseUint` and `ParseInt`, message `"invalid base"` | `fn`, `num`, `base` |
| `&NumError{Func, Num, errors.New("invalid bit size " + Itoa(bitSize))}` | the tag `BitSize` of `ParseUint` and `ParseInt`, message `"invalid bit size"` | `fn`, `num`, `bitSize` |
| `ErrSyntax` of `Unquote`, `QuotedPrefix` and `UnquoteChar` (no `NumError`) | the tag `Syntax` of each, message `"invalid syntax"` | none |

The fields of `NumError` are the metadata, by the rule of SPEC §17.1: `Num` is `num`, a copy of the input, and `Func` is `fn`, since `func` is a keyword. `fn` is the name of the function, which the tag says too (`err.Tag.Func`); it is kept so that code that asks for the field of Go finds it. `Err` is no metadata: it is the tag.

The message of a tag is a constant (SPEC P2), so the number that Go puts into the text of a wrong base or bit size is metadata. The text of Go's `NumError.Error`, `strconv.ParseInt: parsing "12a": invalid syntax`, is not made: a program prints the tag, the message and the metadata.

Eighteen tags in all. `ParseFloat` has no `BitSize`: as in Go, a bit size that is not 32 is taken as 64. `Atoi` has no `Base` and no `BitSize`: it has neither argument.

## Memory

- `FormatFloat(f, fmt, prec, bitSize, a)`, `FormatUint(i, base, a)`, `FormatInt(i, base, a)` and `Itoa(i, a)` allocate: the string is the start of one block of `a`, which the caller frees with `strings.Free(s, a)`.
- `Quote(s, a)`, `QuoteToASCII(s, a)` and `QuoteToGraphic(s, a)` allocate: the string is the start of one block of `a`, which starts with one and a half times the length of `s` and grows when the escapes need more; the caller frees it the same way.
- `QuoteRune(r, a)`, `QuoteRuneToASCII(r, a)` and `QuoteRuneToGraphic(r, a)` allocate one block of 12 bytes, which never grows.
- `Unquote(s, a)` allocates one block of `a` for the string, and none for the empty string; nothing is left when it fails.
- `AppendBool`, `AppendFloat`, `AppendInt`, `AppendUint` and the six `AppendQuote...` functions allocate nothing but the growth of `dst`.
- `FormatBool` does not allocate: its string is one of two constants.
- `QuotedPrefix` does not allocate: its string is a part of `s`.
- `UnquoteChar` does not allocate: the tail is a part of `s`.
- `FormatComplex(c, fmt, prec, bitSize, a)` allocates: the string is the start of one block of `a`, which starts with 64 bytes and grows when the text is longer; the caller frees it with `strings.Free(s, a)`.
- `ParseBool`, `ParseFloat`, `ParseComplex`, `ParseUint`, `ParseInt`, `Atoi`, `CanBackquote`, `IsPrint` and `IsGraphic` allocate nothing.
- A function that fails allocates its error, one block of `context.allocator` (SPEC §9.4), which holds the copy of the input.

`TestCountMallocs`, `TestAllocationsFromBytes`, `TestQuoteMemory` and the end of `TestTags` count these with an allocator that counts, and every test runs under the tracking allocator.

## SIMD

Go has no assembly in this package; its `index` is assembly of `internal/bytealg`. Step 25.5 gave the functions that find what must be escaped versions with vectors (SPEC §17.4), in `quote_simd.vare`: they look for the end of a run of plain ASCII with `internal/bytescan` and take the run whole. Each keeps Go's body in `quote.vare`, under the name with the suffix `Generic`, which `-no-simd` runs. The method, a comparison of a whole vector and the bits of its mask, is the one of Go's assembly for a search of a byte (`indexbyte_amd64.s`). Measured in `docs/SIMD.md`.

| Function | With vectors |
|---|---|
| `appendQuotedWith`, which `Quote`, `AppendQuote`, `QuoteToASCII` and `QuoteToGraphic` call | the runs of printable ASCII without the quote and the backslash are appended whole, whatever the two flags say |
| `CanBackquote` | the runs of printable ASCII and tabs without a backquote are skipped |
| `unquote`, which `Unquote` and `QuotedPrefix` call | in a string with escapes the runs between them are appended whole; a raw string is copied from one carriage return to the next, which `index` finds |
| `index` (`bytealg.vare`), and `contains` over it | `IndexByteString` of `internal/bytealg` (step 25.2) |
| `unquoteChar` | none: it reads at most 8 hexadecimal digits, and a version that turns them into a number at once was slower with gcc and clang (`docs/SIMD.md`) |
| `bsearch`, under `IsPrint` and `IsGraphic` | none: comparing the last 16 candidates at once was not faster (`docs/SIMD.md`) |
| the functions of `number.vare` | calls of `internal/strconv`, whose `PORT.md` has its list |

`unquote` still asks `utf8.ValidString` for a string without escapes (listed with `unicode/utf8`).

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `number_test.go` | 26 | 23 | `TestFormatComplexInvalidBitSize` recovers from a panic, and a panic ends a program here (SPEC §7): it is the program `testdata/run/39.3-format-complex-bitsize`; `TestNumError`, `TestNumErrorUnwrap` (the type is not here) |
| `quote_test.go` | 11, 6 benchmarks | 11 | the 6 benchmarks (`varemara test` has no benchmarks yet) |
| `strconv_test.go` | 3 | 3 | |
| `example_test.go` | 31 examples | | all: `varemara test` has no example tests. The program `testdata/run/11.9-strconv` makes calls like theirs |
| `export_test.go`, `import_test.go` | helpers | | they export `baseError` and `bitSizeError` for Go's package `strconv_test`; neither function is here |

Three tests are of this port: `TestTags` (`number_test.vare`) asserts the route of each of the 15 tags of `number.vare`, its metadata, that a failing function returns no result, that `num` is a copy, and that an error is one block; `TestUnquoteChar` (`quote_test.vare`) calls `UnquoteChar` itself, which Go's tests reach only through `Unquote`, and asserts the route of its tag; `TestQuoteMemory` counts what the quoting functions allocate and frees every result. The tags of `Unquote` and `QuotedPrefix` have their routes asserted in `testUnquote`. In all, 37 of Go's 40 tests and 3 of this port: 40 tests.

Three more, in `quote_simd_test.vare`, compare the versions with vectors with Go's code through `testing/simdtest` (`TestAppendQuotedSIMD`, `TestCanBackquoteSIMD`, `TestUnquoteSIMD`), and the file has their benchmarks: 43 tests.

What changed in the tests that were ported:

- They are in the package itself (`package strconv`); Go's are in `strconv_test` and import the package with a dot.
- The expected values are Go's own. A table's `err` is an `errKind` (`noErr`, `errSyntax`, `errRange` for Go's `nil`, `ErrSyntax`, `ErrRange`). Go's tests put each error of a table into a `NumError` with the name of the function and the input (two `init` functions) and compare with `reflect.DeepEqual`; here `numErr` returns the kind of an error and reports one whose tag is not a tag of the function, or whose `fn`, `num` or message is not what the `NumError` has. `parseFloat`, `parseUint`, `parseInt` and `atoi` are the functions with the two results of Go's: on `Range` they take the value from the metadata.
- `TestParseIntBitSize`, `TestParseUintBitSize`, `TestParseIntBase` and `TestParseUintBase` compare the kind of the error and the number in its metadata (`bitSize`, `base`), where Go compares the texts of two errors (`equalError`, with `bitSizeErrStub` and the like).
- `TestFormatBool` walks an array of two pairs where Go ranges over a `map[bool]string`.
- `[]byte("abc")` and `"abc"+test.out` are dynamic arrays of `context.temp` (`abc`), compared as strings (`text`); `strings.ReplaceAll` and `+` in `testUnquote` are `strings.ReplaceAll` and `strings.Concat` since step 11.12, and a string that a function made is freed with `strings.Free`.
- `testUnquote` takes a `bool` for the error that it wants, where Go takes `nil` or `ErrSyntax`.
- `%U` in a message is `%#x`: `testing` has no `%U`.
- `TestItoa` ends before Go's last lines, which recover from the panic of `FormatUint(12345678, 1)`: that call is the program `testdata/run/11.9-format-base`, and Go's `TestFormatFloatInvalidBitSize` of `internal/strconv` is `testdata/run/11.9-format-bitsize`. A panic ends a program here (SPEC §7).
- `TestCountMallocs` and `TestAllocationsFromBytes` count with `mem.NewFailing(-1)`, an allocator that counts and refuses nothing, as `context.allocator` (`allocsOf`), where Go has `testing.AllocsPerRun`. Go's cases with an array of 64 bytes of the function and one of the package are one case with a dynamic array of 64 bytes; `testing.Short` and `GOMAXPROCS` are not asked. `TestAllocationsFromBytes` is in Go about `string(b)` of a `[]byte` argument, which Go's compiler must not allocate; here a string over bytes is a view, and what is left is that the functions allocate nothing themselves. Its case `ParseComplex` is not here.
- `TestErrorPrefixes` looks at each of its five errors where it is: Go puts them into a list, and an error in a list is moved there and stays (SPEC §9.6).
- The strings that are only compared come from `context.temp`.

The program `testdata/run/11.9-strconv` uses the package from a program: its 32 lines are the lines that the same calls print in Go 1.27.3 (compared once, by hand, with a Go program of the same calls, in which a line of an error prints the fields of the `NumError`). It prints floats with `println`, which writes them through `internal/strconv` since this step, as Go's runtime does; `testdata/run/11.9-println-floats` is about that alone.
