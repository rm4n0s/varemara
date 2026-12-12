# `unicode/utf16`, ported

Source: Go 1.27.3, `reference/go/src/unicode/utf16` (`utf16.go`, `export_test.go`, `utf16_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The whole package: `IsSurrogate`, `DecodeRune`, `EncodeRune`, `RuneLen`, `Encode`, `AppendRune` and `Decode`. It imports `mem` for the type of the allocator; Go's imports nothing.

`go run ./cmd/portcheck unicode/utf16` prints nothing for this package: 7 exported names in Go, 7 here.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Encode(s []rune) []uint16` | `func Encode(s []rune, a mem.Allocator = context.allocator) []uint16` | new memory |
| `func Decode(s []uint16) []rune` | `func Decode(s []uint16, a mem.Allocator = context.allocator) []rune` | new memory |
| `func AppendRune(a []uint16, r rune) []uint16` | `func AppendRune(a [dynamic]uint16, r rune) [dynamic]uint16` | a function that appends to a slice it was given works on a dynamic array (SPEC §17.1); `a = append(a, ...)` is a statement of its own, so each case assigns and then returns |
| `Encode` counts every rune from `0x10000` on as two words, also one above `MaxRune`, which becomes one word, and returns the first part of what it allocated | the count is exact (`surrSelf <= v && v <= maxRune`) | the result is the whole block, `len` and `cap` the same: the caller frees what it got |
| `Decode` makes a buffer for up to 64 runes, which can live on the stack, and `decode` appends to it and returns it | `Decode` counts the runes, takes one block of exactly that length, and `decode(s, buf)` writes into it | there is no memory of the stack that can be returned, and a result that was appended to would be a dynamic array; counted first it is a slice of one block |
| the local variable `a` of `Encode` | `out` | `a` is the allocator |

## Left out

Nothing.

## Errors and their tags

None: no function of the package can fail. What cannot be encoded or decoded is the replacement character U+FFFD, as in Go, and `RuneLen` gives -1 for a rune that is no character.

## Memory

- `Encode(s, a)` allocates: the words are one block of `a`, which the caller frees with `free(out, a)`.
- `Decode(s, a)` allocates: the runes are one block of `a`, which the caller frees with `free(out, a)`. In Go a result of up to 64 runes costs nothing when the compiler can keep it on the stack; here it is always one block.
- Nothing in gives a slice that is empty and not nil, as in Go, and takes no memory; `free` of it does nothing.
- `AppendRune(a, r)` grows `a` through the allocator that the dynamic array holds, as `append` does; the zero value of a dynamic array takes `context.allocator` at its first append.
- `IsSurrogate`, `DecodeRune`, `EncodeRune` and `RuneLen` take no memory. No function uses `context.temp`.

## SIMD

Go has no assembly for this package. The versions with vectors (step 25.4, SPEC §17.4) are in `simd.vare`; the ported code of each keeps its body under its name with the suffix `Generic`, and is what runs with `-no-simd` and for fewer than 64 words or 128 runes. `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`.

| Function | With vectors | Where the method comes from |
|---|---|---|
| `Decode` | the words at the start that are no surrogate found and widened to runes, 8 or 16 at once; the ported code does the rest | the usual range comparisons |
| `Encode` | the runes at the start that are one word each found and narrowed to words, 8 or 16 at once; the ported loop does the rest | the same |

`IsSurrogate`, `DecodeRune`, `EncodeRune`, `RuneLen` and `AppendRune` look at one rune: no loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `utf16_test.go` | 9 tests, 8 benchmarks | 9 | the 8 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `export_test.go` | the names of the constants for the tests | all | |

And 2 of this package: `TestAllocationsEncode` (one block for each call, counted with an allocator) and `TestNothing` (nothing in gives an empty slice that is not nil and takes no memory). The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

`simd_test.vare`, written for this port, has 2 more tests (13 in all), `TestDecodeSIMD` and `TestEncodeSIMD`: each version against the ported code with `testing/simdtest`, with few and with many surrogates and runes that are not one word. It has the benchmarks too.

How the tests are ported:

- They are tests of the package itself (`package utf16`); Go's are in `utf16_test` with a dot import. `export_test.vare` is Go's file.
- `TestAllocationsDecode` is turned round: Go's says that `Decode` allocates nothing (`testing.AllocsPerRun`, with the buffer on the stack), this one that it allocates exactly once for each call and gives a block of exactly the length of the result, counted with `mem.NewFailing(-1)`.
- `TestEncode`, `TestDecode` and `TestAppendRune` free what they get, and `TestEncode` also checks that the result is the whole block.
- `slices.Equal` is a function `equal` of the test file: `slices` comes with step 11.7.
- A message that printed a slice with `%x` names the number of the case and the lengths; `%#x`, `%#U` and `%q` of a rune are `%x`: the tests have a small formatter of their own until `fmt` exists.

`internal/jsonwire` had `IsSurrogate` and `DecodeSurrogates` of its own until this step: they are gone, and it calls `utf16.IsSurrogate` and `utf16.DecodeRune`, as Go's `encoding/json` does.
