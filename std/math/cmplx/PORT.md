# `math/cmplx`, ported

Source: Go 1.27.3, `reference/go/src/math/cmplx` (`abs.go`, `asin.go`, `conj.go`, `exp.go`, `isinf.go`, `isnan.go`, `log.go`, `phase.go`, `polar.go`, `pow.go`, `rect.go`, `sin.go`, `sqrt.go`, `tan.go`, and the tests `cmath_test.go` and `huge_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. Seven of its files (`asin`, `exp`, `log`, `pow`, `sin`, `sqrt`, `tan`) are after the Cephes Mathematical Library by Stephen L. Moshier, as Go's comments in them say, see `third_party/cephes/LICENSE`; `NOTICE` names them.

The whole package: the 26 functions of Go's (`Abs`, `Acos`, `Acosh`, `Asin`, `Asinh`, `Atan`, `Atanh`, `Conj`, `Cos`, `Cosh`, `Exp`, `Inf`, `IsInf`, `IsNaN`, `Log`, `Log10`, `NaN`, `Phase`, `Polar`, `Pow`, `Rect`, `Sin`, `Sinh`, `Sqrt`, `Tan`, `Tanh`) on `complex128`. It imports `math`, as Go's does. It came with the complex numbers of the language (step 39.3; SPEC §24.5).

`go run ./cmd/portcheck math/cmplx` prints nothing for this package: 27 exported names in Go (the 26 functions and the package), 27 here.

## The results are Go's, to the last bit

Every file here is Go's file with the line of the port added and nothing else: `internal/mathcompat` (`TestCmplxFiles`) compares them. The results are Go's too, which depends on the operations of the language and on the package `math`, which is Go's Go code:

- `*` and `/` of complex numbers are the ones of Go's compiler (step 39.2): a product of two `complex128` is `a.re*b.re - a.im*b.im` and `a.re*b.im + a.im*b.re`, with no fusing of a product and a sum (SPEC §7.1), and a quotient is `complex128div` of Go's runtime.
- The program `testdata/run/39.3-cmplx-bits` asks every function for 3,000 numbers and for every pair of the 29 special parts (the zeros of both signs, the infinities, NaN, the largest and the smallest numbers, and some in between), 3,841 numbers in all (`Pow` takes each with two others, and with itself), and prints a hash of the bits of the results, a line for a function (23 lines). Its golden output is what the same program prints in Go, built against a copy of Go's Go code of `math` and `math/cmplx` (`internal/mathcompat`, `TestCmplxBits`), and the end-to-end tests compare it with what Varemara's program prints with the native backend and with gcc and clang, plain, sanitized and optimized.
- **Go on amd64 itself does not give these bits everywhere**: it has assembly for `Exp` and `Log` (see `std/math/PORT.md`), and the functions of this package that call them (`Exp`, `Log`, `Pow`, `Sinh`, `Cosh` and others) differ with them in the last bit for some numbers. The golden output is made without that assembly, as for `math`.

## Changed

Nothing beyond the line of the port that every file has: Go's bodies, declarations, order and comments are here to the letter. No function takes an allocator or fails: none returns new memory, and none has an error.

## Left out

| What | Why |
|---|---|
| `example_test.go` | `varemara test` has no example tests; the three examples are the test `TestExamples` of `varemara_test.vare`, with their text |
| the 22 benchmarks of `cmath_test.go` | `varemara test` has no benchmarks yet |

Every exported name of Go is here.

## Errors and their tags

None: no function can fail or panic. What has no result is `NaN()`, and what is too large is an infinity, as in Go.

## Memory

No function takes memory, and none has a parameter of an allocator. `TestNoMemory` runs every function with an allocator that counts as `context.allocator`, for twelve numbers of every kind, and asks for no block.

## SIMD

No function has a loop over bytes or numbers that vectors would help: each works on one or two complex numbers. The one loop is the series of `tanSeries` (`tan.vare`, a Taylor series of `cosh(2y) - cos(2x)` that ends when its terms stop mattering: each term depends on the one before it, so there is nothing to do in parallel). Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `cmath_test.go` | 23 tests, 22 benchmarks | 23 | the 22 benchmarks |
| `huge_test.go` | 1 | 1 | |
| `example_test.go` | 3 examples | | all: no example tests (`TestExamples` runs them as a test) |

The test files are Go's with the line of the port and the benchmarks taken out, and `huge_test.go` without the line `//go:build !s390x` (Go leaves the test out for the one processor whose assembly is not accurate for huge arguments; the port has no assembly). Two tests are of this port: `TestExamples` (Go's three examples, with their output) and `TestNoMemory`. In all, 24 of Go's 24 tests and 2 of this port: 26 tests. They run under the tracking allocator: no leak.
