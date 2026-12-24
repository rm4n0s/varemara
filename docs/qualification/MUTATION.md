# Mutants of the backends

What the tests notice of the changes that `cmd/mutants` makes in the Go code of a backend, one at a time (SPEC §22.7): a comparison by its opposite and by its neighbour, an operator by another one, a number by the one above and below it, a condition by `true` and `false`, a `return` by one of zero values, a statement taken out. A change that does not build is not counted. `scripts/mutants.sh <package>` runs them; the tests of a change are those of the package, and then the thirty test programs of `cmd/mutants/programs.txt`, natively, or for the C backend through gcc, also as strict C and in the checked mode.

A mutant that is alive says that no test looks at that place. It does not say that the place is wrong, and a share of killed ones says nothing about mistakes that are of another kind than these changes.

## Results

`scripts/mutants.sh <package> -record` writes a row. The share is the killed ones of those that are not taken out of the count, and the script ends with 1 below the floor.

| Package | Floor | Commit | Date | Mutants | Killed | Alive | The same program |
|---|---|---|---|---|---|---|---|
| `internal/asm` | 90% | 914b3a72 | 2026-12-24 | 878 | 856 | 0 | 22 |
| `internal/obj` | 90% | 914b3a72 | 2026-12-24 | 1219 | 1213 | 0 | 6 |
| `internal/cgen` | 90% | 914b3a72 | 2026-12-24 | 3019 | 2897 | 0 | 122 |
| `internal/native` | 90% | 914b3a72 | 2026-12-24 | 10854 | 10499 | 0 | 355 |

## Taken out of the count

A change that nothing a program does can show, with the reason, as a person has found it. The number is the place of the change among those of its file (`go run ./cmd/mutants -list <package>`), so it holds for the file as it is: the tool fails when the number names another change, and `scripts/renumber-mutants.py` writes the new numbers after an edit.

| Mutant | Change | Reason |
|---|---|---|
| `internal/asm/asm.go#1` | `1 to 2` | a name for a number that no section has: everything compares with the name |
| `internal/asm/asm.go#7` | `30 to 29` | `Assemble` alone uses it, and a test would need a section of half a gigabyte; the limit itself is tested through `assembleWithin` |
| `internal/asm/asm.go#77` | `1 to 2` | the number is only asked for being below 0, until the symbol has one |
| `internal/asm/asm.go#99` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#105` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#109` | `1 to 2` | the number is only asked for being below 0, until the symbol has one |
| `internal/asm/asm.go#116` | `the condition is true` | a label of .bss is bound in a buffer that has no instructions: nothing jumps to it there |
| `internal/asm/asm.go#230` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#254` | `1 to 2` | the number of bytes is above the limit in both, so `room` refuses it |
| `internal/asm/asm.go#300` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#307` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/asm.go#334` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#340` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#343` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/asm.go#352` | `without the statement` | there is a diagnostic already, so the bytes that follow are thrown away |
| `internal/asm/parse.go#13` | `the condition is true` | after the end of a line the parser reads no other token of it |
| `internal/asm/parse.go#183` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/parse.go#188` | `0 to 1` | the value stands beside a false, and no caller reads it then |
| `internal/asm/parse.go#247` | `0 to 1` | the distance is written before the operand is returned |
| `internal/asm/parse.go#288` | `returns zero values` | the values are the zero values already |
| `internal/asm/parse.go#354` | `returns zero values` | the values are the zero values already |
| `internal/asm/parse.go#357` | `returns zero values` | the values are the zero values already |
| `internal/cgen/asan.go#66` | `2 to 3` | Each entry of the table has two texts and nobody asks for a third one |
| `internal/cgen/cgen.go#43` | `the condition is true` | Every line that linef writes stands in the body of a function, where g.locals is set |
| `internal/cgen/cgen.go#57` | `the condition is true` | A line that only opens or closes a block has no expression, so no excuse waits for it and excuses returns nothing |
| `internal/cgen/cgen.go#113` | `the condition is true` | visitPointee passes over a type that is nil |
| `internal/cgen/cgen.go#127` | `the condition is true` | A struct does not hold itself by value, so the visit of its fields never puts it into the order |
| `internal/cgen/cgen.go#149` | `the condition is true` | visitType does nothing for a type that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#159` | `the condition is true` | visitStore does nothing for a place that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#165` | `the condition is true` | visitStore does nothing for a place that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#173` | `the condition is true` | visitExpr does nothing for an expression that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#182` | `the condition is true` | visitExpr does nothing for an expression that is nil: no case of the switch is it |
| `internal/cgen/cgen.go#508` | `the condition is false` | Strict C has no variable without a size, and a part without one is passed over before its value is written |
| `internal/cgen/cgen.go#510` | `returns zero values` | Strict C has no variable without a size, and a part without one is passed over before its value is written |
| `internal/cgen/cgen.go#529` | `the condition is true` | The start value of a part that is an address belongs to a pointer: the lowering gives no other type one |
| `internal/cgen/cgen.go#544` | `returns zero values` | Each kind of start value has a case of the switch, which returns |
| `internal/cgen/cgen.go#545` | `the condition is true` | A list has no more values than the struct has fields |
| `internal/cgen/cgen.go#548` | `< to <=` | A list has no more values than the struct has fields |
| `internal/cgen/cgen.go#565` | `the condition is false` | In strict C a part without a size is passed over before anybody asks for its zero value |
| `internal/cgen/cgen.go#567` | `returns zero values` | In strict C a part without a size is passed over before anybody asks for its zero value |
| `internal/cgen/cgen.go#571` | `returns zero values` | A part of a start value always has a type |
| `internal/cgen/checked.go#15` | `returns zero values` | What is written for a construct without a shape is thrown away: Generate fails |
| `internal/cgen/checked.go#223` | `the condition is true` | The name comes after those of the parameters and the variables, and a function without a result writes it nowhere |
| `internal/cgen/checked.go#230` | `0 to 1` | The name of the file is empty then, so the directive is written whatever the line was |
| `internal/cgen/checked.go#253` | `without the statement` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/checked.go#254` | `0 to 1` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/checked.go#256` | `without the statement` | Nothing asks for the variables between two functions, and each one makes the map anew |
| `internal/cgen/checked.go#350` | `the condition is true` | No declaration of C has an empty name, so foreignCall gives back the arguments and the result of the function as they are |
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
| `internal/cgen/expr.go#350` | `returns zero values` | Each operation on two values that has no case of its own is in the table cOps |
| `internal/cgen/func.go#50` | `the condition is true` | Only strict C and the checked mode fill g.externs: outside of them it is empty |
| `internal/cgen/func.go#62` | `0 to 1` | The name of the file is empty then, so the directive is written whatever the line was |
| `internal/cgen/func.go#102` | `without the statement` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/func.go#103` | `0 to 1` | Nothing asks for the depth between two functions, and each one sets it to 1 |
| `internal/cgen/func.go#147` | `the condition is true` | Without a place there is nothing to look at: the function for places does nothing with nil |
| `internal/cgen/func.go#155` | `the condition is true` | Without a number there is nothing to look at: the function for values does nothing with nil |
| `internal/cgen/func.go#207` | `without the statement` | A line of C is written between two directives, so the number is above 0 at the next one in any case |
| `internal/cgen/func.go#208` | `0 to 1` | A line of C is written between two directives, so the number is above 0 at the next one in any case |
| `internal/cgen/func.go#332` | `the condition is false` | No panic has more than the three values that the runtime takes |
| `internal/cgen/func.go#334` | `>= to >` | No panic has more than the three values that the runtime takes |
| `internal/cgen/func.go#335` | `without the statement` | No panic has more than the three values that the runtime takes |
| `internal/cgen/reflectcall.go#2` | `returns zero values` | The value is the zero value already |
| `internal/cgen/reflectcall.go#9` | `returns zero values` | The value is the zero value already |
| `internal/cgen/reflectcall.go#27` | `the condition is false` | The C for gcc and clang has no usage, and the linkage is empty without one |
| `internal/cgen/strict_arith.go#80` | `64 to 63` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#106` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#166` | `32 to 31` | There is no number of 31 bits |
| `internal/cgen/strict_arith.go#214` | `32 to 31` | There is no number of 31 bits |
| `internal/cgen/strict_arith.go#271` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#306` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_arith.go#318` | `32 to 31` | An integer has 8, 16, 32 or 64 bits |
| `internal/cgen/strict_flow.go#11` | `without the statement` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#13` | `1 to 2` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#19` | `&& to \|\|` | Every value without a size is written the same, so two returns of one do not differ |
| `internal/cgen/strict_flow.go#27` | `1 to 0` | The first return is compared with itself besides |
| `internal/cgen/strict_flow.go#49` | `without the statement` | The list of the function that is not changed keeps its length, and nobody reads what stands behind it |
| `internal/cgen/strict_flow.go#93` | `0 to 1` | Nothing lies between place 1 and place 0 either |
| `internal/cgen/strict_flow.go#97` | `the condition is false` | The way for several returns writes the same C for one that stands at the end |
| `internal/cgen/strict_flow.go#180` | `1 to 2` | C writes true for every number but 0 |
| `internal/cgen/strict_flow.go#190` | `the condition is true` | The one operation on a truth value with one side is Not |
| `internal/cgen/strict_flow.go#193` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#194` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#198` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#199` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_flow.go#224` | `0 to 1` | What every return has is the same for each of them, so any of them can be the one that is compared |
| `internal/cgen/strict_flow.go#281` | `returns zero values` | Returns without a value are the same, and then nobody asks whether they are settled |
| `internal/cgen/strict_flow.go#288` | `\|\| to &&` | The returns of a function have all a value or none, and a field is there in both nodes or in none |
| `internal/cgen/strict_flow.go#289` | `returns zero values` | Two returns without a value do not count as the same then, but as settled, which shares their end all the same |
| `internal/cgen/strict_flow.go#290` | `== to !=` | Two returns without a value do not count as the same then, but as settled, which shares their end all the same |
| `internal/cgen/strict_flow.go#304` | `the condition is false` | What stands behind a nil is no value, and the first question of the function answers for that |
| `internal/cgen/strict_flow.go#305` | `\|\| to &&` | What stands behind a nil is no value, and the first question of the function answers for that |
| `internal/cgen/strict_flow.go#308` | `the condition is true` | Every field of the lowered form is exported, so its value can always be asked for |
| `internal/cgen/strict_names.go#1` | `the condition is true` | Only strict C and the checked mode look at the names |
| `internal/cgen/strict_names.go#31` | `returns zero values` | The value is the zero value already |
| `internal/cgen/strict_names.go#46` | `without the statement` | The comment that is left stands without a function, and the next condition takes it out |
| `internal/cgen/strict_names.go#101` | `++ to --` | The number is only compared with 0 |
| `internal/cgen/strict_names.go#129` | `without the statement` | The start of a thread is no function of the program and has no names of its own |
| `internal/cgen/strict_names.go#133` | `without the statement` | The mark for a read is no name that anybody asks for |
| `internal/cgen/strict_names.go#142` | `without the statement` | The mark for a check was noted for the file already, and has no names of its own |
| `internal/cgen/strict_never.go#3` | `the condition is true` | The list is worked out once more, with the same result |
| `internal/cgen/strict_never.go#40` | `without the statement` | Nobody asks about a label outside of its own statement |
| `internal/cgen/strict_never.go#43` | `without the statement` | A label belongs to one statement, so nobody asks for it behind that one |
| `internal/cgen/strict_plain.go#2` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/cgen/strict_plain.go#3` | `0 to 1` | The rules that are asked for here have no constant |
| `internal/cgen/strict_plain.go#27` | `the condition is false` | The one that writes a call looks at the size of what it returns itself |
| `internal/cgen/strict_plain.go#28` | `without the statement` | The one that writes a call looks at the size of what it returns itself |
| `internal/cgen/strict_plain.go#31` | `the condition is true` | A place that is nil stays nil |
| `internal/cgen/strict_plain.go#124` | `0 to 1` | The rule asks for the size alone, which is the other number |
| `internal/cgen/strict_plain.go#134` | `1 to 2` | C writes true for every number but 0 |
| `internal/cgen/strict_plain.go#141` | `the condition is false` | The rules that are asked then hold for comparisons alone |
| `internal/cgen/strict_plain.go#145` | `the condition is false` | The rule is not there when the table is off, and then no other one is |
| `internal/cgen/strict_plain.go#148` | `0 to 1` | The rules that are asked for here have one constant and no size |
| `internal/cgen/strict_plain.go#165` | `0 to 1` | The rule has no constant, and does not look at it |
| `internal/cgen/strict_plain.go#202` | `without the statement` | The body is worked out once more, with the same result |
| `internal/cgen/strict_plain.go#209` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#211` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#225` | `1 to 0` | Every alignment is at least 1 |
| `internal/cgen/strict_plain.go#399` | `the condition is false` | Every function that is called has a declaration, and its own one has its own types, so nothing is converted |
| `internal/cgen/strict_plain.go#401` | `\|\| to &&` | Every function that is called has a declaration, and its own one has its own types, so nothing is converted |
| `internal/cgen/strict_plain.go#540` | `the condition is true` | A function without one of the two gets its own name afterwards |
| `internal/cgen/strict_plain.go#559` | `the condition is false` | The variable gets its own name afterwards, and nobody asks for the name that is empty |
| `internal/cgen/strict_plain.go#561` | `without the statement` | The variable gets its own name afterwards, and nobody asks for the name that is empty |
| `internal/cgen/strict_plain.go#563` | `the condition is true` | One declaration of the constant is written either way |
| `internal/cgen/strict_types.go#34` | `the condition is true` | A struct that is no slice has its name already, which viewName returns |
| `internal/cgen/strict_types.go#71` | `the condition is false` | An empty list writes nothing either |
| `internal/cgen/types.go#38` | `the condition is false` | The type that is nil is written void, so the pointer comes out the same |
| `internal/cgen/types.go#55` | `returns zero values` | Every kind of type has a case before it |
| `internal/cgen/vector.go#17` | `0 to 1` | A struct with something beside the vector has more than 32 bytes, which the last line asks |
| `internal/cgen/vector.go#241` | `returns zero values` | Every operation on vectors has a case before it |
| `internal/cgen/vector.go#250` | `the condition is false` | Storage, the only caller, does not ask for a function of strict C |
| `internal/native/amd64/checked.go#8` | `without the statement` | The first try writes the whole function, so every label has its place and no jump waits |
| `internal/native/amd64/checked.go#12` | `the condition is false` | The checked mode gives every label that it makes a place, so FinishLabels has no error for it |
| `internal/native/amd64/checked.go#14` | `returns zero values` | The checked mode gives every label that it makes a place, so FinishLabels has no error for it |
| `internal/native/amd64/checked.go#29` | `0 to 1` | The place of the address for a result is set before it is read |
| `internal/native/amd64/checked.go#46` | `8 to 7` | The place gets a whole number of 8 bytes, so 7 take as much room as 8 |
| `internal/native/amd64/checked.go#90` | `16 to 17` | An alignment is a power of two: 16 or 32 |
| `internal/native/amd64/checked.go#97` | `1 to 0` | Every type has an alignment of 1 or more |
| `internal/native/amd64/checked.go#99` | `8 to 7` | The place gets a whole number of 8 bytes, so 7 take as much room as 8 |
| `internal/native/amd64/checked.go#131` | `1 to 2` | Only words of 8 bytes stand before it in the frame, so an alignment of 2 changes nothing |
| `internal/native/amd64/checked.go#667` | `the condition is true` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#670` | `< to <=` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#671` | `64 to 65` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#672` | `64 to 63` | For 64 bits the number is 0 less 1 in Go too, which is the same as before, and 32 is the next smaller width |
| `internal/native/amd64/checked.go#680` | `the condition is true` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#683` | `< to <=` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#684` | `64 to 65` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/checked.go#685` | `64 to 63` | For 64 bits the limit is 2^63 or 2^64, and a float64 has no number that is 1 below it: it stays; 32 is the next smaller width |
| `internal/native/amd64/code32.go#33` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#55` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#100` | `\| to &` | opA does not look at the two flags |
| `internal/native/amd64/code32.go#102` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#123` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#174` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/code32.go#194` | `0 to 1` | The number of bytes behind the operand moves an address that is relative to the instruction, which 32-bit code does not have |
| `internal/native/amd64/code32.go#195` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/enc.go#31` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#32` | `0 to 1` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#36` | `1 to 2` | The place is only asked for being below 0, until the label has one |
| `internal/native/amd64/enc.go#67` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#68` | `-- to ++` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#72` | `without the statement` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#73` | `0 to 1` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#74` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#77` | `> to >=` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#128` | `the condition is true` | The number only spares FinishLabels the walk over the labels, which finds a jump without a target by itself; it is never too low here |
| `internal/native/amd64/enc.go#180` | `1 to 2` | No other flag has the bit 14 of an opcode |
| `internal/native/amd64/enc.go#183` | `13 to 14` | No other flag has the bit 14 of an opcode |
| `internal/native/amd64/enc.go#200` | `9 to 10` | The largest width is 8, so nobody asks for the element behind it |
| `internal/native/amd64/enc.go#211` | `9 to 10` | The largest width is 8, so nobody asks for the element behind it |
| `internal/native/amd64/enc.go#346` | `the condition is false` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#350` | `without the statement` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#351` | `0x0f to 16` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#352` | `0x0f to 14` | No instruction that has a register in its opcode has the byte 0F before it |
| `internal/native/amd64/enc.go#385` | `the condition is true` | The address of a symbol has no register, so there is no bit to add |
| `internal/native/amd64/enc.go#388` | `< to <=` | The address of a symbol has no register, so there is no bit to add |
| `internal/native/amd64/enc.go#389` | `0 to 1` | The address of a symbol has no register, so there is no bit to add |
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
| `internal/native/amd64/expr.go#5` | `< to <=` | With 64 bits both shifts are by 0 |
| `internal/native/amd64/expr.go#6` | `64 to 65` | With 64 bits both shifts are by 0 |
| `internal/native/amd64/expr.go#7` | `64 to 63` | An integer has 8, 16, 32 or 64 bits |
| `internal/native/amd64/expr.go#27` | `the condition is false` | Nobody asks for the value of a float or of a struct here, and a conversion from a float does not keep the bits |
| `internal/native/amd64/expr.go#45` | `the condition is false` | The value that is converted was asked before whether it is an integer, and a float is converted by toInt |
| `internal/native/amd64/expr.go#47` | `\|\| to &&` | The value that is converted was asked before whether it is an integer, and a float is converted by toInt |
| `internal/native/amd64/expr.go#113` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/expr.go#312` | `the condition is false` | The rule of the signs holds only for a shift to the right of a number with a sign, so the next statement returns false too |
| `internal/native/amd64/expr.go#338` | `0 to 1` | The rule has no second constant |
| `internal/native/amd64/expr.go#367` | `0 to 1` | The rules have no second constant |
| `internal/native/amd64/float.go#11` | `0 to 1` | The rule has no second constant |
| `internal/native/amd64/float.go#166` | `the condition is true` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#169` | `< to <=` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#170` | `64 to 65` | The largest number of 64 bits comes out of the shift too: 1<<64 is 0 |
| `internal/native/amd64/float.go#171` | `64 to 63` | There is no number of 63 bits |
| `internal/native/amd64/float.go#179` | `the condition is true` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#182` | `< to <=` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#183` | `64 to 65` | One less than 2^63 or 2^64 is the same float64 |
| `internal/native/amd64/float.go#184` | `64 to 63` | There is no number of 63 bits |
| `internal/native/amd64/float.go#217` | `64 to 63` | There is no number of 63 bits |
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
| `internal/native/amd64/gen.go#3` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/gen.go#10` | `returns zero values` | The value is the zero value already |
| `internal/native/amd64/gen.go#30` | `without the statement` | A generator of the checked mode never lets its buffer use them |
| `internal/native/amd64/gen.go#39` | `without the statement` | Every label of the first writing has its place, and the second one makes its own |
| `internal/native/amd64/gen.go#43` | `the condition is false` | Every label that the generator makes gets its place, so this does not fail |
| `internal/native/amd64/gen.go#45` | `returns zero values` | Every label that the generator makes gets its place, so this does not fail |
| `internal/native/amd64/gen.go#52` | `0 to 1` | Without notes nobody asks for the number, and with them it is set |
| `internal/native/amd64/gen.go#62` | `0 to 1` | The place is set before anybody asks for it, by the function whose result is large |
| `internal/native/amd64/gen.go#63` | `without the statement` | Every block takes its label off the list again |
| `internal/native/amd64/gen.go#67` | `without the statement` | A function asks for its own variables alone |
| `internal/native/amd64/gen.go#68` | `+ to -` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#69` | `the condition is true` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#70` | `the condition is false` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#71` | `< to >=` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#72` | `< to <=` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#73` | `without the statement` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#74` | `without the statement` | The map leads to the place of each variable, also when the list moves to other memory |
| `internal/native/amd64/gen.go#102` | `0x7fffffff to 2147483648` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#103` | `0x7fffffff to 2147483646` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#109` | `0x7fffffff to 2147483646` | The number is replaced when the size of the frame is known |
| `internal/native/amd64/gen.go#117` | `8 to 7` | The end of a place is rounded up to a multiple of 8 bytes |
| `internal/native/amd64/gen.go#124` | `the condition is false` | What is written then is thrown away, and the function is written once more |
| `internal/native/amd64/gen.go#181` | `the condition is true` | No feature needs another one when there is none |
| `internal/native/amd64/gen.go#184` | `0 to 1` | The feature with the number 1 brings no others |
| `internal/native/amd64/gen.go#205` | `> to >=` | What has just the size of the limit is over it with its alignment |
| `internal/native/amd64/gen.go#211` | `returns zero values` | The function ends with an error then |
| `internal/native/amd64/gen.go#221` | `1 to 0` | Every type has an alignment of at least 1 |
| `internal/native/amd64/gen.go#226` | `16 to 17` | Every alignment is a power of 2 |
| `internal/native/amd64/gen.go#243` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/amd64/gen.go#255` | `1 to 2` | The number is only asked for being below 0 |
| `internal/native/amd64/gen.go#328` | `8 to 7` | The place gets a whole number of 8 bytes, so 7 take as much room as 8 |
| `internal/native/amd64/gen.go#341` | `the condition is true` | Nothing is written for no bytes |
| `internal/native/amd64/gen.go#344` | `> to >=` | Nothing is written for no bytes |
| `internal/native/amd64/gen.go#353` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/amd64/gen.go#354` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/amd64/gen.go#355` | `0 to 1` | Without notes nothing is cut off |
| `internal/native/amd64/gen.go#374` | `1 to 2` | Every number below 0 says that there is none |
| `internal/native/amd64/gen.go#385` | `< to <=` | The scope has no code then, which the last condition finds |
| `internal/native/amd64/gen.go#396` | `1 to 0` | The first one is not behind the end of the block, so the loop goes on from it |
| `internal/native/amd64/insts.go#502` | `0 to 1` | The bytes that move up overwrite it |
| `internal/native/amd64/insts.go#520` | `>= to >` | The address of an operand is never the first byte of an instruction |
| `internal/native/amd64/insts.go#578` | `9 to 10` | Nobody asks for a width behind 8 bytes |
| `internal/native/amd64/insts.go#582` | `9 to 10` | Nobody asks for a width behind 8 bytes |
| `internal/native/amd64/insts_simd.go#1` | `1 to 2` | Each mark still has bits of its own above the opcode, and nothing else asks where they are |
| `internal/native/amd64/insts_simd.go#4` | `32 to 33` | Each mark still has bits of its own above the opcode, and nothing else asks where they are |
| `internal/native/amd64/insts_simd.go#1097` | `\| to &` | Only methods of its own write the instruction, and they do not ask whether it takes a number or a register |
| `internal/native/amd64/insts_simd.go#1177` | `0x10 to 17` | The last bit of 6f is set in 7f too |
| `internal/native/amd64/insts_simd.go#1189` | `& to \|` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/insts_simd.go#1191` | `0 to 1` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/insts_simd.go#1296` | `9 to 10` | The index is a width, which is 8 at most, so nobody reads the place more |
| `internal/native/amd64/insts_simd.go#1298` | `9 to 10` | The index is a width, which is 8 at most, so nobody reads the place more |
| `internal/native/amd64/insts_simd.go#1409` | `<< to >>` | Every shift with a number in the instruction has all three forms |
| `internal/native/amd64/operand.go#1` | `1 to 2` | A number for no symbol: everything compares with the name, or asks for less than 0 |
| `internal/native/amd64/operand.go#8` | `1 to 2` | The scale is only read beside an index, which this address has not |
| `internal/native/amd64/operand.go#9` | `1 to 0` | The scale is only read beside an index, which this address has not |
| `internal/native/amd64/operand.go#71` | `returns zero values` | Encode refuses ah, ch, dh and bh before it takes the operands apart |
| `internal/native/amd64/place.go#11` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#14` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#36` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#73` | `0 to 1` | A place with an index that is no constant is refused by semi whatever isNear says |
| `internal/native/amd64/place.go#79` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#83` | `the condition is true` | The address is not read when ok is false |
| `internal/native/amd64/place.go#108` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#111` | `returns zero values` | The values are the zero values already |
| `internal/native/amd64/place.go#137` | `0 to 1` | The function has a construct that the generator cannot write, so its code is thrown away |
| `internal/native/amd64/place.go#181` | `0 to 1` | The rule looks at the size, which is the second number |
| `internal/native/amd64/place.go#220` | `the condition is true` | CopyWords writes nothing for no bytes |
| `internal/native/amd64/place.go#223` | `> to >=` | CopyWords writes nothing for no bytes |
| `internal/native/amd64/place.go#251` | `the condition is false` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
| `internal/native/amd64/place.go#253` | `\|\| to &&` | MovZXM writes the same instruction as MovRM for 32 and 64 bits |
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
| `internal/native/amd64/scan.go#1` | `without the statement` | The blocks of the functions before stay in the list, and those of the new one get the numbers behind them |
| `internal/native/amd64/scan.go#11` | `the condition is true` | A place that is nil is no variable and has no part, so the function for it does nothing |
| `internal/native/amd64/scan.go#17` | `the condition is true` | A place that is nil is no variable and has no part, so the function for it does nothing |
| `internal/native/amd64/scan.go#26` | `the condition is true` | The function for expressions does nothing with nil |
| `internal/native/amd64/scan.go#37` | `the condition is true` | The function for expressions does nothing with nil |
| `internal/native/amd64/scan.go#63` | `without the statement` | Zero is set beside it, which is what the next mention would do, and nothing sets it back |
| `internal/native/amd64/stmt.go#146` | `12 to 13` | The list grows when it is full, so the length is only for speed |
| `internal/native/amd64/stmt.go#147` | `12 to 11` | The list grows when it is full, so the length is only for speed |
| `internal/native/amd64/stmt.go#173` | `15 to 14` | The arguments on the stack take 8 bytes each, so the sum is a multiple of 8 |
| `internal/native/amd64/stmt.go#302` | `2 to 3` | The array has one more element that nobody asks for |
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
| `internal/native/native.go#130` | `returns zero values` | The values are the zero values already |
| `internal/native/native.go#136` | `without the statement` | The sections in front are only for an image, whose .text and .rodata start on a page |
| `internal/native/native.go#218` | `1 to 0` | Every type has an alignment of 1 or more |
| `internal/native/native.go#259` | `the condition is false` | A start value that is nil has nothing to write |
| `internal/native/native.go#261` | `without the statement` | A start value that is nil has nothing to write |
| `internal/native/object.go#6` | `the condition is false` | Without an entry the code that asks the processor is always the same, and it has no mistake |
| `internal/native/object.go#8` | `returns zero values` | Without an entry the code that asks the processor is always the same, and it has no mistake |
| `internal/native/object.go#50` | `returns zero values` | The values are the zero values already |
| `internal/native/object.go#90` | `the condition is true` | A symbol of no section has the number -1 in both, no offset and no size |
| `internal/native/unit.go#1` | `64 to 65` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#2` | `64 to 63` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#4` | `without the statement` | With debug information the next lines give the generator new notes, and without it no unit has any |
| `internal/native/unit.go#5` | `the condition is true` | The notes are only read with debug information |
| `internal/native/unit.go#38` | `== to !=` | How the functions are divided into units changes no byte of the program |
| `internal/native/unit.go#44` | `without the statement` | A generator that no unit waits for does nothing |
| `internal/native/unit.go#61` | `+ to -` | The size is only the room that the code starts with: it grows when it needs more |
| `internal/obj/elf.go#54` | `the condition is true` | The places in a file only grow, so there are 0 or more bytes to add, and 0 bytes change nothing |
| `internal/obj/elf.go#57` | `> to >=` | When nothing is missing, 0 bytes are added |
| `internal/obj/elf.go#91` | `0 to 1` | The number of segments is 0 in an object file and 4 or 5 in an executable, never 1 |
| `internal/obj/exe.go#50` | `0 to 1` | A note of ELF has a head of 12 bytes: the notes of a program are never one byte long |
| `internal/obj/exe.go#78` | `0 to 1` | A note of ELF has a head of 12 bytes: the notes of a program are never one byte long |
| `internal/obj/macho.go#39` | `32 to 33` | The header and the commands end 8 bytes behind a multiple of 16, whatever the sections are, and the sections start at the next one |
| `internal/obj/macho.go#40` | `32 to 31` | The header and the commands end 8 bytes behind a multiple of 16, whatever the sections are, and the sections start at the next one |
| `internal/obj/macho.go#164` | `3 to 4` | No symbol is of a fourth group, so nothing reads its count and it numbers none |
| `internal/obj/macho.go#272` | `<< to >>` | The kind is the number 0, which every shift leaves as it is |
| `internal/obj/macho.go#273` | `28 to 29` | The kind is the number 0, which every shift leaves as it is |
| `internal/obj/macho.go#274` | `28 to 27` | The kind is the number 0, which every shift leaves as it is |
| `internal/obj/relocatable.go#12` | `1 to 2` | A name for a number that no section has: everything compares with the name |
