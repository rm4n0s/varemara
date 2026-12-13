# `internal/errjson`, Varemara's own

Source: none as a package. It is the writer of the method `Json` of an error (SPEC §9.8): the form is the `ErrorJson` of `github.com/rm4n0s/errors` v0.3.2 (MIT, `third_party/errors/LICENSE`), written anew, and the form of a float is `floatEncoder` of Go 1.27.3 (`src/encoding/json/encode.go`, BSD 3-Clause, `third_party/go/LICENSE`).

The compiler loads the package for a program that calls `err.Json()`, as it loads `internal/strconv` for one that prints a float: nothing imports it, and a program that never calls the method does not have it, nor `encoding/json`. It is a package of its own, and not lines of the runtime, so that the strings are written by `internal/jsonwire` and the numbers by `internal/strconv`: the runtime imports neither.

## Memory

- `write(e, a)` allocates: the text is one block of `a`, which the caller frees with `free(data, a)`.

## SIMD

- `write`, `text`, `value`: the strings are written by `jsonwire.AppendString` and `jsonwire.AppendEscaped`, which have versions with vectors.
- `float`, `names` and `literal`: no version. They look through the digits of a number and the name of a function, a few bytes each.

## Tests

The tests are those of `std/errors` (the round trip and the form), the programs `testdata/run/26.7-*` and `internal/errorscompat`.
