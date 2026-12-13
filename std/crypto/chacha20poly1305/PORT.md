# `crypto/chacha20poly1305`, ported

Source: `golang.org/x/crypto`, the copy in Go 1.27.3, `reference/go/src/vendor/golang.org/x/crypto/chacha20poly1305` (`chacha20poly1305.go`, `chacha20poly1305_generic.go`, `xchacha20poly1305.go`), BSD 3-Clause, the licence of Go, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

ChaCha20-Poly1305 and XChaCha20-Poly1305. In Go a program gets them from the module `golang.org/x/crypto`; here they are in the library.

`go run ./cmd/portcheck crypto/chacha20poly1305` prints nothing for this package. It looks in Go's `vendor`.

	aead := try chacha20poly1305.NewX(key)
	sealed := aead.Seal(nil, nonce, plaintext, nil)
	defer free(sealed)

**Without vectors this is the AEAD to take**: its time does not depend on secrets, as the one of AES with tables does (`std/crypto/aes/PORT.md`).

## Constant time

See `std/crypto/chacha20/PORT.md` and `std/crypto/internal/poly1305/PORT.md`. This package adds no branch but the one on the result of the comparison of the tag, which is no secret. Nothing is deciphered when the tag is wrong.

## Changed

| Go | Here | Why |
|---|---|---|
| `New(key []byte) (cipher.AEAD, error)` | `New(key []byte) AEAD cant BadKeyLength` | a value without memory of its own, as the modes of `crypto/cipher`. Its address is a `cipher.AEAD` |
| `NewX(key []byte) (cipher.AEAD, error)` | `NewX(key []byte) AEADX cant BadKeyLength` | the same |
| `Seal`, `Open` | as in `crypto/cipher` | `Seal` returns the array, `Open` takes a pointer to it |

- `seal` and `open` are functions of a key, `begin` has the three steps that both start with, and `derive` the ones of the long nonce.
- `sliceForAppend` is `alias.Extend` (`std/crypto/internal/alias/PORT.md`).
- A ciphertext above 256 GB is a panic, as in Go; one without room for a tag fails.
- **An `AEAD` or `AEADX` that `New` or `NewX` did not make panics at its first use**, the zero value among them: Go returns nil with the error. The zero value would seal with a key of zeros.

## Left out

No exported name. The assembly for amd64, and the check for FIPS 140-3.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `chacha20poly1305: bad key length` | the tag `BadKeyLength` of `New` and of `NewX` | `size` |
| `chacha20poly1305: message authentication failed` | the tag `AuthenticationFailed` of `AEAD.Open` and of `AEADX.Open` | |

`cipher.AEAD.Open.AuthenticationFailed` stands for the last one too. The panics have Go's texts.

## Memory

- `AEAD` and `AEADX` are values, the key and nothing else. Nothing is allocated.
- `Seal` and `Open` grow the array that they append to, through the allocator that it holds.

Free zeroes nothing, here as in Go: a program that minds overwrites the variable.

## SIMD

Nothing of its own: the package calls ChaCha20 and Poly1305, which have their versions with vectors (step 25.9, the `PORT.md` of each). Go's assembly for amd64 does both in one loop over the text, which saves reading it twice; that loop is not here. `simd_test.vare` runs the vectors of this package with AVX2 hidden.

## Tests

Go's copy has no tests: they are in the module `golang.org/x/crypto`, which is not under `reference/go`, and so are the vectors of Wycheproof. `varemara_test.vare` is written for Varemara: the vectors of RFC 8439 (2.8.2) and of draft-irtf-cfrg-xchacha (A.3.1), `cryptotest.TestAEAD` for both, the tags and the memory. The programs `testdata/run/21.5-panic-nonce` and `21.5-panic-seal-overlap` are two panics, and `testdata/run/21.5-chacha20poly1305` prints what the same program prints in Go: both AEADs over texts of 0 to 599 bytes.

Speed, measured on a busy machine: about 10 MB/s natively, 75 MB/s with clang in a release.
