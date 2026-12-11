# `destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: its `SPEC.md`, which says what every function does, and its Go files for the edge cases. SPEC §10 says what Varemara keeps and what it changes.

The package is built up over the steps of milestone M10. This file lists what is here, and what waits for which step.

## What differs

- **Growing is the language.** `Grow(tag, metadata...)` is the statement `grow Tag(key: value)`, with a tag that the signature of the function declares after `grows`. `Branch` is the builtin `branch` (SPEC §8.3), which names the step of its function for errors, leaves and places alike and returns no handle. `Fork` and `Here` are gone: a thread starts with the context of its starter, `here` and `resume` carry a route to a later moment, and assigning `context.fate` sets the root (SPEC §10.2).
- **The route is the compiler's.** The library reads the call stack of every `Grow` and compares it with the stack of its handle. Here every function that is a step has a frame, and the route of a leaf is the frames from the one that set `context.fate` to the one that grows (`runtime.LeafSteps`). So nothing of the library's path code (`path.go`, the program counters, the names resolved from them) is ported.
- **Memory.** `NewTree(a)` takes an allocator, and `Free` gives the tree and its leaves back (SPEC §17.1). The library never frees.
- **A leaf holds its metadata in a record of the runtime**, the one of an error without its steps, and not in a `map[string]any`: the values are those of `fail` (a bool, an integer, a float, a string, a tag). The getters come with step 10.3.
- **The functions of the package are no steps** (`//vare:nostep`), as those of `thread` and `sync`.

## Here (steps 10.1 to 10.5)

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
| `(*Tree).HasRoute(route string)` | `HasRoute(r route) bool`; it allocates nothing |
| `(*Tree).Routes() []string` | `Routes(a mem.Allocator = context.allocator) []route`: the list is the caller's, the routes are memory of the tree |
| `(*Tree).Counts() map[string]int` | `Counts(a mem.Allocator = context.allocator) map[route]int`, with the routes of `Routes` in their order |
| `(*Tree).TagCounts() map[string]int` | `TagCounts(a mem.Allocator = context.allocator) map[string]int` |
| `(*Tree).CountsBy(key string) map[string]int` | `CountsBy(key string, a mem.Allocator = context.allocator) map[string]int` |
| `(*Tree).Find(route string) []*Leaf` | `Find(r route, a mem.Allocator = context.allocator) []*Leaf` |
| `(*Tree).String() string` | `String(a mem.Allocator = context.temp) string` |
| | `(*Tree).Free()`, which the library has no need of |

Paths are stored once (`path.vare`): the steps of a leaf are looked up in a table of the tree by a hash of the functions and of the names that `branch` gave, and a leaf holds the address of its path. The library does the same with the program counters of the call stack (`path.go`).

A nil `*Tree` works for `Tick`, `Len`, `Leaves`, `Free` and every function that reads; `At` on it is a panic, as an index out of range is.

### Reading (`read.vare`, `draw.vare`)

- **A line** (`path.vare`) is the leaves with one tag at one path: the library's `leafKey`. A path holds the line of its first tag in itself, and a block for every further tag; a leaf holds the address of its line. The functions that read walk the leaves in the order they grew and look at each line once (a number of the walk in the line says whether it was seen), as the library does with a map of `leafKey` for every call.
- **The text of a route is written once**, into memory of the tree, for each line, the first time `Routes` or `Counts` needs it (the library keeps it in its `path` in the same way). `Routes` returns these texts, and `Counts` has them as its keys: they are good until the tree is freed, and the caller frees only the list or the map. `Leaf.Route(a)` still writes a text of the caller's.
- **`CountsBy`**: a string value is the key as it lies in the leaf. Any other value is written as text into memory of the tree, once for each different text (`Tree.texts`): the library formats it with `encoding/json` for every leaf. A number is written as `encoding/json` writes a float (`appendNumber`, with Go's `internal/strconv`), a tag as a route names it. The package does not import `encoding/json`: a program with a `grow` statement would get the shapes of all its types (SPEC §21).
- **`Find`** counts the leaves first and returns one block; the library filters into a new tree and copies its leaves.
- **`String`**: the nodes of the drawing are one list of `a`, given back before the function returns. Two steps are one line when they have one name in one package, as in the library, which compares the names of two frames: two copies of a generic function are two functions here. A value of the metadata is written as `println` writes it (the library uses `%v`): a float in Go's `%g` form, a tag as a route names it.
- **Nothing is counted while the tree grows**: a count per line would be wrong after `Dump` forgets the leaves that it wrote (step 10.7), so the counts are taken from the leaves that the tree holds, as in the library.

## Waiting

| What | Step |
|---|---|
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

- `Routes` in `read.vare`: compares the text of a new route with the routes found so far, byte by byte (the comparison of strings of the runtime, listed there). A tree with thousands of different routes would want a table.
- `(*drawing).draw` and `metadata` in `draw.vare`: copy the indentation and the names into the text, and sort the few keys of a leaf by insertion.
- `appendNumber` in `read.vare` is `AppendFloat` of `internal/strconv`, listed there.
- `hashSteps` in `path.vare`: FNV-1a over the bytes of the addresses and names of the steps of a route. A route has a few steps, so the data is short; M25 measures whether a hash of 8 bytes at a time is faster.

Growing a leaf otherwise copies a few words and the bytes of its strings with the runtime's `memMove`, and `Leaf.HasRoute` is the runtime's matching of a route (`std/runtime/match.vare`, listed with the runtime in step 25.2). The filters (step 10.6) are listed here when they are ported.

## Tests

The package is no step of a route, so its tests are packages of their own, each with a `PORT.md` when it ports tests of the library:

| | Tests | From |
|---|---|---|
| `testdata/vtest/10.1-grow` | 7 | written for step 10.1 |
| `testdata/vtest/10.2-branch` | 11 | `branch_test.go` (9 of 11), and 2 of its own |
| `testdata/vtest/10.3-tree` | 22 | `destiny_test.go` (19 of 19), and 3 of its own |
| `testdata/vtest/10.5-read` | 8 | written for step 10.5: `CountsBy`, `Find`, `HasRoute` of a tree, the drawing with names and metadata, two paths with one route, the memory that reading takes, reading while threads grow |

The programs `testdata/run/10.1-outcomes`, `10.1-roots`, `10.1-no-fate`, `10.2-branch`, `10.3-threads` and `10.5-read` show the same as text.

`utils_test.go` of the library has three tests. `TestMatchRoute` is the table of matching, which the runtime does (`testdata/run/7.4-match` has its rows, since step 7.4). `TestFrameFromFunction` and `TestJoinTag` are about taking the name of a function of Go's runtime apart and putting a route together: the compiler names the steps, so there is nothing to port. The drawing cases of `dump_test.go` come with the functions they draw (`During`, `Dump`, `Load`: steps 10.6 and 10.7).
