# `internal/httpguts`, ported

Source: Go 1.27.3, `reference/go/src/vendor/golang.org/x/net/http/httpguts` (`guts.go`, `httplex.go`), BSD 3-Clause, see `third_party/go/LICENSE`. It is a package that Go's standard library has in its `vendor` directory. Here only `net/http` imports it.

What is a valid name, value, host and trailer of a header. All of the package is here. `portcheck` does not know packages of the `vendor` directory, so it does not check this one.

## Changed

| Go | Here | Why |
|---|---|---|
| `func PunycodeHostPort(v string) (string, error)` | `func PunycodeHostPort(v string, a mem.Allocator = context.allocator) string cant` | the result is always new memory, also when the host is ASCII and nothing changes |

## Left out

Nothing.

## Errors and their tags

`PunycodeHostPort` passes on the tag `InvalidLabel` of `idna.ToASCII`.

## Memory

`PunycodeHostPort` allocates one string, freed with `strings.Free(s, a)`. `ValidTrailerHeader` takes the name in its canonical form from `context.allocator` and frees it before it returns. The other functions allocate nothing.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `ValidHeaderFieldValue` | from 64 bytes on, the blocks of 16 at the start with no control character are passed at once (`simd.vare`, step 25.10); Go's loop reads the rest. `simd_test.vare` compares the two; the numbers are in `docs/SIMD.md` |
| `ValidHeaderFieldName`, `ValidHostHeader` | none: a name of a header or of a host is shorter than the 64 bytes from which a version has to pay |

`net/http` calls them for every line of a header that it writes.

## Tests

Go's copy in the `vendor` directory comes without its tests. They are from the module `golang.org/x/net` v0.62.0, which has the same licence.

| File of the module | Tests there | Ported | Left out |
|---|---|---|---|
| `http/httpguts/httplex_test.go` | 4, 2 benchmarks | 4 | the benchmarks (`varemara test` has none yet) |

Four tests are of this port: `TestPunycodeHostPortErrors`, `TestValidHeaderFieldValue`, `TestValidHostHeader` and `TestValidTrailerHeader`. 9 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`).
