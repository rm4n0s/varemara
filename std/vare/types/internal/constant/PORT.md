# `vare/types/internal/constant`, ported

Source: Go 1.27.3, `reference/go/src/go/constant` (`value.go`, `kind_string.go`, and the tests `value_test.go`), BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`. Step 42.5, part A. The package is `internal` to `vare/types`: nothing outside it imports it, and it keeps Go's names (`Kind`, `Bool`, `String`, `Int`, `Float`, `Value`, `MakeInt64`, `BinaryOp`...), some of which `vare/types` has for other things (QUESTIONS 641).

Untyped constants and their operations, as the checker needs them: the values `Unknown`, bool, string, int (int64 or big), float (a fraction, or a float of 512 bits when it is too large for one) and complex, `MakeFromLiteral`, the accessors and conversions, `UnaryOp`, `BinaryOp`, `Shift` and `Compare`. All of it that the checker uses is here, with Go's results: `TestGolden` compares 11,093 cases with what Go's package computes.

## Changed

| Go | Here | Why |
|---|---|---|
| `go/token.Token` (`token.ADD`, `token.QUO_ASSIGN`, `token.INT`, `token.CHAR`...) | `vare/token.Kind` (`token.Add`, `token.QuoAssign`, `token.Int`, `token.Rune`...) | the tokens of the front end in Varemara; `goToken` of `internal/types/const.go` is not needed |
| `*big.Float` (`floatVal`, `prec = 512`) | `bigFloat` (`float.vare`): the number `mant * 2**exp`, mantissa of at most 512 bits, rounded to nearest even, with `add`, `sub`, `mul`, `quo`, `cmp`, `setString`, `float64`, `float32`, `toInt`, `toRat`, `roundTo` with the modes `toZero` and `awayFromZero`, `mantExp`, and the format `p` | no `Float` in the library's `math/big` (step 19.13). It is written for this package (`float.vare` is not a port of Go's `float.go`); the results are Go's, which `TestGolden` and `TestString` (`1e9999` has the digits of `0x.f8d4a9da...p+33216` that Go writes) show |
| the types of values (`int64Val`, `boolVal`...), values stored in the interface | pointers to structs (`*int64Val`...), blocks of the allocator; the values that are always the same (`unknown`, `true`, `false`, `""`, `0.0`) are variables of the package | the address of a literal is that of a variable of the function; a value is memory of the allocator |
| `String() string`, `ExactString() string` | `String(a mem.Allocator) string`, `ExactString(a)` | new memory |
| `MakeString(s)`, `MakeInt64(x)`, `MakeUint64`, `MakeFloat64`, `MakeFromLiteral`, `UnaryOp`, `BinaryOp`, `Shift`, `ToInt`, `ToFloat`, `ToComplex`, `MakeImag`, `Imag`, `Num`, `Denom`, `Bytes`, `MakeFromBytes` | the same with `a mem.Allocator = context.allocator` last | new memory; the function sets `context.allocator` to `a` for the calls under it |
| `stringVal` has a `sync.Mutex` | none | the checker is one thread |
| `MakeFromLiteral` for `INT`: `big.Int.SetString(lit, 0)` | the same | |
| `Float32Val` and `Float64Val` of an `int64Val`: `int64Val(f) == x` | the number is exact when the `bigFloat` of the integer is | the conversion of 2**63 to int64 is not defined (Go gives -2**63 on amd64, a saturating machine 2**63-1): `TestGolden` has the case of `9223372036854775807`, which is not exact |
| `fmt.Sprintf("%.6g", x)` | `strconv.FormatFloat(x, 'g', 6, 64)` | |
| `panic(fmt.Sprintf(...))` | `panic(strings.Concat(...))` | |

## Left out

| What | Why |
|---|---|
| `Make`, `Val` | they take and return `any` holding `*big.Int`, `*big.Rat` and `*big.Float`; the checker uses `MakeInt64`, `MakeFloat64`... |
| the cases of `TestOps` that are a panic (`0 / 0`, `0 % 0`), `TestMake`, `BenchmarkStringAdd`, `example_test.go` | there is no `recover` in the language; the others are of what is left out or are examples |

Every other exported name of `go/constant` is here.

## Errors and their tags

None: an operation that is not defined for its operands is a panic with Go's message, as in Go (the checker never asks for one).

## Memory

Every value, every number of it and every text is a block of the allocator of the context (the parameter `a` where there is one). `big.Int`, `big.Rat` and `bigFloat` keep their words in it too; the work of an operation is in `context.temp`. The caller frees all at once by freeing an arena. `TestEverythingIsOfTheAllocator` and `TestOutOfMemory` (CONST_OOM, 263 requests, `internal/e2e.TestTypesOutOfMemory`).

## SIMD

Loops over bytes or numbers: `Bytes` and `MakeFromBytes` (a loop over the words of an integer, one byte of a word at a time: at most a few words, no version), `stringVal.string` (`strings.Join`, the library's), and the arithmetic of `math/big`, which the library has its own versions of. Nothing here runs over a long run of bytes.

## Tests

`value_test.vare`: Go's `value_test.go` (`TestNumbers`, `TestOps`, `TestString`, `TestStringLen`, `TestFractions`, `TestBytes`, `TestUnknown`, `TestMakeFloat64`, `TestBitLen`) and the two of the memory; `golden_test.vare`: `TestGolden`.
