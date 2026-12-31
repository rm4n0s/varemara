# The shapes of the C backend in the checked mode

In the checked mode (SPEC §22.4) the C backend writes one shape of C for each operation of the lowered form. This document has them all, and the grammar of the C that they are made of. The validator is written from it and from [LOWERED.md](LOWERED.md), and not from the backend. It is the counterpart of [SHAPES-native.md](SHAPES-native.md), and its blocks have the same functions where both backends have something to say.

The C is strict C: it keeps the rules SC-1 to SC-12 (SPEC §22.11), and what does not keep one ends with the number of its reason in [EXCEPTIONS.md](strict-c/EXCEPTIONS.md). Strict C by itself leaves out what is not needed and puts together what is the same: a question with one answer, a flag that nothing asks, the end that all ways out of a function have. Here nothing of that is done. What the C of an operation is depends on the operation and on the types of its operands, and never on what the operands are or on what stands beside it.

**How to read a block.** The first part is a function in the format of LOWERED.md, the second one the C of that function. The two are compared token by token (`TestShapes` in `internal/cgen`), so blanks and the ends of lines mean nothing. The lines `#line`, with which the C names the source, are left out here: they stand in front of each line whose place in the source is another one than that of the line before, and say nothing else.

The blocks use these types and names:

```around
type Pair size 16 align 8 {
	a int64 at 0
	b int32 at 8
}
type Large size 72 align 8 {
	words [9]int64 at 0
}
type Lanes size 32 align 32 vector [8]int32 {
	v [8]int32 at 0
}
type Nothing size 0 align 1 {
}
data @text "text"
global @number int64
global @pair Pair
func @runtime_check "runtime.check" (%ctx *Context, %kind int32, %a int64, %b int64, %c int64) void
func @callee "callee" (%ctx *Context, %x int64) int64
func @report "report" (%format *uint8, %x int64, %y float64, %z float64, %last *uint8) int32 extern "report" variadic 1
check @runtime_check
```

## The C that is written

The grammar is in the notation of SPEC §10.1. `Name`, `Number` and `String` are those of C11. Comments may stand between any two tokens. A name of the program may have letters that are not in ASCII, in UTF-8, as C11 (6.4.2.1) lets a compiler take them. A number without a type is an `int`, or a `long` when it needs more.

```ebnf
File        = Head { TypeName } { Struct } PanicProto { Prototype } Panic { Variable } { Function }
              { CallByAddress } Hooks [ ThreadStart ] [ [ Options ] Main ] .

TypeName    = "typedef" Tag Name Name ";" | "typedef" Type "(" "*" Name ")" "(" Types ")" ";" .
Tag         = "struct" | "union" .
Struct      = Tag [ Packed ] Name "{" Field { Field } "}" ";" [ Layout ] .
Field       = [ "_Alignas" "(" Number ")" ] Type Name [ "[" Number "]" ] ";" .
Layout      = "_Static_assert" "(" Check { "&&" Check } "," String ")" ";" .
Check       = ( "sizeof" "(" Name ")" | "_Alignof" "(" Name ")" | "offsetof" "(" Name "," Name ")" ) "==" Number .

Type        = Name | Type "*" .
Types       = "void" | Type { "," Type } .
Parameters  = "void" | Type Name { "," Type Name } [ "," "..." ] .

Prototype   = [ "static" ] Type Name "(" Parameters ")" ";" .
Variable    = [ "static" | "extern" ] [ "const" ] Type Name [ "[" Number "]" ] [ "=" Value ] ";" { MoreName } .
MoreName    = "__asm__" "(" String ")" ";" .
Value       = Expression | [ Cast ] "&" Name [ "." Name "[" Number "]" ] | String | "{" Value { "," Value } "}" .

Function    = [ "static" ] Type Name "(" Parameters ")" "{" { Local } { Statement } [ Return ] "}" .
Local       = [ "volatile" ] Type [ "volatile" ] Name "=" ( Constant | "{" "0" "}" ) ";" .
Return      = "return" Name ";" .

Statement   = Assignment | Call | If | While | Block | Atomic .
Assignment  = Place "=" Expression ";" .
Call        = [ Place "=" [ Cast ] | "(" "void" ")" ] ( Name | "(" Expression ")" ) Arguments ";" .
Arguments   = "(" [ Expression { "," Expression } ] ")" .
If          = "if" "(" ( Expression | Unset ) ")" "{" { Statement } "}" [ "else" "{" { Statement } "}" ] .
While       = "while" "(" ( "true" | Unset ) ")" "{" { Statement } "}" .
Block       = "{" [ Local1 ] { Statement } "}" .
Local1      = Type Name "=" Expression ";" .
Unset       = "!" "(" Name { "||" Name } ")" .

Place       = Name | "(" "*" Expression ")" | Place "." Name | Place "." "a" "[" Expression "]" .
Expression  = Constant | Place | Name Arguments | Cast Expression | Address | Sum | Name .
Cast        = "(" Type ")" .
Address     = Cast "(" "&" Place ")" .
Sum         = "(" Expression "+" Expression ")" .
Constant    = Number | "true" | "false" | "NULL" | "INT64_MIN" | ( "INT64_C" | "UINT64_C" ) "(" Number ")"
            | "(" "-" Constant ")" | Cast Number | Cast "-" Number | Cast "{" "0" "}" .
```

There is no jump, no label, no `for`, no `switch` but the one of the calls by address, and no operator of C on two numbers: each of those is a call of a function of the head. `Head`, `Panic`, `CallByAddress`, `Hooks`, `ThreadStart`, `Options`, `Main` and `Atomic` have parts of their own below. `Packed` is `__attribute__((packed))`.

## The file

The parts of a file come in this order:

1. **The head**, the last part of this document: one text for every program.
2. **The types**: a `typedef` for each struct and each array, then one for each type of the address of a function; then each struct, after the ones that it holds.
3. **The prototypes** of all functions of the lowered form, and in front of them the one of `vr_panic`. A function of C or of assembly has one under its own name, or, when there is a `$` in it, under `vr_c<n>_` and the name with a `_` in place of each `$`, with the name for the linker behind the prototype (E-22), and none when the program itself exports the function (`//vare:export`), whose prototype it then is; when two of the lowered form have one name, the first says the types, and a parameter that is a pointer to different things in them is a `void *`. One that has `variadic <n>` has `...` in place of the parameters behind the first n.
4. **`vr_panic`**, which calls the function of the line `check`.
5. **The variables**: constant bytes with a 0 behind them (a string, or, for more than 4095 bytes, a list of `(uint8_t)<number>`), then the globals with their values. One whose address stands in the value of another one is declared before all of them. Behind a variable with more names (`name` and `endname`) stands a line for each: `__asm__(".globl vr_cover_end\012\011.set vr_cover_end, runtime_cover_counters + 592"); /* E-21 */`, where the number is the size of the variable, and nothing for a `name`. Such a variable is not `static`, so that a C compiler keeps it.
6. **The functions**, in the order of the lowered form.
7. **The calls by address**, when the program has the function `vr_reflect_call`, and the functions with which the runtime tells the address sanitizer something, which do nothing in a build without it.
8. **The start of a thread**, when the lowered form has the function `vr_thread_start`; then, in a build with a sanitizer, the function that the sanitizer asks for its options; and `main`. A freestanding program has none of them.

Everything in the lowered form is written, used or unused. A definition private to its unit is `static`. Shared objects have an `extern` declaration in the shared header and one definition. The source layout and lowered references determine owners and linkage, including exports and additional linker names. See the checked project protocol below.

**Names.** What the program has gets the name of its symbol, and a variable of a function its own name. A name that C or the head uses gets `_` at its end, one that begins as the names of the head do (`vr_`, `INT`, `UINT`, `__`) gets `n_` in front, and one that is taken in its scope gets `_` at its end until it is free. A symbol of more than 31 characters is `v<n>_<symbol>`, cut; `symbols.tsv` beside the C has all of them (SPEC §22.11).

## Types

| Lowered | C |
|---|---|
| `int8` to `int64`, `uint8` to `uint64` | `int8_t` to `int64_t`, `uint8_t` to `uint64_t` |
| `float32`, `float64` | `float`, `double` |
| `bool` | `bool` |
| `ptr`, `*T` | `void *`, `T *` |
| `func(…) R` | `vr_fn_<n>`, a pointer to a function |
| a struct | a struct with its name; the built-in ones are `vr_string`, `vr_slice`, `vr_iface`, `vr_dynamic`, `vr_func`, `vr_frame` and `vr_ctx`; a slice and a dynamic array are `vr_slice_<element>` and `vr_dyn_<element>` |
| a union | a union with its name and a first member `uint8_t vr_union_bytes[<size>]`, followed by the members of the lowered form |
| `[n]T` | `vr_array_<k>`, a struct with the one field `a`, an array of C: so it is a value |

Each struct is followed by a check that C gives it the size, the alignment and the offsets of the lowered form.

Each union has the same layout check, with offset zero for every lowered member. The byte array spans the entire union, so `{0}` initializes every byte and does not depend on the size of the first source member.

C11 has no type without a size. Such a type is a struct with one byte, `uint8_t none`, and an array of no elements a struct with the one field `a`, an array of one element; neither has the check of the layout. No value of it is read or written, and a field or an element of such a type is not in the C; the field behind it has `_Alignas` when it needs that to keep its place.

## A function

The parameters have the types of the lowered form. The variables come first, each with its zero value, as the lowered form says; then `result`, when the function returns something; then the flags. Behind the statements stands `return result;`, when there is a result.

**The flags.** C without a jump leaves nothing in the middle. So each `break` and each `return` sets a flag, and what comes behind it asks the flag:

- `done` says that a `return` ran. A function has it when it has a `return`.
- `left_<label>` says that the loop or the block with the label was left. There is one for each label that a `break` names. It is made `false` in front of the loop or the block.
- A statement **can set** a flag when it is that `break` or `return`, or has one that can in itself; but a loop or a block does not hand on its own flag.
- In a list of statements, all those behind one that can set a flag stand in `if (!(<flags>)) { … }`: the next ones, up to and with the next one that can set a flag, in one such `if`; the ones behind that in another one, one after the other and not one inside the other. It asks all flags that the statements of the list before it can set, in the order in which the function first sets each.
- A loop is `while (!(<flags>)) { … }` with all flags that its statements can set, its own among them, and `while (true)` when there are none.

In a program for Windows a parameter whose type has an alignment above 16, a struct with a vector of 256 bits in it, has the name `vr_p<number>` in the head, and the first variable is a copy of it with the name of the parameter: `Big x = vr_p1;`. The gcc of MinGW passes such a value at a multiple of 16 (its bug 54412), and a variable lies where its type says. Nothing else uses the name in the head.

In a function that calls `setjmp` or the Windows equivalent `vr_jump_save`, the result, flags and scalar locals whose addresses are never taken are `volatile`. C11 (7.13.2.1) gives up the value of a nonvolatile automatic variable that changed after the first return. The validator permits direct reads and writes of a volatile scalar local and refuses a request for its address.

```lowered
func @nothing "nothing" () void {
	return
}
```
```c
static void nothing(void) {
    bool done = false;
    done = true;
}
```

```lowered
func @parameters "parameters" (%a int8, %b uint32, %c float64, %d float32, %e bool, %f ptr) void {
	return
}
```
```c
static void parameters(int8_t a, uint32_t b, double c, float d, bool e, void *f) {
    bool done = false;
    done = true;
}
```

```lowered
func @variables "variables" () void {
	var %a int8
	var %b int64
	var %c Pair
	var %d [3]uint8
	return
}
```
```c
static void variables(void) {
    int8_t a = (int8_t)0;
    int64_t b = INT64_C(0);
    Pair c = {0};
    vr_array_3 d = {0};
    bool done = false;
    done = true;
}
```

```lowered
func @variablesOfAllKinds "variablesOfAllKinds" () void {
	var %a int8
	var %b uint64
	var %c float32
	var %d bool
	var %e ptr
	var %f *Pair
	var %g func(*Context) void
	var %h Pair
	var %i [3]uint8
	var %j Nothing
	return
}
```
```c
static void variablesOfAllKinds(void) {
    int8_t a = (int8_t)0;
    uint64_t b = UINT64_C(0);
    float c = 0x0p+00f;
    bool d = false;
    void *e = NULL;
    Pair *f = NULL;
    vr_fn_1 g = NULL;
    Pair h = {0};
    vr_array_3 i = {0};
    Nothing j = {0};
    bool done = false;
    done = true;
}
```

```lowered
func @smallStruct "smallStruct" (%p Pair) Pair {
	return %p
}
```
```c
static Pair smallStruct(Pair p) {
    Pair result = {0};
    bool done = false;
    result = p;
    done = true;
    return result;
}
```

```lowered
func @structBehindTwo "structBehindTwo" (%p Pair, %q Pair) Pair {
	return %q
}
```
```c
static Pair structBehindTwo(Pair p, Pair q) {
    Pair result = {0};
    bool done = false;
    result = q;
    done = true;
    return result;
}
```

```lowered
func @ifOnly "ifOnly" (%b bool) void {
	if %b {
		@number = 1
	}
}
```
```c
static void ifOnly(bool b) {
    if (b) {
        number = INT64_C(1);
    } else {
    }
}
```

```lowered
func @ifElse "ifElse" (%b bool) void {
	if %b {
		@number = 1
	} else {
		@number = 2
	}
}
```
```c
static void ifElse(bool b) {
    if (b) {
        number = INT64_C(1);
    } else {
        number = INT64_C(2);
    }
}
```

```lowered
func @returnEarly "returnEarly" (%b bool, %x int64) int64 {
	if %b {
		return 1
	}
	@number = %x
	return 2
}
```
```c
static int64_t returnEarly(bool b, int64_t x) {
    int64_t result = INT64_C(0);
    bool done = false;
    if (b) {
        result = INT64_C(1);
        done = true;
    } else {
    }
    if (!(done)) {
        number = x;
        result = INT64_C(2);
        done = true;
    }
    return result;
}
```

```lowered
func @loopAndBreak "loopAndBreak" (%p *bool) void {
	loop L1 {
		if (*%p) {
			break L1
		}
	}
}
```
```c
static void loopAndBreak(bool *p) {
    bool left_L1 = false;
    left_L1 = false;
    while (!(left_L1)) {
        if ((*p)) {
            left_L1 = true;
        } else {
        }
    }
}
```

```lowered
func @blockAndBreak "blockAndBreak" (%b bool) void {
	block L1 {
		if %b {
			break L1
		}
		@number = 1
	}
}
```
```c
static void blockAndBreak(bool b) {
    bool left_L1 = false;
    left_L1 = false;
    {
        if (b) {
            left_L1 = true;
        } else {
        }
        if (!(left_L1)) {
            number = INT64_C(1);
        }
    }
}
```

```lowered
func @loopWithoutEnd "loopWithoutEnd" () void {
	loop L1 {
		@number = 1
	}
}
```
```c
static void loopWithoutEnd(void) {
    while (true) {
        number = INT64_C(1);
    }
}
```

```lowered
func @manyWays "manyWays" (%p *bool, %x int64) int64 {
	loop L1 {
		block L2 {
			if (*%p) {
				break L2
			}
			if (%x == 1) {
				break L1
			}
			if (%x == 2) {
				return 3
			}
			@number = 4
		}
		@number = 5
	}
	return 6
}
```
```c
static int64_t manyWays(bool *p, int64_t x) {
    int64_t result = INT64_C(0);
    bool left_L2 = false;
    bool left_L1 = false;
    bool done = false;
    left_L1 = false;
    while (!(left_L1 || done)) {
        left_L2 = false;
        {
            if ((*p)) {
                left_L2 = true;
            } else {
            }
            if (!(left_L2)) {
                if (vr_eq_s64(x, INT64_C(1))) {
                    left_L1 = true;
                } else {
                }
            }
            if (!(left_L2 || left_L1)) {
                if (vr_eq_s64(x, INT64_C(2))) {
                    result = INT64_C(3);
                    done = true;
                } else {
                }
            }
            if (!(left_L2 || left_L1 || done)) {
                number = INT64_C(4);
            }
        }
        if (!(left_L1 || done)) {
            number = INT64_C(5);
        }
    }
    if (!(done)) {
        result = INT64_C(6);
        done = true;
    }
    return result;
}
```

## Places

| Place | C |
|---|---|
| `%x`, `@x` | its name |
| `(*<value>)` | `(*<value>)` |
| `<place>.<field>` | `<place>.<field>` |
| `<place>[<index>]` | `<place>.a[<index>]` |

`&<place>`, the address as a value, is `(T *)(&<place>)`. The cast is always there: it takes away the `const` of a constant. The address of a field or of an element without a size, which is not in the C, is worked out from the address of what it is a part of, with its offset in bytes; the address of `(*<value>)` without a size is the value.

```lowered
func @addressOfVariable "addressOfVariable" (%x int64) *int64 {
	return &%x
}
```
```c
static int64_t *addressOfVariable(int64_t x) {
    int64_t *result = NULL;
    bool done = false;
    result = (int64_t *)(&x);
    done = true;
    return result;
}
```

```lowered
func @addressOfGlobal "addressOfGlobal" () *int64 {
	return &@number
}
```
```c
static int64_t *addressOfGlobal(void) {
    int64_t *result = NULL;
    bool done = false;
    result = (int64_t *)(&number);
    done = true;
    return result;
}
```

```lowered
func @addressOfTarget "addressOfTarget" (%p *int64) *int64 {
	return &(*%p)
}
```
```c
static int64_t *addressOfTarget(int64_t *p) {
    int64_t *result = NULL;
    bool done = false;
    result = (int64_t *)(&(*p));
    done = true;
    return result;
}
```

```lowered
func @addressOfField "addressOfField" (%p *Pair) *int32 {
	return &(*%p).b
}
```
```c
static int32_t *addressOfField(Pair *p) {
    int32_t *result = NULL;
    bool done = false;
    result = (int32_t *)(&(*p).b);
    done = true;
    return result;
}
```

```lowered
func @addressOfElement "addressOfElement" (%p *[10]Pair, %i int64) *Pair {
	return &(*%p)[%i]
}
```
```c
static Pair *addressOfElement(vr_array_3 *p, int64_t i) {
    Pair *result = NULL;
    bool done = false;
    result = (Pair *)(&(*p).a[i]);
    done = true;
    return result;
}
```

```lowered
func @addressOfNothing "addressOfNothing" (%p *[4]Nothing, %i int64) *Nothing {
	return &(*%p)[%i]
}
```
```c
static Nothing *addressOfNothing(vr_array_3 *p, int64_t i) {
    Nothing *result = NULL;
    bool done = false;
    result = (Nothing *)((uint8_t *)p + INT64_C(0)); /* E-11 */
    done = true;
    return result;
}
```

## Values

A constant has its type: `INT64_C(7)`, `UINT64_C(7)`, `(int32_t)-7`, a float in hexadecimal, which is exact, with `f` behind it for a `float`; a negative number of 64 bits and a negative float stand in parentheses, and the smallest `int64` is `INT64_MIN`. The zero value of a struct or an array is `(T){0}`; so is each value of a type without a size, whatever it is in the lowered form. A constant pointer that is not nil is its number, with a cast.

The value in a place is the place. The address of a function is its name, and that of constant bytes is `(uint8_t *)<name>`. `cpufeatures` is `(uint32_t)0`: the C is for no processor.

```lowered
func @constantSmall "constantSmall" () int64 {
	return 7
}
```
```c
static int64_t constantSmall(void) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = INT64_C(7);
    done = true;
    return result;
}
```

```lowered
func @constantNegative "constantNegative" () int32 {
	return -7:int32
}
```
```c
static int32_t constantNegative(void) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = (int32_t)-7;
    done = true;
    return result;
}
```

```lowered
func @constantLarge "constantLarge" () int64 {
	return 81985529216486895
}
```
```c
static int64_t constantLarge(void) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = INT64_C(81985529216486895);
    done = true;
    return result;
}
```

```lowered
func @constantNegative64 "constantNegative64" () int64 {
	return -7
}
```
```c
static int64_t constantNegative64(void) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = (-INT64_C(7));
    done = true;
    return result;
}
```

```lowered
func @constantLeast "constantLeast" () int64 {
	return -9223372036854775808
}
```
```c
static int64_t constantLeast(void) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = INT64_MIN;
    done = true;
    return result;
}
```

```lowered
func @constantFloat "constantFloat" () float64 {
	return 1.5:float64
}
```
```c
static double constantFloat(void) {
    double result = 0x0p+00;
    bool done = false;
    result = 0x1.8p+00;
    done = true;
    return result;
}
```

```lowered
func @constantFloat32 "constantFloat32" () float32 {
	return 1.5:float32
}
```
```c
static float constantFloat32(void) {
    float result = 0x0p+00f;
    bool done = false;
    result = 0x1.8p+00f;
    done = true;
    return result;
}
```

```lowered
func @constantNegativeFloat "constantNegativeFloat" () float64 {
	return -2.5:float64
}
```
```c
static double constantNegativeFloat(void) {
    double result = 0x0p+00;
    bool done = false;
    result = (-0x1.4p+01);
    done = true;
    return result;
}
```

```lowered
func @constantTrue "constantTrue" () bool {
	return true
}
```
```c
static bool constantTrue(void) {
    bool result = false;
    bool done = false;
    result = true;
    done = true;
    return result;
}
```

```lowered
func @zeroValue "zeroValue" () float64 {
	return zero(float64)
}
```
```c
static double zeroValue(void) {
    double result = 0x0p+00;
    bool done = false;
    result = 0x0p+00;
    done = true;
    return result;
}
```

```lowered
func @addressOfFunction "addressOfFunction" () func(*Context, int64) int64 {
	return fn(@callee)
}
```
```c
static vr_fn_1 addressOfFunction(void) {
    vr_fn_1 result = NULL;
    bool done = false;
    result = callee;
    done = true;
    return result;
}
```

```lowered
func @addressOfData "addressOfData" () *uint8 {
	return data(@text)
}
```
```c
static uint8_t *addressOfData(void) {
    uint8_t *result = NULL;
    bool done = false;
    result = (uint8_t *)text;
    done = true;
    return result;
}
```

```lowered
func @load_int8 "load_int8" (%p *int8) int8 {
	return (*%p)
}
```
```c
static int8_t load_int8(int8_t *p) {
    int8_t result = (int8_t)0;
    bool done = false;
    result = (*p);
    done = true;
    return result;
}
```

```lowered
func @load_uint32 "load_uint32" (%p *uint32) uint32 {
	return (*%p)
}
```
```c
static uint32_t load_uint32(uint32_t *p) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = (*p);
    done = true;
    return result;
}
```

```lowered
func @load_float64 "load_float64" (%p *float64) float64 {
	return (*%p)
}
```
```c
static double load_float64(double *p) {
    double result = 0x0p+00;
    bool done = false;
    result = (*p);
    done = true;
    return result;
}
```

```lowered
func @load_bool "load_bool" (%p *bool) bool {
	return (*%p)
}
```
```c
static bool load_bool(bool *p) {
    bool result = false;
    bool done = false;
    result = (*p);
    done = true;
    return result;
}
```

```lowered
func @load_ptr "load_ptr" (%p *ptr) ptr {
	return (*%p)
}
```
```c
static void *load_ptr(void **p) {
    void *result = NULL;
    bool done = false;
    result = (*p);
    done = true;
    return result;
}
```

```lowered
func @cpuFeatures "cpuFeatures" () uint32 {
	return cpufeatures
}
```
```c
static uint32_t cpuFeatures(void) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = (uint32_t)0;
    done = true;
    return result;
}
```

## Operations

An operation is a call of a function of the head: `vr_<operation>_<type>`, with the type of the first operand as `s8` to `s64` for a number with a sign, `u8` to `u64` for one without, `f32`, `f64`, `bool`, or `ptr` for any address.

| Operation | Function |
|---|---|
| `neg`, `not`, `compl` | `vr_neg_…`, `vr_not_bool`, `vr_compl_…` |
| `sqrt`, `bitlen`, `trailingzeros` | `vr_sqrt`, `vr_bitlen_u64`, `vr_zeros_u64` |
| `+`, `-`, `*`, `/`, `%` | `vr_add_…`, `vr_sub_…`, `vr_mul_…`, `vr_div_…`, `vr_rem_…` |
| `&`, `\|`, `^`, `&^` | `vr_and_…`, `vr_or_…`, `vr_xor_…`, `vr_andnot_…` |
| `<<`, `>>`, and `<<?`, `>>?` | `vr_shl_…`, `vr_shr_…`: the count is a `uint64_t`, and may be any number |
| `*high` | `vr_mulhigh_u64` |
| `==`, `!=`, `<`, `<=`, `>`, `>=` | `vr_eq_…`, `vr_ne_…`, `vr_lt_…`, `vr_le_…`, `vr_gt_…`, `vr_ge_…`; an address is first made a `uintptr_t` |
| `+ptr` | `(<address> + <number>)`, the one operator of C: the pointer has the type of the elements. For elements without a size it is the address, and the number is not in the C |

```lowered
func @negate "negate" (%x int64) int64 {
	return neg(%x)
}
```
```c
static int64_t negate(int64_t x) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_neg_s64(x);
    done = true;
    return result;
}
```

```lowered
func @negate8 "negate8" (%x int8) int8 {
	return neg(%x)
}
```
```c
static int8_t negate8(int8_t x) {
    int8_t result = (int8_t)0;
    bool done = false;
    result = vr_neg_s8(x);
    done = true;
    return result;
}
```

```lowered
func @negateFloat64 "negateFloat64" (%x float64) float64 {
	return neg(%x)
}
```
```c
static double negateFloat64(double x) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_neg_f64(x);
    done = true;
    return result;
}
```

```lowered
func @negateFloat32 "negateFloat32" (%x float32) float32 {
	return neg(%x)
}
```
```c
static float negateFloat32(float x) {
    float result = 0x0p+00f;
    bool done = false;
    result = vr_neg_f32(x);
    done = true;
    return result;
}
```

```lowered
func @notOf "notOf" (%x bool) bool {
	return not(%x)
}
```
```c
static bool notOf(bool x) {
    bool result = false;
    bool done = false;
    result = vr_not_bool(x);
    done = true;
    return result;
}
```

```lowered
func @complement "complement" (%x uint16) uint16 {
	return compl(%x)
}
```
```c
static uint16_t complement(uint16_t x) {
    uint16_t result = (uint16_t)0;
    bool done = false;
    result = vr_compl_u16(x);
    done = true;
    return result;
}
```

```lowered
func @squareRoot "squareRoot" (%x float64) float64 {
	return sqrt(%x)
}
```
```c
static double squareRoot(double x) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_sqrt(x);
    done = true;
    return result;
}
```

```lowered
func @bitLength "bitLength" (%x uint64) uint64 {
	return bitlen(%x)
}
```
```c
static uint64_t bitLength(uint64_t x) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_bitlen_u64(x);
    done = true;
    return result;
}
```

```lowered
func @trailingZeros "trailingZeros" (%x uint64) uint64 {
	return trailingzeros(%x)
}
```
```c
static uint64_t trailingZeros(uint64_t x) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_zeros_u64(x);
    done = true;
    return result;
}
```

```lowered
func @add "add" (%x int64, %y int64) int64 {
	return (%x + %y)
}
```
```c
static int64_t add(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_add_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @subtract "subtract" (%x int64, %y int64) int64 {
	return (%x - %y)
}
```
```c
static int64_t subtract(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_sub_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @and "and" (%x int64, %y int64) int64 {
	return (%x & %y)
}
```
```c
static int64_t and(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_and_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @or "or" (%x int64, %y int64) int64 {
	return (%x | %y)
}
```
```c
static int64_t or(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_or_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @xor "xor" (%x int64, %y int64) int64 {
	return (%x ^ %y)
}
```
```c
static int64_t xor(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_xor_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @multiply "multiply" (%x int64, %y int64) int64 {
	return (%x * %y)
}
```
```c
static int64_t multiply(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_mul_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @andNot "andNot" (%x int64, %y int64) int64 {
	return (%x &^ %y)
}
```
```c
static int64_t andNot(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_andnot_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @multiplyHigh "multiplyHigh" (%x uint64, %y uint64) uint64 {
	return (%x *high %y)
}
```
```c
static uint64_t multiplyHigh(uint64_t x, uint64_t y) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_mulhigh_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_int8 "add_int8" (%x int8, %y int8) int8 {
	return (%x + %y)
}
```
```c
static int8_t add_int8(int8_t x, int8_t y) {
    int8_t result = (int8_t)0;
    bool done = false;
    result = vr_add_s8(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_int16 "add_int16" (%x int16, %y int16) int16 {
	return (%x + %y)
}
```
```c
static int16_t add_int16(int16_t x, int16_t y) {
    int16_t result = (int16_t)0;
    bool done = false;
    result = vr_add_s16(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_int32 "add_int32" (%x int32, %y int32) int32 {
	return (%x + %y)
}
```
```c
static int32_t add_int32(int32_t x, int32_t y) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_add_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_uint8 "add_uint8" (%x uint8, %y uint8) uint8 {
	return (%x + %y)
}
```
```c
static uint8_t add_uint8(uint8_t x, uint8_t y) {
    uint8_t result = (uint8_t)0;
    bool done = false;
    result = vr_add_u8(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_uint16 "add_uint16" (%x uint16, %y uint16) uint16 {
	return (%x + %y)
}
```
```c
static uint16_t add_uint16(uint16_t x, uint16_t y) {
    uint16_t result = (uint16_t)0;
    bool done = false;
    result = vr_add_u16(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_uint32 "add_uint32" (%x uint32, %y uint32) uint32 {
	return (%x + %y)
}
```
```c
static uint32_t add_uint32(uint32_t x, uint32_t y) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = vr_add_u32(x, y);
    done = true;
    return result;
}
```

```lowered
func @add_uint64 "add_uint64" (%x uint64, %y uint64) uint64 {
	return (%x + %y)
}
```
```c
static uint64_t add_uint64(uint64_t x, uint64_t y) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_add_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @andOfBools "andOfBools" (%x bool, %y bool) bool {
	return (%x & %y)
}
```
```c
static bool andOfBools(bool x, bool y) {
    bool result = false;
    bool done = false;
    result = vr_and_bool(x, y);
    done = true;
    return result;
}
```

```lowered
func @elementOf "elementOf" (%p *Pair, %i int64) *Pair {
	return (%p +ptr %i)
}
```
```c
static Pair *elementOf(Pair *p, int64_t i) {
    Pair *result = NULL;
    bool done = false;
    result = (p + i);
    done = true;
    return result;
}
```

```lowered
func @elementOfNothing "elementOfNothing" (%p *Nothing, %i int64) *Nothing {
	return (%p +ptr %i)
}
```
```c
static Nothing *elementOfNothing(Nothing *p, int64_t i) {
    Nothing *result = NULL;
    bool done = false;
    result = p;
    done = true;
    return result;
}
```

```lowered
func @divide_int64 "divide_int64" (%x int64, %y int64) int64 {
	return (%x / %y)
}
```
```c
static int64_t divide_int64(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_div_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @remainder_int64 "remainder_int64" (%x int64, %y int64) int64 {
	return (%x % %y)
}
```
```c
static int64_t remainder_int64(int64_t x, int64_t y) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_rem_s64(x, y);
    done = true;
    return result;
}
```

```lowered
func @divide_int32 "divide_int32" (%x int32, %y int32) int32 {
	return (%x / %y)
}
```
```c
static int32_t divide_int32(int32_t x, int32_t y) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_div_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @remainder_int32 "remainder_int32" (%x int32, %y int32) int32 {
	return (%x % %y)
}
```
```c
static int32_t remainder_int32(int32_t x, int32_t y) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_rem_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @divide_uint64 "divide_uint64" (%x uint64, %y uint64) uint64 {
	return (%x / %y)
}
```
```c
static uint64_t divide_uint64(uint64_t x, uint64_t y) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_div_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @remainder_uint64 "remainder_uint64" (%x uint64, %y uint64) uint64 {
	return (%x % %y)
}
```
```c
static uint64_t remainder_uint64(uint64_t x, uint64_t y) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_rem_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @divide_uint32 "divide_uint32" (%x uint32, %y uint32) uint32 {
	return (%x / %y)
}
```
```c
static uint32_t divide_uint32(uint32_t x, uint32_t y) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = vr_div_u32(x, y);
    done = true;
    return result;
}
```

```lowered
func @remainder_uint32 "remainder_uint32" (%x uint32, %y uint32) uint32 {
	return (%x % %y)
}
```
```c
static uint32_t remainder_uint32(uint32_t x, uint32_t y) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = vr_rem_u32(x, y);
    done = true;
    return result;
}
```

```lowered
func @shift_left "shift_left" (%x int64, %n uint64) int64 {
	return (%x << %n)
}
```
```c
static int64_t shift_left(int64_t x, uint64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_shl_s64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_leftAny "shift_leftAny" (%x int64, %n uint64) int64 {
	return (%x <<? %n)
}
```
```c
static int64_t shift_leftAny(int64_t x, uint64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_shl_s64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_right "shift_right" (%x uint64, %n uint64) uint64 {
	return (%x >> %n)
}
```
```c
static uint64_t shift_right(uint64_t x, uint64_t n) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_shr_u64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_rightAny "shift_rightAny" (%x uint64, %n uint64) uint64 {
	return (%x >>? %n)
}
```
```c
static uint64_t shift_rightAny(uint64_t x, uint64_t n) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_shr_u64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_rightSigned "shift_rightSigned" (%x int64, %n uint64) int64 {
	return (%x >> %n)
}
```
```c
static int64_t shift_rightSigned(int64_t x, uint64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_shr_s64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_rightSignedAny "shift_rightSignedAny" (%x int64, %n uint64) int64 {
	return (%x >>? %n)
}
```
```c
static int64_t shift_rightSignedAny(int64_t x, uint64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_shr_s64(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_left8Any "shift_left8Any" (%x uint8, %n uint64) uint8 {
	return (%x <<? %n)
}
```
```c
static uint8_t shift_left8Any(uint8_t x, uint64_t n) {
    uint8_t result = (uint8_t)0;
    bool done = false;
    result = vr_shl_u8(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shift_rightSigned16Any "shift_rightSigned16Any" (%x int16, %n uint64) int16 {
	return (%x >>? %n)
}
```
```c
static int16_t shift_rightSigned16Any(int16_t x, uint64_t n) {
    int16_t result = (int16_t)0;
    bool done = false;
    result = vr_shr_s16(x, (uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @shiftBySigned "shiftBySigned" (%x uint32, %n int32) uint32 {
	return (%x << convert(uint64, %n))
}
```
```c
static uint32_t shiftBySigned(uint32_t x, int32_t n) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = vr_shl_u32(x, (uint64_t)(uint64_t)n);
    done = true;
    return result;
}
```

```lowered
func @equal "equal" (%x int32, %y int32) bool {
	return (%x == %y)
}
```
```c
static bool equal(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_eq_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @notEqual "notEqual" (%x int32, %y int32) bool {
	return (%x != %y)
}
```
```c
static bool notEqual(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_ne_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @less "less" (%x int32, %y int32) bool {
	return (%x < %y)
}
```
```c
static bool less(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_lt_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @lessOrEqual "lessOrEqual" (%x int32, %y int32) bool {
	return (%x <= %y)
}
```
```c
static bool lessOrEqual(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_le_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @greater "greater" (%x int32, %y int32) bool {
	return (%x > %y)
}
```
```c
static bool greater(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_gt_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @greaterOrEqual "greaterOrEqual" (%x int32, %y int32) bool {
	return (%x >= %y)
}
```
```c
static bool greaterOrEqual(int32_t x, int32_t y) {
    bool result = false;
    bool done = false;
    result = vr_ge_s32(x, y);
    done = true;
    return result;
}
```

```lowered
func @below "below" (%x uint64, %y uint64) bool {
	return (%x < %y)
}
```
```c
static bool below(uint64_t x, uint64_t y) {
    bool result = false;
    bool done = false;
    result = vr_lt_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @aboveOrEqual "aboveOrEqual" (%x uint64, %y uint64) bool {
	return (%x >= %y)
}
```
```c
static bool aboveOrEqual(uint64_t x, uint64_t y) {
    bool result = false;
    bool done = false;
    result = vr_ge_u64(x, y);
    done = true;
    return result;
}
```

```lowered
func @isNil "isNil" (%p *Pair) bool {
	return (%p == nil:*Pair)
}
```
```c
static bool isNil(Pair *p) {
    bool result = false;
    bool done = false;
    result = vr_eq_ptr((uintptr_t)p, (uintptr_t)NULL);
    done = true;
    return result;
}
```

```lowered
func @isNilFunction "isNilFunction" (%f func(*Context) void) bool {
	return (%f == nil:func(*Context) void)
}
```
```c
static bool isNilFunction(vr_fn_1 f) {
    bool result = false;
    bool done = false;
    result = vr_eq_ptr((uintptr_t)f, (uintptr_t)NULL);
    done = true;
    return result;
}
```

```lowered
func @addFloats "addFloats" (%x float64, %y float64) float64 {
	return (%x + %y)
}
```
```c
static double addFloats(double x, double y) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_add_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @subtractFloats "subtractFloats" (%x float64, %y float64) float64 {
	return (%x - %y)
}
```
```c
static double subtractFloats(double x, double y) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_sub_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @multiplyFloats "multiplyFloats" (%x float64, %y float64) float64 {
	return (%x * %y)
}
```
```c
static double multiplyFloats(double x, double y) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_mul_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @divideFloats "divideFloats" (%x float64, %y float64) float64 {
	return (%x / %y)
}
```
```c
static double divideFloats(double x, double y) {
    double result = 0x0p+00;
    bool done = false;
    result = vr_div_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @addFloats32 "addFloats32" (%x float32, %y float32) float32 {
	return (%x + %y)
}
```
```c
static float addFloats32(float x, float y) {
    float result = 0x0p+00f;
    bool done = false;
    result = vr_add_f32(x, y);
    done = true;
    return result;
}
```

```lowered
func @equalFloats "equalFloats" (%x float64, %y float64) bool {
	return (%x == %y)
}
```
```c
static bool equalFloats(double x, double y) {
    bool result = false;
    bool done = false;
    result = vr_eq_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @lessFloats "lessFloats" (%x float64, %y float64) bool {
	return (%x < %y)
}
```
```c
static bool lessFloats(double x, double y) {
    bool result = false;
    bool done = false;
    result = vr_lt_f64(x, y);
    done = true;
    return result;
}
```

```lowered
func @lessFloats32 "lessFloats32" (%x float32, %y float32) bool {
	return (%x < %y)
}
```
```c
static bool lessFloats32(float x, float y) {
    bool result = false;
    bool done = false;
    result = vr_lt_f32(x, y);
    done = true;
    return result;
}
```

## Conversions

| From, to | C |
|---|---|
| a number, a truth value or an address, to a number without a sign | `(uint8_t)x`; an address is first made a `uintptr_t` |
| the same, to a number with a sign | `vr_s8((uint8_t)x)`: the number with those bits |
| a float, to a number, `convert` and `saturate` | `vr_float_to_s8((double)x)`, `vr_float_to_u8((double)x)`, which give the nearest number when the value does not fit |
| a number or a float, to a float | `(double)x`, `(float)x` |
| an address of an object, to another one | `(T *)x`, with the exception for the reason that the lowered form gives |
| a number to an address, and between the address of a function and that of an object | `(T *)(uintptr_t)x` |

```lowered
func @toInt_int8 "toInt_int8" (%x int64) int8 {
	return convert(int8, %x)
}
```
```c
static int8_t toInt_int8(int64_t x) {
    int8_t result = (int8_t)0;
    bool done = false;
    result = vr_s8((uint8_t)x);
    done = true;
    return result;
}
```

```lowered
func @toInt_int32 "toInt_int32" (%x int64) int32 {
	return convert(int32, %x)
}
```
```c
static int32_t toInt_int32(int64_t x) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_s32((uint32_t)x);
    done = true;
    return result;
}
```

```lowered
func @toInt_uint8 "toInt_uint8" (%x int64) uint8 {
	return convert(uint8, %x)
}
```
```c
static uint8_t toInt_uint8(int64_t x) {
    uint8_t result = (uint8_t)0;
    bool done = false;
    result = (uint8_t)x;
    done = true;
    return result;
}
```

```lowered
func @toInt_uint32 "toInt_uint32" (%x int64) uint32 {
	return convert(uint32, %x)
}
```
```c
static uint32_t toInt_uint32(int64_t x) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = (uint32_t)x;
    done = true;
    return result;
}
```

```lowered
func @toInt_uint64 "toInt_uint64" (%x int64) uint64 {
	return convert(uint64, %x)
}
```
```c
static uint64_t toInt_uint64(int64_t x) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = (uint64_t)x;
    done = true;
    return result;
}
```

```lowered
func @pointerToWord "pointerToWord" (%p *Pair) uint64 {
	return convert.source(uint64, %p)
}
```
```c
static uint64_t pointerToWord(Pair *p) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = (uint64_t)(uintptr_t)p;
    done = true;
    return result;
}
```

```lowered
func @pointerToSigned "pointerToSigned" (%p *Pair) int64 {
	return convert.source(int64, %p)
}
```
```c
static int64_t pointerToSigned(Pair *p) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_s64((uint64_t)(uintptr_t)p);
    done = true;
    return result;
}
```

```lowered
func @wordToPointer "wordToPointer" (%x uint64) *Pair {
	return convert.source(*Pair, %x)
}
```
```c
static Pair *wordToPointer(uint64_t x) {
    Pair *result = NULL;
    bool done = false;
    result = (Pair *)(uintptr_t)x; /* E-4 */
    done = true;
    return result;
}
```

```lowered
func @pointerToPointer "pointerToPointer" (%p *Pair) *Large {
	return convert.source(*Large, %p)
}
```
```c
static Large *pointerToPointer(Pair *p) {
    Large *result = NULL;
    bool done = false;
    result = (Large *)p; /* E-4 */
    done = true;
    return result;
}
```

```lowered
func @pointerToRaw "pointerToRaw" (%p *Pair) ptr {
	return convert(ptr, %p)
}
```
```c
static void *pointerToRaw(Pair *p) {
    void *result = NULL;
    bool done = false;
    result = (void *)p;
    done = true;
    return result;
}
```

```lowered
func @functionToRaw "functionToRaw" (%f func(*Context) void) ptr {
	return convert(ptr, %f)
}
```
```c
static void *functionToRaw(vr_fn_1 f) {
    void *result = NULL;
    bool done = false;
    result = (void *)(uintptr_t)f; /* E-17 */
    done = true;
    return result;
}
```

```lowered
func @rawToFunction "rawToFunction" (%p ptr) func(*Context) void {
	return convert.runtime(func(*Context) void, %p)
}
```
```c
static vr_fn_1 rawToFunction(void *p) {
    vr_fn_1 result = NULL;
    bool done = false;
    result = (vr_fn_1)(uintptr_t)p; /* E-5 */
    done = true;
    return result;
}
```

```lowered
func @toFloat64 "toFloat64" (%x float32) float64 {
	return convert(float64, %x)
}
```
```c
static double toFloat64(float x) {
    double result = 0x0p+00;
    bool done = false;
    result = (double)x;
    done = true;
    return result;
}
```

```lowered
func @toFloat32 "toFloat32" (%x float64) float32 {
	return convert(float32, %x)
}
```
```c
static float toFloat32(double x) {
    float result = 0x0p+00f;
    bool done = false;
    result = (float)x;
    done = true;
    return result;
}
```

```lowered
func @sameFloat "sameFloat" (%x float64) float64 {
	return convert(float64, %x)
}
```
```c
static double sameFloat(double x) {
    double result = 0x0p+00;
    bool done = false;
    result = (double)x;
    done = true;
    return result;
}
```

```lowered
func @intToFloat64 "intToFloat64" (%x int64) float64 {
	return convert(float64, %x)
}
```
```c
static double intToFloat64(int64_t x) {
    double result = 0x0p+00;
    bool done = false;
    result = (double)x;
    done = true;
    return result;
}
```

```lowered
func @smallToFloat32 "smallToFloat32" (%x uint32) float32 {
	return convert(float32, %x)
}
```
```c
static float smallToFloat32(uint32_t x) {
    float result = 0x0p+00f;
    bool done = false;
    result = (float)x;
    done = true;
    return result;
}
```

```lowered
func @unsignedToFloat64 "unsignedToFloat64" (%x uint64) float64 {
	return convert(float64, %x)
}
```
```c
static double unsignedToFloat64(uint64_t x) {
    double result = 0x0p+00;
    bool done = false;
    result = (double)x;
    done = true;
    return result;
}
```

```lowered
func @floatToInt "floatToInt" (%x float64) int64 {
	return convert(int64, %x)
}
```
```c
static int64_t floatToInt(double x) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_float_to_s64((double)x);
    done = true;
    return result;
}
```

```lowered
func @float32ToInt32 "float32ToInt32" (%x float32) int32 {
	return convert(int32, %x)
}
```
```c
static int32_t float32ToInt32(float x) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_float_to_s32((double)x);
    done = true;
    return result;
}
```

```lowered
func @floatToUint64 "floatToUint64" (%x float64) uint64 {
	return convert(uint64, %x)
}
```
```c
static uint64_t floatToUint64(double x) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_float_to_u64((double)x);
    done = true;
    return result;
}
```

```lowered
func @saturate_int8 "saturate_int8" (%x float64) int8 {
	return saturate(int8, %x)
}
```
```c
static int8_t saturate_int8(double x) {
    int8_t result = (int8_t)0;
    bool done = false;
    result = vr_float_to_s8((double)x);
    done = true;
    return result;
}
```

```lowered
func @saturate_int64 "saturate_int64" (%x float64) int64 {
	return saturate(int64, %x)
}
```
```c
static int64_t saturate_int64(double x) {
    int64_t result = INT64_C(0);
    bool done = false;
    result = vr_float_to_s64((double)x);
    done = true;
    return result;
}
```

```lowered
func @saturate_uint32 "saturate_uint32" (%x float64) uint32 {
	return saturate(uint32, %x)
}
```
```c
static uint32_t saturate_uint32(double x) {
    uint32_t result = (uint32_t)0;
    bool done = false;
    result = vr_float_to_u32((double)x);
    done = true;
    return result;
}
```

```lowered
func @saturate_uint64 "saturate_uint64" (%x float64) uint64 {
	return saturate(uint64, %x)
}
```
```c
static uint64_t saturate_uint64(double x) {
    uint64_t result = UINT64_C(0);
    bool done = false;
    result = vr_float_to_u64((double)x);
    done = true;
    return result;
}
```

```lowered
func @saturateFloat32 "saturateFloat32" (%x float32) int32 {
	return saturate(int32, %x)
}
```
```c
static int32_t saturateFloat32(float x) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_float_to_s32((double)x);
    done = true;
    return result;
}
```

## Assignments

`<place> = <value>;`, for a struct or an array too. A type without a size has no assignment.

```lowered
func @store_int8 "store_int8" (%p *int8, %x int8) void {
	(*%p) = %x
}
```
```c
static void store_int8(int8_t *p, int8_t x) {
    (*p) = x;
}
```

```lowered
func @store_float32 "store_float32" (%p *float32, %x float32) void {
	(*%p) = %x
}
```
```c
static void store_float32(float *p, float x) {
    (*p) = x;
}
```

```lowered
func @storeStruct "storeStruct" (%p *Pair) void {
	@pair = (*%p)
}
```
```c
static void storeStruct(Pair *p) {
    pair = (*p);
}
```

```lowered
func @storeZeroStruct "storeZeroStruct" (%p *Large) void {
	(*%p) = zero(Large)
}
```
```c
static void storeZeroStruct(Large *p) {
    (*p) = (Large){0};
}
```

```lowered
func @storeNothing "storeNothing" (%p *Nothing) void {
	(*%p) = zero(Nothing)
}
```
```c
static void storeNothing(Nothing *p) {
}
```

## Calls

The arguments stand in their order. A function that is no name stands in parentheses. A value without a size is `(T){0}`, and what the lowered form reads to find it is not in the C. A result that nobody takes, or that has no size, is dropped with `(void)`. A call of a function of C whose prototype has other types (The file, 3) converts what it gives and what it gets: `t = vr_s64(strlen((void *)p));` for a `strlen` whose prototype gives a `uint64_t` and gets a `void *`. Behind the `...` of a function of C no prototype converts anything: an argument has the type that the lowered form gives it there, and one that is `NULL`, which may be a plain 0 in C, has its type in front of it.

```lowered
func @call "call" (%ctx *Context, %x int64) int64 {
	var %t int64
	%t = call fn(@callee)(%ctx, (%x + 1))
	return %t
}
```
```c
static int64_t call(vr_ctx *ctx, int64_t x) {
    int64_t t = INT64_C(0);
    int64_t result = INT64_C(0);
    bool done = false;
    t = callee(ctx, vr_add_s64(x, INT64_C(1)));
    result = t;
    done = true;
    return result;
}
```

```lowered
func @callDropped "callDropped" (%ctx *Context, %x int64) void {
	call fn(@callee)(%ctx, %x)
}
```
```c
static void callDropped(vr_ctx *ctx, int64_t x) {
    (void)callee(ctx, x);
}
```

```lowered
func @callVariadic "callVariadic" (%ctx *Context, %x int64, %y float64) void {
	call fn(@report)(nil:*uint8, %x, %y, %y, nil:*uint8)
}
```
```c
static void callVariadic(vr_ctx *ctx, int64_t x, double y) {
    (void)report(NULL, x, y, y, (uint8_t *)NULL);
}
```

```lowered
func @callByAddress "callByAddress" (%ctx *Context, %f func(*Context, float64, float32) float64, %x float64, %y float32) float64 {
	var %t float64
	%t = call %f(%ctx, %x, %y)
	return %t
}
```
```c
static double callByAddress(vr_ctx *ctx, vr_fn_1 f, double x, float y) {
    double t = 0x0p+00;
    double result = 0x0p+00;
    bool done = false;
    t = (f)(ctx, x, y);
    result = t;
    done = true;
    return result;
}
```

```lowered
func @callWithStruct "callWithStruct" (%ctx *Context, %f func(*Context, Pair, Large) Pair, %p *Pair, %q *Large) void {
	var %t Pair
	%t = call %f(%ctx, (*%p), (*%q))
}
```
```c
static void callWithStruct(vr_ctx *ctx, vr_fn_1 f, Pair *p, Large *q) {
    Pair t = {0};
    t = (f)(ctx, (*p), (*q));
}
```

```lowered
func @callStructDropped "callStructDropped" (%ctx *Context, %f func(*Context) Pair) void {
	call %f(%ctx)
}
```
```c
static void callStructDropped(vr_ctx *ctx, vr_fn_1 f) {
    (void)(f)(ctx);
}
```

```lowered
func @callZeroStruct "callZeroStruct" (%ctx *Context, %f func(*Context, Pair, Nothing) void) void {
	call %f(%ctx, zero(Pair), zero(Nothing))
}
```
```c
static void callZeroStruct(vr_ctx *ctx, vr_fn_1 f) {
    (f)(ctx, (Pair){0}, (Nothing){0});
}
```

```lowered
func @callWithStack "callWithStack" (%ctx *Context, %f func(*Context, int64, int64, int64, int64, int64, int64, int8) void) void {
	call %f(%ctx, 1, 2, 3, 4, 5, 6, -7:int8)
}
```
```c
static void callWithStack(vr_ctx *ctx, vr_fn_1 f) {
    (f)(ctx, INT64_C(1), INT64_C(2), INT64_C(3), INT64_C(4), INT64_C(5), INT64_C(6), (int8_t)-7);
}
```

```lowered
func @callWithNothing "callWithNothing" (%ctx *Context, %f func(*Context, Nothing) void, %p *Nothing) void {
	call %f(%ctx, (*%p))
}
```
```c
static void callWithNothing(vr_ctx *ctx, vr_fn_1 f, Nothing *p) {
    (f)(ctx, (Nothing){0});
}
```

**`panic`** calls `vr_panic` with the context, or `NULL` in a function without one, the number of the kind and three `int64_t`: the values, and 0 for those that there are not. A comment has the name of the kind.

```c-part
static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    runtime_check(ctx, kind, a, b, c);
    while (true) {
    } /* the runtime does not come back */
}
```

```lowered
func @panics "panics" (%ctx *Context, %i int64, %n uint32) void {
	panic IndexOutOfRange(%i, %n)
}
```
```c
static void panics(vr_ctx *ctx, int64_t i, uint32_t n) {
    vr_panic(ctx, 2, vr_s64((uint64_t)i), vr_s64((uint64_t)n), INT64_C(0)); /* IndexOutOfRange */
}
```

```lowered
func @panicsWithoutContext "panicsWithoutContext" () void {
	panic Unreachable()
}
```
```c
static void panicsWithoutContext(void) {
    vr_panic(NULL, 5, INT64_C(0), INT64_C(0), INT64_C(0)); /* Unreachable */
}
```

**`at <n>`** behind a `panic`, or behind a `notnil`, is a part of the number of the kind: 256 times `n` is added to it.

```lowered
func @panicsAtAPlace "panicsAtAPlace" (%ctx *Context) void {
	panic DivideByZero() at 17
}
```
```c
static void panicsAtAPlace(vr_ctx *ctx) {
    vr_panic(ctx, 4353, INT64_C(0), INT64_C(0), INT64_C(0)); /* DivideByZero */
}
```

**`notnil`**, which only a program with the safety profile has (SPEC §22.8, SP-10), is an `if` that asks whether the pointer is `NULL`, with what `panic NilPointer()` is inside.

```lowered
func @notNil "notNil" (%ctx *Context, %p *int64) void {
	notnil %p
}
```
```c
static void notNil(vr_ctx *ctx, int64_t *p) {
    if (p == NULL) {
        vr_panic(ctx, 11, INT64_C(0), INT64_C(0), INT64_C(0)); /* NilPointer */
    }
}
```

## Atomic operations

They are those of `<stdatomic.h>`, on the memory of the program taken for an object of an atomic type (E-10); the head checks that the two have one layout. `add` gives the new value, and the function of C the one from before, so the sum is worked out also where nobody wants it (`(void)vr_add_u64(...)`); `cas` needs a variable with the expected value, which the function of C may change. Both stand in a block of their own.

| Operation | C |
|---|---|
| `load` | `atomic_load` |
| `store` | `atomic_store` |
| `swap` | `atomic_exchange` |
| `add` | `atomic_fetch_add`, and `vr_add_…` of what it gives |
| `and`, `or` | `atomic_fetch_and`, `atomic_fetch_or` |
| `cas` | `atomic_compare_exchange_strong` |
| `registerload`, `registerstore` | one access through a pointer to a `volatile` object |

```lowered
func @atomicLoad "atomicLoad" (%p *int32) int32 {
	var %t int32
	%t = atomic load(%p)
	return %t
}
```
```c
static int32_t atomicLoad(int32_t *p) {
    int32_t t = (int32_t)0;
    int32_t result = (int32_t)0;
    bool done = false;
    t = atomic_load((_Atomic(int32_t) *)p); /* E-10 */
    result = t;
    done = true;
    return result;
}
```

```lowered
func @atomicStore "atomicStore" (%p *int64, %x int64) void {
	atomic store(%p, %x)
}
```
```c
static void atomicStore(int64_t *p, int64_t x) {
    atomic_store((_Atomic(int64_t) *)p, x); /* E-10 */
}
```

```lowered
func @atomicSwap "atomicSwap" (%p *uint32, %x uint32) uint32 {
	var %t uint32
	%t = atomic swap(%p, %x)
	return %t
}
```
```c
static uint32_t atomicSwap(uint32_t *p, uint32_t x) {
    uint32_t t = (uint32_t)0;
    uint32_t result = (uint32_t)0;
    bool done = false;
    t = atomic_exchange((_Atomic(uint32_t) *)p, x); /* E-10 */
    result = t;
    done = true;
    return result;
}
```

```lowered
func @atomicAdd "atomicAdd" (%p *int64, %x int64) int64 {
	var %t int64
	%t = atomic add(%p, %x)
	return %t
}
```
```c
static int64_t atomicAdd(int64_t *p, int64_t x) {
    int64_t t = INT64_C(0);
    int64_t result = INT64_C(0);
    bool done = false;
    {
        int64_t vr_more = x;
        t = vr_add_s64(atomic_fetch_add((_Atomic(int64_t) *)p, vr_more), vr_more); /* E-10 */
    }
    result = t;
    done = true;
    return result;
}
```

```lowered
func @atomicAnd "atomicAnd" (%p *uint32, %x uint32) uint32 {
	var %t uint32
	%t = atomic and(%p, %x)
	return %t
}
```
```c
static uint32_t atomicAnd(uint32_t *p, uint32_t x) {
    uint32_t t = (uint32_t)0;
    uint32_t result = (uint32_t)0;
    bool done = false;
    t = atomic_fetch_and((_Atomic(uint32_t) *)p, x); /* E-10 */
    result = t;
    done = true;
    return result;
}
```

```lowered
func @atomicOr "atomicOr" (%p *uint64, %x uint64) void {
	atomic or(%p, %x)
}
```
```c
static void atomicOr(uint64_t *p, uint64_t x) {
    (void)atomic_fetch_or((_Atomic(uint64_t) *)p, x); /* E-10 */
}
```

```lowered
func @atomicCompareAndSwap "atomicCompareAndSwap" (%p *int32, %old int32, %new int32) bool {
	var %t bool
	%t = atomic cas(%p, %old, %new)
	return %t
}
```
```c
static bool atomicCompareAndSwap(int32_t *p, int32_t old, int32_t new) {
    bool t = false;
    bool result = false;
    bool done = false;
    {
        int32_t vr_old = old;
        t = atomic_compare_exchange_strong((_Atomic(int32_t) *)p, &vr_old, new); /* E-10 */
    }
    result = t;
    done = true;
    return result;
}
```

```lowered
func @registerLoad "registerLoad" (%p *uint8) uint8 {
	var %t uint8
	%t = atomic registerload(%p)
	return %t
}
```
```c
static uint8_t registerLoad(uint8_t *p) {
    uint8_t t = (uint8_t)0;
    uint8_t result = (uint8_t)0;
    bool done = false;
    t = *(uint8_t volatile *)p;
    result = t;
    done = true;
    return result;
}
```

```lowered
func @registerStore "registerStore" (%p *uint16, %x uint16) void {
	atomic registerstore(%p, %x)
}
```
```c
static void registerStore(uint16_t *p, uint16_t x) {
    *(uint16_t volatile *)p = x;
}
```

## Functions that are not compiled from their source

They are those of [SHAPES-native.md](SHAPES-native.md), with the operations of this document; `testdata/run/29.2-one-instruction` compares each with a copy of its source in this mode too.

A call through `reflect` is a call by the address of a function whose signature is known only while the program runs. For each signature of the lines `shape` the file has a function `vr_rcall_<n>` that takes the arguments from the words of a `runtime.CallFrame` and puts the result there, and `vr_reflect_call` chooses among them by the number of the signature. `internal/cgen/reflectcall.go` writes both.

The words are taken in their order. When the function returns a struct or an array, the first word is the address where it goes, and the call is assigned to `*(T *)(uintptr_t)w[0]`. Then each parameter behind the context has a word:

| Parameter | C |
|---|---|
| an address | `(T *)(uintptr_t)w[i]` |
| a struct or an array | `*(T *)(uintptr_t)w[i]`; one without a size is `(T){0}`, and has no word |
| `uint8` to `uint64` | `(uint8_t)w[i]` |
| `int8` to `int32`, `int64` | `vr_s8((uint8_t)w[i])`, `vr_s64(w[i])` |
| `bool` | `(bool)((w[i] & UINT64_C(0xff)) != UINT64_C(0))` |
| `float32`, `float64` | `*(float *)(&w[i])` |

A result that is a number or a truth value goes to `fr->Ret` as a `uint64_t`, an address by way of `uintptr_t`, and a float to the bits of `fr->RetF`. The function `func(*Context, ptr, Pair, int32, bool) float64` is called so:

```c-text
static void vr_rcall_0(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    uint64_t bits = UINT64_C(0);
    *(double *)(&bits) = ((vr_fn_1)(uintptr_t)fn)(ctx, (void *)(uintptr_t)w[0], *(Pair *)(uintptr_t)w[1], vr_s32((uint32_t)w[2]), (bool)((w[3] & UINT64_C(0xff)) != UINT64_C(0))); /* E-8 */
    fr->RetF = bits;
}

static void vr_reflect_call(void *ctx, runtime_CallFrame *fr) {
    uint64_t *w = (uint64_t *)fr->Words; /* E-8 */
    (void)w;
    switch (fr->Shape) {
    case 0:
        vr_rcall_0((vr_ctx *)ctx, fr->Fn, w, fr); /* E-8 */
        break;
    default:
        break;
    }
}
```

**The hooks.** What the runtime tells the address sanitizer does nothing in a build without it. The number of bytes is a `uint64_t`, as a `uintptr` is in all of this C: `uintptr_t` is another type on macOS, and the definition would not agree with the prototype. The functions are there when the lowered form has them, `vr_asan_install` by itself:

```c-text
static void vr_asan_install(void) {}
static void vr_asan_poison(void *p, uint64_t n) {
    (void)p;
    (void)n;
}
static void vr_asan_unpoison(void *p, uint64_t n) {
    (void)p;
    (void)n;
}
static int32_t vr_asan_active(void) {
    return 0;
}
```

With `sanitize "address"` in the lowered form they call the sanitizer, whose functions are declared in front of them:

```c-text
void __asan_poison_memory_region(void const volatile *addr, size_t size);
static void vr_asan_poison(void *p, uint64_t n) {
    uint64_t a = (uint64_t)(uintptr_t)p;
    if (n <= UINT64_MAX - a - UINT64_C(7)) {
        uint64_t lo = (a + UINT64_C(7)) & ~UINT64_C(7);
        uint64_t hi = (a + n) & ~UINT64_C(7);
        if (hi > lo) {
            __asan_poison_memory_region((void *)(uintptr_t)lo, (size_t)(hi - lo)); /* E-9 */
        }
    }
}
void __asan_unpoison_memory_region(void const volatile *addr, size_t size);
static void vr_asan_unpoison(void *p, uint64_t n) {
    if (n > UINT64_C(0)) {
        __asan_unpoison_memory_region(p, (size_t)n);
    }
}
static int32_t vr_asan_active(void) {
    return 1;
}
```

`vr_asan_install` stays empty there too, unless the lowered form has a line `asanreport`, as in a test that keeps a history (SPEC §27.4). Then it hands the sanitizer a function that calls the one of that line:

```c-text
void __asan_set_error_report_callback(void (*callback)(const char *));
void *__asan_get_report_address(void);
const char *__asan_get_report_description(void);
static void vr_asan_report(const char *text);
static void vr_asan_report(const char *text) {
    vr_ctx ctx = {0};
    runtime_asanExplain(&ctx, (uint8_t *)text, (uint64_t)(uintptr_t)__asan_get_report_address(), (uint8_t *)__asan_get_report_description()); /* E-9 */
}
static void vr_asan_install(void) {
    __asan_set_error_report_callback(vr_asan_report);
}
```

These are texts, like the head: the grammar has no `const` in a type, no `char` and no `size_t`, and C has them nowhere else. The names of the sanitizer's functions stand for these texts only in a build with that sanitizer.

## The start

`main` calls the function of the line `start` with a zero context and its own two arguments; the start of a thread calls the one of the line `thread` with a zero context and the address that the thread was started with.

In a build with a sanitizer, the function that it asks for its options stands in front of `main`: an allocation that is too large gives `nil`, as it does without the sanitizer (SPEC §11.4). With `sanitize "address"` it is

```c-text
const char *__asan_default_options(void);
const char *__asan_default_options(void) {
    return "allocator_may_return_null=1";
}
```

and with `sanitize "thread"` the same under the name `__tsan_default_options`.

```c-part
int main(int argc, char **argv) {
    vr_ctx ctx = {0};
    runtime_rt0(&ctx, (int32_t)argc, (void *)argv);
    return 0;
}
```

```c-part
void vr_thread_main(void *arg) {
    vr_ctx ctx = {0};
    runtime_threadStart(&ctx, arg);
}
```

When the lowered program includes `runtime_ProfileStart`, the entry uses a
volatile function pointer to preserve the runtime frame for CPU samples.
It calls the same thread function named by the lowered program.

```c-part
void vr_thread_main(void *arg) {
    vr_ctx ctx = {0};
    void (*volatile entry)(vr_ctx *, void *) = runtime_threadStart;
    entry(&ctx, arg);
}
```

## A module of WebAssembly

A program for a word of 32 bits (the line `word 32`) is a module of WebAssembly (SPEC §23.1), and its C is for clang alone. The shapes are the same: `uintptr_t` has 32 bits there, and an address goes to an `uint64` as `(uint64_t)(uintptr_t)p`. What such a file has besides, each time with the reason E-22 of [EXCEPTIONS.md](strict-c/EXCEPTIONS.md):

- **In the entry unit** the following text follows the shared include exactly once.

```c-module
/*
 * The product of two numbers of 128 bits, under the name that clang calls it by. For
 * a processor without such a product it finds the four products of a multiplication
 * of 64 bits by hand, makes one of 128 bits of them, and calls this function, which a
 * library of the compiler has elsewhere. Without optnone it would find them here too.
 */
__attribute__((noinline, optnone)) void __multi3(uint64_t *result, uint64_t a, uint64_t a_high, uint64_t b, uint64_t b_high); /* E-22 */
void __multi3(uint64_t *result, uint64_t a, uint64_t a_high, uint64_t b, uint64_t b_high) { /* E-22 */
    const uint64_t low = UINT64_C(0xffffffff);
    const uint64_t c = a & low, d = a >> 32, e = b & low, f = b >> 32;
    const uint64_t m = d * e + ((c * e) >> 32);
    const uint64_t n = c * f + (m & low);
    result[0] = a * b;
    result[1] = d * f + (m >> 32) + (n >> 32) + a * b_high + a_high * b;
}
```

- **A function of the host** (a line `func` with `import`) has a prototype with the names of the module and of the function in it. Its own name in C is that of its symbol, as for a function of the program, and each has a prototype of its own, also when two of them are one function of the host.

```c-host
func @main_put "main.put" (%fd int32, %p *uint8, %n int32) void extern "write" import "varemara"
__attribute__((import_module("varemara"), import_name("write"))) void main_put(int32_t fd, uint8_t *p, int32_t n); /* E-22 */
```

- **An instruction** that C11 has no operation for is a function of C with the name of its symbol, which stands where its prototype would. There are three.

```c-host
func @grow "grow" (%n uint32) uint32 extern "vr_wasm_memory_grow"
__attribute__((unused)) static inline uint32_t grow(uint32_t n) { /* E-22 */
    return (uint32_t)__builtin_wasm_memory_grow(0, n); /* E-22 */
}
func @move "move" (%dst ptr, %src ptr, %n uint32) void extern "vr_wasm_memory_copy"
__attribute__((unused)) static inline void move(void *dst, void *src, uint32_t n) { /* E-22 */
    (void)__builtin_memmove(dst, src, n); /* E-22 */
}
func @fill "fill" (%p ptr, %c int32, %n uint32) void extern "vr_wasm_memory_fill"
__attribute__((unused)) static inline void fill(void *p, int32_t c, uint32_t n) { /* E-22 */
    (void)__builtin_memset(p, c, n); /* E-22 */
}
```

- **The start** is a function of the program with `export "_start"`, which calls the function of the line `start`. There is no `main`.

## Checked project thread template

The unit uses the following template. Omit unused prototypes and their bodies. Both `vr_thread_main` and `vr_thread_entry` follow `vr_thread_start`. Apple builds set the minimum stack to 33554432 bytes or 67108864 with the address sanitizer.

```c-threads
/*
 * Written by the Varemara compiler. Do not edit.
 *
 * What the runtime of a program that starts threads asks of pthreads and
 * cannot say itself: the sizes of the types of <pthread.h>, and the start
 * of a thread, whose function has the form that pthread_create wants. It
 * is a file of its own, so that the names of the header and the names of
 * the program never meet.
 */
#include <pthread.h> /* E-18 */
#include <stddef.h>
#include <stdint.h>

/* In the file of the program: the runtime, on the new thread. */
void vr_thread_main(void *arg);

int32_t vr_thread_start(void *arg);
uintptr_t vr_sizeof_mutex(void);
uintptr_t vr_sizeof_cond(void);

static void *vr_thread_entry(void *arg) {
    vr_thread_main(arg);
    return NULL;
}

/*
 * Starts a thread that nobody joins and that calls vr_thread_main(arg).
 * Returns 1, or 0 when the system has no thread to give. Its stack has room
 * for 8 MB at least, as that of the main thread and of a thread in a build
 * without C: the C library of macOS gives 512 KB when nothing is said, and
 * that of Linux what "ulimit -s" says.
 */
int32_t vr_thread_start(void *arg) {
    pthread_attr_t attr = {0};
    pthread_t thread = {0};
    const size_t least = (size_t)8388608;
    size_t size = (size_t)0;
    int32_t ok = 0;
    if (pthread_attr_init(&attr) == 0) {
        if (pthread_attr_getstacksize(&attr, &size) == 0 && size < least) {
            (void)pthread_attr_setstacksize(&attr, least);
        }
        if (pthread_attr_setdetachstate(&attr, PTHREAD_CREATE_DETACHED) == 0) {
            ok = pthread_create(&thread, &attr, vr_thread_entry, arg) == 0 ? 1 : 0;
        }
        (void)pthread_attr_destroy(&attr);
    }
    return ok;
}

uintptr_t vr_sizeof_mutex(void) {
    return sizeof(pthread_mutex_t);
}

uintptr_t vr_sizeof_cond(void) {
    return sizeof(pthread_cond_t);
}
```

## Checked C project, version 1

The `-c project.json` protocol compares the lowered file and [its source layout](LOWERED.md#c-source-layout-version-1) against a directory. The inventory is canonical JSON with the same encoding rules as that layout. It has `Version` (1), `Lowered` and `Layout` (SHA-256 of the respective inputs in lowercase hexadecimal), `Names` (the C spellings of the lowered data, globals and functions in that order) and `Files`. Names supply spellings only. Definitions, their owners, external names and inter-unit references follow from the lowered representation. Every file record has `Path`, `Sum` (SHA-256 of its exact bytes) and `Flags`. The paths are in strictly increasing byte order. The reader rejects missing, additional and repeated C inputs and links in the tree. The final JSON result has `project`, the SHA-256 of the inventory bytes.

Generated compilation flags start with the strict C11 and warning flags of §22.11, followed by the exceptions of E-19 and E-20, target flags and the optimization and sanitizer flags of this build. Generated units require `-fno-inline` with the address sanitizer (§16.5) and reject it in every other mode. The only project include directory is `-I.`. No injected definition, forced include or LTO is allowed. Headers and the files under `Other` have no generated compilation flags. `Other` is bound by path and contents, outside the semantic comparison.

Every header has the exact guard `VR_HEADER_` followed by the uppercase hexadecimal first eight bytes of SHA-256 of its path. The wrapper is `#ifndef <guard>\n#define <guard>\n<body>\n#endif\n`. Each include below is a literal `#include <path>` followed by LF. The checked protocol has one shared type vocabulary, including unused lowered declarations, so the reader can compare every type and address in a single namespace.

1. `support/base.h` contains only the fixed head below.
2. `support/types.h` includes the base header first, followed by the type names, function pointer types and layouts of the grammar above.
3. `support/shared.h` includes the types header first. It declares `vr_panic`, the foreign and shared functions and the `extern` declarations of shared objects. No definition is permitted here.
4. Each generated source except the pthread adapter includes only the shared header, then its private prototypes, object declarations and definitions and functions. Even an empty source has the include. For a 32-bit module, `support/entry.c` alone inserts the `c-module` text immediately after that include. A file-local declaration and its definition are static. A name exported to C, referenced by another source or given an additional linker name has external linkage. The shapes of `vr_panic`, the sanitizer hooks exported to other units and `vr_reflect_call` consequently lose the initial `static`. Their bodies, the call adapters, thread entry and program start occur only in `support/entry.c`.
5. The pthread adapter has the separate template above. Its functions are selected by the lowered foreign names. User C and assembly remain separate.

The reader parses each unit with the common type environment and its own declaration order. It resolves the resulting declarations against the lowering, checks types, linkage and counts, then compares each body, initializer, byte string, call and entry point under the same rules as above. It never joins source texts. The compiler must check the returned inventory digest and preserve the validated bytes and flags through compilation. An edited project requires a new comparison.

## The head

Every file starts with this text.

```c-head
/*
 * Written by the Varemara compiler with -checked. Do not edit.
 *
 * C11 that keeps the rules SC-1 to SC-12 of the Varemara specification
 * (section 22.11), in the shapes of SHAPES-c.md. A line that does not keep a
 * rule ends with the number of the reason in EXCEPTIONS.md. So do the flags
 * that say what C11 leaves open or to the compiler:
 */
/* -fno-strict-aliasing -fno-finite-loops */ /* E-14 */
/* -ffp-contract=off */ /* E-15 */
/* -fno-builtin */ /* E-16 */
/* -Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare, and with the optimizer what it warns of */ /* E-19 */
/* -Wno-unused -Wno-unused-parameter -Wno-self-assign */ /* E-20 */
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdatomic.h>

/* An atomic object is like any other of its type. */
_Static_assert(sizeof(_Atomic(int8_t)) == sizeof(int8_t) && _Alignof(_Atomic(int8_t)) == _Alignof(int8_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(int16_t)) == sizeof(int16_t) && _Alignof(_Atomic(int16_t)) == _Alignof(int16_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(int32_t)) == sizeof(int32_t) && _Alignof(_Atomic(int32_t)) == _Alignof(int32_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(int64_t)) == sizeof(int64_t) && _Alignof(_Atomic(int64_t)) == _Alignof(int64_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(uint8_t)) == sizeof(uint8_t) && _Alignof(_Atomic(uint8_t)) == _Alignof(uint8_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(uint16_t)) == sizeof(uint16_t) && _Alignof(_Atomic(uint16_t)) == _Alignof(uint16_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(uint32_t)) == sizeof(uint32_t) && _Alignof(_Atomic(uint32_t)) == _Alignof(uint32_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(uint64_t)) == sizeof(uint64_t) && _Alignof(_Atomic(uint64_t)) == _Alignof(uint64_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(void *)) == sizeof(void *) && _Alignof(_Atomic(void *)) == _Alignof(void *), "the layout of an atomic object");

/* The signed number with the bits of x. */
static inline int8_t vr_s8(uint8_t x) {
    return (int8_t)(x <= (uint8_t)INT8_MAX ? (int8_t)x : (int8_t)((int8_t)-1 - (int8_t)(uint8_t)~x));
}
static inline int16_t vr_s16(uint16_t x) {
    return (int16_t)(x <= (uint16_t)INT16_MAX ? (int16_t)x : (int16_t)((int16_t)-1 - (int16_t)(uint16_t)~x));
}
static inline int32_t vr_s32(uint32_t x) {
    return x <= (uint32_t)INT32_MAX ? (int32_t)x : -1 - (int32_t)~x;
}
static inline int64_t vr_s64(uint64_t x) {
    return x <= (uint64_t)INT64_MAX ? (int64_t)x : -INT64_C(1) - (int64_t)~x;
}

/*
 * The bits of a smaller number with a sign. (gcc takes the cast for a change of
 * the sign, and warns, where it is a side of "^", "|" or "&".)
 */
static inline uint32_t vr_u32_s16(int16_t x) {
    return (uint32_t)x;
}

/*
 * Every bit turned, of a number that was a smaller one without a sign. (gcc warns
 * where "~x" is compared then.)
 */
static inline int32_t vr_turned_s32(int32_t x) {
    return ~x;
}
static inline int64_t vr_turned_s64(int64_t x) {
    return ~x;
}

/* Arithmetic on signed numbers wraps around (section 7.1). */
static inline int8_t vr_add_s8(int8_t x, int8_t y) {
    return vr_s8((uint8_t)((uint32_t)x + (uint32_t)y));
}
static inline int16_t vr_add_s16(int16_t x, int16_t y) {
    return vr_s16((uint16_t)((uint32_t)x + (uint32_t)y));
}
static inline int32_t vr_add_s32(int32_t x, int32_t y) {
    return vr_s32((uint32_t)x + (uint32_t)y);
}
static inline int64_t vr_add_s64(int64_t x, int64_t y) {
    return vr_s64((uint64_t)x + (uint64_t)y);
}
static inline int8_t vr_sub_s8(int8_t x, int8_t y) {
    return vr_s8((uint8_t)((uint32_t)x - (uint32_t)y));
}
static inline int16_t vr_sub_s16(int16_t x, int16_t y) {
    return vr_s16((uint16_t)((uint32_t)x - (uint32_t)y));
}
static inline int32_t vr_sub_s32(int32_t x, int32_t y) {
    return vr_s32((uint32_t)x - (uint32_t)y);
}
static inline int64_t vr_sub_s64(int64_t x, int64_t y) {
    return vr_s64((uint64_t)x - (uint64_t)y);
}
static inline int8_t vr_mul_s8(int8_t x, int8_t y) {
    return vr_s8((uint8_t)((uint32_t)x * (uint32_t)y));
}
static inline int16_t vr_mul_s16(int16_t x, int16_t y) {
    return vr_s16((uint16_t)((uint32_t)x * (uint32_t)y));
}
static inline int32_t vr_mul_s32(int32_t x, int32_t y) {
    return vr_s32((uint32_t)x * (uint32_t)y);
}
static inline int64_t vr_mul_s64(int64_t x, int64_t y) {
    return vr_s64((uint64_t)x * (uint64_t)y);
}
static inline int8_t vr_neg_s8(int8_t x) {
    return vr_s8((uint8_t)((uint32_t)0 - (uint32_t)x));
}
static inline int16_t vr_neg_s16(int16_t x) {
    return vr_s16((uint16_t)((uint32_t)0 - (uint32_t)x));
}
static inline int32_t vr_neg_s32(int32_t x) {
    return vr_s32((uint32_t)0 - (uint32_t)x);
}
static inline int64_t vr_neg_s64(int64_t x) {
    return vr_s64((uint64_t)0 - (uint64_t)x);
}

/*
 * The smallest number divided by -1 is itself, with the remainder 0. The
 * statements before a division checked that y is not 0.
 */
static inline int8_t vr_div_s8(int8_t x, int8_t y) {
    return (int8_t)(y == (int8_t)-1 ? vr_neg_s8(x) : (int8_t)(x / y));
}
static inline int16_t vr_div_s16(int16_t x, int16_t y) {
    return (int16_t)(y == (int16_t)-1 ? vr_neg_s16(x) : (int16_t)(x / y));
}
static inline int32_t vr_div_s32(int32_t x, int32_t y) {
    return y == -1 ? vr_neg_s32(x) : x / y;
}
static inline int64_t vr_div_s64(int64_t x, int64_t y) {
    return y == -INT64_C(1) ? vr_neg_s64(x) : x / y;
}
static inline int8_t vr_rem_s8(int8_t x, int8_t y) {
    return (int8_t)(y == (int8_t)-1 ? (int8_t)0 : (int8_t)(x % y));
}
static inline int16_t vr_rem_s16(int16_t x, int16_t y) {
    return (int16_t)(y == (int16_t)-1 ? (int16_t)0 : (int16_t)(x % y));
}
static inline int32_t vr_rem_s32(int32_t x, int32_t y) {
    return y == -1 ? (int32_t)0 : x % y;
}
static inline int64_t vr_rem_s64(int64_t x, int64_t y) {
    return y == -INT64_C(1) ? (int64_t)0 : x % y;
}

/*
 * Shifts by any count: 0 when it is the width or more, and -1 for a negative
 * number shifted to the right.
 */
static inline uint8_t vr_shl_u8(uint8_t x, uint64_t n) {
    return (uint8_t)(n >= UINT64_C(8) ? (uint8_t)0 : (uint8_t)((uint32_t)x << n));
}
static inline uint16_t vr_shl_u16(uint16_t x, uint64_t n) {
    return (uint16_t)(n >= UINT64_C(16) ? (uint16_t)0 : (uint16_t)((uint32_t)x << n));
}
static inline uint32_t vr_shl_u32(uint32_t x, uint64_t n) {
    return n >= UINT64_C(32) ? (uint32_t)0 : (x << n);
}
static inline uint64_t vr_shl_u64(uint64_t x, uint64_t n) {
    return n >= UINT64_C(64) ? (uint64_t)0 : (x << n);
}
static inline int8_t vr_shl_s8(int8_t x, uint64_t n) {
    return (int8_t)(n >= UINT64_C(8) ? (int8_t)0 : vr_s8((uint8_t)((uint32_t)x << n)));
}
static inline int16_t vr_shl_s16(int16_t x, uint64_t n) {
    return (int16_t)(n >= UINT64_C(16) ? (int16_t)0 : vr_s16((uint16_t)((uint32_t)x << n)));
}
static inline int32_t vr_shl_s32(int32_t x, uint64_t n) {
    return n >= UINT64_C(32) ? (int32_t)0 : vr_s32((uint32_t)x << n);
}
static inline int64_t vr_shl_s64(int64_t x, uint64_t n) {
    return n >= UINT64_C(64) ? (int64_t)0 : vr_s64((uint64_t)x << n);
}
static inline uint8_t vr_shr_u8(uint8_t x, uint64_t n) {
    return (uint8_t)(n >= UINT64_C(8) ? (uint8_t)0 : (uint8_t)((uint32_t)x >> n));
}
static inline uint16_t vr_shr_u16(uint16_t x, uint64_t n) {
    return (uint16_t)(n >= UINT64_C(16) ? (uint16_t)0 : (uint16_t)((uint32_t)x >> n));
}
static inline uint32_t vr_shr_u32(uint32_t x, uint64_t n) {
    return n >= UINT64_C(32) ? (uint32_t)0 : (x >> n);
}
static inline uint64_t vr_shr_u64(uint64_t x, uint64_t n) {
    return n >= UINT64_C(64) ? (uint64_t)0 : (x >> n);
}
static inline int8_t vr_shr_s8(int8_t x, uint64_t n) {
    const uint64_t m = n >= UINT64_C(8) ? UINT64_C(7) : n;
    return (int8_t)(x < (int8_t)0 ? (int8_t)(~(~x >> m)) : (int8_t)(x >> m));
}
static inline int16_t vr_shr_s16(int16_t x, uint64_t n) {
    const uint64_t m = n >= UINT64_C(16) ? UINT64_C(15) : n;
    return (int16_t)(x < (int16_t)0 ? (int16_t)(~(~x >> m)) : (int16_t)(x >> m));
}
static inline int32_t vr_shr_s32(int32_t x, uint64_t n) {
    const uint64_t m = n >= UINT64_C(32) ? UINT64_C(31) : n;
    return x < (int32_t)0 ? ~(~x >> m) : x >> m;
}
static inline int64_t vr_shr_s64(int64_t x, uint64_t n) {
    const uint64_t m = n >= UINT64_C(64) ? UINT64_C(63) : n;
    return x < (int64_t)0 ? ~(~x >> m) : x >> m;
}

/*
 * A float as an integer: the fraction is cut, a value that does not fit gives
 * the nearest one, and NaN gives 0. A double holds each limit, or rounds it up
 * to one more, which is why the second test is ">=".
 */
static inline int8_t vr_float_to_s8(double x) {
    int8_t r = (int8_t)0;
    if (x <= (double)(int8_t)INT8_MIN) {
        r = (int8_t)INT8_MIN;
    } else if (x >= (double)(int8_t)INT8_MAX) {
        r = (int8_t)INT8_MAX;
    } else if (x == x) {
        r = (int8_t)x;
    }
    return r;
}
static inline int16_t vr_float_to_s16(double x) {
    int16_t r = (int16_t)0;
    if (x <= (double)(int16_t)INT16_MIN) {
        r = (int16_t)INT16_MIN;
    } else if (x >= (double)(int16_t)INT16_MAX) {
        r = (int16_t)INT16_MAX;
    } else if (x == x) {
        r = (int16_t)x;
    }
    return r;
}
static inline int32_t vr_float_to_s32(double x) {
    int32_t r = (int32_t)0;
    if (x <= (double)INT32_MIN) {
        r = INT32_MIN;
    } else if (x >= (double)INT32_MAX) {
        r = INT32_MAX;
    } else if (x == x) {
        r = (int32_t)x;
    }
    return r;
}
static inline int64_t vr_float_to_s64(double x) {
    int64_t r = (int64_t)0;
    if (x <= (double)INT64_MIN) {
        r = INT64_MIN;
    } else if (x >= (double)INT64_MAX) {
        r = INT64_MAX;
    } else if (x == x) {
        r = (int64_t)x;
    }
    return r;
}
static inline uint8_t vr_float_to_u8(double x) {
    uint8_t r = (uint8_t)0;
    if (x <= 0x0p+0) {
        r = (uint8_t)0;
    } else if (x >= (double)(uint8_t)UINT8_MAX) {
        r = (uint8_t)UINT8_MAX;
    } else if (x == x) {
        r = (uint8_t)x;
    }
    return r;
}
static inline uint16_t vr_float_to_u16(double x) {
    uint16_t r = (uint16_t)0;
    if (x <= 0x0p+0) {
        r = (uint16_t)0;
    } else if (x >= (double)(uint16_t)UINT16_MAX) {
        r = (uint16_t)UINT16_MAX;
    } else if (x == x) {
        r = (uint16_t)x;
    }
    return r;
}
static inline uint32_t vr_float_to_u32(double x) {
    uint32_t r = (uint32_t)0;
    if (x <= 0x0p+0) {
        r = (uint32_t)0;
    } else if (x >= (double)UINT32_MAX) {
        r = UINT32_MAX;
    } else if (x == x) {
        r = (uint32_t)x;
    }
    return r;
}
static inline uint64_t vr_float_to_u64(double x) {
    uint64_t r = (uint64_t)0;
    if (x <= 0x0p+0) {
        r = (uint64_t)0;
    } else if (x >= (double)UINT64_MAX) {
        r = UINT64_MAX;
    } else if (x == x) {
        r = (uint64_t)x;
    }
    return r;
}

/*
 * The upper 64 bits of the product of two numbers of 64 bits, from the
 * products of their halves. The time does not depend on the numbers.
 */
static inline uint64_t vr_mulhigh_u64(uint64_t x, uint64_t y) {
    const uint64_t low = UINT64_C(0xffffffff);
    const uint64_t a = x & low;
    const uint64_t b = x >> 32;
    const uint64_t c = y & low;
    const uint64_t d = y >> 32;
    const uint64_t m = b * c + ((a * c) >> 32);
    const uint64_t n = a * d + (m & low);
    return b * d + (m >> 32) + (n >> 32);
}

/* How many bits a number needs: 0 for 0. */
static inline uint64_t vr_bitlen_u64(uint64_t x) {
    uint64_t rest = x;
    uint64_t n = UINT64_C(0);
    uint64_t half = UINT64_C(32);
    while (half != UINT64_C(0)) {
        if ((rest >> half) != UINT64_C(0)) {
            rest = rest >> half;
            n = n + half;
        }
        half = half >> 1;
    }
    return n + rest;
}

/* How many bits are 0 below the lowest 1: 64 for 0. */
static inline uint64_t vr_zeros_u64(uint64_t x) {
    return x == UINT64_C(0) ? UINT64_C(64) : vr_bitlen_u64(x & (UINT64_C(0) - x)) - UINT64_C(1);
}

/*
 * The square root, correctly rounded. The number is taken as m * s * s, with a
 * power of two for s and m from 1 to 4; the root of m is worked out bit by bit,
 * to one bit more than a double has, and the last one rounds it: a remainder
 * says that the root is above it, and no root lies in the middle.
 */
static inline double vr_sqrt(double x) {
    double r = x; /* 0, infinity and NaN are their own */
    if (x < 0x0p+0) {
        r = (x - x) / (x - x); /* NaN */
    } else if (x > 0x0p+0 && x <= 0x1.fffffffffffffp+1023) {
        double m = x;
        double s = 0x1p+0;
        uint64_t rest = UINT64_C(0);
        uint64_t root = UINT64_C(0);
        uint64_t sum = UINT64_C(0);
        uint64_t bit = UINT64_C(1) << 53;
        while (m >= 0x1p+64) {
            m = m * 0x1p-64;
            s = s * 0x1p+32;
        }
        while (m < 0x1p-64) {
            m = m * 0x1p+64;
            s = s * 0x1p-32;
        }
        while (m >= 0x1p+2) {
            m = m * 0x1p-2;
            s = s * 0x1p+1;
        }
        while (m < 0x1p+0) {
            m = m * 0x1p+2;
            s = s * 0x1p-1;
        }
        rest = (uint64_t)(m * 0x1p+53);
        while (bit != UINT64_C(0)) {
            if (sum + bit <= rest) {
                sum = sum + bit;
                rest = rest - sum;
                sum = sum + bit;
                root = root + bit;
            }
            rest = rest << 1;
            bit = bit >> 1;
        }
        if (rest != UINT64_C(0)) {
            root = root + (root & UINT64_C(1));
        }
        r = (double)(root >> 1) * 0x1p-52 * s;
    }
    return r;
}

/* Arithmetic on numbers without a sign, with 32 bits when they have fewer. */
static inline uint8_t vr_add_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x + (uint32_t)y);
}
static inline uint16_t vr_add_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x + (uint32_t)y);
}
static inline uint32_t vr_add_u32(uint32_t x, uint32_t y) {
    return x + y;
}
static inline uint64_t vr_add_u64(uint64_t x, uint64_t y) {
    return x + y;
}
static inline uint8_t vr_sub_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x - (uint32_t)y);
}
static inline uint16_t vr_sub_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x - (uint32_t)y);
}
static inline uint32_t vr_sub_u32(uint32_t x, uint32_t y) {
    return x - y;
}
static inline uint64_t vr_sub_u64(uint64_t x, uint64_t y) {
    return x - y;
}
static inline uint8_t vr_mul_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x * (uint32_t)y);
}
static inline uint16_t vr_mul_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x * (uint32_t)y);
}
static inline uint32_t vr_mul_u32(uint32_t x, uint32_t y) {
    return x * y;
}
static inline uint64_t vr_mul_u64(uint64_t x, uint64_t y) {
    return x * y;
}
static inline uint8_t vr_div_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x / (uint32_t)y);
}
static inline uint16_t vr_div_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x / (uint32_t)y);
}
static inline uint32_t vr_div_u32(uint32_t x, uint32_t y) {
    return x / y;
}
static inline uint64_t vr_div_u64(uint64_t x, uint64_t y) {
    return x / y;
}
static inline uint8_t vr_rem_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x % (uint32_t)y);
}
static inline uint16_t vr_rem_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x % (uint32_t)y);
}
static inline uint32_t vr_rem_u32(uint32_t x, uint32_t y) {
    return x % y;
}
static inline uint64_t vr_rem_u64(uint64_t x, uint64_t y) {
    return x % y;
}
static inline uint8_t vr_neg_u8(uint8_t x) {
    return (uint8_t)((uint32_t)0 - (uint32_t)x);
}
static inline uint16_t vr_neg_u16(uint16_t x) {
    return (uint16_t)((uint32_t)0 - (uint32_t)x);
}
static inline uint32_t vr_neg_u32(uint32_t x) {
    return (uint32_t)0 - x;
}
static inline uint64_t vr_neg_u64(uint64_t x) {
    return (uint64_t)0 - x;
}

/* Operations on the bits of a number. */
static inline int8_t vr_and_s8(int8_t x, int8_t y) {
    return (int8_t)(x & y);
}
static inline int16_t vr_and_s16(int16_t x, int16_t y) {
    return (int16_t)(x & y);
}
static inline int32_t vr_and_s32(int32_t x, int32_t y) {
    return x & y;
}
static inline int64_t vr_and_s64(int64_t x, int64_t y) {
    return x & y;
}
static inline uint8_t vr_and_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x & (uint32_t)y);
}
static inline uint16_t vr_and_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x & (uint32_t)y);
}
static inline uint32_t vr_and_u32(uint32_t x, uint32_t y) {
    return x & y;
}
static inline uint64_t vr_and_u64(uint64_t x, uint64_t y) {
    return x & y;
}
static inline int8_t vr_or_s8(int8_t x, int8_t y) {
    return (int8_t)(x | y);
}
static inline int16_t vr_or_s16(int16_t x, int16_t y) {
    return (int16_t)(x | y);
}
static inline int32_t vr_or_s32(int32_t x, int32_t y) {
    return x | y;
}
static inline int64_t vr_or_s64(int64_t x, int64_t y) {
    return x | y;
}
static inline uint8_t vr_or_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x | (uint32_t)y);
}
static inline uint16_t vr_or_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x | (uint32_t)y);
}
static inline uint32_t vr_or_u32(uint32_t x, uint32_t y) {
    return x | y;
}
static inline uint64_t vr_or_u64(uint64_t x, uint64_t y) {
    return x | y;
}
static inline int8_t vr_xor_s8(int8_t x, int8_t y) {
    return (int8_t)(x ^ y);
}
static inline int16_t vr_xor_s16(int16_t x, int16_t y) {
    return (int16_t)(x ^ y);
}
static inline int32_t vr_xor_s32(int32_t x, int32_t y) {
    return x ^ y;
}
static inline int64_t vr_xor_s64(int64_t x, int64_t y) {
    return x ^ y;
}
static inline uint8_t vr_xor_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x ^ (uint32_t)y);
}
static inline uint16_t vr_xor_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x ^ (uint32_t)y);
}
static inline uint32_t vr_xor_u32(uint32_t x, uint32_t y) {
    return x ^ y;
}
static inline uint64_t vr_xor_u64(uint64_t x, uint64_t y) {
    return x ^ y;
}
static inline int8_t vr_andnot_s8(int8_t x, int8_t y) {
    return (int8_t)(x & (int8_t)~y);
}
static inline int16_t vr_andnot_s16(int16_t x, int16_t y) {
    return (int16_t)(x & (int16_t)~y);
}
static inline int32_t vr_andnot_s32(int32_t x, int32_t y) {
    return x & ~y;
}
static inline int64_t vr_andnot_s64(int64_t x, int64_t y) {
    return x & ~y;
}
static inline uint8_t vr_andnot_u8(uint8_t x, uint8_t y) {
    return (uint8_t)((uint32_t)x & ~(uint32_t)y);
}
static inline uint16_t vr_andnot_u16(uint16_t x, uint16_t y) {
    return (uint16_t)((uint32_t)x & ~(uint32_t)y);
}
static inline uint32_t vr_andnot_u32(uint32_t x, uint32_t y) {
    return x & ~y;
}
static inline uint64_t vr_andnot_u64(uint64_t x, uint64_t y) {
    return x & ~y;
}
static inline int8_t vr_compl_s8(int8_t x) {
    return (int8_t)(~x);
}
static inline int16_t vr_compl_s16(int16_t x) {
    return (int16_t)(~x);
}
static inline int32_t vr_compl_s32(int32_t x) {
    return ~x;
}
static inline int64_t vr_compl_s64(int64_t x) {
    return ~x;
}
static inline uint8_t vr_compl_u8(uint8_t x) {
    return (uint8_t)(~(uint32_t)x);
}
static inline uint16_t vr_compl_u16(uint16_t x) {
    return (uint16_t)(~(uint32_t)x);
}
static inline uint32_t vr_compl_u32(uint32_t x) {
    return ~x;
}
static inline uint64_t vr_compl_u64(uint64_t x) {
    return ~x;
}

/* Truth values. */
static inline bool vr_and_bool(bool x, bool y) {
    return x && y;
}
static inline bool vr_or_bool(bool x, bool y) {
    return x || y;
}
static inline bool vr_xor_bool(bool x, bool y) {
    return x != y;
}
static inline bool vr_eq_bool(bool x, bool y) {
    return x == y;
}
static inline bool vr_ne_bool(bool x, bool y) {
    return x != y;
}
static inline bool vr_not_bool(bool x) {
    return !x;
}

/* Arithmetic on floats, each operation rounded by itself. */
static inline float vr_add_f32(float x, float y) {
    return x + y;
}
static inline float vr_sub_f32(float x, float y) {
    return x - y;
}
static inline float vr_mul_f32(float x, float y) {
    return x * y;
}
static inline float vr_div_f32(float x, float y) {
    return x / y;
}
static inline float vr_neg_f32(float x) {
    return -x;
}
static inline double vr_add_f64(double x, double y) {
    return x + y;
}
static inline double vr_sub_f64(double x, double y) {
    return x - y;
}
static inline double vr_mul_f64(double x, double y) {
    return x * y;
}
static inline double vr_div_f64(double x, double y) {
    return x / y;
}
static inline double vr_neg_f64(double x) {
    return -x;
}

/* Comparisons. An address is compared as a number. */
static inline bool vr_eq_f32(float x, float y) {
    return x == y;
}
static inline bool vr_ne_f32(float x, float y) {
    return x != y;
}
static inline bool vr_lt_f32(float x, float y) {
    return x < y;
}
static inline bool vr_le_f32(float x, float y) {
    return x <= y;
}
static inline bool vr_gt_f32(float x, float y) {
    return x > y;
}
static inline bool vr_ge_f32(float x, float y) {
    return x >= y;
}
static inline bool vr_eq_f64(double x, double y) {
    return x == y;
}
static inline bool vr_ne_f64(double x, double y) {
    return x != y;
}
static inline bool vr_lt_f64(double x, double y) {
    return x < y;
}
static inline bool vr_le_f64(double x, double y) {
    return x <= y;
}
static inline bool vr_gt_f64(double x, double y) {
    return x > y;
}
static inline bool vr_ge_f64(double x, double y) {
    return x >= y;
}
static inline bool vr_eq_ptr(uintptr_t x, uintptr_t y) {
    return x == y;
}
static inline bool vr_ne_ptr(uintptr_t x, uintptr_t y) {
    return x != y;
}
static inline bool vr_lt_ptr(uintptr_t x, uintptr_t y) {
    return x < y;
}
static inline bool vr_le_ptr(uintptr_t x, uintptr_t y) {
    return x <= y;
}
static inline bool vr_gt_ptr(uintptr_t x, uintptr_t y) {
    return x > y;
}
static inline bool vr_ge_ptr(uintptr_t x, uintptr_t y) {
    return x >= y;
}
static inline bool vr_eq_s8(int8_t x, int8_t y) {
    return x == y;
}
static inline bool vr_ne_s8(int8_t x, int8_t y) {
    return x != y;
}
static inline bool vr_lt_s8(int8_t x, int8_t y) {
    return x < y;
}
static inline bool vr_le_s8(int8_t x, int8_t y) {
    return x <= y;
}
static inline bool vr_gt_s8(int8_t x, int8_t y) {
    return x > y;
}
static inline bool vr_ge_s8(int8_t x, int8_t y) {
    return x >= y;
}
static inline bool vr_eq_u8(uint8_t x, uint8_t y) {
    return x == y;
}
static inline bool vr_ne_u8(uint8_t x, uint8_t y) {
    return x != y;
}
static inline bool vr_lt_u8(uint8_t x, uint8_t y) {
    return x < y;
}
static inline bool vr_le_u8(uint8_t x, uint8_t y) {
    return x <= y;
}
static inline bool vr_gt_u8(uint8_t x, uint8_t y) {
    return x > y;
}
static inline bool vr_ge_u8(uint8_t x, uint8_t y) {
    return x >= y;
}
static inline bool vr_eq_s16(int16_t x, int16_t y) {
    return x == y;
}
static inline bool vr_ne_s16(int16_t x, int16_t y) {
    return x != y;
}
static inline bool vr_lt_s16(int16_t x, int16_t y) {
    return x < y;
}
static inline bool vr_le_s16(int16_t x, int16_t y) {
    return x <= y;
}
static inline bool vr_gt_s16(int16_t x, int16_t y) {
    return x > y;
}
static inline bool vr_ge_s16(int16_t x, int16_t y) {
    return x >= y;
}
static inline bool vr_eq_u16(uint16_t x, uint16_t y) {
    return x == y;
}
static inline bool vr_ne_u16(uint16_t x, uint16_t y) {
    return x != y;
}
static inline bool vr_lt_u16(uint16_t x, uint16_t y) {
    return x < y;
}
static inline bool vr_le_u16(uint16_t x, uint16_t y) {
    return x <= y;
}
static inline bool vr_gt_u16(uint16_t x, uint16_t y) {
    return x > y;
}
static inline bool vr_ge_u16(uint16_t x, uint16_t y) {
    return x >= y;
}
static inline bool vr_eq_s32(int32_t x, int32_t y) {
    return x == y;
}
static inline bool vr_ne_s32(int32_t x, int32_t y) {
    return x != y;
}
static inline bool vr_lt_s32(int32_t x, int32_t y) {
    return x < y;
}
static inline bool vr_le_s32(int32_t x, int32_t y) {
    return x <= y;
}
static inline bool vr_gt_s32(int32_t x, int32_t y) {
    return x > y;
}
static inline bool vr_ge_s32(int32_t x, int32_t y) {
    return x >= y;
}
static inline bool vr_eq_u32(uint32_t x, uint32_t y) {
    return x == y;
}
static inline bool vr_ne_u32(uint32_t x, uint32_t y) {
    return x != y;
}
static inline bool vr_lt_u32(uint32_t x, uint32_t y) {
    return x < y;
}
static inline bool vr_le_u32(uint32_t x, uint32_t y) {
    return x <= y;
}
static inline bool vr_gt_u32(uint32_t x, uint32_t y) {
    return x > y;
}
static inline bool vr_ge_u32(uint32_t x, uint32_t y) {
    return x >= y;
}
static inline bool vr_eq_s64(int64_t x, int64_t y) {
    return x == y;
}
static inline bool vr_ne_s64(int64_t x, int64_t y) {
    return x != y;
}
static inline bool vr_lt_s64(int64_t x, int64_t y) {
    return x < y;
}
static inline bool vr_le_s64(int64_t x, int64_t y) {
    return x <= y;
}
static inline bool vr_gt_s64(int64_t x, int64_t y) {
    return x > y;
}
static inline bool vr_ge_s64(int64_t x, int64_t y) {
    return x >= y;
}
static inline bool vr_eq_u64(uint64_t x, uint64_t y) {
    return x == y;
}
static inline bool vr_ne_u64(uint64_t x, uint64_t y) {
    return x != y;
}
static inline bool vr_lt_u64(uint64_t x, uint64_t y) {
    return x < y;
}
static inline bool vr_le_u64(uint64_t x, uint64_t y) {
    return x <= y;
}
static inline bool vr_gt_u64(uint64_t x, uint64_t y) {
    return x > y;
}
static inline bool vr_ge_u64(uint64_t x, uint64_t y) {
    return x >= y;
}
```
