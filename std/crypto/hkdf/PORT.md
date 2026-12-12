# `crypto/hkdf`, ported

Source: Go 1.27.3, `reference/go/src/crypto/hkdf/hkdf.go` and the tests `hkdf_test.go` and `example_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The key derivation of RFC 5869. All of Go's package is here. The work is in `crypto/internal/hkdf`.

`go run ./cmd/portcheck crypto/hkdf` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `[H hash.Hash](h func() H, ...)` | `[H any, P interface{ *H; hash.Hash }](h func() H, ...)` | a hash is a value here, and its address has the methods; the call is written as in Go (`std/crypto/hmac/PORT.md`) |
| `Extract(...) ([]byte, error)` | `Extract(..., a mem.Allocator = context.allocator) []byte` | Go's error is for the modes of FIPS 140-3 |
| `Expand(...) ([]byte, error)`, `Key(...)` | `... cant KeyLengthTooLarge`, with an allocator | new memory |

## Left out

No exported name. The service indicator and the modes of FIPS 140-3 are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `hkdf: requested key length too large` | the tag `KeyLengthTooLarge` of `Expand` and of `Key` | `keyLength`, `limit` |

A negative length is a panic, as in Go: no slice has it.

## Memory

- `Extract`, `Expand` and `Key` return one block of `a`, freed with `free(key, a)`.
- The last block of the output is kept in memory of `context.allocator` while `Expand` runs, and the extracted key while `Key` runs. Both are freed before the functions return.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

Nothing here by itself: each block of the output needs the one before it. The hash is what counts.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `hkdf_test.go` | 3, 4 benchmarks | 2 | `TestFIPSServiceIndicator`; the benchmarks |
| `example_test.go` | 1 | 0 | it makes random keys and prints only whether they differ |
| `hkdf_wycheproof_test.go` | 1 | 0 | its vectors are read from a module that is not here |

The vectors are Go's, whole. Added in `varemara_test.vare`: the self-test of Go's inner package and `TestLengths` (keys of 0 to 99 bytes are starts of one another; no salt and an empty one are the same). See also `testdata/run/21.3-mac`.
