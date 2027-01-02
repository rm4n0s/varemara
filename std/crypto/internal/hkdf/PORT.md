# `crypto/internal/hkdf`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/hkdf/hkdf.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The work of `crypto/hkdf`, whose PORT.md says what is general, and without its check of the length: for packages under `crypto` whose lengths are constants.

## Changed

- The functions have an allocator as their last parameter, and the hash is a type parameter as in `crypto/hmac`.
- A salt that is missing is an empty key of the HMAC. Go makes one of zeros; an HMAC puts zeros behind its key in any case.

## Left out

- `cast.go` (the self-test of FIPS 140-3) is a test of `crypto/hkdf`, and the service indicator is not ported, as the plan says.

## Errors and their tags

No tag, and no function of Go's package returns an error. `Expand` and `Key` panic with `hkdf: counter overflow` for more than 255 times the size of the hash, as Go's do; `crypto/hkdf` looks at the length first and fails with its tag `KeyLengthTooLarge`.

## Memory

As in `crypto/hkdf`: one block of `a` for the result.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

None, see `crypto/hkdf`.

## Tests

There is no test in Go. The tests of `crypto/hkdf` go through every function.

Expand writes a single full digest directly into the result allocation.
TestLengths compares that case with the prefix of a longer expansion.
