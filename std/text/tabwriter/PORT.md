# `text/tabwriter`, ported

Source: Go 1.27.3, `reference/go/src/text/tabwriter` (`tabwriter.go`, `tabwriter_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has a `Writer` that aligns the columns of a text whose cells end in tabs. All of Go's package is here.

`go run ./cmd/portcheck text/tabwriter` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewWriter(output io.Writer, minwidth, tabwidth, padding int, padchar byte, flags uint) *Writer` | the same with `a mem.Allocator = context.allocator` at the end, and the result `Writer` | the `Writer` owns its buffers; a value, as in `bufio` |
| `func (b *Writer) Init(output io.Writer, minwidth, tabwidth, padding int, padchar byte, flags uint) *Writer` | the same with `a mem.Allocator = context.allocator` at the end | the memory of the buffers |
| `func (b *Writer) Write(buf []byte) (n int, err error)` | `func (b *Writer) Write(buf []byte) (n int) cant ShortWrite` | |
| `func (b *Writer) Flush() error` | `func (b *Writer) Flush() cant ShortWrite` | |
| | `func (b *Writer) Free()` | not in Go, where the collector frees |

- **The cells of all lines are one array.** Go has a list of lists, `[][]cell`, and code that keeps the memory of old lines and guesses the size of new ones. A cell is only ever added to the last line, so `cells` has the cells of all lines one behind the other and `lines` the place where each line starts. A text of any number of lines then needs four blocks, which grow and are used again.
- **A failure goes up as a failure.** `write0` panics in Go, and `Write` and `Flush` recover and return the error. There is no `recover` here (SPEC P14): the functions between have `cant` and pass it on. As in Go, `Flush` leaves the `Writer` empty when it fails, and `Write` does not.
- **A panic of the output ends the program with its own message.** Go adds "tabwriter: panic during Write" in front of it.
- `Init` on a `Writer` that has been used gives its buffers back first, since the new allocator may be another one; Go keeps them.
- **`Writer.format` does not call itself.** Go's calls itself for the columns to the right of each column, so two lines of 50000 cells ended the stack of 8 MB of a thread here (Go's grows to a gigabyte). The calls that wait are the list `calls` of the `Writer` (`TestManyColumns`).
- `dump`, which nothing calls, is not here.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.ErrShortWrite`, when the output took fewer bytes than it was given | the tag `ShortWrite` of `Writer.Write` and of `Writer.Flush` (inside the package it starts as `shortWrite` of `write0`) | |
| an error of the output | passed on as it is | |

A negative `minwidth`, `tabwidth` or `padding` is a panic, as in Go.

## Memory

- `NewWriter` and `Writer.Init` allocate one block of `a`, the list of lines. The text, the cells, the widths and what `format` goes back to are four more, when there are some. They grow with the text between two flushes, and `Writer.Free` gives them back.
- `Writer.Write` and `Writer.Flush` allocate nothing once the buffers are large enough. `TestMemory` counts.

## SIMD

Go has no assembly for this package. With vectors:

- **`Writer.split`**, the body of Go's `Write`, looks at every byte for one of `\t`, `\v`, `\n`, `\f` (a range, 9 to 12), `Escape`, `<` and `&`. When it has passed 16 bytes of a cell and 64 more are there, the rest of the run is found 16 at a time and copied with one `append`, as before (`simd.vare`). Inside an escape it is `bytes.IndexByte` of the character that ends it.
- **`Writer.updateWidth`** counts the characters with `utf8.RuneCount`, which has its own entry in `std/unicode/utf8/PORT.md`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `tabwriter_test.go` | 3, one of them with a table of 53 texts, 4 benchmarks | 1, with the whole table, each text written at once, byte by byte and in pieces | `TestPanicDuringFlush`, `TestPanicDuringWrite` (there is no `recover`); the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 3 examples | | all: the program below has their cases |

Four tests are of this port: `TestWriterFails` (an output that fails or takes half after each number of bytes), `TestShortWrite` (the two tags), `TestMemory` and `TestManyColumns`.

The program `testdata/run/19.12-tabwriter` has Go's examples and writes every text of up to five characters of seven (`a`, the four characters that end a cell, `<` and `Escape`) with twelve sets of settings. Its output, with a hash for each set, is what the same program prints in Go 1.27.3.

What changed in the tests that were ported: the texts go to a `strings.Builder` where Go's test has a buffer of its own, and the name of a test and the way it is written are two arguments where Go joins them.
