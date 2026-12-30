# Mutants of the backends

What the tests notice of the changes that `cmd/mutants` makes in the Go code of a backend, one at a time (SPEC §22.7): a comparison by its opposite and by its neighbour, an operator by another one, a number by the one above and below it, a condition by `true` and `false`, a `return` by one of zero values, a statement taken out. A change that does not build is not counted. `scripts/mutants.sh <package>` runs them; the tests of a change are those of the package, and then the thirty test programs of `cmd/mutants/programs.txt`, natively, or for the C backend through gcc, also as strict C and in the checked mode; for `internal/native/arm64` and `internal/native/riscv64` they are built natively for that processor and run in the emulator, and the tests of `internal/native` count too. `internal/native` stands for that package and those below it but for the generators of other processors, which have rows of their own.

The validator is counted too, as `check`, with all the packages below `check/` and none of the backends' tests: the tests of a change are those of its packages and of `cmd/varecheck`, with `-short`, so without `check` itself, which builds every test program.

A mutant that is alive says that no test looks at that place. It does not say that the place is wrong, and a share of killed ones says nothing about mistakes that are of another kind than these changes.

## Results

`scripts/mutants.sh <package> -record` writes a row. The share is the killed ones of those that are not taken out of the count, and the script ends with 1 below the floor.

| Package | Floor | Commit | Date | Mutants | Killed | Alive | The same program |
|---|---|---|---|---|---|---|---|
| `internal/asm` | 90% | 914b3a72 | 2026-12-24 | 878 | 856 | 0 | 22 |
| `internal/obj` | 90% | 914b3a72 | 2026-12-24 | 1219 | 1213 | 0 | 6 |
| `internal/cgen` | 90% | 914b3a72 | 2026-12-24 | 3019 | 2897 | 0 | 122 |
| `internal/native` | 90% | 914b3a72 | 2026-12-24 | 10854 | 10500 | 0 | 354 |
| `internal/native/arm64` | 90% | 0c4d59f1 and changes | 2026-12-24 | 5836 | 5580 | 256 | 0 |
| `internal/native/riscv64` | 90% | 8bf76dac | 2026-12-24 | 2991 | 2912 | 0 | 79 |
| `check` | 90% | cb771b76 | 2026-12-24 | 9866 | 9546 | 0 | 320 |

The rows `internal/asm`, `internal/obj` and `internal/native` are of the commit that they name, from M29. They do not count what milestone 47 changed in those packages for RISC-V. Every fiftieth change of each ran on the code of step 47.5: its entry in `docs/IMPLEMENTED.md` has the result.

## The packages of the validator

They are in the row `check` together, and the floor is for each of them.

| Package | Mutants | Killed | Alive | The same program | Share |
|---|---|---|---|---|---|
| `check/c` | 2737 | 2663 | 0 | 74 | 100.0% |
| `check/elf` | 142 | 142 | 0 | 0 | 100.0% |
| `check/faults` | 342 | 335 | 0 | 7 | 100.0% |
| `check/lowered` | 1764 | 1725 | 0 | 39 | 100.0% |
| `check/meaning` | 322 | 319 | 0 | 3 | 100.0% |
| `check/native` | 2196 | 2121 | 0 | 75 | 100.0% |
| `check/testbuild` | 212 | 203 | 0 | 9 | 100.0% |
| `check/x86` | 2151 | 2038 | 0 | 113 | 100.0% |

The numbers hold for the code of the commit in the row, with the tests of the commit that writes the row (`TestNotNil` and two cases of `TestStartValues` are new). The changes were counted in two parts:

- **The code of b3a07641 (M30):** 9790 changes, 9471 killed, 319 the same program. How they were counted stands below. 9764 of them are in the code still, and keep their verdicts: they did not run again on the later commit.
- **What M31 added for the safety profile:** 111 changes in nine files, of which 9 do not build. All ran in the way of the script, each alone, with 3 GB at most. A test failed for 97. The other 5 were alive. For 4 of them tests were written, and those failed when the 4 ran again. The fifth, `check/lowered/read.go#858`, has a reason in the table below. One of the 4, `check/c/data.go#171`, was a real gap in the tests: with it the validator took C that has zeros in place of the value of an array of one byte.

A run of `check` in the way of the script takes days, since each change is a build of its own and the tests of the validator build programs. So most verdicts come from another way:

- **One build with all changes.** All changes of a package stand in one build side by side, a variable of the environment chooses the one that runs, and a test runs for a change when it comes to the line of it. The changes that no running program can choose, those of constants, were built one by one.
- **It was wrong at first.** A changed function has another name in that build, and the name stands in the route of an error. So every test that asks for a route failed for each change on its way, whether the change did anything or not. A copy of the package `errors` that takes the added part of the name off was put in its place, and the changes that such a test had killed were to run once more. That repair was not complete, as the next list shows.

Then 752 changes of b3a07641 ran in the way of the script: each a build of its own, with the command of `scripts/mutants.sh`, through a copy of `cmd/mutants` that takes a list of changes:

- **Killed by a test that asks for a route, 712.** For 206 of them nothing showed that they had run again after the repair. All of these ran: 202 are killed and 4 were alive, all in `check/native/link.go`. One of the 4 has a test now, and three have a reason in the table below. Of the other 506 a sample of 100 ran, and all 100 are killed.
- **Killed by another test.** A sample of 252, at least 10 of each package, chosen by a fixed seed before any of them ran: all 252 are killed.
- **Where the first log and the table below did not agree, 42.** 39 are alive, each with its reason in the table, and 3 are killed.
- **New or changed after the first count, 55:** all of `check/native/features.go` and `check/native/report.go`. 41 are killed, 3 have a reason, and 11 do not build.
- **One in `check/elf/elf.go`** that the limit of memory had ended ran again with 3 GB: it is a loop without an end, and counts as killed.
- **Without an end in the first count, 97.** Their tests had not ended there within thirty times the usual time. All 97 are killed. For 2 a test fails, and for 12 the stack grows until Go stops the program. The other 83 are loops without an end: 45 were stopped after 300 seconds of the processor (all these tests without a change take 180 together), and 38 when they had filled 3 GB. No test says what is wrong with these 83; Claude has read each, and it takes away what ends a loop.

The one in `check/elf/elf.go` is in the sample too. With those of M31 the script has confirmed 797 of the 9546 killed ones, and 8749 rest on the repaired build alone. Of the 320 with a reason the script has seen 46 alive.

The reasons of these packages, in the table below, are from the code as Claude has read and tried it while the tests were written; nobody else has looked at them yet.

## The generator for arm64

The row `internal/native/arm64` was made on 2026-12-24 with a part of what the script runs: the tests of the package alone, `TestLabels` and the comparison of every form of the encoder with its golden file among them. The tests of `internal/native` and the thirty programs in the emulator, which the script runs for what is alive after that, did not run for all of them. So one that is counted as alive can still fail one of those. Nothing was taken out of the count, though some of the changes give the same program: a number that `Patch32` fills in later, for example, or a limit of 4095 beside sizes that are multiples of 16.

The changes stood in one build side by side there too, as for the validator above, and those that cannot, of constants for the most part, were built one by one (QUESTIONS 1292). In this build a change stands in the place of the code that it changes, so that no function gets another name. To see that no kill comes from a name in a route, every change of the shared build ran again in a process of its own, with tests that asked for the tag of an error in place of its route: every one that had been counted as killed failed there too. 22 of the killed ones did not end in time, and 42 more took memory until there was none. As a check from outside, 150 of the killed ones, drawn with a fixed seed before there was a result, ran with `scripts/mutants.sh` itself: all of them were killed there too. The verdicts are in the log of the script, which made the row from them.

## The generator for RISC-V

The row `internal/native/riscv64` has every change, no sample, counted on 2026-12-24. There are 2991: 2912 are killed, which is 97.4% of all, and 79 are taken out, so the share without them is 100%. The reasons of the 79, in the table below, were written by Claude and read by a second Claude session against the code. It read 81 and found one wrong reason and one that needed a test; no person has read them. The commit of the row is one of the work on step 47.5, before its commits were put together; the package is the same in the step.

- **One build with the changes of a file.** They stood side by side, a variable of the environment chose the one that ran, and those that cannot stand there, of constants for the most part, were built one by one. The tests of a change were those of the package with `-short`, the listings and the comparison of the encoder with its golden files first. The script gives what is alive after them to the long tests of the package, those of `internal/native` and the thirty programs in the emulator: here only those 81 had them, and none failed one. That says little: of 12 killed changes of `expr.go` the programs alone noticed 9.
- **By the script itself, 156.** A copy of a function has another name in such a build, and a route has the names of functions. So the way was tried with `scripts/mutants.sh`, which builds and tests each change by itself: with 100 of the killed ones, drawn with a seed that was fixed before there was a result, and with all 57 that `TestErrors` noticed first, the test of the routes. One is in both. The script killed all 156. The other 2756 killed ones rest on the shared build alone.
- **Killed without a test that failed, 68.** For 15 the tests did not end within ten times their usual time and a minute. For 53 they needed more memory than the limit of 450 MB, within which they pass without a change; these ran again with 600 or 700 MB and ended in the same way.
- **What the count changed.** In the first pass no test noticed 177 changes of the twelve files that it got through (all but `insts.go` and `forms.go`). Tests were written for those that a program or a message could show: floats and copies that lie further from a register than an instruction reaches, the symbol with the number 0, a function behind one that was refused, numbers of 32 bits as arguments of C, atomic operations on 16 bits. Code that nothing needed went away. The row is the second pass, on the code as it is. Seven changes that it left alive got a test afterwards, and so did the two that the reading took out of the table; the nine ran again with them.
- **The wrong reason** was about a place of 7 bytes in the frame for a float that waits: it was said to take 8. It does not behind a variable of one byte, which the float then covers. `testdata/run/47.5-odd-frames` and a function of the listing show it.

## Taken out of the count

A change that nothing a program does can show, with the reason, as a person has found it. The number is the place of the change among those of its file (`go run ./cmd/mutants -list <package>`), so it holds for the file as it is: the tool fails when the number names another change.

One reason was wrong until 2026-12-24: `internal/native/amd64/gen.go#294` (a place of 7 bytes in place of 8 for an argument that came on the stack) was said to give the same program. It does not when a truth value stands in front of it in a frame with a vector of 256 bits. The generator was right; `TestPlacesLieApart` and the program `29.11-odd-frame` notice the change now, and it counts as killed.

| Mutant | Change | Reason |
|---|---|---|
| `internal/asm/asm.go#1` | `1 to 2` | a name for a number that no section has: everything compares with the name |
| `internal/asm/asm.go#7` | `30 to 29` | `Assemble` alone uses it, and a test would need a section of half a gigabyte; the limit itself is tested through `assembleWithin` |
| `internal/asm/asm.go#78` | `1 to 2` | the number is only asked for being below 0, until the symbol has one |
| `internal/asm/asm.go#100` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#106` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#110` | `1 to 2` | the number is only asked for being below 0, until the symbol has one |
| `internal/asm/asm.go#235` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#258` | `1 to 2` | the number of bytes is above the limit in both, so `room` refuses it |
| `internal/asm/asm.go#300` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#307` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#335` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#341` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#344` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#353` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/parse.go#16` | `the condition is true` | after the end of a line the parser reads no other token of it |
| `internal/asm/parse.go#208` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/parse.go#213` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/parse.go#272` | `0 to 1` | the distance is written before the operand is returned |
| `internal/asm/parse.go#313` | `returns zero values` | the values are the zero values already |
| `internal/asm/parse.go#379` | `returns zero values` | the values are the zero values already |
| `internal/asm/parse.go#382` | `returns zero values` | the values are the zero values already |
| `internal/cgen/asan.go#66` | `2 to 3` | Each entry of the table has two texts and nobody asks for a third one |
| `internal/cgen/cgen.go#46` | `the condition is true` | Every line that linef writes stands in the body of a function, where g.locals is set |
| `internal/cgen/cgen.go#60` | `the condition is true` | A line that only opens or closes a block has no expression, so no excuse waits for it and excuses returns nothing |
| `internal/cgen/cgen.go#116` | `the condition is true` | visitPointee passes over a type that is nil |
| `internal/cgen/cgen.go#130` | `the condition is true` | A struct does not hold itself by value, so the visit of its fields never puts it into the order |
| `internal/cgen/cgen.go#152` | `the condition is true` | visitType does nothing for a type that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#162` | `the condition is true` | visitStore does nothing for a place that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#168` | `the condition is true` | visitStore does nothing for a place that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#176` | `the condition is true` | visitExpr does nothing for an expression that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#187` | `the condition is true` | visitExpr does nothing for an expression that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#560` | `the condition is false` | Strict C has no variable without a size, and a part without one is passed over before its value is written |
| `internal/cgen/cgen.go#562` | `returns zero values` | Strict C has no variable without a size, and a part without one is passed over before its value is written |
| `internal/cgen/cgen.go#581` | `the condition is true` | The start value of a part that is an address belongs to a pointer: the lowering gives no other type one |
| `internal/cgen/cgen.go#596` | `returns zero values` | Each kind of start value has a case of the switch, which returns |
| `internal/cgen/cgen.go#597` | `the condition is true` | A list has no more values than the struct has fields |
| `internal/cgen/cgen.go#600` | `< to <=` | A list has no more values than the struct has fields |
| `internal/cgen/cgen.go#615` | `the condition is false` | In strict C a part without a size is passed over before anybody asks for its zero value |
| `internal/cgen/cgen.go#617` | `returns zero values` | In strict C a part without a size is passed over before anybody asks for its zero value |
| `internal/cgen/cgen.go#621` | `returns zero values` | A part of a start value always has a type |
| `internal/cgen/checked.go#15` | `returns zero values` | What is written for a construct without a shape is thrown away: Generate fails |
| `internal/cgen/checked.go#224` | `the condition is true` | The name comes after those of the parameters and the variables, and a function without a result writes it nowhere |
| `internal/cgen/checked.go#231` | `0 to 1` | The name of the file is empty then, so the directive is written whatever the line was |
| `internal/cgen/checked.go#255` | `without the statement` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/checked.go#256` | `0 to 1` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/checked.go#258` | `without the statement` | Nothing asks for the variables between two functions, and each one makes the map anew |
| `internal/cgen/checked.go#359` | `the condition is true` | No declaration of C has an empty name, so foreignCall gives back the arguments and the result of the function as they are |
| `internal/cgen/checked_head.go#54` | `32 to 31` | The widths are 8, 16, 32 and 64 |
| `internal/cgen/checked_head.go#60` | `1 to 2` | The text has "& ~y" once |
| `internal/cgen/expr.go#2` | `the condition is false` | The checked mode calls checkedPlace itself: no test comes here in that mode (tried with a panic in this branch) |
| `internal/cgen/expr.go#3` | `returns zero values` | The checked mode calls checkedPlace itself: no test comes here in that mode (tried with a panic in this branch) |
| `internal/cgen/expr.go#28` | `returns zero values` | Each kind of place has a case of the switch, which returns |
| `internal/cgen/expr.go#35` | `2 to 1` | For a text of one byte closes is false: the parenthesis has no other end |
| `internal/cgen/expr.go#164` | `0 to 1` | The case before it has taken the number 0 |
| `internal/cgen/expr.go#174` | `< to <=` | The case before it has taken the number 0 |
| `internal/cgen/expr.go#175` | `0 to 1` | The case before it has taken the number 0 |
| `internal/cgen/expr.go#198` | `returns zero values` | Each type that a constant can have has a case of the switch, which returns |
| `internal/cgen/expr.go#199` | `1 to 2` | Every negative precision asks for the shortest text |
| `internal/cgen/expr.go#220` | `32 to 31` | The widths are 8, 16, 32 and 64 |
| `internal/cgen/expr.go#239` | `32 to 31` | The widths are 8, 16, 32 and 64 |
| `internal/cgen/expr.go#242` | `the condition is true` | use notes the helper function for strict C, which writes those that it needs; the other C has all of them and does not look at the notes |
| `internal/cgen/expr.go#276` | `returns zero values` | Each operation on one value has a case of the switch, which returns |
| `internal/cgen/expr.go#360` | `returns zero values` | Each operation on two values that has no case of its own is in the table cOps |
| `internal/cgen/func.go#54` | `the condition is true` | Only strict C and the checked mode fill g.externs: outside of them it is empty |
| `internal/cgen/func.go#66` | `0 to 1` | The name of the file is empty then, so the directive is written whatever the line was |
| `internal/cgen/func.go#100` | `without the statement` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/func.go#101` | `0 to 1` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/func.go#141` | `the condition is true` | Without a place there is nothing to look at: the function for places does nothing with nil |
| `internal/cgen/func.go#149` | `the condition is true` | Without a number there is nothing to look at: the function for values does nothing with nil |
| `internal/cgen/func.go#201` | `without the statement` | A line of C is written between two directives, so the number is above 0 at the next one in any case |
| `internal/cgen/func.go#202` | `0 to 1` | A line of C is written between two directives, so the number is above 0 at the next one in any case |
| `internal/cgen/func.go#327` | `the condition is false` | No panic has more than the three values that the runtime takes |
| `internal/cgen/func.go#329` | `>= to >` | No panic has more than the three values that the runtime takes |
| `internal/cgen/func.go#330` | `without the statement` | No panic has more than the three values that the runtime takes |
| `internal/cgen/reflectcall.go#2` | `returns zero values` | The value is the zero value already |
| `internal/cgen/reflectcall.go#7` | `returns zero values` | The value is the zero value already |
| `internal/cgen/reflectcall.go#25` | `the condition is false` | The C for gcc and clang has no usage, and the linkage is empty without one |
| `internal/cgen/strict_arith.go#80` | `64 to 63` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#106` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#166` | `32 to 31` | There is no number of 31 bits |
| `internal/cgen/strict_arith.go#214` | `32 to 31` | There is no number of 31 bits |
| `internal/cgen/strict_arith.go#271` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#306` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#318` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_flow.go#11` | `without the statement` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#13` | `1 to 2` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#19` | `&& to \|\|` | A nil result is empty too. For a non-nil result that `lower.Empty` accepts, all returns have the same zero-sized value |
| `internal/cgen/strict_flow.go#25` | `1 to 0` | The first return is compared with itself besides |
| `internal/cgen/strict_flow.go#47` | `without the statement` | The list of the function that is not changed keeps its length, and nobody reads what stands behind it |
| `internal/cgen/strict_flow.go#91` | `0 to 1` | Nothing lies between place 1 and place 0 either |
| `internal/cgen/strict_flow.go#95` | `the condition is false` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#178` | `1 to 2` | C writes true for every number but 0 |
| `internal/cgen/strict_flow.go#188` | `the condition is true` | The one operation on a truth value with one side is Not |
| `internal/cgen/strict_flow.go#191` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#192` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#196` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#197` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#222` | `0 to 1` | What every return has is the same for each of them, so any of them can be the one that is compared |
| `internal/cgen/strict_flow.go#283` | `returns zero values` | Returns without a value are the same, and then nobody asks whether they are settled |
| `internal/cgen/strict_flow.go#290` | `\|\| to &&` | The returns of a function have all a value or none, and a field is there in both nodes or in none |
| `internal/cgen/strict_flow.go#291` | `returns zero values` | Two returns without a value do not count as the same then, but as settled, which shares their end all the same |
| `internal/cgen/strict_flow.go#292` | `== to !=` | Two returns without a value do not count as the same then, but as settled, which shares their end all the same |
| `internal/cgen/strict_flow.go#306` | `the condition is false` | What stands behind a nil is no value, and the first question of the function answers for that |
| `internal/cgen/strict_flow.go#307` | `\|\| to &&` | What stands behind a nil is no value, and the first question of the function answers for that |
| `internal/cgen/strict_flow.go#310` | `the condition is true` | Every field of the lowered form is exported, so its value can always be asked for |
| `internal/cgen/strict_names.go#1` | `the condition is true` | Only strict C and the checked mode look at the names |
| `internal/cgen/strict_names.go#31` | `returns zero values` | The value is the zero value already |
| `internal/cgen/strict_names.go#46` | `without the statement` | The comment that is left stands without a function, and the next condition takes it out |
| `internal/cgen/strict_names.go#101` | `++ to --` | The number is only compared with 0 |
| `internal/cgen/strict_names.go#129` | `without the statement` | The start of a thread is no function of the program and has no names of its own |
| `internal/cgen/strict_names.go#133` | `without the statement` | The mark for a read is no name that anybody asks for |
| `internal/cgen/strict_names.go#142` | `without the statement` | The mark for a check was noted for the file already, and has no names of its own |
| `internal/cgen/strict_never.go#3` | `the condition is true` | The list is worked out once more, with the same result |
| `internal/cgen/strict_never.go#46` | `without the statement` | Nobody asks about a label outside of its own statement |
| `internal/cgen/strict_never.go#49` | `without the statement` | A label belongs to one statement, so nobody asks for it behind that one |
| `internal/cgen/strict_plain.go#2` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/cgen/strict_plain.go#3` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/cgen/strict_plain.go#25` | `the condition is false` | The one that writes a call looks at the size of what it returns itself |
| `internal/cgen/strict_plain.go#26` | `without the statement` | The one that writes a call looks at the size of what it returns itself |
| `internal/cgen/strict_plain.go#29` | `the condition is true` | A place that is nil stays nil |
| `internal/cgen/strict_plain.go#123` | `0 to 1` | The rule asks for the size alone, which is the other number |
| `internal/cgen/strict_plain.go#133` | `1 to 2` | C writes true for every number but 0 |
| `internal/cgen/strict_plain.go#140` | `the condition is false` | The rules that are asked then hold for comparisons alone |
| `internal/cgen/strict_plain.go#144` | `the condition is false` | The rule is not there when the table is off, and then no other one is |
| `internal/cgen/strict_plain.go#147` | `0 to 1` | The rules that are asked for here have one constant and no size |
| `internal/cgen/strict_plain.go#164` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_plain.go#201` | `without the statement` | The body is worked out once more, with the same result |
| `internal/cgen/strict_plain.go#208` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#210` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#224` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#399` | `the condition is false` | Every function that is called has a declaration, and its own one has its own types, so nothing is converted |
| `internal/cgen/strict_plain.go#401` | `\|\| to &&` | Every function that is called has a declaration, and its own one has its own types, so nothing is converted |
| `internal/cgen/strict_plain.go#564` | `the condition is false` | The variable gets its own name afterwards, and nobody asks for the name that is empty |
| `internal/cgen/strict_plain.go#566` | `without the statement` | The variable gets its own name afterwards, and nobody asks for the name that is empty |
| `internal/cgen/strict_plain.go#568` | `the condition is true` | One declaration of the constant is written either way |
| `internal/cgen/strict_types.go#34` | `the condition is true` | A struct that is no slice has its name already, which viewName returns |
| `internal/cgen/strict_types.go#71` | `the condition is false` | An empty list writes nothing either |
| `internal/cgen/types.go#38` | `the condition is false` | The type that is nil is written void, so the pointer comes out the same |
| `internal/cgen/types.go#55` | `returns zero values` | Every kind of type has a case before it |
| `internal/cgen/vector.go#252` | `returns zero values` | Every operation on vectors has a case before it |
| `internal/cgen/vector.go#261` | `the condition is false` | Storage, the only caller, does not ask for a function of strict C |
| `internal/native/amd64/checked.go#8` | `without the statement` | The first try writes the whole function, so every label has its place and no jump waits |
| `internal/native/amd64/checked.go#12` | `the condition is false` | The checked mode gives every label that it makes a place, so FinishLabels has no error for it |
| `internal/native/amd64/checked.go#14` | `returns zero values` | The checked mode gives every label that it makes a place, so FinishLabels has no error for it |
| `internal/native/amd64/checked.go#29` | `0 to 1` | The place of the address for a result is set before it is read |
| `internal/native/amd64/checked.go#49` | `8 to 7` | The place gets a whole number of 8 bytes, so 7 take as much room as 8 |
| `internal/native/amd64/checked.go#97` | `16 to 17` | An alignment is a power of two: 16 or 32 |
| `internal/native/amd64/checked.go#104` | `1 to 0` | Every type has an alignment of 1 or more |
| `internal/native/amd64/checked.go#106` | `8 to 7` | The place gets a whole number of 8 bytes, so 7 take as much room as 8 |
| `internal/native/amd64/checked.go#138` | `1 to 2` | Only words of 8 bytes stand before it in the frame, so an alignment of 2 changes nothing |
| `internal/native/amd64/checked.go#687` | `the condition is true` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#690` | `< to <=` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#691` | `64 to 65` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#692` | `64 to 63` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#700` | `the condition is true` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#703` | `< to <=` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#704` | `64 to 65` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#705` | `64 to 63` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/code32.go#33` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#55` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#100` | `\| to &` | opA does not look at the two flags |
| `internal/native/amd64/code32.go#102` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#123` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#174` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#194` | `0 to 1` | The number of bytes behind the operand moves an address that is relative to the instruction, which 32-bit code does not have |
| `internal/native/amd64/code32.go#195` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/enc.go#8` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#9` | `0 to 1` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#15` | `1 to 2` | The place is only asked for being below 0, until the label has one |
| `internal/native/amd64/enc.go#46` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#47` | `-- to ++` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#51` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#52` | `0 to 1` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#53` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#56` | `> to >=` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#117` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#169` | `1 to 2` | No other flag has the bit 14 of an opcode |
| `internal/native/amd64/enc.go#172` | `13 to 14` | No other flag has the bit 14 of an opcode |
| `internal/native/amd64/enc.go#189` | `9 to 10` | The largest width is 8, so nobody asks for the element behind it |
| `internal/native/amd64/enc.go#200` | `9 to 10` | The largest width is 8, so nobody asks for the element behind it |
| `internal/native/amd64/enc.go#335` | `the condition is false` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#339` | `without the statement` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#340` | `0x0f to 16` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#341` | `0x0f to 14` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#374` | `the condition is true` | The address of a symbol has no register, so there is no bit to add |
| `internal/native/amd64/enc.go#377` | `< to <=` | The address of a symbol has no register, so there is no bit to add |
| `internal/native/amd64/enc.go#378` | `0 to 1` | The address of a symbol has no register, so there is no bit to add |
| `internal/native/amd64/encode.go#96` | `4 to 5` | No instruction has more than four operands |
| `internal/native/amd64/encode.go#231` | `without the statement` | An address of a symbol has no index, so the next statement goes on too |
| `internal/native/amd64/encode.go#258` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#272` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#330` | `1 to 2` | What comes here has a register or memory, so when no operand has a width there is memory, and its number is set |
| `internal/native/amd64/encode.go#331` | `1 to 0` | What comes here has a register or memory, so when no operand has a width there is memory, and its number is set |
| `internal/native/amd64/encode.go#345` | `0 to 1` | The width stands beside a problem, and no caller reads it then |
| `internal/native/amd64/encode.go#351` | `0 to 1` | The width stands beside a problem, and no caller reads it then |
| `internal/native/amd64/encode.go#361` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#402` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#416` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#453` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#474` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#492` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#540` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#563` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#592` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#627` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#656` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#687` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#717` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#731` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#785` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#834` | `the condition is true` | An operand that is no number has the value 0, which v has without the statement too |
| `internal/native/amd64/encode.go#941` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#1054` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#1084` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#1117` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#1184` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode.go#1223` | `\| to &` | opA does not look at the two flags |
| `internal/native/amd64/encode.go#1247` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#65` | `0 to 1` | The size of the memory of this form comes from the operand, not from the table |
| `internal/native/amd64/encode_simd.go#66` | `0 to 1` | The size of the memory of this form comes from the operand, not from the table |
| `internal/native/amd64/encode_simd.go#555` | `\| to &` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#556` | `<< to >>` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#557` | `8 to 9` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#558` | `8 to 7` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#559` | `\| to &` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#560` | `<< to >>` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#561` | `8 to 9` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#562` | `8 to 7` | No instruction has operands of this shape, and nothing asks for it |
| `internal/native/amd64/encode_simd.go#584` | `1 to 2` | The number is compared with the places of operands, which are not negative |
| `internal/native/amd64/encode_simd.go#599` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#607` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#611` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#617` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#635` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#637` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#647` | `0 to 1` | The caller does not look at the length when there is a problem |
| `internal/native/amd64/encode_simd.go#703` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#844` | `1 to 2` | The operand is a register, and only the distance of a place in memory depends on the bytes behind it |
| `internal/native/amd64/encode_simd.go#845` | `1 to 0` | The operand is a register, and only the distance of a place in memory depends on the bytes behind it |
| `internal/native/amd64/encode_simd.go#847` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#858` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#891` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#900` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#916` | `0 to 1` | The operand is a register, and only the distance of a place in memory depends on the bytes behind it |
| `internal/native/amd64/encode_simd.go#1011` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1044` | `1 to 2` | The operand is a register, and only the distance of a place in memory depends on the bytes behind it |
| `internal/native/amd64/encode_simd.go#1045` | `1 to 0` | The operand is a register, and only the distance of a place in memory depends on the bytes behind it |
| `internal/native/amd64/encode_simd.go#1053` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1061` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1069` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1070` | `0 to 1` | The caller does not look at the register when there is no form |
| `internal/native/amd64/encode_simd.go#1081` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1082` | `0 to 1` | The caller does not look at the register when there is no form |
| `internal/native/amd64/encode_simd.go#1086` | `0 to 1` | Only a VEX prefix has a second register, and this is the form without one |
| `internal/native/amd64/encode_simd.go#1167` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1192` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/encode_simd.go#1206` | `returns zero values` | The value is the zero value already |
| `internal/native/riscv64/atomic.go#1` | `2 to 3` | The array has a place for each argument of an atomic operation, and none has three |
| `internal/native/riscv64/call.go#1` | `12 to 13` | It is the room that the list starts with |
| `internal/native/riscv64/call.go#2` | `12 to 11` | It is the room that the list starts with |
| `internal/native/riscv64/call.go#28` | `15 to 14` | The number of bytes is a multiple of 8 |
| `internal/native/riscv64/enc.go#14` | `1 to 2` | The place is only asked for being below 0, until the label has one |
| `internal/native/riscv64/enc.go#42` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/enc.go#43` | `-- to ++` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/enc.go#86` | `12 to 13` | A distance that a jump cannot reach is refused before, so every bit from the twelfth up is the sign |
| `internal/native/riscv64/enc.go#110` | `0xf to 14` | A distance is a multiple of 4: another one is refused before |
| `internal/native/riscv64/enc.go#126` | `20 to 21` | A distance that a jump cannot reach is refused before, so every bit from the twentieth up is the sign |
| `internal/native/riscv64/enc.go#140` | `0x3ff to 1022` | A distance is a multiple of 4: another one is refused before |
| `internal/native/riscv64/enc.go#174` | `the condition is true` | Nobody reads the list who did not ask for it |
| `internal/native/riscv64/enc.go#177` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/enc.go#189` | `0 to 1` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/enc.go#190` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/enc.go#193` | `> to >=` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself |
| `internal/native/riscv64/encode.go#44` | `the condition is false` | It is for a mistake in the table, which has none |
| `internal/native/riscv64/encode.go#46` | `without the statement` | It is for a mistake in the table, which has none |
| `internal/native/riscv64/encode.go#50` | `the condition is false` | It is for a mistake in the table, which has none |
| `internal/native/riscv64/encode.go#52` | `without the statement` | It is for a mistake in the table, which has none |
| `internal/native/riscv64/encode.go#88` | `1 to 2` | The operands count from 0, and the number is only compared with theirs |
| `internal/native/riscv64/encode.go#94` | `0 to 1` | Nobody reads the position when there is no message |
| `internal/native/riscv64/encode.go#110` | `< to <=` | An operand that is missing has a message of its own |
| `internal/native/riscv64/encode.go#136` | `0 to 1` | Nobody reads the position when there is no message |
| `internal/native/riscv64/encode.go#161` | `the condition is true` | Every caller asks about one operand in several places, and each says the same of it |
| `internal/native/riscv64/encode.go#218` | `0 to 1` | Nobody reads the number beside a message |
| `internal/native/riscv64/expr.go#2` | `the condition is false` | It is asked of an integer, a truth value or a pointer, and walk.Keeps says no to one that was made of a float |
| `internal/native/riscv64/expr.go#159` | `0 to 1` | The value is in a0, and nobody reads the distance |
| `internal/native/riscv64/expr.go#241` | `the condition is false` | The rule asked for behind it holds for the shift right of a number with a sign alone |
| `internal/native/riscv64/expr.go#301` | `0 to 1` | A rule about a condition has no second number |
| `internal/native/riscv64/float.go#94` | `< to <=` | A signed number of 32 bits has left the function above |
| `internal/native/riscv64/float.go#95` | `32 to 33` | A signed number of 32 bits has left the function above |
| `internal/native/riscv64/float.go#96` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/native/riscv64/float.go#116` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/native/riscv64/forms.go#18` | `without the statement` | Encode writes behind what the buffer has: the code of the questions before stays in it, and nobody reads it |
| `internal/native/riscv64/forms.go#138` | `1 to 2` | No instruction takes a way to round above the last one |
| `internal/native/riscv64/forms.go#141` | `17 to 18` | No instruction takes a set of accesses above 15 |
| `internal/native/riscv64/forms.go#142` | `17 to 16` | No instruction takes a set of accesses above 15 |
| `internal/native/riscv64/forms.go#159` | `>= to >` | The list of the kinds has the symbol 1 alone |
| `internal/native/riscv64/forms.go#160` | `0 to 1` | The list of the kinds has the symbol 1 alone |
| `internal/native/riscv64/frame.go#46` | `0 to 1` | finishFrame writes the number in |
| `internal/native/riscv64/frame.go#50` | `8 to 7` | The frame is empty there, so a place of 7 bytes at a multiple of 8 takes 8 |
| `internal/native/riscv64/frame.go#100` | `16 to 17` | An alignment is a power of two |
| `internal/native/riscv64/frame.go#116` | `> to >=` | A function with so much has the large frame, where the old stack pointer lies in front, so the second comparison is true |
| `internal/native/riscv64/frame.go#121` | `returns zero values` | The function is refused by then, and its code is thrown away |
| `internal/native/riscv64/frame.go#153` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/riscv64/frame.go#164` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/riscv64/frame.go#247` | `the condition is true` | To make no byte zero takes no instruction but, far from s0, one for an address that nobody uses |
| `internal/native/riscv64/frame.go#252` | `8 to 9` | Every alignment from 8 up is written in words of 8 bytes |
| `internal/native/riscv64/gen.go#18` | `< to <=` | A jump of the longest kind reaches every place |
| `internal/native/riscv64/gen.go#43` | `0 to 1` | It is set by a function with a large result, and read by no other |
| `internal/native/riscv64/insts.go#180` | `the condition is true` | The condition only spares work: a number that is made in two steps, or that has no zeros at its upper end, has no shorter way |
| `internal/native/riscv64/insts.go#183` | `> to >=` | The condition only spares work: a number that is made in two steps, or that has no zeros at its upper end, has no shorter way |
| `internal/native/riscv64/insts.go#185` | `2 to 1` | The condition only spares work: a number that is made in two steps, or that has no zeros at its upper end, has no shorter way |
| `internal/native/riscv64/insts.go#186` | `&& to \|\|` | The condition only spares work: a number that is made in two steps, or that has no zeros at its upper end, has no shorter way |
| `internal/native/riscv64/insts.go#188` | `> to >=` | The condition only spares work: a number that is made in two steps, or that has no zeros at its upper end, has no shorter way |
| `internal/native/riscv64/insts.go#211` | `the condition is false` | The way below writes the same instruction; this one spares the work |
| `internal/native/riscv64/insts.go#221` | `0 to 1` | Patch32 writes the number before anybody reads it |
| `internal/native/riscv64/insts.go#223` | `0 to 1` | Patch32 writes the number before anybody reads it |
| `internal/native/riscv64/operand.go#76` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/riscv64/operand.go#95` | `< to <=` | 0 is the case before it |
| `internal/native/riscv64/operand.go#96` | `0 to 1` | 0 is the case before it |
| `internal/native/riscv64/operand.go#119` | `1 to 0` | The name of the empty set, Access(0), is no word that a file of assembly can have |
| `internal/native/riscv64/operand.go#124` | `15 to 16` | The name of a set that does not exist, Access(16), is no word that a file of assembly can have |
| `internal/native/riscv64/place.go#11` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#14` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#31` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#45` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#47` | `the condition is true` | Nobody reads the address when there is none |
| `internal/native/riscv64/place.go#68` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#74` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#90` | `returns zero values` | It returns them already |
| `internal/native/riscv64/place.go#116` | `0 to 1` | The rule asks for the size alone |
| `internal/native/riscv64/rules.go#3` | `0 to 1` | A rule without a constant does not look at the numbers |
| `internal/native/riscv64/rules.go#4` | `0 to 1` | A rule without a constant does not look at the numbers |
| `internal/native/riscv64/rules.go#7` | `0 to 1` | The number is the size of an element, and these rules have none |
| `internal/native/riscv64/rules.go#10` | `0 to 1` | The value stands beside a false, and no caller reads it then |
| `internal/native/riscv64/rules.go#16` | `0 to 1` | The number is the size of an element, and these rules have none |
| `internal/native/riscv64/rules.go#20` | `0 to 1` | The number is the size of an element, and these rules have none |
| `internal/native/walk/walk.go#17` | `< to <=` | With 64 bits both shifts are by 0 |
| `internal/native/walk/walk.go#18` | `64 to 65` | With 64 bits both shifts are by 0 |
| `internal/native/walk/walk.go#19` | `64 to 63` | An integer has 8, 16, 32 or 64 bits |
| `internal/native/amd64/expr.go#8` | `the condition is false` | Nobody asks for the value of a float or of a struct here, and a conversion from a float does not keep the bits |
| `internal/native/walk/walk.go#33` | `the condition is false` | The value that is converted was asked before whether it is an integer, and a float is converted by toInt |
| `internal/native/walk/walk.go#35` | `\|\| to &&` | The value that is converted was asked before whether it is an integer, and a float is converted by toInt |
| `internal/native/amd64/expr.go#70` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/expr.go#269` | `the condition is false` | The rule of the signs holds only for a shift to the right of a number with a sign, so the next statement returns false too |
| `internal/native/amd64/expr.go#295` | `0 to 1` | The rule has no second constant |
| `internal/native/amd64/expr.go#324` | `0 to 1` | The rules have no second constant |
| `internal/native/amd64/float.go#6` | `0 to 1` | The rule has no second constant |
| `internal/native/amd64/float.go#161` | `the condition is true` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#164` | `< to <=` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#165` | `64 to 65` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#166` | `64 to 63` | There is no number of 63 bits |
| `internal/native/amd64/float.go#174` | `the condition is true` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#177` | `< to <=` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#178` | `64 to 65` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#179` | `64 to 63` | There is no number of 63 bits |
| `internal/native/amd64/float.go#212` | `64 to 63` | There is no number of 63 bits |
| `internal/native/amd64/forms.go#65` | `the condition is true` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#69` | `0 to 1` | The operand only asks whether there is the form: the ones in the list come from values |
| `internal/native/amd64/forms.go#71` | `the condition is true` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#74` | `8 to 9` | The operand only asks whether there is the form: the ones in the list come from values |
| `internal/native/amd64/forms.go#75` | `8 to 7` | The operand only asks whether there is the form: the ones in the list come from values |
| `internal/native/amd64/forms.go#76` | `1 to 2` | The operand only asks whether there is the form: the ones in the list come from values |
| `internal/native/amd64/forms.go#77` | `1 to 0` | The operand only asks whether there is the form: the ones in the list come from values |
| `internal/native/amd64/forms.go#87` | `&& to \|\|` | The entry with the name adds it too, and a name that is there twice is taken once |
| `internal/native/amd64/forms.go#109` | `4 to 5` | Only as many of them as there are operands are used |
| `internal/native/amd64/forms.go#123` | `3 to 4` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#125` | `the condition is true` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#129` | `4 to 5` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#135` | `the condition is false` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#137` | `3 to 4` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#145` | `without the statement` | The encoder refuses every form that is asked for besides |
| `internal/native/amd64/forms.go#147` | `without the statement` | The forms that are longer get the same registers in the same places for themselves |
| `internal/native/amd64/forms.go#292` | `16 to 17` | The encoder refuses the number 16 for a register |
| `internal/native/amd64/forms.go#393` | `the condition is false` | The encoder refuses the stack pointer as an index |
| `internal/native/amd64/forms.go#395` | `without the statement` | The encoder refuses the stack pointer as an index |
| `internal/native/amd64/forms.go#416` | `the condition is true` | The encoder refuses a base beside a symbol in code of 64 bits |
| `internal/native/amd64/forms.go#425` | `1 to 2` | The scale of an address without an index is not used |
| `internal/native/amd64/forms.go#426` | `1 to 0` | The scale of an address without an index is not used |
| `internal/native/walk/walk.go#2` | `returns zero values` | The value is the zero value already |
| `internal/native/walk/walk.go#9` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/abi.go#21` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/amd64/abi.go#33` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/amd64/gen.go#22` | `without the statement` | A generator of the checked mode never lets its buffer use them |
| `internal/native/amd64/gen.go#34` | `without the statement` | Every label of the first writing has its place, and the second one makes its own |
| `internal/native/amd64/gen.go#37` | `the condition is false` | Every label that the generator makes gets its place, so this does not fail |
| `internal/native/amd64/gen.go#39` | `returns zero values` | Every label that the generator makes gets its place, so this does not fail |
| `internal/native/amd64/gen.go#46` | `0 to 1` | Without notes nobody asks for the number, and with them it is set |
| `internal/native/amd64/gen.go#59` | `0 to 1` | The place is set before anybody asks for it, by the function whose result is large |
| `internal/native/amd64/gen.go#60` | `without the statement` | Every block takes its label off the list again |
| `internal/native/walk/scan.go#3` | `without the statement` | A function asks for its own variables alone |
| `internal/native/walk/scan.go#4` | `+ to -` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#5` | `the condition is true` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#6` | `the condition is false` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#7` | `< to >=` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#8` | `< to <=` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#9` | `without the statement` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/walk/scan.go#10` | `without the statement` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#86` | `0x7fffffff to 2147483648` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#87` | `0x7fffffff to 2147483646` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#95` | `0x7fffffff to 2147483646` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#107` | `8 to 7` | The end of a place is rounded up to a multiple of 8 bytes |
| `internal/native/amd64/gen.go#115` | `the condition is false` | What is written then is thrown away, and the function is written once more |
| `internal/native/amd64/gen.go#180` | `the condition is true` | No feature needs another one when there is none |
| `internal/native/amd64/gen.go#183` | `0 to 1` | The feature with the number 1 brings no others |
| `internal/native/walk/walk.go#106` | `returns zero values` | The function ends with an error then |
| `internal/native/amd64/gen.go#202` | `1 to 0` | Every type has an alignment of at least 1 |
| `internal/native/amd64/gen.go#207` | `16 to 17` | Every alignment is a power of 2 |
| `internal/native/amd64/gen.go#288` | `the condition is true` | Nothing is written for no bytes |
| `internal/native/amd64/gen.go#291` | `> to >=` | Nothing is written for no bytes |
| `internal/native/walk/notes.go#4` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/walk/notes.go#5` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/walk/notes.go#6` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/walk/notes.go#25` | `1 to 2` | Every number below 0 says that there is none |
| `internal/native/walk/notes.go#36` | `< to <=` | The scope has no code then, which the last condition finds |
| `internal/native/walk/notes.go#47` | `1 to 0` | The first one is not behind the end of the block, so the loop goes on from it |
| `internal/native/amd64/insts.go#507` | `0 to 1` | The bytes that move up overwrite it |
| `internal/native/amd64/insts.go#525` | `>= to >` | The address of an operand is never the first byte of an instruction |
| `internal/native/amd64/insts.go#583` | `9 to 10` | Nobody asks for a width behind 8 bytes |
| `internal/native/amd64/insts.go#587` | `9 to 10` | Nobody asks for a width behind 8 bytes |
| `internal/native/amd64/insts_simd.go#1` | `1 to 2` | Each mark still has bits of its own above the opcode, and nothing else asks where they are |
| `internal/native/amd64/insts_simd.go#4` | `32 to 33` | Each mark still has bits of its own above the opcode, and nothing else asks where they are |
| `internal/native/amd64/insts_simd.go#1097` | `\| to &` | Only methods of its own write the instruction, and they do not ask whether it takes a number or a register |
| `internal/native/amd64/insts_simd.go#1177` | `0x10 to 17` | The last bit of 6f is set in 7f too |
| `internal/native/amd64/insts_simd.go#1189` | `& to \|` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/insts_simd.go#1191` | `0 to 1` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/insts_simd.go#1326` | `9 to 10` | The index is a width, which is 8 at most, so nobody reads the place more |
| `internal/native/amd64/insts_simd.go#1328` | `9 to 10` | The index is a width, which is 8 at most, so nobody reads the place more |
| `internal/native/amd64/insts_simd.go#1499` | `<< to >>` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/operand.go#1` | `1 to 2` | A number for no symbol: everything compares with the name, or asks for less than 0 |
| `internal/native/amd64/operand.go#8` | `1 to 2` | The scale is only read beside an index, which this address has not |
| `internal/native/amd64/operand.go#9` | `1 to 0` | The scale is only read beside an index, which this address has not |
| `internal/native/amd64/operand.go#71` | `returns zero values` | Encode refuses ah, ch, dh and bh before it takes the operands apart |
| `internal/native/amd64/place.go#11` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#14` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#31` | `returns zero values` | The values are the zero values already |
| `internal/native/walk/walk.go#91` | `0 to 1` | A place with an index that is no constant is refused by semi whatever isNear says |
| `internal/native/amd64/place.go#46` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#50` | `the condition is true` | The address is not read when ok is false |
| `internal/native/amd64/place.go#75` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#78` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#104` | `0 to 1` | The function has a construct that the generator cannot write, so its code is thrown away |
| `internal/native/amd64/place.go#148` | `0 to 1` | The rule looks at the size, which is the second number |
| `internal/native/amd64/place.go#191` | `the condition is true` | CopyWords writes nothing for no bytes |
| `internal/native/amd64/place.go#194` | `> to >=` | CopyWords writes nothing for no bytes |
| `internal/native/amd64/place.go#226` | `the condition is false` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/place.go#228` | `\|\| to &&` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/reg.go#31` | `0xff to 254` | A name for a number that no register has: everything compares with the name |
| `internal/native/amd64/reg.go#39` | `16 to 17` | The array has one more element, and no register has its number |
| `internal/native/amd64/reg.go#41` | `16 to 17` | The array has one more element, and no register has its number |
| `internal/native/amd64/reg.go#43` | `16 to 17` | The array has one more element, and no register has its number |
| `internal/native/amd64/reg.go#45` | `16 to 17` | The array has one more element, and no register has its number |
| `internal/native/amd64/rules.go#3` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/native/amd64/rules.go#4` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/native/amd64/rules.go#7` | `0 to 1` | The rule has one constant and does not look at the second |
| `internal/native/amd64/rules.go#10` | `0 to 1` | The value stands beside a false, and no caller reads it then |
| `internal/native/amd64/rules.go#16` | `0 to 1` | The rule has one constant and does not look at the second |
| `internal/native/amd64/rules.go#20` | `0 to 1` | The rule has one constant and does not look at the second |
| `internal/native/walk/scan.go#22` | `without the statement` | The blocks of the functions before stay in the list, and those of the new one get the numbers behind them |
| `internal/native/walk/scan.go#32` | `the condition is true` | A place that is nil is no variable and has no part, so the function for it does nothing |
| `internal/native/walk/scan.go#38` | `the condition is true` | A place that is nil is no variable and has no part, so the function for it does nothing |
| `internal/native/walk/scan.go#49` | `the condition is true` | The function for expressions does nothing with nil |
| `internal/native/walk/scan.go#60` | `the condition is true` | The function for expressions does nothing with nil |
| `internal/native/walk/scan.go#86` | `without the statement` | Zero is set beside it, which is what the next mention would do, and nothing sets it back |
| `internal/native/amd64/stmt.go#152` | `12 to 13` | The list grows when it is full, so the length is only for speed |
| `internal/native/amd64/stmt.go#153` | `12 to 11` | The list grows when it is full, so the length is only for speed |
| `internal/native/amd64/stmt.go#179` | `15 to 14` | The arguments on the stack take 8 bytes each, so the sum is a multiple of 8 |
| `internal/native/amd64/stmt.go#311` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#5` | `16 to 17` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#14` | `the condition is true` | NeedWide is read when the function is written for the first time, and before its body the second time |
| `internal/native/amd64/vector.go#66` | `< to <=` | The loop with 64 bits shifts by 64, which gives 0 in Go, and no size stands between 64 and 65 |
| `internal/native/amd64/vector.go#67` | `64 to 65` | The loop with 64 bits shifts by 64, which gives 0 in Go, and no size stands between 64 and 65 |
| `internal/native/amd64/vector.go#68` | `64 to 63` | The sizes are 8, 16, 32 and 64 bits |
| `internal/native/amd64/vector.go#122` | `0 to 1` | The comparison before it says that words 0 and 1 are the same |
| `internal/native/amd64/vector.go#127` | `0 to 1` | The comparison before it says that words 0 and 1 are the same |
| `internal/native/amd64/vector.go#143` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#153` | `without the statement` | The length is set again by whatever works on the vector or stores it |
| `internal/native/amd64/vector.go#154` | `32 to 33` | The length is set again by whatever works on the vector or stores it |
| `internal/native/amd64/vector.go#155` | `32 to 31` | The length is set again by whatever works on the vector or stores it |
| `internal/native/amd64/vector.go#193` | `0 to 1` | The rule has one constant and does not look at the second |
| `internal/native/amd64/vector.go#197` | `0 to 1` | The rule has one constant and does not look at the second |
| `internal/native/amd64/vector.go#219` | `4 to 5` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#237` | `1 to 2` | The number is only asked for being 0 or more, and for being one of the operands |
| `internal/native/amd64/vector.go#238` | `1 to 0` | When every operand is ready the first one comes first in both ways, with the same code |
| `internal/native/amd64/vector.go#242` | `3 to 4` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#243` | `3 to 2` | The last operand that has to be worked out never waits, so at most two do |
| `internal/native/amd64/vector.go#304` | `without the statement` | The vector that was loaded or worked out last is one of the two halves, and has set the length of 128 bits |
| `internal/native/amd64/vector.go#306` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#317` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#324` | `without the statement` | The vector that was worked out before has set the length and the wide frame, and the next line sets the length again |
| `internal/native/amd64/vector.go#325` | `32 to 33` | The vector that was worked out before has set the length and the wide frame, and the next line sets the length again |
| `internal/native/amd64/vector.go#326` | `32 to 31` | The vector that was worked out before has set the length and the wide frame, and the next line sets the length again |
| `internal/native/amd64/vector.go#335` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#338` | `32 to 33` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#339` | `32 to 31` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#355` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#357` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#359` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#361` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#363` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#365` | `0 to 1` | Vectors of bytes are shifted by a function of their own, which does not ask the table |
| `internal/native/amd64/vector.go#366` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#368` | `0 to 1` | Vectors of bytes are shifted by a function of their own, which does not ask the table |
| `internal/native/amd64/vector.go#369` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#371` | `0 to 1` | Vectors of bytes are shifted by a function of their own, which does not ask the table |
| `internal/native/amd64/vector.go#372` | `0 to 1` | Vectors of 64 bits with a sign are shifted in a way of their own, which does not ask the table |
| `internal/native/amd64/vector.go#373` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#375` | `4 to 5` | The array has one more element, and no lane has its width |
| `internal/native/amd64/vector.go#421` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#423` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#425` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#552` | `4 to 5` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#816` | `16 to 15` | The sizes are powers of two |
| `internal/native/amd64/vector.go#832` | `16 to 15` | The sizes are powers of two |
| `internal/native/amd64/vector.go#844` | `the condition is true` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/vector.go#847` | `< to <=` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/vector.go#882` | `4 to 5` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#884` | `0 to 1` | Elements of 16 bits have returned before |
| `internal/native/amd64/vector.go#913` | `4 to 3` | The sizes of the elements are 1, 2, 4 and 8 bytes |
| `internal/native/amd64/vector.go#924` | `4 to 5` | Shuffle only asks whether the size is 8 |
| `internal/native/amd64/vector.go#925` | `4 to 3` | Shuffle only asks whether the size is 8 |
| `internal/native/amd64/vector.go#1013` | `0 to 1` | The elements of a part come from one half, or there are no instructions for it |
| `internal/native/amd64/vector.go#1029` | `the condition is true` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/vector.go#1032` | `< to <=` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/vector.go#1062` | `without the statement` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1063` | `32 to 33` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1064` | `32 to 31` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1131` | `without the statement` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1132` | `32 to 33` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1133` | `32 to 31` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1138` | `without the statement` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1139` | `32 to 33` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1140` | `32 to 31` | The constant vector before it leaves the length of 256 bits |
| `internal/native/amd64/vector.go#1146` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#1241` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/amd64/vector.go#1332` | `0 to 1` | The elements of a part that come from two halves have no instructions, whichever is the first |
| `internal/native/amd64/vector.go#1348` | `4 to 3` | The sizes of the elements are 1, 2, 4 and 8 bytes |
| `internal/native/amd64/vector.go#1355` | `0 to 1` | The four elements come from the same 64 bits, or there are no instructions for them |
| `internal/native/amd64/vector.go#1357` | `4 to 5` | The four elements come from the same 64 bits, or there are no instructions for them |
| `internal/native/amd64/vector.go#1388` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#1393` | `2 to 3` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#1407` | `- to +` | The first element of a half has a number that is a multiple of 8 |
| `internal/native/amd64/vector.go#1492` | `the condition is false` | The one call with two registers asks for the upper half, which PSHUFD has put into the first |
| `internal/native/amd64/vector.go#1494` | `without the statement` | The one call with two registers asks for the upper half, which PSHUFD has put into the first |
| `internal/native/amd64/vector.go#1532` | `< to <=` | The case before it has taken the sizes that are the same |
| `internal/native/amd64/vector.go#1539` | `32 to 33` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#1540` | `32 to 31` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#1544` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vector.go#1561` | `3 to 4` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#1564` | `3 to 4` | The array has one more element that nobody asks for |
| `internal/native/amd64/vector.go#1685` | `16 to 15` | The place before it ends at a multiple of 16 bytes, so 15 bytes with that alignment take as much room as 16 |
| `internal/native/amd64/vector.go#1702` | `without the statement` | The operand that was loaded or worked out last has 128 bits, and has set the length |
| `internal/native/amd64/vector.go#1704` | `16 to 15` | Every vector has 16 bytes or 32 |
| `internal/native/amd64/vex.go#121` | `the condition is true` | A symbol has no registers beside it, or in 32-bit code ones below 8, whose fourth bit is 0 |
| `internal/native/amd64/vex.go#124` | `< to <=` | A symbol has no registers beside it, or in 32-bit code ones below 8, whose fourth bit is 0 |
| `internal/native/amd64/vex.go#125` | `0 to 1` | A symbol has no registers beside it, or in 32-bit code ones below 8, whose fourth bit is 0 |
| `internal/native/native.go#6` | `0 to 1` | GOMAXPROCS(1) returns the same number; the compiler works on one processor from then on, and what it writes does not depend on that |
| `internal/native/native.go#12` | `0 to 1` | The generator writes no function there, only its buffer is used |
| `internal/native/native.go#135` | `returns zero values` | The values are the zero values already |
| `internal/native/native.go#141` | `without the statement` | The sections in front are only for an image, whose .text and .rodata start on a page |
| `internal/native/native.go#223` | `1 to 0` | Every type has an alignment of 1 or more |
| `internal/native/native.go#264` | `the condition is false` | A start value that is nil has nothing to write |
| `internal/native/native.go#266` | `without the statement` | A start value that is nil has nothing to write |
| `internal/native/object.go#7` | `the condition is false` | Without an entry the code that asks the processor is always the same, and it has no mistake |
| `internal/native/object.go#9` | `returns zero values` | Without an entry the code that asks the processor is always the same, and it has no mistake |
| `internal/native/object.go#101` | `the condition is true` | A symbol of no section has the number -1 in both, no offset and no size |
| `internal/native/unit.go#1` | `64 to 65` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#2` | `64 to 63` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#49` | `the condition is true` | The notes are only read with debug information |
| `internal/native/unit.go#79` | `== to !=` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#85` | `without the statement` | A generator that no unit waits for does nothing |
| `internal/native/unit.go#101` | `+ to -` | The size is only the room that the code starts with: it grows when it needs more |
| `internal/obj/coff.go#160` | `the condition is true` | A copy of the bytes is written in place of the bytes |
| `internal/obj/coff.go#163` | `> to >=` | A copy of the bytes is written in place of the bytes |
| `internal/obj/elf.go#54` | `the condition is true` | The places in a file only grow, so there are 0 or more bytes to add, and 0 bytes change nothing |
| `internal/obj/elf.go#57` | `> to >=` | When nothing is missing, 0 bytes are added |
| `internal/obj/elf.go#91` | `0 to 1` | The number of segments is 0 in an object file and 4 or 5 in an executable, never 1 |
| `internal/obj/exe.go#61` | `0 to 1` | A note of ELF has a head of 12 bytes: the notes of a program are never one byte long |
| `internal/obj/exe.go#89` | `0 to 1` | A note of ELF has a head of 12 bytes: the notes of a program are never one byte long |
| `internal/obj/pe_exe.go#15` | `0x0002 to 3` | The bit that it adds is set beside it, by `imageFileRelocsStripped` |
| `internal/obj/pe_exe.go#17` | `0x0020 to 33` | The bit that it adds is set beside it, by `imageFileRelocsStripped` |
| `internal/obj/pe_exe.go#72` | `0 to 1` | The size of the lists is only read when there is an import |
| `internal/obj/relocatable.go#12` | `1 to 2` | A name for a number that no section has: everything compares with the name |
| `check/c/calls.go#117` | `the condition is false` | the result was compared with the variable that it goes to, and that one with the same type of the lowered form |
| `check/c/calls.go#119` | `without the statement` | the result was compared with the variable that it goes to, and that one with the same type of the lowered form |
| `check/c/calls.go#130` | `8 to 7` | both sides are made of this one term, and a cast between two types of its size that asks for the highest bit is refused before (C11 6.3.1.3) |
| `check/c/calls.go#131` | `* to /` | both sides are made of this one term, and a cast between two types of its size that asks for the highest bit is refused before (C11 6.3.1.3) |
| `check/c/calls.go#252` | `the condition is true` | the reason is empty when the types fit, and to fail with an empty reason changes nothing |
| `check/c/calls.go#349` | `the condition is true` | the reason is empty when the types fit, and to fail with an empty reason changes nothing |
| `check/c/calls.go#364` | `the condition is true` | the reason is empty when the types fit, and to fail with an empty reason changes nothing |
| `check/c/compare.go#23` | `8 to 7` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes: 56 bits need the 8 as 64 do, and 28 the 4 as 32 do |
| `check/c/compare.go#33` | `8 to 7` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes: 56 bits need the 8 as 64 do, and 28 the 4 as 32 do |
| `check/c/compare.go#44` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#56` | `the condition is true` | list and run ask the same before each statement |
| `check/c/compare.go#168` | `without the statement` | the flag that has the label already stands behind this one: the next steps of the loop find it |
| `check/c/compare.go#232` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#263` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#310` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#311` | `1 to 2` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#312` | `1 to 0` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#328` | `without the statement` | what follows looks for a second mistake, and the first one stays |
| `check/c/compare.go#333` | `without the statement` | what follows looks for a second mistake, and the first one stays |
| `check/c/compare.go#385` | `< to <=` | two texts that are the same are one text |
| `check/c/compare.go#436` | `the condition is true` | the reason is empty when the types fit, and to fail with an empty reason changes nothing |
| `check/c/compare.go#473` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#478` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#479` | `2 to 3` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#480` | `2 to 1` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#493` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/compare.go#498` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/data.go#129` | `8 to 7` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes: 56 bits need the 8 as 64 do, and 28 the 4 as 32 do |
| `check/c/eval.go#8` | `0 to 1` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/c/eval.go#142` | `\|\| to &&` | a struct is in none of the other cases, and what stands behind them says the same of it |
| `check/c/eval.go#144` | `\|\| to &&` | a struct is in none of the other cases, and what stands behind them says the same of it |
| `check/c/eval.go#183` | `<= to <` | two types with a sign and one size are one type, which has its own case |
| `check/c/eval.go#208` | `returns zero values` | the types were compared before the values, so this is not the first mistake |
| `check/c/lex.go#31` | `4 to 3` | the last byte of a comment is a / |
| `check/c/lex.go#41` | `without the statement` | the next byte is the end of the line, which says that a line starts |
| `check/c/lex.go#43` | `1 to 0` | the loop takes the first character too: the case has asked that it is a letter or a digit |
| `check/c/lex.go#56` | `1 to 0` | the loop takes the first character too: the case has asked that it is a letter or a digit |
| `check/c/lex.go#142` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/c/lex.go#155` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/c/lex.go#158` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/c/lex.go#164` | `1 to 2` | a text that ends behind this byte has no quote at its end, and is no string in both |
| `check/c/lex.go#193` | `1 to 2` | a text that ends behind this byte has no quote at its end, and is no string in both |
| `check/c/lex.go#233` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/c/lex.go#240` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/c/parse.go#159` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#160` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#206` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#207` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#208` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#209` | `0 to 1` | the values stand beside an empty name, and no caller reads them then |
| `check/c/parse.go#343` | `returns zero values` | the values are the zero values already |
| `check/c/parse.go#570` | `64 to 65` | strconv takes every size but 32 for 64 |
| `check/c/parse.go#571` | `64 to 63` | strconv takes every size but 32 for 64 |
| `check/c/parts.go#23` | `1 to 2` | the text is compared without its lines |
| `check/c/parts.go#24` | `1 to 0` | the text is compared without its lines |
| `check/c/parts.go#26` | `the condition is false` | the texts are constants of this file, and lex takes all of them |
| `check/c/parts.go#28` | `without the statement` | the texts are constants of this file, and lex takes all of them |
| `check/c/parts.go#37` | `0 to 1` | a part of a text has more than one token |
| `check/c/parts.go#66` | `1 to 2` | the word stands once in the text |
| `check/c/parts.go#82` | `1 to 2` | the word stands once in the text |
| `check/c/parts.go#99` | `1 to 2` | the word stands once in the text |
| `check/c/parts.go#115` | `1 to 2` | the word stands once in the text |
| `check/c/parts.go#117` | `1 to 2` | the word stands once in the text |
| `check/c/parts.go#118` | `1 to 0` | the function is compared without its lines |
| `check/c/parts.go#125` | `the condition is false` | the text is a constant of this file, which the parser takes; without a function to call it stops in the body, which is then another one than that of any file |
| `check/c/parts.go#127` | `\|\| to &&` | the text is a constant of this file, which the parser takes; without a function to call it stops in the body, which is then another one than that of any file |
| `check/c/parts.go#162` | `\|\| to &&` | two expressions with one operation have the same parts |
| `check/c/program.go#29` | `< to <=` | a text that has all of the head has it in front, and is not asked here |
| `check/c/program.go#103` | `< to <=` | with another number of parameters the two are not the same already |
| `check/c/program.go#197` | `0 to 1` | the number tells reads apart that stand between writes, and each side of a start value has none |
| `check/c/program.go#202` | `returns zero values` | the values are the zero values already |
| `check/c/syntax.go#13` | `< to <=` | the kind with the number of the length is that of an address, which has the first case |
| `check/c/types.go#102` | `returns zero values` | the value stands beside a false, and no caller reads it then |
| `check/faults/faults.go#9` | `the condition is false` | add asks the same before it hands out a fault |
| `check/faults/faults.go#49` | `> to >=` | a call by a register has no number, and to move a number of no bytes changes nothing |
| `check/faults/faults.go#107` | `8 to 7` | no bit of the list is 7 |
| `check/faults/faults.go#114` | `8 to 7` | no bit of the list is 7 |
| `check/faults/faults.go#182` | `4 to 5` | the lowest bit is shifted out |
| `check/faults/faults.go#275` | `> to >=` | to move a number of no bytes changes nothing |
| `check/faults/faults.go#285` | `== to !=` | an instruction with a place in memory and no number at its end has another operand, which is a register |
| `check/lowered/read.go#57` | `without the statement` | every loop of the reader asks for the mistake itself or goes on in the line, so each one ends without this too |
| `check/lowered/read.go#109` | `the condition is false` | behind a mistake the rest of the line is empty, and so is the word |
| `check/lowered/read.go#137` | `the condition is false` | behind a mistake the rest of the line is empty, so this finds no text, and the first mistake stays |
| `check/lowered/read.go#139` | `the condition is true` | a text that is not found is empty, and Unquote gives an error for it as well |
| `check/lowered/read.go#166` | `\|\| to &&` | word takes no sign, so n is not below 0, and what ParseInt gives with an error is never the word itself |
| `check/lowered/read.go#181` | `0 to 1` | the mistake is kept, and nobody uses the number behind one |
| `check/lowered/read.go#201` | `0 to 1` | the mistake is kept, and nobody uses the number behind one |
| `check/lowered/read.go#205` | `returns zero values` | the values are the zero values already |
| `check/lowered/read.go#387` | `returns zero values` | a struct is not found only when its name has a mistake in it, and heads ends with that mistake whatever the number is |
| `check/lowered/read.go#521` | `0 to 1` | every kind of list sets the number, and behind a mistake nobody asks for it |
| `check/lowered/read.go#563` | `the condition is false` | what follows compares the value with its place, which it can behind a mistake too, and the first mistake stays |
| `check/lowered/read.go#565` | `returns zero values` | the mistake is kept, and nobody uses the value behind one |
| `check/lowered/read.go#679` | `the condition is false` | what follows looks for the end of the function, which it finds or not, and heads ends with the first mistake |
| `check/lowered/read.go#681` | `returns zero values` | the mistake is kept, and heads ends with it whatever the number is |
| `check/lowered/read.go#689` | `returns zero values` | the mistake is kept, and heads ends with it whatever the number is |
| `check/lowered/read.go#712` | `returns zero values` | the mistake is kept, and heads ends with it whatever the number is |
| `check/lowered/read.go#738` | `the condition is false` | the reader goes on to the end of the function, and heads ends with the first mistake |
| `check/lowered/read.go#740` | `returns zero values` | the mistake is kept, and heads ends with it whatever the number is |
| `check/lowered/read.go#749` | `returns zero values` | the mistake is kept, and heads ends with it whatever the number is |
| `check/lowered/read.go#751` | `without the statement` | r.i stands at the end of the line that is open, so the line ends there too, and the next one is opened by its number |
| `check/lowered/read.go#763` | `the condition is false` | what follows gives the variable a name or finds a second mistake, and the first one stays |
| `check/lowered/read.go#800` | `returns zero values` | behind a mistake nobody reads the statements |
| `check/lowered/read.go#872` | `without the statement` | Assign is the zero value |
| `check/lowered/read.go#885` | `the condition is false` | the file has a mistake already: the first one stays, nothing more is taken from the line, and no caller sees the statement |
| `check/lowered/read.go#974` | `the condition is false` | the name behind a mistake is empty: what follows finds no type or the one with an empty name, and nobody uses it |
| `check/lowered/read.go#1028` | `the condition is true` | behind a mistake nothing is taken, and the loop ends with its default |
| `check/lowered/read.go#1034` | `the condition is false` | what follows makes a place or finds a second mistake, and the first one stays |
| `check/lowered/read.go#1049` | `1 to 2` | every number below 0 says that there is none |
| `check/lowered/read.go#1055` | `the condition is false` | what follows makes a field or finds a second mistake, and the first one stays |
| `check/lowered/read.go#1093` | `the condition is false` | behind a mistake the line is at its end, where the next lines give the same value and the first mistake stays |
| `check/lowered/read.go#1108` | `the condition is false` | what follows makes a value or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1126` | `the condition is false` | what follows makes a value or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1142` | `the condition is false` | what follows makes a value or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1160` | `the condition is false` | what follows makes a value or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1206` | `the condition is false` | what follows makes a value or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1302` | `the condition is false` | what follows reads a number or finds a second mistake, the first one stays, and nobody uses the value |
| `check/lowered/read.go#1306` | `64 to 65` | ParseFloat takes every size but 32 for 64 |
| `check/lowered/read.go#1307` | `64 to 63` | ParseFloat takes every size but 32 for 64 |
| `check/lowered/write.go#389` | `1 to 2` | every precision below 0 asks for the shortest text |
| `check/meaning/meaning.go#23` | `returns zero values` | the name that is missing is reported, and nobody asks for the value |
| `check/meaning/meaning.go#24` | `0 to 1` | the name that is missing is reported, and nobody asks for the value |
| `check/meaning/meaning.go#94` | `32 to 31` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 31 bits need the 4 as 32 do |
| `check/native/atomic.go#91` | `\|\| to &&` | every other atomic instruction has no expected value, so the last question finds it |
| `check/native/block.go#6` | `the condition is true` | exec asks the same before each instruction, and an instruction ends one stage at most |
| `check/native/block.go#9` | `< to <=` | exec asks the same before each instruction, and an instruction ends one stage at most |
| `check/native/block.go#18` | `returns zero values` | the second value is asked for only when the first one is a place of the frame |
| `check/native/block.go#19` | `0 to 1` | the second value is asked for only when the first one is a place of the frame |
| `check/native/block.go#31` | `returns zero values` | the second value is asked for only when the first one is a place of the frame |
| `check/native/block.go#37` | `0 to 1` | no word of the frame ends one byte above the frame pointer, so nothing is found there |
| `check/native/block.go#54` | `returns zero values` | the second value is asked for only when the first one is a place of the frame |
| `check/native/block.go#118` | `returns zero values` | a mistake was found before: the verdict stands, and nobody asks for the value |
| `check/native/block.go#301` | `< to <=` | two texts that are the same are one text |
| `check/native/block.go#322` | `8 to 9` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/native/block.go#323` | `8 to 7` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/native/block.go#327` | `40 to 41` | how many instructions are looked at before the code is said to go round: each number above the longest way through a statement says the same |
| `check/native/block.go#328` | `40 to 39` | how many instructions are looked at before the code is said to go round: each number above the longest way through a statement says the same |
| `check/native/block.go#377` | `without the statement` | decode has asked the same of every jump of the function before |
| `check/native/block.go#462` | `the condition is true` | a call whose result nobody wants is the last thing of its statement, and nobody asks for the register behind it |
| `check/native/block.go#491` | `1 to 2` | every number that is not below 0 says that the word is no address of a place |
| `check/native/block.go#492` | `1 to 0` | every number that is not below 0 says that the word is no address of a place |
| `check/native/block.go#518` | `16 to 17` | an alignment is a power of two |
| `check/native/block.go#525` | `< to <=` | an address of a place of the code is below 0, and 1 stands for none |
| `check/native/block.go#526` | `0 to 1` | an address of a place of the code is below 0, and 1 stands for none |
| `check/native/block.go#555` | `< to <=` | the first one of the list is what the caller left, which no argument is |
| `check/native/block.go#556` | `0 to 1` | the first one of the list is what the caller left, which no argument is |
| `check/native/block.go#609` | `the condition is true` | the number of another term is a small one, and no function lies there |
| `check/native/block.go#618` | `1 to 2` | the places of the function are below 0 and those of the caller are not, so any number that is not below 0 keeps them apart |
| `check/native/block.go#619` | `1 to 0` | the places of the function are below 0 and those of the caller are not, so any number that is not below 0 keeps them apart |
| `check/native/block.go#620` | `<< to >>` | the places of the function are below 0 and those of the caller are not, so any number that is not below 0 keeps them apart |
| `check/native/block.go#621` | `40 to 41` | the places of the function are below 0 and those of the caller are not, so any number that is not below 0 keeps them apart |
| `check/native/block.go#622` | `40 to 39` | the places of the function are below 0 and those of the caller are not, so any number that is not below 0 keeps them apart |
| `check/native/compare.go#24` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/native/compare.go#147` | `8 to 9` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/native/compare.go#148` | `8 to 7` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/native/compare.go#151` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#154` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#156` | `1 to 2` | no value of the lowered form has a flag of the caller in it, and no width makes a number of one, so code that uses one is refused with each |
| `check/native/compare.go#157` | `1 to 0` | no value of the lowered form has a flag of the caller in it, and no width makes a number of one, so code that uses one is refused with each |
| `check/native/compare.go#161` | `1 to 2` | a function of two instructions has no start in either form of the frame |
| `check/native/compare.go#202` | `64 to 65` | every address has the same width there, and one above 64 bits says no more than 64 |
| `check/native/compare.go#203` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#205` | `64 to 65` | every address has the same width there, and one above 64 bits says no more than 64 |
| `check/native/compare.go#206` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#256` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#273` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/compare.go#286` | `the condition is true` | the place of any other word is a parameter, which is read from the memory of the frame and never from this list |
| `check/native/compare.go#288` | `< to >=` | the place of any other word is a parameter, which is read from the memory of the frame and never from this list |
| `check/native/compare.go#289` | `< to <=` | the place of any other word is a parameter, which is read from the memory of the frame and never from this list |
| `check/native/compare.go#290` | `0 to 1` | the place of any other word is a parameter, which is read from the memory of the frame and never from this list |
| `check/native/compare.go#298` | `< to <=` | the word for the result stands behind the first parameter, so it is the last one that this takes |
| `check/native/compare.go#299` | `0 to 1` | the word for the result stands behind the first parameter, so it is the last one that this takes |
| `check/native/compare.go#333` | `0 to 1` | the number tells reads apart that stand between writes; both sides start with the same one |
| `check/native/compare.go#423` | `64 to 63` | the rules of the terms ask only whether a value fits into 1, 2, 4 or 8 bytes, and 63 bits need the 8 as 64 do |
| `check/native/data.go#83` | `0 to 1` | the size is of the elements of an array; a struct takes its places from its fields |
| `check/native/data.go#117` | `8 to 9` | a value has 8 bytes at most, and the ninth is copied nowhere |
| `check/native/features.go#2` | `the condition is false` | the text is a constant of the validator, and every line of it is read without an error: nothing comes to the panic |
| `check/native/features.go#4` | `without the statement` | the text is a constant of the validator, and every line of it is read without an error: nothing comes to the panic |
| `check/native/file.go#2` | `64 to 63` | byte 63 is the upper half of the number of the section with the names, which is 0 for every file with fewer than 256 sections |
| `check/native/file.go#292` | `> to >=` | a section that lies there has bytes, and the next question finds that none are left for it |
| `check/native/file.go#330` | `0 to 1` | the first part is the head, which starts at byte 0 |
| `check/native/file.go#337` | `< to <=` | the reader takes only tables and sections that end inside of the file, so the last part starts at its length |
| `check/native/flow.go#182` | `&& to \|\|` | two ways that chose the same before part at one jump, so the condition is one and the ways are its two |
| `check/native/frame.go#32` | `1 to 2` | every number below 0 says that the word is not on the stack |
| `check/native/frame.go#87` | `>= to >` | no word stands in front of the one of the first parameter, and this one has bytes, so nothing lies there without any |
| `check/native/frame.go#88` | `0 to 1` | no word stands in front of the one of the first parameter, and this one has bytes, so nothing lies there without any |
| `check/native/frame.go#95` | `8 to 7` | the place is rounded up to 8 bytes |
| `check/native/frame.go#103` | `&& to \|\|` | the place of a struct is the one of its copy, which is worked out behind this, and the result is a struct |
| `check/native/frame.go#121` | `>= to >` | what lies at the frame pointer or above it lies over the words of the caller, which is found below |
| `check/native/frame.go#122` | `0 to 1` | what lies at the frame pointer or above it lies over the words of the caller, which is found below |
| `check/native/frame.go#131` | `the condition is true` | every caller asks for a place with bytes |
| `check/native/frame.go#134` | `> to >=` | every caller asks for a place with bytes |
| `check/native/frame.go#135` | `0 to 1` | every caller asks for a place with bytes |
| `check/native/frame.go#172` | `16 to 17` | an alignment is a power of two |
| `check/native/link.go#6` | `1 to 2` | where the parts of an object file lie in memory is the validator's own choice: a part with an alignment of 1 may lie at a multiple of 2 |
| `check/native/link.go#19` | `64 to 63` | where the parts of an object file lie in memory is the validator's own choice: 63 bytes between two of them keep them apart as 64 do |
| `check/native/link.go#37` | `16 to 15` | where the parts of an object file lie in memory is the validator's own choice: a name that the file only uses gets a place of 15 bytes, and the next one starts at a multiple of 16 all the same |
| `check/native/report.go#18` | `0 to 1` | how many functions are compared side by side changes nothing of the report |
| `check/testbuild/elf.go#27` | `without the statement` | only the line that a failure of a test names changes |
| `check/testbuild/elf.go#44` | `> to >=` | to write no bytes changes nothing |
| `check/testbuild/objdump.go#20` | `0o644 to 421` | the file stays readable for its owner, who is the one that uses it |
| `check/testbuild/objdump.go#21` | `0o644 to 419` | the file stays readable for its owner, who is the one that uses it |
| `check/testbuild/testbuild.go#20` | `0o755 to 494` | the script stays readable and runnable for its owner, who is the one that uses it |
| `check/testbuild/testbuild.go#21` | `0o755 to 492` | the script stays readable and runnable for its owner, who is the one that uses it |
| `check/testbuild/testbuild.go#39` | `\|\| to &&` | where the tests run both are false; only a machine of another kind tells them apart |
| `check/testbuild/testbuild.go#41` | `without the statement` | the tests run on linux/amd64, where the test is not skipped |
| `check/testbuild/testbuild.go#84` | `without the statement` | only the line that a failure of a test names changes |
| `check/x86/decode.go#32` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#81` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#98` | `8 to 9` | nobody asks for the size of an address in the code |
| `check/x86/decode.go#99` | `8 to 7` | nobody asks for the size of an address in the code |
| `check/x86/decode.go#102` | `returns zero values` | the values are the zero values already |
| `check/x86/decode.go#103` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#156` | `returns zero values` | the values are the zero values already |
| `check/x86/decode.go#157` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#168` | `returns zero values` | the values are the zero values already |
| `check/x86/decode.go#169` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#170` | `3 to 4` | the number is below 3 there |
| `check/x86/decode.go#206` | `returns zero values` | the values are the zero values already |
| `check/x86/decode.go#207` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `check/x86/decode.go#222` | `the condition is true` | every caller has asked for a register before |
| `check/x86/decode.go#228` | `the condition is false` | a byte that is not there is 0, which starts no instruction of the shapes |
| `check/x86/decode.go#259` | `the condition is false` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#260` | `\|\| to &&` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#261` | `& to \|` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#262` | `0xf0 to 241` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#265` | `0x40 to 65` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#266` | `0x40 to 63` | for 0 and for the bytes 40 to 4f no instruction of the shapes is found either |
| `check/x86/decode.go#277` | `the condition is false` | a byte that is not there is 0, and 0f 00 is no instruction of the shapes |
| `check/x86/decode.go#352` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#353` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#453` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#454` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#460` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#461` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#601` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#602` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#615` | `16 to 17` | the number that is asked for is below 16 |
| `check/x86/decode.go#632` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#633` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#704` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#705` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#757` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#758` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#800` | `returns zero values` | the numbers are none of an instruction for floats, so the next question refuses them |
| `check/x86/decode.go#900` | `8 to 9` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#901` | `8 to 7` | the operand is one that is only read, all 64 bits of it: nobody asks for its size but its name, which is the same for every size but 1, 2 and 4 |
| `check/x86/decode.go#923` | `>= to >` | the list has no instruction for 0f 50 |
| `check/x86/decode.go#924` | `0x50 to 81` | the list has no instruction for 0f 50 |
| `check/x86/decode.go#930` | `0x60 to 95` | the list has no instruction for 0f 5f |
| `check/x86/inst.go#14` | `8 to 9` | a size that the list does not have has no letter either |
| `check/x86/inst.go#15` | `8 to 7` | a size that the list does not have has no letter either |
| `check/x86/inst.go#104` | `8 to 9` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/inst.go#105` | `8 to 7` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/inst.go#117` | `8 to 9` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/inst.go#118` | `8 to 7` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/inst.go#127` | `8 to 9` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/inst.go#128` | `8 to 7` | every size but 1, 2 and 4 gives the name of all 64 bits |
| `check/x86/model.go#285` | `without the statement` | the model has every instruction that the decoder gives |
| `check/x86/term.go#31` | `0 to 1` | the number for nothing: an operation has nothing at the same place each time, so no two terms are taken for one |
| `check/x86/term.go#42` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#45` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#51` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#91` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#92` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#108` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#109` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#127` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#128` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#136` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#144` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#145` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#153` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#161` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#248` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#249` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#265` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#266` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#304` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#305` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#310` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#311` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#330` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#331` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#336` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#379` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#417` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#448` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#460` | `the condition is false` | two values that are the same are taken apart and put together to the same term |
| `check/x86/term.go#493` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#494` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#540` | `> to >=` | two terms with one number are one term, which has its answer before |
| `check/x86/term.go#574` | `< to <=` | two numbers that are the same have the first case |
| `check/x86/term.go#577` | `< to <=` | two numbers that are the same have the first case |
| `check/x86/term.go#580` | `< to <=` | two numbers that are the same have the first case |
| `check/x86/term.go#583` | `< to <=` | two numbers that are the same have the first case |
| `check/x86/term.go#588` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#600` | `8 to 9` | a term has 64 bits at most |
| `check/x86/term.go#604` | `without the statement` | it is asked for with 8 bytes alone, and a term has 64 bits at most |
| `check/x86/term.go#605` | `8 to 9` | it is asked for with 8 bytes alone, and a term has 64 bits at most |
| `check/x86/term.go#610` | `8 to 9` | a term has 64 bits at most |
| `check/x86/term.go#618` | `0 to 1` | every term of this operation has the same number there, and nobody asks for it |
| `check/x86/term.go#634` | `0 to 1` | the number for nothing: an operation has nothing at the same place each time, so no two terms are taken for one |
| `check/x86/term.go#643` | `0 to 1` | the address is one of what is read from memory, and nobody asks for it here |
| `check/x86/term.go#661` | `the condition is true` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#664` | `> to >=` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#666` | `&& to \|\|` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#668` | `< to <=` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#669` | `8 to 9` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#670` | `8 to 7` | an operation without a size does not ask for the mask, and 1<<64 - 1 is the mask for 8 bytes in Go |
| `check/x86/term.go#808` | `the condition is false` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#810` | `>= to >` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#811` | `1 to 2` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#814` | `63 to 64` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#816` | `&& to \|\|` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#818` | `< to <=` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#819` | `1 to 2` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#822` | `63 to 64` | Go converts with the instruction that this is the model of, so what does not fit gives the same number on x86-64 |
| `check/x86/term.go#835` | `< to <=` | two numbers that are the same have the first case |
| `check/x86/term.go#838` | `> to >=` | two numbers that are the same have the first case |
