# `image/draw`, ported

Source: Go 1.27.3, `reference/go/src/image/draw` (`draw.go` and the tests `draw_test.go`, `clip_test.go`, `bench_test.go` and `example_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Image composition: `Draw`, `DrawMask`, the Porter-Duff operators `Over` and `Src`, the `Drawer` interface, `FloydSteinberg` error diffusion, the interfaces `Image`, `RGBA64Image` and `Quantizer`. All of Go's package is here (step 41.4 of milestone M41). `image/internal/imageutil`, which it calls for a `YCbCr` source, is `std/image/internal/imageutil`.

`go run ./cmd/portcheck image/draw` prints nothing for this package.

## Scaling

Step 75.9 also ports the scaling paths of `golang.org/x/image/draw`
v0.47.0 (c437a9130dcb43e6df402a034160826e29fd29b8, scale.go, impl.go
and scale_test.go under reference/x-image/draw, same licence). The
Go image/draw comparison still covers all 11 original exported names.

Copy and the four interpolators take source and destination masks.
NearestNeighbor and ApproxBiLinear sample at pixel centers. BiLinear
and CatmullRom filter horizontally then vertically and widen the
kernel for reduction. Contributions stay in source order. The
vertical pass clamps negative lobes and bounds colors by alpha.
A rectangle mask clips even a uniform-source fill. RGBA64At and
SetRGBA64 avoid temporary colors. Other image types use the stack
buffer described below. Keep aliased pixels out of a resampling call.

Scaler.Scale takes a final scratch allocator defaulting to the current
allocator. Kernel.NewScaler returns a KernelScaler value holding four
weight tables. It owns them through its allocator. Use the same value
for repeated calls, then call Free once all readers have stopped. An
individual Scale call releases its temporary grid before returning.
Mismatched dimensions use fresh weights. No global pool. Allocation
failure panics as for other drawing primitives. Interpolator includes
scaling only. Affine Transform and its matrix types are outside §17.9.

## Changed

| Go | Here | Why |
|---|---|---|
| `Quantizer.Quantize(p color.Palette, m image.Image) color.Palette` appends up to `cap(p) - len(p)` colors to `p` | `Quantize(p color.Palette, m image.Image, a mem.Allocator = context.allocator) color.Palette` | there is no `append` on a slice, so the colors are written to the capacity of `p` and the slice that is returned is `p` made longer; each color is a pointer to a block of `a` (`color.Copy`), which the caller gives back with `color.Palette.Free`. The package has no quantizer of its own (as Go's has none) |
| `drawPaletted`: `make([][4]int32, ...)` for the palette and two rows of errors | the same, freed before the function returns | Go's collector frees them; here each is given back (`defer free`) |
| `src.At(x, y).RGBA()`, `dst.At(...)`, `mask.At(...)` of the generic paths | `colorAt(m, x, y, f)`: `At` with a block that is taken from a buffer of 256 bytes on the stack (`mem.Fixed`), read, and given back at once | the color of an `At` is a block of an allocator, and a pixel takes nothing from the heap; a color that is larger than the buffer is a panic of the allocator |
| `dst.Set(x, y, src.At(sx, sy))` | the same, with the color given back (`color.Free`) after the `Set` | |
| the loops of `drawFillOver`, `drawFillSrc`, `drawCopyOver`, `drawNRGBAOver`, `drawNRGBASrc`, `drawGray`, `drawCMYK` and of the fill of a `Paletted` image | the same functions with the loop over the pixels of each row replaced by a call of the row function of `draw_simd.vare`; Go's function is `drawFillOverGeneric` and its likes in `draw.vare` | see "SIMD" |
| `drawCopySrc` | the same | `copy` is the runtime's `memMove`, which has vectors |

The functions `Draw`, `DrawMask`, `Op.Draw`, `clip`, `processBackward`, `drawRGBA`, `drawRGBA64ImageMaskOver`, `drawGlyphOver`, `drawGrayMaskOver`, `drawRGBAMaskOver`, `drawPaletted`, `clamp` and `sqDiff` are Go's, in Go's order, with the changes above and no other.

## Left out

Nothing: every name of Go's package is here.

## Errors and their tags

None. `Draw` cannot fail.

## Memory

- `Draw`, `DrawMask`, `Op.Draw` and `FloydSteinberg.Draw` allocate nothing that they do not give back before they return: `drawPaletted` takes the palette (4 numbers of 32 bits for each color) and two rows of errors from `context.allocator` and gives them back; the generic paths take the colors of `At` from a buffer on the stack. `TestDrawLeavesNothing` runs every kind of destination, source and mask under the tracking allocator and counts what is left.
- What the images allocate is theirs (`image`).

## SIMD

Scaling samples noncontiguous source pixels and masks. The horizontal
pass reads colors through the image interfaces. The vertical weighting
loop `scaleYGeneric` was measured against four double-precision lanes
per pixel. It stays scalar, see docs/SIMD.md. The weight construction
calls a caller-defined function and builds variable-length spans.
Copy delegates unmasked spans to DrawMask.


Go has no assembly for this package. The rows of the fast paths have a version with vectors where it is faster (`draw_simd.vare`); each has its loop as the function `...RowGeneric`, and Go's whole function as `...Generic`, which the tests and the benchmarks compare it with. The numbers are in `docs/SIMD.md`.

The blends are done on 16 bits (8 numbers of a vector, 2 pixels), where Go works on 32: for a destination and a source of 8 bits for each channel, the division by 0xffff that Go makes of `d*(m-sa)*0x101` is `floor(257*q/255)` of `q = d*(0xff-sa8)`, which `q16` computes, and a sum that is above 16 bits wraps where Go's goes on, which does not change the low 8 bits that Go keeps. The identities were checked for every value of the three numbers (`TestEveryByte`, `TestQ16`, and in `docs/SIMD.md`).

**Measured** (`docs/SIMD.md`, the least of 3 runs of 300ms, as fast as Go's loop, gcc / clang / native) for rows of 1024 and of 65536 bytes: `fillOverRow` 3.93 to 4.38 / 4.97 to 5.04 / 1.42 to 1.43; `fillSrcRow` 5.62 to 5.96 / 7.43 to 8.53 / 12.6 to 13.6; `copyOverRow` 3.12 to 3.40 / 4.63 to 5.13 / 3.46 to 3.47; `nrgbaOverRow` 3.08 to 3.23 / 2.86 to 2.97 / 2.00 to 2.07; `nrgbaSrcRow` 2.40 to 2.63 / 3.17 to 3.43 / 3.71 to 3.86; `grayRow` 3.25 to 4.32 / 3.11 to 3.96 / 9.9 to 11.4; `cmykRow` 2.74 to 3.01 / 3.78 to 4.10 / 3.25 to 3.31; `fillByteRow` 4.10 to 5.29 / 0.35 to 0.61 / 12.5 to 14.0. Where it is not faster: `fillByteRow` through clang (0.35 at 65536 bytes: clang makes Go's loop a `memset`); `fillOverRow` natively is 1.42 (below the 1.5 of the rule); the mask functions (below). The versions stay for the native backend and gcc, which have them faster.

- `drawFillOver`: `fillOverRow`, from 16 bytes on, for a source with an alpha of 8 bits (`sa % 0x101 == 0`; a color of 16 bits takes Go's loop).
- `drawFillSrc`: `fillSrcRow`, the first row of a fill, 16 bytes of the pixel at once; the other rows are copies.
- `drawCopyOver`: `copyOverRow`, from the left to the right, 16 bytes at once. When the source is before the destination in the same image (the direction of the loop goes from the right to the left) Go's loop is used: `drawCopyOverGeneric`.
- `drawCopySrc`: none: `copy` is `memMove`.
- `drawNRGBAOver`, `drawNRGBASrc`: `nrgbaOverRow` and `nrgbaSrcRow`.
- `drawGray`: `grayRow`, from 32 pixels of a row on.
- `drawCMYK`: `cmykRow`, with `(0xffff-c*0x101)*w/0xffff` made as `q16((0xff-c)*(0xff-k))`.
- the fill of a `Paletted` image by `DrawMask`: `fillByteRow`.
- `drawGlyphOver`, `drawGrayMaskOver`, `drawRGBAMaskOver`: **tried and deleted.** The products of the mask are of 16 bits that do not divide by 0xff (a mask of 8 bits makes `ma = ma|ma<<8`, but the alpha that `a` is made of has no 8-bit form), so the version works on 32 bits with a division by 0xffff by shifts, four pixels of a vector for each channel; it was 0.4 to 0.7 times as fast as Go's loop through gcc and 0.6 to 0.97 through clang and the native backend, at every size (`docs/SIMD.md`). Go's loops stay, and the vector versions are not in the tree.
- `drawRGBA64ImageMaskOver`, `drawRGBA`: every pixel is read through the interface of the source (`RGBA64At`, `At`), a call that a vector cannot make; none.
- `drawPaletted`: the search of the nearest color in a palette is a loop over the colors for each pixel; a version with vectors over the colors was not written (QUESTIONS 411).
- `clip`, `processBackward`, `Draw`, `DrawMask`, `clamp`, `sqDiff`: a few numbers.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `draw_test.go` | 8 | 8 | |
| `clip_test.go` | 1 | 1 | |
| `bench_test.go` | 20 benchmarks | 20 | |
| `example_test.go` | 1 example (`ExampleDrawer_floydSteinberg`, without an output) | 1, compiled | |

All 9 tests, the 20 benchmarks and the example of Go are here. The changes that the conventions make to the test files: `TestPaletted` of Go draws `../testdata/video-001.png`, which `image/png` decodes (step 41.5, when the decoder came): its sources are the uniform image, the picture, and a gradient that the test makes; the images and colors that a test makes are memory of an arena that is `context.allocator` of the test (`useArena`), and a color that a test reads is read with `colorOf`; `slowerRGBA` and `slowestRGBA` have `At` with the allocator, `Set` through `color.ToRGBA`, and are made with `new` (Go's literal would be a variable of a function that returns); `vgradCr` makes its image with `image.NewYCbCr`; the maps of `TestPaletted` are slices of structs; `quick.CheckEqual` is given `&quick.Config{...}` from a variable.

Added: `varemara_test.vare` (6 tests): drawing leaves no block, for every destination, source and mask (`TestDrawLeavesNothing`), the edges of the rectangle of the destination and of the source (`TestDrawClipsAtTheEdges`), a `Paletted` fill with widths from 1 to 70 (`TestFillPalettedEdges`), a `Quantizer` of a program (`TestQuantizer`), `Op` as a `Drawer` (`TestOpIsADrawer`), and threads that draw from one source onto images of their own (`TestParallel`). `simd_test.vare` (14 tests): every row function against its loop at every length from 0 to 70 pixels with four kinds of content, a row over a source that is behind it in the same memory (`TestCopyOverRowOverlap`), every destination, source and alpha of 8 bits (`TestEveryByte`), `q16` for every number (`TestQ16`), and each fast path against Go's whole function on random images and rectangles with source points that are not zero, also on an image drawn from itself (`TestFastPathsAgainstGeneric`, `TestOverlappingCopyOver`), and every row function against its loop with the lengths, offsets and contents of `testing/simdtest` (`TestRowsPair`). `bench_simd_test.vare` has the 8 pairs of benchmarks. 29 tests in all: 9 of Go's and 20 of the port, and 36 benchmarks (the 20 of Go's and the 16 of the 8 pairs).

The eight scaling tests include the scaling portions of TestOps,
TestNegativeWeights, TestSrcMask, TestDstMask, TestDstMaskSameSizeCopy,
TestInterpClipCommute, TestSrcTranslationInvariance, TestRectDstMask
and TestScaleRGBA64ImageAllocations. They add prepared scaler reuse
and a uniform source with rectangular clipping. The 75.9-scale program
compares 96 cases against pinned Go results. To regenerate, remove
the deferred Free calls and change the draw import to
`golang.org/x/image/draw`, then run in reference/x-image. Each checksum
covers all six destination byte arrays in order.
