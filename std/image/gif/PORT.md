# `image/gif`, ported

Source: Go 1.27.3, `reference/go/src/image/gif` (`reader.go`, `writer.go`, and the tests `reader_test.go`, `writer_test.go` and `fuzz_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes GIF images, still and animated (GIF87a and GIF89a, with the extensions for the graphic control and the loop count). All of Go's package is here (step 41.5 of milestone M41). **What `Encode` and `EncodeAll` write is, byte for byte, what Go 1.27.3 writes** (sixteen files that a program in Go wrote are in `testdata/go-*.gif`, and the tests write them again here and compare every byte), and a file that Go wrote is read here to the same pixels, palettes, delays, disposals and loop counts (`TestReadsWhatGoReads`).

`go run ./cmd/portcheck image/gif` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Decode(r io.Reader) (image.Image, error)` | `func Decode(r io.Reader, a mem.Allocator = context.allocator) image.Image cant` | the image is memory of `a`; the tags are below |
| `func DecodeAll(r io.Reader) (*GIF, error)` | `func DecodeAll(r io.Reader, a mem.Allocator = context.allocator) *GIF cant` | the frames, the arrays and the palettes are memory of `a`, which `GIF.Free` gives back |
| `func DecodeConfig(r io.Reader) (image.Config, error)` | `func DecodeConfig(r io.Reader, a mem.Allocator = context.allocator) image.Config cant` | the model is a block of `a` that `image.FreeConfig` gives back |
| `func Encode(w io.Writer, m image.Image, o *Options) error` | `func Encode(w io.Writer, m image.Image, o *Options, a mem.Allocator = context.allocator) cant TooLarge` | `a` is for what the encoder makes and gives back before it returns |
| `func EncodeAll(w io.Writer, g *GIF) error` | `func EncodeAll(w io.Writer, g *GIF, a mem.Allocator = context.allocator) cant NoImages, DelayMismatch, DisposalMismatch, NotAPalette` | the same |
| `Config.ColorModel` is a `color.Palette` | a `*color.Palette` | an interface holds a pointer (SPEC §5.1): a slice in an interface would point into the function that made it. `DecodeAll` and `DecodeConfig` make a pointer to a block of `a`, which is a pointer to an empty palette when the GIF has no global color table (Go has a `color.Palette(nil)` there). `EncodeAll` takes a `*color.Palette` and a `color.Palette` |
| `if e.g.Config == (image.Config{})` | the three fields compared | the same test |
| `NewPaletted(r, nil)` in `newImageFromDescriptor` | the frame is made in `readImageDescriptor` | see "Memory": a frame gets its pixels as the data has them |
| `pm.Set(x, y, cp.Convert(m.At(x, y)))` | `pm.SetColorIndex(x, y, uint8(cp.Index(c)))` | `Convert` is `cp[cp.Index(c)]` and `Set` finds the index of that color again, which is the same index (the first of the nearest): the same pixel, with one color block less for each |
| `dup := *pm` (Encode) | a literal with the fields | the copy of a struct that has an allocator would own the pixels twice |
| `readFull`, `readByte` | `readFull(r, b, msg)`, `readByte(r, msg)` | the end of the input is the tag `UnexpectedEOF`, with `msg` for what was being read |
| `blockReader` has `err error` | a state (`blockEnd`) and a copy of the error | an error has one holder |
| the `blockWriter` keeps going after the first error through `e.err` | each failing function ends and passes the error up | `cant` in place of the first-error field; the writes after an error are never made, as in Go |
| `var interlacing = []interlaceScan{...}` | an array | read-only data |
| `lzwr.Read` / `readFull(lzwr, m.Pix)` | `readPixels`, the part of `readImageDescriptor` that reads | the end of the data is `NotEnough`, as Go's `io.ErrUnexpectedEOF` is `errNotEnough` |

- **A `GIF` owns its frames, and has `Free`.** `GIF.Free()` (for a `GIF` that `DecodeAll` made, whose allocator it keeps in a field that Go has not) gives back every frame (the image and its pixels, and the palette that is the frame's own), the arrays `Image`, `Delay` and `Disposal`, the global color table of `Config`, and the `GIF` itself. A `GIF` that a program writes as a literal owns nothing: its `Free` does nothing, and so for `image.Paletted` literals. After `Free` the frames must not be used.
- **Palettes.** A color of a palette is a block (QUESTIONS 409), so a palette that the decoder makes is a slice of blocks of `a` (`readColorTable`) with the length of its capacity. A frame that has no local color table shares the slice of the global color table: its `Palette` points at the very array that `Config.ColorModel` holds, and the encoder finds that as Go does (`&gp[0] == &pm.Palette[0]`). A frame with a local color table, and a frame with a transparent index (Go makes a copy of the global table and changes one color; here the copy has a block for each color, `color.Copy`), owns its palette (`(*image.Paletted).OwnPalette`, so that `m.Free()` gives it back), and so does the image that `Decode` returns, even when it shares the global table: `Decode` makes the frame the owner of that table.
- **`Decode` returns the first frame.** It stops after the first frame (Go too), and what it made for the others, in the one call, is none: `Decode` returns an image whose `Free` gives back all of it.
- **`DecodeConfig`** reads the screen descriptor and the global color table; the color model is a `*color.Palette` block of `a` with a block for each color: `image.FreeConfig(cfg, a)`.
- **Errors are tags** (next section); no error value is kept or compared. The tags that Go has as values (`errNotEnough`, `errTooMuch`, `errBadPixel`) are `NotEnough`, `TooMuch` and `BadPixel`.

## Left out

Nothing that is exported. The three unexported values `errNotEnough`, `errTooMuch` and `errBadPixel` are tags.

## Errors and their tags

A failure has the tag of the function that finds it (the route ends in `Function.Tag`; a function that only passes an error on lists none). A message is a constant: Go's text is the message and the metadata `msg` together, and the tests read it back with `goText` (`"gif: " + msg`, and `": unexpected EOF"` behind it for `UnexpectedEOF`).

| Go | Here | Metadata |
|---|---|---|
| `errNotEnough` "gif: not enough image data" | `NotEnough` of `decoder.readPixels` (the data ended before the pixels, also where Go's lzw reader has `io.ErrUnexpectedEOF` and where the input ended inside a block) | |
| `errTooMuch` "gif: too much image data" | `TooMuch` of `decoder.readImageDescriptor` (more pixels than the frame) and of `blockReader.close` (more than one extra block after the data) | |
| `errBadPixel` "gif: invalid pixel value" | `BadPixel` of `decoder.readImageDescriptor` | |
| `fmt.Errorf("gif: reading header: %v", io.ErrUnexpectedEOF)` and the others of the form "gif: reading X: unexpected EOF" | `UnexpectedEOF` of `readFull` and of `readByte` (and the same error, as it is, from `blockReader`), message "gif: unexpected EOF" | `msg`: "reading header", "reading color table", "reading frames", "reading extension", "can't read graphic control", "can't read image descriptor", "reading image data" |
| `fmt.Errorf("gif: can't recognize format %q", vers)` | `Format` of `decoder.readHeaderAndScreenDescriptor`, message "gif: invalid format" | `msg`: "can't recognize format", `vers` |
| "gif: unknown block type: 0x%.2x", "gif: missing image data" | `Format` of `decoder.decode` | `msg`, and `block` |
| "gif: unknown extension 0x%.2x" | `Format` of `decoder.readExtension` | `msg`, `extension` |
| "gif: invalid graphic control extension block size: %d", "... block terminator: %d" | `Format` of `decoder.readGraphicControl` | `msg`, `size` or `terminator` |
| "gif: frame bounds larger than image bounds" | `Format` of `decoder.newImageFromDescriptor` | `msg` |
| "gif: no color table", "gif: pixel size in decode out of range: %d" | `Format` of `decoder.readImageDescriptor` | `msg`, `litWidth` |
| `"gif: reading image data: %v"` and the like, for an error of the reader, of `compress/lzw` or of a failing `ReadByte` | the error as it is: `lostReader.Read.Lost` of a test, `lzw.Reader.Read.InvalidCode` | those of the reader or of `lzw` |
| `io.EOF` of the block terminator (inside `blockReader`) | `EOF` of `blockReader.ReadByte` and `blockReader.Read`: the tag of `io.ByteReader.ReadByte` | |
| "gif: must provide at least one image" | `NoImages` of `EncodeAll` | |
| "gif: mismatched image and delay lengths" | `DelayMismatch` of `EncodeAll` | |
| "gif: mismatched image and disposal lengths" | `DisposalMismatch` of `EncodeAll` | |
| "gif: GIF color model must be a color.Palette" | `NotAPalette` of `EncodeAll` | |
| "gif: cannot encode color table with more than 256 entries" | `TooManyColors` of `encodeColorTable` | |
| "gif: cannot encode color table with nil entries" | `NilColor` of `encodeColorTable` and of `encoder.writeImageBlock` | |
| "gif: cannot encode image block with empty palette" | `EmptyPalette` of `encoder.writeImageBlock` | |
| "gif: image block is too large to encode" | `TooLarge` of `encoder.writeImageBlock` | |
| "gif: image block is out of bounds" | `OutOfBounds` of `encoder.writeImageBlock` | |
| "gif: image is too large to encode" | `TooLarge` of `Encode` | |
| an error of the writer | passed on as it is | |

`HasRoute(DecodeAll->decoder.decode->decoder.readImageDescriptor->decoder.readPixels.NotEnough)` and the other routes of the table are asserted by `TestDecodeTags` and `TestDecodeTagsOfTheImageData`.

## Memory

- `Decode(r, a)` allocates the frame (the image, its pixels and, owned by it, its palette) and, while it runs, a buffer of 4 KB when `r` has no `ReadByte`, the global color table (given back, or the frame's when it shares it), the LZW reader (20 KB) and the arrays of frames, delays and disposals: all of `a`, all given back before it returns but the image, also when it fails. A failure leaves nothing (`TestDecodeFailureLeaksNothing` cuts three files at 400 places, and `TestDecodePassesOnTheErrorOfTheReader` fails the reader at ten).
- `DecodeAll(r, a)` allocates the `GIF`, with its arrays, its frames and its palettes; `GIF.Free()` gives all of it back.
- `DecodeConfig(r, a)` allocates the model (a `*color.Palette` block with the blocks of its colors; an empty palette without a global color table); `image.FreeConfig(cfg, a)` gives it back.
- **A frame gets its pixels as the data has them.** Go makes the image of a frame from the descriptor (`image.NewPaletted`), so that a file of 70 bytes can ask for 4 GB (65535 by 65535 pixels; the package comment tells programs to call `DecodeConfig` first). Here a frame of up to 65536 pixels is made at once, and a larger one gets a buffer of 65536 that doubles as the data fills it (the last step is exactly the size of the frame), then the pixels are the image's. So the memory is at most twice what the data made (at most 2730 bytes for each byte of data that LZW can make), plus 64 KB, and a header that claims a large frame without data costs 64 KB (`TestHugeFrameWithoutDataCostsNothing`: for 0 to 70000 pixels of data in a frame of 65535 by 65535, the largest block is 128 KB and the peak 256 KB). A frame that is complete costs one copy of the pixels more for each doubling, which is a copy of 64 KB to the size of the frame in all, and the peak is 1.5 times the size of the frame just before the last step. What Go's limits say stays: the frame must be inside the screen (`newImageFromDescriptor`), at most 65535 by 65535.
- `Encode(w, m, o, a)` allocates, for an image that is no `*image.Paletted` or has more than `NumColors` colors, the paletted copy of the image and, with a `Quantizer`, its palette (blocks of `a`), given back before it returns; the LZW writer (64 KB); and a buffer of 4 KB when `w` has no `WriteByte` and `Flush`. A failure of `w` leaves nothing (`TestEncodePassesOnTheErrorOfTheWriter` fails the writer at each of 40 places).
- `EncodeAll(w, g, a)` allocates the LZW writer (64 KB, once for each frame, given back) and the buffer of `w`.
- `GIF.Free`, `Paletted.OwnPalette` and `image.FreeConfig` are the only ways that memory goes back; the functions that read a color table never keep a color of the caller.

## SIMD

Go has no assembly for this package. `simd_test.vare` compares the version with Go's loop (all lengths, offsets and contents of `testing/simdtest`, and every limit with every value of a pixel), `bench_simd_test.vare` has the benchmarks; the numbers are in `docs/SIMD.md`.

**Kept:** `pixelsBelow` (`reader_simd.vare`): the check that the color indexes of a frame are inside the palette (the loop at the end of `readImageDescriptor`) takes the maximum of the bytes 16 at a time, four vectors before each step, and compares one number with the length of the palette. From 32 pixels on, in the function `maxBelow`; Go's loop is `pixelsBelowGeneric`. **Measured** (`docs/SIMD.md`, the least of 3 runs of 300ms, times as fast as Go's loop, gcc / clang / native): 8 pixels 0.98 / 0.74 / 0.85 (below where the vectors start: the same loop, with the test of the length and a call more), 64 pixels 1.78 / 4.72 / 1.42, 1024 pixels 8.0 / 16.7 / 4.7, 65536 pixels 12.6 / 21.9 / 5.8.

The functions of the package whose work is a loop, and why the others have no version:

- `uninterlace`: copies a row at a time with `copy`, which is `memmove`; no loop over pixels.
- `readColorTable`: a color of the palette is a block of the allocator, one per entry (an allocation and an interface for each); not vectors.
- `encodeColorTable`: for each color of the palette a call through the interface `color.Color.RGBA` (a fast path for `*color.RGBA` and `color.RGBA`), 256 at most; not vectors.
- `encoder.writeImageBlock`: the search for a transparent color in the palette, a call of `RGBA` for each color; not vectors.
- `encoder.colorTablesMatch`: `bytes.Equal` of the tables, which has its vectors.
- `blockWriter.WriteByte`, `blockWriter.Write`, `blockReader.ReadByte`, `blockReader.Read`: the bytes of the LZW codes one at a time, as the reader and the writer of `compress/lzw` take them (`ByteReader`, `ByteWriter`); the `Write` is never called. Not vectors; the loops over the bytes that the data is made of are those of `compress/lzw`, which has `indexAbove`.
- `Encode`: the loops over the pixels of an image that is no `*image.Paletted` (`cp.Index(c)` for each pixel, and `draw.Drawer.Draw`, which is `image/draw`, with its vectors where it has them): one call through an interface for each pixel.
- `log2`: a few bits.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 10, and 1 benchmark | 10, and the benchmark | |
| `writer_test.go` | 15, and 4 benchmarks | 15, and the 4 benchmarks | |
| `fuzz_test.go` | `FuzzDecode` | `TestFuzzDecodeSeeds`, `TestFuzzDecodeEveryNumberOfColors` | `testing` has no fuzzing (QUESTIONS 407): the body is a function that the two tests run over the seeds |

What changed in the tests that were ported:

- `reflect.DeepEqual` of images and palettes is a comparison of the fields (`TestDecode`, `TestTransparentIndex`) and of the colors by their `RGBA` (`palettesEqual`): the colors are blocks, and an image has an allocator, so two equal images are not equal as values.
- `try` is `tryDecode` (it is a keyword), the errors of Go's tests that are compared with `==` or by their text (`errNotEnough`, "gif: too much image data", and the others) are compared by their route and their text (`hasErr`, `goText`).
- `TestDecodeMemoryConsumption` measures the heap of the program in Go; here it measures what the decoder asks of a tracking allocator (`watch` in `varemara_test.vare`: the biggest block and the most that was live at once) when it decodes the first of 3000 frames, and that nothing is left after `Free` of the image.
- The numbers of colors of `FuzzDecode`: the Floyd-Steinberg drawing of an image of 150 by 103 pixels for each of 256 numbers takes about a minute natively, so `TestFuzzDecodeSeeds` takes the numbers where the code changes (the powers of 2 and the numbers on both sides of them, 23 numbers, 4.6 seconds for both tests), and `TestFuzzDecodeEveryNumberOfColors` takes all 256 for the small files of `testdata/go-*.gif`.
- `readImg` and `readGIF` read the file with `os.ReadFile` and give the image or the GIF to the caller, who frees it; the test of the frames keeps the GIFs that they belong to until the end of the function (a `defer` in a loop would free them at the end of each turn).
- The images that the tests make or decode are freed, the palettes of the tests are `color.Palette` literals (values in interfaces: the colors of a literal own nothing).

The own tests are in `varemara_test.vare` and `simd_test.vare`:

- `TestWritesWhatGoWrites`, `TestEncodeAllWritesWhatGoWrites`: the 16 files `testdata/go-*.gif`, written by the program `testdata/gen.go.txt` with Go 1.27.3 (a PNG, a GIF and a wrapped GIF with the default options, with 1, 2, 16 and 64 colors, with a quantizer and either drawer; a sub-image whose corner is not (0, 0); an `image.RGBA` gradient and an `image.NRGBA` with alpha; the animations with and without `Disposal`, `Config` and a global color table; the interlaced file written again; frames with a transparent color and different bounds that share a global palette), are written again here, and every byte is compared.
- `TestReadsWhatGoReads`: 21 files (those and the five of `../testdata`): the loop count, the background, the size, the length of the global table, and for each frame its bounds, a CRC-32 of its pixels and one of its palette, its delay and its disposal are what Go 1.27.3 printed for the same files, and `Decode` and `DecodeConfig` give the first frame and the header. `TestRoundTripOfGoFiles`: `DecodeAll` then `EncodeAll` then `DecodeAll` keeps all of it.
- `TestDecodeOwnsItsImage` (six files: local tables, a shared global table, transparent frames, an interlaced frame: one `Free` of the image, of the `GIF` or of the config gives everything back), `TestFramesShareTheGlobalColorTable`, `TestFreeOfAGIFThatIsALiteral`.
- `TestDecodeFailureLeaksNothing`, `TestDecodePassesOnTheErrorOfTheReader`, `TestEncodePassesOnTheErrorOfTheWriter`, `TestEncodeLeaksNothing`: no block is left when the input is cut at 400 places of three files, when a reader fails, when a writer fails, and by `Encode` with each kind of source and option.
- `TestHugeFrameWithoutDataCostsNothing`, `TestFrameWithSomeData`, `TestGrowKeepsThePixels`: a header that claims 65535 by 65535 pixels, with 0 to 70000 pixels of data, gets no large block; a frame of a million pixels with 5000 of data neither; frames of sizes around the stages of the buffer come out pixel for pixel.
- `TestDecodeTags`, `TestDecodeTagsOfTheImageData`, `TestBlockReaderEnds`, `TestEncodeTags`: every tag of the table above with its route and its `msg`.
- `TestPixelsBelowAgainstGeneric`, `TestPixelsBelowEveryByte`: the vectors against the loop.

47 tests in all: Go's 25 tests and its fuzz test (run by 2 functions), 20 of the port's own, and Go's 5 benchmarks with the 2 of the pair of the vectors.
