# `crypto/internal/aes`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/aes` (`aes.go`, `aes_generic.go`, `const.go`, `cbc.go`, `ctr.go` and the test `aes_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The work of `crypto/aes`, with the modes CBC and CTR that `crypto/cipher` uses for it. `gcm` is a package of its own below this one. Go's comment in `aes_generic.go` says that it is derived in part from `rijndael-alg-fst.c` of Vincent Rijmen, Antoon Bosselaers and Paulo Barreto, which they placed in the public domain; the comment is kept.

## Constant time

As Go's generic code: the rounds read `te0` to `te3`, `td0` to `td3` and the S-boxes at places that depend on the key and the data, and the schedule of the keys reads the S-box at bytes of the key. Nothing else depends on them: the modes have no branch on a byte, and the counter of CTR is added with a carry. An index into a table is a byte and a table has 256 entries, so the check of the index never fails and always takes the same way.

## Changed

- `New` returns a `Block`, `NewCBCEncrypter`, `NewCBCDecrypter` and `NewCTR` return values with a copy of the block: nothing is allocated. `New` fails with the tag `InvalidKeySize`.
- `NewCBCEncrypter` and `NewCBCDecrypter` take the vector as a slice, as `NewCTR`: a slice is not converted to an array here.
- `Block` has the fields of Go's `blockExpanded`. Go's `block` is another type on each processor.
- `encryptBlock`, `decryptBlock`, `cryptBlocksEnc` and `cryptBlocksDec` choose between the generic code and assembly in Go. Here the generic functions are called.
- `ctrBlocks` takes any number of blocks up to eight. Go's `ctrBlocks1`, `2`, `4` and `8` are there for the assembly.
- `CheckMade`, which is not in Go, panics for a `Block` that `New` did not make. The methods of a `Block`, the modes over it and `crypto/internal/aes/gcm` call it: Go has a nil pointer there.

## Left out

- The files with assembly: `aes_asm.go`, `aes_s390x.go`, `cbc_ppc64x.go`, `cbc_s390x.go`, `ctr_asm.go`, `ctr_s390x.go`, `ctr_arm64_gen.go`, and the `*_noasm.go` that stand for them.
- `cast.go` is a test here. The service indicator is not ported, as the plan says.
- `KeySizeError` and its method `KeySizeError.Error`: the tag `InvalidKeySize`.
- `EncryptionKeySchedule`, which hands the round keys to the assembly of GCM.

## Errors and their tags

`New` fails with `InvalidKeySize` (`size`). The panics have Go's texts.

## Memory

No function takes memory. A `Block` is 488 bytes, the modes a few more.

## SIMD

Go has assembly for this package on every large processor. It is the first candidate of the cryptography, for the speed and because the instructions have no tables: **AES becomes constant in time with them**.

- `encryptBlockGeneric`, `decryptBlockGeneric`: `AESENC`, `AESENCLAST`, `AESDEC`, `AESDECLAST` on x86-64 and `AESE`, `AESMC`, `AESD`, `AESIMC` on arm64 are one round each. Some twenty times faster than the tables.
- `ctrBlocks`: the eight blocks are independent, and the instructions are pipelined: eight blocks take little more time than one. `XORKeyStreamAt` cuts the text into eights for this.
- `cryptBlocksDecGeneric`: the blocks are independent as well. `cryptBlocksEncGeneric` is a chain and gains only the instructions.
- `expandKeyGeneric`: `AESKEYGENASSIST` and `AESIMC`.
- Without the instructions, a bitsliced AES (eight blocks in vectors of 16 bytes) would be constant in time and as fast as the tables. Go has none.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `aes_test.go` | 5 | 5 | |

Added in `varemara_test.vare`: the self-test of `cast.go`, `TestRoundToBlock` and `TestInvalidKeySize`. The modes are tested from `crypto/cipher`.
