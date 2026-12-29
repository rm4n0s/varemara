# `internal/testfaults`

Varemara's own (step 64.4), no package of Go: broken things for the test files of the library.

Only the packages of the library can import it (SPEC §4.1).

## Why it is there

A test of every error of a decoder needs inputs that end or are wrong at every place, a reader that fails there, and for an encoder a writer that fails after every number of bytes. `testing/iotest` of Go has readers that fail, but none that gives some bytes first, and nothing that counts the places. With `internal/testroutes` beside it, one test names all the routes of the errors that come.

## Errors and their tags

`Source.Read.EOF` and `Source.Read.Broken`, `Sink.Write.Broken`. `Stuck` has none: it gives nothing more, and what is above it has to notice. `ShortSink.Write.Broken` comes at the Write after the one that was short.

## Memory

`Change` has one copy of the input from the heap, and frees it. Nothing else takes any.

## SIMD

Nothing: the package is for tests.

## Tests

`testfaults_test.vare` has six tests, including a check that a byte buffer the size of a thread block does not consume the thread quota.
