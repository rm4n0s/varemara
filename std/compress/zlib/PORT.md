# `compress/zlib`, ported

Source: Go 1.27.3, `reference/go/src/compress/zlib` (`reader.go`, `writer.go`, and the tests `reader_test.go` and `writer_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the zlib format, RFC 1950, over `compress/flate`: two bytes of header, the checksum of a preset dictionary when there is one, and the Adler-32 checksum of the data. All of Go's package is here. What a `Writer` writes is what Go 1.27.3 writes for the same calls, byte for byte.

`go run ./cmd/portcheck compress/zlib` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) (io.ReadCloser, error)` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) Reader cant` | new memory; the tags are those of `Reader.Reset`, which it calls |
| `func NewReaderDict(r io.Reader, dict []byte) (io.ReadCloser, error)` | `func NewReaderDict(r io.Reader, dict []byte, a mem.Allocator = context.allocator) Reader cant` | the same |
| `Reset(r io.Reader, dict []byte) error` of `Resetter` | `Reset(r io.Reader, dict []byte) cant` | |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` | new memory |
| `func NewWriterLevel(w io.Writer, level int) (*Writer, error)` | `func NewWriterLevel(w io.Writer, level int, a mem.Allocator = context.allocator) Writer cant` | the same; `BadLevel` is the tag of `NewWriterLevelDict` |
| `func NewWriterLevelDict(w io.Writer, level int, dict []byte) (*Writer, error)` | `func NewWriterLevelDict(w io.Writer, level int, dict []byte, a mem.Allocator = context.allocator) Writer cant BadLevel` | the same |

- **The type of the reader is exported**, as `Reader`; in Go it is `reader`. A program can then name the tags of its methods, `zlib.Reader.Read.Checksum`, and have a field of the type.
- **`Reader` and `Writer` are values, and `Close` gives their memory back**, also when it fails, as in `compress/flate`. `Reset` after `Close` takes the memory again from the allocator of the constructor. There is no `Free`. The zero value of a `Reader` is a closed reader, which `Reset` opens. `Reset` makes a `Writer` of its zero value too, which stores without compressing, as in Go; it takes its memory from the `context.allocator` of the `Reset`.
- **A second `Close` does nothing.** In Go the second `Close` of a `Writer` writes the checksum once more, behind the stream.
- **A `Read` returns bytes or fails**, the rule of `io`. A failure is kept, and every later `Read` and the `Close` fail in the same way.
- **The end of the input in the middle is one tag**, `Reader.Read.UnexpectedEOF`, whether the checksum or the compressed data is cut off: Go has one value for both. Every other failure of the decompressor is passed on as it is, `flate.Decompressor.Read.CorruptInput`.
- **`Close` of a `Writer` that failed** gives the error out, and the writer is closed: a `Write` or a `Flush` after it fails with `Closed`. Go goes on failing with the first error.
- A reader with a buffer of its own uses it again after `Reset`; Go makes a new one. `readHeader` is the part of Go's `Reset` that reads.

## Left out

Nothing but the three error values, which are tags (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrHeader` | the tag `Header` of `Reader.Reset`, and of `Reader.Read` and `Reader.Close` after it | |
| `ErrDictionary` | the tag `Dictionary` of the same three | |
| `ErrChecksum` | the tag `Checksum` of `Reader.Read` and `Reader.Close` | |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `Reader.Reset`, `Reader.Read` and `Reader.Close`; also for an input without any byte, as in Go | |
| `io.EOF` | the tag `EOF` of `Reader.Read`, which is `io.Reader.Read.EOF` | |
| "zlib: invalid compression level: %d" | the tag `BadLevel` of `NewWriterLevelDict` | `level` |
| "flate: closed writer" | the tag `Closed` of `Writer.Write` and `Writer.Flush` | |
| | the tag `Closed` of `Reader.Read` | |
| an error of the reader, of the writer or of the decompressor | passed on as it is | |

## Memory

- `NewReader(r, a)` and `NewReaderDict` allocate the decompressor (`compress/flate`: 40 KB and up to 41 KB for its tables) and a buffer of 4 KB when `r` has no `ReadByte`, all from `a`. `Reader.Close` gives them back. Nothing stays allocated when they fail. The dictionary is not kept.
- `NewWriter`, `NewWriterLevel` and `NewWriterLevelDict` allocate nothing. The first `Write`, `Flush` or `Close` takes the compressor from `a` (0.3 to 1.2 MB, by the level), and `Writer.Close` gives it back. The dictionary stays the caller's, as in Go: it is read again after a `Reset`.

## SIMD

Go has no assembly for this package, and it has no loop of its own: the work is that of `hash/adler32` (`update`) and of `compress/flate`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 1 | 1 | |
| `writer_test.go` | 5 | 5 | |
| `example_test.go` | 2 examples | | `varemara test` has no example tests |

What changed in the tests that were ported:

- The column of the error in `zlibTests` has two tags, the one of `NewReaderDict` and the one of `Read`.
- The goroutine of `testLevelDict` is a thread, whose error `Join` gives. The files are those of `std/compress/testdata`.

Seven tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of what Go 1.27.3 writes at all 12 levels, with a flush and with a dictionary, and every byte for a sentence), `TestBadLevel`, `TestWriterPassesOn` (a writer that fails at each write of a stream), `TestReaderFailures`, `TestReaderPassesOn` (an input that fails behind every byte of a stream), `TestZeroWriter` (a `Writer` that `NewWriter` did not make) and `TestMemory`. 13 tests in all.
