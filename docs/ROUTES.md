# The routes that your tests check

`varemara routes` (SPEC §28) says which routes of errors and of outcomes the tests of a selection of packages ran, and which of them a test checked. A package can pass the ledger of its tags (SPEC §15) while one caller of a failure has never run it; route coverage shows the difference. This page is for the people and the programs that read its reports: the text for a terminal, and the JSON of schema 1 for agents and CI.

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

The command loads the selected packages once, finds every route that the call graph allows from each of their functions (the inventory: `cant -routes` and `grows -routes` by declarations), runs the tests of each package with test files once, with the evidence of SPEC §28.3, and counts four rows: error tags, error routes, outcome tags and outcome routes. Each row has the **possible** items, the **executed** ones (a test ran them) and the **asserted** ones (a check in a test file found that route in the error or the leaf that the test made). An asserted item is always an executed one.

The flags of the build are those of `varemara test`: `-backend native|c`, `-cc`, `-sanitize`, `-sanitize-threads`, and `-run` to filter the tests (the report then says that its evidence is incomplete). `-limit N` bounds the routes of each search (10000 by default); a row whose search stopped says `known routes only`.

What the tests print, and their failures, go to the standard error output. The exit code is 0 when every test passed, 1 when a test, the ledger or the lock failed (the report is written all the same, and a test that failed counts for nothing), and 2 when nothing can be counted.

## The text

```text
Varemara routes
                  Possible   Executed            Asserted
Error tags               4     3  75.00%           3  75.00%
Error routes            12     6  50.00%           5  41.67%
Outcome tags             1     1 100.00%           1 100.00%
Outcome routes           4     3  75.00%           2  50.00%
```

The four rows of the selection come first, then those of each package and of each function in it. `-errors`, `-outcomes`, `-missing` and `-unasserted` list the items one by one after the functions of each package; `-func Name` shows one function in place of the packages. These flags choose what is shown, never what is counted:

```text
asserted               route UserService.CreateUser->Save.DiskFull  example.org/cov/store/store.vare:10:3
    calls at service.vare:16:6, service.vare:17:6
    executed by TestCreate
    asserted by TestCreate at service_test.vare:24:6
executed, unasserted   route UserService.UpdateUser->Save.DiskFull  example.org/cov/store/store.vare:10:3
    calls at service.vare:25:6
    executed by TestUpdate
never executed         route UserService.DeleteUser->Save.DiskFull  example.org/cov/store/store.vare:10:3
    calls at service.vare:31:6
```

An item that is `executed, unasserted` ran in a test that never checked its route. To check it, call the function in a test and ask for the route of what it gave, from the function to the tag: `err.HasRoute(UserService.UpdateUser->Save.DiskFull)` for an error, `tree.HasRoute(UserService.UpdateUser->audit.Audited)` for an outcome on the tree of the test. A check of the tag alone, or of a shorter end, does not assert the longer route.

## From executed to asserted

The two examples [`routes-errors`](../examples/routes-errors) and [`routes-events`](../examples/routes-events) each have one route that a test runs and does not check, and beside the tests the same file with the check, `main_test.vare.after`. The repair is in the test that already makes the route happen, never in a new test that only calls the function:

1. Find the route and the test: `varemara routes -unasserted -func Parse ./pkg` gives `executed, unasserted   route Parse->parseLine->parseValue.BadNumber` and `executed by TestBadNumberInALine`.
2. In that test, ask for the whole route where it asks less. An error: `err == nil` becomes `!err.HasRoute(Parse->parseLine->parseValue.BadNumber)`. An outcome: give the call a tree in `context.fate`, take it out behind the call, and ask `tree.HasRoute(Process->release.Released)`; with threads, behind the join of every thread that grows on the tree.
3. Run the command again: the route is `asserted by TestBadNumberInALine at main_test.vare:45:6`, and the routes that end it (`parseLine->parseValue.BadNumber`) with it.

A route that no test executes is not repaired by a check: a test has to make it happen first. When it cannot (a thread that the system does not give, a disk that is full), the route stays `never executed`, and that is the truth of the tests.

## The recording of the tool

With `VAREMARA_RECORD=FILE` in its environment the command records what it did, as every tool does (SPEC §25), and `varemara destiny FILE` reads it. Its own outcomes are `Analysed` for each selected package, with the number of its items and whether it has tests, at `main->run->analysed.Analysed`, and `Written` for each report written as JSON or as a page, with its format and whether it went to the standard output, at `main->run->written.Written`; the library adds what it did with the files and the programs that the command started. No value names a route, a test or a function of the program that was measured. The tests that the command runs do not get the variable: they and the compiler that builds them record nothing into the file of the command.

## Thresholds

```text
varemara routes -min-errors 90 -min-outcomes 95 ./...
```

`-min-errors P` and `-min-outcomes P` require that at least P percent of the **error routes**, or of the **outcome routes**, of the whole selection are asserted. P is a number from 0 to 100 with at most two decimals (`90`, `66.67`, `100.00`); anything else is refused with the exit code 2 before the tests run, and so is a threshold of a kind that the selection does not have (no denominator). A row meets P when `asserted × 10000 ≥ P × 100 × possible`, worked out exactly: 2 of 3 routes is shown as 66.67% and does not meet 66.67, and equality passes. The thresholds look at the rows of the selection; `-func`, `-errors`, `-missing` and the other details never change them.

A measurement that is not whole cannot meet a threshold of its kind: tests filtered by `-run`, tests that failed, evidence that was cut, and a search of that kind that stopped (`known routes only`). Such a threshold is `incomplete`. A search that stopped for the other kind does not matter.

```text
policy:
    -min-errors 66.67: failed, 2 of 3 error routes asserted, 1 more needed
        executed, unasserted B->Save.Full
    -min-outcomes 100.00: passed, 1 of 1 outcome routes asserted
```

The report ends with a line for each threshold and, under one that is not met, the routes of its kind that no test asserted. The exit code is 1 when a threshold is failed or incomplete, as when a test fails, and every report that was asked for is written all the same. A mistake of the call, a program that does not build or a report that cannot be written is 2, before any threshold.

## Comparing with a saved report

```text
varemara routes -json routes.json ./...                 # at one revision, kept by CI
varemara routes -baseline routes.json ./...             # at a later one
```

`-baseline FILE` reads a JSON of schema 1 that an earlier run wrote and compares it with this run; the file is read and never written, and `-json` or `-html` that name it are refused. It is checked before the tests run: a file that is no report of this schema (the checked reader of the JSON, which refuses counts that cannot be), or one of another selection (`selection.patterns`, `selection.routeLimit`, `selection.testFilter`) is refused with the exit code 2 and the field that differs, its value there and here. After the tests the builds are compared (`build.target`, `build.backend`, `build.options`) when both reports ran tests. The version of the compiler, the revision and the lines of the sources may differ, and packages and functions may come and go under the same patterns.

Items are matched by their keys, which have no line: a route whose lines moved is unchanged, and one that was renamed is removed and added. The text says the digests of the two sources, what makes either side not whole, the four rows now with their changes (counts, and the percentages in points, rounded for the display alone), the packages and functions that changed, and the lists:

```text
compared with the saved report (sources f9bb0b4c4f11 then, 419a55239094 now; the revisions are not known):
                Possible      Executed                 Asserted
Error tags             2    +0       2    +0   +0.00 pp       2    +0   +0.00 pp
Error routes           7    +1       6    +0  -14.29 pp       5    +1   +4.76 pp
...
newly asserted:
    route Clear->Save.Full

asserted before, not now:
    route Update->Save.Full

added, not asserted:
    route Flush->Log.Lost

removed:
    route Delete->Save.Full
```

A lost assertion is listed even when a gain elsewhere keeps the row as it was. The JSON has the same in `comparison`, the page in a section of its own.

## Failing on a regression

`-fail-on-regression` (with `-baseline`) makes the exit code 1 when, for the errors or for the outcomes, each decided apart:

- an item of both reports was executed before and is not now, or was asserted before and is not now: a gain elsewhere does not hide it;
- a row of the kind (its tags, its routes) that is not empty in either report has a smaller fraction of executed, or of asserted, items now: compared exactly, `after × possible before < before × possible after`, so that 2 of 3 and 66667 of 100001, both shown as 66.67%, are told apart;
- the comparison is not whole for the kind: a problem of a stream of either run, filtered tests, tests that failed or did not run, a search of the kind that stopped. The result is then `incomplete`, and its losses are listed too.

```text
policy:
    -fail-on-regression errors: failed, 1 asserted before, not now, error routes executed fell from 6 of 6 to 6 of 7
        asserted before, not now   route Update->Save.Full
    -fail-on-regression outcomes: passed
```

Without the flag the comparison only reports. The JSON has the results in `policy.regression`, and the page in the section of the thresholds, with links to the rows of the comparison and to the items that were lost.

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

Run both with the same patterns, `-limit`, `-run`, `-backend`, `-cc` and sanitizers: a saved report of another selection or build is refused with the exit code 2 and the field that differs. The exit code is 0 when the tests passed, the thresholds are met and nothing regressed; 1 when a test, the ledger, the lock, a threshold or a regression failed, or a gated run is not whole; 2 for a mistake of the call, a program that does not build, a saved report that cannot be compared, or a report that cannot be written. Every report that was asked for is written also when the exit code is 1.

## What it counts, and what it cannot see

This is not the coverage of statements or branches (`varemara test -cover`, a later step). It counts the **tags** of errors and outcomes (the ledger of `varemara test` asks for a test of each), the **routes** to them, a route for each way through the declarations of the selected packages, and for each whether a test **executed** it (made it happen in a test that passed) and **asserted** it (asked for that route, or one that ends it, of the error or the tree that the test made). A line that ran is no route that was asserted, and a route that was asserted says nothing of the lines beside it. The coverage of statements is step 27.8; when it comes, the two are to be measured together and compared again.

The inventory is what the call graph allows, as `varemara cant -routes` and `varemara grows -routes` print it. What the graph cannot follow is said, never guessed:

- **An error that a thread passes back.** `fail t.Join()` passes on an error whose route was made on the thread; `Join` returns an `error`, not a `cant`, so the inventory has no route from the function to the tag of the thread's work. A test that makes it happen shows it under "ran outside the inventory". An outcome that the thread grows is in the inventory: its route goes through the function literal of the thread.
- **Recursion.** A route stops where a function would call itself again, directly or through others (a `recursion` limitation, which hides no route of its own: the routes without the repetition are all there). A run that repeats a function, `Walk->Walk->Walk.Bottom`, is outside the inventory; the route without the repetition is in it.
- **Candidates.** A call of a method of an interface may run any method of that name that the program has, and a call of a function value any function that is stored as one: such routes are counted, with `uncertain: interface` or `value`, and so are routes through a package with `//vare:nostep` (`through`), from a `resume` block (`resume`) and from a step that names itself with `branch` (`branch`).
- **Limits.** `-limit N` (10000 by default) bounds the routes of each search, and the work of a search has a budget; a search that stopped makes its row `known routes only`, and its thresholds and regressions incomplete. A call whose target the graph does not know is an `unresolved` limitation.
- **Evidence.** An error in its reduced form (§9.4: a `fail` or a `Clone` that had no memory for its route) cannot be placed on a route: it is listed as `reduced` under "ran outside the inventory". An error that `FromJson` made ran in no function of the program, and counts for nothing. A leaf that a recording read back (`Load`) credits nothing, a copy of a leaf (`Without`, `Only`) credits its original, and a check through a function value or a method value of a question is not seen.
- **Builds.** The report is the same with the native backend, gcc and clang, plain or sanitized, and under the thread sanitizer, but for the backend and the options of the build (`internal/e2e.TestRoutesMatrix`). An ordinary program has nothing of the evidence, and an ordinary program of tests only the bookkeeping that does nothing without `-evidence` (`TestEvidenceAbsent`). `docs/BENCHMARKS.md` has what it costs.

## Every command

```text
varemara routes ./...                                     # the four rows, by package and function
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

`-html FILE` writes the same report as one page that works without a network and without a server: open it in a browser. The summary and the rows of each package and function come first; each package, function and item opens from the mouse or the keyboard (Tab to it, Enter), also with scripts off. With scripts on, a search of the routes and filters by kind and by evidence choose the items that are shown; the counts never change with them. `/` moves to the search and Escape clears it. The page also has the document of the JSON in it, in the element `script#routes-data`.

## The JSON, schema 1

`-json FILE` writes the report into the file, through a file beside it that takes its place only when all of it is written; `-json -` writes it to the standard output, which then has nothing else. The same inputs and evidence give the same bytes. The document has no absolute path, no message of the tested program, no value of its metadata, no payload of a tree, no time and no address. Every list is an array, empty when it has nothing; a value that is not known is `null`.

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
| `summary` | `{errorTags, errorRoutes, outcomeTags, outcomeRoutes}` | the four rows of the selection |
| a row | `{possible, executed, asserted, status}` | integers, and `complete`, `partial` (the search could not see every route) or `unavailable`. A percentage is `executed / possible`; with `possible` 0 there is none |
| `packages` | array of `{path, summary, functions}` | the rows of each package, sorted by path; `functions` is an array of `{name, summary}` sorted by name, the rows of the items that each function owns |
| `items` | array | every possible item, sorted by the package and the name of its owner, its kind and its key |
| `items[].key` | string | the structural identity: kind, steps by import path and name, tag; never a line or an address |
| `items[].kind` | string | `error-tag`, `error-route`, `outcome-tag`, `outcome-route` |
| `items[].owner` | `{package, name}` | the declaration of a tag, the root of a route |
| `items[].tag` | string | the name of the tag |
| `items[].under` | string, left out when empty | the key of the open route that a test ran this route through (SPEC §28.9): the route is evidence, and no count has it |
| `items[].declaredIn` | `{package, name}` or null | the declaration of the tag when no step declares it (a function of a package with `//vare:nostep`) |
| `items[].steps` | array of `{package, name}` | the steps from the root to the tag; a tag has its declaration alone |
| `items[].display` | string | the route as `cant -routes` prints it; two items may print alike |
| `items[].sites` | array of sites | its calls, its `fail` or its `grow` |
| a site | `{kind, package, file, line, column, observed}` | `call`, `fail`, `grow` or `check`; the file is in the directory of the package; `observed` is true for a place that a run saw |
| `items[].uncertain` | array of strings | why the route is a candidate of the call graph: `interface`, `value`, `through`, `resume`, `branch` |
| `items[].executed`, `items[].asserted` | boolean | whether a test executed it, asserted it |
| `items[].executedBy` | array of strings | the tests, `path.TestName`, a case as `path.TestName/case`, sorted |
| `items[].assertedBy` | array of `{test, site}` | the checks, sorted by test and place |
| `unmatched` | array of `{key, reason, tests}` | paths that ran from a root of the inventory and that it does not have (`not-in-inventory`), or errors without a route (`reduced`); counted nowhere |
| `limitations` | array of `{kind, root, reason, detail, partial, sites}` | what a search could not see: `limit`, `budget`, `unresolved` (partial) and `recursion` (not partial) |
| `labelled` | array of `{test, status, executed, asserted}` | the evidence of runs that credit nothing: `fail`, `parent` (a parent failed), `unended`, `late` |
| `policy` | null, or `{gates}` | the thresholds of `-min-errors` and `-min-outcomes`; null without them |
| `policy.gates[]` | `{flag, kind, required, possible, asserted, needed, status, reasons, missing}` | one for each threshold, `-min-errors` first: the flag, `error-route` or `outcome-route`, the percentage as a string with two decimals (`"66.67"`), the row of the selection, how many asserted routes more it needs (0 when met), `passed`, `failed` or `incomplete`, why the measurement is not whole, and the keys of the routes of the kind that no test asserted, sorted |
| `policy.regression[]` | `{kind, status, reasons, lostExecution, lostAssertion, fell}` | with `-fail-on-regression`, one for `errors` and one for `outcomes`; empty without it: the status, why the comparison is not whole, the keys of the items of the kind executed or asserted before and not now, and the rows of the kind whose fraction fell (`{row, measure, before, after}`, `measure` is `executed` or `asserted`) |
| `comparison` | null, or an object | the comparison with the saved report of `-baseline`; null without it |
| `comparison.baseline` | `{compiler, sourceDigest, revision}` | the identity of the saved report |
| `comparison.notes` | array of strings | what makes either report not whole: evidence that is not whole, failed tests, no test run, a row that is `partial` or `unavailable` |
| `comparison.summary` | the four rows, each `{before, after}` of counts | the rows of the selection in the saved report and now |
| `comparison.packages[]` | `{path, change, summary, functions}` | every package of either report, sorted, `added`, `removed` or `kept`, with its rows before and after (a zero row where it was not) and its functions so (`{name, change, summary}`, sorted) |
| `comparison.newlyExecuted`, `newlyAsserted` | arrays of keys | items of both reports that were not executed, not asserted, before, and are now |
| `comparison.lostExecution`, `lostAssertion` | arrays of keys | items of both reports that were executed, asserted, before, and are not now |
| `comparison.added`, `newUncovered`, `removed` | arrays of keys | items only now, those of them not asserted, and items only before |

`tools/routes/internal/report` reads a document back with checks: a field that the schema does not have, another version, two items of one identity, flags that are not the lists, and counts that cannot be (more asserted than executed, more executed than possible, a summary that is not the count of the items) are refused.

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
    "errorTags": {
      "possible": 1,
      "executed": 1,
      "asserted": 1,
      "status": "complete"
    },
    "errorRoutes": {
      "possible": 2,
      "executed": 2,
      "asserted": 2,
      "status": "complete"
    },
    "outcomeTags": {
      "possible": 1,
      "executed": 1,
      "asserted": 1,
      "status": "complete"
    },
    "outcomeRoutes": {
      "possible": 1,
      "executed": 1,
      "asserted": 1,
      "status": "complete"
    }
  },
  "packages": [
    {
      "path": "example.org/covtool/ok",
      "summary": {
        "errorTags": {
          "possible": 1,
          "executed": 1,
          "asserted": 1,
          "status": "complete"
        },
        "errorRoutes": {
          "possible": 2,
          "executed": 2,
          "asserted": 2,
          "status": "complete"
        },
        "outcomeTags": {
          "possible": 1,
          "executed": 1,
          "asserted": 1,
          "status": "complete"
        },
        "outcomeRoutes": {
          "possible": 1,
          "executed": 1,
          "asserted": 1,
          "status": "complete"
        }
      },
      "functions": [
        {
          "name": "Create",
          "summary": {
            "errorTags": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            },
            "errorRoutes": {
              "possible": 1,
              "executed": 1,
              "asserted": 1,
              "status": "complete"
            },
            "outcomeTags": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            },
            "outcomeRoutes": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            }
          }
        },
        {
          "name": "Hit",
          "summary": {
            "errorTags": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            },
            "errorRoutes": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            },
            "outcomeTags": {
              "possible": 1,
              "executed": 1,
              "asserted": 1,
              "status": "complete"
            },
            "outcomeRoutes": {
              "possible": 1,
              "executed": 1,
              "asserted": 1,
              "status": "complete"
            }
          }
        },
        {
          "name": "Save",
          "summary": {
            "errorTags": {
              "possible": 1,
              "executed": 1,
              "asserted": 1,
              "status": "complete"
            },
            "errorRoutes": {
              "possible": 1,
              "executed": 1,
              "asserted": 1,
              "status": "complete"
            },
            "outcomeTags": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            },
            "outcomeRoutes": {
              "possible": 0,
              "executed": 0,
              "asserted": 0,
              "status": "complete"
            }
          }
        }
      ]
    }
  ],
  "items": [
    {
      "key": "error-route example.org/covtool/ok.Create -> example.org/covtool/ok.Save : Full",
      "kind": "error-route",
      "owner": {
        "package": "example.org/covtool/ok",
        "name": "Create"
      },
      "tag": "Full",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "name": "Create"
        },
        {
          "package": "example.org/covtool/ok",
          "name": "Save"
        }
      ],
      "display": "Create->Save.Full",
      "sites": [
        {
          "kind": "call",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 12,
          "column": 31,
          "observed": false
        },
        {
          "kind": "fail",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 7,
          "column": 3,
          "observed": false
        }
      ],
      "uncertain": [],
      "executed": true,
      "asserted": true,
      "executedBy": [
        "example.org/covtool/ok.TestCreate"
      ],
      "assertedBy": [
        {
          "test": "example.org/covtool/ok.TestCreate",
          "site": {
            "kind": "check",
            "package": "example.org/covtool/ok",
            "file": "ok_test.vare",
            "line": 33,
            "column": 6,
            "observed": true
          }
        }
      ]
    },
    {
      "key": "outcome-tag example.org/covtool/ok.Hit : Hit",
      "kind": "outcome-tag",
      "owner": {
        "package": "example.org/covtool/ok",
        "name": "Hit"
      },
      "tag": "Hit",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "name": "Hit"
        }
      ],
      "display": "Hit.Hit",
      "sites": [
        {
          "kind": "grow",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 16,
          "column": 2,
          "observed": false
        }
      ],
      "uncertain": [],
      "executed": true,
      "asserted": true,
      "executedBy": [
        "example.org/covtool/ok.TestHit"
      ],
      "assertedBy": [
        {
          "test": "example.org/covtool/ok.TestHit",
          "site": {
            "kind": "check",
            "package": "example.org/covtool/ok",
            "file": "ok_test.vare",
            "line": 43,
            "column": 6,
            "observed": true
          }
        }
      ]
    },
    {
      "key": "outcome-route example.org/covtool/ok.Hit : Hit",
      "kind": "outcome-route",
      "owner": {
        "package": "example.org/covtool/ok",
        "name": "Hit"
      },
      "tag": "Hit",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "name": "Hit"
        }
      ],
      "display": "Hit.Hit",
      "sites": [
        {
          "kind": "grow",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 16,
          "column": 2,
          "observed": false
        }
      ],
      "uncertain": [],
      "executed": true,
      "asserted": true,
      "executedBy": [
        "example.org/covtool/ok.TestHit"
      ],
      "assertedBy": [
        {
          "test": "example.org/covtool/ok.TestHit",
          "site": {
            "kind": "check",
            "package": "example.org/covtool/ok",
            "file": "ok_test.vare",
            "line": 43,
            "column": 6,
            "observed": true
          }
        }
      ]
    },
    {
      "key": "error-tag example.org/covtool/ok.Save : Full",
      "kind": "error-tag",
      "owner": {
        "package": "example.org/covtool/ok",
        "name": "Save"
      },
      "tag": "Full",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "name": "Save"
        }
      ],
      "display": "Save.Full",
      "sites": [
        {
          "kind": "fail",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 7,
          "column": 3,
          "observed": false
        }
      ],
      "uncertain": [],
      "executed": true,
      "asserted": true,
      "executedBy": [
        "example.org/covtool/ok.TestCreate"
      ],
      "assertedBy": [
        {
          "test": "example.org/covtool/ok.TestCreate",
          "site": {
            "kind": "check",
            "package": "example.org/covtool/ok",
            "file": "ok_test.vare",
            "line": 33,
            "column": 6,
            "observed": true
          }
        }
      ]
    },
    {
      "key": "error-route example.org/covtool/ok.Save : Full",
      "kind": "error-route",
      "owner": {
        "package": "example.org/covtool/ok",
        "name": "Save"
      },
      "tag": "Full",
      "declaredIn": null,
      "steps": [
        {
          "package": "example.org/covtool/ok",
          "name": "Save"
        }
      ],
      "display": "Save.Full",
      "sites": [
        {
          "kind": "fail",
          "package": "example.org/covtool/ok",
          "file": "ok.vare",
          "line": 7,
          "column": 3,
          "observed": false
        }
      ],
      "uncertain": [],
      "executed": true,
      "asserted": true,
      "executedBy": [
        "example.org/covtool/ok.TestCreate"
      ],
      "assertedBy": [
        {
          "test": "example.org/covtool/ok.TestCreate",
          "site": {
            "kind": "check",
            "package": "example.org/covtool/ok",
            "file": "ok_test.vare",
            "line": 33,
            "column": 6,
            "observed": true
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
