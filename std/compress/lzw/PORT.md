# `compress/lzw`, ported

Source: Go 1.27.3, `reference/go/src/compress/lzw` (`reader.go`, `writer.go`, and the tests `reader_test.go` and `writer_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the LZW format of GIF and PDF files. All of Go's package is here. What a `Writer` writes is what Go 1.27.3 writes for the same calls, byte for byte.

`go run ./cmd/portcheck compress/lzw` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader, order Order, litWidth int) io.ReadCloser` | `func NewReader(r io.Reader, order Order, litWidth int, a mem.Allocator = context.allocator) Reader` | new memory; the program has the type with its `Reset`, which it gets in Go by a type assertion |
| `func NewWriter(w io.Writer, order Order, litWidth int) io.WriteCloser` | `func NewWriter(w io.Writer, order Order, litWidth int, a mem.Allocator = context.allocator) Writer` | the same |

- **`Reader` and `Writer` are values, and `Close` gives their memory back**, also when it fails, as in `compress/flate`. `Reset` after `Close` takes the memory again from the allocator of the constructor. A second `Close` does nothing. There is no `Free`. The state is in a block of its own, `decoder` and `encoder`, with the fields of Go's `Reader` and `Writer`.
- **The zero value is closed**, and `Reset` opens it, as in Go. It takes its memory from `context.allocator` then.
- **An order or a `litWidth` that there is not** is the failure of `Read`, `Write` and `Writer.Close`, as in Go, not of the constructor.
- **A `Read` returns bytes or fails**, the rule of `io`: what was decoded before a failure comes first. Go's `Reader` does the same.
- **A `Write` returns `len(p)` or fails.** Go returns 0 with its error.
- **An error of the writer underneath is kept** from the first byte on: every later `Write` and the `Close` fail with it. In Go the error of the first clear code is not kept, and the next `Write` tries again.
- `Reader.Close` after the end and before it are the same; it never fails.
- The methods `writeLSB`, `writeMSB`, `readLSB` and `readMSB` return whether they could, and the status is a small number (`readEnd`, `writeEnd`) beside the error that came from underneath. `incHi` returns a `hiStatus`, where Go has the internal error `errOutOfCodes`. `encode` and `close` are the parts of Go's `Write` and `Close` that write.
- A reader and a writer with a buffer of their own use it again after `Reset`; Go makes a new one.

## Left out

Nothing that is exported.

## Errors and their tags

Go's errors have no exported names here.

| Go | Here | Metadata |
|---|---|---|
| "lzw: invalid code" | the tag `InvalidCode` of `Reader.Read` | |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `Reader.Read` | |
| `io.EOF` | the tag `EOF` of `Reader.Read`, which is `io.Reader.Read.EOF` | |
| "lzw: unknown order" | the tag `BadOrder` of `Reader.Read` and of `Writer.Write` | `order` |
| "lzw: litWidth %d out of range" | the tag `BadLitWidth` of `Reader.Read` and of `Writer.Write` | `litWidth` |
| "lzw: input byte too large for the litWidth" | the tag `ByteTooLarge` of `Writer.Write` | `byte`, `litWidth` |
| "lzw: reader/writer is closed" | the tag `Closed` of `Reader.Read` and of `Writer.Write` | |
| an error of the reader or the writer underneath | passed on as it is | |

`Writer.Close` fails through `Writer.Write`, and then has its tags.

## Memory

- `NewReader(r, order, litWidth, a)` allocates 20 KB, and a buffer of 4 KB when `r` has no `ReadByte`. `Reader.Close` gives them back.
- `NewWriter(w, order, litWidth, a)` allocates 64 KB, the hash table, and a buffer of 4 KB when `w` has not both `WriteByte` and `Flush`. `Writer.Close` gives them back.
- `Read` and `Write` allocate nothing else, except the error that they fail with: `EOF` is one.

## SIMD

Go has no assembly for this package. `simd_test.vare` compares the version with Go's loop and has the benchmarks; the numbers are in `docs/SIMD.md`.
- **The check of the bytes in `encode`**, "is a byte above `maxLit`", for every `Write` with a `litWidth` below 8, is `indexAbove` in `simd.vare` (step 25.10): from 32 bytes on 16 or 64 are compared at once. `indexAboveGeneric` is Go's loop.
- **The clearing of the table** in `incHi` and in `Reset` has no version: gcc and clang make `memset` of the loop, and natively it was not tried apart from `sync.clearBytes` (`docs/SIMD.md`).
- The rest is one code after the other: each code depends on the table that the codes before it made. The expansion in `decode` follows a chain from the last byte to the first. The copy behind it is `copy`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 4, and 1 benchmark | 4 | the benchmark (`varemara test` has none yet) |
| `writer_test.go` | 5, and 1 benchmark | 5 | the benchmark |

The package has no `testdata` of its own. The tests read the texts in `std/compress/testdata`, which came with `compress/flate`.

What changed in the tests that were ported:

- `TestWriter` has a thread where Go has a goroutine, and `Join` gives its error. The end-to-end suite runs the tests of this package with the thread sanitizer too.
- `TestWriterReset` compares with a copy of the first stream. Go's keeps a view of the buffer, which the second stream is then written over, so it compares the second stream with itself. It also asks for a `Reset` without a `Close` before it.
- `TestSmallLitWidth` also asks for the metadata and for the failure of `Close`.

Six tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of what Go 1.27.3 writes for two texts in both orders at all seven widths, and the way back), `TestWrongArguments`, `TestReaderEnds`, `TestWriterPassesOn` (a writer that fails at each byte of a stream), `TestCutByteReader` (a cut stream under a `ByteReader` that passes on the `EOF` of another reader) and `TestMemory`. 16 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`).

Beyond the tests of the package, it was compared once with Go's over 53 files, under the sanitizers: 742 outputs (both orders, all seven widths), all the same; and 8904 streams, many of them cut or damaged: the same bytes and the same failures.
