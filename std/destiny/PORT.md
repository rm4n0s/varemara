# `destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: its `SPEC.md`, which says what every function does, and its Go files for the edge cases. SPEC §10 says what Varemara keeps and what it changes.

The package is built up over the steps of milestone M10. This file lists what is here, and what waits for which step.

## What differs

- **Growing is the language.** `Grow(tag, metadata...)` is the statement `grow Tag(key: value)`, with a tag that the signature of the function declares after `grows`. `Branch` is the builtin `branch` (SPEC §8.3), which names the step of its function for errors, leaves and places alike and returns no handle. `Fork` and `Here` are gone: a thread starts with the context of its starter, `here` and `resume` carry a route to a later moment, and assigning `context.fate` sets the root (SPEC §10.2).
- **The route is the compiler's.** The library reads the call stack of every `Grow` and compares it with the stack of its handle. Here every function that is a step has a frame, and the route of a leaf is the frames from the one that set `context.fate` to the one that grows (`runtime.LeafSteps`). So nothing of the library's path code (`path.go`, the program counters, the names resolved from them) is ported.
- **Memory.** `NewTree(a)` takes an allocator, and `Free` gives the tree and its leaves back (SPEC §17.1). The library never frees.
- **A leaf holds its metadata in a record of the runtime**, the one of an error without its steps, and not in a `map[string]any`: the values are those of `fail` (a bool, an integer, a float, a string, a tag). The getters come with step 10.3.
- **The functions of the package are no steps** (`//vare:nostep`), as those of `thread` and `sync`.
- **A tick is checked.** A line of a recording that names a tick past 1<<62, or a negative one on the tape, is wrong, and `FromJson` leaves out what names one; an input that replaces the inputs of earlier ticks does so run by run, where the library goes tick by tick. A text from outside cannot make the reading take longer than its length.

## Here (steps 10.1 to 10.9, and 26.8)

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
| `(*Tree).Filter(keep)` | `Filter(keep func(*Leaf) bool, a mem.Allocator = context.allocator) *Tree` |
| `Only(route)`, `Without(route)` | `Only(r route, a mem.Allocator = context.allocator) *Tree`, and `Without` the same |
| `During(first, last)`, `Around(route, before, after)`, `First(n)`, `Last(n)` | the same, each with `a mem.Allocator = context.allocator` at its end |
| `Tagged(tags ...string)` | the same, with the memory of `context.allocator`; `TaggedIn(a, tags...)` |
| `Where(key string, values ...any)` | the same; `WhereIn(a, key, values...)` |
| `Sequel`, `Sequel.Ticks` | the same; `Sequel.To` is a `route` |
| `Sequels(from, same string, to ...string) []Sequel` | `Sequels(from route, same string, to ...route) []Sequel`; `SequelsIn(a, ...)` |
| `SequelCounts(...) map[string]int` | `SequelCounts(from route, same string, to ...route) map[route]int`; `SequelCountsIn(a, ...)` |
| `Never(routes ...string) []string` | `Never(routes ...route) []route`, and without a route every outcome of the program; `NeverIn(a, ...)` |
| `Ends(ends ...string) (missing, extra []string)` | `Ends(ends ...route) (missing, extra []route)`; `EndsIn(a, ...)` |
| `(*Tree).Dump(w io.Writer) error` | `Dump(w io.Writer) cant DumpWriteFailed, TapeEncodeFailed` |
| `Load(r io.Reader) (*Tree, error)` | `Load(r io.Reader, a mem.Allocator = context.allocator) *Tree cant LoadDecodeFailed`, and the method `(*Tree).Load(r io.Reader) cant LoadDecodeFailed`, which adds to a tree |
| `TreeJson`, `PathJson`, `LeafJson`, `StackFrame` | the same fields with the same names; the values of `LeafJson.Metadata` are pointers; `(*TreeJson).Free()` |
| `(*Tree).ToJson() *TreeJson` | `ToJson(a mem.Allocator = context.allocator) *TreeJson` |
| `FromJson(tj TreeJson) *Tree` | `FromJson(tj *TreeJson, a mem.Allocator = context.allocator) *Tree` |
| `(*Tree).Start(v any)`, `(*Tree).Input(v any)` | the same |
| `(*Tree).Takes() []*Take` | `Takes(a mem.Allocator = context.allocator) []*Take`, and `FreeTakes(takes, a)` |
| `(*Tree).TakeAt(tick int) *Take` | `TakeAt(tick int, a mem.Allocator = context.allocator) *Take`, and `(*Take).Free()` |
| `Take.First`, `Take.Last` | the same |
| `(*Take).ReadStart(into any) (bool, error)` | `ReadStart(into any, a mem.Allocator = context.allocator) bool cant TapeDecodeFailed, TapeEncodeFailed` |
| `(*Take).ReadInput(tick int, into any) (bool, error)` | `ReadInput(tick int, into any, a mem.Allocator = context.allocator) bool cant TapeDecodeFailed, TapeEncodeFailed` |
| `(*Take).Diverged(replay *Tree) *Divergence` | `Diverged(replay *Tree, a mem.Allocator = context.allocator) *Divergence`, and `(*Divergence).Free()` |
| `Divergence.Tick`, `Missing`, `Extra []string` | the same; `Missing` and `Extra` are `[]route` |
| `StartJson`, `InputJson`, `TreeJson.Starts`, `TreeJson.Inputs` | the same fields with the same names |
| | `(*Tree).Free()`, which the library has no need of |
| | `(*Tree).Json(a)`, `destiny.TreeFromJson(data, a)`, `(*Leaf).Json(a)`, `(*Tree).LeafFromJson(data)`: Varemara's own (step 26.8, below) |

Paths are stored once (`path.vare`): the steps of a leaf are looked up in a table of the tree by a hash of the functions and of the names that `branch` gave, and a leaf holds the address of its path. The library does the same with the program counters of the call stack (`path.go`).

A nil `*Tree` works for `Tick`, `Len`, `Leaves`, `Free` and every function that reads; `At` on it is a panic, as an index out of range is.

### Reading (`read.vare`, `draw.vare`)

- **A line** (`path.vare`) is the leaves with one tag at one path: the library's `leafKey`. A path holds the line of its first tag in itself, and a block for every further tag; a leaf holds the address of its line. The functions that read walk the leaves in the order they grew and look at each line once (a number of the walk in the line says whether it was seen), as the library does with a map of `leafKey` for every call.
- **The text of a route is written once**, into memory of the tree, for each line, the first time `Routes` or `Counts` needs it (the library keeps it in its `path` in the same way). `Routes` returns these texts, and `Counts` has them as its keys: they are good until the tree is freed, and the caller frees only the list or the map. `Leaf.Route(a)` still writes a text of the caller's.
- **`CountsBy`**: a string value is the key as it lies in the leaf. Any other value is written as text into memory of the tree, once for each different text (`Tree.texts`): the library formats it with `encoding/json` for every leaf. A number is written as `encoding/json` writes a float (`appendNumber`, with Go's `internal/strconv`), a tag as a route names it. The package does not import `encoding/json`: a program with a `grow` statement would get the shapes of all its types (SPEC §21).
- **`Find`** counts the leaves first and returns one block; the library filters into a new tree and copies its leaves.
- **`String`**: the nodes of the drawing are one list of `a`, given back before the function returns. Two steps are one line when they have one name in one package, as in the library, which compares the names of two frames: two copies of a generic function are two functions here. A value of the metadata is written as `println` writes it (the library uses `%v`): a float in Go's `%g` form, a tag as a route names it.
- **Nothing is counted while the tree grows**: a count per line would be wrong after `Dump` forgets the leaves that it wrote (step 10.7), so the counts are taken from the leaves that the tree holds, as in the library.

### Filters and questions (`filter.vare`, `ask.vare`)

- **A part is a copy** (`part`): a tree in memory of the allocator given, with a copy of every leaf that it has, of the metadata of each (`runtime.CloneRecord`), and with paths and lines of its own. The library's part shares the leaves of its tree, which the collector keeps; here a leaf belongs to one tree, so that a part is freed by itself, in any order with its tree, and a leaf that grows on it is a leaf like the others. A part costs one block for each leaf and one more for each leaf with metadata. A chain of filters makes a tree for every link: it is written with an arena or with `context.temp`.
- **The allocator and `...`** (SPEC §11.2): `Filter`, `Only`, `Without`, `During`, `Around`, `First` and `Last` have the allocator as their last parameter. `Tagged`, `Where`, `Sequels`, `SequelCounts`, `Never` and `Ends` end with a `...` parameter: they take `context.allocator`, and each has a form whose name ends in `In` with the allocator first.
- **`Filter` calls `keep` without the mutex**, on the leaves that the tree had when it was called, as the library does. The other filters choose without calling anything of the program.
- **`Only`, `Without`, `Around`** work out whether a route has the route once for each line (`along`), where the library has a map of `leafKey` for each call (`routeMatcher`). `Around` sorts the ticks of the route only when they are not in order, which they are in a tree that recorded.
- **`Where` and the key of `Sequels`** compare values as JSON without writing JSON (`value`, `sameValue`): a number of any type as a float64, -0 and 0 as two values (the library formats them as "-0" and "0"; until the review of M19 they were one here), NaN and the infinities as the words that `Dump` writes for them, a tag as the string that names it. A value given to `Where` is read by the kind of its type (`runtime.TypeOf`), so a number of a type with a name is a number. The library formats both sides as text (`canonical`). nil equals the `null` of a recording of the library (since step 19.15). What else metadata cannot hold, a struct, a slice, a map, a pointer, equals nothing: the library compares those as the JSON they become, and a tree loaded from one of its recordings can hold them (step 10.7 says what such a value is here). Such a value of a loaded leaf is no string for `Where` and `Sequels`, also when a string has the same text.
- **`Sequels`** fills its result from the last leaf to the first, as the library does, in one block that it counted first. The latest answer for each value is a map of the allocator, freed before the function returns, with a key (`valueKey`) that is the number, or the text; the text of a tag is written into the tree once (`Tree.written`, with the texts of `CountsBy`). **A sequel does not yet stop at the start of a take**: the tape is step 10.8.
- **`Never()` without a route** is every tag that a `grow` statement of the program grows (`runtime.Outcomes`, a constant list that the compiler writes into a program that asks), compared by the tag and not by its name. The library has no such list: its guide tells a game to keep one (`sim.Tags`). With routes it is the library's.
- **`Ends`** takes what is no extra route out of the list of `Routes`; `endsRoute` is the library's.
- **Nothing to report is nil**: a part of a nil tree, `Sequels` and `SequelCounts` with no leaf along `from`, `Never` when everything happened, each of the two lists of `Ends`. The library returns an empty map from `SequelCounts`.

### The file (`dump.vare`, `load.vare`, `loaded.vare`, `json.vare`, `rawvalue.vare`)

- **The format is the library's**: one line of JSON for each call of `Dump`, a `TreeJson` with the paths of its leaves and the leaves. `testdata/vtest/10.7-compat` and `internal/destinycompat` hold both directions to the Go package itself.
- **The line is written and read by hand**, not by `encoding/json`, which the library uses: a program with that package gets the shape of every type that it puts into an interface (SPEC §21), and every program with a `grow` statement has `destiny`. `lineWriter` writes what Go's `Marshal` writes for a `TreeJson` (the keys of the metadata sorted, the escapes of a string and the form of a number through `internal/jsonwire` and `appendNumber`); a test compares it with `json.Marshal` of `ToJson`. `lineReader` checks that a value is JSON, finds `Paths` and `Leaves` wherever they stand, and takes what Go's `Unmarshal` takes: names in any case, members it does not know, `null` for nothing, the last of two members with one name.
- **`Load` returns a tree or an error**, since a function returns its results or an error and never both (SPEC §9.1). The library returns the tree of the lines before a broken one together with the error. Here the function `Load` frees its tree when it fails, and the method `(*Tree).Load` adds to a tree that the caller made, which then has the lines before the broken one. The error has the number of the line (`line`) and what was wrong (`why`).
- **`Dump` has one failure.** The library's `TagDumpEncodeFailed` cannot happen: every value of metadata has a form in the file. The error of the writer is not kept in the error of `Dump` (SPEC P6); the metadata `leaves` says how many leaves the tree kept.
- **`Dump` frees the leaves that it wrote.** In the library a leaf that the program still holds lives on; here it is memory of the tree, and is not to be read after the dump.
- **A leaf that was read back** (`loaded.vare`) has a path of steps and a line like any other: the tree makes a description for each step that the file names and a tag for each name, in its own memory and each once, so every function that reads a tree works on it unchanged. The library keeps the frames as text in the same way (`kindLoaded`). A part of such a tree makes these for itself (`adopt`), so it still does not need its tree. `TagFunc` of such a leaf is the last step of its route.
- **A frame** has the function, the type it is a method of, and the last part of the import path of its package, as Go's runtime names a function. `Type.method` and `outer.func1` are both written as a `StructName` and a `FuncName`: the name alone does not tell them apart, and the route reads the same (the library has the same limit the other way round). A frame that was read is written back as it was read.
- **Numbers.** A whole number of a file is an integer (`Int`), any other a float; the library reads every number as a `float64`. A float that JSON has no form for is written as the word for it, as the library writes it.
- **A value that metadata cannot hold**, an object, an array or `null`, which a recording of the Go package may have, is kept as the string of its JSON behind a mark (`rawvalue.vare`): `String` returns the JSON, `CountsBy` counts it as that text, as the library does, the drawing writes it, and `Dump` writes it back as the value that it was.
- **Not taken from a file:** a leaf whose path is no path of its line, or a path without steps, makes the line wrong (the library gives such a leaf the route of its tag alone). Brackets that do not match are found at the end of the file, as a line that is not finished.
- **`ToJson`** makes the `TreeJson` and everything in it, the names too, in one arena over its allocator, which `(*TreeJson).Free` gives back. A value of the metadata is a pointer to a copy of the value, which `encoding/json` writes as the value. `FromJson` reads a value whether it is such a pointer or the value itself.
- **`Never()` and a tree that was read back**: a leaf of a file has the name of its tag and no more, so it is the outcome with that name at that function.

### The tape (`tape.vare`)

Ported from `tape.go`: the starts of the takes and the runs of equal inputs, each sorted by its tick; `setStart`, `runAt`, `clearInput`, `setInput`, `failInput`, the joining of two tapes after a dump that failed, and how the takes are cut out of them.

- **The values are JSON**, written by `encoding/json` when `Start` or `Input` is called, into memory of the tree. This is the one place where `destiny` uses that package; the compiler writes the shapes that it reads only into a program that reaches one of its functions (SPEC §21), so a program without a tape does not get them. The line of `Dump` is still written by hand: the tape goes into it as the bytes that it is.
- **A value that JSON cannot hold** is not on the tape. The library keeps the error of its encoder, with the route of `Tree.Start` or `Tree.Input`, and returns it from `ReadStart`, `ReadInput` and `Dump`. Here an error is not kept to be returned by another function (a function fails with a tag of its own, SPEC §9.1): the tree keeps the tick, and `ReadStart`, `ReadInput` and `Dump` each fail with their own `TapeEncodeFailed` and that tick. `Dump` says it once, after it wrote everything else.
- **A take is a copy** in an arena of its own (`Takes(a)`, `TakeAt(tick, a)`): its start value, its runs, the ticks that failed, and for each of its leaves the tick and the line. The library's take holds slices that the garbage collector keeps; here `Dump` frees what it wrote, so a take cannot point into the tree's tape. The text of a route is still the tree's (`Diverged` asks the tree for it), so a take is used while its tree lives.
- **`ReadStart` and `ReadInput` take an allocator**, since `json.Unmarshal` does (SPEC §17.1): the strings and slices of what they fill are blocks of it.
- **A divergence** is one arena with its two lists and a copy of each route, freed with `Free`; it needs neither tree.
- **`TapeDecodeFailed`** has the tag of the error of `encoding/json` under `cause`; the library wraps that error.
- **In the file** the tape is `"Starts"` and `"Inputs"` of a line, each left out when it is empty, with `Tick` and `Repeat` left out when zero, as the library's `omitempty` does. `Load` takes them from any line, and a later line replaces the input of a tick, as there. Both directions are held to the Go package by `testdata/vtest/10.7-compat` and `internal/destinycompat`.
- **`Sequels`** does not cross the start of a take (`ask.vare`), as in the library.

### A tree and a leaf as JSON (`leafjson.vare`)

Varemara's own (step 26.8, SPEC §10.3): the library has `ToJson` and `FromJson`, and leaves the text to `encoding/json`. The form is that of its `TreeJson`, so that the Go package loads the line that `tree.Json` writes, and `TreeFromJson` reads a line of the Go package (`internal/destinycompat`, `testdata/run/26.8-tree-json`).

- **The writer is that of `Dump`** (`line`, `tickAndMetadata`, `frame`), without the end of the line, and `Json` frees nothing. The text of one leaf is a `LeafJson` with `Tag` first and `StackFrames` where the `Path` of a line stands.
- **The reader is that of `Load`.** `TreeFromJson` reads the text as one line. Paths with the same names are one path of the tree, so a line of the Go package that has a path twice (two places of one function) is written back with one; its routes and its leaves are the same.
- **The limits** (SPEC §9.8): 1 MB of text, 1024 steps in a path and 1024 values in a leaf, counted before a tree is made. `Load` has none, since a file is the program's own.
- **A leaf is checked whole before the tree gets any of it** (`leafText`, `checkMetadata`, `checkFrames`), so a text that is refused leaves the tree as it was, its tables of names included.

## The command

The library's command, `cmd/destiny`, is the program `std/destiny/cmd/destiny` (step 19.15), which `varemara destiny` builds and runs. It has a `PORT.md` of its own.

## The ledger of the tests

`Tree.HasRoute`, `Find`, `Only`, `Ends` and `Leaf.HasRoute` tell the runtime which outcome a test asked for (`runtime.MarkOutcome`), when a ledger is open (`varemara test`, SPEC §15): the tag of each leaf that is along a route which ends with that tag and names the function before it. The library's `AI_GUIDE.md` has the ledger as helpers of a test package (`grew`, `tested`); here it is the one of `std/testing`, which asks for the tags of the `cant` lists in the same way. Outside a test nothing is marked, and `HasRoute` of a tree stops at its first leaf as before.

## Left out

- `Here`, `Fork`, `Branch` as methods: the language has them.
- `LogValue`: every program with a `grow` statement has `destiny`, and would have `log/slog` and the shapes of `encoding/json` with it. A program logs the `TreeJson`: `slog.Info("frame", "tree", tree.ToJson())`, whose object has the same keys (`TestSlog_ALoggedTreeIsRebuilt` in `testdata/vtest/10.7-dump`).
- `Leaf.StackFrames`, as a list: a route is read as text (SPEC §9.3); `ToJson` has the frames of every path.

## SIMD

The functions of this package whose work is a loop over bytes (SPEC §17.4). What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

- `Routes` in `read.vare`: compares the text of a new route with the routes found so far, byte by byte (the comparison of strings of the runtime, listed there). A tree with thousands of different routes would want a table.
- `(*drawing).draw` and `metadata` in `draw.vare`: copy the indentation and the names into the text, and sort the few keys of a leaf by insertion.
- `appendNumber` in `read.vare` is `AppendFloat` of `internal/strconv`, listed there.
- `hashSteps` in `path.vare`: FNV-1a over the bytes of the addresses and names of the steps of a route. A route has a few steps, so the data is short; there is no version (`docs/SIMD.md`).

- `TaggedIn` in `filter.vare`: compares the tag of every leaf with each of the names given, as strings.
- `sameValue` in `filter.vare`: compares two texts, and a tag with a string in three pieces.
- `sortInts` and `searchInts` in `filter.vare`: the ticks of a route, sorted and searched; `Around` asks `searchInts` once for each leaf.
- `part` in `filter.vare`: copies each leaf and its record (`runtime.CloneRecord`, a `memMove`).
- `endsRoute` in `ask.vare`: compares the end of a route with a text.
- `neverGrown` in `ask.vare`: looks for each outcome of the program in the list of the tags of the tree, a loop over addresses.
- `(*lineWriter).str` and `path` in `dump.vare` are `AppendString` and `AppendEscaped` of `internal/jsonwire`, listed there; `value` is `AppendInt` and `AppendFloat` of `internal/strconv`.
- `(*Tree).read` in `load.vare`: looks at every byte of the file once to find where a value ends (quotes, backslashes and brackets). Inside a string it passes to the next quote or backslash with `bytescan.QuoteRun` (step 25.10).
- `(*lineReader).skip`, `token` and `number` in `load.vare`: the check that a value is JSON, byte by byte; `token` looks for the end of a string with `bytescan.QuoteRun` (step 25.10) and is then `Unquote` of `internal/jsonwire`.
- `keyIs` in `load.vare`: compares a key with a name, letters of either case.
- `sameBytes` in `tape.vare`: compares the JSON of an input with that of the tick before, byte by byte; it runs once for every `Input`. It is the comparison of the runtime (`bytealg.Equal`, step 25.10).
- `copyValue` and `arenaBytes` in `tape.vare`: copy the JSON of a value (the runtime's `memMove`).
- `sortRoutes` in `tape.vare`: sorts the few routes of one tick of a divergence, by insertion, comparing strings.
- `(*lineWriter).tape` in `dump.vare`: copies the JSON of each value into the line.
- `runtime.MarkOutcome`, which the questions call while a ledger is open: compares the end of the route with the name of the tag, and looks for the tag in the list of the package, a loop over addresses. It runs in tests only.

- `overTree`, `count`, `checkMetadata` and `checkFrames` in `leafjson.vare`: walk the members of a text through `member`, `element` and `skip` of `load.vare`.

Growing a leaf otherwise copies a few words and the bytes of its strings with the runtime's `memMove`, and `Leaf.HasRoute` is the runtime's matching of a route (`std/runtime/match.vare`, listed with the runtime in step 25.2).

## Tests

The package is no step of a route, so its tests are packages of their own, each with a `PORT.md` when it ports tests of the library:

| | Tests | From |
|---|---|---|
| `std/destiny/cmd/destiny` | 8 | `cmd/destiny/main_test.go` (5 of 5), and 3 of its own |
| `testdata/vtest/10.1-grow` | 7 | written for step 10.1 |
| `testdata/vtest/10.2-branch` | 12 | `branch_test.go` (9 of 11; one more is in `10.3-tree`, one is left out), and 3 of its own |
| `testdata/vtest/10.3-tree` | 23 | `destiny_test.go` (19 of 19), 1 of `branch_test.go`, and 3 of its own |
| `testdata/vtest/10.5-read` | 8 | written for step 10.5: `CountsBy`, `Find`, `HasRoute` of a tree, the drawing with names and metadata, two paths with one route, the memory that reading takes, reading while threads grow |
| `testdata/vtest/10.6-filter` | 7 | `filter_test.go` (6 of 6), and 1 of its own |
| `testdata/vtest/10.6-ask` | 11 | `ask_test.go` (7 of 7), and 4 of its own |
| `testdata/vtest/10.7-dump` | 21 | `dump_test.go` (10 of 11), and 11 of its own |
| `testdata/vtest/10.7-compat` | 3 | written for steps 10.7 and 10.8: three recordings of the Go package, one with a tape, read here |
| `testdata/vtest/10.8-tape` | 21 | `tape_test.go` (21 of 21) |
| `testdata/vtest/10.9-fork` | 8 | `fork_test.go` (8 of 8) |
| `testdata/vtest/10.9-ledger` | 7 | written for step 10.9: the ledger of outcomes, which fails for the four of ten that no test asks for by a route |
| `testdata/vtest/26.8-json` | 13 | written for step 26.8: a tree and a leaf as JSON and back, what is refused, hostile texts, the memory |
| `testdata/vtest/26.8-ticks` | 4 | the ticks of a recording that are out of range, and inputs that replace long runs |
| `testdata/vtest/26.8-raw` | 1 | a string that starts with the mark of a value that metadata cannot hold |

The programs `testdata/run/10.1-outcomes`, `10.1-roots`, `10.1-no-fate`, `10.2-branch`, `10.3-threads`, `10.5-read`, `10.6-filters`, `10.6-never`, `10.7-recording`, `10.8-tape`, `10.8-replay` and `26.8-tree-json` show the same as text, and `examples/outcomes` is a whole small game: a grid, a behaviour tree named with `branch`, an event that opens a door a tick later, a tape, and a replay.

Every test file of the library is ported now, but `bench_test.go` (benchmarks come with `testing.B`, SPEC P37) and what the tables of the `PORT.md` files leave out: a handle of `Branch`. `internal/destinycompat` is the test in Go that the Go package and this one read each other's recordings.

`utils_test.go` of the library has three tests. `TestMatchRoute` is the table of matching, which the runtime does (`testdata/run/7.4-match` has its rows, since step 7.4). `TestFrameFromFunction` and `TestJoinTag` are about taking the name of a function of Go's runtime apart and putting a route together: the compiler names the steps, so there is nothing to port. 
