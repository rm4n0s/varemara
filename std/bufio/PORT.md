# `bufio`, ported

Source: Go 1.27.3, `reference/go/src/bufio` (`bufio.go`, `scan.go`, and the tests `bufio_test.go`, `scan_test.go`), and for the tests three readers of `reference/go/src/testing/iotest/reader.go`; BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes through a buffer: a `Reader` and a `Writer` around a reader and a writer of `io`, a `ReadWriter` of the two, and a `Scanner` that cuts its input into tokens with a split function (`ScanLines`, `ScanWords`, `ScanRunes`, `ScanBytes`, or one of the program). All of Go's package is here. Its nine error variables are tags.

`go run ./cmd/portcheck bufio` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

Three things differ in the whole package, beyond the conventions of SPEC §17.1 (`std/README.md`).

**A method returns its bytes or fails, never both** (SPEC §9.1), and Go's package returns bytes beside an error in many places. The rule is the one of `io` (`std/io/PORT.md`): the bytes come first, without an error, and the call after them, which has no bytes to return, fails.

- *What the reader under a `Reader` found in place of bytes stays in the `Reader`* until a method has nothing else to return: the end of the input, an error, or too many reads that gave nothing. Go keeps it the same way (the field `err`) and hands it out together with the last bytes.
- *`ReadSlice`, `ReadBytes` and `ReadString` return what was read before the end or the error*, which does not end in the delimiter then, and fail at the next call. A line without its delimiter is the last one before a failure, where Go says "err != nil if and only if the line does not end in delim".
- *`ReadSlice` fails with `BufferFull` and takes nothing* when the buffer is full without a delimiter: the bytes stay in the buffer, for `ReadLine`, `Read`, `Peek` or `Discard`. Go returns the whole buffer beside the error. `ReadLine`, `ReadBytes` and `ReadString` go on over a full buffer as in Go.
- *`Peek` returns fewer bytes than it was asked for* when the reader ended or failed before it gave that many, and fails only when there is no byte at all; it is what `bytes.Buffer.Peek` does (step 11.11). With a count above the size of the buffer it fails with `BufferFull`, and what was read is still buffered.
- *`Discard` fails when it skipped fewer bytes*: its own `EOF` and `NoProgress` have the number that it skipped as the metadata `discarded`; the error of the reader is passed on without it.
- *A write returns its count or fails.* The number of bytes that went out before the failure is not returned (`std/io/PORT.md` has why). When the writer under a `Writer` fails, the buffer keeps all its data, since a `Write` that fails does not say how many bytes it wrote; Go drops the bytes that the failing `Write` counted.
- *A split function returns `(advance int, token []byte, final bool)` and has `cant`.* Go's returns `(advance, token, err)`, and the error `ErrFinalToken` beside a token says that the token is the last one: a result and an error together. Here `final` says it, and a split function that cannot go on fails. `return 0, data, bufio.ErrFinalToken` is `return 0, data, true`.

**Go's errors are tags, each of the method that reports it** (below). Where Go keeps an error value in the `Reader`, the `Writer` or the `Scanner` and returns the same value from every method, the type has a small number here that says what happened (`readEnd`, `writeEnd`, `scanEnd`), and the method that reports it fails with its own tag of that name. Only an error that came from outside (the reader, the writer, the split function) is held as an error, and passed on.

**A `Reader`, a `Writer` and a `Scanner` own memory, are returned as values, and have `Free`.** It is the choice of `bytes.Buffer` and `strings.Builder` (`docs/QUESTIONS.md` 61): the constructors return the value, the methods are called on the variable that holds it, and `&r` is what an interface of `io` takes.

| Go | Here |
|---|---|
| `func NewReaderSize(rd io.Reader, size int) *Reader` | `func NewReaderSize(rd io.Reader, size int, a mem.Allocator = context.allocator) Reader` |
| `func NewReader(rd io.Reader) *Reader` | `func NewReader(rd io.Reader, a mem.Allocator = context.allocator) Reader` |
| `func NewWriterSize(w io.Writer, size int) *Writer` | `func NewWriterSize(w io.Writer, size int, a mem.Allocator = context.allocator) Writer` |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` |
| `func NewScanner(r io.Reader) *Scanner` | `func NewScanner(r io.Reader, a mem.Allocator = context.allocator) Scanner` |
| `func NewReadWriter(r *Reader, w *Writer) *ReadWriter` | `func NewReadWriter(r *Reader, w *Writer) ReadWriter`: nothing is allocated |
| | `func (b *Reader) Free()`, `func (b *Writer) Free()`, `func (s *Scanner) Free()`: not in Go |

The methods, Go's beside what is here:

| Go | Here |
|---|---|
| `func (b *Reader) Peek(n int) ([]byte, error)` | `func (b *Reader) Peek(n int) []byte cant NegativeCount, BufferFull, EOF, NoProgress` |
| `func (b *Reader) Discard(n int) (discarded int, err error)` | `func (b *Reader) Discard(n int) (discarded int) cant NegativeCount, EOF, NoProgress` |
| `func (b *Reader) Read(p []byte) (n int, err error)` | `func (b *Reader) Read(p []byte) (n int) cant EOF, NoProgress` |
| `func (b *Reader) ReadByte() (byte, error)` | `func (b *Reader) ReadByte() byte cant EOF, NoProgress` |
| `func (b *Reader) UnreadByte() error` | `func (b *Reader) UnreadByte() cant InvalidUnreadByte` |
| `func (b *Reader) ReadRune() (r rune, size int, err error)` | `func (b *Reader) ReadRune() (r rune, size int) cant EOF, NoProgress` |
| `func (b *Reader) UnreadRune() error` | `func (b *Reader) UnreadRune() cant InvalidUnreadRune` |
| `func (b *Reader) ReadSlice(delim byte) (line []byte, err error)` | `func (b *Reader) ReadSlice(delim byte) (line []byte) cant BufferFull, EOF, NoProgress` |
| `func (b *Reader) ReadLine() (line []byte, isPrefix bool, err error)` | `func (b *Reader) ReadLine() (line []byte, isPrefix bool) cant EOF, NoProgress` |
| `func (b *Reader) ReadBytes(delim byte) ([]byte, error)` | `func (b *Reader) ReadBytes(delim byte, a mem.Allocator = context.allocator) []byte cant EOF, NoProgress` |
| `func (b *Reader) ReadString(delim byte) (string, error)` | `func (b *Reader) ReadString(delim byte, a mem.Allocator = context.allocator) string cant EOF, NoProgress` |
| `func (b *Reader) WriteTo(w io.Writer) (n int64, err error)` | `func (b *Reader) WriteTo(w io.Writer) (n int64) cant NoProgress` |
| `func (b *Writer) Flush() error` | `func (b *Writer) Flush() cant ShortWrite` |
| `func (b *Writer) Write(p []byte) (nn int, err error)` | `func (b *Writer) Write(p []byte) (nn int) cant ShortWrite` |
| `func (b *Writer) WriteByte(c byte) error` | `func (b *Writer) WriteByte(c byte) cant ShortWrite` |
| `func (b *Writer) WriteRune(r rune) (size int, err error)` | `func (b *Writer) WriteRune(r rune) (size int) cant ShortWrite` |
| `func (b *Writer) WriteString(s string) (int, error)` | `func (b *Writer) WriteString(s string) int cant ShortWrite` |
| `func (b *Writer) ReadFrom(r io.Reader) (n int64, err error)` | `func (b *Writer) ReadFrom(r io.Reader) (n int64) cant ShortWrite, NoProgress` |
| `func (s *Scanner) Err() error` | `func (s *Scanner) Err() cant TooLong, NegativeAdvance, AdvanceTooFar, BadReadCount, NoProgress` |
| `func (s *Scanner) Text() string`, a new string | `func (s *Scanner) Text() string`, a view of the token |
| `type SplitFunc func(data []byte, atEOF bool) (advance int, token []byte, err error)` | `type SplitFunc func(data []byte, atEOF bool) (advance int, token []byte, final bool) cant` |
| `func ScanLines(data []byte, atEOF bool) (advance int, token []byte, err error)`, and `ScanBytes`, `ScanRunes`, `ScanWords` | `func ScanLines(data []byte, atEOF bool) (advance int, token []byte, final bool) cant`, and the three alike: they never fail, and have `cant` so that each is a `SplitFunc` |

And what the three rules do not say:

- **`Scanner.Scan` and `Scanner.Err` keep Go's shape**: `for s.Scan() { ... }` and then `err := s.Err()`, which is Go's line. `Err` is a function that fails: it has the tags of the `Scanner`'s own errors, and passes the error of the reader or of the split function on as a copy, which its caller holds, each time that it is called. The end of the input is no error for it, as in Go.
- **`Scanner.Text` is a view** of the token, valid until the next `Scan`, as the slice of `Bytes` is. Go copies the token into a new string. A program that keeps the text copies it with `strings.Clone(s.Text(), a)`.
- **`NewReaderSize` and `NewWriterSize` always make a buffer.** Go's return their argument when it is a `Reader` (a `Writer`) with a buffer of that size, and two variables then name one `Reader`: with `Free`, the second `Free` would free the buffer of the first. `Reset(b)` of a `Reader` or a `Writer` to itself still does nothing, as in Go.
- **`Reset` of the zero value takes the buffer from `context.allocator`**, and `Free` gives it back there. `Reset` frees the error that the value still holds.
- **A sticky error is a copy each time.** A `Writer` that its writer stopped holds that error; every method fails with `err.Clone()` from then on, which the caller holds and frees with its variable, and the route of the copy is the route of the first failure. A write that came short without an error is the tag `ShortWrite` of the method that is called, with its own route.
- **`Writer.ReadFrom` keeps a copy** of the error of the writer's own `ReadFrom` and fails with the error itself; an error of the reader that it reads is passed on and not kept, as in Go.
- **`Writer.WriteRune` into a buffer smaller than a rune** encodes into an array of the function and calls `Write`; Go calls `WriteString(string(r))`. It fails with the tag of `WriteRune`.
- **`ReadBytes` and `ReadString` gather into one dynamic array** of the allocator (`collectFragments`): a line that fits the buffer is one allocation of its length, and a longer one grows as it is read. Go copies every full buffer and joins the copies at the end. The string of `ReadString` is that block, as the string of a `strings.Builder` is.
- **The `ReadWriter` has fields, and its methods are written out.** In Go the `*Reader` and the `*Writer` are embedded; here they are the fields `Reader` and `Writer`, and the twenty methods that Go's `ReadWriter` has through them are functions of one line that pass the call on (with a bare `cant` and `try`, so that the tag and the route are those of the method that failed). `Size`, `Reset` and `Buffered` are methods of both, so Go's `ReadWriter` has none of them, and neither has this one; nor `Free`: a `ReadWriter` owns nothing.
- **Three panics stay panics**, with Go's messages: a reader that returns a negative count (`bufio: reader returned negative count from Read`), a split function that returns empty tokens at the end without end (`bufio.Scan: too many empty tokens without progressing`), and `Split` or `Buffer` after `Scan`. In Go the first panics with an error value; here the message is the panic.
- **`errorRune`** is written as its three bytes; Go converts `string(utf8.RuneError)` when the program starts.
- **Go's built-in `max` and `min`** are an `if` each (`NewReaderSize`, `Scan`).

## Left out

Nothing of Go's functions, types and methods. The nine error variables are tags (next section), and are named there.

## Errors and their tags

37 tags. A caller asks by the method, `err.Tag == bufio.Reader.ReadString.EOF`, or through the interface where the method is one of an interface of `io`: `err.Tag == io.Reader.Read.EOF`, `io.ByteReader.ReadByte.EOF`, `io.RuneReader.ReadRune.EOF`.

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` from a `Reader` | the tag `EOF` of `Reader.Read`, `Reader.ReadByte`, `Reader.ReadRune`, `Reader.ReadSlice`, `Reader.ReadLine`, `Reader.ReadBytes`, `Reader.ReadString`, `Reader.Peek` and `Reader.Discard`. `WriteTo` reads to the end, which is no error for it | `discarded` of `Discard` |
| `io.ErrNoProgress` | the tag `NoProgress` of the same nine methods (`Read` reads once and never finds it itself: it reports what a `Peek` before it found), of `Reader.WriteTo`, of `Writer.ReadFrom` and of `Scanner.Err`: a hundred reads gave no byte and no error | `discarded` of `Discard` |
| `ErrBufferFull` | the tag `BufferFull` of `Reader.ReadSlice` (the buffer is full without the delimiter) and of `Reader.Peek` (more bytes are asked for than the buffer has) | `size`, the size of the buffer; `n` of `Peek`, the count that was asked for |
| `ErrNegativeCount` | the tag `NegativeCount` of `Reader.Peek` and `Reader.Discard` | `n` |
| `ErrInvalidUnreadByte` | the tag `InvalidUnreadByte` of `Reader.UnreadByte` | |
| `ErrInvalidUnreadRune` | the tag `InvalidUnreadRune` of `Reader.UnreadRune` | |
| `io.ErrShortWrite` from a `Writer` | the tag `ShortWrite` of `Writer.Flush`, `Writer.Write`, `Writer.WriteByte`, `Writer.WriteRune`, `Writer.WriteString` and `Writer.ReadFrom`: the writer took fewer bytes than the buffer had, without an error | |
| `ErrTooLong` | the tag `TooLong` of `Scanner.Err` | |
| `ErrNegativeAdvance` | the tag `NegativeAdvance` of `Scanner.Err` | |
| `ErrAdvanceTooFar` | the tag `AdvanceTooFar` of `Scanner.Err` | |
| `ErrBadReadCount` | the tag `BadReadCount` of `Scanner.Err` | |
| `ErrFinalToken` | no error: the third result of a `SplitFunc`, `final` | |
| the error of the reader, of the writer, of the split function | passed on as it is (SPEC P6): by the method that finds no bytes to return, by every method of a `Writer` that was stopped (a copy), by `Scanner.Err` (a copy) | |

The messages are Go's. The routes: an error of the package starts at the method that reports it (`Reader.ReadLine.EOF`); an error that is passed on has the route of the read or the write that failed, which may be an earlier call than the one that reports it (`Reader.Peek->Reader.fill->twoThen.Read.Broken`, reported by the `Read` after the `Peek`).

## Memory

Go's code never frees: every function was read for what it allocates.

- `NewReader(rd, a)` and `NewReaderSize(rd, size, a)` allocate the buffer, one block of `a`, which `Reader.Free` gives back. `NewWriter(w, a)` and `NewWriterSize(w, size, a)` alike, with `Writer.Free`; what was not flushed is lost with it.
- `NewScanner(r, a)` allocates nothing. `Scan` takes a buffer of 4096 bytes of `a` when it first needs one, and a buffer of twice the size, for which it gives the smaller one back, when a token does not fit, up to `MaxScanTokenSize`. `Scanner.Free` gives the buffer back. A buffer that the program gave with `Scanner.Buffer` stays the program's: the `Scanner` never frees it, and takes memory of `a` only for a larger one.
- `Reader.Reset` and `Writer.Reset` of a zero value allocate the buffer from `context.allocator`; of any other value they allocate nothing.
- `Reader.ReadBytes(delim, a)` allocates the line, one block of `a`, which the caller frees with `free(line, a)`. `Reader.ReadString(delim, a)` allocates the string, one block of `a`, which the caller frees with `strings.Free(line, a)`. Nothing of `a` is allocated when they fail.
- **An error that a value holds is freed with the value**: a `Reader` holds the error of its reader until a method passes it on, a `Writer` the error that stopped it, a `Scanner` the error of its reader or of its split function. `Free` and `Reset` free it. So a `Reader`, a `Writer` or a `Scanner` whose buffer is temporary memory is freed all the same when it may hold an error: the error is memory of `context.allocator` (SPEC §9.4).
- `Reader.Peek` does not allocate: the slice is a part of the buffer, valid until the next read.
- `Reader.ReadSlice` does not allocate: the slice is a part of the buffer, valid until the next read.
- `Reader.ReadLine` does not allocate: the line is a part of the buffer, valid until the next read.
- `Writer.AvailableBuffer` does not allocate: the slice is the free part of the buffer, with no length, valid until the next write.
- `Scanner.Bytes` does not allocate: the token is a part of the buffer of the `Scanner`, valid until the next `Scan`.
- `Scanner.Text` does not allocate: the string is a view of that token (Go's allocates).
- `ScanBytes` does not allocate, nor `ScanRunes`, `ScanLines` and `ScanWords`: a token is a part of the data that the function was given.
- `ScanRunes` does not allocate; `ScanLines` does not allocate; `ScanWords` does not allocate.
- `NewReadWriter` allocates nothing, and the methods of a `ReadWriter` allocate what the methods of its `Reader` and its `Writer` do.
- Every other method allocates nothing while it does not fail; a failure is an error, one block of `context.allocator` that its variable frees (SPEC §9.6). `TestNoMemory` counts.

## SIMD

Go has no assembly for this package. The functions whose work is a loop over bytes. What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

- `Reader.ReadSlice` (and through it `ReadLine`, `ReadBytes`, `ReadString`) and `ScanLines` look for one byte with `bytes.IndexByte`, which is on the list of `bytes` (`std/bytes/PORT.md`): they get the vectors with it, and need none of their own.
- `ScanWords` decodes rune by rune and asks `isSpace` for each. For text that is ASCII, a vector can compare 16 or 32 bytes at once with the six ASCII spaces and give the position of the first space or the first byte that is none; a byte above 0x7F in the block sends it back to the loop.
- `ScanRunes` and `ScanBytes` return one rune or one byte at a call: there is no loop to speed up.
- The copies (`fill`, `Read`, `Write`, `WriteString`) are `copy`, which is the runtime's.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `bufio_test.go` | 56, 11 benchmarks | 55 | `TestNegativeRead`, which recovers a panic: a program, see below. The benchmarks (`varemara test` has none yet) |
| `scan_test.go` | 23 | 22 | `TestDontLoopForever`, which recovers a panic: a program |
| `net_test.go` | 1 | | `TestCopyUnixpacket`: it copies through a Unix socket (`net`, step 20.6) |
| `example_test.go` | 9 examples | | all: `varemara test` has no example tests. The program `11.14-bufio` has the cases of eight of them |
| `export_test.go` | `IsSpace`, `DefaultBufSize`, `Scanner.MaxTokenSize`, `Scanner.ErrOrEOF` | | the tests are in the package: they call `isSpace`, read `defaultBufSize` and the field of the `Scanner`; `MaxTokenSize` is a method in `scan_test.vare` |

Eleven tests are of this port. In `tags_test.vare`: `TestReaderEOF`, `TestReaderNoProgress` and `TestReaderPassesOn` ask every method of a `Reader` for its tag and its route at the end of the input, over a reader that gives nothing, and over one that fails, and that the bytes come before the failure; `TestWriterShortWrite` and `TestWriterPassesOn` do the same for a `Writer`, method by method; `TestScannerAdvance` asks for the two tags that Go's tests do not reach, and `TestScannerFinal` for the third result of a split function; `TestReadWriter` calls the twenty methods of a `ReadWriter`. In `memory_test.vare`: `TestMemory` counts the blocks of every function that allocates and frees them, `TestScannerBuffer` asks that the buffer of the program stays the program's, `TestNoMemory` that reading and writing take no memory. In all, 77 of Go's 80 tests and 11 of this port: 88 tests. `varemara test` asks for all 37 tags and gets them.

Five programs under `testdata/run`:

- `11.14-bufio` uses the package from a program, with the cases of Go's examples. Its 37 lines are the lines that the same program prints in Go 1.27.3, written there with Go's signatures.
- `11.14-negative-read` and `11.14-scan-empty-tokens` are the two tests of Go that recover a panic; `11.14-split-after-scan` and `11.14-buffer-after-scan` are the two other panics of the package, which Go does not test. Each ends with Go's message and the exit code 2.

What changed in the tests that were ported:

- They are in the package itself (`package bufio`); Go's are in `bufio_test` and import the package with a dot.
- `iotest_test.vare` has the readers of Go's `testing/iotest` that the tests use (`OneByteReader`, `HalfReader`, `TimeoutReader`), which make their value in temporary memory. `DataErrReader`, which returns the last bytes and the error together, cannot be written: `TestReader` and `TestWriterReadFrom` run without that row.
- Go's test readers that return bytes and an error together return the bytes, and fail at the next read: `testReader`, `eofReader`, `negativeEOFReader`, the reader of the second part of `TestPeek` (`dataAndEOFReader` in Go), the three scripted readers of `TestReaderDiscard` (the type `fiveThenError` here; Go has a list of functions in each row).
- A table that has an error value in Go has its message (`errorWriterTests`, `errorWriterToTests`, `errorReaderFromTests`, `TestReaderDiscard`) or a bool for "the end" (`readLineNewlinesTests`, `TestReadZero`), and the tests assert the tag or the route where Go compares the value.
- `TestBufferFull` asks for the failure and that nothing was taken, reads the 16 bytes another way, and goes on as Go's does. `TestPeek` asks for the failure of `Peek(32)` and then for the bytes; it has one more case, a `Peek` for more than the reader has.
- `TestUnreadRuneError`: the `ReadSlice` at the end returns the rest without an error, and the call after it is the `EOF`.
- `TestNewReaderSizeIdempotent` and `TestNewWriterSizeIdempotent` ask for what is true here: a `Reader` over a `Reader` has a buffer of its own, both read, and nothing leaks. `TestWriterReset` flushes both `Writer`s of its last part for the same reason.
- `TestReaderReset` and `TestWriterReset` zero the value with `Free` where Go assigns `Reader{}`, and have one more case: `Reset` to itself.
- `TestZeroReader` calls `ReadByte` directly; Go's reads on another goroutine and gives it a second.
- `TestReadStringAllocs` counts with the allocator that `ReadString` is given, in place of `testing.AllocsPerRun`; `TestWriterAppend` makes its dynamic array in the room of `AvailableBuffer` through a `mem.Fixed`, as the test of `bytes.Buffer` does, since `append` works on a dynamic array only.
- `TestSplitError` and `TestErrAtEOF`: Go's `testError` is the tag `TestError` of the two split functions, which are function literals, and the tests assert the route (`Scanner.Scan->TestSplitError.func1.TestError`).
- `TestSpace` prints a rune with `%#x` where Go's has `%#U`, and `TestScanLongLines` its lines whole where Go's has `%.100q`.
- The random numbers of `TestWriterAppend` are SplitMix64 in place of `math/rand`; `text` stands for `string(b)` and `msg` for the `%v` of an error.
- A `Reader`, a `Writer` or a `Scanner` of a test is freed with `defer`, or made in `context.temp` where it holds no error.
