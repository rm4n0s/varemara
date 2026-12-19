# Route coverage of events

A batch of jobs that two worker threads share. Each job grows the outcome `Handled`; `Process` starts the workers (the library grows `Started`), joins both (`Joined`) and, whatever happened, gives the batch back behind itself, which grows `Released`. The routes of these outcomes start at `Process`:

```
Process.Started
Process->Process.func1->work.Handled
Process->Process.func2->work.Handled
Process.Joined
Process->release.Released
```

The route of what a worker grows has `Process` and the function of the thread in front: a thread goes on with the route of the function that started it (SPEC §10.2). The functions of the package `thread` are no steps, so `Started` and `Joined` stand at `Process` itself.

The tests of `main_test.vare` make a tree of their own, put it in `context.fate` for the call of `Process` and take it out behind it, when both workers have been joined, and ask the tree for the routes. `varemara coverage` says which of the routes the tests made happen (executed) and which of them a test asked the tree for (asserted). All five are executed, and four asserted: no test asks for the cleanup through `Process`.

```
$ varemara coverage -func Process -outcomes examples/coverage-events
...
function coverage-events.Process
                  Possible   Executed            Asserted
Error tags               0     0     n/a           0     n/a
Error routes             1     0   0.00%           0   0.00%
Outcome tags             0     0     n/a           0     n/a
Outcome routes           5     5 100.00%           4  80.00%
...
executed, unasserted   route Process->release.Released  main.vare:40:2
    calls at main.vare:48:8
    executed by TestEmptyBatch, TestWorkersHandleEveryJob
...
```

`varemara test` passes all the same: the outcome `Released` has a test that asks for it (`TestRelease` calls `release` itself), which is what the ledger asks (SPEC §15). The error route is `Process.StartFailed`, a thread that the system does not give, which these tests do not cause.

## From executed to asserted

The cleanup already happens in `TestWorkersHandleEveryJob`, on its tree; the test asks the tree for it. `main_test.vare.after` is the file with that change:

```diff
 	if !tree.HasRoute(Process.Started) || !tree.HasRoute(Process.Joined) {
 		t.Errorf("no worker started or joined:\n%s", tree.String())
 	}
+	if !tree.HasRoute(Process->release.Released) {
+		t.Errorf("the batch was not released:\n%s", tree.String())
+	}
 }
```

and the row of `Process` is then `5 5 100.00% 5 100.00%`.

```
varemara run examples/coverage-events
varemara test examples/coverage-events
varemara coverage -func Process -missing examples/coverage-events
varemara coverage -json coverage.json -html coverage.html examples/coverage-events
```

The order of the leaves of the two workers differs from run to run, so the tests ask the tree for routes and counts, never for its text. The test of the compiler `internal/e2e.TestCoverageExamples` runs the coverage of this example before and after the change, with both backends.
