# `crypto/ecdh`, ported

Source: Go 1.27.3, `reference/go/src/crypto/ecdh` (`ecdh.go`, `nist.go`, `x25519.go` and the test `ecdh_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Elliptic Curve Diffie-Hellman over P-256, P-384, P-521 and Curve25519. All of Go's package is here. The work is done in `crypto/internal/ecdh` with `crypto/internal/nistec`, and for X25519 in `crypto/internal/edwards25519/field`.

`go run ./cmd/portcheck crypto/ecdh` prints nothing for this package.

	key := try ecdh.X25519().GenerateKey(rand.Reader)
	peer := try ecdh.X25519().NewPublicKey(bytesOfThePeer)
	secret := try key.ECDH(&peer)
	defer free(secret)

## Constant time

Nothing here branches on a secret, and no secret is an index: see the PORT.md of the packages below. The fallback `x25519ScalarMultGeneric` goes through all 255 bits with `Element.Swap`. What can be seen from outside is whether a private key was refused, and whether a secret of X25519 is zero, which the other side knows.

## Linux amd64

The source of the two X25519 routines is AWS-LC 5.16.0, s2n-bignum
`x86_att/curve25519/curve25519_x25519{,base}.S` under ISC. See
`NOTICE` and `third_party/s2n-bignum/LICENSE`. The built-in assembler
reads the expanded System V instructions and the 48,576 bytes of
read-only constants as text. No external object or library is used.

On CPUs with ADX and BMI2, key generation uses the fixed base routine,
which scans table entries with conditional moves. Agreement with a
peer always uses the variable point routine. Both receive raw byte
arrays. The existing all-zero check remains in `ecdh`. All other
targets retain the ladder. `TestX25519Dispatch` compares both operations
with the ladder, including with BMI2 hidden. The port has no independent audit.

## Changed

| Go | Here | Why |
|---|---|---|
| `GenerateKey`, `NewPrivateKey` and `NewPublicKey` of `Curve` return `(*PrivateKey, error)` or `(*PublicKey, error)` | `PrivateKey cant`, `PublicKey cant` | a key is a value without memory of its own, 496 and 208 bytes. A copy is the same key |
| `func (k *PublicKey) Bytes() []byte`, `func (k *PrivateKey) Bytes() []byte` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (k *PrivateKey) ECDH(remote *PublicKey) ([]byte, error)` | `func (k *PrivateKey) ECDH(remote *PublicKey, a mem.Allocator = context.allocator) []byte cant MismatchedCurves, LowOrderPoint` | the same, and errors. `KeyExchanger` has this method too |

- **`GenerateKey(rand)` does not read `rand`**, as in Go since 1.26: the bytes are those of the system, so that a reader that is not random cannot decide a key. Go reads it with `GODEBUG=cryptocustomrand=1`; there is no `GODEBUG` here. A test that needs fixed keys sets the reader of the tests, `SetTestingReader` of `crypto/internal/rand`, which `testing/cryptotest.SetGlobalRandom` of Go calls. (Until the review of M21 the reader was read.)
- **`PublicKey()` and `Public()` return a pointer into the private key**, so it is good as long as the variable of the private key is. `Equal` takes a pointer, as in Go.
- **`nistCurve` is a generic type over the type of the points**, where Go has a struct of functions: a variable with function values is filled when the program starts, and then every program that imports the package has all three curves. Here the curves are data, and a program that names `P256()` only has no code of the others (Go's `TestLinker`, here `TestOneCurve` in `internal/lower`).
- The unexported method `ecdh` of `Curve` returns whether there is a secret, and `PrivateKey.ECDH` makes the error, so that a program can name its tag.
- The service indicator, `boring` and the mode FIPS 140-only are not ported, as the plan says.

## Left out

No exported name.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/ecdh: invalid private key`, `invalid private key size` | the tag `InvalidPrivateKey` of `Curve.NewPrivateKey` | `curve`, `size` |
| `crypto/ecdh: invalid public key`, `P256 point not on curve`, `invalid P256Element encoding` and the like | the tag `InvalidPublicKey` of `Curve.NewPublicKey` | `curve`, `size`, `reason` (the message of the package below) |
| `crypto/ecdh: private key and public key curves do not match` | the tag `MismatchedCurves` of `PrivateKey.ECDH` and of `KeyExchanger.ECDH` | |
| `crypto/ecdh: bad X25519 remote ECDH input: low order point` | the tag `LowOrderPoint` of `PrivateKey.ECDH` and of `KeyExchanger.ECDH` | |

`GenerateKey` has `cant` as the other functions of `Curve`, and does not fail: a system that gives no random bytes is a panic. The tags of the packages below are in `internal` packages, which a program cannot name, so `NewPrivateKey` and `NewPublicKey` fail with their own and say the reason.

## Memory

- `PrivateKey` and `PublicKey` are values without memory of their own.
- `PublicKey.Bytes(a)`, `PrivateKey.Bytes(a)` and `PrivateKey.ECDH(remote, a)` allocate one block of `a`, freed with `free(b, a)`.
- `GenerateKey` and `NewPrivateKey` of a NIST curve take 65 to 133 bytes of `context.allocator` for the encoding of the public key and give them back before they return.

Free zeroes nothing, here as in Go: a program that minds what a key leaves in memory overwrites the variable.

## SIMD

The new routines use scalar integer operations. For the portable field arithmetic, see `std/crypto/internal/nistec/PORT.md` and `std/crypto/internal/edwards25519/field/PORT.md`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ecdh_test.go` | 9, 1 benchmark | 8 | the benchmark; `TestLinker`, which is `TestOneCurve` in `internal/lower/static_test.go` with the program `testdata/run/21.7-one-curve` |
| `ecdh_wycheproof_test.go` | 3 | 0 | its vectors are read from a module that is not here |

The vectors are Go's, whole. Added: `TestInterfaces`, and in `varemara_test.vare` the tags by their routes, the iterated test of RFC 7748 and the memory. `testdata/run/21.7-ecdh` prints keys and secrets over the four curves, the same as the same program prints in Go. The same comparison with 2000 exchanges for each curve was made once.

Speed on a busy machine, one scalar multiplication natively and with clang in a release: P-256 7 ms and 0.7 ms (with the generator 1.2 and 0.14), P-384 27 and 2.7, P-521 84 and 12, X25519 4 and 0.5.
