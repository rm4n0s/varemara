# `io`, ported

Source: Go 1.27.3, `reference/go/src/io` (`io.go`, `multi.go`, `pipe.go`, and the tests `io_test.go`, `multi_test.go`, `pipe_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the interfaces of input and output (`Reader`, `Writer` and the others) and the functions and types that work on any of them: `Copy`, `ReadFull`, `ReadAll`, `LimitReader`, `SectionReader`, `MultiReader`, `Pipe` and the rest. All of Go's package is here. The two interfaces `Reader` and `Writer` came first (step 10.7, for the recordings of `destiny`); step 11.10 brought the rest.

`go run ./cmd/portcheck io` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

Two things differ in every function alike, beyond the conventions of SPEC §17.1 (`std/README.md`):

**A function returns its results or fails, never both** (SPEC §9.1), and Go's package returns a number of bytes beside most of its errors.

- *A `Read` returns bytes or fails.* Where Go's may return the last bytes together with `io.EOF`, a `Read` here returns the bytes and fails with `EOF` at the next call. `Copy`, `ReadAtLeast`, `ReadAll` and `MultiReader` read accordingly: an error means that the call gave no bytes.
- *A `ReadAt` that returns fewer bytes than it was asked for has reached the end*, which is the reason that Go's error gives; one that can read nothing there fails with `EOF`. `SectionReader.ReadAt` returns the shorter count where Go's returns the bytes and `EOF`.
- *A `Write` returns `len(p)` or fails.* The number that it wrote before it failed is not returned.
- *Where the package makes the error, the number is its metadata*: `n` of `ReadAtLeast.UnexpectedEOF`, `ReadFull.UnexpectedEOF`, `PipeWriter.Write.ClosedPipe` and the `ShortWrite` of a `MultiWriter`; `written` of the `ShortWrite` and `InvalidWrite` of the copy functions and of `CopyN.EOF`.
- *Where the error of a `Reader` or a `Writer` is passed on, the number is not known.* An error is not wrapped and nothing is added to it (SPEC P6): `Copy` that fails with the error of its writer does not say how many bytes it copied before. `docs/QUESTIONS.md` 60 has what would change that.
- *`ReadAll` gives back what it read* when its reader fails, and returns no data.

**A function that makes a reader or a writer takes an allocator and returns a pointer.** In Go such a function returns an interface over a new value, which the collector frees. Here the caller frees it with `free(p, a)`, and needs the pointer for that; the pointer is a `Reader` (or a `Writer`) wherever one is wanted.

| Go | Here |
|---|---|
| `func LimitReader(r Reader, n int64) Reader` | `func LimitReader(r Reader, n int64, a mem.Allocator = context.allocator) *LimitedReader` |
| `func NewSectionReader(r ReaderAt, off int64, n int64) *SectionReader` | the same with `a mem.Allocator = context.allocator` as its last parameter |
| `func NewOffsetWriter(w WriterAt, off int64) *OffsetWriter` | the same with `a` |
| `func TeeReader(r Reader, w Writer) Reader` | `func TeeReader(r Reader, w Writer, a mem.Allocator = context.allocator) *teeReader` |
| `func NopCloser(r Reader) ReadCloser` | `func NopCloser(r Reader, a mem.Allocator = context.allocator) *nopCloser` |
| `func MultiReader(readers ...Reader) Reader` | `func MultiReader(readers ...Reader) *multiReader`, and `MultiReaderIn(a mem.Allocator, readers ...Reader) *multiReader` |
| `func MultiWriter(writers ...Writer) Writer` | `func MultiWriter(writers ...Writer) *multiWriter`, and `MultiWriterIn(a mem.Allocator, writers ...Writer) *multiWriter` |
| `func Pipe() (*PipeReader, *PipeWriter)` | `func Pipe(a mem.Allocator = context.allocator) (*PipeReader, *PipeWriter)`, and `(*PipeWriter).Free()` |
| `func ReadAll(r Reader) ([]byte, error)` | `func ReadAll(r Reader, a mem.Allocator = context.allocator) []byte cant` |

A `LimitedReader{R: r, N: n}` is a reader without any memory of an allocator, and `CopyN` uses one that way. The types of `TeeReader`, `NopCloser`, `MultiReader` and `MultiWriter` are not exported, as in Go: a program holds the pointer in a variable, and cannot name its type for a field.

The other functions, Go's beside what is here:

| Go | Here |
|---|---|
| `func WriteString(w Writer, s string) (n int, err error)` | `func WriteString(w Writer, s string) int cant` |
| `func ReadAtLeast(r Reader, buf []byte, min int) (n int, err error)` | `func ReadAtLeast(r Reader, buf []byte, min int) int cant UnexpectedEOF, ShortBuffer` |
| `func ReadFull(r Reader, buf []byte) (n int, err error)` | `func ReadFull(r Reader, buf []byte) int cant UnexpectedEOF` |
| `func Copy(dst Writer, src Reader) (written int64, err error)` | `func Copy(dst Writer, src Reader) int64 cant ShortWrite, InvalidWrite` |
| `func CopyBuffer(dst Writer, src Reader, buf []byte) (written int64, err error)` | `func CopyBuffer(dst Writer, src Reader, buf []byte) int64 cant ShortWrite, InvalidWrite` |
| `func CopyN(dst Writer, src Reader, n int64) (written int64, err error)` | `func CopyN(dst Writer, src Reader, n int64) int64 cant EOF, ShortWrite, InvalidWrite` |
| `Close() error` of `Closer`, `PipeReader`, `PipeWriter` | `Close() cant` of `Closer`; the `Close` of a `PipeReader` and of a `PipeWriter` never fails and has no `cant` |
| `CloseWithError(err error) error` of the two halves of a pipe | `CloseWithError(err error)`: Go's always returns nil |
| `Seek(offset int64, whence int) (int64, error)` | `Seek(offset int64, whence int) int64 cant` in `Seeker`; `cant Whence, Offset` for `SectionReader` and `OffsetWriter` |
| the methods of the other interfaces | each returns its result and has `cant`, with the tag `EOF` for `Read`, `ReadAt`, `ReadByte` and `ReadRune` |

And what the two rules do not say:

- **Each exported function fails with its own tags.** `copyBuffer` and `readAtLeast`, which several functions share, return a `failure` (a small integer) and the error of the reader or writer; `Copy`, `CopyBuffer`, `CopyN`, `ReadAtLeast`, `ReadFull` and `multiReader.WriteTo` fail with their tag of that name, or pass the error on with `fail err`. A program asks `err.Tag == io.ReadFull.UnexpectedEOF` for the function that it called. A helper cannot fail for them: a function fails only with its own tags (SPEC §6), and the tag of a function that is not exported cannot be named.
- **`EOF` passes through.** A function that reads to the end of its reader and has nothing to return passes the `EOF` of that reader on as it is (`ReadFull` of an empty reader): the tag is the `EOF` of that `Read`, which `io.Reader.Read.EOF` stands for. `SectionReader.Read` turns the `EOF` of the `ReadAt` under it into its own, because the tag of a `ReadAt` is not the tag of a `Read`.
- **`NopCloser` has one type**, which always has `WriteTo`: its `WriteTo` is `Copy(w, r)`, which calls the `WriteTo` of `r` when it has one and reads `r` otherwise. Go has two types, one with `WriteTo` and one without, and returns them in an interface; here the function returns a pointer, which has one type. What a `Copy` from the result does is the same.
- **`MultiReader` and `MultiWriter` are one block each**: the value and its list, so that one `free` gives both back (`listBlock`). Go makes the list as a slice of its own.
- **`Discard` is a pointer** to the one value of its type, since an interface holds a pointer (SPEC §5.1), and its `ReadFrom` reads into an array of 8192 bytes of the function where Go takes a buffer from a `sync.Pool`.
- **`ReadAll` reads into a dynamic array**, which grows by half when it is nearly full; Go gathers pieces of growing size and copies them once at the end.
- **A pipe remembers how each end was closed**, not an error: `Close` and `CloseWithError(nil)` are the tag `EOF` of `PipeReader.Read` and `ClosedPipe` of `PipeWriter.Write` for the other end. `CloseWithError(err)` keeps a copy of `err`, which is lent to it (SPEC §9.6), and every `Read` or `Write` of the other end fails with a copy of that copy, which its caller holds. `PipeWriter.Free` is new: it gives back the block of the two halves, the three channels and the copies.
- **Go's `select` in the pipe is `sync.Select`**, which takes the first case that can go, in the order they are written, where Go picks one at random.
- **The embedded fields are inside the package, and stay as they were written** (step 38.4 looked at them: the language has embedding now, and none of these is seen by a program): `PipeReader` has its `pipe` as the field `p`, `onceError` its mutex as `mu`, and `nopCloser` its reader as `r` with a `Read` of its own. The embedded `pipe` of Go's `PipeReader` and `PipeWriter` has no exported method, so a program sees the same type.

## Left out

| What | Why |
|---|---|
| `ErrShortWrite`, `ErrShortBuffer`, `ErrUnexpectedEOF`, `ErrClosedPipe` (and `EOF`) | they are tags: see "Errors and their tags" |
| `ErrNoProgress` | Go declares it here for the packages that report it (`bufio`); it will be a tag of their functions |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `EOF` | the tag `EOF` of every `Read` that reports the end: `LimitedReader.Read`, `SectionReader.Read`, `PipeReader.Read`, the `Read` of a `MultiReader`; of `SectionReader.ReadAt`; and of `CopyN` when its reader ended early. A caller asks through the interface: `err.Tag == io.Reader.Read.EOF` | `written` for `CopyN` |
| `ErrUnexpectedEOF` | `UnexpectedEOF` of `ReadAtLeast` and of `ReadFull` | `n`, the bytes that were read |
| `ErrShortBuffer` | `ShortBuffer` of `ReadAtLeast` | |
| `ErrShortWrite` | `ShortWrite` of `Copy`, `CopyBuffer`, `CopyN`, of the `WriteTo` of a `MultiReader`, and of the `Write` and `WriteString` of a `MultiWriter` | `written`, the bytes copied before; `n` for a `MultiWriter`, what its writer accepted |
| `errInvalidWrite` | `InvalidWrite` beside each `ShortWrite` of the copy functions | `written` |
| `errWhence` | `Whence` of `SectionReader.Seek` and `OffsetWriter.Seek` | `whence` |
| `errOffset` | `Offset` of `SectionReader.Seek`, `OffsetWriter.Seek` and `OffsetWriter.WriteAt` | `offset` |
| `ErrClosedPipe` | `ClosedPipe` of `PipeReader.Read` and `PipeWriter.Write` | `n` for `Write`, the bytes that readers consumed |

27 tags in all, one of them of a type that a program does not see (`eofReader`, which stands in a `MultiReader`'s list for a reader that was read to its end).

## Memory

- `LimitReader`, `NewSectionReader`, `NewOffsetWriter`, `TeeReader` and `NopCloser` allocate one block of `a`, which is freed with `free(p, a)`.
- `MultiReader` and `MultiWriter` allocate one block of `context.allocator`, `MultiReaderIn` and `MultiWriterIn` one of `a`: the value and its list. `free(p, a)` gives it back. A `MultiReader` that holds only another `MultiReader` reads from the list of that one, which must live as long.
- `Pipe(a)` allocates four blocks of `a`: the two halves, which are one, and three channels. A `CloseWithError` with an error adds a copy of it. `(*PipeWriter).Free()` gives all of it back, when no thread is in the pipe any more. A `Read` or `Write` that fails with the error of the other end returns a copy in memory of `context.allocator`, which the caller holds as any error.
- `ReadAll(r, a)` allocates: the data is the start of one block of `a`, also when it is empty, freed with `free(data, a)`. Nothing is left when it fails.
- `Copy`, `CopyN` and the `WriteTo` of a `MultiReader` take a buffer of 32 KB from `context.temp` (`CopyN` one as long as its limit when that is less); `CopyBuffer` takes the buffer it is given. The buffer goes back on every way out (`runtime.GiveBack`: a `free` does nothing on an arena, but an arena cuts the block that it gave out last), so a program that copies in a loop does not fill `context.temp` (`TestCopyGivesItsBufferBack`). It stays when the reader or the writer took memory from `context.temp` meanwhile and left it there: that lies above it. A reader with `WriteTo` or a writer with `ReadFrom` needs none.
- `WriteString` allocates nothing: a writer without `WriteString` gets the bytes of the string as they are, without the copy that Go's `[]byte(s)` makes.
- The end of a reader is an error, and an error is a block of `context.allocator` (SPEC §9.4): a `Copy` that reads its source to the end takes one block and frees it. `TestMemory` counts it.

## SIMD

Nothing here is a loop over bytes that vectors would make faster: the package moves bytes with `copy`, which is the runtime's `memmove`, and with the `Read` and `Write` of others. Go has no assembly for the package. The loops are over readers and writers (`multiWriter.Write`, `MultiWriterIn`), one call each.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `io_test.go` | 26, 2 benchmarks | 25 | `TestReadAtLeastWithDataAndEOF`: a reader that returns its last bytes together with `EOF`, which a `Read` cannot do here, so the test would be `TestReadAtLeast` again; the 2 benchmarks (`varemara test` has no benchmarks yet) |
| `multi_test.go` | 15 | 15 | |
| `pipe_test.go` | 13 | 13 | |
| `example_test.go` | 18 examples | | all: `varemara test` has no example tests |
| `export_test.go` | helpers | | it exports `errInvalidWrite`, `errWhence` and `errOffset` for Go's package `io_test`; the tests here are in the package itself |

Four tests are of this port: `TestTags` and `TestMultiTags` assert the route and the metadata of the tags that Go's tests do not reach; `TestReadAll` reads readers of seven sizes and one that fails (Go tests `ReadAll` with the package `os`); `TestMemory` counts the blocks of every function that makes a reader or a writer, frees each, and counts what `Copy` takes. In all, 53 of Go's 54 tests and 4 of this port: 57 tests. `varemara test` asks for all 27 tags and gets them. The tests also pass under the thread sanitizer with clang.

What changed in the tests that were ported:

- They are in the package itself (`package io`); Go's are in `io_test` and import the package with a dot.
- `helpers_test.vare` has what the tests take from `bytes`, `strings` and `os`, written for Varemara, because those packages import `io` and the tests of a package are in the package (SPEC §15), where Go's are in `io_test`: `Buffer` (a `bytes.Buffer` without `ReadFrom` and `WriteTo`, which Go's tests make by hiding the two), `fullBuffer` (a `bytes.Buffer` with them, which remembers their calls: it is also Go's `writeToChecker`), `stringReader` (`strings.Reader` and `bytes.Reader`), `memFile` (the temporary file of the package `os` in the four tests of `OffsetWriter`), and two functions that fail, `fake` and `other`, for Go's `errors.New`. Their memory is `context.temp`.
- An expected error is asked for by its route (`err.HasRoute(CopyN.EOF)`) or its tag, and a number that Go returns beside an error is read from the metadata.
- The readers and writers of Go's tests that return bytes and an error together return them one after the other: `failReader` (Go's `zeroErrReader`), `dataAndErrorBuffer`, `byteThenEOFReader` (Go's `byteAndEOFReader`), and `wantedReader` and `halfWriter` return their count without an error. `TestMultiReaderFinalEOF` therefore reads twice.
- `TestSectionReader_ReadAt` has a bool where Go's table has `EOF` or nil; one row differs, the read over the end of the section, which returns its bytes without an error.
- `TestNopCloserWriterToForwarding` asks that the `WriteTo` of a reader is called and that a reader without one is read: in Go it asks which of the two types the result has.
- `TestMultiWriterSingleChainFlatten` and `TestMultiReaderFlatten` compare the depth of calls from `runtime.Callers` in Go. Here the first looks at the list of the writer and counts the calls, and the second reads the depth from the route of the error.
- `TestMultiReaderFreesExhaustedReaders` waits for the garbage collector in Go; here it asks that the list no longer holds the reader that ended.
- `TestMultiWriter` has a writer that sums its bytes (FNV-1a) where Go has SHA-1 of `crypto/sha1`.
- `TestMultiWriter_WriteStringSingleAlloc` asks for no allocation where Go allows one.
- In the tests of the pipe a goroutine is a thread of a `sync.WaitGroup`, a channel a `*sync.Chan`, and a thread reports through its channel: the methods of `testing.T` are for the thread of the test. `delayClose` does not sleep (there is no clock yet). `TestPipeCloseError` compares tags where Go compares values of two error types. Every pipe is freed.
