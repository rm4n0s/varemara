# `math/bits`, ported

Source: Go 1.27.3, `reference/go/src/math/bits` (`bits.go`, `bits_tables.go`, `bits_errors.go`, `export_test.go`, `bits_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The whole package: `UintSize` and the 49 functions that count, rotate and reverse the bits of a word and that add, subtract, multiply and divide with a carry or a second word. It imports nothing.

`go run ./cmd/portcheck math/bits` prints nothing for this package: 50 exported names in Go, 50 here.

## Changed

`bits.go` and `bits_tables.go` are Go's files with the line of the port added: every body is Go's, to the letter. These bodies are the reference for both backends (the plan's note for this step): a backend that later writes one instruction for `OnesCount64` or `Mul64` must give what they give.

| Go | Here | Why |
|---|---|---|
| `//go:generate go run make_tables.go` in `bits.go` | left out | the tables are copied, not generated here; `make_tables.go` and `make_examples.go` are tools of Go's repository |
| `var overflowError error` and `var divideError error`, linked to the two errors of Go's runtime (`bits_errors.go`), and `bits_errors_bootstrap.go` for Go's bootstrap compiler | two constants with the messages, `"integer overflow"` and `"integer divide by zero"` | a panic has a message (SPEC §7): `Div`, `Div32` and `Div64` panic where Go's do, and the message for a division by zero is the one that the runtime writes for a division of the language. A panic ends the program: there is no `recover` |

## Left out

Nothing.

## Errors and their tags

None: no function of the package has `cant`. `Div`, `Div32` and `Div64` panic for `y == 0` (`panic: integer divide by zero`) and for `y <= hi` (`panic: integer overflow`), as in Go, where the two are run-time errors; `Rem`, `Rem32` and `Rem64` panic for `y == 0` only. `Div32` and `Rem32` leave the division by zero to the division of the language, as Go's do, with the same message.

## Memory

No function takes memory. The tables (`ntz8tab`, `pop8tab`, `rev8tab`, `len8tab`) are string constants and `deBruijn32tab` and `deBruijn64tab` arrays that are constant data.

## SIMD

No function of the package has a loop over bytes or numbers: each works on one word, or two. Go has no assembly for the package either; its compiler replaces most of these functions by one instruction of the processor where it has one, and that is what the compiler can do here, for the list below. The bodies stay as the reference, and a test compares.

- `LeadingZeros*` and `Len*`: `lzcnt`, or `bsr`; `clz` on arm64.
- `TrailingZeros*`: `tzcnt`, or `bsf`; `rbit` and `clz` on arm64.
- `OnesCount*`: `popcnt`; `cnt` and `addv` on arm64. For many words at once (a bit set, `bytes.Count` of a mask) there are vector methods, which belong to the packages that have such loops.
- `RotateLeft*`: `rol`; `ror` on arm64. gcc and clang already see the pattern in the C that the compiler writes.
- `ReverseBytes*`: `bswap`; `rev` on arm64.
- `Reverse*`: `rbit` on arm64; no single instruction on amd64.
- `Add*` and `Sub*`: `adc` and `sbb` with the carry flag.
- `Mul64` and `Mul`: one `mul`, which gives both halves; `umulh` on arm64.
- `Div64` and `Div`: one `div` on amd64, which also traps for the two cases that panic here.

**Written in place by the compiler** (step 21.7, SPEC §16.5): a call of `Mul64`, `Mul`, `Add64`, `Add`, `Sub64`, `Sub`, `Len64`, `Len`, `Len32`, `LeadingZeros64`, `LeadingZeros`, `TrailingZeros64`, `TrailingZeros` and `TrailingZeros32` is no call: `mul` for a product, `bsr` and `bsf` for the counts, and Go's formulas for the carries. The bodies stay in `bits.vare` for who uses a function as a value, and `inplace_test.vare` compares the two.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `bits_test.go` | 26 tests, 43 benchmarks | 20 as tests, 6 as programs | the 43 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `export_test.go` | `DeBruijn64` for the tests | all | |
| `example_test.go`, `example_math_test.go` | 36 examples | | all: test files of examples |

The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

How the tests are ported:

- They are tests of the package itself (`package bits`); Go's are in `bits_test` with a dot import. `bits_test.vare` is written from Go's file by a small program, then read and run.
- The six tests that recover a panic of `Div`, `Div32` and `Div64` (`TestDivPanicOverflow`, `TestDiv32PanicOverflow`, `TestDiv64PanicOverflow`, `TestDivPanicZero`, `TestDiv32PanicZero`, `TestDiv64PanicZero`) are six programs of the compiler's tests, `testdata/run/11.5-div-overflow`, `11.5-div32-overflow`, `11.5-div64-overflow`, `11.5-div-zero`, `11.5-div32-zero` and `11.5-div64-zero`: each divides once without a panic, then must end with the message of the panic, the route of the function that panicked (`route: main->Div->Div64`) and the exit code 2, with every build.
- `TestAdd64OverflowPanic` and `TestSub64OverflowPanic` have five functions each that panic when `Add64` or `Sub64` reports a carry, written in five ways for Go's compiler. Here each returns whether it would have panicked, and the test asks for the three cases with a carry and the three without.
- The function `init` that fills the table `tab` is `makeTab`, the start value of `tab`: the port works the table out in the value of the variable, and keeps it so now that `init` functions exist (SPEC §24.2).
- The verbs `%#02x` to `%#016x` and `%#x` are `%x`: the tests have a small formatter of their own until `fmt` exists.

`internal/strconv` had `Len64`, `Mul64` and `TrailingZeros64` of this package in a file of its own, `bits.vare`, since step 10.4: the file is gone, and the package imports `math/bits`, as Go's does.
