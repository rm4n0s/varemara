# `encoding/csv`, ported

Source: Go 1.27.3, `reference/go/src/encoding/csv` (`reader.go`, `writer.go`, `reader_test.go`, `writer_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes comma-separated values (RFC 4180, with Go's options). All of Go's package is here; its errors are tags.

`go run ./cmd/portcheck encoding/csv` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) *Reader` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) Reader` | the `Reader` owns its buffers; a value, as in `bufio` |
| `func (r *Reader) Read() (record []string, err error)` | `func (r *Reader) Read(a mem.Allocator = context.allocator) (record []string) cant EOF, InvalidDelim, BareQuote, Quote, FieldCount` | the record is new memory |
| `func (r *Reader) ReadAll() (records [][]string, err error)` | `func (r *Reader) ReadAll(a mem.Allocator = context.allocator) (records [][]string) cant InvalidDelim, BareQuote, Quote, FieldCount` | the same |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` | the `Writer` owns its buffer |
| `func (w *Writer) Write(record []string) error` | `func (w *Writer) Write(record []string) cant InvalidDelim` | |
| `func (w *Writer) WriteAll(records [][]string) error` | `func (w *Writer) WriteAll(records [][]string) cant` | |
| | `func (r *Reader) Free()`, `func (w *Writer) Free()` | not in Go, where the collector frees |

- **A record with another number of fields than `FieldsPerRecord` is lost.** Go returns it beside `ErrFieldCount`. A function here returns a result or fails (SPEC §9.1), so `Read` fails with `FieldCount`, which has the number of fields that the record had. As in Go the failure ends nothing: the next `Read` gives the next record, and `FieldPos` answers for the record that was refused. A program that wants such records sets `FieldsPerRecord` to a negative number and looks at `len(record)`.
- **A record that an error of the reader cut short is lost**, and `Read` fails with that error. Go returns what there was beside it.
- **`readRecord` says what it found with a small number** (`readEnd`), and `Read` and `ReadAll` fail with their own tags for it, as the methods of `bufio` do. Only an error of the reader is held as an error, and passed on.
- **`Writer.Flush` has no result and `Writer.Error` returns an error**, as in Go: an error of the writer stays in the `Writer`, and each `Error` gives a copy of it.
- **`readLine` asks `bufio.Reader` twice at the last line**, because `ReadSlice` gives the bytes first and the end or the error at the call after them, and takes a line that is longer than the buffer out of it piece by piece, because `ReadSlice` fails with `BufferFull` and leaves it there.

## Left out

| What | Why |
|---|---|
| `ParseError`, with `ParseError.Error` and `ParseError.Unwrap` | its fields are metadata of the tags (next section) |
| `ErrTrailingComma` | deprecated in Go: nothing returns it |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrBareQuote` | the tag `BareQuote` of `Reader.Read` and `Reader.ReadAll` | `startLine`, `line`, `column`: the fields `StartLine`, `Line` and `Column` of Go's `ParseError` |
| `ErrQuote` | the tag `Quote` of both | the same |
| `ErrFieldCount` | the tag `FieldCount` of both | the same, and `fields`, how many the record has |
| "csv: invalid field or comment delimiter" | the tag `InvalidDelim` of both, and of `Writer.Write` | |
| `io.EOF` of `Read` | the tag `EOF` of `Reader.Read` | |
| an error of the reader or of the writer | passed on as it is | |

The message is Go's text without the place: Go's `ParseError` writes "parse error on line 2, column 5: " before it.

## Memory

- `NewReader(r, a)` allocates the buffer of its `bufio.Reader`, 4096 bytes of `a`. The other buffers (a line that does not fit, the text of the record, the ends and the places of its fields) grow in `a` when the first record is read, and are used again for every record. `Reader.Free` gives all of them back.
- `Reader.Read(a)` allocates the record: one block of `a` with the strings and, behind them, the text that they are slices of. The caller frees it with `free(record, a)`, and never a field of it.
- With `ReuseRecord` `Read` allocates nothing of its `a`. The record is memory of the `Reader`, good until the next `Read`, and is not freed.
- `Reader.ReadAll(a)` allocates one block of `a` with the list, the records and all of their text, which the caller frees with one `free(records, a)`. It is nil when there is no record. While it reads, the text is gathered in memory of the `Reader`'s allocator, which is given back before it returns, also when it fails.
- `NewWriter(w, a)` allocates one buffer of 4096 bytes of `a`, which `Writer.Free` gives back without flushing it.
- `Writer.Write`, `Writer.WriteAll` and `Writer.Flush` allocate nothing while they do not fail. `Writer.Error` gives a copy of the error, which its variable frees.

## SIMD

Go has no assembly for this package. The loops, for M25:

- **`Writer.fieldNeedsQuotes`**: is one of four bytes (`\n`, `\r`, `"` and `Comma`) in the field? 16 or 32 bytes at a time, four compares for equality joined by "or", and a mask that is zero for most fields.
- **`Writer.Write`** looks for the three bytes that are written differently with `strings.IndexAny`, which has its own entry in `std/strings/PORT.md`.
- **`Reader.readRecord`** finds the delimiter and the quotes with `bytes.IndexRune` and `bytes.IndexByte`, a call for every field: the vectors are in `bytes`. Fields are short, so a larger gain would be one pass over the line that makes a mask of the delimiters and the quotes of 64 bytes and walks its bits. That is another algorithm than Go's, to be tried only against a measurement.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 1 with a table of 68 cases, 8 benchmarks | 1, the case `HugeLines` as a test of its own | the benchmarks (`varemara test` has none yet) |
| `writer_test.go` | 2, 1 benchmark | 2 | the benchmark |
| `fuzz_test.go` | 1 fuzz test | | `varemara test` has none; the program below reads every short text |
| `example_test.go` | 5 examples | | all: `varemara test` has no example tests |

Five tests are of this port, in `memory_test.vare`: `TestOneBlock` (counts the blocks of a record and of `ReadAll`), `TestReuseRecord`, `TestReaderError` (a record that an error cut short), `TestTags` (the route of every tag) and `TestRoundTrip`.

The program `testdata/run/19.2-csv` reads every text of up to six characters of `a`, a comma, a quote, `\n` and `\r` with four sets of options. Its output, a hash of the records, the places of their fields, the offsets and the errors with their places, is what the same program prints in Go 1.27.3.

What changed in the tests that were ported: the errors in the table are values of `readEnd`, and `checkError` asks for the tag and the metadata where Go compares the error; `makePositions` gives lists of markers where Go's gives maps and lists of lists.
