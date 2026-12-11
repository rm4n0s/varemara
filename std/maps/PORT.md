# `maps`, ported

Source: Go 1.27.3, `reference/go/src/maps` (`maps.go`, `iter.go`, `maps_test.go`, `iter_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package: `Equal`, `EqualFunc`, `Clone`, `Copy`, `DeleteFunc`, and of the iterators of `iter.go` the two that have a form without one, `Keys` and `Values`, which return slices. It imports `mem`; Go's imports `iter` and `unsafe`.

`go run ./cmd/portcheck maps` prints nothing for this package: 10 exported names in Go, 7 here, 3 named below as left out.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Clone[M ~map[K]V, K comparable, V any](m M) M`, which calls `clone` of Go's runtime to copy the memory of the map | `func Clone[M ~map[K]V, K comparable, V any](m M, a mem.Allocator = context.allocator) M`, which makes a map with room for the entries and adds them one by one | new memory; and the runtime has no function that copies a map. The clone holds `a` and has the entries in the order of `m` |
| `func Keys[Map ~map[K]V, K comparable, V any](m Map) iter.Seq[K]` | `func Keys[Map ~map[K]V, K comparable, V any](m Map, a mem.Allocator = context.allocator) []K` | the plan's note for this step: there are no iterators, so the keys are a slice. They are in the order in which they were added to the map (SPEC P16); Go's come in no order that can be relied on |
| `func Values[Map ~map[K]V, K comparable, V any](m Map) iter.Seq[V]` | `func Values[Map ~map[K]V, K comparable, V any](m Map, a mem.Allocator = context.allocator) []V` | the same |
| `Copy(dst, src)` with a nil `dst` and an entry in `src` panics in the assignment `dst[k] = v` | `Copy` asks first and panics with Go's message, `assignment to entry in nil map` | here an assignment to an entry of a parameter that is nil makes a map that the caller does not see (SPEC §5): the entries would be lost, and the map with them |

`Equal`, `EqualFunc` and `DeleteFunc` are Go's. `DeleteFunc` deletes while it ranges over the map, which the language defines (SPEC §5): an entry that is deleted before its turn does not come.

## Left out

| What | Why |
|---|---|
| `All`, `Insert`, `Collect` | they return or take an iterator (`iter.Seq2`), and the language has no functions as iterators. A `range` over the map is `All`; a loop that assigns is `Insert` and `Collect` |

## Errors and their tags

None: no function of the package has `cant`. `Copy` into a nil map panics when there is something to copy, as in Go.

## Memory

- `Clone(m, a)` allocates: the clone is a map that holds `a`, which the caller frees with `free(c)` (a map holds its allocator, so `free` takes none). The clone of a nil map is nil.
- `Keys(m, a)` and `Values(m, a)` allocate: the slice is one block of `a`, of exactly the number of entries, which the caller frees with `free(keys, a)`. For a map without entries, a nil one too, the slice is empty, not nil, and takes no memory.
- `Copy(dst, src)` grows `dst` through the allocator that it holds, as an assignment does.
- `Equal`, `EqualFunc` and `DeleteFunc` do not allocate. No function uses `context.temp`.

## SIMD

No function of the package has a loop over bytes or numbers of its own: each ranges over a map and looks every key up, which is the work of the runtime's maps: the hash of a key and the search for it (`std/runtime`, where a hash of a string is a loop over its bytes). `Keys` and `Values` copy one entry at a time out of the map.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `maps_test.go` | 9 tests, 1 benchmark | 9 | the benchmark: `testing.B` comes with a later step (SPEC P37) |
| `iter_test.go` | 5 tests | 2, `TestKeys` and `TestValues`, for the functions as they are here | `TestAll`, `TestInsert`, `TestCollect`: tests of what is left out |
| `example_test.go` | 10 examples | | all: a test file of examples |

11 of Go's 14 tests, and one of this package, `TestCloneOrder` (the clone has the order of the map, an allocator of its own, and is nil for a nil map). The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

How the tests are ported:

- They are tests of the package itself, as Go's are.
- A map of a literal, a clone and a map of `make` are freed, with `defer free(m)`; in Go the collector takes them.
- `TestKeys` and `TestValues` ask for the keys and the values in the order in which they were added, where Go's sort what the iterator gave; they also check the order after a key was deleted and added again, a nil map, and that the slice is one block.
- `TestCopy` also copies nothing into a nil map. A copy of an entry into a nil map is the program `testdata/run/11.8-copy-nil` of the compiler's tests, which must end with the panic.
- `strconv.Itoa` in `equalIntStr` is `internal/strconv.AppendInt` into temporary memory, until `strconv` exists (step 11.9).
- `TestCloneLarge` is about the growth of Go's maps in the middle of a clone; it runs here as it is, for keys and values of 136 bytes.
