# `hash/adler32`, ported

Source: Go 1.27.3, `reference/go/src/hash/adler32` (`adler32.go`, `adler32_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The Adler-32 checksum of RFC 1950, which zlib uses. All of it is here.

`go run ./cmd/portcheck hash/adler32` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New() hash.Hash32` | `func New() Digest` | a hash has no memory of its own: the value is returned, and `&h` is the `hash.Hash32` (`std/hash/PORT.md`) |
| `digest` | `Digest` | exported, so that a program can name it and its tags |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte` | it appends. It never fails, and fits the interface `encoding.BinaryAppender` all the same (SPEC §6) |
| `MarshalBinary() ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte` | new memory; it never fails |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant InvalidIdentifier, InvalidSize` | the method of `encoding.BinaryUnmarshaler`: the hash takes no memory |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, freed with `hash.Free`; it never fails |

The state that `MarshalBinary` gives is Go's, byte for byte.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| "hash/adler32: invalid hash state identifier" | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | none |
| "hash/adler32: invalid hash state size" | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |

## Memory

- `MarshalBinary(a)` allocates: freed with `free(b, a)`.
- `Clone(a)` allocates: one block, freed with `hash.Free(c, a)`.
- `Sum` and `AppendBinary` append to the array that they are given, through its allocator.
- Nothing else takes memory.

## SIMD

Go has no assembly for this package. The versions with vectors are in `adler32_simd.vare`; Go's loop stays in `update`, in `adler32.vare`, which runs it with `-no-simd` and for data of less than 128 bytes, and has a copy of its own in `adler32_simd_test.vare` as `updateGeneric`, the reference of the test. They are written from the two sums themselves: after a block of n bytes `s1` has grown by their sum, and `s2` by n times the `s1` from before and by each byte times its distance from the end of the block. Measured in `docs/SIMD.md`.

| Function | With vectors |
|---|---|
| `update`, under `Checksum` and `Write` | from 128 bytes on, blocks of 16 bytes, their sums in columns of 16 bits, the columns weighted by 16 down to 1; with AVX2, from 256 bytes on, blocks of 32. The remainders are taken often enough that no sum overflows |
| `hasMagic` | none: it compares four bytes |

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `adler32_test.go` | 3, and 1 benchmark | 3 | the benchmark (step 25.1) |

- All rows of `golden` are here with their checksums and states. The helper `then` joins the two strings where Go has `+`.
- `TestHashInterface` runs the tests of `std/internal/testhash`.

`varemara_test.vare` has 5 tests, written for this port: `TestTags` (the two tags by their routes, and that a hash stays as it was), `TestMemory`, `TestNoMemory`, `TestCopy` (a hash as the writer of `io.Copy` and of a `MultiWriter`) and `TestLengths` (around every `nmax` bytes).

`adler32_simd_test.vare` has 2 more: `TestUpdateSIMD` compares the versions with vectors with Go's loop through `testing/simdtest`, from many starting states, and `TestUpdateSIMDLong` at the lengths around their chunks and `nmax`, with every byte 255; the file has the benchmarks. 10 tests in all.
