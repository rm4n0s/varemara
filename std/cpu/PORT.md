# `cpu`

Varemara's own (SPEC §5.4). Go has the same answers in `internal/cpu`, which a program cannot import, and in `golang.org/x/sys/cpu`; nothing of them was taken.

## Differences

- One function `Has` and constants, in place of a struct with a field for each feature: `-cpu` makes an answer a constant.
- The names of every processor exist on every target. `Has` says no for the ones of another.
- `Hide` and `Restore` are for the tests of the library and of programs: a test runs the version for processors without a feature on a processor that has it (step 25.9). A version that a package chose once, in a variable, stays chosen.

## Errors and their tags

None: no function of the package can fail.

## Memory

No function takes memory.

## SIMD

Nothing in the package is a loop.

## Tests

`testdata/run/24.5-*`, and the unit tests of the Go package `internal/cpu`, which compares the constants of the two. `Hide` and `Restore` are used by the tests of the cryptography and of `hash/crc32`.
