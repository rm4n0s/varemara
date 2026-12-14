# `compress/gzip`, ported

Source: Go 1.27.3, `reference/go/src/compress/gzip` (`gunzip.go`, `gzip.go`, and the tests `gunzip_test.go` and `gzip_test.go` with `testdata/issue6550.gz.base64`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes gzip files, RFC 1952, over `compress/flate`: the header with its name, comment, time and extra data, the checksum and the length, and files that are several streams one after the other. All of Go's package is here. What a `Writer` writes is what Go 1.27.3 writes for the same calls, byte for byte.

`go run ./cmd/portcheck compress/gzip` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) (*Reader, error)` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) Reader cant` | new memory; the tags are those of `Reader.Reset`, which it calls |
| `func (z *Reader) Reset(r io.Reader) error` | `func (z *Reader) Reset(r io.Reader) cant EOF, UnexpectedEOF, Header` | |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` | new memory |
| `func NewWriterLevel(w io.Writer, level int) (*Writer, error)` | `func NewWriterLevel(w io.Writer, level int, a mem.Allocator = context.allocator) Writer cant BadLevel` | the same |
| `type Reader struct { Header; ... }`, `type Writer struct { Header; ... }` | the same (step 38.4) | `r.Name` and `w.Name` are the fields of the embedded `Header`, as in Go; `r.Header.Name` of an earlier version builds as it was |

- **`Reader` and `Writer` are values, and `Close` gives their memory back**, also when it fails, as in `compress/flate`. `Reset` after `Close` takes the memory again from the allocator of the constructor. A second `Close` does nothing. There is no `Free`.
- **`Reset` makes a `Writer` of its zero value**, which stores without compressing, as in Go. It takes its memory from the `context.allocator` of the `Reset`.
- **The zero value of a `Reader` is a closed reader**, which `Reset` opens, as in Go. It takes its memory from `context.allocator` then. Go's crashes when it is read before a `Reset`; here `Read` fails with `Closed`.
- **The texts of `Reader.Header` are memory of the reader**, until the next `Reset` or `Close`, which empties the fields. The reader remembers its own pointers, so a program may put other values into the fields. The fields of `Writer.Header` are the program's, and are read by the first `Write`.
- **A `Read` returns bytes or fails**, the rule of `io`: what was read before a wrong checksum or a cut comes first. A failure is kept, and every later `Read` fails in the same way.
- **The end of the input in the middle is one tag**, `Reader.Read.UnexpectedEOF`, whether the trailer or the compressed data is cut off: Go has one value, `io.ErrUnexpectedEOF`, for both. Every other failure of the decompressor is passed on as it is, `flate.Decompressor.Read.CorruptInput`.
- **`Close` of a `Writer` that failed** gives the error out, and the writer is closed: a `Write` after it fails with `Closed`. Go goes on failing with the first error. `Flush` of a closed writer does nothing, as in Go.
- A reader with a buffer of its own uses it again after `Reset`; Go makes a new one.
- The status of a reader and a writer is a small number (`readEnd`, `writeEnd`) beside the error that came from underneath: each exported method fails with its own tags.
- `readFields` is the part of Go's `readHeader` that reads, so that what it allocated can be given back when it fails. `output` is the write that keeps its error.

## Left out

Nothing but the two error values, which are tags (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrHeader` | the tag `Header` of `Reader.Reset`, and of `Reader.Read` for the second stream of a file | |
| `ErrChecksum` | the tag `Checksum` of `Reader.Read`, for a wrong checksum and for a wrong length | |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `Reader.Reset` and of `Reader.Read` | |
| `io.EOF` | the tag `EOF` of `Reader.Read`, which is `io.Reader.Read.EOF`, and of `Reader.Reset` for an input without any byte | |
| "gzip: invalid compression level: %d" | the tag `BadLevel` of `NewWriterLevel` | `level` |
| "gzip.Write: Extra data is too large" | the tag `ExtraTooLarge` of `Writer.Write` | `size` |
| "gzip.Write: non-Latin-1 header string" | the tag `NotLatin1` of `Writer.Write` | |
| "flate: closed writer" | the tag `Closed` of `Writer.Write` | |
| | the tag `Closed` of `Reader.Read` | |
| an error of the reader, of the writer or of the decompressor | passed on as it is | |

`Writer.Flush` and `Writer.Close` write the header when no `Write` did, through `Writer.Write`, and then have its tags.

## Memory

- `NewReader(r, a)` allocates the decompressor (`compress/flate`: 40 KB and up to 41 KB for its tables), a buffer of 4 KB when `r` has no `ReadByte`, and the texts of the header, all from `a`. `Reader.Close` gives them back. Nothing stays allocated when `NewReader` fails.
- `NewWriter` and `NewWriterLevel` allocate nothing. The first `Write`, `Flush` or `Close` takes the compressor from `a` (0.3 to 1.2 MB, by the level), and `Writer.Close` gives it back. A name or a comment with a letter outside ASCII is converted in a block that is freed at once.
- `Read` allocates the header of a second stream, and gives it back before it returns.

## SIMD

Go has no assembly for this package, and it has no loop of its own over the data: the work is that of `crc32.Update` (the loop `slicingUpdate` of `hash/crc32`) and of `compress/flate`. `readString` and `writeString` look at the bytes of a name one at a time, at most 512 of them.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `gunzip_test.go` | 6 | 6 | |
| `gzip_test.go` | 8 | 8 | |
| `issue14937_test.go` | 1 | | `TestGZIPFilesHaveZeroMTimes` looks at the `.gz` files of Go's own tree, on Go's builders |
| `fuzz_test.go` | 1 fuzz test | | `varemara test` has no fuzzing |
| `example_test.go` | 3 examples | | `varemara test` has no example tests |

What changed in the tests that were ported:

- `TestIssue6550` copies in the thread of the test. Go's has a goroutine and a second of time to say that the copy hangs. It asks for the tag of the failure.
- `TestCVE202230631` has 50000 streams where Go's has 4 million.
- `gzip_test.vare` and `gunzip_test.vare` write `w.Name`, `r.Comment`, `r2.Name` as Go does (step 38.4: they said `w.Header.Name` while the `Header` was a field with a name).
- `TestTruncatedStreams` reads once by itself before it copies.
- `TestWriterReset` also asks for a `Reset` without a `Close` before it, `TestRoundTrip` that `Close` empties the header.

Nine tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of what Go 1.27.3 writes at all 12 levels with a header that has every field, and every byte for a sentence), `TestBadLevel`, `TestWrongHeaders`, `TestWriterPassesOn` (a writer that fails at each write of a stream), `TestReaderPassesOn` (an input that fails behind every byte of a stream), `TestDamaged`, `TestZeroWriter` (a `Writer` that `NewWriter` did not make), `TestMemory` and `TestEmbeddedHeader` (step 38.4: the fields of the embedded `Header` of a `Reader` and of a `Writer`). 23 tests in all.
