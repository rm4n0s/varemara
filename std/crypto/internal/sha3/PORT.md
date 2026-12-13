# `crypto/internal/sha3`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/sha3` (`sha3.go`, `hashes.go`, `shake.go`, `keccakf.go`, `sha3_noasm.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The sponge of `crypto/sha3`, for that package and for the ones under `crypto/internal`. `NewLegacyKeccak256` and `NewLegacyKeccak512` are only here, as in Go. Only the packages of the library can import it.

## Changed

- The functions `New...` return values. `Digest.Clone` and `SHAKE.Clone` are left out: a copy of the variable is a clone.
- **A `SHAKE` of `NewCShake128` or `NewCShake256` owns a copy of `N` and `S`** in memory of the allocator given, for `Reset`, and has `Free`.
- `leftEncode` writes into a buffer of its caller.
- `Digest.UnmarshalBinary` makes all its checks before it changes anything.
- `keccakF1600Generic` takes the state as 25 words where it lies, as Go does on a little-endian processor.
- **`PutSum(d, out)`** is new: it writes the sum into memory of the caller. Go's `Sum` appends to the slice of an array, which is no dynamic array here. A function and no method, so that a program does not see it.

## Left out

The self-test (`cast.go`), the records for the indicator of FIPS 140-3, and the files for processors with assembly.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `sha3: invalid hash state`, for a wrong length | the tag `InvalidSize` of `Digest.UnmarshalBinary` and of `SHAKE.UnmarshalBinary` | `size`, `want` |
| `sha3: invalid hash state identifier` | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | |
| `sha3: invalid hash state function` | the tag `InvalidFunction` of `Digest.UnmarshalBinary` | `rate`, `want` |
| `sha3: invalid hash state`, for a state that cannot be | the tag `InvalidState` of `Digest.UnmarshalBinary` | `n` or `state` |

## Memory

See `std/crypto/sha3/PORT.md`: only a cSHAKE has memory.

## SIMD

Go has assembly: `sha3_amd64.s`, `sha3_arm64.s`, `sha3_s390x.s`.

- `keccakF1600Generic`: 25 words of 64 bits, mixed 24 times. arm64 has instructions for it (`EOR3`, `RAX1`, `XAR`, `BCAX`), which Go uses. On x86-64, AVX-512 has three-way logic and rotations (`VPTERNLOGQ`, `VPROLQ`) for five words at a time; with AVX2 one state gains little, and four states at once (four messages) gain nearly four times. It has no version (step 25.9, `docs/SIMD.md`): the rotations of its lanes are all different, and `simd` shifts every element of a vector by one count.
- `Digest.writeGeneric` xors a block into the state: `XORBytes` of `crypto/internal/subtle`.

## Tests

Go's package has none: `crypto/sha3` tests it. `varemara_test.vare` has 4: the lengths of `leftEncode`, the two old Keccak hashes of no data, `SHAKE.Sum`, and the tags.
