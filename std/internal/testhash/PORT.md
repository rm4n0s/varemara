# `internal/testhash`, ported

Source: Go 1.27.3, `reference/go/src/internal/testhash` (`hash.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The tests that every hash must pass, for the test files of the packages of hashes: `hash/...` now, `crypto/...` later. All of it is here. It came with `hash` (step 11.24).

Only the packages of the library can import it (SPEC §4.1).

`go run ./cmd/portcheck internal/testhash` prints nothing for this package.

## Changed

No signature. What differs inside:

- A `MakeHash` gives a hash in memory of `context.temp`, which nothing here frees. A `New` function of a hash returns a value, so a test writes `h := new(crc32.Digest, context.temp); *h = crc32.NewIEEE(); return h`.
- `Sum` appends to a dynamic array, so `getSum` gives each of its two calls an array with the bytes of the prefix, where Go's gives the first call the prefix itself.
- The random bytes are SplitMix64, seeded from the clock, in place of `math/rand`.

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails.

## Memory

Everything comes from `context.temp`, which the test runner gives back after each test.

## SIMD

Nothing: the package is for tests.

## Tests

The package has no test file of its own: its functions are what the tests of the packages of hashes call. `TestMarshalHash` of Go's `hash`, which stood here until step 37.4, is in `std/hash/marshal_test.vare`.
