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

The versions with vectors (step 25.9) are in `std/crypto/internal/subtle/simd.vare`; the ported code of each keeps its body under its name with the suffix `Generic`, and is what runs with `-no-simd` and below the length in the table. `docs/SIMD.md` has the numbers. Go has assembly for `XORBytes` (`xor_amd64.s`, `xor_arm64.s`, `xor_loong64.s`, `xor_ppc64x.s`, `xor_riscv64.s`) and for none of the others; all three are written anew.

| Ported function | With vectors | From |
|---|---|---|
| `XORBytes` (`xorBytesGeneric` of `crypto/internal/subtle`) | `xorBytesVector`: 16 bytes at a time, loaded from any address, the last 16 made before anything is written | 1024 bytes: below, gcc makes vectors of the ported loop of words itself. A version with 32 bytes and AVX2 was not faster |
| `ConstantTimeCompare` | `compare16`: the or of the differences of 16 bytes, then of the parts of that, without a comparison | 32 bytes |
| `ConstantTimeCopy` | `copy16`: one mask, all ones or all zeros, for all bytes. Slices that overlap in part are the ported loop's | 32 bytes |

- **Constant time.** No branch and no index of the three depends on a byte or on `v`: the branches are on the lengths and, for the check of an overlap, on the addresses.
- `ConstantTimeLessOrEqBytes` (of `crypto/internal/subtle`) has no version: a borrow goes from word to word (`docs/SIMD.md`, "Step 25.9: without a version").

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `constant_time_test.go` | 5, 4 benchmarks | 5 | the benchmarks: `varemara test` has none yet |
| `xor_test.go` | 3, 2 benchmarks | 2 | `TestXorBytesPanic` is the programs `21.1-panic-short` and `21.1-panic-overlap` |
| `dit_test.go` | 3 | | all: they need an arm64 processor |

`testing/quick` is random numbers with a fixed start, and all 65,536 pairs for `ConstantTimeByteEq`. `TestXORBytes` has the lengths that Go's has when it is told to be short, and 36 of its 512 combinations of addresses. The slices of `TestXORBytesBoundary` are blocks of exactly their length: the address sanitizer finds what Go finds with a page that cannot be read.

Added in `varemara_test.vare`: `TestConstantTimeSelect`, `TestConstantTimeLessOrEqAll`, `TestWithDataIndependentTiming`.
