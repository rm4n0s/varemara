# `image/jpeg`, ported

Source: Go 1.27.3, `reference/go/src/image/jpeg` (`dct.go`, `huffman.go`, `reader.go`, `scan.go`, `writer.go`, and the tests `dct_test.go`, `reader_test.go`, `writer_test.go` and `fuzz_test.go`, with the files of `image/testdata` that they read), BSD 3-Clause, see `third_party/go/LICENSE`.

The JPEG decoder and encoder: baseline and progressive Huffman-coded images with one, three or four components (gray, YCbCr in the ratios 4:4:4, 4:4:0, 4:2:2, 4:2:0, 4:1:1 and 4:1:0 and the other ratios that Go 1.27 reads, RGB, CMYK and YCbCrK with an Adobe marker), restart intervals, and the encoder for `*image.Gray` and for every other image as YCbCr 4:2:0. All of Go's package is here, and the package registers itself with `image` (`image.Decode` and `image.DecodeConfig` read JPEG when it is imported). What `Encode` writes is what Go 1.27.3 writes for the same image and quality, byte for byte (`TestEncodesLikeGo`: the size and the CRC-32 of every file that a program in Go wrote), and a file that Go wrote is read to the pixels that Go reads (`TestDecodesLikeGo`: the 30 files of `testdata` give the type, the bounds and the hash of the pixels that Go gives).

`go run ./cmd/portcheck image/jpeg` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. Four files are added, each with the versions with vectors of the loops of the file whose name it has (see "SIMD"): `dct_simd.vare`, `scan_simd.vare`, `reader_simd.vare` and `writer_simd.vare`; and two test files, `simd_test.vare` and `bench_simd_test.vare`, and `varemara_test.vare` with the tests that are new.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Decode(r io.Reader) (image.Image, error)` | `func Decode(r io.Reader, a mem.Allocator = context.allocator) image.Image cant` | the image is memory of `a`, which the caller gives back with its `Free` method |
| `func DecodeConfig(r io.Reader) (image.Config, error)` | `func DecodeConfig(r io.Reader, a mem.Allocator = context.allocator) image.Config cant Format` | the models are those of `image/color`, so nothing is allocated; `a` is there for the signature that `image.RegisterFormat` asks for |
| `func Encode(w io.Writer, m image.Image, o *Options) error` | `func Encode(w io.Writer, m image.Image, o *Options, a mem.Allocator = context.allocator) cant TooLarge` | the buffer of the writer (4 KB) is memory of `a`, given back before it returns |
| `type FormatError string`, `type UnsupportedError string`, `errUnsupportedSubsamplingRatio` | the tags `Format` (message `invalid JPEG format`) and `Unsupported` (message `unsupported JPEG feature`), with the metadata `msg`, which is Go's text after them | no error values: a function fails with its own tag (`HasRoute(Decode->decoder.decode->decoder.processDQT.Format)`) |
| `io.ErrUnexpectedEOF` for the end of the input | the tag `UnexpectedEOF` of `decoder.fill` | see "Errors" |
| `type writer interface { Flush() error; io.Writer; io.ByteWriter }` | the same, with `Flush() cant` | the conventions |
| `type Reader interface { io.ByteReader; io.Reader }` | the same | |
| the encoder's sticky `e.err`, which each `emit` and `write` checks | none: each of `emit`, `emitHuff`, `emitHuffRLE`, `write`, `writeByte`, `flush`, `writeMarkerHeader`, `writeDQT`, `writeSOF0`, `writeDHT`, `writeBlock` and `writeSOS` is `cant`, and the first failure of `w` ends `Encode` and is passed on | the failure of a writer is a tag here, and `try` is the check |
| `decoder` with `bits`, `huff`, `img1`, `img3`, `progCoeffs` and `blackPix` | the same, with the field `a` (the allocator), `quantNat` (the quantization tables in natural order, for the loop with vectors), and methods `free` and `freeCoeffs` | what the decoder needs while it runs is given back before `Decode` returns |
| the planes of `img1` and `img3`, which `makeImg` allocates at the header with the size of the padded image | the same sizes, allocated at the first block that is decoded (`ensureImg`), and the progressive coefficients at the first block that is saved (`processSOS`) | a header that claims a huge image over input that ends makes no memory, see "Memory" |
| `img1.Rect`, `img3.Rect` of the padded size, which `decode` shortens at the end (`m.Rect = m.Rect.Intersect(...)`) | the planes are padded, `Rect` is the real size from the start | the image that is handed off is whole and owns its planes |
| `decodeHuffman`'s `goto slowPath` | the flag `slow` | no `goto` |
| `(e *encoder) toYCbCr(m image.Image, p image.Point, ...)` as a method | the same, with `RGBA64At` when the image has it (every image of `image` does; it gives what `At(x, y).RGBA()` gives) and `At` with the allocator and `color.Free` when it has not | the colors of `At` are blocks |
| `var sosHeaderY = []byte{...}`, `sosHeaderYCbCr` | arrays `[10]byte`, `[14]byte` | the slices of a literal would be memory of the program |
| `huffmanLUT []uint32` | `[256]uint32` | its length is fixed by the tables |
| `idct(b)`, `fdct(b)` | functions that call `idctSIMD`, `fdctSIMD` when `simd.Enabled()` and `idctGeneric`, `fdctGeneric` (Go's `idctRows`+`idctCols`, `fdctCols`+`fdctRows`) otherwise | the places for the versions with vectors |
| the loops of `reconstructBlock`, `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr`, `scale`, `applyBlack`, `convertToRGB`, and the divisions of `writeBlock` | functions with `...Generic` twins | see "SIMD" |
| `reconstructBlock`: more than 4 components cannot reach it | a `panic` there, with the same text as Go | `processSOF` fails for them first |

- **A decoded image owns its pixels** (QUESTIONS 408): `Decode` makes it with the `New` function of its type and `a` (`*image.Gray`, `*image.YCbCr`, `*image.RGBA` for an RGB file, `*image.CMYK`); `Free` gives back the pixels and the image. The decoder's own memory (the coefficients of a progressive file, the black plane of a CMYK one, and the planes of an image that is converted into another) is given back before `Decode` returns, also when it fails.
- **Go's limits** are kept: no component count but 1, 3 and 4, precision 8 only, no more than 10 blocks for an MCU ("total sampling factors too large"), the same list of subsampling ratios, and an image whose width and height need 16 bits (the marker has no more); `Encode` has Go's limit of 65535 on a side (`TooLarge`, metadata `width` and `height`).
- **The input that is cut** is `UnexpectedEOF` of `decoder.fill`. Where Go's `ensureNBits` turns `io.ErrUnexpectedEOF` into `FormatError("short Huffman data")` the route ends in `decoder.ensureNBits.Format` with `msg` `short Huffman data`.
- **The failure of `r`** is passed on as it is (the tag of `r`'s `Read`), except `EOF`, which is `UnexpectedEOF` of `fill`.
- **The reader** is read through the decoder's own buffer (`d.bytes`, 4 KB inside the `decoder` value, which is on the stack): nothing is allocated for it, and `Reader` (deprecated in Go, not used by the package) is kept as the type.

## Left out

Nothing that is a function of the package.

| What | Why |
|---|---|
| `FormatError`, `UnsupportedError` | the tags `Format` and `Unsupported` |
| `FormatError.Error`, `UnsupportedError.Error` | the tags and their messages |
| `FuzzDecode` | `testing` has no fuzzing (`docs/QUESTIONS.md` 407): `TestFuzzDecodeSeeds` runs its function over its seeds, which are the `testdata/*.jpeg` files |
| the `big.Float` half of `dct_test.go` (`bigAlpha`, `bigCosines`, `slowerFDCT`, `slowerIDCT` and the part of `TestDCT` that compares `slowFDCT` and `slowIDCT` with them) | `math/big` is not in the library yet. Go does not run it either: it is under the constant `testSlowVsBig`, which is false in Go's file and here. `slowFDCT`, `slowIDCT`, the cosine table and the rest of `TestDCT` (every block of the test: all zeros, every unit impulse, `testBlocks`, a random one; `fdct` against `slowFDCT` within 1, `idct` against `slowIDCT` within 1) are ported |
| the `eofReader` of `TestDecodeEOF` that returns the last bytes and `io.EOF` in the same call | a `Read` here returns bytes or fails: the test's `eofReader` gives the last bytes, and fails with `EOF` on the next call, which is the case that the test is for |
| a check in `processSOF` that `d.nComp` is 1, 3 or 4 once more, and `if h0%h1 ...` in a place where an earlier check makes it false (the case "chroma 2 over 4") | cannot be reached, so cannot be tested, and a tag with no test fails the ledger |

## Errors and their tags

A failure has the tag that Go's error names, in the function that finds it: the route ends in `function.Tag`. `msg` is Go's text.

| Go | Here | Metadata |
|---|---|---|
| `FormatError("...")`: `missing SOI marker`, `missing SOF marker`, `missing SOS marker`, `short segment length`, `unknown marker`, `multiple SOF markers`, `SOF has wrong length`, `repeated component identifier`, `bad Tq value`, `bad Pq value`, `DQT has wrong length`, `DRI has wrong length`, `luma/chroma subsampling ratio`, `missing 0xff00 sequence` (`readByteStuffedByte`, `decode`), `bad Tc value`, `bad Th value`, `DHT has wrong length`, `Huffman table has zero length`, `Huffman table has excessive length`, `uninitialized Huffman table`, `bad Huffman code`, `short Huffman data`, `SOS has wrong length`, `SOS length inconsistent with number of components`, `unknown component selector`, `repeated component selector`, `bad Td value`, `bad Ta value`, `total sampling factors too large`, `bad spectral selection bounds`, `progressive AC coefficients for more than one component`, `bad successive approximation values`, `unexpected Huffman code`, `too many coefficients`, `bad RST marker` | the tag `Format` of the function that finds it (`decoder.decode`, `processSOF`, `processDQT`, `processDRI`, `processDHT`, `processSOS`, `refine`, `decodeHuffman`, `ensureNBits`, `readByteStuffedByte`, `findRST`), message `invalid JPEG format` | `msg` |
| `UnsupportedError("number of components")`, `("precision")`, `("luma/chroma subsampling ratio")`, `("unknown marker")`, `("excessive DC component")`, `("unknown color model: 4-component JPEG doesn't have Adobe APP14 metadata")` and `errUnsupportedSubsamplingRatio` | the tag `Unsupported` of `processSOF`, `decode`, `processSOS`, `applyBlack`, `convertToRGB`, message `unsupported JPEG feature` | `msg` |
| `io.ErrUnexpectedEOF`, `io.EOF` where the input ends | `UnexpectedEOF` of `decoder.fill` | |
| `errors.New("jpeg: image is too large to encode")` | `TooLarge` of `Encode`, message `jpeg: image is too large to encode` | `width`, `height` |
| an error of `r`, of `w` | passed on as it is | those of the callee |

## Memory

- `Decode(r, a)` allocates the image (the image and its pixels: two blocks of `a`), and, while it runs, the coefficients of a progressive image (as much as the image, in 16 bits for each coefficient, at the first block that a scan saves), the black plane of a CMYK file, and for an RGB or CMYK file the planes of `d.img3` that the image of the result is made from; all given back before `Decode` returns, also on a failure. A header that claims a huge image over input that ends before the first block makes no memory (`TestHugeHeaderShortData`, `TestLargeImageWithShortData`); a header that says 65535 by 65535 over input with blocks is as large as the image, as in Go: call `DecodeConfig` first for input that is not trusted.
- `DecodeConfig(r, a)` does not allocate.
- `Encode(w, m, a)` allocates the buffer of `bufio.Writer` (4 KB, when `w` has no `Flush` and `WriteByte`), given back before it returns. The colors that `At` gives for an image that is not one of the package `image` are blocks of `a`, freed at once. The blocks of coefficients are on the stack.
- `idct`, `fdct`, `div`, `quantize`, `dequantize`, `storeBlock`, `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr`, `scale`, `rgbRow`, `cmykRow`, `blackRow`, `huffman.init`, `decodeHuffman`, `decodeBit` and `decodeBits` do not allocate.

## SIMD

Go has no assembly for this package. The versions with vectors are in `dct_simd.vare`, `scan_simd.vare`, `writer_simd.vare` and `reader_simd.vare`, each next to Go's loop, which stays as `...Generic` in the file that Go has it in or in the file of the version; `simd_test.vare` compares every version with its loop (bit for bit) and `bench_simd_test.vare` has the pairs of benchmarks (a case `block` for what works on a block, and 8, 64, 1024 and 65536 pixels for a row). The numbers are in `docs/SIMD.md`.

- `idct` (`idctSIMD`, `idctGeneric`): the two passes of the 8x8 inverse DCT with vectors of four numbers: the butterflies of Loeffler as products and sums of `I32x4` with the same constants and the same rounding as Go's, each pass over the four columns (rows) of a half of the block, with the transpose in registers between them.
- `fdct` (`fdctSIMD`, `fdctGeneric`): the same for the forward DCT.
- `dequantize` (`dequantizeSIMD`, `dequantizeGeneric`): the multiplication of the 64 coefficients by the quantization table, in natural order (`quantNat`, which `processDQT` fills beside the zig-zag table): 16 products of 4.
- `storeBlock` (`storeBlockSIMD`, `storeBlockGeneric`): the level shift and the cut to 0 and 255 of `reconstructBlock`, eight samples of a row to a store of 8 bytes.
- `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr` (the encoder): for a block that lies in the image whole (the blocks at the right and the bottom edge, where the last row and column are repeated, take Go's loops), a row of eight pixels to two vectors of four: `rgbaToYCbCr` makes R, G and B of four pixels with shifts and masks and the sums and products of `color.RGBToYCbCr`, and the cut of Cb and Cr that its branches make as `Max` and `Min`; `yCbCrToYCbCr` loads the bytes of the planes (the ratios 4:4:4 and 4:4:0 and, from an even column of a non-negative rectangle, 4:2:2 and 4:2:0, where each chroma byte is doubled with `Permute`; 4:1:1 and 4:1:0 take Go's loop). The versions of `toYCbCr` for another image type: **none**, each pixel is a call through an interface.
- `scale` (`scaleSIMD`, `scaleGeneric`): the sum of 2x2 samples of the four blocks as vertical sums and a `Permute` of pairs.
- `quantize` (`quantizeSIMD`, `quantizeGeneric`): `div` of the 64 coefficients by 8 times the table, made before the Huffman loop and no more as it goes, with 32-bit floats: the quotient of two numbers below 2^24 is cut exactly (the proof is in the comment of the function and the test is every divisor of 8 to 2040 at every place where the rounding changes).
- `rgbRow` (`convertToRGB`, a ratio of 1), `cmykRow` (`applyBlack`, four planes of the same size), `blackRow` (`applyBlack` for YCbCrK): 16 pixels at a time, the bytes of four vectors widened to 32 bits and put together with shifts (`pack16`), with 0xff for the alpha or the bytes inverted; from 16 pixels. A ratio of 2 or more in `convertToRGB`, and planes that are subsampled in `applyBlack`, take Go's loops.
- The Huffman decoder (`decodeHuffman`, `decodeBit`, `decodeBits`, `receiveExtend`, `ensureNBits`), the bit reader (`fill`, `readByteStuffedByte`, `readByte`), `processSOS` and `refine`, `refineNonZeroes`, `reconstructProgressiveImage`, `findRST`, and the encoder's `emit`, `emitHuff`, `emitHuffRLE` and the loop of `writeBlock` that writes the coefficients: **none**, each step depends on the bits that the one before it has taken (a variable-length code and a run length), so they are a serial loop and not a loop over independent numbers.
- `makeImg`, `ensureImg`, `processDQT`, `processDHT`, `processSOF`, `readFull`, `ignore`: loops over a few bytes of a header, or `copy`.
- `huffmanLUT.init`, `unscaledQuant` scaling in `Encode`, `writeDQT`, `writeDHT`: loops of 64, 256 or fewer bytes, once for each image.
- `div`, `bitCount`: one number.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `dct_test.go` | 1, and 2 benchmarks | 1 (`TestDCT` without the `big.Float` check), 2 | the `big.Float` check, see above |
| `reader_test.go` | 10, and 2 benchmarks | 10, 2 | |
| `writer_test.go` | 5, and 2 benchmarks | 5, 2 | |
| `fuzz_test.go` | `FuzzDecode` | 1 (`TestFuzzDecodeSeeds`, over the seeds) | the fuzzing itself |

What changed in the tests that were ported: `Decode(f)` has the allocator and the images are freed (`freeImage`); the colors that a test reads are read with `color.Free` or are compared by their fields; the `testing.Short` of `FuzzDecode` is not there; `TestDecodeEOF` uses an `eofReader` of the kind that Go's test has (`dataEOF`, then `EOF`); the errors of the decoder are asked by their routes and their `msg` (`TestIssue56724` asks for `Decode->decoder.decode->decoder.processDQT->decoder.readByte->decoder.fill.UnexpectedEOF`); the files are read from `../testdata` of `image`; a test of Go that builds a table of structs with a slice of bytes uses arrays.

Added: `varemara_test.vare` (13 tests): the pixels of the 30 files of `testdata` against Go's hash of them (`TestDecodesLikeGo`) and the size and CRC of what `Encode` writes against Go's for 5 files written by Go and synthetic images of every type, with the generic and the `At` paths (`TestEncodesLikeGo`); a table of small files made by a builder (`jb`) that has the route of each tag of the decoder (`TestMiniJPEGDecodes`, `TestDecodeFailures`, `TestRGBAndCMYK`, `TestDecodeConfigFailures`, `TestHugeHeaderShortData`), the one of `TooLarge` (`TestEncodeTooLarge`), the failure of the reader and of the writer at each position (`TestDecodePassesOnTheFailureOfTheReader`, `TestEncodePassesOnTheFailureOfTheWriter`), that a decoded image owns what it holds and that nothing stays allocated when `Decode` succeeds or fails (`TestDecodeOwnsItsPixels`, `TestBrokenInputLeavesNothing`: every file of `testdata` cut at many lengths and changed byte by byte, under the tracking allocator), and that `image.Decode` and `image.DecodeConfig` read JPEG (`TestRegisteredWithImage`). `simd_test.vare` (9 tests): every version against its loop: the DCTs on 20000 blocks each, with the extremes (`TestIDCTAgainstGeneric`, `TestFDCTAgainstGeneric`), `transpose4` (`TestTranspose4`), the dequantization and the store of a block at three strides (`TestDequantizeAndStoreAgainstGeneric`), the three conversions of the encoder over every block of images with every subsampling ratio and rectangles that do not start at 0 (`TestEncoderLoopsAgainstGeneric`), every value of every channel of `rgbaToYCbCr` (`TestRGBAToYCbCrAllColors`), `scale` and `quantize` over every divisor (`TestScaleAndQuantizeAgainstGeneric`), the rows at 13 lengths (`TestRowsAgainstGeneric`), and the rows with the lengths, offsets and contents of `testing/simdtest` (`TestRowsPair`). `bench_simd_test.vare` has the pairs of benchmarks. 39 tests in all: 17 of Go's (with the fuzz seeds) and 22 added. The files of `testdata/go-*.jpeg` were made by a program in Go 1.27.3 (`testdata/gen.go.txt`, which calls only Go's `image/jpeg` and `image/png`) and the numbers of `goDecodes` and `goEncodesPNG` are what that program printed. No test starts a thread.
