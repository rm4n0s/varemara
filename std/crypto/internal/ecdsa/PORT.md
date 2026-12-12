# `crypto/internal/ecdsa`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/ecdsa` (`ecdsa.go`, `hmacdrbg.go`, `ecdsa_noasm.go`, the numbers of `cast.go` and the test `ecdsa_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

ECDSA over the NIST curves, for `crypto/ecdsa`: keys, signatures with a hedged and with a deterministic nonce (RFC 6979), and the HMAC_DRBG that makes the nonces.

## Constant time

The numbers of a signature are in `crypto/internal/bigmod`, the points in `crypto/internal/nistec`: see there. What is new here and works with a secret is `rightShift`, the HMAC_DRBG and `inverse`, whose loops end by lengths. `P256OrdInverse` and `Exp` with a public exponent take the same steps for every number.

What can be seen from outside, as in Go: that a candidate for a nonce or a key was refused, which says nothing about the one that is taken. `Verify` is not constant in time and has no secret.

## Changed

- `PrivateKey` and `PublicKey` are values with room for the keys of P-521, where Go has slices. `Bytes` is a view of them, as in Go.
- `PrivateKey.Bytes` and `PublicKey.Bytes`: each is such a view, and does not allocate. `PublicKey.Curve` returns the name of the curve; Go has no such method.
- `Signature` is a value with the bytes in it, and has the methods `R` and `S` where Go has fields. `Verify` takes the two slices: what a program has read is a view of its bytes.
- The curves are variables, `&ecdsa.P256`, and not functions: a variable is data. The order is made a modulus at every operation, 12 µs of the 1.4 ms of a signature with P-256, where Go keeps it for the whole run: nothing here holds memory between two calls. N - 2 is written out and compared by `TestOrders`.
- The type parameter is the point, `nistec.P256Point`, and not a pointer to it. P-256 has its own inverse by its name, where Go has a field with the function.
- **`Sign` and `SignDeterministic` take a `hash.Hash`**, and are not generic over the hash: `crypto.Hash` gives one when the program runs, also one that a program has registered. The HMAC for it is the type `mac` of this package, since `crypto/hmac` needs a type that can be copied. `TestHMAC` compares the two.
- The personalization string is a list of parts with a flag, where Go has an interface with two types.
- `rightShift` changes its argument, where Go returns a copy; `hashToNat` makes the copy.
- A signature with r = 0 or s = 0, and a failure of `ScalarBaseMult` for a number of the right size, are a panic as other internal errors are: a hash would have to be found that gives them.

## Left out

The self-tests as such, the pairwise consistency test of a new key and the service indicator of FIPS 140-3; `ecdsa_s390x.go`.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `invalid private key length` | the tag `InvalidPrivateKeyLength` of `NewPrivateKey` | `size`, `want` |
| `private key is zero` | the tag `ZeroPrivateKey` of `NewPrivateKey` | |
| `invalid public key encoding` | the tag `InvalidPublicKeyEncoding` of `NewPublicKey` | `size` |
| `private key does not match curve`, `public key does not match curve` | the tag `MismatchedCurves` of `Sign`, `SignDeterministic` and `Verify` | |
| `hash cannot be empty` | the tag `EmptyHash` of the same three | |
| `invalid signature: r is zero`, `invalid signature: s is zero` | the tags `ZeroR` and `ZeroS` of `Verify` | |
| `signature did not verify` | the tag `Verification` of `Verify` | |

A number that is not below the order is the `OverflowsModulus` of `bigmod`, and a wrong point an error of `nistec`.

## Memory

- Keys and signatures are values without memory of their own.
- `newDRBG` and `TestingOnlyNewDRBG` take two blocks of `context.allocator`, which `Free` gives back. They keep the hash that they are given and do not free it.
- What the other functions need while they run is memory of `context.allocator` and is freed before they return. The numbers and the bytes of a key and of a nonce are not overwritten first, as in Go.

## SIMD

Nothing of its own: see `crypto/internal/nistec` and `crypto/internal/bigmod`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ecdsa_test.go` | 2 | 2 | |
| `cast.go` | 2 self-tests | 2, `TestKnownAnswers` | |

Added in `varemara_test.vare`: `TestHMAC`, `TestOrders`, `TestInfinity`, and every tag by its route.
