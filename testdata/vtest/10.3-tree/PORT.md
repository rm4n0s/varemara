# The tests of `rm4n0s/destiny` about the tree, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `destiny_test.go`.

| | Tests there | Ported | Waiting |
|---|---|---|---|
| `destiny_test.go` | 19 | 15 | 4, for step 10.5 |

Three tests are added for what the library does not show from outside: `TestPath_IsSharedByItsLeaves`, `TestLeaves_IsACopy` and `TestTick_NumbersTheFrames`.

Run them with `go run ./cmd/varemara test testdata/vtest/10.3-tree`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- `g.fate.Grow("LowHealth", "hp", ai.hp)` is `grow LowHealth(hp: ai.hp)` in a function that declares `grows LowHealth`. The game holds no tree in its functions: `Game.Tick` sets `context.fate`.
- Because `Game.Tick` sets the fate, the routes start with it, as in the library, where the test that made the tree is the root and is left out. A test that grows by itself sets `context.fate`, and its name is the first step (SPEC §8.5).
- A route that the test expects is written in the source, `Game.Tick->EnemyAI.decide->EnemyAI.flee.LowHealth`, and so checked against the calls of the program (SPEC §8.6); a route with the name of a test in it, or one that must not be found, is `route("...")`.
- `tree.Routes()`, `tree.HasRoute(r)` and `tree.Find(r)` come with step 10.5: until then the helpers `wantRoutes` and `hasRoute` and a loop do their work with `Len`, `At` and `Leaf.HasRoute`.
- `l.Metadata["hp"]` is `l.Int("hp")`, with the type in the name of the method, as for an error (SPEC §9.2).
- `&Game{...}` is a variable of the test, since a function cannot return the address of a literal (SPEC §11.2): there is no `NewGame`.

## Ported

| Test | What changed |
|---|---|
| `TestATreeGrowsManyBranches` | none |
| `TestRoutes_ListEachPathOnce_LeavesKeepEveryOne` | the attacks are found with a loop over `Leaves()` |
| `TestLeaf_RouteAndStackFrames` | as `TestLeaf_Route`: the route, and the tag with its function (`Tag`, `TagFunc`). The list of frames is not kept (SPEC §9.3) |
| `TestHasRoute_MatchesWholeNamesOnly` | the 17 rows of the library, as a table in their order |
| `TestRoot_IsTheDeepestFunctionSharedWithNewTree` | as `TestRoot_IsTheFunctionThatSetsTheFate`: where the tree is made does not matter here |
| `TestRoot_IsTheSameWhoeverAsks` | none |
| `TestGrow_InTheFunctionThatMadeTheTree` | as `TestGrow_InTheFunctionThatSetTheFate`; the test function has a `grows` list |
| `TestGrow_InAClosure` | the route has the test in front |
| `TestGrow_TwoCallSitesInOneFunctionAreOneRoute` | the drawing is not compared yet (step 10.5); the two leaves are read |
| `TestGrow_Metadata` | a leaf without metadata, and one with a value of every kind. A key without a value and a value without a key cannot be written |
| `TestNilTree_DoesNothing` | what a tree has so far: `grow`, `Tick`, `Len`, `Leaves`, `Free` |
| `TestGrow_KeepsAStackDeeperThanTheBuffer` | as `TestGrow_KeepsARouteDeeperThanTheBuffer`: 300 steps, where 64 are read without memory |
| `TestRoute_OfGenericFunctionsHasNoTypeArguments` | none |
| `TestTree_IsSafeForConcurrentUse` | 8 threads of a `WaitGroup`, 200 rounds each; `branch("worker")` in a function of its own; the reads are `Len`, `At` and `Leaf.HasRoute` |
| `TestRoute_HasEveryFunctionOnTheWay` | none |

## Waiting

| Test | For |
|---|---|
| `TestString_DrawsTheTree`, `TestString_CountsRepeatedLeaves` | `String`, step 10.5 |
| `TestCounts_HowOftenEachRouteAndEachTagGrew`, `TestCounts_TwoCallSitesInOneFunctionAreOneRoute` | `Counts`, `TagCounts`, step 10.5 |
