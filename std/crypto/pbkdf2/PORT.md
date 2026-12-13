# `crypto/pbkdf2`, ported

Source: Go 1.27.3, `reference/go/src/crypto/pbkdf2/pbkdf2.go`, `reference/go/src/crypto/internal/fips140/pbkdf2/pbkdf2.go` and the test `pbkdf2_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The key derivation of RFC 8018 from a password. All of Go's package is here.

`go run ./cmd/portcheck crypto/pbkdf2` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `Key[Hash hash.Hash](h func() Hash, password string, ...) ([]byte, error)` | `Key[H any, P interface{ *H; hash.Hash }](h func() H, password string, ..., a mem.Allocator = context.allocator) []byte cant InvalidKeyLength, KeyLengthTooLarge` | a hash is a value here, and its address has the methods; the call is written as in Go (`std/crypto/hmac/PORT.md`). The key is new memory |

- **One package for Go's two.** The inner one has the same function without the check for the modes of FIPS 140-3.
- The key is made as long as it is asked for. Go makes whole blocks and returns the start of them.

## Left out

No exported name. The service indicator and the modes of FIPS 140-3 are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `pbkdf2: keyLength must be larger than 0` | the tag `InvalidKeyLength` of `Key` | `keyLength` |
| `pbkdf2: keyLength too long` | the tag `KeyLengthTooLarge` of `Key` | `keyLength` |

## Memory

- `Key` returns one block of `a`, freed with `free(key, a)`.
- It takes two small blocks of `context.allocator` for the sums, and frees them before it returns. The loop over the iterations allocates nothing.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

- `Key`: the blocks of the key are independent of each other, so a key that is longer than its hash can be made with vectors, one lane for each block: 4 (SSE) or 8 (AVX2) SHA-256 at once. A key of one block, the usual case, is one chain and gains only from the SHA instructions (`std/crypto/sha256/PORT.md`).
- `T[x] ^= U[x]`: 16 or 32 bytes at once. It is small beside the hashes.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `pbkdf2_test.go` | 5, 2 benchmarks | 4 | `TestPBKDF2ServiceIndicator`; the benchmarks |
| `pbkdf2_wycheproof_test.go` | 1 | 0 | its vectors are read from a module that is not here |

The vectors are Go's, whole. Added in `varemara_test.vare`: the self-test of Go's inner package, for every length of the key. See also `testdata/run/21.3-mac`.
