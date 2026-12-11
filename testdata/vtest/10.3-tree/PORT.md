# The tests of `rm4n0s/destiny` about the tree, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `destiny_test.go`.

| | Tests there | Ported | Waiting |
|---|---|---|---|
| `destiny_test.go` | 19 | 19 | |
| `branch_test.go` | 11 | 1 here, `TestOnly_KeepsOnePartOfTheTree`, which needs this game; the others are `testdata/vtest/10.2-branch` | |

Three tests are added for what the library does not show from outside: `TestPath_IsSharedByItsLeaves`, `TestLeaves_IsACopy` and `TestTick_NumbersTheFrames`.

Run them with `go run ./cmd/varemara test testdata/vtest/10.3-tree`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- `g.fate.Grow("LowHealth", "hp", ai.hp)` is `grow LowHealth(hp: ai.hp)` in a function that declares `grows LowHealth`. The game holds no tree in its functions: `Game.Tick` sets `context.fate`.
- Because `Game.Tick` sets the fate, the routes start with it, as in the library, where the test that made the tree is the root and is left out. A test that grows by itself sets `context.fate`, and its name is the first step (SPEC §8.5).
- A route that the test expects is written in the source, `Game.Tick->EnemyAI.decide->EnemyAI.flee.LowHealth`, and so checked against the calls of the program (SPEC §8.6); a route with the name of a test in it, or one that must not be found, is `route("...")`.
- `tree.Routes()`, `tree.Counts()`, `tree.TagCounts()` and `tree.Find(r)` return a list or a map that the test frees; a route in them is memory of the tree. `wantRoutes` compares `tree.Routes()` with the routes it is given, and asks the tree for each with `HasRoute` (since step 10.9): the ledger of the tests counts a route that a tree was asked for, and no text that a test compares (SPEC §15).
- `l.Metadata["hp"]` is `l.Int("hp")`, with the type in the name of the method, as for an error (SPEC §9.2).
- `&Game{...}` is a variable of the test, since a function cannot return the address of a literal (SPEC §11.2): there is no `NewGame`.

## Ported

| Test | What changed |
|---|---|
| `TestATreeGrowsManyBranches` | none |
| `TestRoutes_ListEachPathOnce_LeavesKeepEveryOne` | none |
| `TestLeaf_RouteAndStackFrames` | as `TestLeaf_Route`: the route, and the tag with its function (`Tag`, `TagFunc`). The list of frames is not kept (SPEC §9.3) |
| `TestHasRoute_MatchesWholeNamesOnly` | the 17 rows of the library, as a table in their order |
| `TestRoot_IsTheDeepestFunctionSharedWithNewTree` | as `TestRoot_IsTheFunctionThatSetsTheFate`: where the tree is made does not matter here |
| `TestRoot_IsTheSameWhoeverAsks` | none |
| `TestGrow_InTheFunctionThatMadeTheTree` | as `TestGrow_InTheFunctionThatSetTheFate`; the test function has a `grows` list |
| `TestGrow_InAClosure` | the route has the test in front |
| `TestGrow_TwoCallSitesInOneFunctionAreOneRoute` | the test is the first step of the route and of the drawing; the two leaves are read too |
| `TestGrow_Metadata` | a leaf without metadata, and one with a value of every kind. A key without a value and a value without a key cannot be written |
| `TestNilTree_DoesNothing` | what a tree has so far: `grow`, `Tick`, `Len`, `Leaves`, `Free`, the functions that read, and the drawing |
| `TestGrow_KeepsAStackDeeperThanTheBuffer` | as `TestGrow_KeepsARouteDeeperThanTheBuffer`: 300 steps, where 64 are read without memory |
| `TestRoute_OfGenericFunctionsHasNoTypeArguments` | none |
| `TestTree_IsSafeForConcurrentUse` | 8 threads of a `WaitGroup`, 200 rounds each; `branch("worker")` in a function of its own; every round asks `HasRoute`, and every fiftieth draws the tree (the library draws in every round) |
| `TestRoute_HasEveryFunctionOnTheWay` | none |
| `TestOnly_KeepsOnePartOfTheTree` (`branch_test.go`) | each part is freed; `Only("RareDrop").During(1, 1)` is a chain in temporary memory |
| `TestString_DrawsTheTree`, `TestString_CountsRepeatedLeaves` | none (step 10.5) |
| `TestCounts_HowOftenEachRouteAndEachTagGrew` | the maps are read key by key, and the order of the counts is compared with `Routes`. Counting a part of the tree (`Only`, `During`) comes with the filters, step 10.6 |
| `TestCounts_TwoCallSitesInOneFunctionAreOneRoute` | two `grow` statements of one function are one path here (the library has two paths with one route) |
