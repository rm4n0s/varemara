# The tests of `rm4n0s/errors` about goroutines, ported

Source: `github.com/rm4n0s/errors` v0.3.2 (`reference/errors`), MIT: `tests/async_test.go`. The other tests of the library are in `testdata/vtest/8.4-errors-port`, with their own `PORT.md`.

The library carries the route of an error across a `go` statement with `errors.Async`, called where the work is handed off. Here the language does it: a thread of the package `thread`, or of a `sync.WaitGroup`, continues the route of the function that started it (SPEC §12.1), and a queue of work keeps the route with `here()` and takes it up with `resume` (SPEC §8.4).

| | Tests there | Ported | Left out |
|---|---|---|---|
| `tests/async_test.go` | 19 | 11 | 8 |

Run them with `go run ./cmd/varemara test testdata/vtest/9.6-async-port`. The tests of the repository run them with gcc and clang, plain, under the address and undefined-behaviour sanitizers, with the optimizer, and under the thread sanitizer (the file `tsan`).

## How a test is ported

- `go func() { ch <- errors.Async(f)() }()` is `thread.Start(f)` with `Join`, or `wg.Go(f)` of a `sync.WaitGroup`. Nothing is called where the work is handed off.
- A job of a pool that holds `errors.Async(f)` holds the function and a `place` (`at := here()`); the pool runs it with `resume j.at { err = j.run() }`.
- `errors.Async(f)()` without a `go` statement is `here()` and `resume` on the same thread.
- A `go` statement without `Async` is a thread started through `runtime.StartThread`, which carries nothing across. No program outside the library starts a thread that way.
- The closures have Go's names where Go gives one a name of its function: `runChannel.func1`. A closure inside a closure is `func1.1` in Go and the next number of its function here, `func2` (SPEC §8.1).
- A thread works on its own copies of the variables that its function uses (SPEC §12.1), so what a thread gives back is reached through a pointer, a channel or `Join`.
- The routes are compared as the library's tests compare them. `TestAsync_Routes` there compares the end of a route, since its subtests are not on the route; here the test reads each error itself, and the route starts below the test (SPEC §8.5).

## Ported

| Test | What changed |
|---|---|
| `TestAsync_Routes` | the six cases with the six routes of the library: a channel (here `thread.Start` and `Join`), a method value, `WaitGroup.Go`, a thread that starts a thread, a pool of workers, the same thread |
| `TestAsync_RouteIsTrimmedAtCaller` | none |
| `TestAsync_SameShapeAsSynchronousCall` | none: the route of the work on a thread is the route of the same work called, with the name of the function that hands it off in place of the one that calls it |
| `TestAsync_StackTraceShowsParent` | `err.Trace()`; the launcher that must not be there is `WaitGroup.Go` and the package `sync`, where the library looks for `errors.handOff` |
| `TestAsync_NilAndForeignErrorsPassThrough` | as `TestAsync_NilPassesThrough`: a thread whose function does not fail gives nil. There is no foreign error (SPEC §9.7) |
| `TestAsync_ErrorCreatedOutsideIsUntouched` | the error is moved into the thread and comes back from `Join` with the route it was made under; the variable it was moved from is nil |
| `TestRoute_GoroutineWithoutAsyncHasNoRuntimeFrames` | as `TestRoute_ThreadWithoutStarterHasItsOwnRoute`: the route starts at the function of the thread, `bareWork->asyncService.worker.WorkFailed`. There are no frames of a runtime to look for: a route has only functions of the program |
| `TestAll_FanOutWithJoin` | as `TestAll_FanOut`: there is no `errors.Join` and no `errors.All` (an error wraps no other, SPEC §9.7). The threads put their errors into a `[dynamic]error` under a mutex, and the test reads the route of each |
| `TestAsync_ErrorThatOutlivesTheOuterWorkStopsAtItsWrapper` | as `TestAsync_ErrorOfAThreadOfAThreadHasBothParents`, with another result: see "Where a rule differs" |
| `TestAsync_SharedErrorIsSafeForConcurrentReaders` | eight threads read the route, the trace and the metadata of one error through a pointer, and get the same text. The library computes the trimmed stack lazily and guards it; here an error is not changed after `fail` made it, so there is nothing to guard |
| `TestAsync_OneStoredErrorReturnedToSeveralGoroutines` | as `TestAsync_OneStoredErrorCopiedOnSeveralThreads`: an error has one holder, so eight threads cannot return the same error. Each returns a `Clone` of it, and every clone has the route of the stored error |

## Left out

| Test | Why |
|---|---|
| `TestAsync_WrappedAndJoinedErrors` | an error wraps no other and errors are not joined (SPEC §9.7, P6) |
| `TestRoute_RecoveredPanicHasNoRuntimeFrames` | there is no `recover`: a panic ends the program (SPEC §7.4, P14) |
| `TestAsyncRecover_PanicBecomesError`, `TestAsyncRecover_PanicWithNonErrorValue`, `TestAsyncRecover_ReturnedErrorKeepsItsRoute` | `AsyncRecover` turns a panic into an error; there is no `recover` |
| `TestAsync_DoesNotRecover` | it recovers the panic of the work to see that `Async` did not; a panic on a thread ends the program, with the route of the thread (`testdata/run/9.2-panic-thread`) |
| `TestAll_WalksTheWholeTree`, `TestAll_NilAndForeign` | `errors.All` walks joined and wrapped errors, which do not exist |

## Where a rule differs

One ported test has another result than in the library, and the difference is a rule of the language (SPEC §12.1).

In `runOutlived` a first thread starts a second, and the error of the second reaches the test through a channel and not back through the first. In the library the route of that error is `runOutlived.func1->runOutlived.func1.1->worker.WorkFailed`: the hand-off to the first goroutine is missing, because `Async` adds the route of its caller when the error returns through it, and this error never does. Here the route is `runOutlived->runOutlived.func1->runOutlived.func2->worker.WorkFailed`, with both hand-offs: a thread has the route of its starter from its first step on, and an error has the route it was made under, whichever way it travels afterwards. That is the promise of O9, and it is the simpler rule: the route of an error does not depend on how the error got to its reader.
