# The tests of `rm4n0s/destiny` about whole games, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `ask_test.go`.

| | Tests there | Ported | Waiting |
|---|---|---|---|
| `ask_test.go` | 7 | 7 | |

Four tests are added: `TestSequels_CompareValuesAsJSON` (a number, a float and a string under one key, a tag, the two zeros and bools as values), `TestEnds_OfALoadedTree` (step 10.7: `Ends` and `Never` of a tree that was read back), `TestNever_OfEverythingThatTheProgramGrows` (`Never` without a route, which the library does not have) and `TestQuestions_InAnAllocator` (the forms whose names end in `In`).

Run them with `go run ./cmd/varemara test testdata/vtest/10.6-ask`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- The museum's script is a list of `act` values, and `Museum.step` calls `spot`, `catch`, `lose`, `alarm`, `steal` and `nobody`, which are functions and not closures. The routes are `Museum.step->catch->Guard.grab.Caught` where the library has `museum.step->catch.func1->guard.grab.Caught`.
- **Two takes** (since step 10.8). `heists` starts a take before each of its two heists (`Tree.Start`), the second in tick 6, and a sequel does not cross it: the sighting of tick 5 has no catch, though the next heist has one in tick 7. `TestSequels_OfATreeWithoutTakes` asks a part of the tree (`Filter(nil)`), which has no tape, as the library does: there the catch follows.
- **A tree that was read back** (since step 10.7): `reloaded` writes the tree with `Dump`, reads the recording with `Load`, and has the tree read its own recording back, so that the test goes on with both. The tape goes through the file with the leaves.
- A route that the program takes is written in the source (`Guard.look`, `Guard.grab.Caught`, `Museum.step->steal`); a tag alone, a route that nothing takes and half a name are `route("...")`.
- `told` of the library builds a string with `fmt`; here it writes into temporary memory.
- Every list and map that a question returns is freed by the test, under the leak check of the tests. A result with nothing in it is nil.

## Ported

| Test | What changed |
|---|---|
| `TestSequels_SayWhatCameOfEachLeaf` | the 11 rows with the library's answers, on the tree that recorded, on what `Load` reads of its recording, and on the tree after it read its own recording back |
| `TestSequels_CountAndMeasure` | the counts and the ticks of the two takes, on both trees; the empty route as a key; a route that nothing took gives nil |
| `TestSequels_OfATreeWithoutTakes` | a part without a tape: the catch of the second heist follows the sighting of the first |
| `TestNever_ListsWhatDidNotHappen` | four of its five rows, and the empty tree. The row without a route is `TestNever_OfEverythingThatTheProgramGrows`: `Never()` means every outcome of the program here, and nothing in the library |
| `TestEnds_CompareTheEndsOfRoutes` | the 11 rows; each part is freed |
| `TestQuestions_OfANilTree` | `SequelCounts` of a nil tree is nil |
| `TestSequels_WhileTheTreeGrows` | a thread of a `WaitGroup`; `Never()` is asked too; at the end every one of the 500 sightings has its catch in the same tick |
