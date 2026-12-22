# The exceptions of strict C

The places where the C that `-strict-c` writes does not keep a rule of SPEC §22.11, each with its reason. `RULES.tsv`, beside this file, has the rules with what checks each; `internal/testutil` reads both (`ParseRules`, `ParseExceptions`), and `TestStrictC` of `internal/e2e` holds the C of every test program to them.

The file has two parts. The first is the list of the functions of the C library that a hosted program calls (SC-11), a line `` - `name` `` for each; a freestanding program calls none. The second has a heading `### E-<number>: <rule>, <where>` for each exception, numbered from 1, where `<where>` is the function of the backend that writes it, or the flag; the reason stands below it. Where the backend writes an exception into the C, the line has the comment `/* E-<number> */`; an exception that is a flag of the C compiler has its comment in the first lines of the file, beside the line that names the flags.

## The functions of the C library

Step 28.5 writes the list.

## The exceptions

A pointer may become a `void *` everywhere: C11 defines it for a pointer to any object, and nothing is claimed of what lies there. The first eight are the places where a `void *`, a pointer to another type or a number becomes a pointer with a type.

### E-1: SC-6, convert (WhyInterface)

An interface holds values of many types in one word, the address of the value or the value itself, so the word is a `void *`. The code that takes the value out has compared the description of its type before, or was chosen by the Itab of that type: a method called through an interface, a type assertion, the functions `Hash` and `Equal` of a description. The Itab itself is a table of words, a description and then a function for each method.

### E-2: SC-6, convert (WhyFunction)

Two function values of one type may be different functions with different captured variables, so a function value is a word for the code and a word for what it captured (`env`). The caller gives the code the type of the function value; the code gives `env` the struct that the literal was compiled with.

### E-3: SC-6, convert (WhyBlock)

An allocator gives memory for values of any type, and so do the functions of the runtime for maps and dynamic arrays: they get the size and the alignment, and return a `void *`. It becomes a pointer to the type whose size they got, on the line that has the type.

### E-4: SC-6, convert (WhySource)

The program says it: a conversion through `unsafe.Pointer` (SPEC §14.4). The library has them where it works with the system, with memory and with the representation of values.

### E-5: SC-6, convert and strictAddress (WhyRuntime)

The compiler knows a context, a step of the route and the tables of constants as structs of its own, and the package `runtime` declares the same structs in its source. The two have the same fields, which the compiler checks (SPEC §21). The context holds the tree of `destiny` and the token of `cancel` as words, since the runtime knows neither package.

### E-6: SC-6, convert (WhyBytes)

The bytes of a value are read as another type of the same size: a struct converted to another struct type with the same fields (SPEC §5), a vector as one with elements of another width, a float as the integer with its bits in the metadata of an error.

### E-7: SC-6, convert (WhyArray)

A slice of an array that is reached through a pointer: the address of the array becomes the one of its first element, which C11 defines (6.7.2.1). Written as the address of the element it would read through a pointer that may be nil.

### E-8: SC-6, reflectCall and callShape

A call through `reflect` has its arguments in a table of words, and the address of the function as a word. The function that makes the call was written for the signature that the description of the function names (SPEC §16.5).

### E-9: SC-6, AsanHooks

What the program and the address sanitizer tell each other, in a program built with `-sanitize`: the address of a range of memory, rounded to the eight bytes that the sanitizer works with, and the text of a report, which C has as `const char *` and the runtime as bytes.
