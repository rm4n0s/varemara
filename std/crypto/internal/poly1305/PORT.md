# `crypto/internal/poly1305`, ported

Source: `golang.org/x/crypto`, the copy in Go 1.27.3, `reference/go/src/vendor/golang.org/x/crypto/internal/poly1305` (`poly1305.go`, `sum_generic.go`), BSD 3-Clause, the licence of Go, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The one-time authenticator Poly1305, for `crypto/chacha20poly1305`.

## Constant time

Numbers of 64 bits with `bits.Mul64` and `bits.Add64`, which have no branch. The last reduction chooses with a mask (`select64`), and the tag is compared with `ConstantTimeCompare`. Go's four checks for an overflow that cannot happen are kept: they are branches on secret numbers that always take the same way. The machine code of clang at `-O1` was read: `finalize` has no jump, and the loop of `updateGeneric` has those four, the checks of the length and its own.

## Changed

- `New` returns a `MAC`, a value. `MAC.Write` returns nothing, and `MAC.Sum` writes to an array of the caller, where Go appends.
- `mac` is the field of `MAC` that Go embeds, since no file chooses it by the processor. The embedded type is not exported and has no exported method that `MAC` lacks, so the field stays as it was written (step 38.4).
- `macGeneric.write` calls `update`, as `mac.Write` of Go's `sum_asm.go` does, where Go's generic code calls `updateGeneric`.

## Left out

`sumGeneric` and `newMACGeneric`, which Go's assembly uses; the files with assembly.

## Errors and their tags

None. A `Write` after `Sum` or `Verify` is a panic, as in Go.

## Memory

No function takes memory.

## SIMD

The version with vectors (step 25.9) is `updateAVX2` in `simd.vare`, for a processor with AVX2, from 512 bytes on; `macGeneric.write` calls `update`, which chooses. `updateGeneric` keeps its body. Go has no assembly for this package that takes several blocks at once (`sum_amd64.s` takes one). `simd_test.vare`, written for Varemara, compares the version with `updateGeneric`, over data in one piece and in several.

| Ported function | With vectors | How |
|---|---|---|
| `updateGeneric` | `updateAVX2`: four blocks at once | in limbs of 26 bits, one lane for every fourth block, each multiplied by r⁴, and the last time by r⁴, r³, r² and r; then the lanes are added. After M. Goll and S. Gueron, "Vectorization of Poly1305 Message Authentication Code" (2015), written anew (`NOTICE`) |

- **Constant time.** Multiplications, additions, shifts and masks; the branches are on the length.
- **Without AVX2** the ported code runs: two lanes of SSE2 were not 1.5 times as fast (`docs/SIMD.md`).

## Tests

Go's copy has no tests: they are in the module `golang.org/x/crypto`, which is not under `reference/go`, and so are the vectors of Wycheproof. `varemara_test.vare` is written for Varemara: the vector of RFC 8439, 2.5.2, seven of its appendix A.3 at the ends of the numbers, each bit of a tag changed, and texts of 0 to 199 bytes in pieces.
