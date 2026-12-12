# `crypto/internal/cryptotest`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/cryptotest` (`hash.go`, `block.go`, `blockmode.go`, `stream.go`, `aead.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The tests that the packages under `crypto` share. A program does not import it; only the test files of the library do.

## Changed

- `TestHash(t, mh)` takes a function that makes a hash in `context.temp`, as `internal/testhash`. Its slices for reads out of bounds are blocks of exactly their length, for the address sanitizer, where Go has slices at the end of a page that cannot be read.
- `TestBlock` takes a block, `TestAEAD` an AEAD; Go takes functions that make them. `TestBlockMode` and `TestStream` take functions that return memory of `context.temp`.
- **A panic ends the program here**, so the cases that wait for one (`BufferOverlap`, `ShortBlock`, `WrongIVLen`, `PartialBlocks`, a destination that is too short) are the programs `testdata/run/21.4-panic-*`.
- `TestStreamWithoutXOR` is `TestStream` without the part that CFB cannot pass. Go's asks for the name of the test.
- `TestAEAD` goes through the same pairs of lengths; `WrongNonce`, `WrongAddData` and `WrongCiphertext` share one ciphertext for each. `BufferReuse` is new: the result takes the place of the text, with room for the tag and without. `TestAEADShort` is the same with short texts.
- `rand.vare` has the random bytes for the tests, SplitMix64 over the time, where Go has `math/rand`.

## Left out

- `implementations.go` (`TestAllImplementations`): there is one implementation of each algorithm.
- `methods.go` (`NoExtraMethods`) walks the methods of a type by reflection.
- `allocations.go` (`SkipTestAllocations`), `boundary.go` and `boundary_compat.go` (`BoundarySlices`), and `fips140.go` (`MustSupportFIPS140`, `MustMinimumFIPS140ModuleVersion`, `RerunWithFIPS140Enabled`, `RerunWithFIPS140Enforced`).
- `fetchmodule.go` (`FetchModule`) and the tests of Wycheproof and x509-limbo, whose vectors Go downloads from a module of their own.
- The types `MakeBlock` and `MakeAEAD`: `TestBlock` and `TestAEAD` take the value and not a function that makes it, see "Changed".
- `TestStreamFromBlock`: of its two cases Go skips `WrongIVLen`, and the other is `TestStream` over the stream of a block, which the tests of `cipher_test.vare` call with that stream.

## Errors and their tags

None.

## Memory

What a test needs is memory of `context.temp`, or freed before the test ends.

## SIMD

None: it is for tests.

## Tests

`cipher_test.vare` has the five tests of `crypto/cipher` that go through this package: `TestCBCBlockMode`, `TestCFBStream`, `TestCTRStream`, `TestOFBStream` and `TestGCMAEAD`. They cannot stand there, since this package imports `crypto/cipher`.
