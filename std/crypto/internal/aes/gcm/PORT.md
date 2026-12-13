# `crypto/internal/aes/gcm`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/aes/gcm` (`gcm.go`, `gcm_generic.go`, `gcm_nonces.go`, `ghash.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Galois Counter Mode over AES, and GHASH for the GCM of `crypto/cipher` over other ciphers.

## Constant time

- **With `PCLMULQDQ` or `PMULL`** GHASH takes the same time for every key and text: no table is read and no branch depends on them.
- **Without it, GHASH** multiplies with integers and masks (Thomas Pornin's way, as Go): no table and no branch. `MUL` takes the same time for all numbers on the processors that the compiler has a backend for; on a processor where it does not (some small ARM and PowerPC), Go's generic code has the same weakness. The machine code of gcc and clang in a release was read: `ghashMul` has no jump, and those of `ghashBlock` are the counts of its loops and the checks of lengths.
- **The tag** is compared with `ConstantTimeCompare`. `openGeneric` deciphers nothing when the tag is wrong, and `Open` overwrites the room for the text with zeros.
- AES itself reads tables on a processor without instructions for it: `std/crypto/internal/aes/PORT.md`.

## Changed

- `New` returns a `GCM`, a value. It panics for sizes that `crypto/cipher` refuses before it calls, where Go returns an error.
- `Seal` appends to a `[dynamic]byte`. `Open` appends to the one at a pointer and reports whether the tag is right; `crypto/cipher` has the tag for the failure.
- `sliceForAppend` is `alias.Extend`, see `std/crypto/internal/alias/PORT.md`.
- `ghashMul` has Go's two loops over four written out, and `ghashBlock` is the body of Go's loop over blocks, which goes over a function with `yield` there.
- `OpenTo` is `Open` into a slice, for `GCMWithRandomNonce` of `crypto/cipher`, which has its text in the middle of an array.
- `GHASH` writes to an array of the caller, where Go returns new memory.
- `CheckMade`, which is not in Go, panics for a `GCM` that `New` did not make. Every method calls it.

## Left out

- All of `gcm_nonces.go` but `SealWithRandomNonce`: the types with a counter in their nonce, for TLS, SSH, QUIC and HPKE, differ from `GCM` only when a program asks for FIPS 140-3. They are `GCMWithCounterNonce` (with `GCMWithCounterNonce.NonceSize`, `.Overhead`, `.Seal`, `.Open`), `GCMWithXORCounterNonce` (with `.NonceSize`, `.Overhead`, `.Seal`, `.Open`, `.SetNoncePrefixAndMask`), and the functions `NewGCMWithCounterNonce`, `NewGCMWithXORCounterNonce`, `NewGCMForTLS12`, `NewGCMForTLS13`, `NewGCMForSSH`, `NewGCMForQUIC` and `NewGCMForHPKE`.
- `cmac.go` and `ctrkdf.go`, that is `CMAC`, `NewCMAC`, `CMAC.MAC`, `CounterKDF`, `NewCounterKDF` and `CounterKDF.DeriveKey`: nothing in Go's library uses them but the self-test.
- `gcm_asm.go`, `gcm_ppc64x.go`, `gcm_s390x.go`, `gcm_noasm.go`, `cast.go`.

## Errors and their tags

None.

## Memory

`GCM` is a value without memory of its own. `Seal` and `Open` grow the array that they append to.

## SIMD

The versions with vectors (step 25.9) are in `simd.vare`; the ported code of each keeps its body. They are written anew; Go's `gcm_amd64.s` is not ported.

| Ported function | With vectors | How |
|---|---|---|
| `ghashGeneric` (Go's `ghash` with `ghashBlock` and `ghashMul`) | `ghashCLMul`, behind `cpu.Has(cpu.PCLMUL)` or `PMULL` | the multiplication without carries: four products for one of 128 bits, the shift and the reduction of `ghashBlock`, and from 64 bytes on four blocks to one reduction with the powers of the key. The method of S. Gueron and M. Kounavis (`NOTICE`) |
| `gcmCounterCryptGeneric` | `aes.GCMCounterCrypt`, behind `cpu.Has(cpu.AES)` | 8 blocks at once |

- `seal` and `open` are `sealGeneric` and `openGeneric` with `gcmCounterCrypt`; `ghash` chooses by the processor, so GHASH has the instruction also over a block of the tables.
- One loop over the text for both, as Go's assembly has, is not here.

## Tests

`simd_test.vare`, written for Varemara, compares the versions with vectors with the ported code. The vectors are in `crypto/cipher`.
