# `internal/testoutcomes`

Varemara's own (step 64.4), no package of Go: `Grown` asks a tree of `destiny` for a list of whole routes, for the test files of the library. It is the half of `internal/testroutes` (its `PORT.md` says why there are such lists) that needs package `destiny`: the tests of the packages that `destiny` is made of cannot import it.

Only the packages of the library can import it (SPEC §4.1).

## Errors and their tags

None: no function of the package fails.

## Memory

The text of a tree that lacks a route is memory of `context.temp`.

## SIMD

Nothing: the package is for tests.

## Tests

`testoutcomes_test.vare`: a tree that has the routes, and one that has not.
