# `image/color`, ported

Source: Go 1.27.3, `reference/go/src/image/color` (`color.go`, `ycbcr.go`, and the tests `color_test.go` and `ycbcr_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The colors of the library of images: `Color` and `Model`, the colors `RGBA`, `RGBA64`, `NRGBA`, `NRGBA64`, `Alpha`, `Alpha16`, `Gray`, `Gray16`, `CMYK`, `YCbCr` and `NYCbCrA`, their models, `Palette`, and the conversions between RGB, YCbCr and CMYK. All of Go's package is here (step 41.4 of milestone M41); `image/color/palette` is its own package.

`go run ./cmd/portcheck image/color` prints nothing for this package.

## Changed

A `Color` is an interface, and an interface holds a pointer (SPEC §5.1): a function cannot return a color that is a value, since the copy that Go makes on the heap would be a variable of the function. A function that gives a color gives a pointer to a block of an allocator that the caller names last, and the caller gives it back with `Free`. Nothing else changes in what the colors are or in what a conversion gives.

| Go | Here | Why |
|---|---|---|
| `type Model interface { Convert(c Color) Color }` | `Convert(c Color, a mem.Allocator = context.allocator) Color` | the color is one block of `a`, a pointer to the color of the model's type (`*RGBA` for `RGBAModel`), also when `c` has that type already: the result is new memory in every case. `Free(c, a)` gives it back |
| `func ModelFunc(f func(Color) Color) Model` | `func ModelFunc(f func(c Color, a mem.Allocator) Color, a mem.Allocator = context.allocator) Model` | the model is one block of `a` (`FreeModel`), and `f` is given the allocator of the call of `Convert` |
| `func (p Palette) Convert(c Color) Color` | `Convert(c Color, a mem.Allocator = context.allocator) Color` | a copy of the color of the palette (`Copy`): the caller may free it |
| `var RGBAModel Model = ModelFunc(rgbaModel)` and the others | `var RGBAModel Model = &rgbaModelFunc` | the model is a pointer to a variable of the package (a function cannot return the address of its own literal, and a program that starts needs no code to make the models); `FreeModel` does nothing for it |
| | `func ToRGBA(c Color) RGBA`, `ToRGBA64`, `ToNRGBA`, `ToNRGBA64`, `ToAlpha`, `ToAlpha16`, `ToGray`, `ToGray16`, `ToYCbCr`, `ToNYCbCrA`, `ToCMYK` | not in Go: the conversion of each model without a block. Go's `Set` methods do `Model.Convert(c).(color.RGBA)`, which would take memory for nothing here; they call these. `Model.Convert` is `new(T, a)` and `*p = ToT(c)`. The conversion keeps a color of its own type as it is (`NRGBA` through `ToNRGBA`, not through the premultiplied color), also when the interface holds a pointer to one |
| | `func Copy(c Color, a mem.Allocator = context.allocator) Color`, `func Free(c Color, a mem.Allocator = context.allocator)`, `func FreeModel(m Model, a mem.Allocator = context.allocator)`, `func (p Palette) Free(a mem.Allocator = context.allocator)` | not in Go, where the collector frees. `Copy` makes a block of the type of `c` as a pointer (a color of another type becomes an `*RGBA64`); `Free` gives back a pointer to a color of the package (and calls the method `Free(a mem.Allocator)` of a color of a program that has one), and does nothing for nil and for a color that is a value in an interface, which lives in the function that put it there; `Palette.Free` gives back each color and the slice |
| `type Palette []Color` of values | the same type; a palette that a program fills with values in a function holds them as long as that function runs | `color.Palette{color.Black, color.White}` works in a function, and `palette.Plan9` and `palette.WebSafe` are data of the package. A palette that is kept holds pointers to blocks and is given back with `Free` |

The methods `RGBA()` of the colors take their receiver by value, as in Go; a pointer to a color is a `Color` too (its method set has them), which is what the library hands out.

## Left out

Nothing: every name of Go's package is here.

## Errors and their tags

None. No function of the package can fail.

## Memory

- `Model.Convert(c, a)` of each model, `ModelFunc`'s models, `Palette.Convert(c, a)` and `Copy(c, a)` allocate one block of `a`, a pointer to a color, which the caller gives back with `Free(c, a)`. `ModelFunc(f, a)` allocates the model, which `FreeModel(m, a)` gives back.
- `Palette.Free(a)` gives back the colors of the palette and its slice. It is for a palette made with `make(Palette, n, a)` whose colors are blocks of `a` (`Copy`, `new(T, a)`). The palettes of `image/color/palette` and a palette of a literal are never freed.
- `ToRGBA`, `ToRGBA64`, `ToNRGBA`, `ToNRGBA64`, `ToAlpha`, `ToAlpha16`, `ToGray`, `ToGray16`, `ToYCbCr`, `ToNYCbCrA`, `ToCMYK`, `Palette.Index`, `RGBToYCbCr`, `YCbCrToRGB`, `RGBToCMYK`, `CMYKToRGB` and the methods `RGBA()` do not allocate.

## SIMD

The package works on one color at a time: its loops are over the colors of a palette, and each step is a call of the method `RGBA()` of a color that is behind an interface, which a vector cannot make. The loops over pixels are in `image`, `image/draw` and `image/internal/imageutil`, which use these conversions. Each function, with its reason:

- `Palette.Index` and `Palette.Convert`: a loop over the colors of the palette, each a call through the interface; none. `draw.drawPaletted` has the batch version of the search (see `image/draw`).
- `Palette.Free`: a loop that gives each color back; none.
- `RGBToYCbCr`, `YCbCrToRGB`, `RGBToCMYK`, `CMYKToRGB` and the methods `RGBA()` of `YCbCr`, `NYCbCrA` and `CMYK`: the arithmetic of one pixel; none. The loops that use their formulas for a row are the ones with vectors in `image/draw` (`drawCMYK`) and `image/internal/imageutil` (`DrawYCbCr`).
- `ToRGBA` and the other conversions of a color: one color; none.
- `sqDiff`: one number.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `color_test.go` | 1 | 1 (`TestSqDiff`) | |
| `ycbcr_test.go` | 9, 4 benchmarks | 9, 4 benchmarks | |

All 10 tests and the 4 benchmarks of Go are here. The changes that the conventions make to the test files: `eq` returns the message of Go's error as a string (`""` for none), and `TestPalette` reads the color that `Convert` gives from a block (`asRGBA`) in place of `got != want` on interfaces.

Added, in `varemara_test.vare` (7 tests), under the tracking allocator: every model gives one block, also for a color of its type (`TestConvertAllocatesOneBlock`); `ToRGBA` and the others give what the models give and take no memory (`TestToFunctionsAgreeWithTheModels`); a color of the model's own type is kept as it is, through a value and through a pointer (`TestModelKeepsAColorOfItsType`); `Copy` and `Free` for each color of the package, for nil, for a value and for a color of a program that has a `Free` (`TestCopyAndFree`, `TestFreeCallsTheFreeOfAForeignColor`); `ModelFunc` and `FreeModel` (`TestModelFunc`); `Palette.Free`, `Palette.Convert` and the empty palette (`TestPaletteFree`). 17 tests in all: 10 of Go's and 7 of the port.
