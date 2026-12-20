# The checked routes of errors

Settings of the form `key = value`, one on a line. `Parse` fails in three ways, each a route of the tree of its failures: a line without `=`, a line without a name, and a value that is not a number:

```
Parse->parseLine.NoEquals
Parse->parseLine.EmptyKey
Parse->parseLine->parseValue.BadNumber
```

`varemara routes` (SPEC §28) runs the tests once and says, for each of those routes, whether a test made it happen and asked for it, by `HasRoute` or a case of a switch with the route (`checked`), made it happen without asking (`ran`), or never did (`not run`). The tests of `main_test.vare` check two of the three. `TestBadNumberInALine` makes the third happen and asks only whether an error came, which any of the three would pass:

```
$ varemara routes examples/routes-errors
...
TestBadNumberInALine (examples/routes-errors/main_test.vare:43:6)
  ran       Parse->parseLine->parseValue.BadNumber  examples/routes-errors/main.vare:65:3  not checked
...
4 routes: 3 checked, 1 ran but not checked, 0 not run.
  from main, counted apart: 5 routes: 0 checked, 0 ran but not checked, 5 not run
```

`varemara test` passes all the same: the tag `BadNumber` has a test that asks for it (`TestBadValue` calls `parseValue` itself), which is what the ledger asks (SPEC §15). `varemara routes` asks more: that each way to the tag is checked, here the way through a line, which a change of `parseLine` could break without a test noticing.

## From ran to checked

The test already makes the route happen; it asks for the route in place of `err == nil`. `main_test.vare.after` is the file with that change:

```diff
-// The test makes the number of a line fail, and only asks whether an error came.
+// The test makes the number of a line fail, and says the way of its error.
 func TestBadNumberInALine(t *testing.T) {
 	_, err := Parse("width = eighty\n", context.temp)
-	if err == nil {
-		t.Fatal("no error")
+	if !err.HasRoute(Parse->parseLine->parseValue.BadNumber) {
+		t.Errorf("unexpected path: %s", err.Route())
 	}
 }
```

and the counts are then `4 routes: 4 checked, 0 ran but not checked, 0 not run.` A check is of the route whose every step it names: `parseValue.BadNumber` alone would say how the line fails in `parseValue`, and not that `Parse` passes it on.

```
varemara run examples/routes-errors
varemara test examples/routes-errors
varemara routes -func Parse -missing examples/routes-errors   # what is not checked
varemara routes -html routes.html examples/routes-errors    # the same as a page
```

The fourth route is that of `parseValue`, which a test calls itself. The routes from `main` are counted apart: no test runs `main`, and each of its routes says what a test ran of it. The test of the compiler `internal/e2e.TestRoutesExamples` measures this example before and after the change, with both backends.
