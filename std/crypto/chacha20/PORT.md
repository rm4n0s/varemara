# `crypto/chacha20`, ported

Source: `golang.org/x/crypto`, the copy in Go 1.27.3, `reference/go/src/vendor/golang.org/x/crypto/chacha20` (`chacha_generic.go`, `xor.go`), BSD 3-Clause, the licence of Go, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The stream cipher ChaCha20 and its variant with a long nonce, XChaCha20. In Go a program gets it from the module `golang.org/x/crypto`; here it is in the library.

`go run ./cmd/portcheck crypto/chacha20` prints nothing for this package. It looks in Go's `vendor`.

## Constant time

Additions, xors and shifts by constants. There is no table, and no branch on the key, the nonce or the text. The time depends on the length, on how the text is cut, and on the counter, as the comment of `SetCounter` says. The rotations are written out, `d<<16 | d>>16`, and a C compiler makes one instruction of either form. The machine code of clang at `-O1` was read: the jumps are the checks of lengths and the count of the rounds.

## Changed

| Go | Here | Why |
|---|---|---|
| `NewUnauthenticatedCipher(key, nonce []byte) (*Cipher, error)` | `... Cipher cant WrongKeySize, WrongNonceSize` | a value without memory of its own. Its address is a `cipher.Stream` |
| `HChaCha20(key, nonce []byte) ([]byte, error)` | `... [32]byte cant WrongKeySize, WrongNonceSize` | nothing is allocated, as `sha256.Sum256` |

- `bufSize` is one block, as in Go without assembly. The parts of `XORKeyStream` that deal with a larger one are left out.
- `addXor` has Go's form for any processor: the other one is there for Go's compiler.
- **A `Cipher` that `NewUnauthenticatedCipher` did not make panics at its first use**, the zero value among them: Go returns nil with the error, and the first use panics. The zero value would encrypt with a key of zeros.

## Left out

No exported name. The files with assembly for arm64, ppc64x and s390x.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `chacha20: wrong key size`, `chacha20: wrong HChaCha20 key size` | the tag `WrongKeySize` of `NewUnauthenticatedCipher` and of `HChaCha20` | `size` |
| `chacha20: wrong nonce size`, `chacha20: wrong HChaCha20 nonce size` | the tag `WrongNonceSize` of the same | `size` |

The panics have Go's texts: `output smaller than input`, `invalid buffer overlap`, `counter overflow`, `SetCounter attempted to rollback counter`.

## Memory

A `Cipher` is a value; nothing is allocated. It holds the key and the rest of the last block of the key stream. Free zeroes nothing, here as in Go: a program that minds overwrites the variable.

## SIMD

The version with vectors (step 25.9) is in `simd.vare`; `xorKeyStreamBlocks`, which `XORKeyStream` calls as in Go, chooses it from 256 bytes of whole blocks on. `xorKeyStreamBlocksGeneric` keeps its body. Go has assembly for arm64, ppc64x and s390x (`chacha_arm64.s` and the others), none for x86-64; nothing of it is ported.

| Ported function | With vectors | How |
|---|---|---|
| `xorKeyStreamBlocksGeneric`, `addXor` | `xorBlocks4` (SSE2, NEON) and `xorBlocks8` (AVX2, from 512 bytes) | one vector for each of the 16 words of the state, the counter counting up in the lanes; then the vectors are turned about, four words of one block in each, and xored with the text 16 bytes at a time. With AVX2 the rotations by 16 and by 8 are shuffles of bytes. A group of 3 blocks behind the groups of four is made with a fourth, in a buffer of its own |

- `bufSize` stays one block, so `Cipher` has Go's fields and `SetCounter` Go's behaviour.
- The quarter rounds are written out: as functions of four vectors they are not put into their caller, and cost gcc and the native backend more than the arithmetic.
- **Constant time.** Additions, xors and shifts; the branches are on the length.

## Tests

Go's copy has no tests: they are in the module `golang.org/x/crypto`, which is not under `reference/go`, and so are the vectors of Wycheproof. `varemara_test.vare` is written for Varemara: the vectors of RFC 8439 (2.3.2 and 2.4.2) and of draft-irtf-cfrg-xchacha (2.2.1), XChaCha20 by its definition, texts in pieces of 1 to 199 bytes, `SetCounter`, the last block, the tags and the memory. The programs `testdata/run/21.5-panic-counter`, `21.5-panic-rollback` and `21.5-panic-overlap` are three panics. `testdata/run/21.5-chacha20poly1305` prints what the same program prints in Go with Go's generic code.

The numbers of speed are in `docs/SIMD.md`. `simd_test.vare`, written for Varemara, compares the version with vectors with the ported code on every length to 257 and on random data, at the counters that run into their end, and with AVX2 hidden.
