# `crypto/rsa`, ported

Source: Go 1.27.3, `reference/go/src/crypto/rsa` (`rsa.go`, `fips.go`, `pkcs1v15.go` and the tests that the table at the end names), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Signatures (PKCS #1 v1.5 and PSS), encryption (OAEP and PKCS #1 v1.5), and keys: their generation, their checks, and their use through `crypto.Signer` and `crypto.Decrypter`. All of Go's package is here. The work is in `crypto/internal/rsa`.

`go run ./cmd/portcheck crypto/rsa` prints nothing for this package.

	key := try rsa.GenerateKey(nil, 2048)
	defer key.Free()
	digest := sha256.Sum256(message)
	sig := try rsa.SignPSS(rand.Reader, &key, crypto.SHA256, digest[:], nil)
	defer free(sig)
	try rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, digest[:], sig, nil)

Signatures, ciphertexts and keys went both ways between this package and Go's, with keys of 1024 to 4096 bits, of odd sizes too, and of two to five primes: each side used the keys of the other, worked out their precomputed values, verified its signatures and read its ciphertexts, with the twelve hashes. `testdata/run/21.10-rsa` prints what the same program prints in Go.

## Constant time

What Go's package comment says holds for the source: the operations with a private key use algorithms that are constant in time, but for `GenerateKey` and some operations with keys of more than two primes. `std/crypto/internal/rsa/PORT.md` and `std/crypto/internal/bigmod/PORT.md` say what that means and what is not promised. The numbers of a `PrivateKey` are of `math/big`, which is not constant in time. They are turned into bytes, which tells their length, and compared word by word from end to end, and nothing else is done with them when a key is used. `Precompute` and `Validate` of a key with three or more primes calculate with them, as in Go.

The padding of PKCS #1 v1.5 is looked at with the functions of `crypto/subtle`. `DecryptPKCS1v15SessionKey` takes the same steps for a right and for a wrong padding, and does not say which it was. `DecryptPKCS1v15` does say it, as in Go, where it is deprecated for that reason.

**An error does not say why.** `Decryption` and `Verification` are made in one place of each function that gives them, with no metadata, so that their route, their trace and their message are the same for every ciphertext and for every signature (`TestDecryptionSaysNothing`, `TestVerificationSaysNothing`). An error with another tag is about the key, the hash or the options, and not about the text.

## Changed

| Go | Here | Why |
|---|---|---|
| `PublicKey{N *big.Int; E int}` | `PublicKey{N big.Int; E int}` with `Free()` | a key owns its numbers, as a `big.Int` owns its words. A number that is 0 stands for Go's nil |
| `PrivateKey` with an embedded `PublicKey`, `D *big.Int`, `Primes []*big.Int` | the embedded `PublicKey` (step 38.4), `D big.Int`, `Primes [dynamic]big.Int`, with `Free()` | `priv.N`, `priv.E` and `priv.Size()` are the public key's, as in Go; `priv.PublicKey.N` of an earlier version builds as it was. The array holds its allocator, so `Free` needs none |
| `PrecomputedValues`, `CRTValue` with `*big.Int` | with `big.Int`, and `Free()` | the same; `PrivateKey.Free` frees them |
| `GenerateKey(random io.Reader, bits int) (*PrivateKey, error)`, `GenerateMultiPrimeKey(...)` | `(_ io.Reader, bits int, a mem.Allocator = context.allocator) PrivateKey cant` | a value whose address is a `crypto.Signer`; its numbers are new memory |
| `func (priv *PrivateKey) Precompute()` | `func (priv *PrivateKey) Precompute(a mem.Allocator = context.allocator)` | new memory |
| `SignPSS`, `SignPKCS1v15`, `EncryptOAEP`, `EncryptOAEPWithOptions`, `EncryptPKCS1v15`, `DecryptOAEP`, `DecryptPKCS1v15`, `PrivateKey.Sign`, `PrivateKey.Decrypt` return `([]byte, error)` | `[]byte cant`, with `a` as the last parameter | new memory |
| `VerifyPSS`, `VerifyPKCS1v15`, `DecryptPKCS1v15SessionKey`, `PrivateKey.Validate` return `error` | `cant` | SPEC §17.1 |

- **The reader of `GenerateKey`, `GenerateMultiPrimeKey` and `EncryptPKCS1v15` is ignored**, and the bytes of the system are used, as in Go since 1.26. Go has a setting of the environment that brings the old behavior back; it is not here. `SignPSS`, `EncryptOAEP` and a session key in `PrivateKey.Decrypt` read from the reader that they are given, as in Go.
- **Keys of less than 1024 bits are refused**, as in Go, and a program cannot turn that off: Go's `GODEBUG=rsa1024min=0` is only the variable `TestingOnlySmallKeys` of `crypto/internal/rsa`, for the tests of the library.
- **A plaintext is a block of its own.** Go returns a part of the padded text.
- The example "GenerateKey (TestKey)" that Go's package comment points to is not here, and neither is its paragraph.

## Left out

| What | Why |
|---|---|
| `ErrDecryption`, `ErrVerification`, `ErrMessageTooLong` | tags, see below |

The boring hooks (`boring.go`, `notboring.go`) and the checks of the mode of FIPS 140-3 are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrDecryption` | the tag `Decryption` of `DecryptOAEP`, `DecryptPKCS1v15`, `DecryptPKCS1v15SessionKey` and `PrivateKey.Decrypt`; of `SignPSS` and `SignPKCS1v15` when the signature does not verify, which a wrong key gives | |
| `ErrVerification` | the tag `Verification` of `VerifyPSS` and `VerifyPKCS1v15` | |
| `ErrMessageTooLong` | the tag `MessageTooLong` of `SignPSS`, `SignPKCS1v15`, `EncryptOAEP`, `EncryptOAEPWithOptions`, `EncryptPKCS1v15` | |
| `requested hash function unavailable: ...` | the tag `HashUnavailable` of `SignPSS`, `VerifyPSS`, `EncryptOAEPWithOptions`, `PrivateKey.Decrypt` | `hash` |
| `input must be hashed message` | the tag `WrongHashLength` of `SignPKCS1v15`, `VerifyPKCS1v15` | `size`, `want` |
| `invalid PSS salt length` | the tag `InvalidSaltLength` of `SignPSS` | `length` |
| `invalid options for Decrypt` | the tag `InvalidOptions` of `PrivateKey.Decrypt` | |
| `%d-bit keys are insecure ...` | the tag `InsecureKeySize` of `checkKeySize` | `size` |
| `missing public modulus` | the tag `MissingModulus` of `checkPublicKeySize` and of `PrivateKey.precomputeTo` | |
| `missing private exponent` | the tag `MissingPrivateExponent` of `PrivateKey.precomputeTo` | |
| `missing primes`, `precomputed values are inconsistent with the key` | the tags `MissingPrimes`, `InconsistentPrecomputation` of `PrivateKey.Validate` | |
| `prime factor is <= 1`, `prime factors are not relatively prime` | the tags `PrimeTooSmall`, `PrimesNotCoprime` of `PrivateKey.precomputeLegacy` | |
| `GenerateMultiPrimeKey: nprimes must be >= 2`, `too few primes of given length ...` | the tags `TooFewPrimes`, `PrimesTooShort` of `GenerateMultiPrimeKey` | `nprimes`, `bits` |
| `prime P is nil`, `prime Q is nil`, `prime factor is nil` | a prime of 0 is `modulus must be > 1` of `bigmod`, or `PrimeTooSmall` | |

What is wrong with the numbers of a key is an error of `crypto/internal/rsa`, untouched.

## Memory

- A `PrivateKey` owns every number in it, and `priv.Free()` gives all of them back, each to the allocator that it holds: 18 blocks for a key of two primes from `GenerateKey(nil, bits, a)`, all of `a`. The same holds for a key whose fields a program has filled. An assignment (`k2 = k`) is no copy: one of the two is freed.
- `PrivateKey.Precompute(a)` takes the precomputed values from `a`, and gives back the ones that were there.
- `PrivateKey.Public` and `&priv.PublicKey` are a part of the key and are not freed.
- A key is only read by every function but `Precompute`, so several threads can use one. A key that was not precomputed is precomputed at every use, in memory of `context.allocator` that is freed before the function returns.
- The functions with a result of the type `[]byte` allocate one block of their last parameter, freed with `free(b, a)`.
- What a function needs while it runs is memory of `context.allocator` and is freed before it returns; an error about a hash function has its name from `context.temp`.

Free zeroes nothing, here as in Go: the numbers of a key, and a padded plaintext, stay in freed memory until something else is written there. A program that minds keeps its keys in an allocator of its own, and overwrites its memory.

## SIMD

No function of the package is a loop over much data: see `std/crypto/internal/bigmod/PORT.md`, which has the one that takes the time. On the machine of this step, under load, a signature with 2048 bits takes 35 ms natively and 14 ms through clang, a verification 1.2 ms and 0.3 ms, and a new key about two seconds and one. Go, with its assembly, is many times faster.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `rsa_test.go` | 19, 10 benchmarks | 17 | `TestKeyGenerationVectors` is in `crypto/internal/rsa`; `TestAllocations` (`TestMemory` and `TestTemp` ask the like); the benchmarks: `varemara test` has none yet |
| `pkcs1v15_test.go` | 11 | 11 | |
| `pss_test.go` | 7 | 7 | |
| `equal_test.go` | 1 | 1 | |
| `rsa_wycheproof_test.go` | 4 | 0 | its vectors are read from a module that is not here |
| `boring_test.go` | 4, 1 benchmark | 0 | boring |
| `example_test.go` | 7 examples | | `varemara test` has no example tests |

- **The keys** are PEM texts in Go, which `crypto/x509` reads. `keys_test.vare` has their numbers, which a Go program has read. What `TestEverything` and `TestEqual` do with `crypto/x509`, to write a key and read it again, is left out: that package reads keys and does not write them.
- **`TestPSSGolden`** reads Go's vectors from `testdata/pss-vect.txt`, which is Go's `pss-vect.txt.bz2` unpacked. Go verifies the 60 signatures; here they are also made, with the salts of the file, and are the same.
- **Smaller than in Go**, since the arithmetic is no assembly yet: `TestKeyGeneration` ends at 1024 bits and not 4096, `TestEverything` takes 31 sizes between 32 and 560 bits and not all 529 (and the keys of 1024 and 2048 bits, as Go does when it is told to be short), `TestTinyKeyGeneration` makes 200 keys and not 10,000, the tests of three and more primes have the sizes of Go's short run, `TestNotPrecomputed` has the key of 1024 bits, and `TestEncryptPKCS1v15` nine texts.
- A nil number is no case of its own in `TestModifiedPrivateKey`: it is the number 0.

Added in `varemara_test.vare`: `TestSignMessage` (of Go's package `crypto`, whose tests cannot import this one here), a test of every tag by its route, the two that compare the errors, `TestWrongExponent`, `TestMultiPrimeValues`, `TestMemory`, `TestTemp` and `TestEmbeddedPublicKey` (step 38.4: `N`, `E` and `Size` through the embedded `PublicKey`).
