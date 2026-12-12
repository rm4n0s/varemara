# `crypto/subtle`, ported

Source: Go 1.27.3, `reference/go/src/crypto/subtle` (`constant_time.go`, `xor.go`, `dit.go` and the tests `constant_time_test.go`, `xor_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The functions that compare, choose and copy without a branch on what they work on. All of Go's package is here. The work is in `crypto/internal/subtle` (slices) and `crypto/internal/constanttime` (numbers).

`go run ./cmd/portcheck crypto/subtle` prints nothing for this package.

## What is constant in time, and what is not promised

The time of a function may depend on the lengths of slices and on addresses, never on the bytes or on the numbers. `ConstantTimeCompare` looks at every byte before it answers; slices of two lengths are told apart at once, as in Go. In the source, that is a fact. What the processor runs is written by one of these:

- **The native backend.** It has no optimizer. A calculation stays the calculation of the source, a comparison whose result is a value is a `setcc`, and a shift by a variable number is `shl` and a mask. It writes a conditional jump for `if`, `for`, `switch`, `&&`, `||`, for the checks of an index or a slice (which depend on lengths), and for a signed division (SPEC §16.5 has the list). So code without those on a secret has no jump on it.
- **gcc or clang, in a release.** The packages under `std/crypto` are a file of their own with `-O1 -fno-tree-vectorize -fno-tree-slp-vectorize` (SPEC §16.5). In a build without `-release` they have `-O0`, with a sanitizer `-O1`. A C compiler promises nothing about time at any level.
- **The processor.** Addition, the bit operations and shifts take the same time for every operand on the processors of today. A multiplication does on x86-64. Division does not, and no function here divides.

The machine code was looked at on 2026-12-12, for the native backend, gcc 16.2.1 and clang 23.1.6 in a release: every conditional jump in these functions is on a length, an index, an address or the check of one. The functions of `crypto/internal/constanttime` have none. Another version of a C compiler was not looked at.

## Changed

- **The functions on numbers** are intrinsics of Go's compiler, and panic when they are called in another way. Here they are calculations: `ConstantTimeByteEq` and `ConstantTimeEq` are those that Go had before, and the other two give Go's answers for every number, also where Go's documentation says "undefined" (`ConstantTimeSelect` of a `v` that is neither 0 nor 1, `ConstantTimeLessOrEq` of negative numbers).
- **`XORBytes`** works on whole words only when all three slices start at a multiple of 8. Go's generic version does that on amd64 for any address; here a pointer to a word is at a multiple of its size (SPEC §7.1).
- **`WithDataIndependentTiming`** is a call of its function. In Go it is too, but on arm64, which Varemara does not have yet.

## Left out

Nothing.

## Errors and their tags

None. Panics, with Go's texts: `subtle.XORBytes: dst too short`, `subtle.XORBytes: invalid overlap`, `subtle: slices have different lengths`.

## Memory

No function takes memory.

## SIMD

Go has assembly for `XORBytes`: `xor_amd64.s`, `xor_arm64.s`, `xor_loong64.s`, `xor_ppc64x.s`, `xor_riscv64.s`.

- `XORBytes` (`xorBytes` of `crypto/internal/subtle`): 16 or 32 bytes at a time, loaded from any address. Every stream cipher and every mode of a block cipher ends in it.
- `ConstantTimeCompare`: the or of the differences of 16 or 32 bytes, then of its parts. It stays constant in time, since it reads everything.
- `ConstantTimeCopy`: a blend with one mask for all bytes.
- `ConstantTimeLessOrEqBytes` (of `crypto/internal/subtle`) passes a borrow from word to word: no vectors.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `constant_time_test.go` | 5, 4 benchmarks | 5 | the benchmarks: `varemara test` has none yet |
| `xor_test.go` | 3, 2 benchmarks | 2 | `TestXorBytesPanic` is the programs `21.1-panic-short` and `21.1-panic-overlap` |
| `dit_test.go` | 3 | | all: they need an arm64 processor |

`testing/quick` is random numbers with a fixed start, and all 65,536 pairs for `ConstantTimeByteEq`. `TestXORBytes` has the lengths that Go's has when it is told to be short, and 36 of its 512 combinations of addresses. The slices of `TestXORBytesBoundary` are blocks of exactly their length: the address sanitizer finds what Go finds with a page that cannot be read.

Added in `varemara_test.vare`: `TestConstantTimeSelect`, `TestConstantTimeLessOrEqAll`, `TestWithDataIndependentTiming`.
