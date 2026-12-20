# The checked routes of errors

Settings of the form `key = value`, one on a line. `Parse` fails in three ways, each a route of the tree of its failures: a line without `=`, a line without a name, and a value that is not a number:

```
Parse->parseLine.NoEquals
Parse->parseLine.EmptyKey
Parse->parseLine->parseValue.BadNumber
```

`varemara routes` (SPEC §28) runs the tests once and says, for each of those routes, whether a test made it happen (executed) and whether a test then asked for it, by `HasRoute` or a case of a switch with the route (asserted). The tests of `main_test.vare` assert two of the three. `TestBadNumberInALine` makes the third happen and asks only whether an error came, which any of the three would pass:

```
$ varemara routes -func Parse examples/routes-errors
...
function routes-errors.Parse
                  Possible   Executed            Asserted
Error tags               0     0     n/a           0     n/a
Error routes             3     3 100.00%           2  66.67%
Outcome tags             0     0     n/a           0     n/a
Outcome routes           0     0     n/a           0     n/a

executed, unasserted   route Parse->parseLine->parseValue.BadNumber  main.vare:65:3  main.vare:71:4
    calls at main.vare:38:13, main.vare:58:15
    executed by TestBadNumberInALine
asserted               route Parse->parseLine.EmptyKey  main.vare:56:3
...
```

`varemara test` passes all the same: the tag `BadNumber` has a test that asks for it (`TestBadValue` calls `parseValue` itself), which is what the ledger asks (SPEC §15). The coverage of routes asks more: that each way to the tag is checked, here the way through a line, which a change of `parseLine` could break without a test noticing.

## From executed to asserted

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

and the row of `Parse` is then `3 3 100.00% 3 100.00%`. A check asserts the route whose every step it names: `parseValue.BadNumber` alone would say how the line fails in `parseValue`, and not that `Parse` passes it on.

```
varemara run examples/routes-errors
varemara test examples/routes-errors
varemara routes -func Parse -missing examples/routes-errors   # what is not asserted
varemara routes -html routes.html examples/routes-errors    # the same as a page
```

The whole report also has `parseValue`, which a test calls itself, and the routes from `main`, which are counted apart: no test runs `main`, and each of its routes says what a test ran of it. The test of the compiler `internal/e2e.TestRoutesExamples` runs the coverage of this example before and after the change, with both backends.
