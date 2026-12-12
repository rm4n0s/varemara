# `crypto/internal/tls12`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/tls12/tls12.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The pseudo-random function of TLS 1.2 and the extended master secret of RFC 7627, for `crypto/tls`.

## Constant time

There is no branch and no index on a secret. The work is HMAC over SHA-2, whose time depends on the lengths only.

## Changed

| Go | Here | Why |
|---|---|---|
| `func PRF[H hash.Hash](hash func() H, secret []byte, label string, seed []byte, keyLen int) []byte` | `func PRF(h crypto.Hash, secret []byte, label string, seed []byte, keyLen int, a mem.Allocator = context.allocator) []byte` | which hash a connection has is known when the program runs, and the hashes are values of different types here: a `switch` chooses the copy of the generic function. New memory |
| `func MasterSecret[H hash.Hash](hash func() H, ...) []byte` | `func MasterSecret(h crypto.Hash, ..., a) []byte` | the same |

- The hash is `crypto.SHA256` or `crypto.SHA384`, the two of TLS 1.2 that `crypto/tls` has. Every other is a panic.
- The label and the seed are written to the HMAC one after the other, without a slice for both.

## Left out

`cast.go`, the self-test of FIPS 140-3, whose value is a test here, and the service indicator.

## Memory

`PRF` and `MasterSecret` allocate their result, one block of `a`, which the caller frees with `free(b, a)`. The sums between are memory of `context.allocator` and are freed before the function returns. Free zeroes nothing, here as in Go: a program that minds overwrites what it frees.

## SIMD

None of its own: the hashes are the candidates.

## Tests

Go has no test in the package. `TestMasterSecret` has the value of `cast.go`, and `TestPRF` what Go's function gives for both hashes at eleven lengths.
