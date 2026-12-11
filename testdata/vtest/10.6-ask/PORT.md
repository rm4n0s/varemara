# The tests of `rm4n0s/destiny` about whole games, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `ask_test.go`.

| | Tests there | Ported | Waiting |
|---|---|---|---|
| `ask_test.go` | 7 | 7, without takes | a sequel that does not cross the start of a take (step 10.8) |

Three tests are added: `TestEnds_OfALoadedTree` (step 10.7: `Ends` and `Never` of a tree that was read back), `TestNever_OfEverythingThatTheProgramGrows` (`Never` without a route, which the library does not have) and `TestQuestions_InAnAllocator` (the forms whose names end in `In`). `TestSequels_OfATreeWithoutTakes` of the library is `TestSequels_CompareValuesAsJSON` here, with a tag, the two zeros and bools as values added: its first half is what every row of the table expects until the tape exists.

Run them with `go run ./cmd/varemara test testdata/vtest/10.6-ask`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- The museum's script is a list of `act` values, and `Museum.step` calls `spot`, `catch`, `lose`, `alarm`, `steal` and `nobody`, which are functions and not closures. The routes are `Museum.step->catch->Guard.grab.Caught` where the library has `museum.step->catch.func1->guard.grab.Caught`.
- **No takes yet.** `heists` of the library starts a second take in tick 6 (`Tree.Start`), and a sequel does not cross it. The tape is step 10.8: until then the tree is one game, and the expected sequels are the ones of the library's `TestSequels_OfATreeWithoutTakes`, where the catch of tick 6 follows the sighting of tick 5. Step 10.8 adds the take and the library's expectations.
- A route that the program takes is written in the source (`Guard.look`, `Guard.grab.Caught`, `Museum.step->steal`); a tag alone, a route that nothing takes and half a name are `route("...")`.
- `told` of the library builds a string with `fmt`; here it writes into temporary memory.
- Every list and map that a question returns is freed by the test, under the leak check of the tests. A result with nothing in it is nil.

## Ported

| Test | What changed |
|---|---|
| `TestSequels_SayWhatCameOfEachLeaf` | the 11 rows, on the tree that recorded and on the same tree after `Dump` and `Load` (since step 10.7); in four of them the leaf of tick 5, or of tick 2, has a sequel in the second heist, since nothing says where it began |
| `TestSequels_CountAndMeasure` | the counts and the ticks of one game without takes, on both trees; the empty route as a key; a route that nothing took gives nil |
| `TestSequels_OfATreeWithoutTakes` | as `TestSequels_CompareValuesAsJSON`: its first half is the first row of the table above, its second half the number, the float and the string under one key |
| `TestNever_ListsWhatDidNotHappen` | four of its five rows, and the empty tree. The row without a route is `TestNever_OfEverythingThatTheProgramGrows`: `Never()` means every outcome of the program here, and nothing in the library |
| `TestEnds_CompareTheEndsOfRoutes` | the 11 rows; each part is freed |
| `TestQuestions_OfANilTree` | `SequelCounts` of a nil tree is nil |
| `TestSequels_WhileTheTreeGrows` | a thread of a `WaitGroup`; `Never()` is asked too; at the end every one of the 500 sightings has its catch in the same tick |
