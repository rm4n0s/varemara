# `net/http/internal/httpsfv`, ported

Source: Go 1.27.3, `reference/go/src/net/http/internal/httpsfv/httpsfv.go` (generated in Go from `golang.org/x/net/internal/httpsfv`), BSD 3-Clause, see `third_party/go/LICENSE`. The tests are those of the module `golang.org/x/net` v0.50.0 (`internal/httpsfv/httpsfv_test.go`); Go's tree has none.

The parser of HTTP Structured Field Values (RFC 9651): lists, inner lists, items, dictionaries, parameters, and the bare items (integer, decimal, string, token, byte sequence, boolean, date, display string). `net/http/internal/http2` reads the header `Priority` with it. All of the package is here.

`go run ./cmd/portcheck net/http/internal/httpsfv` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func ParseByteSequence(s string) (parsed []byte, ok bool)` | `func ParseByteSequence(s string, a mem.Allocator = context.allocator) (parsed []byte, ok bool)` | new memory: one block of `a`, `free(parsed, a)`; none for an empty sequence or a failure |
| `func ParseDisplayString(s string) (parsed string, ok bool)` | `func ParseDisplayString(s string, a mem.Allocator = context.allocator) (parsed string, ok bool)` | new memory: one block of `a`, `strings.Free(parsed, a)`; none for an empty string or a failure |
| `slices.Contains([]byte(...), b)` in `isTChar`, `consumeKey`, `consumeToken`, `consumeByteSequence`, `consumeDate`; `for _, ch := range []byte(s)` | comparisons with the bytes, `strings.IndexByte`, and loops over the index | a conversion `[]byte(s)` takes memory |

The function values that the parsers call (`f func(member, param string)` and the others) are called with parts of the input; they are good until the parser returns, as the input is.

## Left out

Nothing.

## Errors and their tags

None: a text that is not valid gives `ok` false, as in Go. No function of the package fails.

## Memory

- `ParseByteSequence` and `ParseDisplayString` allocate (above); `TestParseByteSequenceMemory` and `TestParseDisplayStringMemory` count the blocks of a tracking allocator.
- `ParseString` does not allocate: the string is a part of the input (the escapes are not undone, as in Go). `ParseToken` does not allocate: the token is the input. Every other function allocates nothing: the results are parts of the input.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `consumeString` | from 16 bytes after a first byte that is plain, `bytescan.QuotedRun` (the printable bytes but the quote and the backslash, 16 or 32 bytes at a time) passes the run (`TestConsumeStringSIMD`, `TestConsumeStringLong`; `docs/SIMD.md`, "`net/http/internal/httpsfv` (step 41.8)" has the numbers) |
| `consumeToken`, `consumeKey`, `consumeByteSequence`, `consumeDisplayString`, `consumeIntegerOrDecimal`, `countLeftWhitespace` | none: the values that HTTP/2 reads with them (the parameters of `Priority`: `u=3, i`) have a few bytes, and each of these loops chooses the class of a byte from several sets, which `bytescan` has no run for; the numbers of the string show that a run of 16 bytes pays from 64 |
| `ParseDisplayString`, `ParseByteSequence`, `decOctetHex` | none: a copy of the bytes that the first scan did not decode, one byte at a time; `strings.Bytes` is a copy |

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `httpsfv_test.go` (v0.50.0) | 24 | 24 | |

Own, in `varemara_test.vare` and `simd_test.vare`: the memory of the two functions that allocate, strings of every length around a block of vectors with the bytes that end a run at every place (`TestConsumeStringLong`), and the version with vectors against Go's loop (`TestConsumeStringSIMD`, `simdtest`); 3 and 1 benchmark pair.
