# `crypto/internal/aes`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/aes` (`aes.go`, `aes_generic.go`, `const.go`, `cbc.go`, `ctr.go` and the test `aes_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The work of `crypto/aes`, with the modes CBC and CTR that `crypto/cipher` uses for it. `gcm` is a package of its own below this one. Go's comment in `aes_generic.go` says that it is derived in part from `rijndael-alg-fst.c` of Vincent Rijmen, Antoon Bosselaers and Paulo Barreto, which they placed in the public domain; the comment is kept.

## Constant time

**With the instructions of the processor for AES** (`simd.vare`) no table is read and no branch or index depends on the key or the data, the expansion of the key included.

Without them, and with `-no-simd`, as Go's generic code: the rounds read `te0` to `te3`, `td0` to `td3` and the S-boxes at places that depend on the key and the data, and the schedule of the keys reads the S-box at bytes of the key. Nothing else depends on them: the modes have no branch on a byte, and the counter of CTR is added with a carry. An index into a table is a byte and a table has 256 entries, so the check of the index never fails and always takes the same way.

## Changed

- `New` returns a `Block`, `NewCBCEncrypter`, `NewCBCDecrypter` and `NewCTR` return values with a copy of the block: nothing is allocated. `New` fails with the tag `InvalidKeySize`.
- `NewCBCEncrypter` and `NewCBCDecrypter` take the vector as a slice, as `NewCTR`: a slice is not converted to an array here.
- `Block` has the fields of Go's `blockExpanded`. Go's `block` is another type on each processor.
- `encryptBlock`, `decryptBlock`, `cryptBlocksEnc`, `cryptBlocksDec`, `ctrBlocks` and `expandKey` choose between the generic code and the instructions, as Go's choose between generic code and assembly; they ask at every call, so that a test can hide the instructions.
- The expansion of the key with the instructions leaves the words that `expandKeyGeneric` leaves, so a `Block` is the same on every processor; the instructions turn the bytes of each word about when they load it.
- `ctrBlocksGeneric`, which is Go's `ctrBlocks`, takes any number of blocks up to eight. Go's `ctrBlocks1`, `2`, `4` and `8` are there for the assembly.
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

The versions with the instructions for AES (step 25.9) are in `simd.vare`, behind `cpu.Has(cpu.AES)` (with `SSSE3` on x86-64, for the shuffle of a round key); the ported code of each keeps its body. They are written anew after the structure of Go's `aes_asm.go`; Go's assembly is not ported. `simd_test.vare`, written for Varemara, compares each with the ported code.

| Ported function | With the instructions | How |
|---|---|---|
| `encryptBlockGeneric`, `decryptBlockGeneric` | `encryptBlockAES`, `decryptBlockAES` | one instruction for each round |
| `ctrBlocksGeneric` | `ctrBlocksAES` | the rounds of 8 blocks, then of 4, side by side |
| `cryptBlocksDecGeneric` | `cryptBlocksDecAES` | 4 blocks side by side, from the front |
| `cryptBlocksEncGeneric` | `cryptBlocksEncAES` | a chain: one block at a time |
| `expandKeyGeneric` | `expandKeyAES` | SubWord by `AESENCLAST`, InvMixColumns by `AESDEC` of `AESENCLAST`, both with a key of zeros |

- `GCMCounterCrypt`, for `gcmCounterCryptGeneric` of `gcm`, is here, where the round keys are: 8 blocks at once.
- Without the instructions, a bitsliced AES (eight blocks in vectors of 16 bytes) would be constant in time and as fast as the tables. Go has none, and there is none here.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `aes_test.go` | 5 | 5 | |

Added in `varemara_test.vare`: the self-test of `cast.go`, `TestRoundToBlock` and `TestInvalidKeySize`. The modes are tested from `crypto/cipher`.
