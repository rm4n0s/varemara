# `unicode/utf8`, ported

Source: Go 1.27.3, `reference/go/src/unicode/utf8` (`utf8.go`, `utf8_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The whole package: the constants and every function. It imports nothing but `unsafe`, as Go's imports nothing.

`go run ./cmd/portcheck unicode/utf8` prints nothing for this package: 19 exported names in Go, 19 here.

## Changed

| Go | Here | Why |
|---|---|---|
| `func AppendRune(p []byte, r rune) []byte` | `func AppendRune(p [dynamic]byte, r rune) [dynamic]byte` | a function that appends to a slice it was given works on a dynamic array (SPEC §17.1); `p = append(p, ...)` is a statement of its own, so the function assigns and then returns |
| `RuneCountInString(string(p[n:]))` in `RuneCount` | `RuneCountInString(unsafe.String(&p[n], np-n))` | there is no conversion from bytes to a string; the string is a view of the bytes, which Go's compiler makes of the conversion too |
| `func word[T string \| []byte](s T) uintptr` | `word(s []byte)` and `wordString(s string)` | a value of a type parameter is not indexed |
| `p = p[:len(p):len(p)]` at the start of `Valid` | left out | it tells Go's compiler something about the capacity; there is no slice expression with three indexes |
| one decision of 7 conditions for a rune of 4 bytes in `Valid` and in `ValidString` | two decisions, of 3 and of 4 | a program with the safety profile has at most six conditions in one (SPEC §22.8, SP-8), and this package has to be in it |

`runtime.decodeRune` (`std/runtime/string.vare`, from Go's `runtime/utf8.go`) stays as it is: the runtime decodes the runes of a `range` loop over a string, and cannot import this package, since every package needs the runtime. The two are compared by `TestSequencing`, `TestRuntimeConversion` and `TestDecodeInvalidSequence`.

`internal/jsonwire` had `DecodeRune`, `EncodeRune`, `RuneLen` and the constants of this package until it existed (step 10.7): they are gone, and `encoding/json` and `internal/jsonwire` call this package.

## Left out

Nothing.

## Errors and their tags

None: no function of the package can fail. What is no UTF-8 is the rune `RuneError` with the width 1.

## Memory

- No function takes memory: none has an allocator, and `TestRuneCountNonASCIIAllocation` runs `RuneCount` with an allocator that counts.
- `AppendRune(p, r)` grows `p` through the allocator that the dynamic array holds, as `append` does; the zero value of a dynamic array takes `context.allocator` at its first append.
- `EncodeRune(p, r)` writes into `p`, which must have room for the rune (`UTFMax` bytes are always enough); too little room is a panic, as an index out of range is.

## SIMD

Go has no assembly for this package. The versions with vectors (step 25.4, SPEC §17.4) are in `simd.vare`; the ported code of each keeps its body under its name with the suffix `Generic`, and is what runs with `-no-simd` and for fewer than 128 bytes (256 for `ValidString`). `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`.

| Function | With vectors | Where the method comes from |
|---|---|---|
| `Valid`, `ValidString` | the ASCII at the start looked at once, 64 bytes a turn, 128 with AVX2 from 1024 bytes on. When 128 bytes or more are left from the first that is not ASCII, they are validated 16 or 32 at once with three lookups for each byte, and the check stops at the first 64 bytes with an error; fewer are the ported code's | John Keiser and Daniel Lemire, "Validating UTF-8 In Less Than One Instruction Per Byte" (`NOTICE`) |
| `RuneCount`, `RuneCountInString` | the ASCII at the start counted at once; the rest validated as above while the continuation bytes are counted. From the first 64 bytes with an error the ported code goes on, from the start of the rune before them | the same; the count of the bytes that are no continuation |

The lookups need SSSE3 on x86-64 (`cpu.SSSE3`) or NEON on arm64: without them data that is not ASCII goes through the ported code. `DecodeLastRune` and `DecodeLastRuneInString` go back at most `UTFMax` bytes, too short for vectors. `FullRune`, `DecodeRune`, `EncodeRune`, `AppendRune`, `RuneLen`, `RuneStart` and `ValidRune` look at one rune: no loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `utf8_test.go` | 15 tests, 33 benchmarks | 15 | the 33 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `example_test.go` | 16 examples | | all: a test file of examples |

The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

`simd_test.vare`, written for this port, has 6 more tests, which compare the versions with vectors with the ported code (21 tests in all): `TestUTF8SIMD` (random bytes and ASCII on every length 0 to 257 at 64 offsets, through `testing/simdtest`), `TestASCIIPrefixSIMD` (where the search for the first block of 64 bytes with a byte that is not ASCII stops), `TestWellFormedSIMD` (the same with data that is UTF-8), `TestBrokenEverywhereSIMD` (28 wrong and right sequences written at every place of text, so also cut off by its end), `TestSequencesSIMD` (every sequence of four of 19 bytes at which the rules change) and `TestRuneCountLongSIMD` (more continuation bytes than the counters hold). It has the benchmarks too.

How the tests are ported:

- They are tests of the package itself (`package utf8`); Go's are in `utf8_test` with a dot import.
- `[]byte(s)` is `bytesOf(s)`, a copy in temporary memory with one byte of room after it, as Go's conversion has for these strings (`TestDecodeRune` reads `b[0:cap(b)]`); `string(b)` is `str(b)`, a view; `a + b` is `cat(a, b)`; `strings.Repeat` is `repeat`; `bytes.Equal` is `equal`.
- `TestRuntimeConversion` compares `RuneCountInString` and `DecodeRuneInString` with a `range` loop; Go's also compares with `[]rune(s)`, a conversion that Varemara does not have.
- `TestRuneCountNonASCIIAllocation` counts with `mem.NewFailing(-1)` as the allocator and the temporary allocator of the calls, in place of `testing.AllocsPerRun`.
- `TestValid` builds the 500 cases that Go's `init` function adds to the table inside the test.
- The verbs `%#04x`, `%U` and `%#U` are `%x`: the tests have a small formatter of their own until `fmt` exists.
