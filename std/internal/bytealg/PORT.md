# `internal/bytealg`, ported

Source: Go 1.27.3, `reference/go/src/internal/bytealg` (`bytealg.go`, `compare_generic.go`, `count_generic.go`, `equal_generic.go`, `index_generic.go`, `indexbyte_generic.go`, `lastindexbyte_generic.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the functions over bytes that `bytes` and `strings` are built on: to find a byte, to count it, to compare two slices, and the search of Rabin and Karp. Go has each of them twice, in assembly for the processors that it knows well and in Go for the others. What is ported is the Go: the seven files that a build for a processor without assembly has. It came with `bytes` (step 11.11), and `strconv` calls it since then. Where Go has assembly, this package has a version with vectors (step 25.2), in files of its own: `indexbyte.vare`, `lastindexbyte.vare`, `count.vare`, `compare.vare` and `index.vare`.

Only the packages of the library can import it (SPEC §4.1): a program that imports `internal/bytealg` gets a diagnostic at the import.

`go run ./cmd/portcheck internal/bytealg` prints nothing for this package: all 17 exported names of Go's package are here.

The ported files have Go's names (ending in `.vare`), Go's declarations and Go's comments. The names of Go are those of the versions with vectors; the ported bodies have the suffix `Generic`, and are what runs with `-no-simd` and for short data.

## Changed

| Go | Here | Why |
|---|---|---|
| `func MakeNoZero(n int) []byte`, a function of the runtime that returns memory which is not zeroed | `func MakeNoZero(n int, a mem.Allocator = context.allocator) []byte`, which is `make([]byte, n, a)` | new memory comes from an allocator, and a block of an allocator is zero (SPEC §11.2). The callers write every byte, so they lose nothing but the time of the zeroing |
| `string(s[:n]) == string(sep)` in `IndexRabinKarp` and `LastIndexRabinKarp`, which are generic over `string \| []byte` | `same(s[:n], sep)`, a function of the package that compares two values of the type byte by byte | there is no conversion of bytes to a string, and none is needed to compare |
| `string(a) == string(b)` in `Equal` | `view(a) == view(b)`: two strings over the same bytes, without a copy | the same; the comparison is the one of the runtime, as in Go |
| `goto samebytes` in `Compare` | the loop stands under the condition turned round | Varemara has no `goto` |
| `runtime_cmpstring` is the runtime's `cmpstring` under another name (`go:linkname`) | a function of this package with the same body | a comparison of strings with `<` is compiled to the runtime's own function here, which does not call this package |
| the constants `offsetX86HasAVX2` and the others, the places of the fields of `internal/cpu` for the assembly | not here | there is no assembly |

`Index`, `IndexString` and `Cutover` are those of Go's `index_amd64.go`: `MaxLen` is 64 (Go: 63 with AVX2 and 31 without), `MaxBruteForce` is 64 and `Cutover(n)` is `(n+16)/8`, so that `bytes.Index` and `strings.Index` take their faster paths. Go's `index_generic.go` has no search, only a panic, and `MaxLen` 0; so the reference `IndexGeneric` is what `bytes.Index` and `strings.Index` do then (from `bytes.go` and `strings.go`): `IndexByte` for the first byte, a look at the second, and the search of Rabin and Karp after too many wrong places. With `-no-simd` `MaxLen` is 0 again. `MaxBruteForce` is a constant and stays 64: `IndexRune` may then call `Index`, which runs `IndexGeneric`.

## Left out

Nothing of Go's exported names. Of its files: the `*_native.go` files, which declare the functions of the assembly; `index_arm64.go`, `index_loong64.go`, `index_ppc64x.go` and `index_s390x.go`, which set `MaxLen` and `Cutover` for a processor (`index.vare` has the values of `index_amd64.go` for every target); and the 46 files of assembly (see "SIMD").

## Errors and their tags

None: no function of the package fails.

## Memory

- `MakeNoZero(n, a)` allocates: the slice is one block of `a`, which the caller frees with `free(b, a)`.
- No other function takes memory.

## SIMD

Every function of this package is a loop over bytes. Go has 46 files of assembly for them, for eleven kinds of processor: 11 of `compare`, 8 of `count`, 11 of `equal`, 5 of `index` and 11 of `indexbyte`. Their text is not ported. The versions here are written in Varemara with `simd` (SPEC §17.4), and measured in `docs/SIMD.md`. `simd.Enabled()` chooses them; with `-no-simd` the ported bodies run.

| Function | With vectors | Where the method comes from |
|---|---|---|
| `IndexByte`, `IndexByteString` | the first 16 bytes compared in the function itself, before any call, so that an early byte costs little; then 16 bytes at once and the mask of the equal ones counted from its low end; 64 bytes a turn from 64 on; with AVX2 128 a turn | Go's `indexbyte_amd64.s` |
| `LastIndexByte`, `LastIndexByteString` | the same from the end, with the highest bit of the mask | the same; Go has no assembly for the two |
| `Count`, `CountString` | from 256 bytes on (the loop below); counters of 8 bits, 16 or 32 of them, emptied before they are full; AVX2 too | Go's `count_amd64.s`, and the usual counters |
| `Compare`, `CompareString` | the first 16 bytes here, the rest with the runtime's comparison of strings: `memcmp` of the C library, or the SSE2 routine of the native runtime | the vector compare of Go's `compare_amd64.s` |
| `Index`, `IndexString` | the first and the last byte of `b` compared at 16 places at once, 64 with AVX2, and the places where both match compared whole; the search of Rabin and Karp takes over when too many are wrong | Wojciech Muła, "SIMD-friendly Rabin-Karp" (`NOTICE`) |
| `Equal` | none: the ported body is the runtime's comparison already, which a version with `simd` did not beat (`docs/SIMD.md`) | |
| `IndexRabinKarp`, `LastIndexRabinKarp`, `hashStr`, `hashStrRev` | none: a rolling hash, each step needing the one before | |
| `same` | none: it looks at a place where the hashes are equal, one byte after the other, for a type that is a string or a slice | |

The package also has the loops with vectors of the functions of `bytes` and `strings` that are no functions of this package in Go (step 25.3). None of them has a reference here: the ported code is in `bytes` and `strings`, and `simd_test.vare` compares each with a plain loop.

| Function, not in Go's package | What it does | Where the method comes from |
|---|---|---|
| `LastIndex`, `LastIndexString` (`lastindex.vare`) | the last place of a needle of 2 to 64 bytes: its first and last byte compared at 16 places at once, 64 with AVX2 | Muła's "SIMD-friendly Rabin-Karp" (`NOTICE`), from the end |
| `IndexAnyOf`, `LastIndexAnyOf`, `IndexInSet`, `SetBits`, with `ByteSet` (`set.vare`) | the first or the last byte of a set of ASCII characters, and the places of its bytes in 64 bytes as bits; they need `HasShuffle`, which is SSSE3 or NEON | Muła's "SIMDized check which bytes are in a set" (`NOTICE`) |
| `ScanLetters`, `FlipCase` (`ascii.vare`) | whether all bytes are ASCII and one is a letter of a case; the case of the letters changed | the usual range comparison |
| `IndexNotFold`, `IndexNonASCII` (`ascii.vare`) | how much of two slices of ASCII is the same without regard to case; the first byte that is not ASCII | the same |
| `WidenASCII` (`ascii.vare`) | whole blocks of 16 bytes of ASCII written as runes | the usual widening |
| `SpaceBits`, `CountFields` (`space.vare`) | the ASCII white space of 64 bytes as bits; the fields of the data counted | the usual range comparison and bit scan |
| `ByteBits` (`byte.vare`) | the places of one byte in 64 bytes as bits | the same |

No function reads outside its slices: a load is a slice of the data and checked like any other. Data of less than 16 bytes is read by a loop.

The functions that do the work of a search take a `string`, and a slice is viewed as one: a string goes to a function in two registers, and a slice goes there in memory, which through C cost more than the search of 64 bytes where the slice had just been made (`indexbyte.vare`).

A block that ends at its last byte is what `testing/simdtest` gives each version, and every version is compared with its reference on every length from 0 to 257 at 64 offsets and on random data.

## Tests

Go's package has no tests of its own; the tests of `bytes` and `strings` reach it. 22 tests are written for this port. `bytealg_test.vare`: `TestIndexByte` (the six functions that find and count one byte), `TestCompareEqual` (`Compare`, `CompareString`, `Equal`, with one byte changed at each place in turn), `TestRabinKarp` (both searches, over slices and over strings), `TestIndex` (`MaxLen`, `MaxBruteForce`, `Cutover`, and `Index`, `IndexString` and their references against the plainest loop) and `TestMakeNoZero` (one block, which is zero and which `free` gives back). `simd_test.vare`: `TestIndexByteSIMD`, `TestLastIndexByteSIMD`, `TestCountSIMD`, `TestCompareSIMD` and `TestIndexSIMD` (each version against the ported code with `testing/simdtest`), `TestCountLong` (more equal bytes than the counters hold) and `TestIndexOften` (the two bytes match at many places, at every place of a match, past the point where the search of Rabin and Karp takes over); and for the loops of `bytes` and `strings`, each against a plain loop, `TestScanLettersSIMD`, `TestFlipCaseSIMD`, `TestIndexNotFoldSIMD`, `TestIndexNonASCIISIMD`, `TestWidenASCIISIMD`, `TestCountFieldsSIMD`, `TestBitsSIMD`, `TestSetSIMD`, `TestByteSet` (every byte against every ASCII character) and `TestLastIndexSIMD`. They run under the tracking allocator and the sanitizers. It has the benchmarks too.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| (none) | 0 | | |
