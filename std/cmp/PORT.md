# `cmp`, ported

Source: Go 1.27.3, `reference/go/src/cmp` (`cmp.go`, `cmp_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The whole package: the constraint `Ordered` and the functions `Less`, `Compare` and `Or`. It imports nothing.

`go run ./cmd/portcheck cmp` prints nothing for this package: 4 exported names in Go, 4 here.

## Changed

Nothing: `cmp.vare` is Go's file with the line of the port.

## Left out

Nothing.

## Errors and their tags

None: no function of the package can fail.

## Memory

No function takes memory. `Or(vals ...T)` reads the values that it is given.

## SIMD

No function has a loop over bytes or numbers: `Less` and `Compare` look at two values, and `Or` at the few that it is given. The loops that call them (`slices.Sort`, `slices.Compare`, `slices.Max`) are in the list of `slices`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `cmp_test.go` | 4 tests, 4 examples | 3 here, 1 in `slices` | the 4 examples |

The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

- They are tests of the package itself (`package cmp`); Go's are in `cmp_test`.
- `TestSort` checks that `Less` and `Compare` agree with the order of `sort.Float64s`, which is `slices.Sort`. The packages `slices` and `sort` import this one, so its own tests cannot import them: the test is `TestSortFloat64sCompare` of `std/slices/sort_test.vare`.
