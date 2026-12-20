# `internal/testoutcomes`

Varemara's own (step 64.4), no package of Go: four questions to a tree of `destiny`, for the test files of the library. `Grown` asks for a list of whole routes, `Whole` asks that the tree took these ways and no others, `Closed` that every file that was opened is closed, and `Joined` that every thread that was started is joined. It is the half of `internal/testroutes` (its `PORT.md` says why there are such lists) that needs package `destiny`: the tests of the packages that `destiny` is made of cannot import it.

Only the packages of the library can import it (SPEC §4.1).

## Errors and their tags

None: no function of the package fails.

## Memory

The text of a tree that lacks a route is memory of `context.temp`.

## SIMD

Nothing: the package is for tests.

## Tests

`testoutcomes_test.vare`: for each question a tree that fulfils it, and the ones that do not: a route without a leaf, a leaf that no route names, a file that is still open, a tree without a file, a thread that nobody has joined.
