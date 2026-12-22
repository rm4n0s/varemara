# Mutants of the backends

What the tests notice of the changes that `cmd/mutants` makes in the Go code of a backend, one at a time (SPEC §22.7): a comparison by its opposite and by its neighbour, an operator by another one, a number by the one above and below it, a condition by `true` and `false`, a `return` by one of zero values, a statement taken out. A change that does not build is not counted. `scripts/mutants.sh <package>` runs them; the tests of a change are those of the package, and then the thirty test programs of `cmd/mutants/programs.txt`, natively, or for the C backend through gcc, also as strict C and in the checked mode.

A mutant that is alive says that no test looks at that place. It does not say that the place is wrong, and a share of killed ones says nothing about mistakes that are of another kind than these changes.

## Results

`scripts/mutants.sh <package> -record` writes a row. The share is the killed ones of those that are not taken out of the count, and the script ends with 1 below the floor.

| Package | Floor | Commit | Date | Mutants | Killed | Alive | The same program |
|---|---|---|---|---|---|---|---|

## Taken out of the count

A change that nothing a program does can show, with the reason, as a person has found it. The number is the place of the change among those of its file (`go run ./cmd/mutants -list <package>`), so it holds for the file as it is: the tool fails when the number names another change.

| Mutant | Change | Reason |
|---|---|---|
