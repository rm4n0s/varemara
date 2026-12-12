# `crypto/internal/alias`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/alias` (`alias.go`), and `sliceForAppend` of `reference/go/src/crypto/internal/fips140/aes/gcm/gcm.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Whether two slices share memory: what the ciphers ask about their source and their destination. Only the packages of the library can import it. It depends on addresses and lengths, never on the bytes.

## Changed

`Extend` is Go's `sliceForAppend`, of which each package with an AEAD has a copy. It returns the array with more bytes, and beside it the memory that the array had before, if it had to move. The caller frees that after it has read its text, which may be there.

## Left out

Nothing.

## Errors and their tags

None.

## Memory

`Extend` allocates a larger array from the allocator that the array holds, and frees nothing. The other functions take no memory.

## SIMD

No function is a loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `crypto/internal/fips140test/alias_test.go` | 1 | 1 | |

Go's package has no test file of its own: `TestAliasing` stands with the tests of the cryptographic module. `varemara_test.vare` adds one test: the same slice, neighbours, a part, and nothing. `Extend` is tested from `crypto/cipher` (`TestGrow`) and from `cryptotest`.
