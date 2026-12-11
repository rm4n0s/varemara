# `internal/strconv`, ported in part

Source: Go 1.27.3, `reference/go/src/internal/strconv`, BSD 3-Clause, see `third_party/go/LICENSE`: the conversions of floating-point numbers, `ftoa.go`, `atof.go`, `decimal.go`, `uscale.go` and `pow10tab.go`, with what they call of `itoa.go`, `atoi.go` and `deps.go`, and the tests of these. The rest of the package waits for step 11.9 (`strconv`), which adds it around this part.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `pow10tab.vare` is Go's table unchanged; Go makes it with `pow10gen.go`.

`bits.vare` is not a file of Go's package: it holds `Len64`, `Mul64` and `TrailingZeros64` of Go's `math/bits` (`bits.go`, `bits_tables.go`), as the unexported `bitsLen64`, `bitsMul64` and `bitsTrailingZeros64`, until step 11.5 ports `math/bits` and these calls go to it.

## The functions

| Go | Here |
|---|---|
| `FormatFloat(f float64, fmt byte, prec, bitSize int) string` | `FormatFloat(f float64, fmt byte, prec, bitSize int, a mem.Allocator = context.allocator) string` |
| `AppendFloat(dst []byte, f float64, fmt byte, prec, bitSize int) []byte` | `AppendFloat(dst [dynamic]byte, f float64, fmt byte, prec, bitSize int) [dynamic]byte` |
| `ParseFloat(s string, bitSize int) (float64, error)` | `ParseFloat(s string, bitSize int) float64 cant Syntax, Range` |
| `AppendInt(dst []byte, i int64, base int) []byte` | `AppendInt(dst [dynamic]byte, i int64, base int) [dynamic]byte` |
| `AppendUint(dst []byte, i uint64, base int) []byte` | `AppendUint(dst [dynamic]byte, i uint64, base int) [dynamic]byte` |

## What differs

| In Go | Here |
|---|---|
| `AppendFloat`, `AppendInt`, `AppendUint` append to a slice and return it | they append to a dynamic array, which grows through its own allocator, and return it, so a call reads as in Go: `dst = AppendInt(dst, i, 10)`. The functions under them (`appendInt`, `appendUint`, `ftoa32`, `ftoa64`, `fmtEFG`, `fmtB`, `fmtX`, `formatBits`) take a pointer to the array and return nothing |
| `FormatFloat` returns a new string | it formats into a dynamic array of `a` (with Go's first capacity, `max(prec+4, 24)`) and returns a view of its bytes: the string is the start of one block of `a`, which may be a few bytes longer. No copy is made |
| `ParseFloat` returns `ErrSyntax` or `ErrRange`, which the package `strconv` puts into a `*NumError` | it fails with its tag `Syntax` or `Range`; `NumError`'s `Func` (`"ParseFloat"`) and `Num` (a copy of `s`) are the metadata `Func` and `Num` |
| `ParseFloat` returns ±Inf together with `ErrRange` | a cant function returns its results or an error, never both: the result is 0, and ±Inf is the metadata `Value` of the error, a float (`err.Float("Value")`) |
| the functions under `ParseFloat` (`atof32`, `atof64`, `atofHex`, `parseFloat32`, `parseFloat64`, `pack32`, `pack64`, `parseFloatPrefix`) return a value and an `error` together | they return a value and a `numError`, Go's `Error` under another name: `noError` (Go's nil), `errRange`, `errSyntax`. `ParseFloat` turns it into its tags |
| `(*decimal).floatBits` jumps to the labels `overflow` and `out` with `goto` | Varemara has no `goto`: the work is a `switch` that is left with `break out`, and a jump to `overflow` sets `overflow` first; the code after the labels follows the switch |
| the slow path of `ftoa32` and `ftoa64` takes its `decimal` from `new` | it is a variable of the function (824 bytes on the stack), so that formatting allocates nothing |
| `(*decimal).String()` allocates its string, and returns the constant `"0"` for zero | `String(al mem.Allocator = context.allocator)`: one block of `al`, also for zero, so that every result is freed the same way. Only the tests call it |
| `formatBits` returns a new string or appends, by its parameter `append_` | it only appends: the other form is for `FormatInt` and `FormatUint` (step 11.9) |
| the built-in functions `min` and `max` | Varemara has none: `deps.vare` declares them for integers |
| `math/bits` | `bits.vare` (above) |

## Errors and their tags

| Go | Tag | Metadata |
|---|---|---|
| `ErrSyntax`, in a `NumError` | `ParseFloat.Syntax`, message `"invalid syntax"` | `Func`, `Num` |
| `ErrRange`, in a `NumError` | `ParseFloat.Range`, message `"value out of range"` | `Func`, `Num`, `Value` (±Inf) |

## Memory

- `FormatFloat` allocates one block of `a`, which grows when the string is longer than `max(prec+4, 24)`. The caller gives it back with `a.Free(unsafe.Pointer(unsafe.StringData(s)))` (with `strings.Free` from step 11.12 on).
- `AppendFloat`, `AppendInt` and `AppendUint` allocate nothing but the growth of `dst`.
- `ParseFloat` allocates nothing; when it fails, `fail` allocates the error from `context.allocator` (SPEC §9.4).
- `TestAllocations` (below) checks all three with a counting allocator.

## SIMD

None of these functions has a SIMD version yet (SPEC §17.4; the vectors come with M24, and M25 works from this list). Go has no assembly for this package. The functions whose work is a loop over bytes or numbers:

- `readFloat` (`atof.vare`): reads the digits one by one into the mantissa. Vectors would find the run of digits and turn 8 or 16 of them into a number at once (as the fast_float library does with SWAR).
- `(*decimal).set` (`atof.vare`): copies the digits into the decimal. Vectors would find the run of digits and copy it whole.
- `underscoreOK` (`atoi.vare`): classifies every byte. Vectors would classify 16 bytes at once and check the underscores with masks.
- `commonPrefixLenIgnoreCase` (`atof.vare`): compares at most 8 bytes, lower-cased. One vector compare of the lower-cased bytes would do it.
- `formatBase10` (`itoa.vare`): writes 8 digits per round from the table `smalls`. Vectors would turn a number below 10^16 into 16 digits at once.
- `formatBits` (`itoa.vare`): one digit per round; for a base that is a power of two, vectors would spread the nibbles or bits of the number into digits at once.
- `fmtX` (`ftoa.vare`): the hexadecimal digits of the mantissa, one nibble per round, as `formatBits` for base 16.
- `fmtEFG` (`ftoa.vare`): copies the digits and writes runs of `'0'` byte by byte. Vectors would copy and fill 16 bytes at once.
- `digitZero`, `trim`, `prefixIsLessThan`, `(*decimal).Assign`, `(*decimal).RoundedInteger` (`decimal.vare`): fill with `'0'`, find the last digit that is not `'0'`, compare with a prefix, write digits reversed, read digits into a number. Vectors would fill, search and compare 16 bytes at once, and read 8 or 16 digits at once.
- `leftShift`, `rightShift` (`decimal.vare`): each digit depends on the carry of the one before it. Vectors would not help without another method; M25 measures and records it.
- `setDigits` (`uscale.vare`): finds the trailing `'0'` digits, as `trim`.

## Left out

| What | Why |
|---|---|
| `atob.go` (`ParseBool`, `FormatBool`, `AppendBool`) | not needed by the conversions of floating-point numbers: step 11.9 |
| `atoc.go`, `ctoa.go` (`ParseComplex`, `FormatComplex`, `AppendComplex`) | Varemara has no complex numbers |
| `ParseUint`, `ParseInt`, `Atoi`, `IntSize` of `atoi.go`; `FormatUint`, `FormatInt`, `Itoa`, `RuntimeFormatBase10` of `itoa.go` | not needed by the conversions of floating-point numbers: step 11.9 |
| Go's type `Error` with `ErrBase`, `ErrBitSize` and its method `Error` | the tags of `ParseFloat` stand for `ErrSyntax` and `ErrRange`; the other two belong to `ParseInt` and `ParseUint` (step 11.9) |
| `pow10gen.go` | a Go program (`//go:build ignore`) that writes `pow10tab.go`; the table is ported as it is |

## Tests

| File | Tests in Go | Ported | Left out |
|---|---|---|---|
| `ftoa_test.go` | 4, 2 benchmarks | 3 (`TestFtoa`, `TestFtoaPowersOfTwo`, `TestFtoaRandom`) | `TestFormatFloatInvalidBitSize` (it recovers from a panic, and a panic ends a program here, SPEC §7); the 2 benchmarks (`varemara test` has no benchmarks yet) |
| `atof_test.go` | 7, 12 benchmarks | 7 | the 12 benchmarks |
| `fp_test.go` | 3 | 3 (`TestFp`, `TestParseFloatTestdata`, `TestFormatFloatTestdata`) | the flag `-testbase`, which downloads the full testbase files over HTTP |
| `decimal_test.go` | 3 | 3 | |
| `math_test.go` | 2 | 2 | |
| `itoa_test.go` | 3, 7 benchmarks | 2 in part (`TestItoa`, `TestUitoa`: their `AppendInt` and `AppendUint` cases, with Go's tables) | the cases of `FormatInt`, `FormatUint`, `Itoa`, `RuntimeFormatBase10` and the panic of an illegal base, `TestFormatUintVarlen`, the benchmarks: step 11.9 |
| `atoi_test.go` | 13, 2 benchmarks | | all: `ParseInt`, `ParseUint`, `Atoi` (step 11.9) |
| `atob_test.go` | 3 | | all: step 11.9 |
| `atoc_test.go`, `ctoa_test.go` | 4 | | all: no complex numbers |
| `export_test.go`, `import_test.go` | helpers | `export_test.vare`: `NewDecimal` and `SetOptimize` | `import_test.go` and the variables `Log10Pow2`, `Log2Pow10`, `ParseFloatPrefix`: they export names for Go's package `strconv_test`, and the tests here are in the package itself |

Two tests are of this port: `TestParseFloatErrors` (`atof_test.vare`) asserts the route of each tag of `ParseFloat` and its metadata, and `TestAllocations` (`ftoa_test.vare`) checks that `ParseFloat` and `AppendFloat` allocate nothing and `FormatFloat` one block. In all, 20 of Go's tests (two of them in part) and 2 of this port: 22 tests.

What changed in the tests that were ported:

- They are in the package itself (`package strconv`); Go's are in `strconv_test` and import the package with a dot.
- The expected values are Go's own. A table's `err` is a `numError` (`noError`, `errSyntax`, `errRange` for Go's `nil`, `ErrSyntax`, `ErrRange`); `parseFloat` and `errOf` in `atof_test.vare` turn the error of `ParseFloat` into that, and on `Range` take Go's ±Inf from the metadata `Value`.
- A string that Go's table builds with `+` and `strings.Repeat` is built once, when the package starts, by `repeat`; `"abc"+test.s` is compared in two parts (`hasABC`).
- `math.NaN()`, `math.Inf(sign)`, `math.Float64frombits` and the like are the package's own `nan`, `inf`, `float64frombits`; `math.Ldexp(1, exp)` and `math.IsInf(f, 0)` are `ldexp1` and `isInf` of `ftoa_test.vare`, which make 2**exp from its bits; `math.Floor`, `math.Ln2` and `math.Ln10` are `floor` and two constants of `math_test.vare`.
- `TestFtoaRandom` and `TestAtofRandom` take their numbers from SplitMix64 (Guy Steele, Doug Lea and Christine Flood, 2014, in the public-domain form of Sebastiano Vigna), with a fixed seed, where Go uses `math/rand`: the same numbers in every run. `TestAtofRandom` makes its 10,000 numbers itself, where Go makes them once for it and the benchmarks.
- `testing.Short()` does not exist: the tests always run the long form (10,000 random numbers, every 997th float32).
- `fp_test.vare` has the three files that Go embeds with `go:embed` as constant strings at its end, and reads them line by line as Go does; `ParseInt`, `Atoi`, `strings.Cut`, `strings.TrimSpace` and `strings.Split` are small helpers of the file, and `fmt.Sprintf` with `%b` and `%.Ne` is `FormatFloat` with `'b'` and `'e'`.
- A message that prints a float with `%b` or `%#x` prints its bits in hexadecimal (`testing` has no `%b` for floats), and `string(test.fmt)` is a view of the byte.
- What the tests allocate is freed: a string of `FormatFloat` with `freeString`, a dynamic array with `free`; the strings that are only compared come from `context.temp`.
