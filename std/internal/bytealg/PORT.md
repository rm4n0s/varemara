# `internal/bytealg`, ported

Source: Go 1.27.3, `reference/go/src/internal/bytealg` (`bytealg.go`, `compare_generic.go`, `count_generic.go`, `equal_generic.go`, `index_generic.go`, `indexbyte_generic.go`, `lastindexbyte_generic.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the functions over bytes that `bytes` and `strings` are built on: to find a byte, to count it, to compare two slices, and the search of Rabin and Karp. Go has each of them twice, in assembly for the processors that it knows well and in Go for the others. What is here is the Go: the seven files that a build for a processor without assembly has. It came with `bytes` (step 11.11), and `strconv` calls it since then.

Only the packages of the library can import it (SPEC §4.1): a program that imports `internal/bytealg` gets a diagnostic at the import.

`go run ./cmd/portcheck internal/bytealg` prints nothing for this package: all 17 exported names of Go's package are here.

The files have Go's names (ending in `.vare`), Go's declarations and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func MakeNoZero(n int) []byte`, a function of the runtime that returns memory which is not zeroed | `func MakeNoZero(n int, a mem.Allocator = context.allocator) []byte`, which is `make([]byte, n, a)` | new memory comes from an allocator, and a block of an allocator is zero (SPEC §11.2). The callers write every byte, so they lose nothing but the time of the zeroing |
| `string(s[:n]) == string(sep)` in `IndexRabinKarp` and `LastIndexRabinKarp`, which are generic over `string \| []byte` | `same(s[:n], sep)`, a function of the package that compares two values of the type byte by byte | there is no conversion of bytes to a string, and none is needed to compare |
| `string(a) == string(b)` in `Equal` | `view(a) == view(b)`: two strings over the same bytes, without a copy | the same; the comparison is the one of the runtime, as in Go |
| `goto samebytes` in `Compare` | the loop stands under the condition turned round | Varemara has no `goto` |
| `runtime_cmpstring` is the runtime's `cmpstring` under another name (`go:linkname`) | a function of this package with the same body | a comparison of strings with `<` is compiled to the runtime's own function here, which does not call this package |
| the constants `offsetX86HasAVX2` and the others, the places of the fields of `internal/cpu` for the assembly | not here | there is no assembly |

`Index`, `IndexString` and `Cutover` panic with "unimplemented", as in Go's `index_generic.go`, and `MaxLen` and `MaxBruteForce` are 0: that is how the package says that it has no fast `Index`, and `bytes.Index` then never calls the three.

## Left out

Nothing of Go's exported names. Of its files: the `*_native.go` files, which declare the functions of the assembly; `index_amd64.go`, `index_arm64.go`, `index_loong64.go`, `index_ppc64x.go` and `index_s390x.go`, which set `MaxLen` and `Cutover` for a processor; and the 46 files of assembly (see "SIMD").

## Errors and their tags

None: no function of the package fails.

## Memory

- `MakeNoZero(n, a)` allocates: the slice is one block of `a`, which the caller frees with `free(b, a)`.
- No other function takes memory.

## SIMD

Every function of this package is a loop over bytes, and this is where the vectors of `bytes`, `strings` and `strconv` go (SPEC §17.4; step 25.2). Go has 46 files of assembly for them, for eleven kinds of processor: 11 of `compare`, 8 of `count`, 11 of `equal`, 5 of `index` and 11 of `indexbyte`. For amd64 and arm64, the two that Varemara's native backend knows: `compare_amd64.s`, `count_amd64.s`, `equal_amd64.s`, `index_amd64.s`, `indexbyte_amd64.s` (SSE2, and AVX2 when the processor has it), and the five `_arm64.s` files (NEON). Their method is read for step 25.2; their text is not ported.

- `IndexByte`, `IndexByteString`: compare 16 or 32 bytes with the byte at once, take the mask of the equal ones, and count its trailing zeros.
- `LastIndexByte`, `LastIndexByteString`: the same from the end, with the leading zeros. Go has no assembly for the two.
- `Count`, `CountString`: the same compare, and the number of bits of each mask added up (`POPCNT`).
- `Equal`: compare 16 or 32 bytes of each slice, and stop at the first mask that is not full.
- `Compare`, `CompareString`: the same, and the first byte that differs decides.
- `Index`, `IndexString`: the first and the last byte of the needle compared at once, each at 16 or 32 places, and the places where both match checked. With it `MaxLen`, `MaxBruteForce` and `Cutover` get values, and `bytes.Index` takes its faster paths.
- `IndexRabinKarp`, `LastIndexRabinKarp`: a rolling hash, one byte at a step, each step needing the one before. Not for vectors.

The bodies that are here stay as `...Generic` then, and `bytealg_test.vare` is written for that day: it compares every function with the plainest loop over every length up to 70 at several offsets.

## Tests

Go's package has no tests of its own; the tests of `bytes` and `strings` reach it. Five tests are written for this port (`bytealg_test.vare`): `TestIndexByte` (the six functions that find and count one byte), `TestCompareEqual` (`Compare`, `CompareString`, `Equal`, with one byte changed at each place in turn), `TestRabinKarp` (both searches, over slices and over strings), `TestGeneric` (the two constants that say there is no fast `Index`) and `TestMakeNoZero` (one block, which is zero and which `free` gives back). They run under the tracking allocator and the sanitizers.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| (none) | 0 | | |
