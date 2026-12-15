# `image/png`, ported

Source: Go 1.27.3, `reference/go/src/image/png` (`reader.go`, `writer.go`, `paeth.go`, and the tests `reader_test.go`, `writer_test.go`, `paeth_test.go`, `example_test.go` and `fuzz_test.go`, with `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`. The files of the PNG suite in `testdata/pngsuite` are those of Willem van Schaik's PngSuite as libpng 1.6.26 has them (`testdata/pngsuite/README.original` has the permission to copy them), named in `NOTICE`.

The PNG decoder and encoder: all the color types and depths of the specification (1, 2, 4, 8 and 16 bits; gray, true color, palette, with alpha), interlacing (Adam7) on reading, `tRNS` as a transparent color or as the alpha of a palette. All of Go's package is here, and the package registers itself with `image` (`image.Decode` and `image.DecodeConfig` read PNG when the package is imported). What an `Encoder` writes is what Go 1.27.3 writes for the same image and the same level, byte for byte (`TestSameAsGo`: 14 kinds of image at the 4 levels), and a file that Go wrote is read to the pixels that Go reads (`TestReadsWhatGoWrote`).

`go run ./cmd/portcheck image/png` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. Four files are added: `filters.vare` and `rows.vare` hold the loops of `readImagePass` and `writeImage` that have versions with vectors (see "SIMD"), and `simd_test.vare` and `bench_simd_test.vare` their tests.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Decode(r io.Reader) (image.Image, error)` | `func Decode(r io.Reader, a mem.Allocator = context.allocator) image.Image cant UnexpectedEOF` | the image is memory of `a`, which the caller gives back with its `Free` method (`*image.Paletted` gives back its palette too) |
| `func DecodeConfig(r io.Reader) (image.Config, error)` | `func DecodeConfig(r io.Reader, a mem.Allocator = context.allocator) image.Config cant UnexpectedEOF` | a color model with a palette is a pointer to a `color.Palette` of `a` with its colors, which `image.FreeConfig` gives back; the other models are those of `image/color` and are not freed |
| `func Encode(w io.Writer, m image.Image) error` | `func Encode(w io.Writer, m image.Image, a mem.Allocator = context.allocator) cant` | the working memory (five rows, the buffer of the writer, the compressor) is memory of `a`, given back before it returns |
| `func (enc *Encoder) Encode(w io.Writer, m image.Image) error` | `func (enc *Encoder) Encode(w io.Writer, m image.Image, a mem.Allocator = context.allocator) cant Format` | the same |
| `type EncoderBuffer encoder`, `EncoderBufferPool` | the same | the rows and the buffer of the writer are blocks of the allocator of the first `Encode` that used the buffer, and `EncoderBuffer.Free()` gives them back (and the buffer when `Encode` made it, since `Get` may return nil). The memory of the compressor of `compress/zlib` is taken again for each image and given back at its end (`Writer.Close` gives it back, `Reset` after it takes it again), so a pool saves the rows and the buffer and not that |
| `type FormatError string`, `type UnsupportedError string` | the tags `Format` and `Unsupported`, with the message `png: invalid format` and `png: unsupported feature` and the metadata `msg`, which is Go's text after them | no error values: a function fails with its own tag (`HasRoute(Decode->decoder.parseChunk->decoder.parseIHDR.Unsupported)`) |
| `errors.New`-less `io.ErrUnexpectedEOF` for the end of the file | the tag `UnexpectedEOF` of `Decode` and `DecodeConfig` | see "Errors" |
| `decoder.parsePLTE`: `color.Palette` of 256 `color.RGBA` values | 256 blocks of `*color.RGBA`, `*color.NRGBA` for those that `tRNS` gives an alpha | a color is a block (`docs/QUESTIONS.md` 409); the palette of 256 is the capacity of the slice, so that `image.Paletted.OwnPalette` and `image.FreeConfig` give all of it back |
| `readImagePass`: `d.palette` shared by the images of the passes | the same, with the image that `Decode` returns owning it (`Paletted.OwnPalette`) | the images of the passes do not own it and are freed after they are merged |
| `filter`, `readImagePass`'s loops for `ftSub`, `ftUp`, `ftAverage`, and for `cbGA8`, `cbTC8`, `cbG16`, `cbGA16`, `cbTC16`, `cbTCA16` | functions in `filters.vare` and `rows.vare` with `...Generic` twins | the places for the versions with vectors |
| the check `int(d.idatLength) < 0` in `decoder.Read`, and `rowSize != int64(int(rowSize))` in `readImagePass` | not written | the first is true only for a chunk of 2 GB or more where `int` has 32 bits; the length is never converted to an `int` here (the read is limited by `min` of the two as numbers). The second cannot be true: `parseIHDR` has checked that eight bytes for each pixel fit in an `int`, and a row is less than that. Neither could be tested, and a tag with no test fails the ledger |
| `io.ErrNoProgress` after 100 reads that return neither bytes nor an error | `Format` with `msg` `multiple Read calls return no data or error` | a `Read` here returns bytes or fails, so it cannot be reached |
| `chunkOrderError` (one value) | `Format`, `msg` `chunk out of order`, in each place that returns it | the route ends in the function that found the chunk out of order |

- **A decoded image owns its pixels** (QUESTIONS 408): `Decode` makes it with the `New` function of its type and `a`; `Free` gives back the pixels and the image. The sub-image rule is that of `image`. The decoder's own memory (the rows `cr` and `pr`, the `zlib` reader and its buffer, the images of the passes of an interlaced file) is given back before `Decode` returns, also when it fails.
- **The size of the image is what the header says**, as in Go: `Decode` allocates the image (and two rows) before it reads the pixels, and a header that says 0x08000000 by 1 of 4 bytes makes 1.5 GB. The package documentation of `image` says to call `DecodeConfig` first for input that is not trusted. `parseIHDR` has Go's limits: no side of 2^31 or more, and a number of pixels whose 8 bytes each fit an `int` (`TestDimensionOverflow` has Go's four files); `TestHeaderWithoutData` has headers that claim 3000x3000 and 1x20000 with no data, and checks that nothing stays allocated.
- **The input that is cut** is `UnexpectedEOF` of `Decode` and of `DecodeConfig`: for the end of `r` where a chunk is due, for `io.ReadFull`'s `UnexpectedEOF` (the end in the middle of a chunk) and for the `UnexpectedEOF` of `compress/zlib` (the end in the middle of its header), all of which are Go's `io.ErrUnexpectedEOF`. The end in the compressed data is `Format` with `msg` `not enough pixel data`, and in the last bytes of the stream, where only its checksum is asked for, `Format` with `msg` `unexpected EOF`, as Go has them.
- **The failure of `r`** is passed on as it is, except where Go's `decode` wraps what the last read of the zlib stream says into a `FormatError` (`msg` is its message).
- The transparent color of a gray or true color image makes an `*image.NRGBA` or `*image.NRGBA64`, as in Go.
- **A name is read as a view**: the type of a chunk is `unsafe.String` over `d.tmp`, compared and not kept (`chunkType`).

## Left out

Nothing that is exported.

| What | Why |
|---|---|
| `FormatError.Error`, `UnsupportedError.Error` | the tags and their messages |
| `chunkOrderError` | in each place, see above |
| `FuzzDecode` | `testing` has no fuzzing (`docs/QUESTIONS.md` 407): `TestFuzzDecodeSeeds` runs its function over its seeds |

## Errors and their tags

A failure has the tag that Go's error names, in the function that finds it: the route ends in `Function.Tag`. `msg` is Go's text.

| Go | Here | Metadata |
|---|---|---|
| `FormatError("bad IHDR length")` and the others of `parseIHDR`, `parsePLTE`, `parsetRNS`, `parseIEND`, `parseChunk`, `checkHeader`, `verifyChecksum`, `decode`, `readImagePass`, `Read` | the tag `Format` of that function, message `png: invalid format` | `msg` |
| `UnsupportedError("compression method")`, `("filter method")`, `("dimension overflow")`, `("bit depth %d, color type %d")` | the tag `Unsupported` of `decoder.parseIHDR`, message `png: unsupported feature` | `msg`; `depth`, `colorType` for the last |
| `UnsupportedError("IDAT chunk length overflow")`, `("dimension overflow")` in `readImagePass` | not written, see above | |
| `UnsupportedError(name + " chunk is too large: ...")` of the encoder | the tag `Unsupported` of `encoder.writeChunk` | `msg`, `chunk`, `length` |
| `FormatError("bad palette length: n")`, `FormatError("invalid image size: wxh")` of the encoder | `Format` of `encoder.writePLTEAndTRNS` and of `Encoder.Encode` | `msg`, `length`; `width`, `height` |
| `io.EOF`, `io.ErrUnexpectedEOF` where the file ends | `UnexpectedEOF` of `Decode` and of `DecodeConfig` | |
| `io.ErrNoProgress` | `Format` of `decoder.decode`, see above | |
| an error of `r`, of `w`, of `compress/zlib` (the checksum of the stream included, where Go's `decode` does not wrap it) | passed on as it is | those of the callee |

## Memory

- `Decode(r, a)` allocates the image (the image and its pixels: two blocks of `a`; a palette image has 256 more colors that its `Free` gives back), and, while it runs, the rows (two of the length of a row), the `zlib` reader (40 KB and a 4 KB buffer when `r` has no `ReadByte`) and, for an interlaced file, an image for each pass; all given back before it returns, also on a failure.
- `DecodeConfig(r, a)` allocates a palette block for a palette image (`image.FreeConfig(cfg, a)` gives it back), nothing else.
- `Encode(w, m, a)` and `Encoder.Encode` allocate five rows and one more (a block each), the buffer of `bufio` (32 KB) and the compressor of `zlib` (0.3 to 1.2 MB), and give them back before they return; with a `BufferPool` the rows and the buffer stay in the `EncoderBuffer` (`EncoderBuffer.Free`). The colors that `At` gives for an image that is not one of this package's are blocks of `a`, freed at once.
- `abs`, `abs8`, `paeth`, `filterPaeth`, `filter` and every function of `filters.vare` and `rows.vare` do not allocate.

## SIMD

Go has no assembly for this package. The versions with vectors are in `filters.vare` and `rows.vare` (`//vare:cpu ssse3` and `hasSSSE3` for those that use `Lookup`), each next to Go's loop, `...Generic`; `simd_test.vare` compares them on every length and pixel size, and the numbers are in `docs/SIMD.md`.

- `filterUp`: 16 bytes at a time, four vectors in each turn, from 32 bytes of a row. `filterUpGeneric` is Go's loop.
- `filterSub`: a prefix sum over the pixels of the row: a vector has 16/`bytesPerPixel` pixels, and adds itself shifted by 1, 2, 4 and 8 pixels (`Lookup` with a table of indexes, `subIndex`) and the last pixel of the vector before it, which the next vector's load is made before the store of the one before. From 32 bytes. `filterSubGeneric`.
- `filterPaeth`: for a pixel of 3, 4, 6 or 8 bytes, the bytes of a pixel in the lanes of a vector of 16 bits, one pixel at a time with the pixel before it in a register, the predictor chosen by masks. From 32 bytes. `filterPaethGeneric` (in `paeth.vare`) is Go's `filterPaeth`.
- `filterAverage`: **no version**. It is a recurrence of the same kind (each pixel depends on the one before it); a version that works on the bytes of a pixel in the lanes was 0.8 to 1.06 times as fast as the loop (`docs/SIMD.md`, "tried and not kept"). `filterAverageGeneric` is Go's loop.
- `rowTC8`, `rowGA8`, `rowTC16`, `rowGA16` (decoder): the bytes of the pixels of a row shuffled with `Lookup`, 4 or 2 pixels at a time, with a byte that is set to 0xff where the alpha is made; from 8 pixels. `rowGray16` and `rowTCA16`: the bytes of the row are those that the image stores (`SetGray16` and `SetNRGBA64` store the big-endian bytes of the file), so the version is `copy`; the Go loops (`...Generic`) call `Set` for each pixel.
- `rgbaToRGB` (encoder): the three bytes of each pixel of an `*image.RGBA` or `*image.NRGBA` for `cbTC8`, 4 pixels at a time with `Lookup`; from 32 bytes. `rgbaToRGBGeneric`.
- `rgbaToNRGBA` (encoder): **no version** (a division by the alpha: floats of 32 bits, exact for every pair, were 0.7 to 1.14 times as fast with gcc and natively and 1.7 with clang).
- `filter` (encoder: the sums of the five filtered rows): **no version**: the five rows made whole with the sums of their bytes were 0.4 to 0.9 times as fast as Go's `filter`, which stops a row as soon as its sum is not less than the best so far. Nothing of it is left but the numbers.
- The bytes that are not filtered or converted: `copy` (the rows of gray, palette and `cbTCA8`), and `crc32` and `adler32`, which are the versions of `hash/crc32` and `hash/adler32`.
- `cbG1`, `cbG2`, `cbG4` (and the palette ones, `cbP1`, `cbP2`, `cbP4`): the bits of a byte are made into pixels one at a time with `SetGray` and `SetColorIndex`: a loop with a store for each bit, whose version would be a table lookup for each byte (256 entries of 8 pixels); not written, not measured.
- The conversions with the transparent color (`useTransparent`): a comparison of each pixel with a color; not written.
- The generic paths of the encoder (`m.At(x, y)` for an image that is not one of this package's): a call through an interface for each pixel.
- `paeth`, `abs`, `abs8`: one number.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 12, and 6 benchmarks | 12, 6 | |
| `writer_test.go` | 5, and 7 benchmarks | 5, 7 | |
| `paeth_test.go` | 2, and 1 benchmark | 2, 1 | |
| `fuzz_test.go` | `FuzzDecode` | 1 (`TestFuzzDecodeSeeds`, over the seeds) | the fuzzing itself |
| `example_test.go` | 2 examples | 2, compiled and not run | `ExampleDecode` has no output in Go; `ExampleEncode` writes a file |

What changed in the tests that were ported: `Decode(f)` has the allocator and the images are freed (`freeImage`); `color.Gray{...}` of `At` is a `*color.Gray` (`at(img, x, y)` makes the color in the temporary memory); the palette is a `*color.Palette` (`ColorModel()` of a decoded palette image and the model of the configuration); `sng` writes into a `bytes.Buffer` that the test compares line by line with the file, where Go's goes through a pipe and a goroutine; the errors of the decoder are asked by their routes and their `msg`; `testing.Short` is not there (the four cases of `TestDimensionOverflow` all run, the largest asks the allocator for 1.5 GB, whose pages the decoder never touches: the peak of the run is 13 MB); the values of `color.Color` are compared by fields.

Added: `varemara_test.vare` (21 tests): the bytes of the encoder against Go's (`TestSameAsGo`), the files that Go wrote against Go's reading of them (`TestReadsWhatGoWrote`), every kind of image at every level (`TestRoundTrip`), the route of every tag (`TestUnexpectedEOF`, `TestNotAPNG`, `TestIHDRFailures`, `TestChunkOrder`, `TestPLTEFailures`, `TestTRNSFailures`, `TestIENDFailure`, `TestPixelDataFailures`, `TestEncodeFailures`), a writer that fails at every write (`TestEncodeFailsWhereWriterFails`), a reader that fails (`TestReaderFailureIsPassedOn`), the pool (`TestBufferPool`), threads that decode and encode at once (`TestParallel`), headers with no data (`TestHeaderWithoutData`), every file cut at many lengths and changed byte by byte, with nothing left allocated (`TestCorruptAndTruncated`), that each decoded image owns what it holds (`TestDecodedImagesOwn`), and `image.Decode` and `image.DecodeConfig` reading PNG (`TestRegistered`). `simd_test.vare` (6 tests): the filters and the rows against their loops. The files of `testdata/go-written` were made by a program in Go 1.27.3 from the same images that `gen` makes.
