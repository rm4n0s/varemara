# `math`, ported

Source: Go 1.27.3, `reference/go/src/math`, BSD 3-Clause, see `third_party/go/LICENSE`: the 45 files that are written in Go for every processor (`abs.go` to `unsafe.go`, listed in `internal/mathcompat/compat_test.go`) and the tests `all_test.go`, `huge_test.go`, `const_test.go` and `export_test.go`.

The whole package: the 30 constants and the 67 functions, from `Abs` to `Yn`. It imports `math/bits` and `unsafe`, as Go's does. `math/cmplx` is a package of its own (`std/math/cmplx`, step 39.3).

`go run ./cmd/portcheck math` prints nothing for this package: 97 exported names in Go, 97 here.

## The results are Go's, to the last bit

Every function gives the bits that Go's Go code gives. Two tests hold this, beyond Go's own 76:

- `internal/mathcompat` (`TestFiles`) compares every file here with Go's file: the line of the port added, the branches to assembly taken out, and nothing else but the two jumps of `gamma.vare` below.
- The program `testdata/run/11.6-bits` asks every function for 3,062 numbers (57 special values, the negative zero, the two infinities, two NaNs, and 3,000 numbers of a generator in three shapes; pairs and triples of them for the functions of two and three numbers) and prints a hash of the bits of the results, a line for a function. Its golden output is what the same program prints in Go, built against a copy of Go's Go code (`internal/mathcompat`, `TestBits`), and the end-to-end tests compare it with what Varemara's program prints with gcc and clang, plain, sanitized and optimized: 60 lines, all the same.

**Go on amd64 itself does not give these bits everywhere.** Go has assembly for `Exp` and `Log` on amd64 (and for more on other processors, below), which is another method than its Go code and differs from it in the last bit for some numbers; the functions that call them differ with them. The same program built with Go's own package on amd64 prints other hashes for 12 of the 60 lines: `Cosh`, `Erf`, `Erfc`, `Exp`, `Gamma`, `Log`, `Log10`, `Sinh`, `Tanh`, `Y0`, `Pow` and `Lgamma`. Go's results differ between its own processors in the same way; its tests allow it (`close`, `veryclose`), and so do these. What is here is what Go gives where it has no assembly, the same on every processor and with both C compilers: the C is built without fusing a product and a sum (`-ffp-contract=off`, SPEC §7.1).

## Changed

| Go | Here | Why |
|---|---|---|
| `if haveArchExp { return archExp(x) }` at the start of 34 functions, with `exp_asm.go`, `exp_noasm.go`, `stubs.go` and the files of assembly | left out | the plan's note for this step: the Go code of each function is the port. The functions that have assembly in Go are in the section "SIMD" |
| `Sqrt(x)` calls `sqrt(x)`, which works the root out bit by bit; Go's compiler writes the instruction of the processor for a call of `Sqrt` | the same file, and the compiler writes `math.Sqrt` as the instruction too (SPEC §16.5, `internal/lower/intrinsic.go`) | the instruction gives the same bits (IEEE 754 asks for the correctly rounded root of both) and is some sixty times faster: 20 million roots took 6.5 seconds with the body of the source, and take 0.13. `sqrt` stays, and `TestSqrt` compares the two |
| `goto small` at two places of `Gamma`, to a label with two statements at the end of the function | the two statements stand at both places | Varemara has no `goto` |
| `//go:linkname` lines for `Float32bits` and three more in `unsafe.go` | they are comments here | a directive of Go's compiler |

## Left out

Nothing: every exported name of Go is here. `math/big`, `math/cmplx` and `math/rand` are other packages.

## Errors and their tags

None: no function of the package can fail or panic. What has no result is `NaN`, and what is too large is an infinity, as in Go.

## Memory

No function takes memory. The tables (`_gamP`, `mPi4`, the coefficients of the series) are constant data, and a program has the ones that it reaches.

## SIMD

No function of the package has a loop over a list of numbers: each takes one number, or two or three. What a processor can do for them is one instruction, or a shorter method with instructions that not every processor has. None of them is work for vectors; with the Go code that is here as the reference and a test that compares, the compiler could write these as instructions:

- **Done: `Sqrt`** is the instruction of the processor (`sqrtsd`; `fsqrt` on arm64).
- `Floor`, `Ceil`, `Trunc`, `RoundToEven` (and `Round`, `Modf`): `roundsd`, which needs SSE4.1 on amd64 and is always there on arm64 (`frintm`, `frintp`, `frintz`, `frintn`). Go has assembly for the first three on 386, amd64, arm64, loong64, ppc64, riscv64, s390x and wasm.
- `FMA`: `vfmadd231sd`, which needs FMA3 on amd64; `fmadd` on arm64. The body here does it with whole numbers of 128 bits.
- `Max`, `Min`, `Dim`: `maxsd` and `minsd` with a correction for NaN and the two zeros; Go has assembly for `Max` and `Min` on amd64, arm64, loong64, riscv64 and s390x.
- `Abs`, `Copysign`, `Signbit`, `Float64bits`: one or two instructions already, which gcc and clang write for the C of these bodies.
- `Exp` and `Log`: Go has another method in assembly for amd64 (and `Exp`, `Exp2` for arm64, loong64 and riscv64), faster and, as above, not the same in the last bit. A version with vectors that is kept has to give the bits of the body here, or the rule of the section above is given up for speed: a decision for the owner (`docs/QUESTIONS.md` 56).
- `Hypot`: Go has assembly for 386 and amd64, with a square root and no branches.
- On s390x Go has assembly for 20 more functions (`Sin`, `Cos`, `Tan`, `Asin`, `Acos`, `Atan`, `Atan2`, the hyperbolic ones, `Erf`, `Erfc`, `Cbrt`, `Log10`, `Log1p`, `Expm1`, `Pow`): a processor that Varemara does not know.

A package that works on many numbers at once (a sum, a dot product, the same function for every element of a slice) is where vectors pay; `math` has no such function, and Go has none.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `all_test.go` | 70 tests, 79 benchmarks | 70 | the 79 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `huge_test.go` | 4 | 4 | |
| `const_test.go` | 2 | 2 | |
| `export_test.go` | the unexported functions for the tests | all | |
| `example_test.go` | 35 examples | | all: a test file of examples |
| `arith_s390x_test.go`, `export_s390x_test.go` | tests of the assembly for s390x | | all |

76 of Go's 76 tests. The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

How the tests are ported (`all_test.vare`, `huge_test.vare` and `const_test.vare` are written from Go's files by a small program, then read and run):

- They are tests of the package itself (`package math`); Go's are in `math_test` with a dot import. So the lists of results that Go names after a function, `exp`, `log`, `sin`, have the name of an unexported function of the package, and are `expWant`, `logWant`, `sinWant` here: 30 lists (`acos`, `acosh`, `asin`, `asinh`, `atan`, `atan2`, `atanh`, `cbrt`, `ceil`, `cos`, `cosh`, `erf`, `erfc`, `exp`, `exp2`, `expm1`, `floor`, `frexp`, `log`, `log10`, `log1p`, `log2`, `pow`, `remainder`, `sin`, `sinh`, `sqrt`, `tan`, `tanh`, `trunc`).
- `ceilSC`, `floorSC` and `truncSC` are `append(ceilBaseSC, ...)` in Go; a slice does not grow, so each list starts with the values of `ceilBaseSC`, written out. The list of `TestTrigReduce`, which Go grows with `append`, is a dynamic array that the test frees.
- `TestFloatMinMax` formats with `strconv.FormatFloat(v, 'g', -1, bits)` in place of `fmt.Sprint`, which writes a float the same way.
- The verbs `%g`, `%f` and `%#v` are `%v`: the tests have a small formatter of their own until `fmt` exists.
