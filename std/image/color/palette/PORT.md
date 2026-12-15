# `image/color/palette`, ported

Source: Go 1.27.3, `reference/go/src/image/color/palette` (`palette.go` and `generate.go`; `gen.go` is the program that writes `palette.go` and has `//go:build ignore`), BSD 3-Clause, see `third_party/go/LICENSE`.

The two standard palettes, `Plan9` (256 colors) and `WebSafe` (216 colors). All of Go's package is here (step 41.4 of milestone M41).

`go run ./cmd/portcheck image/color/palette` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `var Plan9 = []color.Color{color.RGBA{...}, ...}` | the same | each element is a value in an interface, in a hidden variable of the package, which lives as long as the program (SPEC §5.1); a program never frees a palette of the package |
| `//go:generate go run gen.go -output palette.go` in `generate.go` | the line is left out of `generate.vare`, whose package comment stays | `gen.go` is a program of Go (`go/format`) that writes `palette.go`; `palette.vare` is Go's output, as it is |

## Left out

| What | Why |
|---|---|
| `gen.go` | a program of Go with `//go:build ignore`, which writes `palette.go`; the file that it writes is here |

## Errors and their tags

None.

## Memory

Nothing is allocated: the palettes are data of the program. A program that keeps a copy of one makes its colors with `color.Copy` and gives them back with `color.Palette.Free`.

## SIMD

Nothing here is a loop: the package is two tables.

## Tests

Go has no test for this package. Added, in `varemara_test.vare` (5 tests): the sizes, the cube of `WebSafe` (every channel is one of six levels, in order), the alpha of `Plan9` and its first and last colors, the nearest color of each color of both palettes is itself (`color.Palette.Index`), and `Copy` and `Free` of a palette that is made from one of them, under the tracking allocator.
