# `internal/multimap`

The package is not one of Go's and nothing in it is copied. It holds what `url.Values` and `textproto.MIMEHeader` have in common here: a `map[string][dynamic]string` that owns its keys, its lists and its strings. In Go the two types are maps whose strings belong to the collector, and their methods are a line or two each.

| Here | What |
|---|---|
| `Allocator(m)` | the allocator that the map holds (`runtime.MapAllocator`) |
| `Set(&m, key, value)`, `Add(&m, key, value)` | put in copies; the first one makes the map when the variable holds none, as an assignment to an element does |
| `AddOwned(&m, key, value)` | puts in strings that are memory of the map already |
| `Del(m, key)` | takes a key out and gives back its strings |
| `Clone(m, a)`, `Free(m)` | a map of its own with the same text, and the end of one |

The functions take the allocator from the map, not from the caller: a map that lives in an arena stays in the arena, whoever adds to it.

`runtime.MapAllocator` was added for this package. Like the other functions of `runtime` that read a map, only the standard library can call it.

## SIMD

No function has a loop over bytes or numbers.

## Tests

`TestOwnership`, `TestNilMap` and `TestNilList`, under the tracking allocator: no leak.
