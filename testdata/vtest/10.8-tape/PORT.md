# The tests of the tape of `rm4n0s/destiny`, ported

Source: `github.com/rm4n0s/destiny` v0.6.2 (`reference/destiny`), BSD 3-Clause: `tape_test.go`.

| | Tests there | Ported | Left out |
|---|---|---|---|
| `tape_test.go` | 21 | 21 | the half of one that logs a tree with `log/slog` (M19) |

Run them with `go run ./cmd/varemara test testdata/vtest/10.8-tape`. The tests of the repository also run them under the thread sanitizer (the file `tsan`).

## How a test is ported

- **The game** (`walk.vare`) is the library's: a walker on a line, `Pad` the input of a tick, `Round` what a round begins with, a script of thirty ticks with two jumps. `Walk.Step` sets `context.fate`, and `move` and `jump` are functions with `grows`; the library's walker calls `Grow` on a handle of `Here`. The routes are `Walk.Step->Walk.move.Crossed` and `Walk.Step->Walk.jump.Jumped`, as there.
- **A file** is a `Buffer` of the test (`buffer_test.vare`): `bytes.Buffer` comes with a later step. A writer that fails is a type with a tag of its own (`brokenDisk`, `busyDisk`).
- **Memory.** A take is a copy that its `Free`, or `destiny.FreeTakes`, gives back, and a divergence has a `Free`. What `ReadStart` and `ReadInput` put into a value (a string, a slice) is memory of the allocator they are given: the tests read into an arena. Every test runs under the leak check.
- **An error** of the tape is asked for through a small function of the test (`readStart`, `readInput`, `save`): the package `destiny` is no step of a route (`//vare:nostep`), so the error has the route of whoever called it, `readStart.TapeEncodeFailed`. Its tag is compared as `destiny.Take.ReadStart.TapeEncodeFailed`. The library's errors have the route of `Tree.Start` and `Tree.Input`, where its encoder failed; here `Start` and `Input` do not fail, and the function that cannot give the value back does (SPEC §10.3).
- **`math.NaN()`** is `zero / zero` of a variable: the package `math` comes with M11.
- **A thread** of a `sync.WaitGroup` stands for a goroutine. It works on a copy of what its function captures, so the test hands it a pointer to its buffer.
- **A leaf that grows in a test** grows in a function with `grows` (`kept`, `growA` and the others), with `context.fate` set by the test.

## Ported

| Test | What changed |
|---|---|
| `TestTape_ARecordedRoundIsPlayedAgainFromTheFile` | nothing but the memory |
| `TestTape_ATestGoesToTheMomentBeforeALeaf` | `Find` takes the route `Walk.jump.Jumped`; the lists are freed |
| `TestTape_EqualInputsAreStoredOnce` | reads the runs from `ToJson`, as the library does |
| `TestTape_ReadInput` | the same rows |
| `TestTape_KeepsTheValueOfTheMoment` | the same |
| `TestTape_ANumberComesBackAsItWas` | the same numbers: a `uint64` above 2^53 and a float |
| `TestTape_ASessionOfSeveralTakes` | the same three takes, the inputs before the first `Start`, `TakeAt` for each tick |
| `TestTape_DivergedSaysWhereAReplayLeftTheRecording` | the slip that changes; `Missing` and `Extra` are `[]route` |
| `TestTape_DivergedCountsRoutesAndNotTheirOrder` | the same rows; a tick of the table grows its tags through five functions |
| `TestTape_AValueThatJSONCannotHold` | the errors have the tags and routes of `ReadStart`, `ReadInput` and `Dump` (above); `Dump` says it once |
| `TestTape_AValueThatDoesNotFit` | `TapeDecodeFailed` with the tick, and the tag of the error of `encoding/json` under `cause` |
| `TestTape_ANilStartValueIsAStartValue` | the same |
| `TestTape_DumpKeepsTheTapeWhenTheWriterFails` | the same |
| `TestTape_ATapeWithoutLeavesIsWritten` | the same |
| `TestTape_AFileWithoutATapeHasNoTakes` | the same |
| `TestTape_ToJsonAndSlogKeepIt` | as `TestTape_ToJsonKeepsIt`: without `slog`; it also compares `json.Marshal` of the `TreeJson` with the line of `Dump`, tape included, byte for byte |
| `TestTape_OnlyAndDuringCopyLeaves` | the same: a part has no tape |
| `TestTape_ANilTreeAndANilTake` | the same, and `Free` of a nil take and `FreeTakes` of no list |
| `TestTape_IsSafeWhileAnotherGoroutineDumps` | as `TestTape_IsSafeWhileAnotherThreadDumps` |
| `TestTape_WhatWasRecordedDuringAFailedDumpComesAfterWhatWasKept` | the game goes on inside the `Write` of a writer that fails |
| `TestTape_ALaterLineReplacesTheInputOfATick` | the same lines, as constants |
