# `crypto/internal/edwards25519/field`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/edwards25519/field` (`fe.go`, `fe_generic.go`, `fe_amd64_noasm.go`, `fe_amd64.go`, `fe_amd64.s` and the tests `fe_test.go`, `fe_alias_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Arithmetic modulo 2^255 - 19 in five limbs of 51 bits, for X25519 and Ed25519.

## Constant time

No function branches on an element. `Select` and `Swap` are masks, `Equal` goes through `crypto/internal/subtle`. The machine code of gcc and clang for a release has no conditional jump in them, nor in `Add`, `Subtract`, `Multiply`, `Square`, `Mult32`, `Invert`, `reduce` and `Bytes`; `SquareN` has the one of its loop.

## Changed

- On Linux amd64 (including the matching Android target), `feMul` uses the Go scalar routine in Varemara assembly with System V registers. It saves the output address and callee-saved registers on the stack and expands double shifts into fixed shifts and OR. Other targets use `feMulGeneric`. Squaring keeps the dedicated portable routines on all targets.
- `Bytes` returns `[32]byte`, where Go returns a slice.
- `SetBytes(x []byte) *Element cant InvalidInputSize`.
- `feZero`, `feOne` and `sqrtM1` are elements and not pointers to them: they are data.

## Left out

The Go assembler generator (`_asm`). The amd64 routine is translated from its output.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `edwards25519: invalid field element input size` | the tag `InvalidInputSize` of `Element.SetBytes` | `size` |

## Memory

No function takes memory.

## SIMD

- `feMulGeneric`, `feSquare`, `feSquareN`: one product is a chain of carries, which vectors do not help. Four independent ones at a time, in ten limbs of 25 and 26 bits with AVX2 or in five of 51 with AVX-512 IFMA, are what the fast implementations of Curve25519 do in the formulas of the group and in the steps of the ladder (Chou, "Sandy2x"; `curve25519-dalek`). Go has no such code. Its assembly for amd64 is the scalar product with `MULQ`.
- `Select` and `Swap`: 40 bytes each, two vectors.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fe_test.go` | 14 | 13 | `TestSetBytesRoundTripEdgeCases` is empty in Go, and is `TestNearThePrime` here |
| `fe_alias_test.go` | 1 | 1 | |
| `fe_bench_test.go` | 0, 6 benchmarks | 0 | benchmarks |

`testing/quick` is not ported: a test asks with 2000 elements from the generators of Go's test (300 for the aliases), with another seed in every run. Go's check of the bounds of a result in `checkAliasingOneArg` and `checkAliasingTwoArgs` can never fail (`out != &v && isInBounds(out)`); here it is what was meant.

Added in `varemara_test.vare`: the tag, the encodings near the prime, and every operation against `math/big`.

`TestFeMul` uses a fixed seed for 2000 comparisons of the selected implementation with the portable product. It checks bounds, unchanged inputs and all supported aliases.
