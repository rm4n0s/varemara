# `destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: its `SPEC.md`, which says what every function does, and its Go files for the edge cases. SPEC §10 says what Varemara keeps and what it changes.

The package is built up over the steps of milestone M10. This file lists what is here, and what waits for which step.

## What differs

- **Growing is the language.** `Grow(tag, metadata...)` is the statement `grow Tag(key: value)`, with a tag that the signature of the function declares after `grows`. `Branch` is the builtin `branch` (SPEC §8.3), which names the step of its function for errors, leaves and places alike and returns no handle. `Fork` and `Here` are gone: a thread starts with the context of its starter, `here` and `resume` carry a route to a later moment, and assigning `context.fate` sets the root (SPEC §10.2).
- **The route is the compiler's.** The library reads the call stack of every `Grow` and compares it with the stack of its handle. Here every function that is a step has a frame, and the route of a leaf is the frames from the one that set `context.fate` to the one that grows (`runtime.LeafSteps`). So nothing of the library's path code (`path.go`, the program counters, the names resolved from them) is ported.
- **Memory.** `NewTree(a)` takes an allocator, and `Free` gives the tree and its leaves back (SPEC §17.1). The library never frees.
- **A leaf holds its metadata in a record of the runtime**, the one of an error without its steps, and not in a `map[string]any`: the values are those of `fail` (a bool, an integer, a float, a string, a tag). The getters come with step 10.3.
- **The functions of the package are no steps** (`//vare:nostep`), as those of `thread` and `sync`.

## Here (step 10.1)

| Library | Here |
|---|---|
| `NewTree()` | `NewTree(a mem.Allocator = context.allocator)` |
| `(*Tree).Grow` | the statement `grow`, which calls the unexported `growLeaf` |
| `(*Tree).Len` | the same |
| `(*Tree).Leaves` | a view of the tree, good until it grows or is freed; the library returns a copy (step 10.3 decides) |
| `Leaf.Tag`, `Leaf.Tick` | the same |
| `(*Leaf).Route` | `Route(a mem.Allocator = context.temp) route` |
| | `(*Tree).Free()`, which the library has no need of |

A nil `*Tree` works for `Len`, `Leaves` and `Free`.

## Waiting

| What | Step |
|---|---|
| paths that leaves share, `Tick`, the metadata of a leaf, `Leaf.HasRoute`, every method on a nil tree | 10.3 |
| `HasRoute`, `Routes`, `Counts`, `TagCounts`, `CountsBy`, `Find`, `String` | 10.5 |
| the filters, `Ends`, `Never`, `Sequels`, `SequelCounts` | 10.6 |
| `Dump`, `Load`, `ToJson`, `FromJson` | 10.7 |
| the tape | 10.8 |
| the tests of the library that are not ported yet, and `varemara grows` | 10.9 |

## Left out

- `Here`, `Fork`, `Branch` as methods: the language has them.
- `LogValue`: `log/slog` comes with M19.
- `Leaf.StackFrames`, as a list: a route is read as text (SPEC §9.3), and step 10.7 has the frames in the format of `Dump`.

## SIMD

None so far (SPEC §17.4): growing a leaf copies a few words and the bytes of its strings, with the runtime's `memMove`. Reading a tree compares the text of routes (steps 10.5 and 10.6), which is a loop over bytes: those functions are listed here when they are ported.

## Tests

The package is no step of a route, so its tests are packages of their own: `testdata/vtest/10.1-grow` (7 tests), with the programs `testdata/run/10.1-outcomes`, `10.1-roots` and `10.1-no-fate`; and `testdata/vtest/10.2-branch`, which ports `branch_test.go` (its `PORT.md` lists every test), with the program `testdata/run/10.2-branch`. The other tests of the library are ported from step 10.3 on, with the functions they test.
