# Evidence for the qualification of the compiler

The documents of SPEC §22. Nothing here makes the compiler qualified or certified (SPEC §22.1): each document says what was checked, by which test or tool, and what was not. Every number and every list in this directory is written by a command; what is typed by hand is a reason.

| Document | What it is | The command that writes it again | Step |
|---|---|---|---|
| `requirements.tsv` | the rules of `docs/SPEC.md` and the packages of the library with their identifiers (SPEC §22.2) | `go run ./cmd/reqtrace list` | 27.1 |
| `variants.tsv` | the ways in which the tests build a program or a package in Varemara, with the backend and the target of each (SPEC §22.2) | by hand; the tests refuse a variant that is not in it | 35.6 |
| `open.tsv` | the rules in force that have no test yet for a backend that they need, each with the reason (SPEC §22.2) | by hand; `scripts/trace.sh` fails for a line whose rule has a test | 27.4 |
| `TRACE.md` | each rule with the tests that cover it with the front end, the native backend, for each of its processors, and the C backend | `scripts/trace.sh` | 27.4 |
| `coverage-floor.tsv` | the least share of the statements of each package of the compiler that the tests run, and of the statements, decisions and conditions of each package of the library that its tests reach (SPEC §22.3) | `scripts/coverage.sh -write-floors`, `scripts/coverage-std.sh -write-floors` | 27.7, 27.11 |
| `uncovered.tsv` | every statement, decision, case and condition of the package `runtime` that no test covers, each with the reason (SPEC §22.8) | `scripts/coverage-runtime.sh -write`; the reasons by hand | 31.9 |
| `strict-c/RULES.tsv`, `strict-c/EXCEPTIONS.md` | the rules SC-1 to SC-12 of strict C with the test or the flag that checks each, and the places where the C does not keep one, with the reasons (SPEC §22.11) | by hand; `TestStrictC` of `internal/e2e` and `scripts/strict-c.sh` compare them with the C | 28.1 |
| `LOWERED.md` | the file format of the lowered form, which `-checked` leaves beside the program (SPEC §22.4) | by hand; `TestLoweredDocument` of `internal/lower` compares it with the writer | 29.1 |
| `SHAPES-native.md`, `SHAPES-c.md` | every shape of code that the two backends write in the checked mode (SPEC §22.4) | by hand; `TestShapes` of `internal/native/amd64` and of `internal/cgen` compile each block of them | 29.2, 29.3 |
| `FLOW.md` | the format of the file of `-flow`, for a tool that works out times (SPEC §22.9) | by hand; `TestFlowDocument` of `internal/build` compares its fields with the writer | 31.7 |
| `REWRITES.md` | every rule that replaces one operation by another, its proof and the places that use it (SPEC §22.6) | by hand; `TestEveryRuleHasItsProof` of `internal/rewrite` compares it with the table | 29.5 |
| `VALIDATION.md` | what the validator shows of a build with `-checked`, what it does not, and the numbers for the programs of this repository (SPEC §22.5) | the numbers from `scripts/validation.sh`; the rest by hand | 30.3, 30.9 |
| `MUTATION.md` | how many changes of the code of each backend package the tests notice, the floors, and the changes that no program can show, with the reasons (SPEC §22.7) | `scripts/mutants.sh <package> -record`; the reasons by hand | 29.10 |
| `VALIDATION.md` | what `varecheck` shows of a build, what it does not, what it takes for granted, and how much wrong code it reports (SPEC §22.5) | by hand; the numbers are from `scripts/validation.sh`, `scripts/check-faults.sh` and `scripts/mutants.sh -test`, and `TestNumbers` of `check` adds them up |
| `KNOWN-ISSUES.md` | every known mistake that made a program do something else than the specification says, open or fixed, with the versions that had it (SPEC §22.14) | by hand; `TestKnownIssues` of `docs` reads the entries | 33.2 |
| `SAFETY-MANUAL.md` | what somebody who builds software for a product has to know of the compiler and to do (SPEC §22.14) | by hand; `TestSafetyManual` of `docs` looks at what it names | 33.2 |
| `claims-allowed.tsv` | the sentences that have one of the words of SPEC §22.1 and claim nothing, each with its reason | by hand: `go test ./docs -run TestClaims` lists the sentences that it lacks | 27.1 |

`scripts/evidence.sh` runs the commands of the column, and every other check of SPEC §22, and writes none of these files.

## The whole evidence: `scripts/evidence.sh`

```
scripts/evidence.sh            # hours
scripts/evidence.sh -full      # days: every random program and every change of the backends that the plan asks for
scripts/evidence.sh -quick     # whether everything runs; no evidence
```

The script runs the checks of the table at its head, one after the other, each with a limit of time, and writes `evidence/<version>-<commit>/` (SPEC §22.14), which git does not keep:

- `SUMMARY.md`: first what was **not done**, with the reason, then a row for each check: **passed**, **failed** or **not done**. Read the first part as a list of what this run says nothing about.
- `TOOLS.txt`: the system, `varemara version -v`, the hash of the validator, and the version of each tool, or that it is not installed.
- `<check>.txt`: the command, what it printed, its exit code and its time; `TRACE.md` as the run made it.

On Apple silicon, run `scripts/evidence.sh -quick -only "macos-native macos-c macos-intel encodings smith mutants-obj"` for a sample. The full Mac rows run the standard library through both backends and check Intel builds. The encodings check asks Xcode's assembler for ELF output so that GNU as, llvm-mc and Apple as all read the same relocation syntax. Separate object and execution tests exercise Mach-O on macOS. The random comparisons use the native backend and Apple clang, including checked C. Native validation requires Linux x86-64.

Each `target-*` row records one target from [SPEC §23.1](../SPEC.md#231-targets). For example, `scripts/evidence.sh -quick -only "target-ios-arm64 target-ios-simulator-arm64"` inspects the Mach-O platform and minimum OS for the device and runs the simulator program when available. A device build alone leaves its row “not done”. The [target table](../GUIDE.md#other-systems) names the tests and tools. **Not shown** by these focused checks are a signed build running on a phone and the full test suite.

The names of the user's directories are taken out of all of them (`~`, `.`, `<work>`).

**What "not done" is.** The command ended with the exit code 77, which a script of this repository has when a tool that it needs is not installed; or a tool, a script or a test of the row is not there; or a Go test skipped all of its cases. When it skipped some, the check passes with the others, and the ones that it skipped stand in the first part. "Not done" does not make the script fail. **`trace` is the exception that follows from its rules:** a test that is skipped covers nothing, so a rule whose only test needs a missing tool is a rule without a test, and `trace` fails and names it.

**What runs where.** The compiler that the evidence is about is built with `scripts/build.sh`; `smith.sh` and `coverage-std.sh` take it from `$VAREMARA`, and the tests in Go build theirs from the same source. `coverage` keeps the output of its tests, and `trace` reads it, so that every test runs once for both and once more under the race detector (`tests`). `-list` prints the table with what is missing on this machine.

## `requirements.tsv`

A line for each rule, after a line with the names of the columns, sorted by identifier, the columns separated by a tab:

1. **identifier**: `VR-` and four digits for a rule of the specification, `VL-` and four digits for a package of the library. It means nothing and is never used again.
2. **section**: the number of the heading above the mark, `11.5`.
3. **need**: which backends the rule needs a test with: `front` for a rule about a diagnostic or a tool, `native` or `c` for a rule of one backend, `native-arm64` or `native-riscv64` for one about that processor, `native-windows` for a rule specific to the native Windows target, `both` for a rule about what a program does.
4. **state**: `in force`, or `withdrawn` and the version that took the rule away (`withdrawn 0.13.0`).
5. **text**: the text that the mark ends, with the marks taken out and the spaces made one.

`go run ./cmd/reqtrace mark -next` prints the next free identifier. `go test ./cmd/reqtrace` fails when the file is not what the command writes, when an identifier stands twice, and when a rule of the file is gone from the specification without being withdrawn.

The rules `VL-` stand in the last column of the table of the packages of `std/README.md`, `` `VL-0042`: does what Go's package does, but for what its `PORT.md` lists `` or `` `VL-0001`: does what SPEC §16.6 says ``, numbered in the order of the table. Their section is the one that the text names, and 17.1 for a port of Go's; their need is `both`; their text is the package and what the column says. A row of that table without a rule is an error (`LibraryRowWithoutRule`), and `go test ./cmd/reqtrace` fails when a package of `std` that a program can import has no rule or a rule names no package (`TestLibraryRules`).

### How a mark is read

- A mark is an HTML comment at the end of the text that it names: `<!--VR-0412-->`, or `<!--VR-0412 front-->` with the need (`front`, `native`, `c`, or `native-arm64` and `native-riscv64` for a rule about their processors, or `native-windows` for a rule about the native Windows target; `both` without a word). It is written behind the full stop of a sentence, and in a table row inside the last cell.
- A mark between backquotes or in a block of code is text, and no mark.
- Each paragraph, list item and table row of the specification is one line. A line that goes on below one, without a blank line between, is part of it.
- A mark in a table row takes the whole row, without its outer bars. A row has one mark at most.
- The one mark of a list item, at its end, takes the whole item, without the items below it.
- Any other mark takes the sentence that it ends: the text starts behind the last full stop, question mark or colon before the mark that a space follows and that is not between backquotes, or behind the mark before it in the same block, or at the start of the block. So a mark behind a semicolon splits a sentence that says two things into two rules without changing a word of it: `it is a panic;<!--VR-0001--> the message is ...<!--VR-0002-->`.
- `<!--no rule-->` at the end of an item or a row says that it is a reason or an example and has no rule. In a chapter whose rules are marked every list item and every table row but the first of a table, which names the columns, has a mark or `<!--no rule-->` (`TestEveryItemHasAMark` of `cmd/reqtrace`), so that no rule is forgotten; the chapters are listed in that test. A paragraph needs neither: a sentence without a mark is a reason, an example or an introduction.
- A rule is withdrawn by hand: its mark is taken out of the specification and the state of its line becomes `withdrawn <version>`. `list` keeps that line as it is and writes every other one anew.

Errors of the command, each with its tag: a mark that stands twice (`MarkTwice`), a mark without text before it (`MarkWithoutText`), a comment that starts like a mark and is none (`BadMark`), two marks in a row (`TwoMarksInRow`), a mark in the first row of a table (`MarkInHeader`), a rule of the list that is gone from the specification without being withdrawn (`RuleGone`), a withdrawn rule whose mark stands again (`WithdrawnMarkBack`), and a line of the list that is not five columns (`BadListLine`).

## Tests that name their rules: `scripts/trace.sh`

A test names the rules that it covers in a line `// covers: VR-0733 VR-0734` (one or more such lines): in the first comment of `main.vare` of a program of `testdata/run`; in the first comment of a file of `testdata/errors`, or of the first `.vare` file by name of a directory there (when the directory has none, of the first one below it in the order of a walk); the first comment is the lines of `//` at the head of the file, above its package clause, under it or both, up to the first line that is neither a comment, nor empty, nor the package clause; and in the comment above a function `Test...` of a `_test.vare` file of a package of `testdata/vtest`, of `std` and of `tools`, and of a Go test file. A test covers a rule when it would fail if the compiler broke that rule; a rule that it merely uses is not covered by it. A Go test of a package that belongs to no backend can say which one it tests: `// covers c: VR-2076`; a test in Varemara runs with every backend and cannot (`BackendOfVare`). A rule that is not in the list, or is withdrawn, is an error of the command (`UnknownRule`), and so is a word that is no identifier (`BadCovers`).

`scripts/trace.sh [-from FILE] [go test flags and packages...]` runs `go test -json` (`./...` by default) and gives its output to `go run ./cmd/reqtrace report`, which reads the list, `open.tsv` and the comments, prints the report of SPEC §22.2 and writes `TRACE.md`. What a test counts for, and how its result is found in the output of `go test -json`:

| Test | Its result | Counts for |
|---|---|---|
| a program of `testdata/run` | the subtests `TestRun/programs/<name>/<variant>` of `internal/e2e` | `native` (unless the directory has a file `skip-native`) and `c` |
| a function `Test...` of a package of `testdata/vtest` | the subtests `TestVaremaraTests/packages/<name>/<variant>` that ran its package | the same |
| a function `Test...` of a package of `std`, and the rule `VL-` of the package | the subtests `TestVaremaraTests/packages/std/<path>/<variant>` | the same |
| a function `Test...` of a package of `tools` | the subtests `TestVaremaraTests/packages/tools/<path>/<variant>` | `front` |
| a program of `testdata/errors` | `TestErrorFiles/errors/<name>` of `internal/types` | `front` |
| a function `Test...` of Go | the test of its package | `native` for `internal/native`, `internal/asm` and `internal/obj` and the packages below them, `c` for `internal/cgen`, `front` for any other; for the rules of a line `// covers c: VR-2076` (or `native`, `native-arm64`, `native-riscv64`, `native-windows`, `front`) the backend that the line names; `native-arm64` for `internal/native/arm64`, and `native-riscv64` for `internal/native/riscv64` |

The test harness and `cmd/reqtrace` share `variants.tsv`. Each row gives the variant name, backend (`native` or `c`) and target. The target `host` refers to the machine running the tests and report. Run the report on that host. Target counts include emulators. For example, `android-static` exercises the Android C library on QEMU and does not establish that the program ran on a phone. Add a row with each new variant. The harness rejects missing or mismatched rows. A test with variants covers its rules for a backend when at least one variant of that backend passed and none of them failed; a skipped variant is neither; for a test of `front` every variant counts. A test of a package of `testdata/vtest`, which tests the command `varemara test` (§15), and one of a package of `std/vare`, the front end that the tools are written over, count for the front end too when a variant passed and none failed. A Go test of `internal/asm`, the assembler that both backends use (SPEC §14.3), counts for the front end too when it passed. A test that failed, was skipped or did not run covers nothing. A rule `both` needs a test for `native` and one for `c`, a rule `front`, `native` or `c` one for that backend. What needs one for `native` needs one for each processor beside x86-64 too (`processors` in `cmd/reqtrace/spec.go`: `arm64` and `riscv64`; a variant for a processor that is not there counts for nothing), and a rule `native-arm64` or `native-riscv64` one for that alone. The `native-windows` and `native-mingw` variants count for the native Windows column. A rule marked `native-windows` needs a passing test in that column.

A run of every test has the tests of a part of the library alone natively for arm64 and for RISC-V. Without arguments the script therefore runs those of every package for each of them too, `go test -json ./internal/e2e -run '^TestVaremaraTests$' -arm64-only` and `-riscv64-only`, where its emulator is installed; `-from` can stand there several times, for the outputs of all of them.

`open.tsv`: `identifier`, `backend` (`front`, `native`, `native-arm64`, `native-riscv64`, `native-windows` or `c`; a rule open for two has two lines; one that is open for `native` is open for every processor), `reason`, after a line with these names. The report has the numbers of §22.2 and a line for each rule in force that lacks a test that passed for a backend that it needs and is not in `open.tsv`, and for each rule of `open.tsv` that has one, but for a line of a processor: whether a program that uses C runs for it depends on the compilers of the machine. Its exit code is then 1. `TRACE.md` has a row for each rule, the tests in a column for each backend and each processor.

## `claims-allowed.tsv`

`file`, `sentence`, `reason`, separated by a tab. `docs/claims_test.go` reads every Markdown file of the repository, every string of the Go files under `cmd/` and of the `.vare` files under `tools/`, and every file under `scripts/`, without `reference/`, `third_party/` and `testdata/`. A hit is a sentence (a string is one) that has one of the words of SPEC §22.1 or `compliance` or `conformant` as a whole word, in any case, together with `compiler`, `Varemara`, `build`, `program`, `executable` or `backend`. The test fails for a hit that the file does not list, and for a line of the file whose sentence is gone.

## `coverage-floor-darwin-arm64.tsv`

The standard library columns below measured on Apple silicon. Run
`scripts/coverage-std.sh -runs 3 -floor docs/qualification/coverage-floor-darwin-arm64.tsv -write-floors`
on darwin/arm64. Keep the existing file when updating so a floor can only go up.

## `coverage-floor.tsv`: `scripts/coverage.sh` and `scripts/coverage-std.sh`

`package`, `statements`, `decisions`, `conditions`, separated by tabs, after a line with these names, sorted by package: a line for each package of `internal/`, `cmd/` and `check/`, with the floor in whole percents of its statements and the two other columns empty (Go counts statements, and nothing finer), and a line for each package of the library that has tests, named `std/` and its import path, with the floors of its three shares. `scripts/coverage.sh` reads the first two columns and keeps the lines of the library; `scripts/coverage-std.sh` reads and writes the lines of the library and keeps the others.

`scripts/coverage.sh [-module DIR] [-floor FILE] [-write-floors] [-counters DIR | -from DIR] [-json FILE]` runs `go test -cover -covermode=set ./...` with `-test.gocoverdir`, so that each test program writes the counters of its package, and with `VAREMARA_TEST_COVER=1` and `VAREMARA_TEST_COVERDIR`, so that the compiler that `internal/testutil` builds for the tests that run it (`internal/e2e`, `internal/frontcompat`, `docs`) is built with `go build -cover` and writes the counters of every package of the compiler at each run into that directory: it is started by a script that sets `GOCOVERDIR` to it, since `go test -cover` gives each program of tests a `GOCOVERDIR` of its own, which every command that the test starts inherits and which is removed when the test ends. `go tool covdata textfmt` joins them into one profile, the script adds up the statements of the blocks that ran, and prints a line for each package: the share of its statements that ran, by any test, and its floor. A package that nothing counted has a share of 0. Go counts statements, and nothing finer.

The exit code is 1 when a package is below its floor or has none, and 2 when a test failed, since what the tests ran is then not what they run. A package two points or more above its floor is named, so that its floor can be raised; one of SPEC P47 (`lexer`, `parser`, `types`, `routes`, `lower`, `cgen`, `native` and the packages below it, `asm`, `obj`) under 90% is named too. `-write-floors` writes the file from what was measured: 90 for a package of P47 that reaches it, and the share rounded down for the others and for a package of P47 under 90 (rule 7 of the steps of M27 to M33: the step that measured it says so, and `docs/QUESTIONS.md` has the question). A floor only goes up: `-write-floors` keeps a floor of the file that is above what was measured. `-counters DIR` keeps the counters and the output of `go test` in `DIR`, and `-from DIR` adds up such counters again without running a test, to write the floors from a run that was already made. `-json FILE` runs `go test` with `-json` and keeps its output in `FILE`, which `scripts/trace.sh -from FILE` reads: one run of every test gives the coverage of the compiler and the trace of the rules.

`scripts/coverage-std.sh [-root DIR] [-floor FILE] [-write-floors] [-runs N] [-keep DIR | -from DIR]` runs `varemara test -covermode mcdc ./...` in `std` (or `DIR`), with the compiler in `$VAREMARA` or one built from the repository and the flags of `$VAREMARA_TEST_FLAGS`, and prints for each package with tests its three shares and its floors. The exit codes are those of `scripts/coverage.sh`: 1 for a package below one of its floors or without them, 2 when a test failed; a package two points above a floor is named. The tests of some packages reach more or less from one run to the next (threads, time: ten packages did in the runs of step 27.11, among them `std/cancel` by four points and `std/internal/netfd` by two; QUESTIONS 1008), so `-runs N` runs them N times and takes the lowest share of each; `-write-floors` writes the shares as the floors, rounded down, a point lower, and lower by as many whole points more as the runs lay apart (rounded up), and never lowers a floor of the file. `-keep DIR` keeps the output of each run, `DIR/test-<n>.txt`, and `-from DIR` reads them again without running a test. The floors of step 27.11 come from the outputs of `-runs 3`, read again with `-from`. The numbers are what the tests reach, most of them ported from Go: no package was brought to a number.

## `uncovered.tsv`: `scripts/coverage-runtime.sh`

`file`, `line`, `column`, `what`, `never` or `sometimes`, `reason`, separated by a tab, after a line with these names, sorted by file, line and column: a line for each thing of `std/runtime` that the tests do not cover, with what `varemara cover -uncovered` says of it. `never`: no test can reach it, for the reason. `sometimes`: whether a run reaches it is a matter of time (two threads that meet, a signal that comes between two instructions), so it may be covered or not. "Not reached yet" is no reason. `TestUncovered` of `std` compares the places with the sources, so that a file that changes takes its lines along.

`scripts/coverage-runtime.sh [-keep DIR] [-from DIR] [-jobs N] [-list FILE] [-write] [-only REGEXP] [WAY]...` builds every program of `testdata/run`, every package of tests of `std`, `testdata/vtest` and `testdata/coverage`, and the programs of `testdata/deny` with `-covermode mcdc -coverpkg runtime`, runs them, adds the profiles up and compares what is left with the list. The ways, all of them without an argument:

| Way | What is built |
|---|---|
| `native` | the native backend, over the calls of Linux |
| `libc` | the native backend, over the C library |
| `gcc` | the C backend, with gcc |
| `sanitize` | the C backend with the address sanitizer, for the code that is there for it alone |
| `kernel` | a program without an operating system, with both backends, in the emulator |

The programs of `testdata/deny` run under `testdata/deny/tool/deny.c`, which stops the program at chosen system calls and answers them with an error: so the ways on which the system has no memory, no descriptor or no thread are run. `testdata/coverage` has what only the runtime itself is tested with.

The exit code is 1 when something is not covered and not listed, is listed as `never` and covered, has no reason (`?`), or is covered by one of `libc` and `gcc` alone and not listed as `sometimes`; 2 when a program did not build or a test failed, since the measure is then not whole. `-keep DIR` keeps the profiles, and a program whose profiles are there is not run again; `-from DIR` compares them and runs nothing; `-write` writes the list anew with the reasons that it has.

## The profile of a Varemara program: `-cover`

A program built with `-cover` (`build`, `run`, `test`; SPEC §22.3) has a counter in front of every run of statements that are always executed together: in the packages of its own module, in the package under test with `test` (its `_test.vare` files not counted), and in the packages that `-coverpkg` names, separated by commas, those of the library too. The counters are added in the lowered form, so both backends count the same; a counter is added to by an atomic operation. When the program ends (its `main` returns, `os.Exit`, a panic), it writes the profile to the file that the variable `VAREMARA_COVER_FILE` of its environment names, and nowhere without it (`%p` in the name stands for the number of the process); `-coverprofile <file>` of `run` and `test` starts the program with that variable. A freestanding program writes nothing: see below.

The profile is text. Its first line is `mode: statement`; then comes a line for each counter, sorted by file, line and column, with no time and nothing else:

```
mode: statement
example.org/app/main.vare:11.2,13.3 1 3
example.org/app/main.vare:12.3,12.20 1 0
```

`<file>:<line>.<column>,<end line>.<end column> <statements> <count>`: the file as a trace names it (its module's import path and its name, `std/` and the path for a file of the library), the place of the first statement of the run and the place behind its last, the number of statements of the run (a statement inside them, such as the body of an `if`, is in a run of its own), and how often the run ran.

With `-covermode decision` the first line is `mode: decision`, and the decisions of SPEC §22.3 have lines of their own among the runs, in the same order (a line of the same place as another comes after it when its word sorts after):

```
example.org/app/main.vare:11.5,11.21 decision 3 0
example.org/app/main.vare:20.2,20.10 case 19.2 1
example.org/app/main.vare:19.2,19.10 nocase 19.2 0
```

- `decision <true> <false>`: the condition of an `if` or a `for`, from its first character to the one behind its last; the outermost expression with `&&` or `||` that is no such condition, wherever it stands; a `range` loop, from `for` to the end of what it ranges over, true each time it runs its body and false each time it ran over nothing. A `for` without a condition and a condition that is a constant of the program have none.
- `case <line>.<column> <count>`: a case of a `switch` or of a type switch, from `case` (or `default`) to its colon, with the place of its `switch`, and how often it was taken.
- `nocase <line>.<column> <count>`: the way past all cases of a `switch` without `default`, with the place of the `switch` from `switch` to the end of its tag, both times.

With `-covermode mcdc` the first line is `mode: mcdc`, and a decision of two to six conditions (the operands of `&&` and `||` that have none of the two in them) has one line more, after its line `decision`:

```
example.org/app/main.vare:12.9,12.15 mcdc 5 12.9,12.10;12.14,12.15 F-:F;TF:F;TT:T
```

`mcdc <word> <conditions> <ways>`: the places of the conditions, separated by `;`, and the ways through the decision, separated by `;`: each the value of every condition (`T`, `F`, or `-` when it was not evaluated), `:`, and the result. The ways are listed in the order in which the conditions are evaluated from left to right, at every condition the way with false before the way with true; the program keeps a word of 64 bits for the decision, and evaluating it sets the bit of the way taken (the way at place i has the bit i), so the word, in decimal, says which ways were taken. Profiles are added up by joining their words. A decision of more than six conditions has the line with the word 0 and `-` for its ways: it is not measured, and each of its conditions counts as not covered. A decision of one condition has no such line: its condition is covered when the decision is.

A condition is covered when two ways that were taken show it to decide alone: it was evaluated in both with two values, the result has two values, and every other condition is the same or was not evaluated in one of the two (SPEC §22.3). The line of `varemara test` is `coverage: 100.0% of statements, 98.6% of decisions, 97.1% of conditions (MC/DC)`, and `varemara cover -uncovered` adds `condition 2 of 3 was not shown to decide alone: <its text>` and `not measured: 9 conditions`.

A decision is covered when it was true and false; a switch when each of its cases and its way past them was taken. The line of `varemara test` is then `coverage: 87.5% of statements, 66.7% of decisions`, where each decision and each switch count once, and `varemara cover -uncovered` says `decision was never true: <its text>`, `decision was never false: ...` and `case was never taken: case 2, 3` (`no case of switch n` for the way past all cases), with the text read from the source.

`varemara test -cover` prints `coverage: 87.5% of statements` before the last line of the report of a package: the statements of the runs that ran, of all. `varemara cover <profile>...` adds profiles up (of the same mode; a run with another number of statements in two profiles is an error) and prints the share of each file and of all; `-func` the share of each function, which it reads from the sources of the library and of the module of the current directory; `-uncovered` each run that never ran, as `<file>:<line>:<column>: 2 statements never ran`.

### A freestanding program: `varemara cover -raw`

A freestanding program (`-target freestanding`) has no file to write to. Its counters lie between the symbols `vr_cover_start` and `vr_cover_end`, each a word of 64 bits with its lowest byte first, in the order of the table; `runtime.CoverBytes()` gives the program that memory (nil in a build without `-cover`), and the program sends it out by its own means, after everything else that it sends. `varemara cover -raw <bytes> <executable>` makes the profile of the bytes in the file `<bytes>`: it reads the table of the counters from the executable, at the symbol `vr_cover_table` (an entry of 96 bytes for each counter: the file as a string, eight numbers, and the text of a line `mcdc` as a string), and the mode at `vr_cover_mode`, and writes the profile that a program on a system would have written. `examples/kernel` built with `-cover` sends a line `--- cover <n> bytes ---` and the bytes over its serial line; its output without `-cover` is what it was. `go test ./internal/e2e -run TestKernelCover` reads the profile back from the kernel built with the native backend, gcc and clang, and finds the three the same.

## The same bytes, and what built what

The commands of SPEC §22.12 and §22.13 (milestone M32), and the tests that run them:

| Command | What it shows | The tests of `internal/e2e` |
|---|---|---|
| `scripts/build.sh [-o file] [package]` | the compiler and `varecheck` are the same bytes from the same commit and the same Go toolchain | `TestBuildScript` |
| `varemara version -v` | the commit, the Go toolchain with its settings, and the hashes of the file that runs and of the library in it | `TestBuildScript` |
| `varemara build -manifest <file>`, `varemara manifest check <file>` | what a program was made of, and what is another file now ([the format](#the-manifest-of-a-build)) | the tests `TestManifest...` of `cmd/varemara` |
| `go test ./internal/e2e -run TestRepro` | the thirty programs of `cmd/mutants/programs.txt`, every example and a program of three modules are the same bytes when everything but the inputs is changed | `TestReproNative`, `TestReproC` |
| `scripts/ddc.sh <go A> [<go B>]` | the compilers that two Go toolchains built write the same executables and the same C, for every program of `testdata/run` and of `examples` | `TestTwoToolchains` (thirty programs), `TestTwoToolchainsDiffer` |
| `scripts/release.sh <version>` | the files of a release with their checksums, each built twice from the tag | `TestRelease`, `TestReleaseRefused` |
| `scripts/release-verify.sh <directory>` | the files are those of `SHA256SUMS`, and whether that has a good signature | `TestRelease` |

`scripts/release-sign.sh` is for the owner alone; no test and no script runs it with a key. [RELEASING.md](../RELEASING.md) has the steps of a release.

## The manifest of a build

`varemara build -manifest <file>` writes what the program was made of (SPEC §22.12): JSON with the keys sorted in every object, two blanks for each level and a line feed at the end. There is no time in it, no name of a user or of a machine, and not the place where the module lies, so two builds of the same inputs write the same file. `varemara manifest check <file>`, run in any directory of the module, builds again and writes a line for every hash that is another one.

| Key | What it is |
|---|---|
| `checked` | what the validator showed of a build with `-checked` (SPEC §22.5): `by` (its name and version), `functions` and `tables` (how many it showed equal to the lowered form), `not_shown` (0, since a program that is not shown is not written), `entries`, and `taken`, the files that are a part of the program as they were written and that it did not look at: an assembly file or a file of C by its place in the module, `std/` for the library, and `compiler:` for one that the compiler wrote itself. For checked C, `project` identifies the inventory accepted by the validator. A build without `-checked` does not have the key |
| `command` | the command that makes the build again from the directory of the module: `build`, the flags in the order of their names, and the package. `-backend`, `-o` and, when a C compiler ran, `-cc` are always there, also when the call left them open; `-cpu native` is written as the list of the features; and `-manifest`, `-j`, `-v`, `-timings`, `-no-cache` and `-cache`, which change nothing of the program, are left out, and so is a `-validator` that does not lie in the module: the hash of the one that ran stands in `tools` |
| `generated` | For C builds, the staged inputs sorted by project-relative `path` with `sha256` and ordered `flags` for compiled files. Prefix maps use `<work>` and `<package>` for machine-specific roots. This includes files even without `-keep`. |
| `inputs` | every file that the compiler read, sorted by `path`, with its `sha256`: the source files, `vare.mod`, `vare.sum`, the assembly files, and the files of C with the headers that they include |
| `modules` | every module that the program needs besides its own, sorted by `path`: its `version` and its `sha256` from `vare.sum` (SPEC §25.7). A module that lies in `vendor/`, or that a line `replace` takes from a directory, has that directory (`dir`) in place of the version; a replaced one has no hash, and its files stand in `inputs` |
| `outputs` | every file that the build wrote, with those of `-keep` |
| `target` | the target, `linux/amd64` |
| `tools` | the programs that the compiler started, in that order: the validator with `-checked`, and the C compiler when one ran. Each has its `name`, its `path` (with `~` for the home of the user), the `sha256` of that file, and `version`, the first line of what it says when it is asked for its version |
| `varemara` | the compiler: `version`, `commit`, `go`, `sha256` and `library`, as `varemara version -v` says them |

A path is written from the directory of the module, with `/`: `cmd/brake/log.vare`. A file of the library is `std:runtime/panic.vare`; one of another module is `example.org/units@v1.2.0:text/log.vare`, or `example.org/local:local.vare` for a replaced one; and a file that lies outside of all of them has its last part alone.

A line of `varemara manifest check` is `differs: <kind> <name>: <hash> in the manifest, <hash> now`, with `none` for a part that one of the two does not have. The kinds are `compiler`, `tool`, `input`, `generated`, `flags`, `module` and `output`, in this order. A `flags` digest covers the arguments in order separated by a NUL byte. When the program has a mistake now, what the build did not come to is not told. When the validator does not show all of the program now, the check writes what it says. The exit code is 0 when nothing differs, and then nothing is written; 1 when a line was written, the program has a mistake now, or it is not shown; and 2 when the build could not be made.

**Not shown.** The C compiler is a driver that starts other programs (the compiler proper, an assembler, a linker) and reads the headers and the libraries of the system: the manifest has the hash of the driver and what it says its version is, and none of the others. A library that `//vare:link` names is not in it either. What a C compiler did after the validator had looked, it compiled the C or linked a native program with C, is not in `checked`.
