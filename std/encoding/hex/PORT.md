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

Go has no assembly for this package. The loops, for M25:

- **`Encode`**: every byte becomes two characters. 16 bytes at a time: the high and the low halves of the bytes as two vectors (a shift and a mask), interleaved to 32 values from 0 to 15, and each value looked up in `hextable`, 16 bytes that are a shuffle (`pshufb`, `tbl`); without a shuffle, `'0' + v` plus 39 where `v > 9`. `AppendEncode`, `EncodeToString` and `Encoder.Write` (512 bytes at a time) go through it.
- **`decode`**, the body of Go's `Decode`: 32 characters become 16 bytes. A character is a digit when `c - '0' <= 9`, a letter when `(c | 0x20) - 'a' <= 5`, as unsigned compares; the value is chosen with the two masks, and `hi<<4 | lo` of the neighbours is one multiply-and-add and a narrowing. When some character is neither, the block goes back to the loop, which finds the first one: the place and the number of bytes must be those of the reference, and nothing of the block may be in `dst` behind them. `DecodeString`, `AppendDecode` and `Decoder.Read` (1024 characters at a time) go through it.
- **`dumper.Write`** makes three calls of the writer for a byte, at the least. A version for `Dump` would build a whole line: 16 bytes through the vector of `Encode`, spread with a shuffle to the columns, and `toChar` for 16 bytes with two compares (`b < 32`, `b > 126`) and a choice. The sizes of the writes that a writer sees are Go's today; only `Dump`, which has the memory itself, may change them.

The loops have no other work in them, so that each can be named `...Generic` and stay as it is.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `hex_test.go` | 12, 4 benchmarks | 12 | the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 6 examples | | all: `varemara test` has no example tests. The program `11.26-encodings` has their cases |

Ten tests are of this port, in `varemara_test.vare`: `TestAppendDecodeErr` (a failure keeps the array, also one that had to grow), `TestEveryByte` (every byte at both places), `TestDecoderEnd`, `TestDecoderOffset` (the place of an invalid byte over several buffers and sizes of reads), `TestDecoderPassesOn`, `TestEncoderPassesOn` and `TestDumperPassesOn` (the errors of the reader and the writer with their routes; a dumper is stopped at each of the 36 writes of two lines), `TestDumperClosed`, `TestDumpLengths` (dumps of 0 to 70 bytes) and `TestMemory` (counts the blocks). 22 tests in all. `varemara test` asks for the 10 tags and gets them.

Two programs under `testdata/run` use the package, with `encoding/base64` and `encoding/base32`; the lines of both are the lines of the same program in Go 1.27.3:

- `11.26-encodings`: the cases of Go's examples, wrong inputs, and streams on each other.
- `11.26-decode-all`: every text of up to 6 characters of a small set (and up to 5 behind a prefix), and random data with bytes changed, decoded in one call and as a stream in pieces. A line is a hash of the bytes, their number and the failure.

What changed in the tests that were ported:

- `text` stands for `string(b)`, `num` for a number of the metadata, `lead` for `[]byte("lead")`.
- The column of the error in `errTests` has the byte or one of two constants, and the table one more column, the place of the byte. `checkErr` asserts the route, the message and the metadata where Go compares the error.
- `TestDecodeStringErr` asks for the number of the decoded bytes where Go's compares the bytes; `TestDecodeErr` compares the bytes.
- `TestDecoderErr` reads with `readAll`, which returns the bytes and the error: `io.ReadAll` gives no data when its reader fails.
- `TestEncoderDecoder` hides `WriteTo` and `ReadFrom` with the types `reader` and `writer`, where Go embeds an interface in a struct.
- `expectedHexDump` is a string.
