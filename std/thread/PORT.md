# `thread`

Varemara's own (SPEC §12.1): it is no port of a package of Go, so it lacks nothing and changes nothing. What a `PORT.md` says about the outcomes of a package stands here.

Its tests are in `thread_test.vare`, of the package `thread_test` (step 37.4), and in programs and packages of tests under `testdata` (`run/9.*`, `vtest/9.3-thread`, `vtest/9.6-async-port`, and `vtest/26.3-thread` for the outcomes). The functions of the package are no steps of a route, and those of a test file of the package itself would not be either (SPEC §12.3); the outer test package has no `//vare:nostep`, so its tests are steps and can ask a tree for a route. The 10 tests of `thread_test.vare` are the 9 of `testdata/vtest/9.3-thread` (a small `Job` over the package, its routes across threads, the copies that a thread works on, its context, the failing `Start`, `Detach`, `here` without memory) and `TestStartedAndJoined`, which asks the tree for the two outcomes of the table below. They also run under the thread sanitizer. The package of `testdata/vtest/9.3-thread` stays: it is a test of the language, a program that uses a package with `//vare:nostep`.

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

## SIMD

Nothing: the work is done by the system.
