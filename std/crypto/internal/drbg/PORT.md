# `crypto/internal/drbg`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/drbg/rand.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The random bytes for the functions that take them from a reader of the program: `ReadWithReader(r, b)`.

## Changed

- `ReadWithReader` reads from `r`, or from the system when `r` is nil. Go has the type `DefaultReader` to know the reader of `crypto/rand`, which it then does not call; here it is called like any other.
- `Read` is `Read` of `crypto/internal/rand`.
- The key generation of the NIST curves and of ECDSA is given `Reader` of `crypto/internal/rand` by `crypto/ecdh` and `crypto/ecdsa`, whatever reader the program gave them, as Go's `CustomReader` does.

## Left out

- The generator (`ctrdrbg.go`, that is `Counter`, `NewCounter`, `Counter.Generate`, `Counter.Reseed` and `SeedSize`), its entropy and the self-tests: only FIPS 140-3 asks for them.
- `SetTestingReader` is in `crypto/internal/rand`, with the testing reader.
- `DefaultReader` and `IsDefaultReader`: `crypto/internal/rand` has `IsDefaultReader`.

## Errors and their tags

None of its own. `ReadWithReader` fails as the reader does, and with `io.ReadFull.UnexpectedEOF` when it ends too early. A system that gives no random bytes is a panic.

## Memory

No function takes memory.

## SIMD

None.

## Tests

`varemara_test.vare` has two. Go's are for the generator.
