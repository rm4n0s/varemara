# `crypto/internal/sha256`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/sha256` (`sha256.go`, `sha256block.go`, `sha256block_noasm.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The digest of `crypto/sha256`, for that package and for the ones under `crypto/internal`. Only the packages of the library can import it.

## Changed

- `New` and its neighbours return a `Digest`, a value, and not a pointer. What else changed is in `std/crypto/sha256/PORT.md`.
- **`PutSum(d, out)`** is new: it writes the sum into memory of the caller. Go's `Sum` appends to the slice of an array, which is no dynamic array here. A function and no method, so that a program does not see it.
- `maxAsmSize`, the most that Go hands to its assembly at once, is kept, and has no effect on the result.

## Left out

The self-test (`cast.go`), the records for the indicator of FIPS 140-3, and the files for processors with assembly.

## Errors and their tags

The two tags of `Digest.UnmarshalBinary`: see `std/crypto/sha256/PORT.md`.

## Memory

See `std/crypto/sha256/PORT.md`: a `Digest` has none.

## SIMD

See `std/crypto/sha256/PORT.md`.

## Tests

Go's package has none: `crypto/sha256` tests it.

Finalize the private digest copy in its partial block, with a second
block when the length field would overlap the padding. TestFinalBlock in
the public package checks both boundaries and continued writes after Sum.
