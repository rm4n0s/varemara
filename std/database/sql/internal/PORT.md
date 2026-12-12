# `database/sql/internal`, ported

Source: Go 1.27.3, `reference/go/src/database/sql/internal/sql.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

What `database/sql` hides in a `driver.ScanContext`: the `Rows`, and here the index of the column too, so that the error of a conversion can name it.

## Changed

`NewScanContext(v any)` has a second parameter `column int`, and `ScanContextColumn` returns it.

## Errors and their tags

None.

## Memory

Nothing allocates.

## SIMD

Nothing: there is no loop.

## Tests

None in Go. The tests of `database/sql` go through it.
