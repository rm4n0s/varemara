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
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte cant` | it appends. It never fails, and has `cant` for the interface `encoding.BinaryAppender` |
| `MarshalBinary() ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte cant` | new memory |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant InvalidIdentifier, InvalidSize` | the method of `encoding.BinaryUnmarshaler`: the hash takes no memory |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner cant` | new memory, freed with `hash.Free` |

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

Go has no assembly for this package.

- `update` is a loop over bytes with two running sums: vectors add 16 or 32 bytes at once, the second sum with the weights 16 to 1 (or 32 to 1), and take the modulo before the sums can overflow, every `nmax` bytes as here (step 25.7).
- `hasMagic` compares four bytes.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `adler32_test.go` | 3, and 1 benchmark | 3 | the benchmark (step 25.1) |

- All rows of `golden` are here with their checksums and states. The helper `then` joins the two strings where Go has `+`.
- `TestHashInterface` runs the tests of `std/internal/testhash`.

`varemara_test.vare` has 5 tests, written for this port: `TestTags` (the two tags by their routes, and that a hash stays as it was), `TestMemory`, `TestNoMemory`, `TestCopy` (a hash as the writer of `io.Copy` and of a `MultiWriter`) and `TestLengths` (around every `nmax` bytes).
