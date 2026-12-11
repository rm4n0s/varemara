# `destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: its `SPEC.md`, which says what every function does, and its Go files for the edge cases. SPEC §10 says what Varemara keeps and what it changes.

The package is built up over the steps of milestone M10. This file lists what is here, and what waits for which step.

## What differs

- **Growing is the language.** `Grow(tag, metadata...)` is the statement `grow Tag(key: value)`, with a tag that the signature of the function declares after `grows`. `Branch` is the builtin `branch` (SPEC §8.3), which names the step of its function for errors, leaves and places alike and returns no handle. `Fork` and `Here` are gone: a thread starts with the context of its starter, `here` and `resume` carry a route to a later moment, and assigning `context.fate` sets the root (SPEC §10.2).
- **The route is the compiler's.** The library reads the call stack of every `Grow` and compares it with the stack of its handle. Here every function that is a step has a frame, and the route of a leaf is the frames from the one that set `context.fate` to the one that grows (`runtime.LeafSteps`). So nothing of the library's path code (`path.go`, the program counters, the names resolved from them) is ported.
- **Memory.** `NewTree(a)` takes an allocator, and `Free` gives the tree and its leaves back (SPEC §17.1). The library never frees.
- **A leaf holds its metadata in a record of the runtime**, the one of an error without its steps, and not in a `map[string]any`: the values are those of `fail` (a bool, an integer, a float, a string, a tag). The getters come with step 10.3.
- **The functions of the package are no steps** (`//vare:nostep`), as those of `thread` and `sync`.

## Here (steps 10.1 to 10.3)

| Library | Here |
|---|---|
| `NewTree()` | `NewTree(a mem.Allocator = context.allocator)` |
| `(*Tree).Grow` | the statement `grow`, which calls the unexported `growLeaf` |
| `(*Tree).Tick`, `(*Tree).Len` | the same |
| `(*Tree).Leaves` | `Leaves(a mem.Allocator = context.allocator) []*Leaf`: the copy that the library returns, in memory that the caller frees |
| | `(*Tree).At(i)`, a leaf by its number, for a loop that takes no memory |
| `Leaf.Tag`, `Leaf.Tick` | the same |
| | `Leaf.TagFunc`, the function that the tag belongs to: two functions may each have a tag `Opened` (SPEC §6) |
| `Leaf.Metadata` | `Int`, `Float`, `Bool`, `String`, `TagOf` and `Keys`, as an error has them |
| `(*Leaf).Route` | `Route(a mem.Allocator = context.temp) route` |
| `(*Leaf).HasRoute` | `HasRoute(r route) bool`, with the matching of the runtime, which is the library's (`std/runtime/match.vare`) |
| | `(*Tree).Free()`, which the library has no need of |

Paths are stored once (`path.vare`): the steps of a leaf are looked up in a table of the tree by a hash of the functions and of the names that `branch` gave, and a leaf holds the address of its path. The library does the same with the program counters of the call stack (`path.go`).

A nil `*Tree` works for `Tick`, `Len`, `Leaves` and `Free`; `At` on it is a panic, as an index out of range is.

## Waiting

| What | Step |
|---|---|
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

The functions of this package whose work is a loop over bytes (SPEC §17.4), for M25:

- `hashSteps` in `path.vare`: FNV-1a over the bytes of the addresses and names of the steps of a route. A route has a few steps, so the data is short; M25 measures whether a hash of 8 bytes at a time is faster.

Growing a leaf otherwise copies a few words and the bytes of its strings with the runtime's `memMove`, and `Leaf.HasRoute` is the runtime's matching of a route (`std/runtime/match.vare`, listed with the runtime in step 25.2). Reading a whole tree (steps 10.5 and 10.6) compares the text of routes: those functions are listed here when they are ported.

## Tests

The package is no step of a route, so its tests are packages of their own, each with a `PORT.md` when it ports tests of the library:

| | Tests | From |
|---|---|---|
| `testdata/vtest/10.1-grow` | 7 | written for step 10.1 |
| `testdata/vtest/10.2-branch` | 11 | `branch_test.go` (9 of 11), and 2 of its own |
| `testdata/vtest/10.3-tree` | 18 | `destiny_test.go` (15 of 19), and 3 of its own |

The programs `testdata/run/10.1-outcomes`, `10.1-roots`, `10.1-no-fate`, `10.2-branch` and `10.3-threads` show the same as text.
