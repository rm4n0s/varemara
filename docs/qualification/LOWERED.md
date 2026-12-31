# The lowered form as a file

The lowered form (SPEC §16.2) is a program with everything that is special to Varemara written out as plain operations. In the checked mode (SPEC §22.4) the compiler writes it into a file, the backend reads the program from that file and from nothing else, and so does the validator. This document is the format of the file, version 2. `internal/lower` writes it (`WriteFile`) and reads it (`ReadFile`); a file that was read and is written again is the same, byte for byte.

`varemara build -checked -keep <dir>` leaves the file in `<dir>`, with the name of the program and `.low` behind it.

## An example

This program

```vare
package main

type Pair struct {
	small int8
	wide  int64
}

var limits = Pair{-1, 100}

func clamp(xs *[4]int64, i int) int64 {
	if xs[i] > limits.wide {
		return limits.wide
	}
	return xs[i]
}
```

is this file, without the lines `target` and `written` about its build and the seven types of the runtime that every file starts with (the last line counts them):

```lowered
varemara lowered 2
file 1 "main.vare"
type main_Pair size 16 align 8 {
	small int8 at 0
	wide int64 at 8
}
global @main_limits main_Pair = list(main_Pair, -1:int8, 100)
func @main_clamp "main.clamp" (%ctx *Context, %xs *[4]int64, %i int64) int64 { !1:10:6
	if (convert(uint64, %i) >= 4:uint64) { !11:2
		panic IndexOutOfRange(%i, 4) !11:2
	}
	if ((*%xs)[%i] > @main_limits.wide) { !11:2
		return @main_limits.wide !12:3
	}
	if (convert(uint64, %i) >= 4:uint64) { !14:2
		panic IndexOutOfRange(%i, 4) !14:2
	}
	return (*%xs)[%i] !14:2
}
end 8 0 1 1
```

## Lines

The file is text in ASCII. Every line ends with a line feed, and says one thing; the tabs in front of it show how deep it stands and mean nothing. The first line is `varemara lowered 2`, with the version of the format. A reader refuses any other.

| A line starts with | and says |
|---|---|
| `word 32` | only as the second line, and only in the file of a program for a processor whose word has 32 bits (SPEC §21): `int` is an `int32` there, a pointer has 4 bytes, and so the seven types of the runtime and every size, alignment and place are other ones. A file without it is for a word of 64 bits |
| `target <text>` | the system and the processor that the program is built for, as `-target` names them; a program for the machine of the compiler has the name of that machine |
| `entry <text>`, `base <n>` | what `-entry` and `-base` said (SPEC §13.1): the function that a freestanding program starts in and its address in memory. There is no line without the flag |
| `sanitize <text>` | the sanitizer that the C compiler builds the program with: `"address"` for `-sanitize`, `"thread"` for `-sanitize-threads`. There is no line without the flag |
| `written <text>` | an assembly file or a C file that is a part of the program and is not made of this file: those of the packages, those of the runtime, and those that the compiler puts beside an object file or beside the C, whose names start with `compiler:` |
| `file <n> <name>` | the source file with the number n, from 1, for the positions: its place in the module, behind the path of the module when that is not the module of the program |
| `type <name> size <n> align <n> ... {` | a struct (Types); its fields follow, a line for each, up to `}` |
| `data @<symbol> <text>` | constant bytes |
| `global @<symbol> <type> ...` | a variable of the program, or a constant value with an address. `readonly`: nothing assigns to it. `extern <text>`: a constant of a header of C, by the symbol that has its value. `name <text>`: one more name of its address, which other files see, and `endname <text>`: one of the address behind its last byte (the counters of a freestanding program, SPEC §22.3); there may be several of each. `= <value>`: what it starts with; without it every byte is 0 |
| `func @<symbol> <name> (...) <result> ...` | a function (Functions) |
| `init @<symbol>` | a function that the start of the program calls, in the order of these lines |
| `start`, `check`, `thread`, `asanreport` and `@<symbol>` | the function that the program starts in, the one that a `panic` calls, the one that a new thread starts in, and the one that a report of the address sanitizer calls |
| `shape <type>` | the type of the code that a call by the address of a function has (SPEC §24.6), in the order of their numbers |
| `site <text> <line> <column>` | an entry of the table of the memory operations of a test with a history (SPEC §27.2) |
| `counter <text> <line> <column> <line> <column>` | the start and the end of what a counter of statements counts (SPEC §22.3) |
| `renamed <symbol> <symbol>` | a symbol that strict C shortened, and what it was (SPEC §22.11, SC-12) |
| `end <n> <n> <n> <n>` | the last line: how many types, constant bytes, variables and functions the file has |

The lines stand in the order of this table. A line may name what stands behind it.

- **Names.** `@` stands before the name of something of the whole program: a variable, a function, constant bytes. `%` stands before the name of a parameter or a variable of the function. The name of a type, of a field and of a label has nothing before it. A name with another character than a letter, a digit and `_`, or a type with the name of one of the words below, is in quotes.
- **Texts** are in double quotes. `\"`, `\\`, `\n`, `\t` and the like are those of Go; `\x` and two digits is a byte, and `\u` or `\U` and four or eight digits a character in UTF-8.
- **Positions.** A line of a function may end with ` !<line>:<column>`, where the statement stands in the source file of the function, or with ` !<file>:<line>:<column>` when it stands in another one. The line of a function itself always has the number of its file. Lines and columns count from 1, columns in bytes. A position changes nothing of what the program does: a trace and a debugger show it.

## Types

| | |
|---|---|
| `int8`, `int16`, `int32`, `int64` | an integer in two's complement |
| `uint8`, `uint16`, `uint32`, `uint64` | an integer without a sign |
| `float32`, `float64` | a number of IEEE 754 |
| `bool` | one byte, 0 or 1 |
| `ptr` | an address of 8 bytes; nothing is said of what lies there |
| `*T` | the address of a T |
| `[N]T` | N values of the type T, one after the other |
| `func(T, T) T` | the address of the code of a function with these parameters and this result; `void` for none |
| a name | the struct with that name |

A struct has its size and its alignment in bytes, and each field its offset: `wide int64 at 8`. They are those of C on the target. The reader works them out from the fields and refuses a file that says something else.

Behind the alignment there may be `builtin` for the structs of the runtime (SPEC §21), `packed` for one without padding, or `union` for one with overlapping fields. A union has no other layout modifiers. Its fields all have offset zero, and its size is the largest field size rounded up to the largest field alignment. `vector [4]float32` describes the elements of a vector in a program without vectors, whose size is its alignment too. `slice T` and `dynamic T` describe slices and dynamic arrays in strict C by the type of their elements. Two of those are one type when their elements are.

## Functions

```text
func @main_clamp "main.clamp" (%ctx *Context, %xs *[4]int64, %i int64) int64 { !1:10:6
```

The symbol, the name for people, the parameters, the result. Behind it, when there is one: `extern <text>`, a function of C or of assembly by its name there; `import <text>` names the WebAssembly module or Windows library that provides the function; `variadic <n>` behind it when the function takes a variable number of arguments in C behind its first n parameters (`//vare:variadic`, SPEC §14.1): n is at least 1 and no more than the function has here, and the caller says how many arguments there are in the way that the target wants; `export <text>`, a function that C calls, by its name there; `cpu <text>`, the instructions that it may use besides those of every processor; `context %x`, the variable of an exported function that holds the pointer to its context. A line without `{` is of a function whose code is somewhere else.

The variables come first, `var %x <type>`: each starts with every byte 0. `temp` behind a type is for a variable that the compiler made for one value, which does not change once it is set. Then come the statements.

## Statements

They run in the order of the lines. Whatever changes memory or can end the program is a statement.

| | |
|---|---|
| `<place> = <value>` | stores the value in the place |
| `<place> = call <value>(<values>)`, `call <value>(<values>)` | calls the function whose address the value is, and stores the result in the place, which is a variable of the function, or drops it. `site <n>` behind it: which entry of the table of `site` lines the call is |
| `<place> = atomic <word>(<address>, <values>)`, `atomic ...` | one operation on the value at the address that no other thread sees half done: `load`, `store`, `swap`, `add` (gives the sum), `and`, `or` (give the value from before), `cas` (stores the second value when the one there is the first, and says whether). `registerload` and `registerstore` are one ordinary instruction that is never left out or moved (`unsafe.Load`, `unsafe.Store`) |
| `notnil <pointer>` | ends the program as `panic NilPointer()` does when the pointer is 0; `at <n>` may stand behind it, as behind a `panic`. Only a program with the safety profile has it (SPEC §22.8, SP-10), in front of each statement that follows a pointer of the source |
| `if <value> {` ... `} else {` ... `}` | the first statements when the value is `true`, the others when not; there may be no `else` |
| `loop <label> {` ... `}` | the statements again and again |
| `block <label> {` ... `}` | the statements once |
| `break <label>` | goes on behind the loop or the block with the label, which stands around it |
| `return <value>`, `return` | ends the function |
| `panic <kind>(<values>)` | ends the program through the function of the line `check`, with the number of the kind and up to three values. The kinds, from 1: `DivideByZero`, `IndexOutOfRange`, `SliceOutOfRange`, `NegativeShift`, `Unreachable`, `NilInterface`, `NilFunc`, `StringSliceOutOfRange`, `UintOutOfRange`, `MaxOutOfRange`, `NilPointer`. In a program with a panic handler (SPEC §22.10) `at <n>` stands behind the values: the number, from 1, of the line of the source in a table that the runtime reads. It is a part of the number that the function gets: the kind, and 256 times `n` |

## Places

| | |
|---|---|
| `%x`, `@x` | a variable |
| `(*<value>)` | what the pointer points to |
| `<place>.<field>` | a field. `<field>~<n>` is the field with the index n, from 0, where one before it has the same name |
| `<place>[<value>]` | an element of an array. The index lies in the array: a statement before has looked, or it cannot be wrong |

## Values

Working out a value changes nothing and cannot end the program, so its parts may be worked out in any order.

| | |
|---|---|
| a place | the value that is stored there |
| `&<place>` | its address |
| `12`, `-3` | an `int64` |
| `12:uint8`, `1.5:float32` | a number of another type, in decimal: the shortest one that is read as the same number of 64 bits |
| `true`, `false` | a `bool` |
| `nil:<type>` | the address 0 |
| `bits(0x7ff8000000000001, <type>)` | a constant by its bits: an infinity, a NaN, an address that is a number. Those of a float are of 64 bits |
| `zero(<type>)` | the value with every byte 0 |
| `fn(@x)`, `data(@x)` | the address of the code of a function, and of constant bytes (a `*uint8`) |
| `<word>(<value>)` | an operation on one value: `neg`; `not` of a `bool`; `compl`, every bit turned; `sqrt` of a `float64`, correctly rounded; `bitlen` and `trailingzeros` of a `uint64`, the bits that the number needs and the zeros below its lowest 1 (64 for 0) |
| `(<value> <operation> <value>)` | an operation on two values of one type, with one space on each side of its sign (below) |
| `convert(<type>, <value>)` | the value as another type: between integers the low bits, between an integer and a float the nearest number, and an address as it is. A float that becomes an integer fits |
| `saturate(<type>, <value>)` | a float as an integer that it may not fit: the nearest one, and 0 for a NaN |
| `convert.<word>(<type>, <value>)` | an address as one of another type, with what makes it one, which the value does not depend on: `interface`, `function`, `block`, `source`, `runtime`, `bytes`, `array`, `nothing` (`strict-c/EXCEPTIONS.md`, E-1 to E-7 and E-11) |
| `cpufeatures` | what the processor that the program runs on has, as bits of a `uint32` |

The operations on two values, as SPEC §7.1 says what each gives:

| | |
|---|---|
| `+`, `-`, `*`, `/`, `%` | on integers, wrapping around, and all but `%` on floats. The second of an integer `/` or `%` is never 0 |
| `&`, `\|`, `^`, `&^` | on the bits of integers |
| `<<`, `>>` | the second is a `uint64`, or with `word 32` also a `uint32`, that is below the width of the first; with `?` behind the sign (`<<?`) it may be the width or more. `>>` of a number with a sign fills in the sign |
| `==`, `!=`, `<`, `<=`, `>`, `>=` | a `bool` |
| `+ptr` | the address of the element that is the second value, an `int64`, or with `word 32` an `int32`, behind the first |
| `*high` | the upper 64 bits of the product of two `uint64` |

The start value of a variable (`global`) is a constant, `fn(@x)`, `data(@x)`, the address of another variable as `&@x`, or `list(<type>, ...)` with a value for each field or element of a struct or an array, `_` for one whose bytes are 0. A union starts with zero bytes and its initializer, if any, writes a member when the program starts. In strict C the list of a slice with a type of its own (`slice T`) is of the type `Slice`, whose parts lie in the same places.

## What each operation does

The validator (`varecheck`, SPEC §22.5) works out every value of a statement as a term, a number of 64 bits, and compares it with what the code works out. Here a term is written with the operations of 64 bits that wrap around: `x + y`, `x * y`, `x & y`, `x << n` and the like. `x / y` and `x % y` cut towards zero, `x /s y` and `x %s y` are those of numbers with a sign, `x >>s n` fills in the sign, and `x < y`, `x <s y` are 1 or 0. `c ? x : y` is x when c is 1, and y when it is 0. `mem[a, n]` is what the memory has at the address a, n bytes with zeros above them, before the statement changes anything.

**A value of a type** is all 64 bits: `extend(T, x)` is the lowest bytes of x, as many as T has, with their sign above them when T has one and with zeros when not. A `bool` is 0 or 1, an address its number (with `word 32` it lies below 2^32, and what a comparison, a `convert` to a number and the memory have of it is its lowest 4 bytes), a `float64` its bits, a `float32` its bits with zeros above.

| | |
|---|---|
| a constant | `extend(T, n)`, `nil:T` and `zero(T)` are 0; a constant of the type `float32` is the number that is written, rounded to a `float32` |
| `%x`, `@x` as a place | the address where the variable lies |
| `(*p)` | the address that p is |
| `p.f` | the address of p, and the offset of the field |
| `p[i]` | the address of p, and `i * size of an element` |
| a place as a value | `extend(T, mem[address, size of T])` |
| `&p`, `fn(@x)`, `data(@x)` | the address |
| `neg(x)` | `extend(T, 0 - x)`; of a float x with the bit of its sign turned |
| `not(x)` | `x ^ 1` |
| `compl(x)` | `extend(T, x ^ -1)` |
| `sqrt(x)` | the root, as IEEE 754 rounds it |
| `bitlen(x)` | `(x == 0 ? -1 : the place of the highest 1 of x) + 1` |
| `trailingzeros(x)` | `x == 0 ? 64 : the place of the lowest 1 of x` |
| `x + y`, `x - y`, `x * y`, `x & y`, `x \| y`, `x ^ y` of integers | `extend(T, ...)` of the same operation |
| `x &^ y` | `x & (y ^ -1)` |
| `x / y`, `x % y` without a sign | `extend(T, x / y)`, `extend(T, x % y)` |
| `x / y`, `x % y` with a sign | `extend(T, y == -1 ? 0 - x : x /s y)`, `extend(T, y == -1 ? 0 : x %s y)`: the smallest number divided by -1 is itself again |
| `x << n`, `x >> n` | `extend(T, x << n)`, `extend(T, x >> n)`, or with `>>s` for a type with a sign; n is below the width |
| `x <<? n` | `extend(T, n < 64 ? x << n : 0)`: for a smaller type a count from its width to 63 shifts everything out of its bytes |
| `x >>? n` | `extend(T, n < 64 ? x >> n : 0)`; with a sign `extend(T, x >>s (63 < n ? 63 : n))` |
| `x == y`, `x < y` and the others, of integers | 1 or 0; `<s` for a type with a sign, and `<` for every other one, an address and a `bool` included |
| the same of floats | as IEEE 754 has them: with a NaN `!=` is 1 and all others are 0 |
| `x + y`, `x - y`, `x * y`, `x / y` of floats | the operation of IEEE 754 of the type, rounded by itself. The bits of a NaN are open |
| `x *high y` | the upper half of the product of 128 bits, without a sign |
| `p +ptr i` | `p + i * size of what p points to`; for a `ptr` the size is 1. The element is one of the same object |
| `convert(T, x)` between integers, truth values and addresses | `extend(T, x)`. A reason (`convert.source`) changes nothing |
| `convert(T, x)` between floats | the same number, rounded to T |
| `convert(T, x)` of an integer to a float | the nearest float. Of a `uint64` with its highest bit set it is `h + h`, where h is the float of `(x >> 1) \| (x & 1)`, a number with a sign: the bit that is lost takes part in the rounding, so that the sum is the nearest float of x |
| `convert(T, x)` of a float to an integer | the integer, cut; x fits. For a `uint64` and x from 2^63 on it is the one of `x - 2^63` with the highest bit set |
| `saturate(T, x)` | `x is a NaN ? 0 : x <= the least number of T ? that : x >= the largest one ? that : convert(T, x)`; the largest one of 64 bits is compared as 2^63 or 2^64, which is the next float |
| `cpufeatures` | what the function `vr_cpu_features` of the runtime gives, a `uint32` |

**The statements.** All values of a statement are worked out before it changes anything.

| | |
|---|---|
| `p = x` | writes `size of T` bytes at the address of p. A struct or an array is the bytes at its address, or zeros for `zero(T)`: they are written from the first to the last. Two places of one type are the same place, or they do not lie over each other |
| `%x = call f(...)`, `call f(...)` | calls the function at the address with the values, in the order of the parameters; a struct or an array is a copy that the caller made, and the function does not change it. When the function has come back the result is written to the variable, which is always one of the function itself. A struct or an array is written there by the called function, as the last thing that it does |
| `%x = atomic ...`, `atomic ...` | one change of the memory at the address, which gives what was there: `load` and `registerload` give that; `store`, `registerstore` and `swap` write the value; `add`, `and`, `or` write the sum, `and`, `or` of what was there and the value, and `add` gives the sum; `cas` writes its second value when what was there is the first one, and gives 1 then and 0 when not. The result is written as that of a call |
| `if`, `loop`, `block`, `break` | change nothing; the condition of an `if` is 1 or 0 |
| `return x` | ends the function with the value; a struct or an array is written to the address that the caller gave. A function with a result never comes to its last line without a `return` |
| `panic K(a, b, c)` | calls the function of the line `check` with the context, the number of the kind, and the three values, 0 for one that is not there. It does not come back. In a function without a context, or a program without that line, the program stops at once. The context is what the line of the function names behind `context`, or else its first parameter when that is a `*Context` |

## What is not in it

Vectors: the checked mode has loops in their place (SPEC §22.4), and `WriteFile` refuses a program with one. The names and the types that a debugger shows (`-debug`). The text of the source files.

What the reader checks is what it needs to make a program of the file: that every name is known, that a place has the parts that are named, and the layouts. That the statements fit their types is shown by the validator, not here.

## C source layout, version 1

A checked C project accompanies the unmodified version 2 lowered file with `<file>.units`. Both the backend and the independent reader use that pair. The layout records source selection, including empty units and the positions of global declarations, which executable operations alone cannot recover. The frontend and source selector remain trusted under §22.5.

The layout is compact JSON using Go `encoding/json` string escaping, in the field order below, with no trailing newline. Absent lists have the value `null`. Re-encoding must produce the same bytes. This rejects unknown and repeated fields. File numbers start at one in the lowered `file` table.

| Field | Meaning |
| --- | --- |
| `Version` | Integer 1 |
| `Release` | Whether the build requested the release policy |
| `Sources` | Selected units sorted strictly by `Path`. Each has `Path` (project relative, §16.8) and `File` (unique positive file number). This includes the test driver's `support/test.c` when selected. |
| `Globals` | One file number per lowered global, in order. Zero means no source declaration. |
| `Other` | Strictly sorted paths of external C, foreign adapters, platform glue and assembly, in the existing evidence boundary of `written`. These inputs are accounted for separately. |

Every function with a body uses its own lowered position, including closures and generic instances. File zero places a generated function in `support/helpers.c`. Every block of bytes and every defined global with file zero belongs to `support/metadata.c`. The program has `support/entry.c` and, when there is a `thread` line, `support/threads.c`. An initializer is a function like any other. Its position determines its owner. Its calls and their order are still those of the lowered operations.

The checked C command requires the layout beside the lowered file and the matching `project.json` at the project root. Retain the complete directory for replay. The native command still takes the lowered file and the executable or object alone.
