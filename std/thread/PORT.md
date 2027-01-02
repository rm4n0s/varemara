# `thread`

Varemara's own (SPEC §12.1): it is no port of a package of Go, so it lacks nothing and changes nothing. What a `PORT.md` says about the outcomes of a package stands here.

Its tests are in `thread_test.vare`, of the package `thread_test` (step 37.4), and in programs and packages of tests under `testdata` (`run/9.*`, `vtest/9.3-thread`, `vtest/9.6-async-port`, and `vtest/26.3-thread` for the outcomes). The functions of the package are no steps of a route, and those of a test file of the package itself would not be either (SPEC §12.3); the outer test package has no `//vare:nostep`, so its tests are steps and can ask a tree for a route. The 10 tests of `thread_test.vare` (the 20 of `pool_test.vare` are below, under Pool) are the 9 of `testdata/vtest/9.3-thread` (a small `Job` over the package, its routes across threads, the copies that a thread works on, its context, the failing `Start`, `Detach`, `here` without memory) and `TestStartedAndJoined`, which asks the tree for the two outcomes of the table below. They also run under the thread sanitizer. The internal test in `detach_test.vare` waits for the thread to finish before detaching, to cover both orders with synchronization. The package of `testdata/vtest/9.3-thread` stays: it is a test of the language, a program that uses a package with `//vare:nostep`.

## Thread identity

On native hosted systems `CurrentID` returns an opaque comparable ID. It uses
Linux gettid (also Android), pthread_self on Apple systems and GetCurrentThreadId
on Windows. Compare only live threads in the same process. An ID can be reused
after exit and does not keep a thread or its resources alive. The query also
works at entry to a C callback with an empty context. It never allocates.
The API is absent from freestanding and WebAssembly builds.

## Pool

`Pool` (step 41.11, SPEC §12.1 and §26.12; `pool_hosted.vare`, not there in a freestanding program because `context.cancel` is not) is Varemara's own too: a fixed number of threads that `Start` starts, which run the functions that `Go` gives them, in the order in which they were given. `NewPool(n, a)`, `Go(f)`, `Wait()` and `Close()`.

- **Memory.** `NewPool` takes one block of `a` for the pool and the list of its threads, and what `Start` takes for each thread (three blocks); `Go` takes three: the task, a clone of `f` and the place of the caller. The thread that runs a task gives the three back before the task counts as done, so nothing of a task is left when `Wait` returns, and `Close` gives back the pool and the threads. `a` is safe for several threads. The tests run under the tracking allocator of `varemara test`, and several with a tracking allocator of their own.
- **The context of a task** is that of the caller of `Go`: the route (`resume` under the place), `context.allocator`, `context.fate` and `context.cancel`. `context.temp` is the arena of the thread of the pool, emptied behind every task (`TestPoolEmptiesTemp` runs 100000 tasks and watches `Used()` and the resident memory).
- **Errors.** `Wait` and `Close` return the error of the first task that failed; the others are freed. The tags: `NewPool` fails with `StartFailed` (its own, or that of `Start`).
- **Panics, and what is not promised** (QUESTIONS 453 and 454): a task that panics ends the program; a task that waits for its own pool can wait for ever; the list of tasks has no limit; the pool is not used after `Close`. Three panics have a program each (`testdata/run/41.11-panic-no-threads`, `41.11-panic-go-nil`, `41.11-panic-go-closed`) and the fourth, a task that panics, `41.11-panic-task`.
- **Tests.** The 20 of `pool_test.vare`: the count of 1000 tasks on 4 threads, a task that fails (the route `submit->failed.Failed`, a second `Wait` that returns nil, the pool that goes on), three that fail (one error, nothing left), `Close` that returns the error, the tree (a leaf by its route, `Started` and `Joined` for each thread), the allocator and the cancel token of the caller, a failing allocator at each of the 16 first allocations of `NewPool`, `Close` and the tracking allocator, a pool without tasks, `Wait` twice, the order with one thread, 4000 tasks on 4 threads, a task that gives tasks (re-entrance), `Close` that races with a chain of tasks that give the next one (30 rounds), `Wait` while another thread gives, four threads that give and wait, 24 pools at once, errors that stay in their pool, and the temporary arena over 100000 tasks. `testdata/vtest/41.11-pool` has the first one, under the thread sanitizer.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for a thread that was started and for one that was joined (SPEC §17.5). The functions of the package are no steps of a route (SPEC §12.3), so a leaf has the route of the function that called: `Service.Run.Started`, `Service.Run.Joined`. The tags are `thread.Start.Started` and `thread.Thread.Join.Joined`, and neither has a value. What the thread does grows on the same tree, under the route of the function that started it.

`Start` grows `Started` before the new thread runs: the leaf of a thread stands before the leaves that the thread grows. `Join` grows `Joined` behind them, also when the function of the thread failed. `Detach` asks the system for nothing and grows nothing.

The threads of a `sync.WaitGroup` have no leaves: the package `sync` never grows (SPEC §17.5).

A thread keeps the tree of the function that started it: join it before the tree is freed. A tree that several threads grow on takes memory from its allocator on each of them: it is made with one that is safe for several threads, as `context.allocator` is in a program with threads (SPEC §11.4).

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Start` | `Started` | none |
| `Thread.Join` | `Joined` | none |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `CurrentID` | `runtime.ThreadID` | observes the calling thread without changing it |

## SIMD

Nothing: the work is done by the system. No function of the package, those of the pool included, has a loop over bytes or numbers: giving a task moves a few words (the link of the list, a clone, a place), a thread of the pool takes a lock and a task, and the only loops run once for each thread of a pool (starting them, joining them): a handful, never the length of some data. Nothing here is a candidate for a vector (SPEC §17.4).

### Completion notification

Watch and Unwatch use the Join mutex to register one CompletionWake.
The owner still calls Join or Detach after withdrawing the registration.
TestEventThread in io/async covers cancellation, reuse and completion.
