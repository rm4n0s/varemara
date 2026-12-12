# `crypto/internal/constanttime`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/constanttime` (`constant_time.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Four functions on numbers without a branch, for `crypto/subtle` and the packages under `crypto/internal`. Only the packages of the library can import it. `std/crypto/subtle/PORT.md` says what is constant in time and what is not promised.

## Changed

In Go the functions are intrinsics of the compiler, over a function that turns a `bool` into a number. Here they are calculations with the same answers for every argument.

## Left out

Nothing. `boolToUint8`, which is not exported, is not needed.

## Errors and their tags

None.

## Memory

No function takes memory.

## SIMD

No function is a loop.

## Tests

Go's package has none. The tests of `crypto/subtle` call every function of this one.
