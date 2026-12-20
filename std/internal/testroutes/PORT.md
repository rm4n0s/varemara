# `internal/testroutes`

Varemara's own (step 64.4), no package of Go: a list of the routes on which the errors of one test may come, for the test files of the library.

Only the packages of the library can import it (SPEC §4.1).

## Why it is there

A test that cuts a file at every place, or lets a writer fail at each of its writes, has an error each time, and Go's tests ask only that there is one. `varemara routes` (SPEC §28) then shows the routes as run and not checked. With a `List` the test names each whole route: an error on another route fails it, and so does a route of the list on which no error came.

## Errors and their tags

None: no function of the package fails.

## Memory

Everything comes from the heap (`mem.Heap()`), and `Done` gives it back: a test may free its `context.temp` on the way, and may count the blocks of its allocator. A test that ends before `Done` (`Fatal`) leaves the list, which no tracking allocator counts.

## SIMD

Nothing: the package is for tests.

## Tests

`testroutes_test.vare`: which route of the list an error took when one is the end of another, an error that the list does not have, said once, and a route without an error.  The ends that `Inside` names: seen in a longer route, and missed when no error has them.
