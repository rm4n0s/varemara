# What the validator shows

`varecheck` compares what a backend wrote in the checked mode with the lowered form of the same build (SPEC §22.5). It is a program of its own under `check/` and `cmd/varecheck`, written from [LOWERED.md](LOWERED.md), [SHAPES-native.md](SHAPES-native.md) and SPEC §21, by somebody who had not read the backends, the assembler or the reader and the writer of the lowered form in the compiler. A test (`check/imports_test.go`) keeps the two apart: neither imports a package of the other. What the operations of the lowered form mean is written down once (`check/meaning`), and both sides of the validator compare with it.

This document says what the validator shows, what it does not, and what it takes for granted. The last part says how much wrong code it reports.

## How a build uses it

A build with `-checked` asks `varecheck -version`, which has to be the version of the compiler (`varecheck 0.16.2`), and then starts `varecheck -json -lowered <file> -native <file>` or `... -c <file>`. The lowered form says the rest: the target, `-entry`, `-base`, and which files are a part of the program as they were written. The exit code is 0 when everything is shown, 1 when something is not, and anything else is a validator that failed; the build then fails in each case but the first and leaves no program.

With `-json` the lines are the messages, one for each part that is not shown, and the last line is one object: `version`, `functions`, `functionsShown`, `tables`, `tablesShown`, `entries`, and `taken`, the files that are taken as written. The compiler takes no result whose numbers do not fit the exit code. Without `-json` the lines are for people: the messages, the names of the functions without a body and the files that are taken as written, and the counts.

## The model of the instructions

**What it is.** `check/x86/model.go` says, for each instruction of `SHAPES-native.md`, what the registers, the flags and the memory hold behind it, as terms of what they held in front of it. An instruction that is not in this list is "not in the model", and the function that has it is not shown:

```instructions
mov movzx movsx movsxd lea push pop add or sbb and sub xor cmp test neg not mul imul div idiv cqo shl shr sar bsf bsr
cmov set j jmp call leave ret ud2 rep movsb rep stosb xchg lock xadd lock cmpxchg
movq movd movsd addsd subsd mulsd divsd sqrtsd addss subss mulss divss ucomisd ucomiss
cvtss2sd cvtsd2ss cvtsi2sd cvtsi2ss cvttsd2si
```

(`cmov`, `set` and `j` stand for those with a condition: below, equal, below or equal, less, less or equal, the opposite of each, the sign, and an even or an odd number of ones.)

**How it was made.** The manual of the processor is not in this repository, and nobody had it open when the model was written. The model comes from general knowledge of the processor, and the processor decided: `TestModel` runs each instruction of the shapes document, and each instruction of the list with other registers, on the machine that runs the test. It gives it the limits of its operands, each with each, and random values, and compares all sixteen registers for integers, the lower halves of the sixteen for floats, the five flags and the memory with what the terms give for the same values. `TestCalls` does it for `call`, `ret` and `ud2`. The decoder of the instructions was compared with `as` and `objdump` (`TestShapes`, `TestEveryStart`, `check.TestEveryProgram`).

**What the model does not have,** so that code which uses it is not shown:

- The flags behind `neg`, `sbb`, a multiplication, a division, a shift and the atomic operations, but for "equal" behind `lock cmpxchg`, `bsf` and `bsr`. The processor defines some of them. They count as undefined here, like those that the manual leaves open: nothing in the shapes asks for them.
- The register that `bsf` and `bsr` leave for 0, and the upper half of `rax` behind a `lock cmpxchg` of 32 bits.
- The upper halves of the registers for floats.

**What is taken for granted:**

- That a processor does what the one did that ran the test. The values of a test are some of all values.
- That the processor stands as the calling convention says: `rep movsb` and `rep stosb` go upwards, floats are rounded to the nearest and small ones are not made zero, and an exception of a float is not trapped.
- What an operation on floats gives. The validator compares which operation is done on which values, bit by bit the same ones, and leaves the meaning of the operation to the processor. The test compares it with what Go works out, and of a result that is no number only that it is none.
- That memory can be read and written where the lowered form reads and writes it.

## Terms, and when two are the same

A term is a number of 64 bits as an expression: a constant, a value that a block started with, what the memory had at an address after so many changes, or an operation on terms. Two values are equal when their terms are the same expression after the steps below, and in no other case. Each step stands in `check/x86/term.go` with its letter. `TestSteps` builds random expressions with them and works each out a second time without any step.

| Step | What it does | Why it is right |
|---|---|---|
| A | An operation on numbers is its result. A division stays as it is | It is worked out with 64 bits, as the processor does |
| B | In a sum the number moves to the end, and two numbers become one: `(x + 8) + 16` is `x + 24`. A number that is taken away is one that is added, and adding 0 is nothing | Sums of 64 bits wrap around, so their order does not matter |
| C | `x & x`, `x \| x` and `x & -1` are `x`; `x ^ x`, `x - x` and `x & 0` are 0; `0 - x` is `-x` | It holds for every bit |
| D | The lowest bytes of a value that was put together from two are those of the part that they came from; cutting or extending what is already cut or extended to fewer or as many bytes changes nothing; cutting or extending `x & y`, `x \| y` or a choice is the same operation on the values that are cut or extended; `x & y`, where y has zeros above its lowest bytes, is the same with x cut there | Which bytes come from where is known, and which are zeros; each bit of `&` and `\|` is made of the bits at its own place |
| E | A question about how two values stand to each other (the same, below, less ...) is a set of the ways in which they can: "not", "and" and "or" of two questions about the same two values are what the sets give, and the question from the other side has the ways turned round. A float that is asked about itself is neither less nor greater: those two ways are taken out of the set. The sign of a difference and its overflow together say "less" | Exactly one of the ways holds: five for two integers (the same; below or above, and each of them less or greater with a sign), four for two floats (the same, less, greater, unordered). A value and itself are the same term, so they are the same number: two floats with the same bits are the same, or unordered when they are a NaN |
| F | `x & -c`, for a truth value c, is x when c is true, and 0 when not | `-1` has every bit |
| G | A choice between a value and itself is the value; a choice within one side of a choice on the same condition is its own side; a choice on the opposite condition has its sides changed | The condition is the same term, so it has the same value |

## The functions of the native backend

`varecheck -lowered <file> -native <executable or object file>` compares every function that has a body in the lowered form with its code (`check/native`). A function is `shown`, or `not shown` with the block of its code, the address of the instruction, the statement, and what differs.

**Before anything else** every statement of the lowered function has to fit its types, every byte of the code has to belong to an instruction of the model, and every jump has to lead to the start of one.

**The frame.** The places of the words that come in, of the copies, and of the variables are worked out from the lowered function by the rule of `SHAPES-native.md`. That they lie in the frame, at multiples of their alignment, and not over each other is looked at a second time, without the rule. The first instructions have to be the ones of the document. What comes behind them has to store the words, make the copies, and make every byte of the variables zero.

**A statement** is compared on its own, from a state in which nothing is known of the registers that a statement may change. The code runs through the model. It has to do what the statement does, in the order of "What each operation does" in `LOWERED.md`, and nothing else that could be seen from outside:

- Each write to memory has the address, the size and the value of the lowered form. A struct, an array or zeros are written from the first byte to the last, in words of any size or in one instruction.
- Each read of memory is one that the statement has, and the statement has none that the code leaves out. In the middle of a copy only what is copied is read.
- Each call goes to the same function, with the same words in the same places; the bytes of a struct that goes by its address are compared at the place where the copy lies. The stack is where it is between two statements, at a multiple of 16. The place for a result that nobody wants, and the copies, lie over nothing else.
- A `return` has the value in its register, or the struct at the address that the caller gave. The stack pointer, the frame pointer, `rbx`, `r12` to `r15` and the address to return to are the ones of the caller.
- Between two statements the stack pointer and the frame pointer are where the first instructions left them, and the stack pointer never leaves the stack.

**Jumps.** The loops, blocks and breaks of the lowered function become a graph: what each statement does, and which statements can come behind it. The code is compared along that graph. A pair of a statement and the address where its code starts is looked at once, however many ways lead to it, and every pair that a jump leads to is looked at; so a loop of the code is a loop of the lowered form.

- The jump of an `if` asks the condition of the `if`, or its opposite, and its two sides lead to the code of the two sides of the `if`. A jump on another condition is reported with both conditions. A line `notnil <pointer>` is read as an `if` that asks whether the pointer is nil, with `panic NilPointer()` inside, and compared as one. A panic gives the function of the line `check` the number of its kind, and 256 times the number behind `at`, so another place is reported as another kind is.
- The jumps inside one statement (a division by -1, a shift of 64 or more, a float that does not fit) split its way in two. Each way is followed, and where the two meet again, what the registers hold is a choice on the condition of the jump. Until then a way may do nothing that could be seen from outside. The ways have to meet in the order in which they parted, and all of them before the statement ends.
- A jump back inside a statement is that of an atomic `and` or `or`, and nothing else: it is taken when the exchange failed, and makes the same exchange with what was found.
- A way through the code that goes round without a statement of the lowered form is reported, unless the lowered form has a loop there that does nothing.
- Code that no way leads to (a `leave` and a `ret` behind a `return`) is decoded and not compared.

**Divisions.** A division of the processor stops the program when its result does not fit. So the code may divide only what the lowered form divides there, with an upper half that is the sign, or zeros; a division with a sign only where the way that leads there has asked whether the number is -1. That the number is not 0 the lowered form has checked before (`LOWERED.md`).

**Atomic operations.** The code makes the same operation, with the `lock` that the processor needs, on the same address, of the same size and with the same value, at the same place among the reads and writes.

**What of the test programs is not shown.** Every function that has a body in the lowered form is shown: `scripts/validation.sh` builds each program of `testdata/run` and `examples` with `-checked` and compares it, and prints

```
native: 610 programs, 52802261 instructions
native: 194238 of 194238 functions shown, 546809 tables of data, 609 entries
```

and a third line with the names of the functions that are taken as written. Those are the functions that the lowered form names without a body: the ones of assembly files, of the runtime (`vr_syscall`, `vr_memmove`, `vr_spawn` ...) and of the test programs, and the ones of C, of the C library, of the runtime's C files and of the test programs. Two test programs are not in the count: they are built for a processor with more instructions (`-cpu`), which the checked mode does not have.

**How wrong code is found.** `check/faults` changes one instruction of a function in every way it knows: another register, the operands swapped, another size, the opposite condition, another operation, a neighbouring place, another number, a jump to a neighbour, the instruction taken out. `TestStraight`, `TestWays` and `TestNil` make all such changes of the functions of three programs (`check/native/testdata`). The validator reports each, but for those that make no difference; whether one makes a difference is decided by running both with numbers (`concrete_test.go`).

**What is taken for granted of the program,** besides what stands above of the model:

- An address that the program worked out does not lead to what the code keeps for itself: the words that came in as addresses, what a statement keeps while it is worked out, the copies for a call, the return address. The lowered form has no name for these places, so only a wild pointer or an index outside its array could get there, and the checks of the lowered form (or the program, where it uses `unsafe`) have to keep it from that. The address of a copy goes to the function that is called, which does not write there (`LOWERED.md`); that a Varemara function does not is shown with that function.
- Two places of one type are the same place or do not lie over each other, so that a copy may go word by word.
- A function that is called keeps to the calling convention: it gives back `rsp`, `rbp`, `rbx` and `r12` to `r15`, and writes to the stack only below its own frame and to the words that it was given there. For the functions of the lowered form that is shown, one by one; for the functions of assembly files and of C it is taken.

## The data and the file of the native backend

**Tables.** Every `data` and every `global` of the lowered form has bytes in the file, under its name, and all of them are compared: a number in the size of its type, the lowest byte first, a float as its bits, a part of a struct or an array at the place that the type gives it, zeros where the lowered form has no value and between the parts, and the address of another name as that name has it in this file. The name has the size of its type and lies at a multiple of its alignment, in a section that can be written to when the program may assign to it and only then. A C constant (`extern`) has no bytes here and is taken.

**Layouts.** `check/native/layouts.go` has the structs of SPEC §21 written down a second time, from the document. A struct of the lowered form with one of those names has the same fields; what the fields say about their places is looked at when the file is read.

**The whole file.** The file has nothing that is not accounted for:

- The function `vr_cpu_features`, which asks what the processor has, is written by the compiler and is no function of the lowered form. Its code is compared byte for byte with the block `cpu` of `SHAPES-native.md`.
- Each other name of the file is one of the lowered form, or it is listed as taken as written: the names of assembly files, `_start` among them, and in an object file those that the linker has to find. No name stands for two things, and no two lie over each other.
- Bytes of a section that belong to no name are 0, or in a section of code the instruction `int3`; or they are a note of ELF (`.note.pvh` of a kernel), which is taken as written. A byte of an executable outside of the sections and the tables of the format is 0.
- The sections are those that the backend writes: `.text`, `.rodata`, `.data` and `.bss`; in an object file `.data.rel.ro`, which the linker makes read-only, and those of assembly files (`.boot...`, `.note...`).
- Each section of an executable is loaded, whole, at its address, from its own bytes, `.bss` as zeros. Code can be read and run, constants can be read, variables can be read and written to, and nothing else; the stack cannot be run. No two segments lie over each other.
- An executable starts at `_start`, and that has a call of the function of the line `start`. The code of `_start` is assembly: it is searched for the call and not decoded. A freestanding executable starts at the name of the line `entry` of the lowered form, and lies at the address of the line `base`. In an object file the function of the line `start` can be called from outside; a freestanding one has no such line, and is entered through its exported functions, which can be called from outside too.

**Uses of a name.** In an executable every address in the code and in the data is a number, and it is compared with the number of the name that the lowered form has there. An object file is linked by the validator in memory, with an address of its own for each section and for each name that it lacks, and is then compared in the same way. So a relocation with another name, or with another number added, is another address. What the C compiler does when it links the object file with the C files is not shown.

## The C side

`varecheck -lowered <file> -c <project.json>` compares the C project against the lowered file and its `.units` layout. The independent reader checks the inventory and parses the units without running a C compiler.

**The subset.** Inside its guard, `support/base.h` matches the `c-head` block of `SHAPES-c.md` byte for byte. The reader checks the documented includes and parses each unit with the shared declarations in scope. Anything else is "not in the subset" and ends the comparison, with its line: a preprocessor line other than `#line`, an operator on two numbers, a jump, a declaration in the middle of a function. `==` stands in one place alone, `if (p == NULL)`, which is the question of a `notnil`.

**Names and types.** The reader checks the C names against the lowered symbols, the owners calculated from the source layout and the references across units. A name that other files know has to be the same one, and everything else is `static`. A type of C belongs to the type of the lowered form at the place where it is first used; from then on it has to be that one everywhere. A struct has the same fields in their order, and the `_Static_assert` behind it demands the size, the alignment and the offset of each field that the lowered form has, so the C compiler answers for them.

**Statements.** A statement is compared on its own, with the terms and the meaning that the native side has. Both sides start with the same memory: the variables of the C function are the ones of the lowered function, in their order, and start as zeros.

- An assignment stores the same value to the same place. The value has the type of the place, so that C converts nothing by itself. A struct or an array is the bytes at the same address, or zeros.
- A call goes to the same function with the same values, and its result goes to the same variable. An atomic operation is the one of `<stdatomic.h>` on an object that is taken for an atomic one.
- What C reads from memory is what the lowered form reads. Only for a value without a size does the C read nothing, where the lowered form may read a number or an address to find it.
- **Ways.** The C has no jump: a `break` or a `return` sets a flag. The validator works out which flags can be set behind each statement. Everything behind a statement that can have set one stands under a question for exactly those flags, and so does the condition of a loop; a flag stands for one loop, block or function, and is cleared in front of it. So a statement of the C runs when the one of the lowered form does.
- The result and the flags are variables that the lowered form does not have. Nothing else may read them or take their address.

**Values.** An expression of C means what C11 says, with the types that it has there. The functions of the head are taken for the operations that they are named after; `TestHelpers` builds each of them with gcc and with clang from the text of the head and compares what it gives with the term, for the limits of its types, each with each, and random values. A cast to a number with a sign is a value only when the number fits for its type, since C11 (6.3.1.3) leaves open what it gives otherwise; `vr_s8` to `vr_s64` are there for that.

**Data and the rest.** Every constant and every variable starts with the value that the lowered form has. Behind the functions stand the texts of `SHAPES-c.md` and nothing else: the calls by address for `reflect`, whose text follows from the lines `shape`, the hooks of the address sanitizer, the start of a thread, the options of a sanitizer, and `main`. A build with `-sanitize` or `-sanitize-threads` has other texts there than one without, and the line `sanitize` of the lowered form says which: the text of another build is not shown. Whoever wrote down those of the sanitizers had read the backend, unlike what the first paragraph says of the rest.

**Lines.** The lines `#line` and the comments are left out, and nothing is said of them. A wrong number there changes which line of the source a debugger, a sanitizer or a message of the C compiler names, and nothing that the program does.

**A program for Windows.** A function of a library of Windows (`//vare:import kernel32.dll GetLastError`) has its own name in C, and the linker finds the library by that name alone. So two functions of the same name from two libraries (`kernel32.dll GetLastError` and `kernelbase.dll GetLastError`) are one function in the program, the one of the library that the linker comes to first. A function that calls the second one is not shown ("calls &kernel32.dll GetLastError, and the lowered form &kernelbase.dll GetLastError"), and `-checked` refuses the program. Without `-checked` it is built, and calls one library for both. No package of the library of Varemara has two such functions.

**A word of 32 bits.** The lowered form of a module of WebAssembly has the line `word 32`. An address has 4 bytes there, an index is an `int32`, and `uintptr_t` is the type of 32 bits. The terms stay numbers of 64 bits: an address with an offset is worked out with 64 bits on both sides, and where the program asks for its number, the lowest 4 bytes are taken on both. The entry unit has the text of the block `c-module` after the shared include, the functions of the host and the instructions have the declarations that the section "A module of WebAssembly" of `SHAPES-c.md` gives them, and there is no `main`. Whoever wrote this part had read the backend. The validator of native code refuses such a lowered form.

**What is taken for granted of C,** besides the C compiler itself:

- `-fno-strict-aliasing`: memory may be read as another type than the one that it was written as. The meaning of strict C needs this flag (SPEC §22.11).
- That a loop which never ends does not end (VR-3153, SPEC §7.1). C11 (6.8.5) lets a compiler take a loop with such a condition for one that ends; `-fno-finite-loops` takes that away from the compilers that do it.
- Of a module of WebAssembly: that clang's attributes `import_module` and `import_name` name the function of the host, that its three builtin functions for the memory are the instructions of those names, that `__multi3` is what it calls for a product of 128 bits, and that the linker makes `_start` the function that a host calls.
- What C11 leaves to the compiler: the sizes and the representation of the types, that the number of an address is the address, that a number becomes the nearest float, a letter outside of ASCII in a name, and the arithmetic of IEEE 754.
- That an address stays in its object where a number is added to it. The lowered form says so of `+ptr`; a program that works with `unsafe` has to see to it.
- That a variable has the value that it had when a function comes back a second time by `longjmp`. C11 (7.13.2.1) says so only of one that did not change since. The result and the flags are `volatile` in a function that calls `setjmp`; the variables of the program are not.

**Compilation.** The validator checks the flags of generated units, including the optimization limits for `crypto`. The driver binds its staged inputs to the returned project digest. User C and assembly remain outside the semantic comparison. The historical measurements below predate the per-source layout and await fresh qualification.

**What of the test programs is not shown.** `scripts/validation.sh` prints for the C of the same programs:

```
c: 610 programs, 18031973 lines of C
c: 192383 of 192383 functions shown, 551602 tables of data, 609 entries
```

The functions that are taken as written are those of the C library, of the runtime's C and assembly files, and of the C and assembly files of the programs.

**How wrong C is found.** `TestWrongC` changes the C of the functions of two programs at one place after the other: another operation, another type or cast, another number, operands swapped, a statement taken out or twice, a condition turned round, a flag not asked, not set or taken for another one, another field, function or pointer. The validator reports all of them but one, `x != y` with its sides swapped, which is the same question. `TestWrongFile` and `TestWrongEnd` change what stands outside of the functions, and `TestNotInSubset` has C that the grammar does not have.

## How much wrong code it reports

Two measurements say how much of what is wrong the validator notices (step 30.9). Both use the thirty test programs of `cmd/mutants/programs.txt`, which go through the most of a backend in little time.

### Changed machine code

`scripts/check-faults.sh` takes every function that the thirty programs have, those of the library included, each once; it changes the machine code at one place after the other with `check/faults`, and compares each result with the lowered form. All the changes are some 7.4 million and take about 27 hours of one processor, so the numbers are those of every 23rd change of each function: `scripts/check-faults.sh -sample 23`, the code of step 30.9, 2026-12-24, 30 programs, 2445 functions.

| Change | Changes | Reported | Makes no difference |
|---|---|---|---|
| another register | 163588 | 157237 | 6351 |
| operands swapped | 4255 | 2543 | 1712 |
| another size | 30407 | 30202 | 205 |
| the opposite condition | 917 | 917 | 0 |
| another operation | 28354 | 28191 | 163 |
| a neighbouring place | 43290 | 43049 | 241 |
| another number | 14616 | 14409 | 207 |
| a jump to a neighbour | 3184 | 1991 | 1193 |
| taken out | 34089 | 31675 | 2414 |
| all | 322700 | 310214 | 12486 |

The validator reports 96.1% of them. The others make no difference: the code runs with numbers in place of terms before and after the change, twelve times with other registers and another memory, and what can be seen from outside is the same (`sameWhenRun` in `check/native/concrete_test.go`). A change that is not reported and does make a difference is a hole, and the test fails; there was none (28 that an earlier form of the comparison took for one were decided again: `docs/IMPLEMENTED.md`, 30.9). Twelve runs are no proof.

`-list FILE` writes down what is left. Nobody has read all of it: it falls into some 150 pairs of an instruction before and after the change, and Claude has read about forty examples with the code around them. These are the reasons that they have:

- **A number that is added is 0, or one that is multiplied by is 0 or 1.** The address of the first field of a struct is worked out with `mov ecx, 0` and `add rax, rcx`, and the first element of an array with an index of 0. Without the addition, or with its result in a register that nobody reads, `rax` is the address already. That is most of "another register", "operands swapped" and "taken out".
- **The register has the value already.** Behind `lea rax, [rbp - 88]` and a copy to that address the same `lea` stands again; a register that is loaded from the frame has the same word as another one, since a call got two zeros or the same address twice.
- **The value is as wide already.** `movzx eax, al` behind `sete al` or behind a load of one byte, `mov ecx, eax` for the address of a constant, which is below 4 GB in an executable.
- **The same question.** `cmp` of two values with its sides swapped in front of "equal"; `test rax, rax` behind an operation that has set the flags of the same value; a comparison of two constants that are not equal, with a neighbouring number; `sub` or `xor` for `cmp` when nobody reads the register afterwards.
- **Code that no way leads to.** The `leave` and `ret` behind a `return`, a jump behind them, the end of a function behind a loop without an end, and the side of an `if` whose condition is constant.
- **A jump to a neighbour of its target** where the instruction between the two is a jump to the target, or loads what a register has already.
- **Constants for which both do the same.** A shift by a constant 1 for one by `cl`; a shift by a constant of 64 or more, whose result the next instructions make 0; `je` behind a comparison of a constant divisor with -1, and the `neg` that it would lead to.

### Changed backends

`scripts/mutants.sh <package> -sample N -test 'scripts/validator-alone.sh native -log FILE -right DIR'` changes the Go code of a backend at one place after the other (SPEC §22.7) and asks `varecheck` alone: the changed compiler compiles the thirty programs with `-checked`, and nothing runs. These are samples: every 80th change of `internal/native` and every 28th of `internal/cgen` (with `c` in place of `native`), without those that do not build; the code of step 30.9, 2026-12-24.

| Backend | Changes | Reported | The compiler failed | Another output, not reported | The same output |
|---|---|---|---|---|---|
| `internal/native` | 135 | 13 | 6 | 5 | 111 |
| `internal/cgen` | 112 | 25 | 8 | 8 | 71 |

- **The share of all changes that the validator alone reports** is 9.6% for the native backend and 22.3% for the C backend. With samples of this size it can be off by 5 and by 8 points. There is no floor for it.
- **The same output** says that all thirty programs came out byte for byte as from the right compiler, so there is nothing that could be reported. Most of the native backend is code that a build with `-checked` does not reach: the vectors, the generator of the ordinary mode, the debug information, instructions that `asm` files alone may use, the messages. The tests of the backends are there for those (`MUTATION.md`).
- **The compiler failed** where it panicked, refused its own code, or did not end in time (one of the C backend). For another one of the C backend the run says only that it failed. The validator has seen no wrong program there.
- **Of the changes that came out in a program,** the validator reported 13 of 18 and 25 of 33. The 5 and the 8 others were read by Claude, in what differs between the two files. One was a hole, which is closed since; none of them changes what a program does on a machine like the one of the tests.

| Change | What is another one in the program | Why nothing is reported |
|---|---|---|
| `internal/native/cpu.go#25` | `vr_cpu_features` asks for every feature of the processor, and not for AVX and AVX2 alone, whether the system saves the registers `ymm` | **A hole:** the function was taken as written, though the compiler writes it. With a system that does not save them a program would have been told that the processor has none of the features. The code is compared now |
| `internal/native/amd64/checked.go#1` | a value of 65 bytes is made zero word by word and not with `rep stosb` | the same bytes at the same places |
| `internal/native/amd64/enc.go#336`, `#416` | the byte `40` stands in front of more instructions | it has no bit set, and changes only which byte the numbers 4 to 7 name in an instruction on one byte; the decoder reads it so |
| `internal/native/unit.go#10` | the functions start behind each other, not at multiples of 16 | no function needs it; it is for speed |
| `internal/cgen/cgen.go#259`, `#315`, `strict_plain.go#360`, `strict_types.go#61` | a comment is another one or is gone | a comment has no meaning in C. Those with `E-` and a number name an exception of `strict-c/EXCEPTIONS.md`; the tests of strict C read them |
| `internal/cgen/checked.go#303` | the lines are indented in another way | the C is read word by word |
| `internal/cgen/cgen.go#63`, `checked.go#247`, `func.go#195` | a line `#line` more or less, or without the name of its file | see "Lines" in "The C side": they are not compared |
