# `image/internal/imageutil`, ported

Source: Go 1.27.3, `reference/go/src/image/internal/imageutil` (`imageutil.go` and `impl.go`; `gen.go` is the program that writes `impl.go` and has `//go:build ignore`), BSD 3-Clause, see `third_party/go/LICENSE`.

`DrawYCbCr`, which draws a `YCbCr` image on an `RGBA` one, for the six subsampling ratios that `image` has. It is here, in step 41.4 of milestone M41 (the plan gives `image/internal` to step 41.5), because `image/draw` calls it; `image/jpeg` calls it too (step 41.5). All of Go's package is here.

`go run ./cmd/portcheck image/internal/imageutil` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func DrawYCbCr(dst *image.RGBA, r image.Rectangle, src *image.YCbCr, sp image.Point) (ok bool)` | the same | the rows are converted by `ycbcrRow` and `ycbcrRowHalf` (`impl_simd.vare`), 16 pixels at a time with vectors; Go's function, with a loop for each ratio, is `drawYCbCrGeneric` in `impl.vare`, which the tests and the benchmarks compare it with. Rows of fewer than 32 pixels, and every row without vectors (`-no-simd`), take that function; the vector part is `drawYCbCrRows`, so that the short rows pay for a call and not for a large frame |

## Left out

| What | Why |
|---|---|
| `gen.go` | a program of Go with `//go:build ignore`, which writes `impl.go` with a template for the four ratios; the file that it writes is here |

## Errors and their tags

None. `DrawYCbCr` reports with its result `false` that the ratio is not one of 444, 422, 420 and 440 (`411` and `410` among them), and then changes no pixel, as in Go.

## Memory

Nothing is allocated.

## SIMD

Go has no assembly for this package.

**Measured** (`docs/SIMD.md`, the least of 3 runs of 300ms, as fast as Go's loop, gcc / clang / native): `DrawYCbCr` 444 at 1024 and 65536 bytes of the destination row: 1.37 to 1.44 / 2.00 to 2.06 / 3.43 to 5.04; 420: 1.56 / 2.41 to 2.50 / 2.87 to 3.90. gcc's 444 is below the 1.5 of the rule, and it is the only one. A row of fewer than 32 pixels (8 and 64 bytes) takes Go's function through one more call: 0.66 to 0.91 / 0.80 to 0.97 / 0.93 to 1.00, a cost of 7 ns with gcc.

- `DrawYCbCr`: the conversion of a row of pixels, `ycbcrRow` (a Cb and a Cr for each pixel: 444 and 440) and `ycbcrRowHalf` (one for two pixels: 422 and 420), both through `convert16`: 16 pixels are widened from bytes to four vectors of four numbers of 32 bits, and each of R, G and B is `yy1 + 91881*cr1`, `yy1 - 22554*cb1 - 46802*cr1` and `yy1 + 116130*cb1` shifted right by 16 and cut to 0 and 255 (what Go's `if uint32(r)&0xff000000 == 0 { r >>= 16 } else { r = ^(r >> 31) }` makes of it), with `Max` and `Min`. The pairs of pixels of 422 and 420 are made by a `Permute` of 8 chroma bytes, from an even column of the source on; a source that starts at a column below 0 and the ratios 411 and 410 take Go's loops (the way that Go rounds `sx/2` toward 0 breaks the pairs). The numbers are in `docs/SIMD.md`.
- `drawYCbCrRows`: the function of the rows with vectors, called by `DrawYCbCr`.
- `ycbcrScalar`: the pixels that do not fill 16, one at a time, as Go's loop does.
- `pixels4`, `convert16`: the vector steps of the two rows.

## Tests

Go has no test for this package (`DrawYCbCr` is tested through `image/draw`'s `TestDraw`, which has a YCbCr source, and `image/jpeg`). Added, in `simd_test.vare` (3 tests): `DrawYCbCr` against `drawYCbCrGeneric` on 400 random sources and rectangles, of all six ratios, with a source that starts at a negative column and at 1000, and rows of 0 to 90 pixels (`TestDrawYCbCrAgainstGeneric`); every value of the three numbers of a row, in steps, and the extremes of each in every combination, against the scalar conversion (`TestEveryYCbCr`); `ycbcrRow` and `ycbcrRowHalf` against the scalar conversion with the lengths, offsets and contents of `testing/simdtest` (`TestRowsPair`). `bench_simd_test.vare` has the two pairs of benchmarks, for 444 and 420. The tests run under the tracking allocator.
