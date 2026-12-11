# The tests of `rm4n0s/destiny` about the filters, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `filter_test.go`.

| | Tests there | Ported | Waiting |
|---|---|---|---|
| `filter_test.go` | 6 | 6 | |

One test is added: `TestFilters_OutliveTheirTree`, since a part is a copy that is freed by itself.

Run them with `go run ./cmd/varemara test testdata/vtest/10.6-filter`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- The zoo's script is a list of `event` values, and `Zoo.step` calls the function that grows each: the library passes closures, which here would have to be cloned to be kept (SPEC §6). The routes are `Zoo.step->startle.Startled` where the library has `zoo.step->startle.func1.Startled`.
- A part is a tree that the test frees. `TestFilters_CutATree` asks its 31 questions with an arena as `context.allocator`: every part of a chain of filters is then memory of the arena, which goes as a whole. The other tests free each part with `Free`, under the leak check of the tests.
- A route is written in the source where the compiler can check it (`Zoo.step->startle`, `latch.Latched`), and as `route("Idle")` for a tag alone, which is no route literal (SPEC §8.6).
- `story` of the library builds a string with `fmt`; `wantStory` writes the ticks and tags into temporary memory and compares.
- The library runs every case on the recorded tree and on the loaded one, from a `map`, in any order; here the cases are an array, in the order of the source, and since step 10.7 they run on both trees too: `reloaded` (`buffer_test.vare`) writes a copy of the tree with `Dump` and reads it with `Load`.

## Ported

| Test | What changed |
|---|---|
| `TestFilters_CutATreeTheSameBeforeAndAfterLoad` | 31 of its 32 cases, on both trees. The place of `Broken` is a string, `"9,3"`: metadata holds no struct (SPEC §9.2), so "Where, a struct" asks for that string and "Where, the map of a struct" has nothing to ask |
| `TestCountsBy_CountsTheValuesOfAKey` | the five cases, on both trees; "a struct" counts the strings of the places. The keys are in the order in which their values first grew |
| `TestWhere_ComparesWhatJSONCannotHoldAsItsText` | as `TestWhere_ComparesValuesAsJSON`, on both trees: NaN and the infinities, a float32, 1e21, a bool, and what the library does not have: a number of a type with a name, a tag against the string that names it. A channel and a nil interface cannot be metadata; that a value of such a kind equals nothing is asked instead. `CountsBy` of a float32 is the float64 that it is kept as (`0.10000000149011612`, where the library writes `0.1`) |
| `TestFilters_ReturnACopyWithoutATape` | as `TestFilters_ReturnACopy`, with `Only` and `During` added: a leaf grown on the tree is not on a part, a leaf grown on a part is not on the tree and grows in the tick that the tree was in, and the copy of a leaf has its metadata and its route. That a part has no tape is `TestTape_OnlyAndDuringCopyLeaves` of `testdata/vtest/10.8-tape` |
| `TestFilters_OfANilTree` | `Only` and `During` added. `CountsBy` of a nil tree is nil, as every reading function gives nil for nothing (step 10.5) |
| `TestFilters_WhileTheTreeGrows` | a thread of a `WaitGroup` grows 2,000 leaves; every part is freed |
