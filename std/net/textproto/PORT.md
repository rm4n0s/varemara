# `net/textproto`, ported

Source: Go 1.27.3, `reference/go/src/net/textproto` (`header.go`, `pipeline.go`, `reader.go`, `textproto.go`, `writer.go`, and their tests), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the text protocols of the Internet: lines, numbered responses, blocks that end with a dot, and headers of a key and a value. `mime/multipart` uses it, and `net/http` and `net/smtp` will. All of Go's package is here but the two types of errors.

`go run ./cmd/portcheck net/textproto` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

**A `Reader` and a `Writer` are values.** `NewReader` and `NewWriter` return them, as the ones of `bufio`. They point to a `bufio.Reader` and a `bufio.Writer` of the program. A `Reader` has two buffers, for lines that are continued and for lines that the `bufio.Reader` has no room for, and `Reader.Free` gives them back.

**`DotReader` and `DotWriter` are types with a name,** a part of the `Reader` and of the `Writer`, so that they need no memory. In Go they are unexported types behind an interface. The method of `Reader` returns a `*DotReader`, which is an `io.Reader`; the one of `Writer` a `*DotWriter`, which is an `io.WriteCloser`. There is one at a time, as in Go.

**A `MIMEHeader` owns its strings.** The keys and the values are copies in the memory that the map holds (`internal/multimap`), and `MIMEHeader.Free` gives everything back. `Set` and `Add` have a pointer receiver, so that they can make the map of an empty header.

**`ReadMIMEHeader` has two limits.** In Go the function with them is unexported, and `mime/multipart` reaches it with a compiler directive.

**A `Conn` embeds its three parts, as Go's does** (step 38.4: before it had them as fields of those names, with the methods written out, which went on to the field). `conn.ReadLine()` and `conn.PrintfLine(...)` are the methods of `Reader` and `Writer`, and `conn.Next()` that of `Pipeline`; a program of an earlier version that wrote `conn.Reader.ReadLine()` builds as it was. `NewConn` allocates the `Conn` with the buffers of both directions, and `Conn.Free` gives them back; `Conn.Close` closes the connection and nothing else.

| Go | Here | Why |
|---|---|---|
| `func NewReader(r *bufio.Reader) *Reader` | `func NewReader(r *bufio.Reader, a mem.Allocator = context.allocator) Reader` | see above |
| `func NewWriter(w *bufio.Writer) *Writer` | `func NewWriter(w *bufio.Writer) Writer` | see above |
| `func NewConn(conn io.ReadWriteCloser) *Conn` | `func NewConn(conn io.ReadWriteCloser, a mem.Allocator = context.allocator) *Conn` | new memory |
| `func Dial(network, addr string) (*Conn, error)` | `func Dial(network, addr string, a mem.Allocator = context.allocator) *Conn cant` | the connection is memory of the `Conn` too |
| `func (r *Reader) ReadLine() (string, error)`, `ReadLineBytes`, `ReadContinuedLine`, `ReadContinuedLineBytes`, `ReadDotBytes` | the same with `a mem.Allocator = context.allocator` | new memory in every case |
| `func (r *Reader) ReadDotLines() ([]string, error)` | `func (r *Reader) ReadDotLines(a mem.Allocator = context.allocator) []string cant UnexpectedEOF` | new memory, one block |
| `func (r *Reader) ReadCodeLine(expectCode int) (code int, message string, err error)`, `ReadResponse` | `func (r *Reader) ReadCodeLine(expectCode int, a mem.Allocator = context.allocator) (code int, message string) cant UnexpectedCode, Protocol`, and the other alike | new memory; the tags are below |
| `func (r *Reader) ReadMIMEHeader() (MIMEHeader, error)` | `func (r *Reader) ReadMIMEHeader(a mem.Allocator = context.allocator, maxMemory int64 = math.MaxInt64, maxHeaders int64 = math.MaxInt64) MIMEHeader cant Protocol, MessageTooLarge` | new memory; the limits |
| `func (r *Reader) DotReader() io.Reader` | `func (r *Reader) DotReader() *DotReader` | see above |
| `func (w *Writer) DotWriter() io.WriteCloser` | `func (w *Writer) DotWriter() *DotWriter` | see above |
| `type MIMEHeader map[string][]string` | `type MIMEHeader map[string][dynamic]string` | `Add` appends |
| `func (h MIMEHeader) Add(key, value string)`, `Set` | `func (h *MIMEHeader) Add(key, value string)`, `Set` alike | see above |
| `func CanonicalMIMEHeaderKey(s string) string` | `func CanonicalMIMEHeaderKey(s string, a mem.Allocator = context.allocator) string` | new memory in every case |
| | `func (r *Reader) Free()`, `func (c *Conn) Free()`, `func (h MIMEHeader) Free()` | not in Go, where the collector frees |

- **A function returns its results or an error, never both.** Go's `ReadMIMEHeader`, `ReadDotBytes` and `ReadDotLines` return what they have read until the error, `ReadCodeLine` and `ReadResponse` the code and the message. Here the code and the message are the metadata of the error, and the rest is gone.
- **`ReadResponse` fails at once when the first line is no response.** Go reads on when that line has a hyphen in its fourth place (`abc-def`), and since no line can end such a response, until the end of the input: it returns `EOF`, and waits on a connection that stays open. This is the one difference in what is read from the input.
- A `Pipeline` waits with a `sync.Cond` where Go's has a map of channels.
- Go keeps one copy of each common key (`commonHeader`), so that a header does not allocate them. The keys are copies of the map here, and the table is gone.

## Left out

| What | Why |
|---|---|
| `Error` with `Error.Error` | the tag `UnexpectedCode` |
| `ProtocolError` with `ProtocolError.Error` | the tag `Protocol` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `*Error` | the tag `UnexpectedCode` of `Reader.ReadCodeLine` and of `Reader.ReadResponse` | `code` and `msg`, Go's fields |
| `ProtocolError` | the tag `Protocol` of the two and of `Reader.ReadMIMEHeader` | `msg`, Go's text, and `line`, the line that is wrong |
| `message too large`, unexported | the tag `MessageTooLarge` of `Reader.ReadMIMEHeader` | |
| `io.EOF` of a function that reads lines | `bufio.Reader.ReadLine.EOF`, passed on | |
| `io.EOF`, `io.ErrUnexpectedEOF` of the reader of `DotReader` | the tags `EOF` and `UnexpectedEOF` of `DotReader.Read` | |
| `io.ErrUnexpectedEOF` of `ReadDotLines` | its tag `UnexpectedEOF` | |
| `EndRequest` and `EndResponse` out of their order | the panic `out of sync`, as in Go | |

## Memory

- `ReadLine`, `ReadContinuedLine`, `CanonicalMIMEHeaderKey` and the message of `ReadCodeLine` and `ReadResponse` are one string of `a`, freed with `strings.Free(s, a)`; `ReadLineBytes`, `ReadContinuedLineBytes` and `ReadDotBytes` are a slice, freed with `free(b, a)`.
- `ReadDotLines` allocates one block with the list and the text of all the lines, freed with `free(list, a)`.
- When reading into a `mem.Arena`, `ReadMIMEHeader` can pack the buffered names and values together in up to 4096 bytes. They remain valid through reader refills. The arena reclaims the bytes together on reset or destruction. Larger or unbuffered fields and other allocators use independent blocks.
- `ReadMIMEHeader` allocates a map and everything in it; `MIMEHeader.Free` gives it back. Nothing stays allocated when a function fails.
- `MIMEHeader.Get` does not allocate: the text belongs to the header. A key that is not in its canonical form is changed in an array of 64 bytes on the stack, and in `context.temp` when it is longer.
- `MIMEHeader.Values` does not allocate: the list is the one of the header.
- `TrimString` does not allocate: the text is a part of the argument.
- `TrimBytes` does not allocate: the bytes are a part of the argument.

## SIMD

Go has no assembly for this package. These are loops over bytes:

- **`DotReader.Read` and `DotWriter.Write`** look at every byte of a block. In the middle of a line only `\r` and `\n` change the state: when the loop has taken 16 bytes of a line and 64 more are there, the bytes up to the next of them are copied at once (`simd.vare`).
- **`validHeaderValueByte` over a value**: from 128 bytes on, the blocks of 16 with no control character and no DEL are passed at once.
- **`isHeaderKey` and `isCanonical`** test each byte of a key of a header, some 15 bytes: no version.
- The ends of lines and the colons are found by functions of `bytes` and `bufio`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `header_test.go` | 2 | 2 | |
| `reader_test.go` | 21, 2 benchmarks | 19 | `TestCommonHeaders` and `TestIssue46363` (the table of common keys), the benchmarks (`varemara test` has none yet) |
| `writer_test.go` | 4 | 4 | |

Eight tests are of this port, in `varemara_test.vare`: `TestTags` (every tag with its route and its metadata), `TestDotReader`, `TestMemory` (who owns what, under an allocator that counts), `TestConn`, `TestDial` (a server and a client over TCP), `TestConnEmbedded` (step 38.4: the methods and the routes of the three embedded parts), `TestPipeline` and `TestPipelineWaiters` (threads that take their turns). 35 tests in all, of which 2 are of the versions with vectors (`simd_test.vare`). The ported tests keep their data, and the Readers that they read with, in `context.temp`, and free what the package makes, so the leak check of the test runner looks at it.

Besides, the package was compared with Go's once, when it was ported, together with `mime` and its two packages: 122166 texts, the ones of Go's tests and others put together at random, right and damaged, through the functions of the four packages, with the whole text of every error: 1786490 equal lines. Of those texts 20242 went through this package.
