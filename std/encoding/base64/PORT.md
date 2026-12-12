# `encoding/base64`, ported

Source: Go 1.27.3, `reference/go/src/encoding/base64` (`base64.go`, and the tests `base64_test.go`), and the functions `BEPutUint32` and `BEPutUint64` of `reference/go/src/internal/byteorder/byteorder.go`; BSD 3-Clause, see `third_party/go/LICENSE`.

The package writes bytes as characters of an alphabet of 64, as RFC 4648 says, and reads them back, in one call or as a stream. All of Go's package is here. Its error is a tag.

`go run ./cmd/portcheck encoding/base64` prints nothing for this package.

`base64.vare` has Go's declarations in Go's order and Go's comments. `tables.vare` is of this port: the four encodings as data.

## Changed

| Go | Here | Why |
|---|---|---|
| `var StdEncoding = NewEncoding("ABC...")`, and `URLEncoding`, `RawStdEncoding`, `RawURLEncoding` | `var StdEncoding = &stdEncoding`, and the three alike | constant data (SPEC §16.5): nothing runs when the program starts, and a program has only the encodings that it names. The type is Go's, `*Encoding` |
| `func NewEncoding(encoder string) *Encoding` | `func NewEncoding(encoder string) Encoding` | a value: nothing is allocated and nothing is freed |
| `func (enc Encoding) WithPadding(padding rune) *Encoding` | `func (enc Encoding) WithPadding(padding rune) Encoding` | the same |
| `func (enc Encoding) Strict() *Encoding` | `func (enc Encoding) Strict() Encoding` | the same |
| `func (enc *Encoding) EncodeToString(src []byte) string` | `func (enc *Encoding) EncodeToString(src []byte, a mem.Allocator = context.allocator) string` | new memory |
| `func (enc *Encoding) DecodeString(s string) ([]byte, error)` | `func (enc *Encoding) DecodeString(s string, a mem.Allocator = context.allocator) []byte cant CorruptInput` | new memory. Go's returns the bytes that it decoded beside the error; here the error has their number, and a program that wants the bytes calls `Decode` or `AppendDecode` |
| `func (enc *Encoding) Decode(dst, src []byte) (n int, err error)` | `func (enc *Encoding) Decode(dst, src []byte) (n int) cant CorruptInput` | the bytes that were decoded before the failure are in `dst`, as in Go, and their number is the metadata `n` |
| `func (enc *Encoding) AppendEncode(dst, src []byte) []byte` | `func (enc *Encoding) AppendEncode(dst [dynamic]byte, src []byte) [dynamic]byte` | appends to a dynamic array |
| `func (enc *Encoding) AppendDecode(dst, src []byte) ([]byte, error)` | `func (enc *Encoding) AppendDecode(dst *[dynamic]byte, src []byte) cant CorruptInput` | a pointer, so that the array of the caller is right after a failure too and has the bytes that were decoded before it: `std/encoding/hex/PORT.md` says why |
| `func NewEncoder(enc *Encoding, w io.Writer) io.WriteCloser` | `func NewEncoder(enc *Encoding, w io.Writer, a mem.Allocator = context.allocator) *Encoder` | new memory; see below |
| `func NewDecoder(enc *Encoding, r io.Reader) io.Reader` | `func NewDecoder(enc *Encoding, r io.Reader, a mem.Allocator = context.allocator) *Decoder` | the same |
| `Close() error` of the encoder | `func (e *Encoder) Close() cant` | fails with the error of the writer |
| | `func (e *Encoder) Free()`, `func (d *Decoder) Free()` | not in Go, where the collector frees |

- **An encoding that a program makes is a variable**: `enc := base64.StdEncoding.WithPadding('*')`, then `enc.EncodeToString(src)`. The methods that encode and decode have a pointer as their receiver, as in Go, so they are not called on the result of `WithPadding` directly. `NewEncoder` and `NewDecoder` take its address, `&enc`, and it must live as long as what they return. Two encodings are compared with `==`.
- **What a stream keeps is one block of the allocator, behind a pointer**, given back with `Free`, as for `encoding/hex`. `Close` writes the last block of characters and gives no memory back; `Free` does not call `Close`: `defer e.Free()`, and `Close` where its error can be looked at.
- **The types `Encoder` and `Decoder` are exported**, where Go has `encoder` and `decoder` behind an interface, so that a program can name the tags of a `Read`: `err.Tag == base64.Decoder.Read.CorruptInput`.
- **A `Read` of a `Decoder` returns bytes or fails.** The bytes that were decoded before the end, a corruption or an error of the reader come first, and the next `Read` fails; every later one fails in the same way. Go returns the last bytes and the error together.
- **An error that stopped an `Encoder` or a `Decoder` is kept, and every call fails with a copy of it**, as in `bufio`.
- **`Decode`, `DecodeString`, `AppendDecode` and the `Decoder` share `decode`**, which is Go's `Decode` and returns the place of the corruption or -1, as `decodeQuantum` does; each fails with its own tag.
- Go's `_ = enc.encode` and `_ = enc.decodeMap`, which move a check for nil out of a loop, are gone: a nil pointer is not checked here (SPEC §11.5).

## Left out

Nothing but the type of the error, which is a tag (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `CorruptInputError`, "illegal base64 data at input byte 4" (its method `Error`, `CorruptInputError.Error`, is gone with it) | the tag `CorruptInput` of `Encoding.Decode`, `Encoding.DecodeString`, `Encoding.AppendDecode` and `Decoder.Read`; the message is "illegal base64 data" | `offset`, the number of Go's error; `n`, the bytes that were decoded before it (not for a `Decoder`, which returned them). The offset of a `Decoder` counts from the start of the piece of the input that it was decoding, as in Go, and without the new line characters |
| `io.ErrUnexpectedEOF` of the decoder | the tag `UnexpectedEOF` of `Decoder.Read` | |
| `io.EOF` of the decoder | the tag `EOF` of `Decoder.Read`, which is `io.Reader.Read.EOF` | |
| an error of the reader or of the writer | passed on as it is | |

`NewEncoding` and `WithPadding` panic with Go's messages for an alphabet or a padding character that cannot work.

## Memory

- `Encoding.EncodeToString(src, a)` allocates the string, one block of `a`, which the caller frees with `strings.Free(s, a)`. The string of no bytes is no memory.
- `Encoding.DecodeString(s, a)` allocates the slice, one block of `a` with room for `DecodedLen(len(s))` bytes, which the caller frees with `free(b, a)`. Nothing stays allocated when it fails, or when `s` has only new line characters. The bytes of the string are read where they are.
- `NewEncoder` and `NewDecoder` allocate one block of `a` each (about 1 and 2 KB), which `Free` gives back.
- `Encoding.AppendEncode` and `Encoding.AppendDecode` grow the dynamic array that they are given, in the memory of its allocator, once at most.
- `NewEncoding`, `Encoding.WithPadding` and `Encoding.Strict` allocate nothing: an `Encoding` is a value of 328 bytes. Neither do `Encode`, `Decode` and the methods of the streams while they do not fail. `TestMemory` counts.

## SIMD

Go has no assembly for this package. Each loop has a version with vectors in `simd.vare`; the ported loop stands beside it under the name with the suffix `Generic`, and `docs/SIMD.md` has the numbers. The encoding and the decoding are by the methods of Wojciech Muła and Daniel Lemire, "Faster Base64 Encoding and Decoding Using AVX2 Instructions" (2018), written anew from the paper, which `NOTICE` names.

| Ported function | With vectors | How |
|---|---|---|
| `encodeGeneric`, which is `Encoding.Encode` | `encodeSSSE3` from 32 bytes on, `encodeAVX2` from 128. None without SSSE3 | a shuffle puts 3 bytes into 32 bits, shifts and a multiplication bring the four numbers of 6 bits into the four bytes, and a shuffle looks up what is added to each by its range |
| `decodeGeneric`, which is Go's `Decode` | `decodeSSE2`, `decodeSSSE3` from 32 characters on, `decodeAVX2` from 128 | comparisons say the range of each character and whether it is a symbol; shifts put the numbers together into 24 bits, and a shuffle (without SSSE3, shifts) takes their bytes |
| `stripNewlinesGeneric`, the loop of `newlineFilteringReader.Read` | `stripNewlines16`, from 16 bytes on | a piece of 16 bytes without `\r` or `\n` is moved as a whole, or left where it is; the others are Go's loop's |

- **The alphabets.** The vectors serve every alphabet whose first 62 symbols are the usual letters and digits, whatever the last two are: `StdEncoding`, `URLEncoding`, their forms without padding and with `Strict`, and others. For any other alphabet Go's loops run.
- **What is in `dst` is Go's, byte for byte.** Go's loops write two bytes of zeros behind 6 bytes and one behind 3. The vectors decode where Go's first loop would, two of its turns at a time, and write the same zeros; a block with a new line, padding or a wrong character goes turn by turn through `decodeQuantum`, so a failure has the place and the number of bytes of Go's. The last 16 characters of an input are taken too when `dst` has room for their 12 bytes and no more, where Go's three loops end with the same bytes.
- **A destination in the memory of the source**, as in `encoding/hex`: the encoding takes the vectors only when `dst` shares nothing with `src`, the decoding also when `dst` starts at or in front of `src`.
- **Short data.** `Encode` has Go's loop written a second time for the bytes that the vectors leave, and for fewer than 32. For fewer than 32 characters the callers of `decode` call `decodeGeneric` themselves. A call more costs more than a few turns of a loop.
- `AppendEncode`, `EncodeToString` and `Encoder.Write` go through `Encode`; `DecodeString`, `AppendDecode` and the `Decoder` through `decode`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `base64_test.go` | 17, 3 benchmarks | 17 | the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 6 examples | | all: `varemara test` has no example tests. The program `11.26-encodings` has their cases |

Eight tests are of this port, in `varemara_test.vare`: `TestTables` (the data of `tables.vare` is what `NewEncoding` and `WithPadding` make), `TestFailures` (the three decoding functions fail at the same place with the same number, which is Go's), `TestDecoderEnd`, `TestDecoderFailures` (a corruption, an end inside a block, an error of the reader, with reads of 1 to 9 bytes), `TestEncoderPassesOn` (an error of the writer in the first block, in the middle and in `Close`), `TestHighPadding`, `TestLengths` (0 to 100 bytes with ten encodings, in one call and as streams) and `TestMemory` (counts the blocks). Nine more are in `simd_test.vare`: `TestEncodeSIMD` and `TestDecodeSIMD` compare the versions with vectors with Go's loops through `testing/simdtest`, with six alphabets; `TestStripNewlinesSIMD` the same for the new lines; `TestEncodeEverySymbol`; `TestDecodeWrongByte` puts a wrong byte at every place of 0 to 140 characters and `TestDecodeEveryByte` every value of a byte at places of two blocks, `TestDecodeNewLines` has new lines and padding at every place and in lines, all with several sizes of `dst`; `TestOverlap` decodes and encodes into the memory of the source; `TestStandardLetters`. 34 tests in all. `varemara test` asks for the 6 tags and gets them.

Programs under `testdata/run`: `11.26-encodings` and `11.26-decode-all`, whose lines are Go's (`std/encoding/hex/PORT.md`; here every text of up to 6 characters of `A`, `f`, `=`, a new line and `!`, and up to 7 of four characters behind a prefix, with six encodings). Five end with a panic of Go's message and the exit code 2; Go does not test these: `11.26-base64-alphabet-length`, `11.26-base64-alphabet-newline`, `11.26-base64-alphabet-twice`, `11.26-base64-padding-invalid`, `11.26-base64-padding-in-alphabet`.

What changed in the tests that were ported:

- `text` stands for `string(b)`, `num` for a number of the metadata, `lead` for `[]byte("lead")`; `noError` reports an error where Go compares it with nil through `testEqual`.
- The table `encodingTests` has the addresses of variables for the encodings that `Strict` and `WithPadding` return.
- `TestDecode`: Go decodes into a part of an array whose capacity is the length of the result and asks that the array did not move; here the dynamic array is made with that capacity, which must stay.
- `TestDecodeCorrupt`, `TestDecoderIssue7733` and `TestDecoderIssue15656` assert the route and the metadata `offset`; the second asks for the number of the decoded bytes, and gets the bytes from `Decode`.
- `TestDecodeBounds` does not recover: a panic would end the test program.
- `TestDecoderIssue3577`: the reader gives its bytes and fails at the next read; it has a list where Go's has a channel, and the test runs without a second thread and a clock: a decoder that went on reading would get another error.
