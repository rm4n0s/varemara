# `encoding/base32`, ported

Source: Go 1.27.3, `reference/go/src/encoding/base32` (`base32.go`, and the tests `base32_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package writes bytes as characters of an alphabet of 32, as RFC 4648 says, and reads them back, in one call or as a stream. All of Go's package is here. Its error is a tag.

`go run ./cmd/portcheck encoding/base32` prints nothing for this package.

`base32.vare` has Go's declarations in Go's order and Go's comments. `tables.vare` is of this port: the two encodings as data.

## Changed

| Go | Here | Why |
|---|---|---|
| `var StdEncoding = NewEncoding("ABC...")`, and `HexEncoding` | `var StdEncoding = &stdEncoding`, `var HexEncoding = &hexEncoding` | constant data (SPEC §16.5): nothing runs when the program starts. The type is Go's, `*Encoding` |
| `func NewEncoding(encoder string) *Encoding` | `func NewEncoding(encoder string) Encoding` | a value: nothing is allocated and nothing is freed |
| `func (enc Encoding) WithPadding(padding rune) *Encoding` | `func (enc Encoding) WithPadding(padding rune) Encoding` | the same |
| `func (enc *Encoding) EncodeToString(src []byte) string` | `func (enc *Encoding) EncodeToString(src []byte, a mem.Allocator = context.allocator) string` | new memory |
| `func (enc *Encoding) DecodeString(s string) ([]byte, error)` | `func (enc *Encoding) DecodeString(s string, a mem.Allocator = context.allocator) []byte cant CorruptInput` | new memory. Go's returns the bytes that it decoded beside the error; here the error has their number, and a program that wants the bytes calls `Decode` or `AppendDecode` |
| `func (enc *Encoding) Decode(dst, src []byte) (n int, err error)` | `func (enc *Encoding) Decode(dst, src []byte) (n int) cant CorruptInput` | the bytes that were decoded before the failure are in `dst`, as in Go, and their number is the metadata `n` |
| `func (enc *Encoding) AppendEncode(dst, src []byte) []byte` | `func (enc *Encoding) AppendEncode(dst [dynamic]byte, src []byte) [dynamic]byte` | appends to a dynamic array |
| `func (enc *Encoding) AppendDecode(dst, src []byte) ([]byte, error)` | `func (enc *Encoding) AppendDecode(dst *[dynamic]byte, src []byte) cant CorruptInput` | a pointer, so that the array of the caller is right after a failure too and has the bytes that were decoded before it: `std/encoding/hex/PORT.md` says why |
| `func NewEncoder(enc *Encoding, w io.Writer) io.WriteCloser` | `func NewEncoder(enc *Encoding, w io.Writer, a mem.Allocator = context.allocator) *Encoder` | new memory |
| `func NewDecoder(enc *Encoding, r io.Reader) io.Reader` | `func NewDecoder(enc *Encoding, r io.Reader, a mem.Allocator = context.allocator) *Decoder` | the same |
| `Close() error` of the encoder | `func (e *Encoder) Close() cant` | fails with the error of the writer |
| | `func (e *Encoder) Free()`, `func (d *Decoder) Free()` | not in Go, where the collector frees |

What `std/encoding/base64/PORT.md` says below its table holds here too: an encoding that a program makes is a variable whose address the streams take; `Encoder` and `Decoder` are exported, one block each, given back with `Free`; a `Read` returns bytes or fails; an error that stopped a stream is kept, and every call fails with a copy. And:

- **`Decode` copies its input only when it has new line characters.** Go always makes a copy without them, which its collector frees. Here the copy is memory of `context.allocator` and is given back before `Decode` (or `AppendDecode`) returns. So `dst` and `src` may be the same memory, or `dst` may start before `src`; a `dst` that starts inside `src` gives another result than in Go.
- **Nothing comes after the end of a message.** When a `Decoder` has seen padding and its reader gives more, its `Read` fails with `CorruptInput` and the offset 0, as in Go, and so does every later one. In Go the `Read` after the failure goes on and returns what came behind the end.
- **Without padding a `Decoder` needs whole blocks from its reader**, as in Go: it takes a read that gives no multiple of 8 characters for the end of the message, and when more comes it fails with `CorruptInput` and the offset 0. A long text without padding that is broken into lines, or that a connection gives in pieces, cannot be read that way, in Go either (`TestDecoderRawPieces`); `DecodeString` reads it.

## Left out

Nothing but the type of the error, which is a tag (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `CorruptInputError`, "illegal base32 data at input byte 4" (its method `Error`, `CorruptInputError.Error`, is gone with it) | the tag `CorruptInput` of `Encoding.Decode`, `Encoding.DecodeString`, `Encoding.AppendDecode` and `Decoder.Read`; the message is "illegal base32 data" | `offset`, the number of Go's error: a place in the input without its new line characters, and for a `Decoder` in the piece that it was decoding; `n`, the bytes that were decoded before it (not for a `Decoder`, which returned them) |
| `io.ErrUnexpectedEOF` of the decoder | the tag `UnexpectedEOF` of `Decoder.Read` | |
| `io.EOF` of the decoder | the tag `EOF` of `Decoder.Read`, which is `io.Reader.Read.EOF` | |
| an error of the reader or of the writer | passed on as it is | |

`NewEncoding` and `WithPadding` panic with Go's messages for an alphabet or a padding character that cannot work.

## Memory

- `Encoding.EncodeToString(src, a)` allocates the string, one block of `a`, which the caller frees with `strings.Free(s, a)`. The string of no bytes is no memory.
- `Encoding.DecodeString(s, a)` allocates the slice, the start of one block of `a` that is as long as `s` (the characters are put there without new lines and decoded in place, as in Go), which the caller frees with `free(b, a)`. Nothing stays allocated when it fails, or when `s` decodes to no bytes.
- `NewEncoder` and `NewDecoder` allocate one block of `a` each (about 1 and 2 KB), which `Free` gives back.
- `Encoding.AppendEncode` and `Encoding.AppendDecode` grow the dynamic array that they are given, in the memory of its allocator, once at most.
- `Encoding.Decode` and `Encoding.AppendDecode` take a block of `context.allocator` as long as their input when it has new line characters, and give it back.
- `NewEncoding` and `Encoding.WithPadding` allocate nothing: an `Encoding` is a value of 292 bytes. Neither do `Encode` and the methods of the streams while they do not fail. `TestMemory` counts.

## SIMD

Go has no assembly for this package. The loops, for M25:

- **`Encoding.Encode`**: 5 bytes become 8 characters. 10 bytes at a time: a shuffle puts the two bytes that hold each number of 5 bits into a lane of 16 bits, a multiply by a power of two for each lane and a shift move the number to its place, and the numbers become characters. For the two alphabets of the package that is one compare and an addition (`StdEncoding`: from 26 on the digits; `HexEncoding`: from 10 on the letters); any alphabet is a table of 32 bytes, two shuffles. Padding and the last block stay in the loop. `AppendEncode`, `EncodeToString` and `Encoder.Write` (640 bytes at a time) go through it.
- **`Encoding.decode`**: 16 characters become 10 bytes: the numbers by two ranges, with a mask of the characters that are in none; multiply-and-adds pack two numbers into 10 bits and four into 20, and shifts and a shuffle close the gaps. A block with a character that is no symbol goes to the loop, which knows about padding and the places of the errors; so do the last 8 characters, behind which padding is allowed. It writes 5 bytes for 8 characters and never behind them. `Decode`, `DecodeString`, `AppendDecode` and the `Decoder` (1024 characters at a time) go through it.
- **`hasNewlines`** (of this port) looks for `\r` or `\n`: two compares of 16 or 32 bytes at once.
- **`stripNewlines`** copies what is neither: a block without one is moved as a whole, the others are closed up by a shuffle from a table or by the loop. `DecodeString` and the reader under a `Decoder` call it for every input.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `base32_test.go` | 26, 4 benchmarks | 26 | the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 5 examples | | all: `varemara test` has no example tests. The program `11.26-encodings` has their cases |

Nine tests are of this port, in `varemara_test.vare`: those of `encoding/base64` for this package (`TestTables`, `TestFailures`, `TestDecoderEnd`, `TestDecoderFailures` with reads of 1 to 14 bytes and with data behind the end, `TestEncoderPassesOn`, `TestHighPadding`, `TestLengths` with four encodings, `TestMemory`), and `TestDecoderRawPieces`. 35 tests in all. `varemara test` asks for the 6 tags and gets them. Two tests use threads (the pipes of `TestBufferedDecodingSameError` and `TestBufferedDecodingPadding`); the tests also pass under the thread sanitizer.

Programs under `testdata/run`: `11.26-encodings` and `11.26-decode-all`, whose lines are Go's (`std/encoding/hex/PORT.md`; here every text of up to 7 characters of `A`, `7`, `=` and a new line, up to 8 of three characters behind a block, and up to 9 of `C` and `=` behind 7 characters, with three encodings). Five end with a panic of Go's message and the exit code 2; Go does not test these: `11.26-base32-alphabet-length`, `11.26-base32-alphabet-newline`, `11.26-base32-alphabet-twice`, `11.26-base32-padding-invalid`, `11.26-base32-padding-in-alphabet`.

What changed in the tests that were ported:

- `text` stands for `string(b)`, `num` for a number of the metadata, `lead` for `[]byte("lead")`; `noError` reports an error where Go compares it with nil through `testEqual`. An encoding that `WithPadding` returns is a variable.
- `TestDecode`: Go decodes into a part of an array whose capacity is the length of the result and asks that the array did not move; here the dynamic array is made with that capacity, which must stay.
- `badReader` returns bytes or fails: an error that comes together with bytes in Go waits for the next call. The errors of the tables are small numbers (`readResult`), and `kind` tells from its route which one an error is.
- `TestIssue20044`: one row differs. The reader gives `Ma======` together with an error in Go, and the decoder reports the error of the reader; here it has the bytes first and fails with `CorruptInput`.
- `TestDecodeCorrupt`, `TestDecoderError`, `TestDecodeWithWrongPadding`, `TestBufferedDecodingSameError` and `TestBufferedDecodingPadding` assert the route, and the metadata `offset` where Go compares the number or the text.
- In the two tests with a pipe the goroutine is a thread of a `sync.WaitGroup`. The test closes the end that it read from, so that a writer whose reader has failed ends, waits for it and frees the pipe; Go leaves the goroutine where it is.
- `TestDecodeSmallBuffer` ends at an error that is not the end, where Go's reports it and reads on.
