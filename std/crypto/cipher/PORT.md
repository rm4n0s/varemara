# `crypto/cipher`, ported

Source: Go 1.27.3, `reference/go/src/crypto/cipher` (all files but the tests for other processors), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The modes of block ciphers: CBC, CFB, CTR, OFB and GCM, and the interfaces `Block`, `BlockMode`, `Stream` and `AEAD`.

`go run ./cmd/portcheck crypto/cipher` prints nothing for this package.

	block := try aes.NewCipher(key)
	gcm := try cipher.NewGCM(&block)
	sealed := gcm.Seal(nil, nonce, plaintext, nil)
	defer free(sealed)

## Constant time

No mode has a branch or an index that depends on the text, the key or the key stream; the comments in `std/crypto/internal/aes/PORT.md` and `std/crypto/internal/aes/gcm/PORT.md` say what AES and GHASH do. The tag of GCM is compared with `ConstantTimeCompare`, and a wrong one leaves zeros.

## Changed

| Go | Here | Why |
|---|---|---|
| `NewCBCEncrypter`, `NewCBCDecrypter` return a `BlockMode` | a `CBCEncrypter`, a `CBCDecrypter` | values without memory of their own, as the hashes. The address of one is the interface |
| `NewCTR`, `NewOFB`, `NewCFBEncrypter`, `NewCFBDecrypter` return a `Stream` | a `CTR`, an `OFB`, a `CFB` | the same |
| `NewGCM(cipher Block) (AEAD, error)` | `NewGCM(cipher Block) GCM cant WrongBlockSize` | the same |
| `NewGCMWithNonceSize`, `NewGCMWithTagSize` | `... GCM cant InvalidNonceSize, WrongBlockSize`, `... GCM cant IncorrectTagSize, WrongBlockSize` | the same |
| `AEAD.Seal(dst, nonce, plaintext, additionalData []byte) []byte` | `dst` and the result are `[dynamic]byte` | it appends |
| `AEAD.Open(dst, nonce, ciphertext, additionalData []byte) ([]byte, error)` | `AEAD.Open(dst *[dynamic]byte, nonce, ciphertext, additionalData []byte) cant AuthenticationFailed` | it appends, and a function that fails returns nothing: the caller would lose the array. `hex.AppendDecode` is the same |
| `NewGCMWithRandomNonce(cipher Block) (AEAD, error)` | `... GCMWithRandomNonce cant RequiresAES` | the same |
| `StreamReader`, `StreamWriter` | `Read` and `Write` as in `io`; `Write` has the tag `ShortWrite` | SPEC §17.1 |
| the field `StreamWriter.Err` | left out | it is unused in Go |

- **A mode has a copy of an AES block**, so the variable is no longer needed. Any other `Block` is kept as the interface that it is and must stay where it is while the mode is used.
- **A block is 128 bytes at most.** The modes have room for a vector and a buffer in themselves, where Go allocates both. 128 bytes are the largest block there is (Threefish-1024). A larger one is a panic in `NewCTR`, `NewOFB`, `NewCBCEncrypter` and the other modes that have no error; `NewGCM` and its two relatives fail with `WrongBlockSize` for it, as for any other size that is not 16, where Go returns an error too.
- **In place.** The text of `Seal` may be in the memory of the array: `plaintext := buf[:]; buf = buf[:0]; buf = aead.Seal(buf, nonce, plaintext, ad)`. When the array has to grow, the old memory is freed only after it was read, so `plaintext` may not be read after the call.
- `newCBCGenericEncrypter` and `newCBCGenericDecrypter` are for Go's fuzz test on one processor; `TestGenericModes` wraps the block instead.
- **The zero value of `GCM` and of `GCMWithRandomNonce` panics at its first use**, and so does what a function that failed returned: it has no key and no tag. Go returns nil there. A mode over an AES block that `aes.NewCipher` did not make panics too (`crypto/aes`).

## Left out

- `gcmAble`, `cbcEncAble`, `cbcDecAble` and `ctrAble`: a way for a block to bring its own mode, which no package of Go uses any more. They are not exported.
- The modes of FIPS 140-3, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `cipher: message authentication failed` | the tag `AuthenticationFailed` of `GCM.Open`, of `GCMWithRandomNonce.Open` and of `AEAD.Open` | |
| `cipher: NewGCM requires 128-bit block cipher` | the tag `WrongBlockSize` of the three functions | `size` |
| `cipher: the nonce can't have zero length` | the tag `InvalidNonceSize` of `NewGCMWithNonceSize` | `size` |
| `cipher: incorrect tag size given to GCM` | the tag `IncorrectTagSize` of `NewGCMWithTagSize` | `size` |
| `cipher: NewGCMWithRandomNonce requires aes.Block` | the tag `RequiresAES` of `NewGCMWithRandomNonce` | |
| `io.ErrShortWrite` | the tag `ShortWrite` of `StreamWriter.Write` | `written` |

`err.Tag == cipher.AEAD.Open.AuthenticationFailed` asks for the first one of every AEAD. The panics have Go's texts.

## Memory

- A mode is a value without memory of its own; nothing is freed. A copy of it goes on by itself.
- `Seal` and `Open` grow the array that they append to, through the allocator that it holds; `Seal(nil, ...)` returns a new one of `context.allocator`.
- `StreamWriter.Write` takes as many bytes as it is given from `context.allocator`, and frees them before it returns.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

- For AES: `std/crypto/internal/aes/PORT.md` and `std/crypto/internal/aes/gcm/PORT.md`.
- The modes over another cipher call `Encrypt` of an interface for each block and gain nothing. What they xor goes through `subtle.XORBytes`, which has a version with vectors from 512 bytes on (step 25.9); no mode gives it that much at once but CTR, whose buffer is 512 bytes.
- With AES the modes of `crypto/internal/aes` and `gcm` have their versions (step 25.9). `simd_test.vare` runs the vectors of this package with the instructions hidden.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `cbc_aes_test.go` | 2 | 2 | |
| `cbc_test.go` | 2 | 1 | `TestCBCExtraMethods` |
| `cfb_test.go` | 3 | 3 | |
| `ctr_aes_test.go` | 5 | 5 | 256 KB in 300 pieces for `TestCTR_AES_multiblock_XORKeyStreamAt`, where Go has 32 MB in 1000 |
| `ctr_test.go` | 3 | 2 | `TestCTRExtraMethods`. `TestCTR` has blocks of 64 and 128 bytes, not up to 1024 |
| `ofb_test.go` | 2 | 2 | |
| `gcm_test.go` | 8 | 6 | `TestGCMExtraMethods`, `TestGCMNoncesFIPSV1`. `TestGCMAsm` has texts up to 528 bytes, not up to 8208, and `TestGCMAEAD` has the long ones for one of the five sizes of nonces and tags |
| `gcm_fips140v1.26_test.go` | 1 | 0 | FIPS 140-3 |
| `fuzz_test.go` | 1 | 1 | for ppc64le in Go; `TestGenericModes` here |
| `modes_test.go` | 4 | 0 | the interfaces left out above, and the methods of a type by reflection |
| `cbc_aes_wycheproof_test.go`, `gcm_wycheproof_test.go` | 2 | 0 | their vectors are read from a module that is not here |
| `issue21104_test.go` of `crypto` | 5 | | `21.4-panic-stream-short` is one of them, and `OutOfBoundsWrite` of `TestStream` looks behind the destination; RC4 is not ported |
| `example_test.go`, `benchmark_test.go` | | 0 | the examples make random numbers, and `varemara test` has no benchmarks yet |

The vectors are Go's, whole. `TestCBCBlockMode`, `TestCFBStream`, `TestCTRStream`, `TestOFBStream` and `TestGCMAEAD` are in `std/crypto/internal/cryptotest`, which imports this package. Where Go has DES, they have AES behind another type, and `TestBlockSizes` has a small cipher with blocks of 2 to 128 bytes.

Added in `varemara_test.vare`: `NewGCMWithRandomNonce` beside `NewGCM`, the modes over blocks of other sizes, the tag `WrongBlockSize`, `StreamReader` and `StreamWriter` (Go has no test of them), the memory of the modes and the growth of an array. The programs `testdata/run/21.4-panic-*` are the panics that Go's tests catch, and `testdata/run/21.4-ciphers` prints what it prints in Go: every mode with the three sizes of keys, over texts of all lengths to 640.

Speed, measured on a busy machine: CTR and GCM about 8 MB/s natively, 70 and 45 MB/s with clang in a release.
