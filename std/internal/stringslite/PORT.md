# `internal/stringslite`, ported

Source: Go 1.27.3, `reference/go/src/internal/stringslite` (`strings.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has ten functions of `strings` that need nothing but `internal/bytealg`: `HasPrefix`, `HasSuffix`, `IndexByte`, `Index`, `Cut`, `CutPrefix`, `CutSuffix`, `TrimPrefix`, `TrimSuffix` and `Clone`. Go has it so that packages which `strings` itself depends on (`os` among them) can use these; `strings` calls it for the same ten. All of it is here. It came with `strings` (step 11.12).

Only the packages of the library can import it (SPEC §4.1).

`go run ./cmd/portcheck internal/stringslite` prints nothing for this package: all 10 exported names of Go's package are here.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Clone(s string) string` | `func Clone(s string, a mem.Allocator = context.allocator) string` | new memory |
| `copy(b, s)` in `Clone` | `copy` from a slice over the bytes of `s` | `copy` does not take a string here |

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails.

## Memory

- `Clone(s, a)` allocates: the string is one block of `a`, which the caller frees with `strings.Free(s, a)`. The empty string is no memory.
- `Cut`, `CutPrefix` and `CutSuffix`: each of them does not allocate; the strings are parts of `s`.
- `TrimPrefix` does not allocate: the string is a part of `s`.
- `TrimSuffix` does not allocate: the string is a part of `s`.
- `HasPrefix`, `HasSuffix`, `IndexByte` and `Index` take no memory.

## SIMD

- `IndexByte` is `bytealg.IndexByteString`, where the vectors go (`std/internal/bytealg/PORT.md`).
- `Index` finds the first byte with `IndexByte` and compares the rest with `==`, and falls back to Rabin-Karp after too many false starts, because `bytealg.MaxLen` is 0 here. With vectors `bytealg.IndexString` compares the first and the last byte of the needle at 16 or 32 places at once, and `Index` takes its two faster paths (step 25.3).
- `HasPrefix` and `HasSuffix` are the `==` of two strings, which is the runtime's comparison of memory (step 25.2).
- `Clone` copies with `copy`, the runtime's `memmove`.

## Tests

Go's package has none: "Tests for these functions are in the strings package", and the tests of `std/strings` reach these functions the same way. Three tests are written for this port (`strings_test.vare`): `TestIndex` (with the case that falls back to Rabin-Karp), `TestParts` (the eight functions that return a part of a string or ask about one) and `TestClone` (one block, a copy, and none for the empty string).

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| (none) | 0 | | |
