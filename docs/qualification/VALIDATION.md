# What the validator shows

`varecheck` compares what a backend wrote in the checked mode with the lowered form of the same build (SPEC §22.5). It is a program of its own under `check/` and `cmd/varecheck`, written from [LOWERED.md](LOWERED.md), [SHAPES-native.md](SHAPES-native.md) and SPEC §21, by somebody who had not read the backends, the assembler or the reader and the writer of the lowered form in the compiler. A test (`check/imports_test.go`) keeps the two apart: neither imports a package of the other.

This document says what the validator takes for granted. Each step of M30 adds its part.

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
| D | The lowest bytes of a value that was put together from two are those of the part that they came from; cutting or extending what is already cut or extended to fewer or as many bytes changes nothing; cutting `x & y`, `x \| y` or a choice is the same operation on the values that are cut; `x & y`, where y has zeros above its lowest bytes, is the same with x cut there | Which bytes come from where is known, and which are zeros; each bit of `&` and `\|` is made of the bits at its own place |
| E | A question about how two values stand to each other (the same, below, less ...) is a set of the ways in which they can: "not", "and" and "or" of two questions about the same two values are what the sets give, and the question from the other side has the ways turned round. The sign of a difference and its overflow together say "less" | Exactly one of the ways holds: five for two integers (the same; below or above, and each of them less or greater with a sign), four for two floats (the same, less, greater, unordered) |
| F | `x & -c`, for a truth value c, is x when c is true, and 0 when not | `-1` has every bit |
| G | A choice between a value and itself is the value; a choice within one side of a choice on the same condition is its own side; a choice on the opposite condition has its sides changed | The condition is the same term, so it has the same value |
