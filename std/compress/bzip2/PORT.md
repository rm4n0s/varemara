# `compress/bzip2`, ported

Source: Go 1.27.3, `reference/go/src/compress/bzip2` (`bit_reader.go`, `bzip2.go`, `huffman.go`, `move_to_front.go`, and the test `bzip2_test.go` with seven files of its `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package decompresses bzip2 files, also several of them one after the other. It does not compress; neither does Go's.

`go run ./cmd/portcheck compress/bzip2` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) io.Reader` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) *Reader` | new memory, which somebody must free |
| `type reader struct` | `type Reader struct` | a program names it, for a field that holds one and for the tags of `Read` |
| | `func (bz2 *Reader) Free()` | gives the memory back |
| | `func (bz2 *Reader) Close()` | the same, with the name of an `io.ReadCloser` |

- **`Free` and `Close`.** Go's reader has no `Close`, and here both only free. `NewReader` returns the address of one block, and `Free` gives the block back, as in `encoding/hex`. `Close` does the same and cannot fail, so that the five readers of `compress` (`bzip2`, `flate`, `gzip`, `lzw` and `zlib`) are each an `io.ReadCloser`. A program calls exactly one of the two, once.
- **A `Read` returns bytes or fails**, the rule of `io`. A failure is kept, and every later `Read` fails in the same way, as in Go.
- **An input that ends inside a block** gives nothing of that block, only `UnexpectedEOF`. Go's `Read` returns the first buffer of the block together with `io.ErrUnexpectedEOF`: data whose checksum was never compared.
- After a failure the input is not asked again; Go's `bitReader` may ask it some more times.
- An error of the data is a text inside the package (`""` for none), and what stopped the reader is a small number (`readEnd`) beside the error that came from the input.
- `bitReader.init` and `huffmanTree.init` are Go's `newBitReader` and `newHuffmanTree`: both stay where they are, in the block of the `Reader`. `newMTFDecoderWithRange` gets the memory of its list.
- The tables of a block (the tree of each 50 symbols, the six Huffman trees, the lists that build them) have a fixed size, in the `Reader` or on the stack. Go makes them for every block.
- A second file with a larger block size than the first gets a larger block of memory; the old one is freed first.
- `crctab` is constant data. Go fills it in an `init` function.

## Left out

Nothing but the type of the error, `StructuralError` with its method `StructuralError.Error`, which is a tag (next section).

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `StructuralError` | the tag `Structural` of `Reader.Read` | `what`: Go's text, without "bzip2 data invalid: " |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `Reader.Read` | |
| `io.EOF` | the tag `EOF` of `Reader.Read`, which is `io.Reader.Read.EOF` | |
| an error of the input | passed on as it is | |

An input without any byte fails with `UnexpectedEOF`, as in Go.

## Memory

- `NewReader(r, a)` allocates the `Reader`, 48 KB, and a buffer of 4 KB when `r` has no `ReadByte`.
- The first `Read` allocates four bytes for each byte of the block size that the file says: 400 KB to 3.6 MB. No later block takes more, unless a following file has larger blocks.
- `Reader.Free`, or `Reader.Close`, gives everything back. `Read` allocates nothing else, except the error that it fails with: `EOF` is one.

## SIMD

The version with vectors (step 25.10, SPEC §17.4) is in `simd.vare`; the ported code keeps its body as `updateCRCGeneric`. `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`. Go has no assembly for this package.

| Function | With vectors | How |
|---|---|---|
| `updateCRC` | from 64 bytes on, behind `cpu.Has(cpu.PCLMUL)` (with `SSSE3`) or `PMULL` | 64 bytes folded at a time with the multiplication without carries, then 16, and the last 16 through the table; after V. Gopal et al. (`NOTICE`), written anew |

Without a version:
- **The run in `readBlock`** writes the same number `repeat` times. A fill with vectors was tried and was not 1.5 times as fast at 64 bytes (`docs/SIMD.md`).
- **`moveToFrontDecoder.Decode`** moves at most 255 bytes by one place with `copy`.
- **`inverseBWT`** and **`readFromBlock`** follow an index through the whole block, and every step needs the one before.
- `huffmanTree.Decode` takes one bit after the other.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `bzip2_test.go` | 4, and 3 benchmarks | 4 | the benchmarks (`varemara test` has none yet) |

Seven of the nine files of Go's `testdata` are copied as they are (57 KB): `e.txt.bz2`, `fail-issue5747.bz2.base64`, `pass-random1.bin`, `pass-random1.bz2`, `pass-random2.bin`, `pass-random2.bz2` and `pass-sawtooth.bz2`. `Isaac.Newton-Opticks.txt.bz2` and `random.data.bz2` are only for the benchmarks.

What changed in the tests that were ported:

- `TestReader` also asks for the tag of a failure: the stream of issue 8363 ends too early, the other three that fail are `Structural`.
- The field `fail` of the tables is `failed`: `fail` is a keyword.

Seven tests are of this port, in `varemara_test.vare`: `TestCRCTable` (the table against Go's way to make it), `TestFile` (100 KB through buffers of four sizes), `TestWhat` (eight texts of `Structural`, and what is read before), `TestCut` (an input that ends, and one that fails, behind every byte of two files), `TestCutByteReader` (a cut file under a `ByteReader` that passes on the `EOF` of another reader), `TestClose` (the `Reader` as an `io.ReadCloser`) and `TestMemory`. 13 tests in all, of which 2 are of the versions with vectors (`simd_test.vare`).

Beyond the tests of the package, the reader was compared once with Go's over 6007 files, valid, cut, damaged and with several blocks, under the sanitizers: the same bytes and the same failures, but for the unverified block named above.
