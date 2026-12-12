# `crypto/internal/cryptotest`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/cryptotest` (`hash.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The tests that the packages under `crypto` share. A program does not import it; only the test files of the library do.

## Changed

- `TestHash(t, mh)` takes a function that makes a hash in `context.temp`, as `internal/testhash`. Its slices for reads out of bounds are blocks of exactly their length, for the address sanitizer, where Go has slices at the end of a page that cannot be read.

## Left out

- `implementations.go` (`TestAllImplementations`): there is one implementation of each algorithm.
- `methods.go` (`NoExtraMethods`) walks the methods of a type by reflection.
- `allocations.go`, `boundary.go`, `boundary_compat.go`, `fips140.go`.
- `fetchmodule.go` and the tests of Wycheproof and x509-limbo, whose vectors Go downloads from a module of their own.

## Errors and their tags

None.

## Memory

What a test needs is memory of `context.temp`, or freed before the test ends.

## SIMD

None: it is for tests.

## Tests

It has none of its own.
