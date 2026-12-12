# `simd`

Varemara's own: no package of Go. The compiler knows it (SPEC §5.4): the types, the functions and the methods are in `internal/types/vector.go`, what they do in `internal/lower/vector.go`. `simd.vare` describes them.

Go 1.26 has an experimental package `simd/archsimd`, whose types belong to one processor. This package has the same types on every target, so nothing of it was taken.

## Errors and their tags

None: no function of the package can fail.

## Memory

No function takes memory.

## SIMD

The package is what the sections "SIMD" of the other packages speak of.

## Tests

The programs `24.*` of `testdata/run` and `testdata/errors`, and the unit tests of `internal/types`, `internal/lower` and `internal/cgen`.
