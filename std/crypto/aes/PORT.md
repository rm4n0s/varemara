# `crypto/aes`, ported

Source: Go 1.27.3, `reference/go/src/crypto/aes` (`aes.go` and the test `aes_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The block cipher AES. All of Go's package is here. The work is in `crypto/internal/aes`, and the modes are in `crypto/cipher`.

`go run ./cmd/portcheck crypto/aes` prints nothing for this package.

## Constant time

As Go: on a processor with instructions for AES the package uses them, and encryption, decryption and the expansion of the key are constant in time. On a processor without them, and in a build with `-no-simd`, **AES reads tables at places that depend on the key and on the data**, so its time depends on them through the caches of the processor. A program that may run on such a processor, and whose attacker can measure times on the same machine, should use `crypto/chacha20poly1305`, which has no tables.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewCipher(key []byte) (cipher.Block, error)` | `func NewCipher(key []byte) Block cant InvalidKeySize` | a value without memory of its own, as the hashes: nothing is allocated. Its address is a `cipher.Block` |
| `type KeySizeError int`, `func (k KeySizeError) Error() string` | the tag `InvalidKeySize` of `NewCipher` | SPEC §17.1 |

`Block` is the type of `crypto/internal/aes`; Go hides it behind the interface.

- **A `Block` that `NewCipher` did not make panics at its first use**: the zero value, which is also what a failed `NewCipher` returns, has no key. Go returns nil there, and the first use panics. `block, _ := aes.NewCipher(key)` with a key of a wrong length would otherwise encrypt with no key.

## Left out

No exported name but the error type above. `boring` is not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `KeySizeError` | the tag `InvalidKeySize` of `NewCipher` | `size` |

Panics, with Go's texts, of `Block.Encrypt` and `Block.Decrypt`: `crypto/aes: input not full block`, `crypto/aes: output not full block`, `crypto/aes: invalid buffer overlap`.

## Memory

A `Block` is a value of 488 bytes with the keys of all rounds. Nothing is allocated. A copy of it is the same cipher, and several threads can use one.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

Nothing of its own: the work is in `crypto/internal/aes`, which has the versions with the instructions for AES (step 25.9, its `PORT.md`). `simd_test.vare` runs the vectors of this package with the instructions hidden.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `aes_test.go` | 4, 3 benchmarks | 3 | `TestExtraMethods` (a method that the interface does not say); the benchmarks: `varemara test` has none yet |

The vectors are those of FIPS 197, as in Go. Go runs its tests with each implementation; here is one. Added in `varemara_test.vare`: `TestInvalidKeySize` and `TestNoMemory`. The programs `testdata/run/21.4-panic-block-*` are the panics, which Go's `cryptotest` catches, and `testdata/run/21.4-ciphers` prints what it prints in Go.
