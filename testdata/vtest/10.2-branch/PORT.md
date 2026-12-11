# The tests of `rm4n0s/destiny` about `Branch` and `Here`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `branch_test.go`.

| | Tests there | Ported | Left out |
|---|---|---|---|
| `branch_test.go` | 11 | 10: 9 here, and `TestOnly_KeepsOnePartOfTheTree` in `testdata/vtest/10.3-tree`, which has its game | 1 |

Two tests are added for what the library does not have: `TestBranch_TheRootHasAName` and `TestBranch_AnErrorHasTheNames`.

Run them with `go run ./cmd/varemara test testdata/vtest/10.2-branch`.

## How a test is ported

- `t = t.Branch(name)` is the statement `branch(name)` (SPEC §8.3): no handle is passed on, and a function that is called below has the name in its route by itself.
- `tree.Grow("Opened")` is `grow Opened()` in a function that declares `grows Opened`.
- The test sets `context.fate = tree`. The library starts the routes of a test below the test, which made the tree; here the function that sets the fate is the first step (SPEC §8.5), so every expected route has the name of its test in front. The rest of each route is the library's, letter for letter.
- `fate := s.fate.Here()` at the frame function is `context.fate = s.fate` there (SPEC §10.2).
- `tree.Fork()` for an event is `here()`, and the handler runs in `resume` (SPEC §8.4).
- A literal like `&Node{Children: []*Node{...}}` that a function returns would be memory of that function (SPEC §11.2): the scene and the behaviour tree are built in a struct that the test holds.
- A leaf of the behaviour tree answers with a `bool` field, where the library has a function for it.
- `wantRoutes` compares the different routes of the tree in the order they first grew, as the library's does, with `tree.Routes()` (since step 10.5), and asks the tree for each with `HasRoute` (since step 10.9, for the ledger of the tests, SPEC §15).
- The drawings of the tree that two tests also compare (`tree.String()`) have the test as their first line, as the routes have it as their first step (since step 10.5).

## Ported

| Test | What changed |
|---|---|
| `TestBranch_NamesTheNodesOfASceneGraph` | the test is the first step |
| `TestBranch_WithoutItEveryNodeLooksTheSame` | none |
| `TestBranch_NamesTheNodesOfABehaviourTree` | the test is the first step |
| `TestBranch_AnotherRunOfTheSameTreeTakesAnotherPath` | none |
| `TestBranch_AgainInTheSameFunctionAddsANameBelow` | three calls of `branch` in one function, in place of `Branch` on its own handle |
| `TestBranch_FunctionsCalledBelowItFollowTheName` | the function literal calls `branch` itself |
| `TestHere_StartsTheRoutesAtTheFrameFunction` | `tree.Find(route)` is the number of leaves, since the tree has one route |
| `TestHere_WithoutItTheEngineIsInTheRoute` | none |
| `TestHere_OnAForkKeepsThePathOfTheFork` | the place is kept by the function literal that sends, and the handler runs in a `resume` block inside the frame of the engine |

## Left out

| Test | Why |
|---|---|
| `TestBranch_ReturnsTheSameHandleForTheSamePlace` | there are no handles: a name is a frame of its function |
