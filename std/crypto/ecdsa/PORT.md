# `crypto/ecdsa`, ported

Source: Go 1.27.3, `reference/go/src/crypto/ecdsa` (`ecdsa.go`, `ecdsa_legacy.go` and the tests that the table at the end names), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Signatures with keys of the curves P-224, P-256, P-384 and P-521: random ("hedged") ones and the deterministic ones of RFC 6979, in ASN.1 form or as two numbers. All of Go's functions and types are here, for these four curves. The work is done in `crypto/internal/ecdsa`.

`go run ./cmd/portcheck crypto/ecdsa` prints nothing for this package.

	key := try ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	digest := sha256.Sum256(message)
	sig := try ecdsa.SignASN1(rand.Reader, &key, digest[:])
	defer free(sig)
	ok := ecdsa.VerifyASN1(&key.PublicKey, digest[:], sig)

## Constant time

What Go's package comment says holds for the source. The scalar of a private key is bytes here, and never a number of `math/big`. `Equal` and the check of a key compare in constant time. See the `PORT.md` of `crypto/internal/ecdsa`, `crypto/internal/nistec` and `crypto/internal/bigmod` for what is promised and what is not. `VerifyASN1` and `Verify` are not constant in time and have no secret.

## Changed

| Go | Here | Why |
|---|---|---|
| `PublicKey{elliptic.Curve; X, Y *big.Int}` | `PublicKey{elliptic.Curve}` with the encoding of the point in an unexported field | a value without memory of its own, 176 bytes. `Curve` is embedded as in Go (step 38.4), so `pub.Params()` is the method of the curve |
| `PrivateKey{PublicKey; D *big.Int}` | `PrivateKey{PublicKey}` with the bytes of the scalar in an unexported field | the same, 416 bytes. `PublicKey` is embedded as in Go (step 38.4): `priv.Curve` and `priv.Params()` are those of the public key; `priv.PublicKey.Curve` of an earlier version builds as it was |
| `GenerateKey(c elliptic.Curve, r io.Reader) (*PrivateKey, error)`, `ParseRawPrivateKey`, `ParseUncompressedPublicKey` | `PrivateKey cant`, `PublicKey cant` | a value; the address of the variable is a `crypto.Signer` |
| `SignASN1(...) ([]byte, error)`, `PrivateKey.Sign`, `PrivateKey.Bytes`, `PublicKey.Bytes` | `[]byte cant` with `a mem.Allocator = context.allocator` | new memory |
| `Sign(rand, priv, hash) (r, s *big.Int, err error)` | `Sign(rand, priv, hash, a) (r, s big.Int) cant` | the same; each number has its `Free` |
| `ECDH() (*ecdh.PublicKey, error)`, `ECDH() (*ecdh.PrivateKey, error)` | `ecdh.PublicKey cant`, `ecdh.PrivateKey cant` | the keys of `crypto/ecdh` are values |

- **The fields `X`, `Y` and `D` are not there.** Go has deprecated them: a changed number gives a key that is none, and `math/big` is not constant in time. A key is made and written with `ParseUncompressedPublicKey`, `ParseRawPrivateKey` and `Bytes`, which Go recommends too. So every key is a right one but for the zero value and for one whose field `Curve` or `PublicKey` a program has changed; these are refused with the tag `NoKey`, and nothing verifies with them.
- **The curves are the four of `crypto/elliptic`.** Go goes on to calculate with `math/big` for a curve that a program has made itself, which is deprecated (`generateLegacy`, `signLegacy`, `verifyLegacy`).
- **`GenerateKey`, `SignASN1`, `Sign` and `PrivateKey.Sign` do not read the reader that they are given**, as in Go since 1.26: the bytes are those of the system. Go reads it with `GODEBUG=cryptocustomrand=1`; there is no `GODEBUG` here. To `PrivateKey.Sign`, a reader that is nil still asks for a deterministic signature, as in Go. The tests of Go that need fixed bytes set the reader of the tests, `SetTestingReader` of `crypto/internal/rand`, which `testing/cryptotest.SetGlobalRandom` of Go calls (`TestKeyGenerationVectors`, `TestNonceSafety`). (Until the review of M21 the reader was read.)
- A program that uses the package has the code of all four curves, since the curve of a key is known when it runs.

## Left out

No exported function or type, and ten methods. `PublicKey.Add`, `PublicKey.Double`, `PublicKey.IsOnCurve`, `PublicKey.ScalarBaseMult`, `PublicKey.ScalarMult`, `PrivateKey.Add`, `PrivateKey.Double`, `PrivateKey.IsOnCurve`, `PrivateKey.ScalarBaseMult` and `PrivateKey.ScalarMult`: Go's keys have them through the embedded `elliptic.Curve`, whose interface has them, deprecated, and the `Curve` of this port has `Params` only (`crypto/elliptic`). `boring.go`, `notboring.go`, the checks of the mode FIPS 140-only, and the cache of checked keys, which saves Go the reading of `X`, `Y` and `D`.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `curve not supported by ...`, `unsupported curve by crypto/ecdh` | the tag `UnsupportedCurve` of `GenerateKey`, `ParseRawPrivateKey`, `ParseUncompressedPublicKey`, `PublicKey.ECDH`, `PrivateKey.ECDH` | |
| `invalid uncompressed public key`, and what the package below says about a point | the tag `InvalidPublicKey` of `ParseUncompressedPublicKey` | `size`, `reason` |
| `invalid private key length`, `private key is zero`, `input overflows the modulus` | the tag `InvalidPrivateKey` of `ParseRawPrivateKey` | `size` |
| `hash cannot be empty` | the tag `EmptyHash` of `sign`, which `SignASN1`, `Sign` and `PrivateKey.Sign` call | |
| `negative coordinate`, `private key scalar too large` and the like | the tag `NoKey` of `sign`, `PublicKey.Bytes`, `PrivateKey.Bytes`, `PublicKey.ECDH`, `PrivateKey.ECDH` | |
| `Sign must be called with a hash, not with crypto.Hash(0)` | the tag `NotHashed` of `PrivateKey.Sign` | |
| `hash length does not match hash function` | the tag `WrongHashLength` of `PrivateKey.Sign` | `size`, `want` |
| `Sign called with nil random and nil opts` | the tag `NoOptions` of `PrivateKey.Sign` | |
| `requested hash function unavailable` | the tag `HashUnavailable` of `PrivateKey.Sign` | `hash` |

No reader is read, so none of its errors is passed on. `VerifyASN1` and `Verify` return a bool, as in Go.

## Memory

- `PublicKey` and `PrivateKey` have no memory of their own and need no `Free`. An assignment is a copy. `PrivateKey.Public` is a pointer into the key.
- `SignASN1`, `PrivateKey.Sign`, `PublicKey.Bytes` and `PrivateKey.Bytes` allocate one block of `a`, freed with `free(b, a)`. `Sign` allocates the words of two numbers from `a`, freed with `r.Free()` and `s.Free()`.
- What a function needs while it runs is memory of `context.allocator` and is freed before it returns. Only an error about a hash function has its name from `context.temp`.

Nothing is overwritten before it is freed, here as in Go.

## SIMD

Nothing of its own: see `crypto/internal/nistec`. Under load, natively and through clang in a release: a signature with P-256 takes 1.4 and 0.12 ms, with P-384 5.7 and 0.6, with P-521 15 and 1.7; a verification 5.6 and 0.5 ms, 21 and 2.1, 59 and 6.2.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ecdsa_test.go` | 19, 3 benchmarks | 19 | the benchmarks; the case of a curve without its own code (`P256/Generic`) |
| `equal_test.go` | 1 | 1 | the way through `crypto/x509`, which reads keys and does not write them |
| `ecdsa_wycheproof_test.go` | 1 | 0 | its vectors are read from a module that is not here |
| `example_test.go` | 1 example | | `varemara test` has no example tests |

- **`TestVectors`** reads NIST's file as Go has it, 300 signatures. Of the 150 with P-384 and P-521 it takes every eighth, since they need ten seconds natively. With `allVectors` it takes all; that was run once, in a release.
- `TestKeyGenerationVectors` compares the scalar and the point with the ones in the PKCS #8 form of Go's file. `TestInvalidPublicKeys` and `TestInvalidPrivateKeys` have no keys with wrong numbers in their fields, and refuse the same bytes.

Added in `varemara_test.vare`: `TestErrors`, `TestNoKey`, `TestEncodings` (what is no DER, or another encoding of the same numbers), `TestMemory`, `TestReaderIsIgnored` and `TestEmbeddedFields` (step 38.4: the curve and `Params` of a key, through the embedded `elliptic.Curve` and `PublicKey`).

`testdata/run/21.9-ecdsa` prints keys and deterministic signatures with the twelve hashes, and what a verification says of random ones, the same as the same program prints in Go. Beyond the tests, 1000 keys went each way between this package and Go's, 250 for each curve, with a random signature, a deterministic one and hashes of 1 to 70 bytes: each side verified the other's signatures, made the deterministic ones again with equal bytes, and refused the same 32000 signatures with one bit changed.
