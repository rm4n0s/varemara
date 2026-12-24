# `mime/quotedprintable`, ported

Source: Go 1.27.3, `reference/go/src/mime/quotedprintable` (`reader.go`, `writer.go` and their tests), BSD 3-Clause, see `third_party/go/LICENSE`.

The package writes and reads the encoding quoted-printable of RFC 2045. All of Go's package is here.

`go run ./cmd/portcheck mime/quotedprintable` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) *Reader` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) Reader` | a value, as a `bufio.Reader`, whose buffer is memory of `a` |
| | `func (r *Reader) Free()` | not in Go: gives the buffer back |
| `func (r *Reader) Read(p []byte) (n int, err error)` | `func (r *Reader) Read(p []byte) (n int) cant EOF, UnexpectedEOF, InvalidHexByte, InvalidByte, InvalidSoftBreak` | the tags are below |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer) Writer` | a value without memory: the line that it fills is an array in it |
| `func (w *Writer) Write(p []byte) (n int, err error)`, `Close` | the same with `cant` | no tag of its own: the errors are the ones of the writer under it |

- **A `Read` with bytes has no error.** Go returns the bytes before a mistake together with the error. Here they are returned first, and the error is the one of the next `Read`, and of every one after it.

- **A `Writer` goes on after a failure.** A full line that the writer below did not take stays, and is the first thing that the next `Write` or `Close` writes. Go's writer then goes on in the full line, behind its 78 bytes, which is a panic that a program there can recover from; here a panic ends the program.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.EOF`, `io.ErrUnexpectedEOF` | the tags `EOF` and `UnexpectedEOF` of `Reader.Read` | |
| `quotedprintable: invalid hex byte 0x%02x` | its tag `InvalidHexByte` | `byte` |
| `quotedprintable: invalid unescaped byte 0x%02x in body` | its tag `InvalidByte` | `byte` |
| `quotedprintable: invalid bytes after =: %q` | its tag `InvalidSoftBreak` | `bytes` |
| `bufio.ErrBufferFull`, for a line of more than 4096 bytes | the tag `BufferFull` of `bufio.Reader.ReadSlice`, passed on | `size` |

## Memory

- `NewReader` allocates a buffer of 4096 bytes, as the `bufio.Reader` that it is; `Reader.Free` gives it back. `Read` takes nothing.
- A `Writer` allocates nothing.

## SIMD

Go has no assembly for this package. Both directions look at every byte:

- **`Writer.Write`** (the loops of `Write` and `write`): has vectors for runs of more than 16 bytes that need no encoding (`simd.vare`): they are found 16 at a time, up to the end of the line of 76 characters.
- **`Reader.Read`** copies until the next `=` or a byte that is not allowed, a line of at most 76 characters at a time: it runs Go's loop. A version with vectors was tried (`docs/SIMD.md`, "Step 25.10: tried and not kept").

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 2 | 2 | the part of `TestExhaustive` that compares with the program `qprint` of the system, which Go runs only when a flag asks for it |
| `writer_test.go` | 3, 1 benchmark | 3 | the benchmark (`varemara test` has none yet) |
| `example_test.go` | 2 examples | | all: `varemara test` has no example tests. They are in the program `20.9-mime` |

Five tests are of this port, in `varemara_test.vare`: `TestTags` (every tag with its route and its metadata), `TestUnexpectedEOF` and `TestBroken` (the errors of the reader and the writer under it), `TestRoutesOfTheWriter`, and `TestWriterGoesOn` (a write after one that failed). 11 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`). The package was also compared with Go's once, see `std/net/textproto/PORT.md`: of those texts 20312 went through this package, both ways, in pieces of three sizes.
