# `sync`, ported

Source: Go 1.27.3, `reference/go/src/sync` (`mutex.go`, `rwmutex.go`, `waitgroup.go`, `once.go`, `oncefunc.go`, `cond.go`, `runtime.go`, and their tests), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has Go's names and Go's comments; where a comment says goroutine, read thread (SPEC §12). It is `//vare:nostep`: none of its functions is a step of a route (SPEC §12.3), so `wg.Go(f)` gives the same route as calling `f`.

## How it is built

In Go the package stands on the scheduler of goroutines: `runtime_Semacquire`, `runtime_notifyListWait` and the rest are functions of Go's runtime. Here it stands on two functions of the runtime of Varemara, `runtime.Wait(addr, expect)` and `runtime.Wake(addr)` (SPEC §16.6): a thread sleeps on the address of a word while the word has a value. So:

- **The zero value of every type works, and no type holds memory or an object of the system.** Nothing has a `Free`. A `Mutex` is one word.
- `Mutex` is written anew: a word with three states (free, locked, locked with a thread that may sleep), after the mutex of Ulrich Drepper's "Futexes Are Tricky" (2011). Go's mutex (`internal/sync`) hands the lock over between goroutines and has a starvation mode, which need the scheduler.
- `RWMutex`, `WaitGroup` and `Once` are Go's code, without the calls for the race detector and for `synctest`.
- `runtime.vare` has what Go declares in `runtime.go`: the semaphores (`runtime_Semacquire`, `runtime_Semrelease`) and the list of a `Cond` (`runtime_notifyListAdd`, `...Wait`, `...NotifyOne`, `...NotifyAll`), written over `Wait` and `Wake`. A `Cond` hands out tickets as Go's does: `Signal` lets the thread go that has waited longest, and `Wait` returns only for a `Signal` or a `Broadcast`.

## What differs

| In Go | Here |
|---|---|
| `NewCond(l Locker) *Cond` | `NewCond(l, a mem.Allocator = context.allocator)`: allocates; freed with `free(c, a)`. `sync.Cond{L: &mu}` is a `Cond` too |
| `OnceFunc(f)`, `OnceValue(f)`, `OnceValues(f)` return a closure | each takes `a mem.Allocator = context.allocator` last: the function they return is a clone (SPEC §5.2), one block of `a`, freed with `free` |
| the function that `OnceFunc`, `OnceValue` and `OnceValues` return keeps the variables of `f` alive | it does not: `f` is held as it was given, not cloned, so what `f` uses must live until the first call has ended. `OnceValue(clone(f))` is for a function that returns the result, and the clone of `f` is freed too |
| `(*WaitGroup).Go(f func())` starts a goroutine | `Go(f, a mem.Allocator = context.allocator)` starts a thread of the operating system. It works on a clone of `f`, as a thread of `thread.Start` does, under the route of the function that called `Go`, and gives back what `Go` took from `a` before the task is done. No memory and no thread are panics |
| a goroutine shares the variables of its closure | a thread has its own copies of them (SPEC §12.1): what it shall change for others it gets as a pointer, and a `WaitGroup` or a `Mutex` that a thread uses is reached through its address |
| `fatal("sync: unlock of unlocked mutex")` and the other fatal errors | `panic` with the same text |
| `Once.Do`, `OnceFunc`: what happens when `f` panics | a panic ends the program (SPEC §7) |

## Channels

`chan.vare` is not from Go: `Chan[T]`, `NewChan`, `Send`, `Recv`, `Close`, `Len`, `Cap`, `Free`, `SendCase`, `RecvCase`, `Case`, `Select` and `TrySelect` are what Varemara has in place of Go's `chan`, `<-`, `close`, `len`, `cap` and `select` (SPEC §12.2, P15).

## SIMD

The functions of this package whose work is a loop over bytes (SPEC §17.4). What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

- `move` and `clearBytes` in `chan.vare`: they copy a value into and out of a slot of a channel, and clear the variable of a receive on a closed channel, byte by byte. The runtime's `memMove` and `memZero` in their place were measured (step 25.10): through gcc and clang, which make the same of the loops, they are not 1.5 times as fast, so the loops stay.

Nothing else here is such a loop: a lock, a wait group and a condition variable work on single words. Go has no assembly for this package.

## Left out

| What | Why |
|---|---|
| `Map` (`map.go`, `hashtriemap.go`) | the plan leaves it out: it stands on `any` keys, on `internal/sync.HashTrieMap` and on the collector |
| `Pool` (`pool.go`, `poolqueue.go`) | it gives its items to the collector, and keeps a list for every processor of Go's scheduler |
| the fields `noCopy` and `copyChecker` | `go vet` reads the first; the second panics for a `Cond` that was copied, with a check that Go's tests need `recover` for |
| the mutex profile, the race detector, `synctest` bubbles | tools of Go's runtime |

## Tests

| File | Tests in Go | Ported | Left out | Waiting |
|---|---|---|---|---|
| `mutex_test.go` | `TestSemaphore`, `TestMutex`, `TestMutexMisuse`, `TestMutexFairness` | 2, and `TestMutexCounts` of this port | `TestMutexMisuse` (it runs the test binary again and reads the fatal error; the panics are the programs `testdata/run/9.4-panic-unlock` and `9.4-panic-waitgroup`), `TestMutexFairness` (it measures time) | |
| `once_test.go` | `TestOnce`, `TestOncePanic` | 1 | `TestOncePanic` (`recover`) | |
| `waitgroup_test.go` | `TestWaitGroup`, `TestWaitGroupMisuse`, `TestWaitGroupRace`, `TestWaitGroupAlign`, `TestWaitGroupGo`, `TestIssue76126` | 4 | `TestWaitGroupMisuse` (`recover`), `TestIssue76126` (a panic in a goroutine, read from a child process) | |
| `rwmutex_test.go` | `TestParallelReaders`, `TestRWMutex`, `TestRLocker` | 3 | | |
| `oncefunc_test.go` | `TestOnceFunc`, `TestOnceValue`, `TestOnceValues`, five tests of panics, `TestOnceFuncGoexit`, `TestOnceXGC` | 3, and `TestOnceFuncThreads` of this port | 7: `recover`, `runtime.Goexit`, the collector | |
| `cond_test.go` | `TestCondSignal`, `TestCondSignalGenerations`, `TestCondBroadcast`, `TestRace`, `TestCondSignalStealing`, `TestCondCopy` | 5 | `TestCondCopy` (`recover`) | |
| the benchmarks | | | all: `varemara test` has no benchmarks yet | |

`chan_test.vare` has 16 tests of channels and `Select`, written for this package (three of them, `TestSelectCommitsWithTheOther`, `TestSelectCrossed` and `TestSelectFreeAfterMeeting`, for two `Select`s that meet, which step 12.4 wrote anew after the way of Go's `runtime/select.go`: all channels of a `Select` are locked in the order of their addresses, and a waiting `Select` is claimed with one atomic step; one, `TestChanFreeAfterHandOver`, for a mistake that step 9.6 fixed: a side of a hand-over frees the channel when its own call has returned; another, `TestSelectSendAfterRecv`, for two mistakes of `Select` that step 11.17 fixed: a `Select` with a case that receives changed its own word when it put the case into the list of the channel, and so never slept, and a `Select` that waits to send did not look at its sends again after its cases were in the lists, and so could miss the receive that made room): in Go a channel is a part of the language, and its tests are tests of Go's runtime (`runtime/chan_test.go`), which are not ported.

What changed in the tests that were ported: they are in the package itself (`package sync`); a goroutine is started with `wg.Go`, and the test waits for the `WaitGroup` where Go's test reads a channel once for every goroutine; a function that runs on another thread counts what is wrong in an atomic number, and the test reports, since the methods of a `testing.T` are for the thread of the test; what Go's tests allocate and leave to the collector is freed; `TestOnceFunc` and its two siblings count blocks with a tracking allocator where Go's count allocations with `testing.AllocsPerRun`. A channel of Go is a `*sync.Chan[T]`, freed at the end of the test; `select` with a `default` is `TrySelect`. The tests of `cond_test.go` and the two of `rwmutex_test.go` that use channels share their mutex and their flags through pointers, since a thread has its own copies of the variables of its function, and wait for their threads before they end, so that the leak check finds nothing of them.

### Channel registrations

CaseWatch and CaseObserver connect a single Case to an event loop.
Registration and withdrawal use the channel mutex. Observers only
check cancellation and wake their owner. The owner performs buffered
transfers. An unbuffered partner commits both halves under the lock.
The TestEvent cases in io/async exercise this Varemara addition.
