# The routes that your tests check

`varemara routes` (SPEC §28) says which routes of errors and of outcomes the tests of a selection of packages ran, and which of them a test checked. A package can pass the ledger of its tags (SPEC §15) while one caller of a failure has never run it; this report shows the difference. This page is for the people and the programs that read it: the text for a terminal, the page for a browser, and the JSON of schema 1 for editors, agents and CI.

## Running it

```text
varemara routes ./...
varemara routes -errors ./service
varemara routes -missing ./...
varemara routes -unasserted ./...
varemara routes -func UserService.CreateUser ./service
varemara routes -json report.json ./...
varemara routes -json - ./... > report.json
varemara routes -html routes.html -json routes.json ./...
varemara routes -min-errors 90 -min-outcomes 95 ./...
varemara routes -baseline previous.json ./...
varemara routes -baseline previous.json -fail-on-regression ./...
```

The command loads the selected packages and the program of the tests of each, finds every route that the source allows from the functions that the tests enter (the inventory), runs the tests of each package with test files once, with the evidence of SPEC §28.3, and says of each route one of three things:

- **checked**: a test that passed made it happen, and asked for it (`HasRoute`, a route as a `case`) with every step of it.
- **ran**: a test that passed made it happen, and no test asked for it.
- **not run**: no test made it happen.

The flags of the build are those of `varemara test`: `-backend native|c`, `-cc`, `-sanitize`, `-sanitize-threads`, and `-run` to filter the tests (the report then says that its evidence is incomplete). `-limit N` bounds the routes of each search (10000 by default); the counts of a kind whose search stopped say `known routes only`.

**Where a route starts.** A run starts at a test or at `main`. The functions of test files are no steps of a route: it starts at the first function of a selected package that the test enters, so `TestOpen`, which calls `Open` through a helper, gives `Open->readHeader.BadFormat`, and two tests that reach it give one route. An error that a function handles goes no further, and its route starts at the function that was called there. The routes from `main` are listed and counted apart, each with what a test ran of it. Below the routes stand the functions that declare a tag and that no test reaches, whatever the flags show. A test that calls a function through a table declared outside it, or through another value that does not say its function, enters what it ran: the function is found when it failed or had an outcome, and stays in that list otherwise.

**Where a route ends.** At the `fail` or the `grow`, or at a call that several functions may stand behind: a method of an interface, a function value that the caller passed. There the route ends with what is called and `*`: `Sell->Till.Pay.*`. It is one route, whatever the number of the functions behind it. What a test ran through such a call is written below it, indented, with the functions that it went through; it is evidence and no possibility, so no count has it.

What the tests print, and their failures, go to the standard error output. The exit code is 0 when every test passed, 1 when a test, the ledger or the lock failed (the report is written all the same, and a test that failed counts for nothing), and 2 when nothing can be counted.

## The text

```text
TestOrderAgain (main_test.vare:17:6)
  checked   Order->Take.TooMuch  ../stock/stock.vare:7:3
  checked   Order.NoName         main.vare:11:3

TestPrice (main_test.vare:29:6)
  ran       rate.Free  main.vare:30:3  not checked

TestSell (main_test.vare:35:6)
  checked   Sell->Till.Pay.*           main.vare:58:6  depends on what is passed in
    checked   Sell->Coins.Pay.TooMany  main.vare:44:3

main (main.vare:76:6)
  not run   main->Order.NoName  main.vare:11:3  Order.NoName is checked by a test

No test reaches these functions:
  Shut  Stuck, Closed  ../bare/bare.vare:7:6

8 routes: 4 checked, 2 ran but not checked, 2 not run. 6 functions not reached.
  errors:    7 routes: 4 checked, 2 ran but not checked, 1 not run
  outcomes:  1 route: 0 checked, 0 ran but not checked, 1 not run
  from main, counted apart: 4 routes: 0 checked, 0 ran but not checked, 4 not run
```

A route is one line: its status, its text, a place and what there is to say of it. It stands below each test that ran it, and one that no test ran stands once, below the first test that can reach it. An outcome has `=>` in front of its name and the word `event`.

A place is `file:line:column` from the directory of the call, as in a diagnostic of the compiler, so an editor or a terminal opens it. It is the place of the `fail` or the `grow`; of the open call; or, when the route leaves the selected packages, of the call that leaves them. The files of a module are named this way when the module holds the directory of the call or lies below it. Those of another module and of the library that the compiler carries have their import path in front, `example.org/cov/store/store.vare:10:3`.

`-errors` and `-outcomes` show one kind, `-missing` the routes that are not checked, `-unasserted` those of them that ran. `-func Name` shows the routes that go through one function, with the places of the calls, the tests that ran each and the checks that named it below it:

```text
$ varemara routes -func Parse -unasserted examples/routes-errors
routes through routes-errors.Parse

TestBadNumberInALine (examples/routes-errors/main_test.vare:43:6)
  ran       Parse->parseLine->parseValue.BadNumber  examples/routes-errors/main.vare:65:3  not checked
              calls at examples/routes-errors/main.vare:38:13, examples/routes-errors/main.vare:58:15
              ran in routes-errors.TestBadNumberInALine

4 routes: 3 checked, 1 ran but not checked, 0 not run.
  from main, counted apart: 5 routes: 0 checked, 0 ran but not checked, 5 not run
```

These flags choose what is shown, never what is counted.

A route that `ran` is in a test that never asked for it. To check it, ask for the route of what the call gave, from the function to the tag: `err.HasRoute(UserService.UpdateUser->Save.DiskFull)` for an error, `tree.HasRoute(UserService.UpdateUser->audit.Audited)` for an outcome on the tree of the test. A question for the tag alone, or for a shorter end, does not check the longer route.

## From ran to checked

The two examples [`routes-errors`](../examples/routes-errors) and [`routes-events`](../examples/routes-events) each have one route that a test runs and does not check, and beside the tests the same file with the check, `main_test.vare.after`. The repair is in the test that already makes the route happen, never in a new test that only calls the function:

1. Find the route and the test: `varemara routes -unasserted -func Parse ./pkg` gives `ran  Parse->parseLine->parseValue.BadNumber` below `TestBadNumberInALine`.
2. In that test, ask for the whole route where it asks less. An error: `err == nil` becomes `!err.HasRoute(Parse->parseLine->parseValue.BadNumber)`. An outcome: give the call a tree in `context.fate`, take it out behind the call, and ask `tree.HasRoute(Process->release.Released)`; with threads, behind the join of every thread that grows on the tree.
3. Run the command again: the route is `checked`.

A route that no test runs is not repaired by a check: a test has to make it happen first. When it cannot (a thread that the system does not give, a disk that is full), the route stays `not run`, and that is the truth of the tests.

## The recording of the tool

With `VAREMARA_RECORD=FILE` in its environment the command records what it did, as every tool does (SPEC §25), and `varemara destiny FILE` reads it. Its own outcomes are `Analysed` for each selected package, with the number of its routes and tags and whether it has tests, at `main->run->analysed.Analysed`, and `Written` for each report written as JSON or as a page, with its format and whether it went to the standard output, at `main->run->written.Written`; the library adds what it did with the files and the programs that the command started. No value names a route, a test or a function of the program that was measured. The tests that the command runs do not get the variable: they and the compiler that builds them record nothing into the file of the command.

## Thresholds

```text
varemara routes -min-errors 90 -min-outcomes 95 ./...
```

`-min-errors P` and `-min-outcomes P` require that at least P percent of the **error routes**, or of the **outcome routes**, of the whole selection are checked. The routes are those of the tests; those from `main` are not among them. Each tag of a function that no test reaches counts as one route more that did not run, so that taking away the test of a function with a tag does not raise the share. P is a number from 0 to 100 with at most two decimals (`90`, `66.67`, `100.00`); anything else is refused with the exit code 2 before the tests run, and so is a threshold of a kind that the selection does not have. P is met when `checked × 10000 ≥ P × 100 × total`, worked out exactly: 2 of 3 routes do not meet 66.67, and equality passes. The details (`-func`, `-errors`, `-missing` and the others) never change a threshold.

A measurement that is not whole cannot meet a threshold of its kind: tests filtered by `-run`, tests that failed, evidence that was cut, and a search of that kind that stopped (`known routes only`). Such a threshold is `incomplete`. A search that stopped for the other kind does not matter.

```text
-min-errors 66.67: failed, 2 of 3 error routes checked, 1 more needed
  ran       B->Save.Full
-min-outcomes 100.00: passed, 1 of 1 outcome routes checked
```

The report ends with a line for each threshold and, below one that is not met, what is not checked: the routes of its kind, and the tags that no test reaches (`unreached example.org/shop.Pay : Declined`). The exit code is 1 when a threshold is failed or incomplete, as when a test fails, and every report that was asked for is written all the same. A mistake of the call, a program that does not build or a report that cannot be written is 2, before any threshold.

## Comparing with a saved report

```text
varemara routes -json routes.json ./...                 # at one revision, kept by CI
varemara routes -baseline routes.json ./...             # at a later one
```

`-baseline FILE` reads a JSON of schema 1 that an earlier run wrote and compares it with this run; the file is read and never written, and `-json` or `-html` that name it are refused. It is checked before the tests run: a file that is no report of this schema (the checked reader of the JSON, which refuses counts that cannot be), or one of another selection (`selection.patterns`, `selection.routeLimit`, `selection.testFilter`) is refused with the exit code 2 and the field that differs, its value there and here. After the tests the builds are compared (`build.target`, `build.backend`, `build.options`) when both reports ran tests. The version of the compiler, the revision and the lines of the sources may differ, and packages and functions may come and go under the same patterns.

Routes are matched by their keys, which have no line: a route whose lines moved is unchanged, and one that was renamed is removed and added. The text says the digests of the two sources, what makes either side not whole, the counts now with their changes, and what changed:

```text
compared with the saved report (sources f9bb0b4c4f11 then, cbe3a7147491 now):
  error routes: 7 (+1), 5 checked (+1), 1 ran (-1), 1 not run (+1)

newly checked:
  Clear->Save.Full

checked before, not now:
  Update->Save.Full

new, not checked:
  Flush->Log.Lost

removed:
  Delete->Save.Full
```

A lost check is listed even when a gain elsewhere keeps the count as it was. A test that was taken away takes its routes with it. They are `removed`, and when the function that they start at is still there they are also `ran before, not now`, and `checked before, not now` when a test checked them. A function with a tag that no test reaches any more has a list of its own. The JSON has the same in `comparison`, the page in a section of its own.

## Failing on a regression

`-fail-on-regression` (with `-baseline`) makes the exit code 1 when, for the errors or for the outcomes, each decided apart:

- a route was checked before and is not now, or ran before and does not now: a gain elsewhere does not hide it;
- a function with a tag of the kind was reached by a test before, and no test reaches it now;
- the share of the kind that is checked, or the share that ran, is smaller now. The shares are those of the thresholds, with the tags that no test reaches in the total, and they are compared exactly, so that 2 of 3 and 66667 of 100001 are told apart;
- the comparison is not whole for the kind: a problem of a stream of either run, filtered tests, tests that failed or did not run, a search of the kind that stopped. The result is then `incomplete`, and its losses are listed too.

```text
-fail-on-regression errors: failed, 1 checked before, not now, the share that ran fell from 6 of 6 to 6 of 7
  checked before, not now  Update->Save.Full
-fail-on-regression outcomes: passed
```

Without the flag the comparison only reports. The JSON has the results in `policy.regression`, and the page in the section of the thresholds, with links to the routes that were lost.

## In CI

Keep the JSON of the main branch and compare each change with it:

```text
# on the main branch, after the tests pass
varemara routes -json routes-main.json ./...
# keep routes-main.json as an artifact of the build

# on a change, with that artifact fetched
varemara routes -baseline routes-main.json -fail-on-regression \
    -min-errors 90 -min-outcomes 95 \
    -json routes.json -html routes.html ./...
```

The standard library keeps such a baseline for each package and build, from the final run of its audit: `docs/STD_AUDIT.md`, "Keeping the baseline", says where and how a change of the library is compared with it.

Run both with the same patterns, `-limit`, `-run`, `-backend`, `-cc` and sanitizers: a saved report of another selection or build is refused with the exit code 2 and the field that differs. The exit code is 0 when the tests passed, the thresholds are met and nothing regressed; 1 when a test, the ledger, the lock, a threshold or a regression failed, or a gated run is not whole; 2 for a mistake of the call, a program that does not build, a saved report that cannot be compared, or a report that cannot be written. Every report that was asked for is written also when the exit code is 1.

## What it counts, and what it cannot see

This is not the coverage of statements or branches (`varemara test -cover`, a later step). It counts the **routes** to the tags of errors and outcomes, one for each way from a function that a test enters, and says for each whether a test ran it and whether a test checked it. A line that ran is no route that was checked, and a route that was checked says nothing of the lines beside it. The coverage of statements is step 27.8; when it comes, the two are to be measured together and compared again.

The **tags** are in the JSON, with the rules of the ledger of `varemara test` (SPEC §15), and in no count. A route and its tag can differ: the route of an error that came to the test through a helper is checked by `err.HasRoute(Order.NoName)`, and the ledger asks for more than one step there.

What the source does not say is said, never guessed:

- **An error that a thread passes back.** `fail t.Join()` passes on an error whose route was made on the thread; `Join` returns an `error`, not a `cant`, so the inventory has no route from the function to the tag of the thread's work. A test that makes it happen shows it under "Ran and not counted". An outcome that the thread grows is in the inventory: its route goes through the function literal of the thread.
- **An error that is kept.** An error that a function puts in a field or a variable and passes on later with `fail err`, as a writer does that fails once and for good, left the call that made it long ago. The search does not follow it, and a test that makes it happen shows it under "Ran and not counted".
- **Outcomes of what is passed in.** `Save(w io.Writer)` does not know which events `w.Write` has: a file has one, a buffer none, and the writer of somebody else any number. There is no route for them, and nothing to miss. The report names the functions that make such a call, and which of their events matter is up to you: write a test that passes the writer in and asks for the event. What a test ran there is shown and not counted:

```text
TestCache (passed_test.vare:21:6)
  checked   Save->Writer.Write=>*      passed.vare:29:11  event, depends on what is passed in, not counted
    checked   Save->Cache.Write=>Kept  passed.vare:17:2   event
  checked   Save=>Saved                passed.vare:30:2   event

These functions call something that is passed in, which can have many events of its own.
They are not known here and not counted: write tests for those that matter to you.
  Save  Writer.Write  passed.vare:29:11
  Each  func(c byte)  passed.vare:43:3
```

  The text names the first ten calls, and `-json` all of them. A call that a function outside the selected packages makes, such as `io.WriteString(w, s)`, is not among them. An error is another matter: `Save->Writer.Write.*` is a route, since `Save` passes it on and a test can make it happen.
- **Tests that depend on time.** A function that a test entered through a thread or a table, and that the source does not name, starts routes when the run shows that it failed or had an outcome. When that depends on the timing of the threads, two runs have different routes: `net/http` had 1,959 error routes in one run and 2,066 in the next. A regression of such a package can be one of the timing: run it again before you believe it.
- **Recursion.** A route stops where a function would call itself again, directly or through others (a `recursion` limitation, which hides no route of its own: the routes without the repetition are all there). A run that repeats a function, `Walk->Walk->Walk.Bottom`, is outside the inventory; the route without the repetition is in it.
- **Open calls.** Where several functions may stand behind a call, the route of an error ends there with `*` (see "Where a route ends"). A route through a place that the source leaves open in another way says so in `uncertain`: `interface` and `value` for an open call, `through` for a package with `//vare:nostep`, `resume` for a `resume` block, `branch` for a step that names itself with `branch`.
- **Functions that only pass errors on.** A function with `cant` and no tag of its own is in the list of the functions that no test reaches only through the tags below it. When its last test is taken away its routes leave the total, and the share can rise; `-fail-on-regression` says it, since those routes ran before and do not now.
- **Limits.** `-limit N` (10000 by default) bounds the routes of each search, and the work of a search has a budget; a search that stopped makes the counts of its kind `known routes only`, and its thresholds and regressions incomplete. A call whose target the graph does not know is an `unresolved` limitation.
- **Helpers.** A check counts in a file `_test.vare`, and in a file that imports `testing`: several packages may share the function that compares the routes of an error. `internal/testroutes` of the library is one, a list of the routes on which the errors of a test may come, each of which must be met.
- **Repetitions.** A test that makes the same error in the same way a thousand times shows it once: what is counted is which routes a test ran and checked, not how often.
- **Evidence.** An error in its reduced form (§9.4: a `fail` or a `Clone` that had no memory for its route) cannot be placed on a route: it is listed as `reduced` under "Ran and not counted". An error that `FromJson` made ran in no function of the program, and counts for nothing. A leaf that a recording read back (`Load`) credits nothing, a copy of a leaf (`Without`, `Only`) credits its original, and a check through a function value or a method value of a question is not seen.
- **Builds.** The report is the same with the native backend, gcc and clang, plain or sanitized, and under the thread sanitizer, but for the backend and the options of the build (`internal/e2e.TestRoutesMatrix`). An ordinary program has nothing of the evidence, and an ordinary program of tests only the bookkeeping that does nothing without `-evidence` (`TestEvidenceAbsent`). `docs/BENCHMARKS.md` has what it costs.

## Every command

```text
varemara routes ./...                                     # every route, below the tests
varemara routes -errors ./... ; varemara routes -outcomes ./...
varemara routes -missing ./... ; varemara routes -unasserted ./...
varemara routes -func UserService.CreateUser ./service
varemara routes -run TestCreate ./service                 # filtered: incomplete
varemara routes -limit 500 ./...                          # a smaller bound of each search
varemara routes -backend c -cc clang -sanitize ./...      # the build of the tests
varemara routes -json report.json -html report.html ./...
varemara routes -json - ./... > report.json
varemara routes -min-errors 90 -min-outcomes 95 ./...
varemara routes -baseline main.json -fail-on-regression ./...
VAREMARA_RECORD=routes.destiny varemara routes ./...    # what the tool did
varemara test -evidence tests.evidence ./service            # the stream alone (SPEC §28.3)
```

## The page

`-html FILE` writes the same report as one page that works without a network and without a server: open it in a browser. The counts come first, then the comparison and the thresholds when they were asked for, then the routes below their tests, the functions that no test reaches and what the searches could not see. Each test and each route opens from the mouse or the keyboard (Tab to it, Enter), also with scripts off. A route stands there once, below the first test that ran it, and names the others. With scripts on, a search of the routes and filters by kind and by what the tests did choose the routes that are shown; the counts never change with them. `/` moves to the search and Escape clears it. The page also has the document of the JSON in it, in the element `script#routes-data`.

## The JSON, schema 1

`-json FILE` writes the report into the file, through a file beside it that takes its place only when all of it is written; `-json -` writes it to the standard output, which then has nothing else. The same inputs and evidence give the same bytes. An editor reads `routes` and `openCalls`, marks `place` by `status`, and shows `route`; CI reads `summary` and `policy`. The document has no absolute path, no message of the tested program, no value of its metadata, no payload of a tree, no time and no address. Every list is an array, empty when it has nothing; a value that is not known is `null`.

| Field | Type | What it is |
|---|---|---|
| `schemaVersion` | integer | `1` |
| `build.compiler`, `build.target`, `build.backend` | string or null | the version of the compiler, the target and the backend of the instrumented tests; null when no test ran |
| `build.options` | array of strings | `release`, `sanitize`, `sanitize-threads`, `no-bounds-check`, `no-simd`, `cpu=...` |
| `build.sourceDigest` | string | the SHA-256, in hexadecimal, of a line `path hash` for each selected package in the order of the paths, where `hash` is the SHA-256 of its files that are no test files (SPEC §28.3) |
| `build.revision` | string or null | the revision of the source; null when it is not known |
| `selection.patterns` | array of strings | the patterns of the call as they were given (`./...`, `service`), sorted; `.` when none was given |
| `selection.packages` | array of strings | the selected packages, by import path, sorted |
| `selection.testFilter` | string or null | the text of `-run` |
| `selection.routeLimit` | integer | the limit of the routes of a search |
| `status.complete` | boolean | whether the evidence is whole: no filter, no stream cut, no record dropped or late |
| `status.tests` | string | `passed`, `failed`, or `none` when no selected package has tests |
| `status.problems` | array of `{package, reason, detail}` | why the evidence is not whole: `truncated`, `dropped`, `filter`, `late`, `outside`, `missing` |
| `status.failedTests` | array of strings | the tests that failed |
| `summary.errors`, `summary.outcomes` | a count | the routes of the tests; those below an open call are in none, and neither is an open route of outcomes |
| `summary.main` | `{errors, outcomes}` of counts | the routes from the functions `main` |
| `summary.unreachedFunctions` | integer | the length of `unreached` |
| a count | `{checked, ran, notRun, unreached, status}` | how many routes are checked, ran without a check, and did not run; how many tags are of functions that no test reaches; and `complete`, `partial` (the search could not see every route) or `unavailable`. A threshold takes the share `checked / (checked + ran + notRun + unreached)` |
| `routes` | array of routes | the routes, sorted by the package and the name of the function that they start at, errors before outcomes, then by the key. The open ones are in `openCalls` |
| a route: `key` | string | the structural identity: kind, steps by import path and name, tag; never a line or an address |
| `route` | string | the route as `cant -routes` prints it; two routes may print alike |
| `kind` | string | `error` or `outcome` |
| `status` | string | `checked`, `ran` or `not run` |
| `main` | boolean | whether it starts at a function `main` |
| `package`, `function` | strings | the function that it starts at |
| `tag` | string | the name of the tag, or `*` for an open route |
| `declaredIn` | `{package, function}` or null | the declaration of the tag when no step declares it (a function of a package with `//vare:nostep`) |
| `steps` | array of `{package, function}` | the steps from the entry to the tag |
| `place` | a place or null | the `fail` or the `grow`, the open call, or the call that leaves the selected packages |
| `calls` | array of places | the calls of the route, by package, file and line |
| `uncertain` | array of strings | `interface`, `value`, `through`, `resume`, `branch` |
| `below` | string or null | the first test, or the function `main`, that can reach it: `path.TestName` |
| `tests` | array of strings | the tests that ran it, a case as `path.TestName/case`, sorted |
| `checks` | array of `{test, place}` | the checks that named it, sorted by test and place |
| a place | `{file, package, name, line, column}` | `file` is the file from the directory of the call, with `/` between the names, and null when it has none there (another module, or the library that the compiler carries); `package` is the import path and `name` the name of the file in its directory. Lines and columns start at 1, and a column counts bytes |
| `openCalls` | array of `{calls, route, through}` | the routes that end at a call that several functions may stand behind: the method or the type that is called, the route, and the routes that tests ran through the call. One of outcomes is here only when a test ran an outcome through it, and it is in no count |
| `passedIn` | array of `{package, function, calls, place}` | the functions that call something that is passed in, which can have outcomes of its own: what is called, and where. No count has them |
| `unreached` | array of `{package, function, errors, outcomes, place}` | the functions that declare a tag and that no test reaches: their tags of each kind, and their place |
| `tags` | array of `{kind, package, function, tag, status, place, tests, checks}` | every declared tag of the selection, by the rules of the ledger (SPEC §15); no count has them |
| `unmatched` | array of `{key, reason, tests}` | paths that ran in a selected package and that the inventory does not have (`not-in-inventory`), or errors without a route (`reduced`); counted nowhere. The key has every step; the text and the page show the first and the last eight of a route with more than 17 |
| `limitations` | array of `{kind, package, function, reason, detail, partial, places}` | what a search from the function could not see: `limit`, `budget`, `unresolved` (partial) and `recursion` (not partial) |
| `labelled` | array of `{test, status, ran, checked}` | the evidence of runs that credit nothing: `fail`, `parent` (a parent failed), `unended`, `late` |
| `policy` | null, or `{gates, regression}` | the thresholds and the regressions; null without a flag that asks for one |
| `policy.gates[]` | `{flag, kind, required, checked, total, needed, status, reasons, missing}` | one for each threshold, `-min-errors` first: the flag, `errors` or `outcomes`, the percentage as a string with two decimals (`"66.67"`), how many of how many are checked, how many more it needs (0 when met), `passed`, `failed` or `incomplete`, why the measurement is not whole, and what is not checked: the keys of the routes, then `unreached path.Function : Tag` |
| `policy.regression[]` | `{kind, status, reasons, lostCheck, lostRun, unreached, fell}` | with `-fail-on-regression`, one for `errors` and one for `outcomes`; empty without it: the status, why the comparison is not whole, the keys of the routes checked or run before and not now, the functions that a test reached before and none reaches now, and the shares that fell (`{measure, before, after}`, where `measure` is `checked` or `ran` and a share is `{part, total}`) |
| `comparison` | null, or an object | the comparison with the saved report of `-baseline`; null without it |
| `comparison.baseline` | `{compiler, sourceDigest, revision}` | the identity of the saved report |
| `comparison.notes` | array of strings | what makes either report not whole: evidence that is not whole, failed tests, no test run, counts that are `partial` or `unavailable` |
| `comparison.before` | a summary | the `summary` of the saved report; that of now is `summary` |
| `comparison.newlyChecked`, `newlyRan` | arrays of keys | routes of both reports that were not checked, or did not run, before, and do now |
| `comparison.lostCheck`, `lostRun` | arrays of keys | routes that were checked, or ran, before, and are not now: those of both reports, and those that are gone because no test enters their function, which is still there |
| `comparison.added`, `addedUnchecked`, `removed` | arrays of keys | routes only now, those of them that are not checked, and routes only before |
| `comparison.newlyUnreached` | array of strings | the functions (`path.Function`) that a test reached before and none reaches now |

The report is written one route at a time, and `-baseline` reads a saved one the same way, with checks: a field that the schema does not have or that is missing, another version, two routes of one key, a status that the tests and the checks of the route do not give, and counts that are not those of the routes are refused.

## A complete example

The package `example.org/covtool/ok` (`tools/routes/testdata/mod/ok`):

```vare
// Package ok has a route of an error and an outcome, which its test checks.
package ok

// Save fails when n is above 0.
func Save(n int) cant Full {
	if n > 0 {
		fail Full("the disk is full")
	}
}

// Create calls Save.
func Create(n int) cant { try Save(n) }

// Hit grows its outcome.
func Hit(n int) grows Hit {
	grow Hit(damage: n)
}
```

and its test:

```vare
package ok

import (
	"destiny"
	"os"
	"strings"
	"testing"
)

// count adds a line to the file that the variable COVERAGE_COUNTER names, when it names one: the
// test of the tool counts the runs of the tests of each package by it.
func count(t *testing.T, line string) {
	name := os.Getenv("COVERAGE_COUNTER")
	if name == "" {
		return
	}
	old, err := os.ReadFile(name)
	if err != nil {
		free(err)
		old = nil
	}
	all := strings.Concat(context.temp, strings.FromBytes(old, context.temp), line, "\n")
	if err := os.WriteFile(name, strings.Bytes(all, context.temp), 0o644); err != nil {
		t.Fatal(err.Message)
	}
	free(old)
}

func TestCreate(t *testing.T) {
	count(t, "ok")
	err := Create(1)
	defer free(err)
	if !err.HasRoute(Create->Save.Full) {
		t.Error("no route")
	}
}

func TestHit(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	context.fate = tree
	Hit(1)
	if !tree.HasRoute(Hit.Hit) {
		t.Error("no outcome")
	}
}
```

`varemara routes -json - testdata/mod/ok`, in `tools/routes`, writes (the test of the command keeps this example true):

```json
{
  "schemaVersion": 1,
  "build": {
    "compiler": "0.8.12",
    "target": "linux/amd64",
    "backend": "native",
    "options": [],
    "sourceDigest": "d370332f40e6029674828ae2e0e8d84d268c56f2277e0a12f10ebc8204eb0062",
    "revision": null
  },
  "selection": {
    "patterns": [
      "testdata/mod/ok"
    ],
    "packages": [
      "example.org/covtool/ok"
    ],
    "testFilter": null,
    "routeLimit": 10000
  },
  "status": {
    "complete": true,
    "tests": "passed",
    "problems": [],
    "failedTests": []
  },
  "summary": {
    "errors": {
      "checked": 1,
      "ran": 0,
      "notRun": 0,
      "unreached": 0,
      "status": "complete"
    },
    "outcomes": {
      "checked": 1,
      "ran": 0,
      "notRun": 0,
      "unreached": 0,
      "status": "complete"
    },
    "main": {
      "errors": {
        "checked": 0,
        "ran": 0,
        "notRun": 0,
        "unreached": 0,
        "status": "complete"
      },
      "outcomes": {
        "checked": 0,
        "ran": 0,
        "notRun": 0,
        "unreached": 0,
        "status": "complete"
      }
    },
    "unreachedFunctions": 0
  },
  "routes": [
    {
      "key": "error-route example.org/covtool/ok.Create -> example.org/covtool/ok.Save : Full",
      "route": "Create->Save.Full",
      "kind": "error",
      "status": "checked",
      "main": false,
      "package": "example.org/covtool/ok",
      "function": "Create",
      "tag": "Full",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "function": "Create"
        },
        {
          "package": "example.org/covtool/ok",
          "function": "Save"
        }
      ],
      "place": {
        "file": "testdata/mod/ok/ok.vare",
        "package": "example.org/covtool/ok",
        "name": "ok.vare",
        "line": 7,
        "column": 3
      },
      "calls": [
        {
          "file": "testdata/mod/ok/ok.vare",
          "package": "example.org/covtool/ok",
          "name": "ok.vare",
          "line": 12,
          "column": 31
        }
      ],
      "uncertain": [],
      "below": "example.org/covtool/ok.TestCreate",
      "tests": [
        "example.org/covtool/ok.TestCreate"
      ],
      "checks": [
        {
          "test": "example.org/covtool/ok.TestCreate",
          "place": {
            "file": "testdata/mod/ok/ok_test.vare",
            "package": "example.org/covtool/ok",
            "name": "ok_test.vare",
            "line": 33,
            "column": 6
          }
        }
      ]
    },
    {
      "key": "outcome-route example.org/covtool/ok.Hit : Hit",
      "route": "Hit.Hit",
      "kind": "outcome",
      "status": "checked",
      "main": false,
      "package": "example.org/covtool/ok",
      "function": "Hit",
      "tag": "Hit",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "function": "Hit"
        }
      ],
      "place": {
        "file": "testdata/mod/ok/ok.vare",
        "package": "example.org/covtool/ok",
        "name": "ok.vare",
        "line": 16,
        "column": 2
      },
      "calls": [],
      "uncertain": [],
      "below": "example.org/covtool/ok.TestHit",
      "tests": [
        "example.org/covtool/ok.TestHit"
      ],
      "checks": [
        {
          "test": "example.org/covtool/ok.TestHit",
          "place": {
            "file": "testdata/mod/ok/ok_test.vare",
            "package": "example.org/covtool/ok",
            "name": "ok_test.vare",
            "line": 43,
            "column": 6
          }
        }
      ]
    }
  ],
  "openCalls": [],
  "passedIn": [],
  "unreached": [],
  "tags": [
    {
      "kind": "outcome",
      "package": "example.org/covtool/ok",
      "function": "Hit",
      "tag": "Hit",
      "status": "checked",
      "place": {
        "file": "testdata/mod/ok/ok.vare",
        "package": "example.org/covtool/ok",
        "name": "ok.vare",
        "line": 16,
        "column": 2
      },
      "tests": [
        "example.org/covtool/ok.TestHit"
      ],
      "checks": [
        {
          "test": "example.org/covtool/ok.TestHit",
          "place": {
            "file": "testdata/mod/ok/ok_test.vare",
            "package": "example.org/covtool/ok",
            "name": "ok_test.vare",
            "line": 43,
            "column": 6
          }
        }
      ]
    },
    {
      "kind": "error",
      "package": "example.org/covtool/ok",
      "function": "Save",
      "tag": "Full",
      "status": "checked",
      "place": {
        "file": "testdata/mod/ok/ok.vare",
        "package": "example.org/covtool/ok",
        "name": "ok.vare",
        "line": 7,
        "column": 3
      },
      "tests": [
        "example.org/covtool/ok.TestCreate"
      ],
      "checks": [
        {
          "test": "example.org/covtool/ok.TestCreate",
          "place": {
            "file": "testdata/mod/ok/ok_test.vare",
            "package": "example.org/covtool/ok",
            "name": "ok_test.vare",
            "line": 33,
            "column": 6
          }
        }
      ]
    }
  ],
  "unmatched": [],
  "limitations": [],
  "labelled": [],
  "policy": null,
  "comparison": null
}
```
