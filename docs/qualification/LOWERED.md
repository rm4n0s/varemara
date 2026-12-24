# The lowered form as a file

The lowered form (SPEC §16.2) is a program with everything that is special to Varemara written out as plain operations. In the checked mode (SPEC §22.4) the compiler writes it into a file, the backend reads the program from that file and from nothing else, and so does the validator. This document is the format of the file, version 1. `internal/lower` writes it (`WriteFile`) and reads it (`ReadFile`); a file that was read and is written again is the same, byte for byte.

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

is this file, without the seven types of the runtime that every file starts with (the last line counts them):

```lowered
varemara lowered 1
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

The file is text in ASCII. Every line ends with a line feed, and says one thing; the tabs in front of it show how deep it stands and mean nothing. The first line is `varemara lowered 1`, with the version of the format. A reader refuses any other.

| A line starts with | and says |
|---|---|
| `file <n> <name>` | the source file with the number n, from 1, for the positions |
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

Behind the alignment there may be: `builtin`, for the structs of the runtime (SPEC §21); `packed`, for one without padding (`//vare:packed`); `vector [4]float32`, for the elements of a vector in a program without vectors, whose size is its alignment too; `slice T` and `dynamic T`, for a slice and a dynamic array in strict C, by the type of their elements. Two of those are one type when their elements are.

## Functions

```text
func @main_clamp "main.clamp" (%ctx *Context, %xs *[4]int64, %i int64) int64 { !1:10:6
```

The symbol, the name for people, the parameters, the result. Behind it, when there is one: `extern <text>`, a function of C or of assembly by its name there, and `variadic <n>` behind it when the function takes a variable number of arguments in C behind its first n parameters (`//vare:variadic`, SPEC §14.1): n is at least 1 and no more than the function has here, and the caller says how many arguments there are in the way that the target wants; `export <text>`, a function that C calls, by its name there; `cpu <text>`, the instructions that it may use besides those of every processor; `context %x`, the variable of an exported function that holds the pointer to its context. A line without `{` is of a function whose code is somewhere else.

The variables come first, `var %x <type>`: each starts with every byte 0. `temp` behind a type is for a variable that the compiler made for one value, which does not change once it is set. Then come the statements.

## Statements

They run in the order of the lines. Whatever changes memory or can end the program is a statement.

| | |
|---|---|
| `<place> = <value>` | stores the value in the place |
| `<place> = call <value>(<values>)`, `call <value>(<values>)` | calls the function whose address the value is, and stores the result, or drops it. `site <n>` behind it: which entry of the table of `site` lines the call is |
| `<place> = atomic <word>(<address>, <values>)`, `atomic ...` | one operation on the value at the address that no other thread sees half done: `load`, `store`, `swap`, `add` (gives the sum), `and`, `or` (give the value from before), `cas` (stores the second value when the one there is the first, and says whether). `registerload` and `registerstore` are one ordinary instruction that is never left out or moved (`unsafe.Load`, `unsafe.Store`) |
| `if <value> {` ... `} else {` ... `}` | the first statements when the value is `true`, the others when not; there may be no `else` |
| `loop <label> {` ... `}` | the statements again and again |
| `block <label> {` ... `}` | the statements once |
| `break <label>` | goes on behind the loop or the block with the label, which stands around it |
| `return <value>`, `return` | ends the function |
| `panic <kind>(<values>)` | ends the program through the function of the line `check`, with the number of the kind and up to three values. The kinds, from 1: `DivideByZero`, `IndexOutOfRange`, `SliceOutOfRange`, `NegativeShift`, `Unreachable`, `NilInterface`, `NilFunc`, `StringSliceOutOfRange`, `UintOutOfRange`, `MaxOutOfRange` |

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
| `<<`, `>>` | the second is a `uint64` that is below the width of the first; with `?` behind the sign (`<<?`) it may be the width or more. `>>` of a number with a sign fills in the sign |
| `==`, `!=`, `<`, `<=`, `>`, `>=` | a `bool` |
| `+ptr` | the address of the element that is the second value, an `int64`, behind the first |
| `*high` | the upper 64 bits of the product of two `uint64` |

The start value of a variable (`global`) is a constant, `fn(@x)`, `data(@x)`, the address of another variable as `&@x`, or `list(<type>, ...)` with a value for each field or element of a struct or an array, `_` for one whose bytes are 0.

## What is not in it

Vectors: the checked mode has loops in their place (SPEC §22.4), and `WriteFile` refuses a program with one. The names and the types that a debugger shows (`-debug`). The text of the source files.

What the reader checks is what it needs to make a program of the file: that every name is known, that a place has the parts that are named, and the layouts. That the statements fit their types is shown by the validator, not here.
