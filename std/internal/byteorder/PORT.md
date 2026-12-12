# `internal/byteorder`, ported

Source: Go 1.27.3, `reference/go/src/internal/byteorder` (`byteorder.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Numbers of 16, 32 and 64 bits from and to bytes, in both orders. Go has it for the packages that cannot import `encoding/binary`, the hashes and `crypto` among them. All of it is here. It came with `hash` (step 11.24).

Only the packages of the library can import it (SPEC §4.1).

`go run ./cmd/portcheck internal/byteorder` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func LEAppendUint16(b []byte, v uint16) []byte`, and the five others with `Append` | `func LEAppendUint16(b [dynamic]byte, v uint16) [dynamic]byte` | it appends, and only a dynamic array grows |

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails. A slice that is too short is a panic, as in Go.

## Memory

The functions with `Append` grow the array that they are given, through its allocator. The others take no memory.

## SIMD

No function of the package is a loop. The C compiler makes one load or store, with a swap of the bytes where needed, of each.

## Tests

Go's package has none. `varemara_test.vare` has 3 tests, written for this port: `TestLE` and `TestBE` (the nine functions of each order) and `TestAppendNil`.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| (none) | 0 | | |
