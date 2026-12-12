# `crypto/internal/ecdh`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/ecdh` (`ecdh.go`, the numbers of `cast.go` and the test `order_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

ECDH over the NIST curves, for `crypto/ecdh`. P-224 is here too, as in Go.

## Constant time

`isZero` and `isLess` look at every byte whatever it is. The result, a key that is refused, is no secret: no such key is used. The rest is in `crypto/internal/nistec`.

## Changed

- `PrivateKey` and `PublicKey` are values with room for the keys of P-521, where Go has slices. `Bytes` is a view of them, as in Go.
- `PrivateKey.Bytes` and `PublicKey.Bytes`: each is such a view, and does not allocate.
- The curves are variables, `&ecdh.P256`, and not functions: a variable is data. `Curve` has no function that makes a point, since every function that is called sets the whole point.
- The type parameter is the point, `nistec.P256Point`, and not a pointer to it: `Curve[H any]`.
- The two checks for another curve are one tag. Go also looks whether the key of the caller is the point at infinity; no key here can be one.

## Left out

The self-test, the pairwise consistency test and the service indicator of FIPS 140-3.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/ecdh: invalid private key` | the tag `InvalidPrivateKey` of `NewPrivateKey` | `size` |
| `crypto/ecdh: invalid public key` | the tag `InvalidPublicKey` of `NewPublicKey` | `size` |
| `crypto/ecdh: mismatched curves` | the tag `MismatchedCurves` of `ECDH` | `private`, `public`: the names of the curves |

`NewPublicKey` also fails as `SetBytes` of the point does, and `GenerateKey` as its reader does.

## Memory

- `ECDH(c, k, peer, a)` allocates the secret, one block of `a`, freed with `free(secret, a)`.
- `NewPrivateKey` and `GenerateKey` take the encoding of the public key from `context.allocator` and free it before they return.

## SIMD

None: see `crypto/internal/nistec`.

## Tests

`varemara_test.vare`: Go's `TestOrders` with the numbers of FIPS 186-3 (Go compares with `crypto/elliptic`), the known answer of the self-test, P-224, the tags, and `isLess`.
