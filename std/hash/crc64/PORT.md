# `hash/crc64`, ported

Source: Go 1.27.3, `reference/go/src/hash/crc64` (`crc64.go`, `crc64_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The 64-bit cyclic redundancy check, for the polynomials ISO, ECMA and any other. All of it is here.

`go run ./cmd/portcheck hash/crc64` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(tab *Table) hash.Hash64` | `func New(tab *Table) Digest` | a hash has no memory of its own: the value is returned, and `&h` is the `hash.Hash64` (`std/hash/PORT.md`) |
| `func MakeTable(poly uint64) *Table` | `func MakeTable(poly uint64, a mem.Allocator = context.allocator) *Table` | new memory for a polynomial that is neither `ISO` nor `ECMA` |
| `digest` | `Digest` | exported, so that a program can name it and its tags |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte` | it appends. It never fails, and fits the interface `encoding.BinaryAppender` all the same (SPEC §6) |
| `MarshalBinary() ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte` | new memory; it never fails |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant InvalidIdentifier, InvalidSize, TableMismatch` | the method of `encoding.BinaryUnmarshaler`: the hash takes no memory |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, freed with `hash.Free`; it never fails |

- **The tables of ISO and ECMA are variables of the package** (16 KB each), filled once at their first use (`sync.Once`), and not blocks of an allocator.
- **The eight tables of another polynomial**, which Go's `update` makes for every call with 2048 bytes or more, are on the stack of the function `extendedUpdate` (16 KB), where Go takes them from the heap. The inner loop of `update` is the function `slicingUpdate`; the limits (64 and 2048 bytes) are Go's.
- `populateTable` is the loop of Go's `makeTable`, and `makeSlicingBy8Table` fills the tables that it is given.
- The state that `MarshalBinary` gives is Go's, byte for byte.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| "hash/crc64: invalid hash state identifier" | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | none |
| "hash/crc64: invalid hash state size" | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |
| "hash/crc64: tables do not match" | the tag `TableMismatch` of `Digest.UnmarshalBinary` | none |

## Memory

- `MakeTable(poly, a)` allocates for a polynomial that is neither `ISO` nor `ECMA`: one block of `a`, freed with `free(t, a)`. For those two it returns the table of the package, the same at every call, **which must not be freed**.
- `MarshalBinary(a)` allocates: freed with `free(b, a)`.
- `Clone(a)` allocates: one block, freed with `hash.Free(c, a)`.
- `Sum` and `AppendBinary` append to the array that they are given, through its allocator.
- Nothing else takes memory. A `Digest` keeps the pointer to its table: free a table after the last use of its hashes.

## SIMD

Go has no assembly for this package. Loops over bytes:
- `slicingUpdate`: eight bytes at a time through eight tables. For ISO and ECMA, from 128 bytes on and on a processor with the multiplication without carries, `foldUpdate` in `crc64_simd.vare` folds 16 or 64 bytes at a time in its place (step 25.10; after V. Gopal et al., `NOTICE`). `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`. Another polynomial has no constants.
- The loop at the end of `update`: a byte at a time through one table, for what is left over and for short data.
- `update` compares the table with those of ECMA and ISO, 2 KB each, at every call with 64 bytes or more: the comparison of memory of the runtime.
- `populateTable` and `makeSlicingBy8Table` run once for each table, the second at every long call for another polynomial.
- `hasMagic` compares four bytes.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `crc64_test.go` | 4, and 1 benchmark | 4 | the benchmark (step 25.1) |

- All rows of `golden` are here with both checksums and both states.
- `TestCRC64Hash` runs the tests of `std/internal/testhash`.

`varemara_test.vare` has 5 tests, written for this port: `TestTags` (the three tags by their routes, and that a hash stays as it was), `TestMemory`, `TestNoMemory`, `TestCopy` (a hash as the writer of `io.Copy` and of a `MultiWriter`) and `TestLengths` (both limits of `update` against the loop of one byte, with three polynomials).
