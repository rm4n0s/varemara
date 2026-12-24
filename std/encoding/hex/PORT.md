# `encoding/hex`, ported

Source: Go 1.27.3, `reference/go/src/encoding/hex` (`hex.go`, and the tests `hex_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package writes bytes as hexadecimal characters and reads them back, in one call or as a stream, and makes the dump of `hexdump -C`. All of Go's package is here. Its two errors are tags.

`go run ./cmd/portcheck encoding/hex` prints nothing for this package.

The file has Go's name (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Decode(dst, src []byte) (int, error)` | `func Decode(dst, src []byte) int cant InvalidByte, Length` | a function returns its result or fails. The bytes that were decoded before the failure are in `dst`, as in Go, and their number is the metadata `n` |
| `func AppendEncode(dst, src []byte) []byte` | `func AppendEncode(dst [dynamic]byte, src []byte) [dynamic]byte` | appends to a dynamic array |
| `func AppendDecode(dst, src []byte) ([]byte, error)` | `func AppendDecode(dst *[dynamic]byte, src []byte) cant InvalidByte, Length` | see below |
| `func EncodeToString(src []byte) string` | `func EncodeToString(src []byte, a mem.Allocator = context.allocator) string` | new memory |
| `func DecodeString(s string) ([]byte, error)` | `func DecodeString(s string, a mem.Allocator = context.allocator) []byte cant InvalidByte, Length` | new memory. Go's returns the bytes that it decoded beside the error; here the error has their number, and a program that wants the bytes calls `Decode` or `AppendDecode` |
| `func Dump(data []byte) string` | `func Dump(data []byte, a mem.Allocator = context.allocator) string` | new memory |
| `func NewEncoder(w io.Writer) io.Writer` | `func NewEncoder(w io.Writer, a mem.Allocator = context.allocator) *Encoder` | new memory; see below |
| `func NewDecoder(r io.Reader) io.Reader` | `func NewDecoder(r io.Reader, a mem.Allocator = context.allocator) *Decoder` | the same |
| `func Dumper(w io.Writer) io.WriteCloser` | `func Dumper(w io.Writer, a mem.Allocator = context.allocator) *dumper` | the same |
| | `func (e *Encoder) Free()`, `func (d *Decoder) Free()`, `func (h *dumper) Free()` | not in Go, where the collector frees |

- **`AppendDecode` takes a pointer to the array.** Go's returns the extended buffer beside its error. A function that fails returns nothing here: with the array as a parameter and a result, `dst, err = AppendDecode(dst, src)` would leave the caller with an empty `dst` after a failure and lose the memory, and an array that had grown would be a block that is freed already in every other copy of it. Through the pointer the array of the caller is right after a failure too, and it has the bytes that were decoded before it, as in Go.
- **What a stream keeps is one block of the allocator, behind a pointer**, as for the readers and writers of `io` whose Go functions return an interface: the pointer is an `io.Reader` or an `io.Writer` wherever one is wanted. It is given back with the method `Free`, not with `free(p, a)`, because an encoder and a decoder hold the error that stopped them. `Free` does not call `Close`.
- **The types `Encoder` and `Decoder` are exported**, with the names that they have in `encoding/json`; Go has `encoder` and `decoder` behind the interface. A program can then ask for the tag of a Read, `err.Tag == hex.Decoder.Read.UnexpectedEOF`, which it cannot for a type that it cannot name, and can have a field of the type. The type of `Dumper` is not exported (the function has the name).
- **A `Read` of a `Decoder` returns bytes or fails.** The bytes that were decoded before the end, an invalid byte or an error of the reader come first, and the next `Read` fails; every later one fails in the same way, without asking the reader again. Go returns the last bytes and the error together.
- **An error that stopped an `Encoder` or a `Decoder` is kept, and every call fails with a copy of it**, as in `bufio`.
- **A dumper goes on after a `Write` that failed.** When the end of a line could not be written, it comes first in the next `Write` or in `Close`. Go's dumper then writes behind its array of 18 characters, which is a panic that a program there can recover from; here a panic ends the program.
- **`Decode`, `DecodeString`, `AppendDecode` and `Read` share `decode`**, which is Go's `Decode` and returns how the decoding ended; each fails with its own tags, as the functions of `io` and `strconv` do.

## Left out

Nothing but the two error values, which are tags (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `InvalidByteError`, "encoding/hex: invalid byte: U+0067 'g'" (its method `Error`, `InvalidByteError.Error`, is gone with it) | the tag `InvalidByte` of `Decode`, `DecodeString`, `AppendDecode` and `Decoder.Read`; the message is "encoding/hex: invalid byte" | `byte`, the byte; `offset`, its place in the input, which Go's error does not have (for a `Decoder`, from the start of the stream); `n`, the bytes that were decoded before it (not for a `Decoder`, which returned them) |
| `ErrLength` | the tag `Length` of `Decode`, `DecodeString` and `AppendDecode` | `n` |
| `io.ErrUnexpectedEOF` of the decoder, for an odd number of characters | the tag `UnexpectedEOF` of `Decoder.Read` | |
| `io.EOF` of the decoder | the tag `EOF` of `Decoder.Read`, which is `io.Reader.Read.EOF` | |
| "encoding/hex: dumper closed" | the tag `Closed` of the `Write` of a dumper | |
| an error of the reader or of the writer | passed on as it is | |

## Memory

- `EncodeToString(src, a)` and `Dump(data, a)` allocate the string, one block of `a`, which the caller frees with `strings.Free(s, a)`. The string of no bytes is no memory.
- `DecodeString(s, a)` allocates the slice, one block of `a`, which the caller frees with `free(b, a)`. Nothing stays allocated when it fails. Go's makes the slice and (without its compiler's help) a copy of the string; here the bytes of the string are read where they are.
- `NewEncoder`, `NewDecoder` and `Dumper` allocate one block of `a` each (about 1 KB for the first two), which `Free` gives back.
- `AppendEncode` and `AppendDecode` grow the dynamic array that they are given, in the memory of its allocator, once at most.
- `Encode`, `Decode` and the methods of the streams allocate nothing while they do not fail. `TestMemory` counts.

## SIMD

Go has no assembly for this package. Each loop has a version with vectors in `simd.vare`; the ported loop stands beside it under the name with the suffix `Generic`, and `docs/SIMD.md` has the numbers. The methods are the usual ones for hexadecimal text and are written for this port: no paper or code was taken.

| Ported function | With vectors | How |
|---|---|---|
| `encodeGeneric`, which is `Encode` | `encodeSSE2`, `encodeSSSE3`, `encodeAVX2`, from 16 bytes on (AVX2 from 32) | each byte widened to 16 bits and its two halves put into the two bytes of that number; a half becomes its character by a shuffle of `hextable`, or, without SSSE3, by adding what a digit or a letter needs |
| `decodeGeneric`, which is Go's `Decode` | `decode16` (SSE2) and `decodeAVX2`, from 128 characters on | a digit or a letter by two comparisons each; its value is its low half, and 9 more for a letter; two neighbours become a byte in 16 bits. A block with a character that is neither is left to Go's loop, which finds the first one: the tag and its metadata are the same, and nothing of the block is written by the vectors |
| `dumpGeneric`, which is `Dump` | `dumpVector`, from 16 bytes on | each line is made whole in the memory of the result: 16 bytes through the method of `Encode`, spread to their columns by shuffles (without SSSE3, pair by pair), and `toChar` for 16 bytes with two comparisons |

- `AppendEncode`, `EncodeToString` and `Encoder.Write` go through `Encode`; `DecodeString`, `AppendDecode` and `Decoder.Read` through `decode`.
- **`dumper.Write` has no version.** It writes 3 to 5 bytes to its writer for each byte of data, and the sizes of those writes are what a writer sees: between two of them there is one byte, and nothing for a vector. `Dump` has the memory itself, so its version is free to make a line at once.
- **A destination in the memory of the source.** `Encode` takes the vectors only when `dst` shares nothing with `src`, and `decode` also when `dst` starts at or in front of `src`. Otherwise Go's loop runs alone, which reads what it has written.
- **Short data.** `Encode` of fewer than 16 bytes and `decode` of fewer than 128 characters have Go's loop written a second time: a call of the `Generic` function costs more than a few turns of the loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `hex_test.go` | 12, 4 benchmarks | 12 | the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 6 examples | | all: `varemara test` has no example tests. The program `11.26-encodings` has their cases |

Eleven tests are of this port, in `varemara_test.vare`: `TestDumperGoesOn` (a Write after one that failed, at each of the 36 writes of two lines), `TestAppendDecodeErr` (a failure keeps the array, also one that had to grow), `TestEveryByte` (every byte at both places), `TestDecoderEnd`, `TestDecoderOffset` (the place of an invalid byte over several buffers and sizes of reads), `TestDecoderPassesOn`, `TestEncoderPassesOn` and `TestDumperPassesOn` (the errors of the reader and the writer with their routes; a dumper is stopped at each of the 36 writes of two lines), `TestDumperClosed`, `TestDumpLengths` (dumps of 0 to 70 bytes) and `TestMemory` (counts the blocks). Seven more are in `simd_test.vare`: `TestEncodeSIMD`, `TestDecodeSIMD` and `TestDumpSIMD` compare the versions with vectors with Go's loops through `testing/simdtest`, `TestDecodeWrongByte` puts a wrong character at every place of 0 to 200 and `TestDecodeEveryByte` every value of a byte at every place of 128, `TestOverlap` decodes and encodes into the memory of the source, and `TestDumpLines` compares both ways to make the lines of a dump. 29 tests in all. `varemara test` asks for the 10 tags and gets them.

Two programs under `testdata/run` use the package, with `encoding/base64` and `encoding/base32`; the lines of both are the lines of the same program in Go 1.27.3:

- `11.26-encodings`: the cases of Go's examples, wrong inputs, and streams on each other.
- `11.26-decode-all`: every text of up to 6 characters of a small set (and up to 5 behind a prefix), and random data with bytes changed, decoded in one call and as a stream in pieces. A line is a hash of the bytes, their number and the failure.

What changed in the tests that were ported:

- `text` stands for `string(b)`, `num` for a number of the metadata, `lead` for `[]byte("lead")`.
- The column of the error in `errTests` has the byte or one of two constants, and the table one more column, the place of the byte. `checkErr` asserts the route, the message and the metadata where Go compares the error.
- `TestDecodeStringErr` asks for the number of the decoded bytes where Go's compares the bytes; `TestDecodeErr` compares the bytes.
- `TestDecoderErr` reads with `readAll`, which returns the bytes and the error: `io.ReadAll` gives no data when its reader fails.
- `TestEncoderDecoder` hides `WriteTo` and `ReadFrom` with the types `reader` and `writer`, where Go embeds an interface in a struct (`struct{ io.Reader }`). The two types are test code inside the package, and stay as they were written (step 38.4).
- `expectedHexDump` is a string.
