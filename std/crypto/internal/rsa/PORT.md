# `crypto/internal/rsa`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/rsa` (`rsa.go`, `keygen.go`, `pkcs1v15.go`, `pkcs1v22.go`, `cast.go`, the tests `keygen_test.go`, `pkcs1v15_test.go`, `pkcs1v22_test.go` and the files under `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The work of `crypto/rsa`: keys as numbers of `crypto/internal/bigmod`, PKCS #1 v1.5 and PSS signatures, OAEP, the bare operations for PKCS #1 v1.5 encryption, the checks of a key, and the generation of keys. It does not look at the size of a key.

## Constant time

The operations with a private key (`DecryptOAEP`, `DecryptWithCheck`, `DecryptWithoutCheck`, `SignPKCS1v15`, `SignPSS`) depend on the sizes of the numbers only, as in Go: the exponentiation is `bigmod.Nat.Exp`, and the padding of OAEP is looked at from end to end, with masks. Whether there is a plaintext, and its length, are no secrets afterwards. `checkPrivateKey` tells the sizes of |p - q| and of d, as Go's comments say.

The generation of keys is not constant in time, as in Go: how many candidates are refused, and the steps of the GCD and of the inverse depend on the primes. Verification and encryption work with public numbers.

**An error does not say why.** `Decryption` and `Verification` are made in one place of each function that gives them, with no metadata, so that their route, their trace and their message are the same for every reason. The functions below them return a bool, not an error. `TestDecryption` and `TestVerification` compare the traces.

## Changed

| Go | Here | Why |
|---|---|---|
| `PublicKey{N *bigmod.Modulus; E int}` | `PublicKey{N bigmod.Modulus; E int}` with `Free()` | it owns its modulus |
| `NewPrivateKey`, `NewPrivateKeyWithPrecomputation`, `NewPrivateKeyWithoutCRT`, `GenerateKey` return `(*PrivateKey, error)` | `PrivateKey cant`, with `a` | a value that owns all of its numbers, with `Free()` |
| `func (priv *PrivateKey) Export() (N []byte, e int, d, P, Q, dP, dQ, qInv []byte)` | `func (priv *PrivateKey) Export(a mem.Allocator = context.allocator) Parameters` | seven blocks, which one `Free` gives back |
| `Encrypt`, `DecryptWithCheck`, `DecryptWithoutCheck`, `SignPKCS1v15`, `SignPSS`, `EncryptOAEP`, `DecryptOAEP` return `([]byte, error)` | `[]byte cant`, with `a` | new memory |
| `VerifyPKCS1v15`, `VerifyPSS`, `VerifyPSSWithSaltLength` return `error` | `cant Verification` | SPEC §17.1 |
| `hashPrefixes` is a map | a sorted array and `lookupPrefix` | a table that is data |

- `GenerateKey` reads the primes from its reader, and the bases of the Miller-Rabin test from `crypto/internal/rand`, as in Go. So the vectors of c2sp.org/det-keygen hold.
- `generate` is the body of Go's loop in `GenerateKey`, so that what a try has taken is freed before the next.
- **The internal errors of `GenerateKey` and `totient`** that a right calculation cannot give (`modulus size incorrect`, `e*d != 1 mod λ(N)`, `gcd(a, b) is even`, `b is not divisible by gcd(a, b)`) are panics with Go's texts. So is `inconsistent length` of `emsaPSSVerify`.
- `emsaPSSVerify` refuses a message that has room for the hash and one byte. Go panics there (an index out of range) when the length of the salt is not known. Only a key of 264 bits with SHA-256, or the like, gets there (`TestShortEM`).
- `TestingOnlySmallKeys` stands for `GODEBUG=rsa1024min=0`, for `crypto/rsa` and for the tests of packages above it.

## Left out

- `largeexponent.go`, which Go has only for the test suite ACVP of NIST: `TestingOnlyLargeExponentPublicKey`, `TestingOnlyLargeExponentPublicKey.Size`, `TestingOnlyLargeExponentPrivateKey`, `TestingOnlyLargeExponentPrivateKey.Size`, `TestingOnlyNewLargeExponentPrivateKeyWithPrecomputation`, `TestingOnlyLargeExponentEncryptOAEP`, `TestingOnlyLargeExponentDecryptOAEP`, `TestingOnlyLargeExponentVerifyPKCS1v15` and `TestingOnlyLargeExponentVerifyPSS`.
- The service indicator (`fipsApproved`, `checkApprovedHash`, `checkApprovedHashName`) and the self-tests of FIPS 140-3, as the plan says. The self-test of `cast.go` is the test `TestKnownAnswer`. The check of a new key by signing once with it is a self-test too.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrMessageTooLong` | the tag `MessageTooLong` of `SignPKCS1v15`, `SignPSS`, `PSSMaxSaltLength`, `EncryptOAEP` | |
| `ErrDecryption` | the tag `Decryption` of `DecryptOAEP`, `DecryptWithCheck`, `DecryptWithoutCheck`, `SignPKCS1v15`, `SignPSS` | |
| `ErrVerification` | the tag `Verification` of `VerifyPKCS1v15`, `VerifyPSS`, `VerifyPSSWithSaltLength` | |
| `missing public modulus`, `public modulus is even`, `public exponent too small or negative`, `public exponent is even`, `public exponent too large` | the tags `MissingModulus`, `EvenModulus`, `ExponentTooSmall`, `EvenExponent`, `ExponentTooLarge` of `checkPublicKey` | `e` for the last three |
| `invalid prime`, `p * q != n`, `invalid CRT exponent`, `invalid CRT coefficient`, `d does not match dP` and `dQ`, `\|p - q\| too small` and `p == q`, `d too small` | the tags `InvalidPrime`, `WrongProduct`, `InvalidCRTExponent`, `InvalidCRTCoefficient`, `ExponentMismatch`, `PrimesTooClose`, `PrivateExponentTooSmall` of `checkPrivateKey` | |
| `p is even` | the tag `EvenPrime` of `PrivateKey.precompute` | |
| `unsupported hash function`, `hashed message length does not match hash function` | the tags `UnsupportedHash`, `WrongHashLength` of `pkcs1v15ConstructEM` | `hash`, `size` |
| `input must be hashed with given hash` | the tag `WrongHashLength` of `emsaPSSEncode` | `size`, `want` |
| `salt length cannot be negative` | the tag `NegativeSaltLength` of `SignPSS` and of `VerifyPSSWithSaltLength` | |
| `key too small` | the tag `KeyTooSmall` of `GenerateKey` | `bits` |
| `generated p == q, random source is broken` | the tag `EqualPrimes` of `PrivateKey.generate` | |
| `prime size must be at least 16 bits` | the tag `PrimeTooSmall` of `randomPrime` | `bits` |
| `p and q must be 7 mod 8`, `errDivisorTooLarge` | the tags `NotSevenMod8`, `DivisorTooLarge` of `totient` | |
| `candidate is not 3 mod 4` | the tag `NotThreeMod4` of `millerRabinSetup` | |
| `incorrect length`, `out-of-range candidate` | the tags `IncorrectLength`, `OutOfRange` of `millerRabinIteration` | |

A reader that fails gives its own error.

## Memory

- A `PrivateKey` owns ten blocks of its allocator, and `PrivateKey.Free` gives them back. It is only read once it is made, so several threads can use one. `PrivateKey.PublicKey` returns a part of it.
- A `PublicKey` owns its modulus, and `PublicKey.Free` gives it back.
- `Export(a)` returns `Parameters` with blocks of `a`, given back with its `Free`.
- The functions with a result of the type `[]byte` allocate one block of their last parameter, freed with `free(b, a)`.
- Everything else is memory of `context.allocator` that is freed before a function returns. Nothing comes from `context.temp`: what was calculated with a key does not wait there.

Free zeroes nothing, here as in Go.

## SIMD

No loop of the package takes time of its own: what is slow is `bigmod` and the hashes. `mgf1XOR` xors a hash of 20 to 64 bytes into the text, which is a xor of 16 or 32 bytes at a time.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `keygen_test.go` | 2 | 2 | |
| `pkcs1v15_test.go` | 1 | 1 | `encoding/asn1` is not there: the test writes the DER itself |
| `pkcs1v22_test.go` | 1 | 1 | |
| `../../../rsa/rsa_test.go` | `TestKeyGenerationVectors` | 1 | it needs the reader of `GenerateKey`, which `crypto/rsa` ignores |

`testdata/det-keygen.txt` has the 21 vectors of Go's `det-keygen.json`, with the numbers that Go's `crypto/x509` reads from each key in place of the key in PKCS #8. **The test runs three of them** (2048 and 2064 bits), since natively a key of 2048 bits takes one to two seconds. All 21, up to 8192 bits, were run once through clang and gave Go's numbers.

Added in `varemara_test.vare`: a test of every tag by its route, `TestKnownAnswer` (`cast.go`), `TestExport` (the numbers of `math/big` in Go for three keys), `TestWithoutCRT`, `TestIsPrime` (every number to 20,000), `TestShortEM`, `TestMemory`, and the two that compare the errors.
