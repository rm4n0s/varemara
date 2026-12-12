# `mime/multipart`, ported

Source: Go 1.27.3, `reference/go/src/mime/multipart` (`multipart.go`, `formdata.go`, `writer.go`, the tests and `testdata/nested-mime`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes messages of several parts, as the forms that a browser sends. All of Go's package is here but the error value `ErrMessageTooLarge`, which is a tag.

`go run ./cmd/portcheck mime/multipart` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. The package has `//vare:hosted`: the large files of a form go to the disk.

## Changed

**A `Reader` has one `Part`.** `NextPart` and `NextRawPart` return the address of a `Part` that lies in the `Reader`, and the next call gives back what the one before had: its header and its names. In Go a `Part` stays in memory, but nothing can be read from it after the next call either. A program that keeps the header of a part takes it out (`h := p.Header; p.Header = nil`) and frees it. `Reader.Free` gives back the `Reader` with its buffer and its part.

**A part of a `Writer` is a value.** `CreatePart`, `CreateFormFile` and `CreateFormField` return a `PartWriter`, which says which part of which `Writer` it is, and `&p` is the `io.Writer`. In Go they return an `io.Writer` with a block of memory behind it. `NewWriter` returns a value too, with the boundary in it.

**The random bytes of a boundary come from `/dev/urandom`,** through `os`, since there is no `crypto/rand` yet (step 21.6). It is a panic when there are none, as in Go.

**All large files of a form are in one file,** as in Go. The `File` that `FileHeader.Open` returns is a block of memory which its `Close` gives back, also when the bytes are in memory. Go returns the `*os.File` itself when there is one large file in a form; it is always a section of it here.

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader, boundary string) *Reader` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (r *Reader) NextPart() (*Part, error)`, `NextRawPart` | `func (r *Reader) NextPart() *Part cant EOF, EmptyBoundary, UnexpectedEOF, UnexpectedLine, MessageTooLarge`, and the other alike | the tags are below |
| `func (r *Reader) ReadForm(maxMemory int64) (*Form, error)` | `func (r *Reader) ReadForm(maxMemory int64, a mem.Allocator = context.allocator) *Form cant EmptyBoundary, UnexpectedEOF, UnexpectedLine, MessageTooLarge` | new memory |
| `func (p *Part) Read(d []byte) (n int, err error)` | `func (p *Part) Read(d []byte) (n int) cant EOF, UnexpectedEOF` | a call that has bytes has no error; it is the one of the next call |
| `type Form struct { Value map[string][]string; File map[string][]*FileHeader }` | the same with `[dynamic]string` and `[dynamic]*FileHeader` | the lists grow; `Form` owns everything in it |
| `func (fh *FileHeader) Open() (File, error)` | `func (fh *FileHeader) Open(a mem.Allocator = context.allocator) File cant` | new memory |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer) Writer` | see above |
| `func (w *Writer) SetBoundary(boundary string) error` | `func (w *Writer) SetBoundary(boundary string) cant AfterWrite, InvalidLength, InvalidCharacter` | the tags are below |
| `func (w *Writer) CreatePart(header textproto.MIMEHeader) (io.Writer, error)`, `CreateFormFile`, `CreateFormField` | the same with the result `PartWriter` | see above |
| `func (w *Writer) FormDataContentType() string`, `FileContentDisposition` | the same with `a mem.Allocator = context.allocator` | new memory |
| | `func (r *Reader) Free()`, `func (f *Form) Free()`, `func (w *Writer) Free()` | not in Go, where the collector frees |

- **The settings of `GODEBUG` are gone,** as every other: `multipartfiles`, `multipartmaxheaders` and `multipartmaxparts`. A form has at most 1000 parts and 10000 lines of headers, which are Go's numbers.
- `Form.RemoveAll` does not free, and `Form.Free` does not remove. A program calls both, `RemoveAll` first.
- An error of writing a part is reported again by the next part or by `Writer.Close`, once. Go reports it at every call after it. `Writer.Free` is for the program that calls neither of them: there is no other memory in a `Writer`.
- The errors behind a `Read` of a part are kept as a small value (`readEnd`), and the error of the reader once, in the `stickyErrorReader`.

## Left out

| What | Why |
|---|---|
| `ErrMessageTooLarge` | the tag `MessageTooLarge` of `Reader.ReadForm`, `Reader.NextPart` and `Reader.NextRawPart` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` of `NextPart` | the tag `EOF` of `Reader.NextPart` and of `Reader.NextRawPart`. As in Go it is also the error when the input ends within the header of a part | |
| `multipart: boundary is empty` | the tag `EmptyBoundary` of the two and of `Reader.ReadForm` | |
| `multipart: NextPart: EOF` | the tag `UnexpectedEOF` of the three | |
| `multipart: expecting a new Part; got line %q`, `multipart: unexpected line in Next(): %q` | the tag `UnexpectedLine` of the three | `msg`, the words, and `line` |
| `ErrMessageTooLarge` | the tag `MessageTooLarge` of the three | |
| `multipart: NextPart: bufio: buffer full` | the tag `BufferFull` of `bufio.Reader.ReadSlice`, passed on | `size` |
| `textproto.ProtocolError` | the tag `Protocol` of `textproto.Reader.ReadMIMEHeader`, passed on | `msg`, `line` |
| `io.EOF`, `io.ErrUnexpectedEOF` of `Part.Read` | the tags `EOF` and `UnexpectedEOF` of `Part.Read`; the errors of `quotedprintable.Reader.Read` are passed on | |
| the errors of `SetBoundary` | its tags `AfterWrite`, `InvalidLength` and `InvalidCharacter` | `length`; `at`, the place of the byte |
| `multipart: can't write to finished part` | the tag `Finished` of `PartWriter.Write` | |

## Memory

- `NewReader` allocates the `Reader`, its buffer of 4096 bytes and the boundary; a part takes its header, and its names when the program asks for them. `Reader.Free` gives all of it back.
- `ReadForm` allocates the `Form` and everything in it, `Form.Free` gives it back. When `ReadForm` fails there is neither memory nor a file, and the `Reader` holds none of the form's allocator. The header of the part that it stopped in goes with the form.
- What `ReadForm` needs to parse the headers of the parts is an arena of its own, which is emptied after each part: a form of many parts with long headers leaves nothing in `context.temp`.
- `FormDataContentType` and `FileContentDisposition` allocate one string, freed with `strings.Free(s, a)`.
- `Part.FormName` does not allocate a result: the text belongs to the part. The first call parses the header of the part, into memory of the `Reader`.
- `Part.FileName` does not allocate a result: the text belongs to the part, as the one of `FormName`.
- `Writer.Boundary` does not allocate: the text is a part of the `Writer`.
- What a `Writer` needs for the header of a part is memory of `context.allocator` until `CreatePart` returns.

## SIMD

Go has no assembly for this package, and there is no loop over bytes that would gain from it: the boundary is searched with `bytes.Index`, the ends of lines by `bufio`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `multipart_test.go` | 16 | 16 | |
| `formdata_test.go` | 12, 1 benchmark | 11 | `TestReadForm_ManyFiles_Distinct` and the rows of `TestReadFormLimits` that set `GODEBUG`, the benchmark (`varemara test` has none yet) |
| `writer_test.go` | 5 | 5 | `TestWriterBoundaryGoroutines` is `TestWriterBoundaryThreads` here |
| `example_test.go` | 1 example | | `varemara test` has no example tests. It is in the program `20.9-mime` |

Eleven tests are of this port, in `varemara_test.vare`: `TestTagsOfNextPart`, `TestTagsOfReadForm`, `TestTagsOfRead` and `TestTagsOfSetBoundary` (every tag with its route and its metadata), `TestBrokenReader`, `TestNoProgress` and `TestBrokenWriter` (the errors of what is under the package, at every place), `TestMemory` (a form that ends at every byte, with no memory and no file left), `TestMemoryOfWriter`, `TestFailedReadFormKeepsNothing` (a form that fails leaves nothing of its allocator in the Reader) and `TestReadFormScratch` (what `ReadForm` keeps of `context.temp`). 43 tests in all. The ported tests keep their data in `context.temp` and free what the package makes, so the leak check of the test runner looks at them too; only the writing of the large bodies of `TestReadForm_MetadataTooLarge` is all in `context.temp`. The package was also compared with Go's once, see `std/net/textproto/PORT.md`: of those texts 30718 were messages that were read, part by part and as a form with three limits, and 10154 were written and read again.
