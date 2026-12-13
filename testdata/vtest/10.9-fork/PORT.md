# The tests of `rm4n0s/destiny` about `Fork`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `fork_test.go`.

| | Tests there | Ported |
|---|---|---|
| `fork_test.go` | 8 | 8 |

Run them with `go run ./cmd/varemara test testdata/vtest/10.9-fork`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- **There is no `Fork`** (SPEC §10.2). A route goes on somewhere else in two ways: `here()` keeps the route of a function as a place, and `resume` runs a handler under it, for an event that is handled later; and a thread goes on with the route of the function that started it, by itself.
- **The test sets `context.fate`**, so every route has the name of its test in front, as in the other ported tests (`testdata/vtest/10.2-branch/PORT.md`). The world holds no tree.
- **The function that empties the queue is not in the route** (SPEC §8.4, P9). The library's route of an event goes on with the frames in which it was handled, `...->World.overlap->World.dispatch->World.onEnter.DoorOpened`; here what a `resume` block calls stands directly below the place: `...->World.overlap->World.onEnter.DoorOpened`.
- **`go f(tree.Fork())`** is `thread.Start(func() cant { f() })`: the function literal is a step, `World.plan.func1`, where the library's route goes from `World.plan` to `World.think`. The package `thread` is no step.
- **A thread that is started and joined is on the tree** (SPEC §17.5): `thread.Start` and `Join` grow `Started` and `Joined` under the route of the function that calls them, so the three tests with such a thread have these routes beside the world's, `World.plan.Started` and `World.plan.Joined`. The library records nothing for a `Fork`.
- **A thread always has the route of its starter** when `thread.Start` or a `WaitGroup` starts it: there is nothing to forget. The test about a goroutine that was started without `Fork` starts its thread with the runtime's own `runtime.StartThread`, which gives a thread the tree of its starter and nothing of its route.
- The outcomes of the world are in `world.vare`, so the ledger of the tests asks for each of them (SPEC §15): `wantRoutes` compares the routes of the tree as text and asks the tree for each with `HasRoute`.

## Ported

| Test | What changed |
|---|---|
| `TestFork_CarriesThePathThroughAQueue` | the route of the door has no `World.dispatch` |
| `TestFork_AnEventHandledInALaterFrameHasTheSameRoute` | the same; both doors open in tick 1, the first with the route of frame 1 |
| `TestFork_CarriesThePathToAGoroutine` | a thread; the route has `World.plan.func1` |
| `TestFork_WithoutItAGoroutineStartsItsOwnRoute` | a thread of the runtime alone: `bareThink->World.think.PathFound` |
| `TestFork_AWaitGroupDoesNotAppearInTheRoute` | none: `World.planMany->World.planMany.func1->World.search.Searched`, four times |
| `TestFork_UsedWhereItWasMadeAddsNothing` | a place that is resumed in the function that made it: the leaf of the block and the leaf of a function called in it have the route of that function, once |
| `TestFork_OfAForkKeepsBothParents` | a thread that starts a thread: the route has both function literals and `World.relay` |
| `TestFork_OfABranchKeepsTheName` | the function literal names itself `Orc` with `branch` and starts the thread: `Orc->...func2->World.think.PathFound` |
