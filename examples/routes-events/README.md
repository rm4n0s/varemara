# The checked routes of events

A batch of jobs that two worker threads share. Each job grows the outcome `Handled`; `Process` starts the workers (the library grows `Started`), joins both (`Joined`) and, whatever happened, gives the batch back behind itself, which grows `Released`. The routes of these outcomes start at `Process`:

```
Process.Started
Process->Process.func1->work.Handled
Process->Process.func2->work.Handled
Process.Joined
Process->release.Released
```

The route of what a worker grows has `Process` and the function of the thread in front: a thread goes on with the route of the function that started it (SPEC §10.2). The functions of the package `thread` are no steps, so `Started` and `Joined` stand at `Process` itself.

The tests of `main_test.vare` make a tree of their own, put it in `context.fate` for the call of `Process` and take it out behind it, when both workers have been joined, and ask the tree for the routes. `varemara routes` says which of the routes a test made happen and asked the tree for (`checked`), and which it made happen and did not ask for (`ran`). All five happen, and four are checked: no test asks for the cleanup through `Process`.

```
$ varemara routes -outcomes examples/routes-events
TestWorkersHandleEveryJob (examples/routes-events/main_test.vare:23:6)
  checked   Process->Process.func1->work=>Handled  examples/routes-events/main.vare:33:3   event
  checked   Process->Process.func2->work=>Handled  examples/routes-events/main.vare:33:3   event
  checked   Process=>Joined                        examples/routes-events/main.vare:54:7   event
  checked   Process=>Started                       examples/routes-events/main.vare:51:15  event
  ran       Process->release=>Released             examples/routes-events/main.vare:40:2   not checked, event
...
```

The text writes an outcome with `=>` before its name; a test writes the route as the language has it, `Process->release.Released`.

`varemara test` passes all the same: the outcome `Released` has a test that asks for it (`TestRelease` calls `release` itself), which is what the ledger asks (SPEC §15). The one error route is `Process.StartFailed`, a thread that the system does not give, which these tests do not cause.

## From ran to checked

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

and every route of an outcome is then `checked`.

```
varemara run examples/routes-events
varemara test examples/routes-events
varemara routes -func Process -missing examples/routes-events
varemara routes -json routes.json -html routes.html examples/routes-events
```

The order of the leaves of the two workers differs from run to run, so the tests ask the tree for routes and counts, never for its text. The test of the compiler `internal/e2e.TestRoutesExamples` measures this example before and after the change, with both backends.
