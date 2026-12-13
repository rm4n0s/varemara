# `hash/fnv`, ported

Source: Go 1.27.3, `reference/go/src/hash/fnv` (`fnv.go`, `fnv_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The hash functions FNV-1 and FNV-1a of Glenn Fowler, Landon Curt Noll and Phong Vo, with 32, 64 and 128 bits. All of it is here.

`go run ./cmd/portcheck hash/fnv` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New32() hash.Hash32`, `New32a` | `func New32() Sum32`, `New32a() Sum32a` | a hash has no memory of its own: the value is returned, and `&h` is the `hash.Hash32` (`std/hash/PORT.md`) |
| `func New64() hash.Hash64`, `New64a` | `func New64() Sum64`, `New64a() Sum64a` | the same |
| `func New128() hash.Hash`, `New128a` | `func New128() Sum128`, `New128a() Sum128a` | the same |
| `sum32`, `sum32a`, `sum64`, `sum64a`, `sum128`, `sum128a` | `Sum32`, `Sum32a`, `Sum64`, `Sum64a`, `Sum128`, `Sum128a` | exported, so that a program can name them and their tags |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte` | it appends. It never fails, and fits the interface `encoding.BinaryAppender` all the same (SPEC §6) |
| `MarshalBinary() ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte` | new memory; it never fails |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant InvalidIdentifier, InvalidSize` | the method of `encoding.BinaryUnmarshaler`: the hash takes no memory |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, freed with `hash.Free`; it never fails |

The zero value of the types is no start of a hash: it comes from a `New` function or from `Reset`. The state that `MarshalBinary` gives is Go's, byte for byte.

## Left out

Nothing.

## Errors and their tags

Each of the six types has both tags.

| Go | Here | Metadata |
|---|---|---|
| "hash/fnv: invalid hash state identifier" | the tag `InvalidIdentifier` of `UnmarshalBinary` of `Sum32`, `Sum32a`, `Sum64`, `Sum64a`, `Sum128`, `Sum128a` | none |
| "hash/fnv: invalid hash state size" | the tag `InvalidSize` of the same six methods | `size`, `want` |

## Memory

- `MarshalBinary(a)` allocates: freed with `free(b, a)`.
- `Clone(a)` allocates: one block, freed with `hash.Free(c, a)`.
- `Sum` and `AppendBinary` append to the array that they are given, through its allocator.
- Nothing else takes memory.

## SIMD

Go has no assembly for this package.

- `Write` of the six types is a loop over bytes, and each step needs the result of the one before: the hash of a byte string cannot be split into parts that vectors work on side by side. Vectors help only where several strings are hashed at once, which no function of the package does.
- `hasMagic` compares four bytes.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fnv_test.go` | 14, and 6 benchmarks | 14 | the benchmarks (step 25.1) |

- All 24 rows of the six tables are here with their hashes and states.
- The functions `make32` to `make128a` give the tests a `hash.Hash` in memory of `context.temp`, where Go's use `New32` and the others.
- `encoding/binary` in `testIntegrity` is `internal/byteorder`; the interface `binaryState` stands for the three of `encoding`.
- `TestHashInterface` runs the tests of `std/internal/testhash` for the six types.

`varemara_test.vare` has 9 tests, written for this port: `TestTags32` to `TestTags128a` (the two tags of each type by their routes, and that a hash stays as it was), `TestMemory`, `TestNoMemory` and `TestCopy` (a hash as the writer of `io.Copy`).
