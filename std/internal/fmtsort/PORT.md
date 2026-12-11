# `internal/fmtsort`, ported

Source: Go 1.27.3, `reference/go/src/internal/fmtsort/sort.go`, `sort_test.go` and `export_test.go` (read), BSD 3-Clause, see `third_party/go/LICENSE`.

The order in which `fmt` prints the entries of a map: the entries sorted by their keys. All of Go's package is here. Go's package walks a map with `reflect`; here a map is the description of its type and the pointer that a variable of the type holds, and its key and value types come from the shape of the type (SPEC P17), which a program that prints or encodes values has.

`go run ./cmd/portcheck internal/fmtsort` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Sort(mapValue reflect.Value) SortedMap` | `func Sort(mapType *runtime.Type, m unsafe.Pointer, a mem.Allocator = context.allocator) SortedMap` | no reflection: the map is its type and its pointer; the pairs are new memory |
| `type KeyValue struct { Key, Value reflect.Value }` | `type KeyValue struct { Key, Value Value }` | a `Value` (new) is the description of a type and the address of a value of it: the key and the value in the map, good until the map changes |
| interface keys compare first by their `reflect.Type` | first by the address of the description of their type | the same idea: the order of the types is fixed within one program and says nothing |
| complex and channel keys | not there | Varemara has neither (SPEC §5) |
| a key of a type that cannot be compared panics with the name of the type | panics with `fmtsort: bad type in compare` | a panic message is a constant; such a map cannot be made anyway |

Varemara's own key types: a tag compares by the function it belongs to and then by its name, so that the order is the same in every run; a route compares as a string; an error and a place by their addresses, as pointers.

## Left out

| What | Why |
|---|---|
| `Compare` of `export_test.go` | the tests are in the package and call `compare` itself |

## Errors and their tags

The package has no errors.

## Memory

- `Sort(mapType, m, a)` allocates the pairs, one block of `a`, which the caller frees with `free(sorted, a)`. A map without entries gives nil and no memory. The keys and the values are not copied: a pair holds their addresses in the map.
- `compare` does not allocate.

## SIMD

None: the work is comparing keys one by one through their types, not a loop over bytes or numbers.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sort_test.go` | 3 | 3 | none; of `compareTests` the rows of complex64, complex128 and chan (3 of 23) are left out, and of `sortTests` the complex128 and chan maps (2 of 11): Varemara has no complex numbers and no channels in the language |

The tests cannot import `fmt`, which imports this package: they print the keys with a small printer of their own, as Go's `sprintKey` does for pointers. Added: `TestCompareVaremara` (tags and routes as keys). The tests run under the tracking allocator: no leak.
