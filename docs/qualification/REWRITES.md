# The rewrite rules

A rewrite rule replaces one piece of code by another that does the same: a multiplication by a power of two by a shift, a check that a constant decides by nothing (SPEC §22.6). This document has them all. `internal/rewrite/rules.go` has them as values, and the lowering and the backends ask that table at the places named here.

**In the checked mode the backends use none of them** (SPEC §22.4), so the validator needs none: `TestShapesOfConstants` in `internal/native/amd64` and in `internal/cgen` checks that nothing asks the table, and that each shape stays the same for the constants 0, 1, -1, 2, a higher power of two and the limits of each type. The rules of `internal/lower` stay there: they come before the lowered form, which is where the validator starts. `TestRules` in `internal/build` has the list of those.

**How to read a rule.** The first line is the code that an operation would have, the second one the code that is written. `x`, `y`, `z`, `p` and `q` are any values, `c` and `s` are constants, and `d` is a constant that the compiler works out from those. The line `when` has the condition on the constants: the table works it out each time that a place asks, for the constants that it has, so `d` is never wrong because a function was. The line `given` has what the place that asks must know. Numbers wrap around as SPEC §7.1 says, and `bits` is the width of the type.

**The proof.** `TestEveryValue` in `internal/rewrite` works out both sides for each type that a rule holds for: with every value when there are at most 2^21 cases, otherwise with the values at the powers of two and at the limits. The first is the proof of a rule about truth values alone. For any other rule, and for all its types, the file of the rule in `internal/rewrite/smt` asks the solver `z3` whether the two sides differ for some value, and the answer must be `unsat`. The rules write these files themselves. `TestEveryRuleHasItsProof` compares this document with the rules and fails for one that has neither proof. What a proof says is that the two trees are equal; that a place writes the code of the second line is for the tests of the backends, which run every test program with the rules, and in the checked mode without those of the backends.

## Constants of the lowering

The language works out the operations of the source on constants itself (SPEC §7). These are the ones that the lowering puts beside a constant of the source: a check of an index, a conversion to `int`, the length of a part.

### fold-compare

    c ~ s
    d
    when d == (c ~ s)

A check that a constant decides: of a constant index in an array or in a constant string (`folds`, called by `index`), of a constant divisor against 0 (`arith`), of two constant bounds of a slice (`sliceExpr`), and of a constant count of a shift against a negative one (`shiftConst`). The check is left out only when the result says that it cannot fail. In `internal/lower/rules.go`.

Proof: `smt/fold-compare.smt2`.

### fold-convert

    T(c)
    d
    when d == T(c)

A constant index, bound, length or count that is not an `int` or a `uint` yet (`toInt`, `toUint` and `convertConst` in `internal/lower/rules.go`).

Proof: `smt/fold-convert.smt2`.

### fold-subtract

    c - s
    d
    when d == (c - s)

The length and the capacity of a part between two constant bounds (`sub` in `internal/lower/rules.go`).

Proof: `smt/fold-subtract.smt2`.

### fold-offset

    x + (c * s)
    x + d
    when d == (c * s)

The distance of an element with a constant index is a number in the instruction, or added as one (`distance` in `internal/native/amd64/rules.go`). `s` is the size of an element.

Proof: `smt/fold-offset.smt2`.

## Operations that do nothing

### subtract-zero

    x - c
    x
    when c == 0

The length and the capacity of a part that starts at 0 (`sub` in `internal/lower/rules.go`).

Proof: `smt/subtract-zero.smt2`.

### offset-zero

    x + (c * s)
    x
    when c == 0

The element with the index 0: nothing is added to the address (`atStart` in `internal/lower/rules.go`, `distance` in `internal/native/amd64/rules.go`).

Proof: `smt/offset-zero.smt2`.

### offset-of-nothing

    x + (y * s)
    x
    when s == 0

An element without a size, with any index: all of them stand in one place (`plainBinary` in `internal/cgen/strict_plain.go`, `scaled` in `internal/native/amd64/place.go`).

Proof: `smt/offset-of-nothing.smt2`.

### shift-left-zero

    x << c
    x
    when c == 0

`shiftConst` in `internal/native/amd64/expr.go`, and `shiftLeft` in `rules.go` there for what a multiplication by 1 has become.

Proof: `smt/shift-left-zero.smt2`.

### shift-right-zero

    x >> c
    x
    when c == 0

`shiftConst` in `internal/native/amd64/expr.go`, and `shiftRight` in `rules.go` there for what a division by 1 has become.

Proof: `smt/shift-right-zero.smt2`.

### assign-itself

    x = x
    x

An assignment of a variable to itself, for which a C compiler would warn (`plainStmt` in `internal/cgen/strict_plain.go`). The left side of the rule is the value that `x` has afterwards. Its type does not matter, structs included.

Proof: `smt/assign-itself.smt2`.

## Operations that become cheaper ones

`plain` in front of an operation means what the instruction of the processor does, or the operator of C. It gives nothing at all for some values, which a proof has to rule out: `plain/` and `plain%` for a divisor of 0 and for the least number by -1, `plain<<` and `plain>>` for a count of the width or more. The operations without it are those of SPEC §7.1, which give something for every value.

### multiply-power-of-two

    x * c
    x plain<< d
    when (d < bits) & (c == (1 << d))

`times` in `internal/native/amd64/place.go`: a multiplication by a constant, and by the size of an element that no address can multiply by.

Proof: `smt/multiply-power-of-two.smt2`.

### divide-power-of-two

    x / c
    x plain>> d
    when (d < bits) & (c == (1 << d))

`divide` in `internal/native/amd64/expr.go`, for numbers without a sign.

Proof: `smt/divide-power-of-two.smt2`.

### remainder-power-of-two

    x % c
    x & d
    when (c != 0) & (((c & d) == 0) & (d == (c - 1)))

`divide` in `internal/native/amd64/expr.go`, for numbers without a sign.

Proof: `smt/remainder-power-of-two.smt2`.

### divide-plain

    x / c
    x plain/ c
    when (c != 0) & (c != ^0)

The way of its own for the divisor -1 is left out (`divide` in `internal/native/amd64/expr.go`).

Proof: `smt/divide-plain.smt2`.

### remainder-plain

    x % c
    x plain% c
    when (c != 0) & (c != ^0)

The same for a remainder.

Proof: `smt/remainder-plain.smt2`.

### shift-left-plain

    x << c
    x plain<< c
    when c < bits

The care for a large count is left out: `shiftConst` in `internal/lower/rules.go`, which writes `<<` in place of `<<?` ([LOWERED.md](LOWERED.md)), `shiftConst` in `internal/native/amd64/expr.go`, `vecShiftConst` in `vector.go` there.

Proof: `smt/shift-left-plain.smt2`.

### shift-right-plain

    x >> c
    x plain>> c
    when c < bits

The same for a shift to the right.

Proof: `smt/shift-right-plain.smt2`.

### shift-left-all

    x << c
    0
    when c >= bits

`shiftConst` in `internal/native/amd64/expr.go`. `vecShiftConst` in `vector.go` there gives the instruction for vectors the count 255, which makes every element 0.

Proof: `smt/shift-left-all.smt2`.

### shift-right-all

    x >> c
    0
    when c >= bits

The same for a shift to the right of numbers without a sign.

Proof: `smt/shift-right-all.smt2`.

### shift-right-signs

    x >> c
    x plain>> d
    when (c >= bits) & (d == (bits - 1))

The same for numbers with a sign, of which copies of the sign are left.

Proof: `smt/shift-right-signs.smt2`.

## Comparisons

`~` is one of `==`, `!=`, `<`, `<=`, `>` and `>=`: `opposite~` is the one that is true when `~` is false, `mirrored~` the one that says the same of the two sides changed around. `T(x)` is a value of the smaller type `From` (or of the same one) as one of the type `T`; `least` and `greatest` are the limits of `From`.

### compare-zero

    x ~ c
    (x & x) ~ 0
    when c == 0

`test eax, eax` in place of `cmp eax, 0` (`compare` in `internal/native/amd64/expr.go`): the processor compares `x & x` with 0.

Proof: `smt/compare-zero.smt2`.

### compare-mirrored

    x ~ y
    y mirrored~ x

A constant on the left side of a comparison (`foregone` in `internal/cgen/strict_plain.go`), and `x > limit` as `limit < x` (`neverAbove` in `internal/lower/rules.go`).

Proof: `smt/compare-mirrored.smt2`.

### compare-itself

    x ~ x
    d
    when d == (0 ~ 0)

A comparison of a value with itself (`foregone` in `internal/cgen/strict_plain.go`), for anything but floats: a NaN is not equal to itself.

Proof: `smt/compare-itself.smt2`.

### order-beyond-limits

    T(x) ~ c
    d
    when (d == (T(least) ~ c)) & (d == (T(greatest) ~ c))

A comparison whose result the type of `x` decides, as `u >= 0`, for which a C compiler would warn (`foregone` in `internal/cgen/strict_plain.go`); and the check that a bound of 0 is above no other one (`neverAbove` in `internal/lower/rules.go`).

Proof: `smt/order-beyond-limits.smt2`.

### equal-beyond-limits

    T(x) ~ c
    d
    when ((c < T(least)) | (c > T(greatest))) & (d == (0 ~ 1))

A value that is compared with a number outside its type (`foregone` in `internal/cgen/strict_plain.go`).

Proof: `smt/equal-beyond-limits.smt2`.

### equal-too-exact

    T(x) ~ c
    d
    when (T(From(c)) != c) & (d == (0 ~ 1))

A `float32` that is compared as a `float64` with a number that no `float32` is, as `float64(f) == 0.1` (`foregone` in `internal/cgen/strict_plain.go`). `From(c)` is `c` rounded to a `float32`.

Proof: `smt/equal-too-exact.smt2`.

### address-not-nil

    x ~ c
    d
    when (c == 0) & (d == (0 ~ 1))
    given x != 0

The address of a variable or of a function that is compared with nil (`foregone` in `internal/cgen/strict_plain.go`). `isAddress` there makes sure of what is given.

Proof: `smt/address-not-nil.smt2`.

### not-compare

    !(x ~ y)
    x opposite~ y

A condition that is turned: a jump when a comparison is false (`jump` in `internal/native/amd64/expr.go`), and the condition of a loop from the one that leaves it (`negate` in `internal/cgen/strict_flow.go`). It does not hold for floats. For those the native backend asks the processor's flags for the opposite of what a comparison has set, a NaN included, which is no other comparison.

Proof: `smt/not-compare.smt2`.

### not-not

    !!p
    p

`negate` in `internal/cgen/strict_flow.go`.

Proof: every value.

## Conditions

`x`, `y` and `z` stand for any code here, whatever its size: the rules never look into it. Two truth values are enough for a proof. A condition does nothing but give its value, so it does not matter how often it is asked.

### if-true

    if c { x } else { y }
    x
    when c

`jump` in `internal/native/amd64/expr.go`.

Proof: every value.

### if-false

    if c { x } else { y }
    y
    when !c

`jump` in `internal/native/amd64/expr.go`.

Proof: every value.

### if-not

    if !p { x } else { y }
    if p { y } else { x }

`jump` in `internal/native/amd64/expr.go`.

Proof: every value.

### if-and

    if p & q { x } else { y }
    if p { if q { x } else { y } } else { y }

`jump` in `internal/native/amd64/expr.go`: the second side is not worked out when the first one decides.

Proof: every value.

### if-or

    if p | q { x } else { y }
    if p { x } else { if q { x } else { y } }

`jump` in `internal/native/amd64/expr.go`.

Proof: every value.

### if-compare

    if (x ~ y) != false { p } else { q }
    if x ~ y { p } else { q }

The jump behind a comparison reads the flags of the processor, and no truth value is made of them and compared with 0 again (`jump` and `jumpFloats` in `internal/native/amd64`).

Proof: `smt/if-compare.smt2`.

### if-twice

    if p { if p { x } else { z } } else { y }
    if p { x } else { y }

What `min(x, 0)` and `max(x, 0)` ask twice (`plainIf` in `internal/cgen/strict_plain.go`).

Proof: every value.

### if-same

    if p { x } else { x }
    x

The same statement on both sides, behind a condition of variables of the function alone (`plainIf` in `internal/cgen/strict_plain.go`).

Proof: every value.

## Addresses

A place is a number here: where it is.

### place-of-address

    *&x
    x

`direct`, `semi` and `addr` in `internal/native/amd64/place.go`.

Proof: `smt/place-of-address.smt2`.

### address-of-place

    &*x
    x

`value` in `internal/native/amd64/expr.go`, `plainAddress` in `internal/cgen/strict_plain.go`.

Proof: `smt/address-of-place.smt2`.

## Constants in a register

`x` is whatever the register held before.

### zero-by-xor

    c
    x ^ x
    when c == 0

The float 0, and a vector whose bytes are all 0 (`floatConst` in `internal/native/amd64/float.go`, `vecWords` in `vector.go`).

Proof: `smt/zero-by-xor.smt2`.

### ones-by-compare

    c
    ^(x ^ x)
    when c == ^0

A vector whose bits are all 1: a register compared with itself (`vecWords` in `internal/native/amd64/vector.go`).

Proof: `smt/ones-by-compare.smt2`.

## What is no rule

These places look at a constant or at the operation inside another one too, and write the same operation in another form:

| Where | What |
|---|---|
| `operands`, `simple`, `readyVec` and their users in `internal/native/amd64` | the second operand is in memory, in a register or a number in the instruction, by its kind and by whether the number fits 32 bits: the operation is the same, and `TestAllGNU` and `TestAllLLVM` have every form of it (step 29.4) |
| `scaled`, `semi` and `addr` in `internal/native/amd64/place.go` | an address of a register, another one times 1, 2, 4 or 8, and a distance: the sum that the lowered form has, worked out by the processor where it reads or writes |
| `MovRI` in `internal/native/amd64` | the shortest of the three instructions that put a number into a register |
| `vecSplat`, `vecLit` and `vecConst` in `internal/native/amd64/vector.go` | a vector of constants is a constant: the bytes that its elements have in memory |
| `readyVecTo`, `zero` and `assignInt` in `internal/native/amd64` | the zero value of a type has a form by its kind, whatever stands beside it |
| `scan.go` and `largeArg` in `internal/native/amd64` | a variable that is written before it is read does not start as zero, and a struct that nobody can change is passed without a copy: both are decided from the whole function. The checked mode does neither (SHAPES-native.md) |
| `ifStmt` in `internal/native/amd64/stmt.go` | the code of a check that failed stands behind the function |
| `strictFunc` and `neverReturn` in `internal/cgen` | strict C has no jumps: a flag stands for each, the statements that every way out ends with stand once, a loop has the first test of its body as its condition, and a function that never returns says so. The checked mode has its own form for these (SHAPES-c.md) |
| `plainStmts` and `plainAddress` in `internal/cgen/strict_plain.go` | what has no size is not in the C, by its type; and `cpu.Has` is false in strict C, which is written for no processor |
| `constant` in `internal/cgen/expr.go` | the literal of a constant, by its type and its sign |
| `pointerTo` in `internal/lower/slice.go` | a pointer that was given another type and gets its own one back is not converted twice: no conversion between pointers does anything |
| `known` in `internal/lower/cpu.go` | `if cpu.Has(...)` where the answer is known has one side: the language asks for it (SPEC §5.4) |
| the checker (`internal/types/const.go`) | the operations of the source on constants, which are constants by the language (SPEC §7) |
