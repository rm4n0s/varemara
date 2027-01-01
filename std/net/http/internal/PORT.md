# `net/http/internal`, ported in part

Source: Go 1.27.3, `reference/go/src/net/http/internal/chunked.go` and `sniff.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

The transfer encoding "chunked" of HTTP/1.1: a reader that takes the chunks apart and a writer that makes them. `sniff.go` has `DetectContentType` and `SniffLen`: the server needs them for an answer without a `Content-Type`. Go's package has one file more, `common.go`, with three error values that `net/http` shares with its HTTP/2.

`go run ./cmd/portcheck net/http/internal` prints nothing for this package.

## Changed

ChunkedReader.FrameSize shares the length and excess overhead checks of beginChunk with the HTTP loop. It borrows one complete line and allocates nothing.

| Go | Here | Why |
|---|---|---|
| `func NewChunkedReader(r io.Reader) io.Reader` | `func NewChunkedReader(r io.Reader, a mem.Allocator = context.allocator) ChunkedReader` | a value with its state. `&cr` is the `io.Reader`. It takes memory only when `r` is no `*bufio.Reader` |
| `func NewChunkedWriter(w io.Writer) io.WriteCloser` | `func NewChunkedWriter(w io.Writer) ChunkedWriter` | a value too |
| `type FlushAfterChunkWriter struct { *bufio.Writer }` | the same (step 38.4; before it was the field `Writer *bufio.Writer` with `Write`, `WriteString` and `Flush` written out) | the methods are the `bufio.Writer`'s, as in Go, and so is `Free`, which gives that writer back: a `FlushAfterChunkWriter` owns nothing, and its `Free` is not for a program to call |
| | `func (cr *ChunkedReader) Free()` | gives back the `bufio.Reader` and the error of the reader |
| | `func (cr *ChunkedReader) AtEOF() bool` | a body has to know that the last chunk was read when it gives the last bytes. Go gives `io.EOF` with them |

- A `Read` gives bytes or an error, never both. The error behind some bytes is the one of the next `Read`.
- After a line that is too long the bytes of the line stay in the `bufio.Reader`, since its `ReadSlice` takes nothing when it fails. In Go it has taken the whole buffer.

## Left out

| What | Why |
|---|---|
| `ErrLineTooLong` | the tag `LineTooLong` of `ChunkedReader.Read` |
| `ErrAbortHandler`, `ErrBodyNotAllowed`, `ErrRequestCanceled`, `ErrSkipAltProtocol` | they are here in Go for HTTP/2 only; `net/http` gets tags for them with its client and its server |

## Errors and their tags

All of them are tags of `ChunkedReader.Read`, but for the last one. A reader that failed fails in the same way again.

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` | `EOF`: the chunk of no bytes was read | |
| `io.ErrUnexpectedEOF` | `UnexpectedEOF`: the reader ended before it | |
| `ErrLineTooLong` | `LineTooLong` | |
| `chunked line ends with bare LF` | `BareLF` | |
| `invalid CR in chunked line` | `InvalidCR` | |
| `malformed chunked encoding` | `Malformed` | |
| `chunked encoding contains too much non-data` | `TooMuchNonData` | |
| `empty hex number for chunk length` | `EmptyLength` | |
| `invalid byte in chunk length` | `InvalidByte` | |
| `http chunk length too large` | `LengthTooLarge` | |
| `io.ErrShortWrite` | `ShortWrite` of `ChunkedWriter.Write` | `written` |

An error of the reader below is passed on.

## Memory

- `NewChunkedReader` allocates the buffer of a `bufio.Reader` when `r` is none, and `ChunkedReader.Free` gives it back. `Read` allocates nothing.
- `NewChunkedWriter` and `ChunkedWriter.Write` allocate nothing.
- `DetectContentType` does not allocate: the types are constants.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `textSig.match` | from 256 bytes on, the blocks of 16 without a byte of binary data are passed at once (`simd.vare`, step 25.10; `simd_test.vare` compares the two, `docs/SIMD.md` has the numbers) |
| `exactSig.match`, `maskedSig.match`, `htmlSig.match`, `mp4Sig.match` | nothing: a few bytes |

In the chunks there is nothing to gain: their lengths have a few digits, the ends of lines are found by `bufio`, and the data is copied by the runtime.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `chunked_test.go` | 11 | 11 | `TestChunkReaderByteAtATime` reads 64 KB and not 1 MB |

Three tests are of this port: `TestChunkLongLine`, `TestChunkedWriter` and `TestFlushAfterChunkWriterEmbedded` (step 38.4: the methods of the embedded `*bufio.Writer`). 15 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`); every tag is tested with its route. `DetectContentType` is tested in `net/http` (`sniff_test.vare`), as in Go. The tests of `net/http` compare the reader with Go's, see its `PORT.md`.
