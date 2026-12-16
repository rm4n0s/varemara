# `image`, ported

Source: Go 1.27.3, `reference/go/src/image` (`image.go`, `geom.go`, `names.go`, `ycbcr.go`, `format.go`, and the tests `image_test.go`, `geom_test.go` and `ycbcr_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Two-dimensional images: `Point` and `Rectangle`, the interfaces `Image`, `RGBA64Image` and `PalettedImage`, the images that own pixels (`RGBA`, `RGBA64`, `NRGBA`, `NRGBA64`, `Alpha`, `Alpha16`, `Gray`, `Gray16`, `CMYK`, `Paletted`, `YCbCr`, `NYCbCrA`), the images that are no pixels (`Uniform`, `Rectangle`), and the registry of formats that `Decode` reads (`RegisterFormat`). All of Go's package is here (step 41.4 of milestone M41), and the tests that needed the decoders of PNG, GIF and JPEG, which register themselves, are here since step 41.5 (`image/png`, `image/gif` and `image/jpeg`). `image/internal/imageutil`, which `image/draw` and `image/jpeg` use, is here too, in `std/image/internal/imageutil`.

`go run ./cmd/portcheck image` prints nothing for this package.

## Ownership

An image owns its pixels. `NewRGBA(r, a)` and the other `New` functions make two blocks of `a`: the image and its `Pix` (a `YCbCr` has one block for the three planes, and a `NYCbCrA` for four), and the method `Free()` gives both back; after it the image, and every `SubImage` of it, must not be used. An image that a program writes as a literal (`&image.RGBA{Pix: p, Stride: s, Rect: r}`) owns nothing: its `Free` does nothing, and the pixels are the program's. Each image has two fields that Go's has not, `a` (the allocator that owns the image, nil for a literal and for a `SubImage`) and, for `YCbCr` and `NYCbCrA`, `buf` (the block that the planes are parts of, so that a luma plane without bytes does not hide the chroma planes); a program that wrote a literal with the names of the fields (the only way that Go allows outside the package) is not changed.

**`SubImage` shares the pixels, and its `Free` does nothing.** `m.SubImage(r, a)` makes one block of `a` for the image that it returns; the pixels are `m`'s. Its `Free()` does nothing, since the pixels are not its own (the comment of every `SubImage` says so), and the block is given back as any block is: `free(sub.(*image.RGBA), a)`. `m.Free()` gives the pixels back, and the sub-images must not be used after it. QUESTIONS 408 has the reason and the other way.

A color is an interface, and an interface holds a pointer (SPEC §5.1): `At` makes a block, which the caller gives back with `color.Free` (see `image/color`). `RGBA64At` and the methods `RGBAAt`, `GrayAt`, ... take no memory and are what a loop over pixels calls.

## Changed

| Go | Here | Why |
|---|---|---|
| `Image.At(x, y int) color.Color`, and `At` of every type | `At(x, y int, a mem.Allocator = context.allocator) color.Color` | the color is one block of `a` (a `*color.RGBA` for an `*RGBA`), which `color.Free(c, a)` gives back. `Paletted.At` and `Uniform.At` give a copy of the color of the palette or of the image; `Rectangle.At` a copy of `color.Opaque` or `color.Transparent` |
| `func NewRGBA(r Rectangle) *RGBA` and the nine others | `func NewRGBA(r Rectangle, a mem.Allocator = context.allocator) *RGBA` | the image and its pixels are blocks of `a`; `Free` gives them back. The panic for a rectangle with a negative or huge size is Go's, with its message |
| `func NewPaletted(r Rectangle, p color.Palette) *Paletted` | `func NewPaletted(r Rectangle, p color.Palette, a mem.Allocator = context.allocator) *Paletted` | the palette is not copied and not owned: it must live as long as the image, and whoever made it frees it (`color.Palette.Free`); `Free` of the image gives back the pixels and the image |
| `func NewYCbCr(r Rectangle, ratio YCbCrSubsampleRatio) *YCbCr`, `NewNYCbCrA` | the same with `a mem.Allocator = context.allocator` last | the planes are one block, and the image another |
| `SubImage(r Rectangle) Image` of every type | `SubImage(r Rectangle, a mem.Allocator = context.allocator) Image` | one block of `a` for the image that it returns, a pointer; see above |
| `func NewUniform(c color.Color) *Uniform` | `func NewUniform(c color.Color, a mem.Allocator = context.allocator) *Uniform` | the `Uniform` and a copy of `c` (the interface that is given points into the function that made it): two blocks of `a`, which `Free` gives back. A `Uniform` that a program writes as a literal holds the color that it is given and owns nothing |
| `var Black = NewUniform(color.Black)`, `White`, `Transparent`, `Opaque` | the address of a variable of the package, with `Uniform{C: color.Black}` | a program that starts needs no memory for them, and nobody frees them: `Free` of them does nothing |
| `Uniform.Convert(color.Color) color.Color` | `Convert(_ color.Color, a mem.Allocator = context.allocator) color.Color` | a copy of the color, as `Model.Convert` of `image/color` gives |
| (not in Go) `func FreeConfig(c Config, a mem.Allocator)` | the function that gives back the color model of a `Config` that `DecodeConfig` made, a palette of blocks of `a` (nothing for the models of `image/color`) | a palette that a decoder reads is memory |
| (not in Go) `func (p *Paletted) OwnPalette()` | `Free` of the image gives the palette back too (its colors up to the capacity of the slice, blocks of the allocator of the image) | the decoders of `image/png` and `image/gif` hand out an image whose palette they made |
| `Paletted.ColorModel() color.Model` returns `p.Palette` | returns `&p.Palette` | a slice in an interface would point into the function that returned it; the pointer to the field lives as long as the image, and `*color.Palette` has the methods of `color.Palette` |
| `func (p Point) String() string`, `func (r Rectangle) String() string` | `String(a mem.Allocator = context.allocator) string` | one block of `a`, freed with `strings.Free(s, a)` |
| `var ErrFormat = errors.New("image: unknown format")` | the tag `UnknownFormat` of `Decode` and of `DecodeConfig` | no error values; the message is "image: unknown format" |
| `func Decode(r io.Reader) (Image, string, error)` | `func Decode(r io.Reader, a mem.Allocator = context.allocator) (Image, string) cant UnknownFormat` | the image is memory of `a`, which the caller gives back with its `Free`; the failures of the decoder pass on as they are |
| `func DecodeConfig(r io.Reader) (Config, string, error)` | `func DecodeConfig(r io.Reader, a mem.Allocator = context.allocator) (Config, string) cant UnknownFormat` | `a` is for the buffer that wraps a reader that cannot peek, given back before the function returns, and for the color model of a format with a palette, a pointer to a `color.Palette` whose colors are blocks of `a` (`FreeConfig` gives it back) |
| `func RegisterFormat(name, magic string, decode func(io.Reader) (Image, error), decodeConfig func(io.Reader) (Config, error))` | `func RegisterFormat(name, magic string, decode func(r io.Reader, a mem.Allocator) Image cant, decodeConfig func(r io.Reader, a mem.Allocator) Config cant)` | the decoders are given the allocator of the image and of the configuration (step 41.5: a color model with a palette is memory); a failure is a tag. The name and the magic are not copied |
| `formats` in an `atomic.Value` | a `formatList`: an append-only list of immutable nodes of `mem.Heap()` (`format` and an `atomic.Pointer` to the next one) that a registration hangs at the end, under a mutex for the writers | a thread in `Decode` walks the list without a lock and nothing is replaced, copied or freed: a node is written once before the list shows it (the review of M41, finding 10: the first version replaced the whole list for each registration and held the old ones through a pointer, `prev`, which hid them from the leak check). The nodes are live data of the program by design (a format is registered for as long as the program runs), reachable from the variable `formats`, and the tracking allocator of a test does not see them (`mem.Heap()`) |
| `reader` with `Peek(int) ([]byte, error)` | `Peek(n int) []byte cant` | `cant` in place of the error |
| `Rectangle.At`, `RGBA64At` | `At(x, y int, a mem.Allocator = ...)` | as every `At` |
| `YCbCrSubsampleRatio.String()` | the same | returns constants: it does not allocate |
| `Opaque()` of `RGBA`, `NRGBA`, `RGBA64`, `NRGBA64`, `Alpha`, `Alpha16`, `NYCbCrA` | the same, with a scan of each row with vectors | see "SIMD"; the loop of Go is the method `opaqueGeneric` |

## Left out

| What | Why |
|---|---|
| `ErrFormat` | the tag `UnknownFormat` |
| `atomicFormats`, `asReader` | `formats` of the list above; `Decode` wraps a reader that cannot peek in a `bufio.Reader` of its own |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrFormat` | `UnknownFormat` of `Decode` and of `DecodeConfig`, message `image: unknown format` | |
| the error of a registered decoder | passed on as it is | |
| the panic `image: NewRGBA Rectangle has huge or negative dimensions` and its likes, `NewYCbCr`, `NewNYCbCrA` | the same panic: Go's `New` functions cannot return an error (a program: `testdata/run/41.4-newxxx-*`) | |

## Memory

- `NewRGBA`, `NewRGBA64`, `NewNRGBA`, `NewNRGBA64`, `NewAlpha`, `NewAlpha16`, `NewGray`, `NewGray16`, `NewCMYK`, `NewPaletted(r, p, a)` allocate two blocks of `a` (the image and its pixels): `m.Free()` gives both back. `NewYCbCr(r, ratio, a)` and `NewNYCbCrA(r, ratio, a)` allocate two (the image, and the planes in one); `Free` gives both back. `NewUniform(c, a)` allocates two (the image and a copy of the color); `Free` gives both back.
- `SubImage(r, a)` of every type allocates one block of `a`, which the caller gives back with `free`; its `Free` does nothing.
- `At(x, y, a)` of every type allocates one block of `a`, a pointer to a color, which the caller gives back with `color.Free(c, a)`; `Uniform.Convert(c, a)` likewise. `Paletted.At` of an empty palette gives nil.
- `Point.String(a)` and `Rectangle.String(a)` allocate one string of `a`, freed with `strings.Free(s, a)`; the others do not allocate.
- `Decode(r, a)` allocates what the decoder of the format allocates, with `a`, and a buffer of `a` (4096 bytes) for a reader that cannot peek, which it gives back before it returns. `DecodeConfig(r, a)` the buffer alone.
- `RegisterFormat` allocates one node from `mem.Heap()` for each registration that nobody gives back (the formats stay registered for as long as the program runs).
- `RGBA64At`, `RGBAAt`, `NRGBAAt`, ..., `YCbCrAt`, `NYCbCrAAt`, `PixOffset`, `YOffset`, `COffset`, `AOffset`, `Set`, `SetRGBA64`, `SetRGBA`, ..., `ColorIndexAt`, `SetColorIndex`, `Opaque`, `Bounds`, `ColorModel`, the arithmetic of `Point` and `Rectangle`, and `Pt` and `Rect` do not allocate (the conversion of a color in `Set` is `color.ToRGBA` and its likes, which take no block).

## SIMD

Go has no assembly for this package. The functions whose work is a loop over the bytes of pixels, each with its reason; the numbers are in `docs/SIMD.md`.

**Measured** (`docs/SIMD.md`, the least of 3 runs of 300ms, as fast as Go's loop, gcc / clang / native): `Opaque` of a row of 1024 bytes, `opaqueRow4` 3.47 / 5.30 / 1.60, `opaqueRow8` 2.35 / 4.06 / 2.03, `opaqueRow1` 6.86 / 20.04 / 5.37; of 65536 bytes, 4.53 / 6.33 / 1.69, 2.83 / 4.76 / 2.16 and 9.06 / 25.28 / 5.91. At 8 bytes, and at 64 for `opaqueRow4` and `opaqueRow8`, the row is below where the scan starts and the number is 0.9 to 1.1: the same loop on both sides.

- `Opaque` of `RGBA`, `NRGBA`, `RGBA64`, `NRGBA64`, `Alpha`, `Alpha16` and `NYCbCrA`: each row of the pixels is scanned with `opaqueRow4`, `opaqueRow8` or `opaqueRow1` (`image_simd.vare`): the bytes that are not alpha are made 0xff (`|` with a pattern that repeats every 4 or 8 bytes) and 16 bytes are compared with 0xff at once, four vectors before each test. The scan is used from 128 bytes of a row on (32 for the alpha planes): below it the loop of Go, written out in the function, is as fast. The loop of Go is the method `opaqueGeneric` (and `opaqueRow4Generic`, `opaqueRow8Generic` and `opaqueRow1Generic`), which the tests and the benchmarks compare it with. `Opaque` of `Gray`, `Gray16`, `CMYK` and `YCbCr` is `true`, without a loop.
- `Paletted.Opaque`: a loop over the pixels that marks which palette index is present, and a loop over the colors of the palette; a scatter of bytes into a table of 256 flags, which has no vector form; none.
- `allFF16`: the scan itself, the loop of the three functions above.
- `Set`, `SetRGBA64`, `At`, `RGBA64At` and the other methods of one pixel: no loop over pixels. The loops over many pixels are in `image/draw` and `image/internal/imageutil`.
- `NewRGBA` and the other `New` functions: the pixels are zero from the allocator (`mem.Zero`, which has its vectors in the runtime).
- `Rectangle.At`, `Rectangle.RGBA64At`, `Uniform.At`, `Uniform.RGBA64At`: one pixel.
- `pixelBufferLength`, `mul3NonNeg`, `add2NonNeg`, `yCbCrSize`: arithmetic of a few numbers.
- `Decode`, `DecodeConfig`, `sniff`, `match`: `match` compares the magic of a format (a few bytes with wildcards), which is not a loop over many.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `image_test.go` | 4, 18 benchmarks | 4, 18 benchmarks | |
| `geom_test.go` | 1 | 1 | |
| `ycbcr_test.go` | 2 | 2 | |
| `decode_test.go` | 1 (`TestDecode`) | 1 (step 41.5, in `package image_test`: it imports the three decoders; the files of Go's `image/testdata` are in `std/image/testdata`) | |
| `decode_example_test.go` | 3 examples (`Example_decodeConfig`, `ExampleDecode_untrusted`, `Example`) | 3, compiled and not run, and the code of each run by `TestExampleDecodeConfig` and `TestExampleHistogram` against Go's output | |

`TestNewXxxBadRectangle` of Go calls each `New` function with a rectangle that must panic, and recovers; there is no `recover` here, and a panic ends the program. The test has the cases that must not panic (a rectangle of one pixel and an empty one, for all 12 `New` functions), and the cases that panic are the four programs `testdata/run/41.4-newxxx-negative-size` (a negative width, `pixelBufferLength`), `41.4-newxxx-overflow` (the largest `int` for both sides), `41.4-newycbcr-negative-size` and `41.4-newnycbcra-overflow` (the two functions that have a check of their own): each prints the lines that come before the panic and ends with Go's message and the exit code 2. The test of Go has a call for each of the other types of `pixelBufferLength`; the one function makes the check for all of them. `TestYCbCr` of Go leaves its loop after the first rectangle with `testing.Short()`, which this `testing` has not: it runs all of them. The changes that the conventions make to the test files: `m.At(x, y)` is `m.At(x, y, context.temp)` (or `YCbCrAt`), `Set` takes the colors through `color.ToRGBA`, `image.Free` is called for what a test makes, `fmt.Errorf` is a string, and `SubImage` has the allocator.

Added: `varemara_test.vare` (15 tests): the blocks of every `New` and that `Free` gives all of them back (`TestNewOwnsAndFreeGivesBack`, `TestEmptyImages`, `TestYCbCrWithoutLumaStillFrees`), `SubImage` shares the pixels and its `Free` does nothing, for every type and for a sub-image of a sub-image (`TestSubImageSharesPixelsAndItsFreeDoesNothing`, `TestSubImageOfEveryType`), a sub-image outside the bounds (`TestSubImageOutsideTheBounds`), the `Free` of a literal and of the images of the package (`TestFreeOfALiteralDoesNothing`), `Uniform` that owns its color (`TestUniformOwnsItsColor`), `At` as one block of the type of the color for every image and the allocator last (`TestAtAllocatesAndTheAllocatorIsLast`, `TestPalettedAtGivesACopy`), the edges of the bounds with a rectangle that does not start at (0, 0) (`TestBoundsEdges`), the strings of `Point` and `Rectangle` (`TestGeomStrings`), `Decode` and `DecodeConfig` with the route of their tag, with a format that is registered, with a reader that peeks and one that does not, with a decoder that fails, with the tracking allocator (`TestDecodeUnknownFormat`, `TestRegisterFormatAndDecode`), and threads that decode while another registers a format (`TestParallelRegisterAndDecode`). `simd_test.vare` (6 tests): each scan against its loop at every length and with every byte changed, and `Opaque` against `opaqueGeneric` for every type, with sub-images, and for `NYCbCrA` (`TestNYCbCrAOpaqueAgainstGeneric`), and the three scans against their loops with the lengths, offsets and contents of `testing/simdtest` (`TestOpaqueRowsPair`). `bench_simd_test.vare` has the 3 pairs of benchmarks. 28 tests in all: 7 of Go's and 21 of the port, and 24 benchmarks (the 18 of Go's and the 6 of the 3 pairs); the route tests of the two tags are `TestDecodeUnknownFormat`.
