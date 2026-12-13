# `compress/flate`, ported

Source: Go 1.27.3, `reference/go/src/compress/flate` (every file without `_test`: `deflate.go`, `deflatefast.go`, `dict_decoder.go`, `huffman_bit_writer.go`, `huffman_code.go`, `inflate.go`, `level1.go` to `level6.go`, `load_store.go`, `regmask_amd64.go`, `regmask_other.go`, `token.go`; the tests that are listed below and their files in `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the DEFLATE format of RFC 1951, the format inside gzip, zlib and zip. All of Go's package is here. What a `Writer` writes is what Go 1.27.3 writes for the same input, level and calls, byte for byte.

`go run ./cmd/portcheck compress/flate` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewWriter(w io.Writer, level int) (*Writer, error)` | `func NewWriter(w io.Writer, level int, a mem.Allocator = context.allocator) Writer cant BadLevel` | new memory; see below |
| `func NewWriterDict(w io.Writer, level int, dict []byte) (*Writer, error)` | `func NewWriterDict(w io.Writer, level int, dict []byte, a mem.Allocator = context.allocator) Writer cant` | the same; `BadLevel` is the tag of `NewWriter`, which it calls |
| `func NewReader(r io.Reader) io.ReadCloser` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) Decompressor` | the same |
| `func NewReaderDict(r io.Reader, dict []byte) io.ReadCloser` | `func NewReaderDict(r io.Reader, dict []byte, a mem.Allocator = context.allocator) Decompressor` | the same |
| `Reset(r io.Reader, dict []byte) error` of `Resetter` | `Reset(r io.Reader, dict []byte) cant` | the one of a `Decompressor` never fails and has no `cant`; the one of `compress/zlib` may |

- **`Close` gives the memory back**, of a `Writer` and of a reader, also when it fails. `Reset` after `Close` takes new memory from the allocator of the constructor, so Go's order of calls works: `Write`, `Close`, `Reset`, `Write`, `Close`. There is no `Free`.
- **A `Writer` and a reader are values**, a pointer to their state and the allocator. Their address is the `io.WriteCloser` or the `io.ReadCloser`. The variable stays after `Close`, so a second `Close` does nothing, as in Go, and a `Write`, a `Flush` or a `Read` after it fails with the tag `Closed`. (In Go a reader can still be read after `Close`.)
- **The type of the reader is exported**, as `Decompressor`: a program can then name the tags of its `Read`, `flate.Decompressor.Read.CorruptInput`, and have a field of the type. `Reader` is the name of Go's interface.
- **A `Read` returns bytes or fails**, the rule of `io`. Go returns the last bytes together with `io.EOF` when it can. A failure is kept, and every later `Read` fails in the same way.
- **The error of the writer underneath has one holder**, the `huffmanBitWriter`. Go has it there and again in the `compressor`. `Write` and `Flush` fail with copies of it; `Close` gives out the error itself, and the writer is closed. In Go, `Write` and `Flush` go on failing with the first error after a `Close` that failed; here they fail with `Closed`.
- **`NewWriterDict` keeps the dictionary of the caller** for `Reset`, where Go's keeps a copy: a copy would be memory that has to outlive `Close`. Who calls `Reset` leaves the dictionary unchanged until then. `NewReaderDict` keeps nothing of it.
- **The overflow links of a `huffmanDecoder` are one block**, which the next table uses again. In Go every link table is a slice of its own, made anew for every block of the input.
- The tables of the fixed code are variables of the package, filled at their first use with a `sync.Once`; Go takes three of the four from the heap.
- There is no `goto` in Varemara: the `goto emitRemainder` of the levels 1 to 6 is a `break` out of the loop, the `goto next` of `findMatch` a condition, and the two labels of `huffmanBlock` the two halves of one loop.
- There are no embedded fields: the `fastGen` of an encoder is its field `gen`, the `compressionLevel` of a `compressor` its field `lv`. `getFastGen`, which Go's tests ask for, is a method of the interface `fastEnc`.
- `reg8SizeMask64`, the constant of the two `regmask` files, is written where it is used, as 63. A shift by 64 or more is defined in Varemara.
- `min`, `max` and `clear` are functions of the package.

## Left out

| What | Why |
|---|---|
| `ReadError`, `ReadError.Error`, `WriteError`, `WriteError.Error` | deprecated in Go, which no longer returns them |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `CorruptInputError` (and `CorruptInputError.Error`) | the tag `CorruptInput` of `Decompressor.Read` and of `Decompressor.Close`; the message is "flate: corrupt input" | `offset`, the number of Go's error: the bytes of the input that were read |
| `InternalError` (and `InternalError.Error`), "writeBytes with unfinished bits" | the tag `Internal` of `huffmanBitWriter.putBytes`, which no call of a `Writer` reaches | `nbits` |
| `InternalError`, "unexpected length code" | a panic: no input reaches it, since the code has 19 symbols and the cases have all of them | |
| "flate: invalid compression level %d: want value in range [-2, 9]" | the tag `BadLevel` of `NewWriter` | `level` |
| "flate: closed writer" | the tag `Closed` of `Writer.Write` and of `Writer.Flush` | |
| | the tag `Closed` of `Decompressor.Read`, for a reader that is closed | |
| `io.ErrUnexpectedEOF` of a reader | the tag `UnexpectedEOF` of `Decompressor.Read` and of `Decompressor.Close` | |
| `io.EOF` of a reader | the tag `EOF` of `Decompressor.Read`, which is `io.Reader.Read.EOF` | |
| an error of the reader or of the writer underneath | passed on as it is | |

`Decompressor.Close` fails with what stopped the reader, as Go's does, except for `EOF`.

## Memory

- `NewWriter(w, level, a)` and `NewWriterDict` allocate the state of the writer in blocks of `a`: 300 KB at the levels -2 and 0, 0.8 MB at 1, 1.2 MB at 2 and 3, 0.9 to 1.1 MB at 4 to 9. The history of the levels 1 to 6 (320 KB of it) is taken with the first block. `Writer.Close` gives everything back.
- `NewReader(r, a)` and `NewReaderDict` allocate 40 KB: the state with its tables, and the window of 32 KB. A reader without `ReadByte` gets a buffer of 4 KB in front. Codes longer than 9 bits need up to 41 KB more, when the first of them comes. `Decompressor.Close` gives everything back.
- `Write`, `Flush` and `Read` allocate nothing else, except the error that they fail with: `EOF` is one.
- `Reset` without a `Close` before it uses the memory again. After a `Close` it allocates as the constructor does.

## SIMD

Go has no assembly for this package. The vectors are in `simd.vare`; the methods are written there, none is taken from a paper or from other code. Each ported loop that has a version keeps its body under the name with the suffix `Generic`, and `-no-simd` takes it. What a `Writer` writes does not change. The numbers are in `docs/SIMD.md`.

With a version:

- **`matchLen`**, the length of the common start of two slices: the first 8 bytes as Go compares them, then 16 bytes at a time, and 32 with AVX2 for 128 bytes and more. A mask of the bytes that are the same, and the count of its trailing ones.
- **`bulkHash4`**: a byte shuffle makes the 4-byte windows of 4 places out of one load, then one multiplication and shift for 4 places, 8 with AVX2. It needs SSSE3 and SSE4.1; without them the ported loop. Below 128 bytes the callers take `bulkHash4Generic`.
- **`bitLength`** and **`canEncodeLen`**: 8 symbols at a time, for 128 symbols and more, which the tables of the literals are.
- **`canReuse`**: 8 counts at a time against the codes; the three lists are looked through to their ends.
- **`tokens.EstimatedBits`**: the logarithm and the product of 4 literals at a time; the terms are added one after the other, as the ported loop adds them, so the sum of the floats is the same to the last bit.
- **The loops that move the tables down**, at the start of `encode` in the levels 1 to 6 (`shiftPrevTable`, `shiftPairTable`): 16 entries at a time, 32 with AVX2, for 1024 entries and more. A compare and a choice. They run once in 2 GB of input.

Without one:

- **`shiftTable`**, the move of the table of one offset, and **`shiftChain`**, that of the chains in `fillDeflate`: clang makes vectors of the ported loops itself (`docs/SIMD.md`).
- **`histogram`** and **`histogramSplit`**: counting has no plain vector form. Four tables that vectors add up were tried and were not faster.
- **`bitLengthRaw`**: a look-up in a table of 256 lengths for every byte, where `simd` has a table of 16. A version with 16 look-ups was 4 to 20 times slower.
- **`extraBitSize`**: tried, and slower through gcc.
- **The look at the histogram for a stored block** in `writeBlockHuff` (the squares of the differences from the average, over 256 counts): tried, and not 1.5 times as fast.
- **`dictDecoder.writeCopy`** and **`tryWriteCopy`**: they copy with the built-in `copy`, which has its vectors in `runtime`. Copies of 16 bytes with `simd`, for a distance of 16 and more, were slower.
- **`clear`** goes to `mem.Zero`.
- `writeTokens`, `writeBlockHuff` and `huffSym` put bits together and take them apart one code after the other: there is no loop over independent elements in them.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `deflate_test.go` | 20 | 19 | `TestMaxStackSize`: it limits the stack of a goroutine |
| `dict_decoder_test.go` | 1 | 1 | |
| `flate_test.go` | 8 | 8 | |
| `huffman_bit_writer_test.go` | 4 | 4 | the flag `-update`, which writes the reference files |
| `inflate_test.go` | 4 | 4 | |
| `reader_test.go` | 1, and 1 benchmark | 1 | the benchmark (`varemara test` has none yet) |
| `writer_test.go` | 4, and 2 benchmarks | 4 | the benchmarks |
| `fuzz_test.go` | 1 fuzz test | | `varemara test` has no fuzzing; `TestWriterReset` and `TestSameAsGo` ask the same of fixed inputs |
| `example_test.go` | 3 examples | | `varemara test` has no example tests |

The files of Go's `testdata` (69, 240 KB) are copied as they are, and so are the three texts that Go's packages `flate` and `lzw` share, in `std/compress/testdata`.

What changed in the tests that were ported:

- `Isaac.Newton-Opticks.txt`, 567 KB, is not copied: `TestDeflateInflateString` runs on `e.txt` alone, and `TestWriterPersistentWriteError` takes the start of `e.txt`.
- Smaller inputs, since the tests run without an optimizer too: `TestVeryLongSparseChunk` (4 million bytes for 2300 million), `TestRegression2508` (4 MB for 128), `TestDeterministic` (98 KB for 2 MB), `TestWriteError`, `TestWriter_Reset` and `TestDeflateFast_Reset` (4096 or 8192 lines for 65536 and 262144, and two or three of the nine offsets and counts of writes).
- `TestReaderEarlyEOF` asks for the bytes and for an `EOF` after them: a `Read` gives no bytes with its `EOF`.
- `testSync` is one thread. Go's `syncBuffer` blocks a `Read` that finds nothing; here such a `Read` fails, which makes the test stricter.
- `TestWriterReset` compares the fields that matter where Go has `reflect.DeepEqual`.
- The three tests of errors that persist call `Close` last, since it closes the writer also when it fails.
- `fastGen.free` stands where Go's test sets `hist` to nil.

Eight tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of what Go 1.27.3 writes, for three inputs at all 12 levels, in one `Write`, with flushes between, and with a dictionary; and every byte for a sentence), `TestBadLevel`, `TestInternal`, `TestWriterPassesOn`, `TestReaderPassesOn`, `TestShiftKeepsMatches` and `TestShiftOfHashChains` (the encoders move their positions down in the middle of a stream) and `TestMemory`. Eight more are in `simd_test.vare`: seven compare the versions with vectors with the ported loops, and `TestSameAsGoForTestData` asks of the other files of Go's test data (the nine `.in` files and `pi.txt`) what `TestSameAsGo` asks, at all 12 levels. 57 tests in all.

Beyond the tests of the package, the two packages were compared once over 53 files of up to 567 KB (texts, random bytes, zeros, data made of matches, short inputs) at all 12 levels in four ways of calling: 2544 outputs, all the same; and over 12000 streams, of which four fifths were cut or damaged: the same bytes, the same failures and the same offsets.
