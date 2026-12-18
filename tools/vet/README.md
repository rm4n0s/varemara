# `tools/vet`

`varemara vet [-checks a,b] [pattern ...]`, SPEC §25.2 (step 42.9): finds what compiles and is probably wrong.

| File | What it is |
|---|---|
| `main.vare` | the command: the flags, the patterns (`vare/load`: `LoadPatterns`), the checking of each package one at a time, the lines `file:line:col: vet(check): message`, the exit codes and the outcome `Found` |
| `checks/checks.vare` | `Run(program, names)`, `Finding`, `Program`, `Names`, `Known`: what `lsp` and `play` (M45) import |
| `checks/<check>.vare` | one file for each check of SPEC §25.2: `printf`, `lostmemory`, `deferblock`, `copylock`, `unreachable`, `selfassign`, `structtag`, `shadow`, `bymessage`, `viewfree`, `stdmethods`; the first lines of each say what it finds and what it does not |
| `checks/ignore.vare` | the comment `//vare:vet-ignore <check> <reason>` at the end of a line, and the findings of a comment that is wrong |
| `checks/*_test.vare`, `checks/testdata/<check>/` | the tests: a line that must be found ends with `// VET "part of the message"`, and no other line may be found |
| `main_test.vare`, `testdata/library`, `testdata/sweep` | the flags, the patterns, the exit codes, the recording and the failing allocator (a small library of four packages, so that the sweep has a few thousand requests) |

A pattern is a directory, which names the package in it, or `dir/...` (or `...`), which names every package below it but those under a directory `testdata`, one that starts with a dot or an underscore, and one that is a module of its own. The packages of each module are loaded as one program and checked; a mistake of the program is printed and nothing is vetted (exit code 2). A finding is a line of the standard output and the exit code is 1; with none the exit code is 0. The files `_test.vare` are not loaded, so they are not vetted.

The `main` has the lines of every tool (`tools/internal/record`): with `VAREMARA_RECORD=<file>` each finding is a `Found` with the name of its check and its line, and no file name and no text.

## Mutation runs

Each run changes one line of a file of `tools/vet/checks` (an operator, a condition, the deletion of a statement), tests the packages `tools/vet/checks` and then `tools/vet` (the second only for a mutant that the first does not kill), and says whether a test failed. Every mutant runs in a process group of its own under `timeout -k 10`. A mutant that does not compile or that stops the tests with a crash counts as killed.

- First run: 220 sampled mutants of the first tests (a test for each check, and the tool): **63 survived**.
- The survivors asked for more: the unit tests of `validTag`, `lookupTag`, `directiveOf` and `parseFormat` (`helpers_test.vare`), the order of the findings and the allocator of `Run`, a package that was not checked, cases of the checks (nested loops, a labeled loop, an interface with `Error`, a type with `Lock` of a value receiver, an inner variable of another type, a global array, ...), and the comment `//vare:vet-ignore` (`ignore_test.vare`).
- Second run, on the code as it is now: 230 sampled mutants (the seed 11 of the harness): 145 stopped by a test, 43 that do not compile or crash, **42 survive** (18%).

The 42 are listed by what the code says, with their lines as they were in that run; **none was shown equivalent by a program**, so they are not called proven (`printf.vare:320` was a case that no test had and was added after the run: `%d` of an `error`):

- The order of the findings of one line (`checks.vare:178` twice and `:180`): no test has two findings on one line, so the comparison of the columns and of the names is not tested.
- A `return` or a `continue` whose removal lets the code run on to a later guard that gives the same answer (`bymessage.vare:47`, `:76`, `:87`, `copylock.vare:81`, `:84`, `:101`, `:133`, `lostmemory.vare:31`, `:83`, `printf.vare:28`, `:33`, `selfassign.vare:27`, `unreachable.vare:126`, `util.vare:64`, `viewfree.vare:23`, `:48`, `:98`, `:140`, `shadow.vare:58`, `structtag.vare:67`).
- A bound of a loop over the text of a format or of a tag that the lines before it already stop at (`printf.vare:92`, `:111`, `:116`, `:193`, `:200`, `structtag.vare:140`, `:146`), and the depth after which `kinds` gives up (`printf.vare:312`: a type nested seven times).
- Conditions that no case of the tests tells from the mutant (`bymessage.vare:65`, `printf.vare:58` (a `format` parameter of a type that is not a string), `:75` (an argument that is a constant and not a string), `selfassign.vare:20`, `shadow.vare:74`, `stdmethods.vare:54` twice (a method with no results), `viewfree.vare:26`, `:50`, `:62`).
