# `net/http/internal/ascii`, ported

Source: Go 1.27.3, `reference/go/src/net/http/internal/ascii/print.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Four functions for text that is ASCII only. All of the package is here.

`go run ./cmd/portcheck net/http/internal/ascii` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func ToLower(s string) (lower string, ok bool)` | `func ToLower(s string, a mem.Allocator = context.allocator) (lower string, ok bool)` | new memory |

## Left out

Nothing.

## Errors and their tags

None.

## Memory

`ToLower` allocates one string of `a`, which the caller frees with `strings.Free(lower, a)`. It allocates nothing when `ok` is false. The other functions allocate nothing.

## SIMD

| Function | What vectors would do |
|---|---|
| `EqualFold` | 16 or 32 bytes at once: small letters for both, then a comparison |
| `IsPrint` | a comparison with 0x20 and 0x7e |
| `Is` | the highest bit of each byte |

The texts are tokens of a few bytes in `net/http`, so the gain is small. Go has no assembly for them.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `print_test.go` | 2 | 2 | |

Two tests are of this port: `TestIs` and `TestToLower`. 4 tests in all.
