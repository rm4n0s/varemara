# The tests of `rm4n0s/destiny` about `Dump` and `Load`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `dump_test.go`.

| | Tests there | Ported | Left out |
|---|---|---|---|
| `dump_test.go` | 11 | 11 | |

Eight tests are added for what the library leaves to Go's `encoding/json`, which is written by hand here (`std/destiny/dump.vare`, `load.vare`): `TestToJson_IsWhatDumpWrites`, `TestFromJson_OfAHandMadeTree`, `TestLoad_ReadsEveryKindOfValue`, `TestDump_WritesBackWhatLoadRead`, `TestFilters_OfALoadedTreeOutliveIt`, `TestLoad_SaysWhatIsWrongWithALine`, `TestLoad_TakesWhatGoTakes` and `TestDump_WhileThreadsGrow`.

Run them with `go run ./cmd/varemara test testdata/vtest/10.7-dump`. The tests of the repository also run them under the thread sanitizer (the file `tsan`). That the Go package reads what `Dump` writes, and the other way round, is `testdata/vtest/10.7-compat` and `internal/destinycompat`.

## How a test is ported

- `game.vare` is the game of `testdata/vtest/10.3-tree`. `bytes.Buffer` is the `Buffer` of `buffer_test.vare`, which implements `io.Writer` and `io.Reader`; `strings.NewReader` is `Text`, which gives a few bytes at a call.
- `l.Metadata["hp"] != float64(12)` is `l.Int("hp")`: a whole number of a recording is an integer here (the library reads every number as a `float64`).
- An error of `Dump` or `Load` has the route of whoever called it, since the functions of `destiny` are no steps (SPEC §12.3): the tests call through `save`, `open` and `openNew` and ask `err.HasRoute(save.DumpWriteFailed)`. The library's route is `Tree.Dump.DumpWriteFailed`. The tag is compared as `destiny.Tree.Dump.DumpWriteFailed`.
- A tree, a part of a tree, a list and a `TreeJson` are freed by the test, under the leak check of the tests.
- `wantRoutes` compares `tree.Routes()` with the routes it is given, and asks the tree for each with `HasRoute` (since step 10.9, for the ledger of the tests, SPEC §15).

## Ported

| Test | What changed |
|---|---|
| `TestTick_NumbersTheLeaves` | none |
| `TestDuring_KeepsTheLeavesOfSomeTicks` | the parts are freed |
| `TestDump_WritesTheLeavesAndForgetsThem` | the line that `Dump` writes is compared with its text, byte for byte; the loaded leaves are read with `Int`, and their `Tag` and `TagFunc` are asked |
| `TestDump_ToAFileKeepsALongSessionSmall` | as `TestDump_KeepsALongSessionSmall`, to a buffer: files come with `os` (step 11.12). The 17 lines of the session are counted, and the tick of the loaded tree |
| `TestDump_KeepsTheLeavesWhenTheWriterFails` | the error has no original error (SPEC P6): the tag, the route and the metadata `leaves` are asked |
| `TestDump_WritesWhatJSONCannotHoldAsText` | NaN and the two infinities, and a tag, which is written as the string that names it. A function cannot be metadata |
| `TestLoad_ReturnsWhatItReadBeforeABrokenLine` | a function returns its results or an error (SPEC §9.1): the function `Load` fails and frees its tree, and the method `Load` of a tree keeps the lines before the broken one. Both are asked |
| `TestLoad_AnEmptyFileIsAnEmptyTree` | the leaf that grows afterwards has the route of the function that set the tree as the fate |
| `TestToJson_KeepsBranchesForksAndTicks` | as `TestToJson_KeepsBranchesAndTicks`: the `TreeJson` goes to `FromJson` as it is, since `encoding/json` could not read into `map[string]any` before step 19.1; that it is written as the line of `Dump` is `TestToJson_IsWhatDumpWrites`. A thread is a step 10.9 test (`fork_test.go`) |
| `TestSlog_ALoggedTreeIsRebuilt` | since step 23.1, in `slog_test.vare`: the `TreeJson` is logged, since a `Tree` has no `LogValue` (`std/destiny/PORT.md`) |
| `TestDump_ThroughGzip` | as `TestDump_EachLineIsReadByItself`, without gzip (step 19.2): after each of three dumps, what the file holds so far is read by a reader that gives seven bytes at a time |
