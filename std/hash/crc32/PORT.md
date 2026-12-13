# `hash/crc32`, ported

Source: Go 1.27.3, `reference/go/src/hash/crc32` (`crc32.go`, `crc32_generic.go`, `crc32_otherarch.go`, `crc32_test.go`, `example_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The 32-bit cyclic redundancy check, for the polynomials IEEE, Castagnoli, Koopman and any other. All of it is here but Go's versions for particular processors, which call assembly. In their place `crc32_simd.vare` has the version with vectors of IEEE and of Castagnoli (step 25.9).

`go run ./cmd/portcheck hash/crc32` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(tab *Table) hash.Hash32` | `func New(tab *Table) Digest` | a hash has no memory of its own: the value is returned, and `&h` is the `hash.Hash32` (`std/hash/PORT.md`) |
| `func NewIEEE() hash.Hash32` | `func NewIEEE() Digest` | the same |
| `func MakeTable(poly uint32) *Table` | `func MakeTable(poly uint32, a mem.Allocator = context.allocator) *Table` | new memory for a polynomial that is neither `IEEE` nor `Castagnoli` |
| `digest` | `Digest` | exported, so that a program can name it and its tags |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte` | it appends. It never fails, and fits the interface `encoding.BinaryAppender` all the same (SPEC §6) |
| `MarshalBinary() ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte` | new memory; it never fails |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant InvalidIdentifier, InvalidSize, TableMismatch` | the method of `encoding.BinaryUnmarshaler`: the hash takes no memory |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, freed with `hash.Free`; it never fails |

- **The tables of the package are variables of the package**, filled once at their first use (`sync.Once`), and not blocks of an allocator: the slicing-by-8 tables of the two polynomials (8 KB each) and the table of Castagnoli (1 KB). So no call of `MakeTable(IEEE)`, `New` or `Update` takes memory. `slicingPopulateTable` is the body of Go's `slicingMakeTable` for memory that is there.
- **`IEEETable` points to constant data** (`table.vare`), which Go computes when the program starts. `TestIEEETable` compares it with the computed one.
- `castagnoliInitOnce` and `ieeeInitOnce` are functions over a `sync.Once`; Go's `sync.OnceFunc` would be a block of memory here.
- The state that `MarshalBinary` gives is Go's, byte for byte.

## Left out

| What | Why |
|---|---|
| `crc32_arm64.go`, `crc32_loong64.go`, `crc32_ppc64le.go`, `crc32_s390x.go` and their assembly, `crc32_amd64.s`, `gen.go`, `gen_const_ppc64le.go` | assembly is not ported (SPEC §17.1); see "SIMD" |
| `crc32_otherarch.go` | every processor has the file `crc32_simd.vare` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| "hash/crc32: invalid hash state identifier" | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | none |
| "hash/crc32: invalid hash state size" | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |
| "hash/crc32: tables do not match" | the tag `TableMismatch` of `Digest.UnmarshalBinary` | none |

## Memory

- `MakeTable(poly, a)` allocates for a polynomial that is neither `IEEE` nor `Castagnoli`: one block of `a`, freed with `free(t, a)`. For those two it returns the table of the package, the same at every call, **which must not be freed**.
- `MarshalBinary(a)` allocates: freed with `free(b, a)`.
- `Clone(a)` allocates: one block, freed with `hash.Free(c, a)`.
- `Sum` and `AppendBinary` append to the array that they are given, through its allocator.
- Nothing else takes memory. A `Digest` keeps the pointer to its table: free a table after the last use of its hashes.

## SIMD

The version with vectors (step 25.9) is in `crc32_simd.vare`: the functions of Go's `crc32_amd64.go`, `archUpdateIEEE` with its `ieeeCLMUL` and the same for Castagnoli, which `crc32.go` chooses when `archAvailable` says so. `slicingUpdate` keeps its body. `docs/SIMD.md` has the numbers. `simd_test.vare`, written for Varemara, compares each version with the ported code.

| Ported function | With vectors | How |
|---|---|---|
| `slicingUpdate`, for IEEE and Castagnoli | `foldCLMUL`, behind `cpu.Has(cpu.PCLMUL)` or `PMULL`, from 64 bytes on | 64 bytes folded at a time, then 16, then the reduction of Barrett: Go's `ieeeCLMUL` of `crc32_amd64.s` with the constants of the polynomial as parameters, after V. Gopal et al., "Fast CRC Computation for Generic Polynomials Using PCLMULQDQ Instruction" (`NOTICE`) |

- Go has the CRC32 instruction of SSE4.2 for Castagnoli, which `simd` does not have. The folding with the constants of that polynomial takes its place.
- **Without versions** (`docs/SIMD.md`, "Step 25.9: without a version"): `simpleUpdate`, for other polynomials, has the table of a polynomial and not its constants. `simplePopulateTable` and `slicingPopulateTable` run once for each table. `hasMagic` compares four bytes.

What Go's assembly does:

| File | What it does |
|---|---|
| `crc32_amd64.s` | IEEE (`ieeeCLMUL`): folds 64 bytes at a time with PCLMULQDQ, and with AVX-512 and VPCLMULQDQ more at once where the processor has them; from 64 bytes on, the rest by slicing. Castagnoli (`castagnoliSSE42`, `castagnoliSSE42Triple`): the CRC32 instruction of SSE4.2, eight bytes at a time, and on three parts of the data at once from 504 and from 4032 bytes on, joined through tables |
| `crc32_arm64.s` | the CRC32 and CRC32C instructions, for the two polynomials |
| `crc32_loong64.s` | the CRC instructions of LoongArch, for the two polynomials |
| `crc32_ppc64le.s`, `crc32_table_ppc64le.s` | folding with VPMSUMD, and slicing by 8, for the two polynomials |
| `crc32_s390x.s` | folding with the vector facility (VGFMAG), for the two polynomials |

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `crc32_test.go` | 9, and 1 benchmark | 9 | the benchmark (step 25.1) |
| `example_test.go` | 1 example | 1, as `TestMakeTableExample` | |

- All 33 rows of `golden` are here with both checksums and both states.
- `TestArchIEEE` and `TestArchCastagnoli` compare the versions with vectors with slicing by 8, on a processor with the multiplication without carries; without it they end at once, as Go's are skipped.
- `TestCastagnoliRace` starts a thread where Go's has a goroutine, and joins it.
- The random numbers of `testCrossCheck` are SplitMix64 with a fixed seed in place of `math/rand`.
- `TestHashInterface` runs the tests of `std/internal/testhash`.

`varemara_test.vare` has 8 tests, written for this port: `TestTags` (the three tags by their routes, and that a hash stays as it was), `TestMemory`, `TestNoMemory`, `TestCopy` (a hash as the writer of `io.Copy` and of a `MultiWriter`), `TestIEEETable`, `TestMakeTableExample`, `TestUpdate` and `TestThreads`.
