# `internal/strconv`, ported

Source: Go 1.27.3, `reference/go/src/internal/strconv`, BSD 3-Clause, see `third_party/go/LICENSE`: `atob.go`, `atoc.go`, `atof.go`, `atoi.go`, `ctoa.go`, `decimal.go`, `deps.go`, `ftoa.go`, `itoa.go`, `pow10tab.go` and `uscale.go`, and the tests of these.

The package is the code under `strconv`, as in Go: the conversions of numbers and truth values to and from text. All of it is here. The conversions of floating-point numbers came first (step 10.4, for `encoding/json`); step 11.9 brought the rest, without the complex numbers, and gave the package Go's shape, in which a function returns an `Error` beside its result and the package `strconv` makes the error that a program sees. Step 39.3 added `atoc.vare` and `ctoa.vare`, the conversions of complex numbers, when the language got them. `encoding/json` and `destiny` call this package and not `strconv`: a number that cannot be read costs them no memory.

`go run ./cmd/portcheck internal/strconv` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `pow10tab.vare` is Go's table unchanged; Go makes it with `pow10gen.go`.

`print.vare` is not a file of Go's package: it has `printFloat`, which the compiler calls for a float that `print` or `println` writes (SPEC §4.4, §16.6). It is what `printfloat64` and `printfloat32` of Go's `runtime/print.go` are, `AppendFloat(buf, v, 'g', -1, 64)` into an array of the function; here the array is the memory of a `mem.Fixed`, since `ftoa64` appends to a dynamic array. A program that prints a float gets this package from the compiler, and one that prints none does not have it. Go's runtime also prints its integers with `RuntimeFormatBase10` of this package; Varemara's runtime keeps its own few lines for them, so that a program that prints no float needs nothing of this package.

The package imports `math/bits`, as Go's does. Until step 11.5 ported that package, a file `bits.vare` held `Len64`, `Mul64` and `TrailingZeros64` of it under unexported names.

## The functions

| Go | Here |
|---|---|
| `FormatFloat(f float64, fmt byte, prec, bitSize int) string` | `FormatFloat(f float64, fmt byte, prec, bitSize int, a mem.Allocator = context.allocator) string` |
| `AppendFloat(dst []byte, f float64, fmt byte, prec, bitSize int) []byte` | `AppendFloat(dst [dynamic]byte, f float64, fmt byte, prec, bitSize int) [dynamic]byte` |
| `ParseFloat(s string, bitSize int) (float64, error)` | `ParseFloat(s string, bitSize int) (float64, Error)` |
| `ParseUint(s string, base int, bitSize int) (uint64, error)` | `ParseUint(s string, base int, bitSize int) (uint64, Error)` |
| `ParseInt(s string, base int, bitSize int) (i int64, err error)` | `ParseInt(s string, base int, bitSize int) (i int64, err Error)` |
| `Atoi(s string) (int, error)` | `Atoi(s string) (int, Error)` |
| `ParseBool(str string) (bool, error)` | `ParseBool(str string) (bool, Error)` |
| `FormatBool(b bool) string` | the same |
| `AppendBool(dst []byte, b bool) []byte` | `AppendBool(dst [dynamic]byte, b bool) [dynamic]byte` |
| `FormatUint(i uint64, base int) string` | `FormatUint(i uint64, base int, a mem.Allocator = context.allocator) string` |
| `FormatInt(i int64, base int) string` | `FormatInt(i int64, base int, a mem.Allocator = context.allocator) string` |
| `Itoa(i int) string` | `Itoa(i int, a mem.Allocator = context.allocator) string` |
| `AppendInt(dst []byte, i int64, base int) []byte` | `AppendInt(dst [dynamic]byte, i int64, base int) [dynamic]byte` |
| `AppendUint(dst []byte, i uint64, base int) []byte` | `AppendUint(dst [dynamic]byte, i uint64, base int) [dynamic]byte` |
| `RuntimeFormatBase10(a []byte, u uint64) int` | the same |
| `ParseComplex(s string, bitSize int) (complex128, error)` | `ParseComplex(s string, bitSize int) (complex128, Error)` |
| `FormatComplex(c complex128, fmt byte, prec, bitSize int) string` | `FormatComplex(c complex128, fmt byte, prec, bitSize int, a mem.Allocator = context.allocator) string` |
| `AppendComplex(dst []byte, c complex128, fmt byte, prec, bitSize int) []byte` | `AppendComplex(dst [dynamic]byte, c complex128, fmt byte, prec, bitSize int) [dynamic]byte` |
| `type Error int`, `ErrRange`, `ErrSyntax`, `ErrBase`, `ErrBitSize`, `(Error).Error() string`, `IntSize` | the same |

## What differs

| In Go | Here |
|---|---|
| `AppendFloat`, `AppendInt`, `AppendUint` append to a slice and return it | they append to a dynamic array, which grows through its own allocator, and return it, so a call reads as in Go: `dst = AppendInt(dst, i, 10)`. The functions under them (`appendInt`, `appendUint`, `ftoa32`, `ftoa64`, `fmtEFG`, `fmtB`, `fmtX`, `formatBits`) take a pointer to the array and return nothing |
| `FormatFloat` returns a new string | it formats into a dynamic array of `a` (with Go's first capacity, `max(prec+4, 24)`) and returns a view of its bytes: the string is the start of one block of `a`, which may be a few bytes longer. No copy is made |
| a function that parses returns the interface `error`, which is nil or an `Error` | it returns the `Error` itself, an integer: the zero value, which the package calls `noError`, is Go's nil. This is the one place of the library where an `error` result did not become `cant` (SPEC §17.1): the package is internal, a value and an `Error` come back together as in Go (the largest number of the size, or ±Inf, with `ErrRange`), and nothing is allocated for a text that is no number. The package `strconv` turns the `Error` into the tag that a program sees. A caller compares with zero: `if err != 0` |
| the constants of `Error` start with `_ Error = iota` | they start with `noError Error = iota`, the name of Go's nil; the four errors keep their values |
| `ParseUint` and `underscoreOK` walk the bytes of the string with `range []byte(s)` | a loop over the index: Varemara has no conversion of a string to bytes, and none is needed to read them |
| `(*decimal).floatBits` jumps to the labels `overflow` and `out` with `goto` | Varemara has no `goto`: the work is a `switch` that is left with `break out`, and a jump to `overflow` sets `overflow` first; the code after the labels follows the switch |
| the slow path of `ftoa32` and `ftoa64` takes its `decimal` from `new` | it is a variable of the function (824 bytes on the stack), so that formatting allocates nothing |
| `(*decimal).String()` allocates its string, and returns the constant `"0"` for zero | `String(al mem.Allocator = context.allocator)`: one block of `al`, also for zero, so that every result is freed the same way. Only the tests call it |
| `formatBits` returns a new string or appends, by its parameter `append_` | it only appends: `FormatUint`, `FormatInt` and `Itoa` format into a dynamic array of `a` with room for the longest number (24 bytes in base 10, 65 in any other: `formatRoom`) and return a view of its bytes, as `FormatFloat` does |
| `FormatUint`, `FormatInt` and `Itoa` return a part of the constant `smalls` for a number below 100 in base 10, without allocating | every result is a block of `a`, so that every result is freed the same way |
| `AppendBool` returns `append(dst, "true"...)` | `append` is a statement of its own (SPEC §5): the array is appended to, then returned |
| `FormatComplex` formats into a buffer of 64 bytes on the stack, `AppendComplex(buf[:0], ...)`, and copies it into a string | it formats into a dynamic array of `a` that starts with 64 bytes and returns a view of its bytes, as `FormatFloat` does |
| `AppendComplex` puts a `+` before the imaginary part by `append(dst, 0)`, `copy(dst[i+1:], dst[i:])` and `dst[i] = '+'` | the same lines on the dynamic array |
| `ParseComplex`: `var pending error` | `var pending Error`, with `noError` for nil; the two parts are read by `parseFloatPrefix`, as in Go. A range error comes back with the part that is ±Inf, as `ParseFloat`'s does |

## Errors and their tags

The package has no tags: its errors are the values of Go's type `Error`, as the table above says. `std/strconv/PORT.md` has the tags that they become.

| Go | Here |
|---|---|
| `ErrRange`, `ErrSyntax`, `ErrBase`, `ErrBitSize` | the same values of `Error`, with Go's texts from the method `Error` |
| `ParseComplex`: `ErrSyntax` and `ErrRange`, with the value (`c = ±Inf` for the part) beside the error | the same values, returned beside the number as Go does; the package `strconv` makes the tags `Syntax` and `Range` of `ParseComplex` of them (`std/strconv/PORT.md`) |

## Memory

- `FormatFloat` allocates one block of `a`, which grows when the string is longer than `max(prec+4, 24)`. The caller gives it back with `free(s, a)` (`strings.Free(s, a)` is the same).
- `FormatUint`, `FormatInt` and `Itoa` allocate one block of `a`, which never grows, and the caller gives it back the same way.
- `AppendFloat`, `AppendInt`, `AppendUint` and `AppendBool` allocate nothing but the growth of `dst`.
- `FormatComplex` allocates one block of `a`, which starts with 64 bytes and grows when the text is longer (a `%b` or `%x` of long parts); the caller gives it back with `free(s, a)`. `AppendComplex` allocates nothing but the growth of `dst`. `ParseComplex` allocates nothing, also for a text that it cannot read.
- `ParseFloat`, `ParseUint`, `ParseInt`, `Atoi` and `ParseBool` allocate nothing, also for a text that they cannot read. `RuntimeFormatBase10` writes into the bytes that it is given.
- `printFloat` takes nothing from the heap: its 24 bytes are an array of the function.
- `FormatBool` does not allocate: its string is one of two constants.
- `Error.Error` does not allocate: its string is one of five constants.
- `TestFormatComplex` (below) formats under the tracking allocator, as every test of the package does.
- `TestAllocations` (below) checks `ParseFloat`, `AppendFloat` and `FormatFloat` with a counting allocator, and the tests of `strconv` check the rest through its functions (`TestCountMallocs`, `TestAllocationsFromBytes`).

## SIMD

None of these functions has a version with vectors (SPEC §17.4): each reads or writes one number, of far less than the 64 bytes from which a version has to pay (`docs/SIMD.md`). Go has no assembly for this package. The functions whose work is a loop over bytes or numbers:

- `readFloat` (`atof.vare`): reads the digits one by one into the mantissa. Vectors would find the run of digits and turn 8 or 16 of them into a number at once (as the fast_float library does with SWAR).
- `(*decimal).set` (`atof.vare`): copies the digits into the decimal. Vectors would find the run of digits and copy it whole.
- `underscoreOK` (`atoi.vare`): classifies every byte. Vectors would classify 16 bytes at once and check the underscores with masks.
- `commonPrefixLenIgnoreCase` (`atof.vare`): compares at most 8 bytes, lower-cased. One vector compare of the lower-cased bytes would do it.
- `formatBase10` (`itoa.vare`): writes 8 digits per round from the table `smalls`. Vectors would turn a number below 10^16 into 16 digits at once.
- `formatBits` (`itoa.vare`): one digit per round; for a base that is a power of two, vectors would spread the nibbles or bits of the number into digits at once.
- `fmtX` (`ftoa.vare`): the hexadecimal digits of the mantissa, one nibble per round, as `formatBits` for base 16.
- `fmtEFG` (`ftoa.vare`): copies the digits and writes runs of `'0'` byte by byte. Vectors would copy and fill 16 bytes at once.
- `digitZero`, `trim`, `prefixIsLessThan`, `(*decimal).Assign`, `(*decimal).RoundedInteger` (`decimal.vare`): fill with `'0'`, find the last digit that is not `'0'`, compare with a prefix, write digits reversed, read digits into a number. Vectors would fill, search and compare 16 bytes at once, and read 8 or 16 digits at once.
- `leftShift`, `rightShift` (`decimal.vare`): each digit depends on the carry of the one before it. Vectors would not help without another method.
- `setDigits` (`uscale.vare`): finds the trailing `'0'` digits, as `trim`.
- `AppendComplex` (`ctoa.vare`) and `ParseComplex` (`atoc.vare`): no loop of their own over bytes or numbers; they read or write the two parts with the float functions of the list above, twice each.

## Left out

| What | Why |
|---|---|
| `pow10gen.go` | a Go program (`//go:build ignore`) that writes `pow10tab.go`; the table is ported as it is |

## Tests

| File | Tests in Go | Ported | Left out |
|---|---|---|---|
| `ftoa_test.go` | 4, 2 benchmarks | 3 (`TestFtoa`, `TestFtoaPowersOfTwo`, `TestFtoaRandom`) | `TestFormatFloatInvalidBitSize` recovers from a panic, and a panic ends a program here (SPEC §7): it is the program `testdata/run/11.9-format-bitsize`, through `strconv.FormatFloat`; the 2 benchmarks (`varemara test` has no benchmarks yet) |
| `atof_test.go` | 7, 12 benchmarks | 7 | the 12 benchmarks |
| `fp_test.go` | 3 | 3 (`TestFp`, `TestParseFloatTestdata`, `TestFormatFloatTestdata`) | the flag `-testbase`, which downloads the full testbase files over HTTP |
| `decimal_test.go` | 3 | 3 | |
| `math_test.go` | 2 | 2 | |
| `itoa_test.go` | 3, 7 benchmarks | 3 | the last lines of `TestItoa`, which recover from the panic of `FormatUint(12345678, 1)`: the program `testdata/run/11.9-format-base`, through `strconv.FormatUint`; the 7 benchmarks |
| `atoi_test.go` | 13, 2 benchmarks | 13 | the 2 benchmarks |
| `atob_test.go` | 3 | 3 | |
| `atoc_test.go` | 2 | 2 (`TestParseComplex`, `TestParseComplexIncorrectBitSize`) | |
| `ctoa_test.go` | 2 | 1 (`TestFormatComplex`) | `TestFormatComplexInvalidBitSize` recovers from a panic, and a panic ends a program here (SPEC §7): it is the program `testdata/run/39.3-format-complex-bitsize`, through `strconv.FormatComplex` |
| `export_test.go`, `import_test.go` | helpers | `export_test.vare`: `NewDecimal` and `SetOptimize` | `import_test.go` and the variables `Log10Pow2`, `Log2Pow10`, `ParseFloatPrefix`: they export names for Go's package `strconv_test`, and the tests here are in the package itself |

One test is of this port: `TestAllocations` (`ftoa_test.vare`) checks that `ParseFloat` and `AppendFloat` allocate nothing and `FormatFloat` one block. In all, 40 of Go's 42 tests and 1 of this port: 41 tests. (The two that are not here are programs: `TestFormatFloatInvalidBitSize` and `TestFormatComplexInvalidBitSize`.)

What changed in the tests that were ported:

- They are in the package itself (`package strconv`); Go's are in `strconv_test` and import the package with a dot.
- The expected values are Go's own. A table's `err` is an `Error`, with `noError` where Go has `nil`, and two errors are compared with `==` where Go uses `reflect.DeepEqual`. `equalError` of `atoi_test.go`, which compares the texts of two errors, is `==` too, and `TestAppendBool` appends to a dynamic array.
- A string that Go's table builds with `+` and `strings.Repeat` is built once, when the package starts, by `repeat`; `"abc"+test.s` is compared in two parts (`hasABC`).
- `math.NaN()`, `math.Inf(sign)`, `math.Float64frombits` and the like are the package's own `nan`, `inf`, `float64frombits`; `math.Ldexp(1, exp)` and `math.IsInf(f, 0)` are `ldexp1` and `isInf` of `ftoa_test.vare`, which make 2**exp from its bits; `math.Floor`, `math.Ln2` and `math.Ln10` are `floor` and two constants of `math_test.vare`.
- `cmplx.IsNaN` of `atoc_test.go` is `isNaNComplex` of `atoc_test.vare` (the package does not import `math/cmplx`, as it does not import `math`), and `math.Inf` and `math.NaN` of its table are `inf` and `nan`. `FormatComplex` of `ctoa_test.go` takes `context.temp`.
- `TestFtoaRandom` and `TestAtofRandom` take their numbers from SplitMix64 (Guy Steele, Doug Lea and Christine Flood, 2014, in the public-domain form of Sebastiano Vigna), with a fixed seed, where Go uses `math/rand`: the same numbers in every run. `TestAtofRandom` makes its 10,000 numbers itself, where Go makes them once for it and the benchmarks.
- `testing.Short()` does not exist: the tests always run the long form (10,000 random numbers, every 997th float32).
- `fp_test.vare` has the three files that Go embeds with `go:embed` as constant strings at its end, and reads them line by line as Go does; `strings.Cut`, `strings.TrimSpace` and `strings.Split` are small helpers of the file, and `fmt.Sprintf` with `%b` and `%.Ne` is `FormatFloat` with `'b'` and `'e'`.
- A message that prints a float with `%b` or `%#x` prints its bits in hexadecimal (`testing` has no `%b` for floats), and `string(test.fmt)` is a view of the byte.
- What the tests allocate is freed: a string of `FormatFloat`, `FormatInt`, `FormatUint` or `Itoa` with `freeString`, a dynamic array with `free`; the strings that are only compared come from `context.temp`.
