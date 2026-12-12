# `crypto/internal/alias`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/alias` (`alias.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Whether two slices share memory: what the ciphers ask about their source and their destination. Only the packages of the library can import it. It depends on addresses and lengths, never on the bytes.

## Changed

Nothing.

## Left out

Nothing.

## Errors and their tags

None.

## Memory

No function takes memory.

## SIMD

No function is a loop.

## Tests

Go's package has none. `varemara_test.vare` has one: the same slice, neighbours, a part, and nothing.
