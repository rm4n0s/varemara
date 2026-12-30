# The shapes of the native backend in the checked mode

In the checked mode (SPEC §22.4) the native backend writes one shape of code for each operation of the lowered form. This document has them all. The validator is written from it and from [LOWERED.md](LOWERED.md), and not from the backend.

What the code of an operation is depends on the operation and on the types of its operands, and never on what the operands are: a constant, a variable and a sum are worked out first, each by its own shape, and the operation then finds the values in registers. No shape looks at what stands beside it. `internal/native/amd64/checked.go` writes them; `TestShapes` compiles the function of every block below and compares the bytes with those of the instructions beside it.

**How to read a block.** The first part is a function in the format of LOWERED.md, the second one all the instructions of that function, its start and its end included, in the syntax of the assembler of SPEC §14.3. An address that the linker fills in stands as its name: `call callee`, `[rel table]`. A number in an instruction has the shortest form that the instruction has for it, and one from 0 to 2^32-1 goes into a register by its lower half, which makes the upper one zero: `mov rcx, 72` in the prose is `mov ecx, 72` in a block. A jump back to a place that is near has the short form. All of them are those that the assembler takes for the same line.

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

## The frame

The code follows the calling convention of System V for x86-64. `rbp` is the frame pointer. `rbx` and `r12` to `r15` are not used. Nothing is kept in a register from one statement to the next, and `rax`, `rcx`, `rdx`, `rsi`, `rdi`, `r8` to `r11` and all `xmm` registers may be changed by any statement.

**The start** of a function is `push rbp`, `mov rbp, rsp`, `mov r11, <size>`, `sub rsp, r11`. The size of the frame is a multiple of 32.

What lies in the frame gets its place in this order, downwards from `rbp`: each time the offset grows by the size of the thing and is then rounded up to its alignment.

1. **The words that came as arguments**, 8 bytes each, in the order of the convention: the parameters, and behind the first one the address for the result, when the result is a struct or an array (when there is no parameter, or only one, it is the last). An integer, a pointer or a truth value is one word in the next of `rdi`, `rsi`, `rdx`, `rcx`, `r8`, `r9`; a float is one in the next of `xmm0` to `xmm7`; a struct or an array is one word, its address, as an integer is. A word that finds no register is on the stack of the caller, the first one at `[rbp + 16]`, and goes through `rax`. A parameter of no bytes is no word, and lies where the words before it end; a result of no bytes has no address.
2. **A copy of each parameter that is a struct or an array**, in the order of the parameters. All other parameters live where their word is.
3. **The variables**, in their order.
4. **What a statement keeps** while it is worked out. Its places are free again after the statement.
5. At the lower end, from `rsp` upwards, **the arguments on the stack** of the calls of the function.

After the parameters the bytes from the last variable up to where the parameters and their copies end are made zero at once, the gaps between them included. Then come the statements, and behind the last one always **the end**: `leave`, `ret`. A `return` has an end of its own.

```lowered
func @nothing "nothing" () void {
	return
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	leave
	ret
	leave
	ret
```

```lowered
func @parameters "parameters" (%a int8, %b uint32, %c float64, %d float32, %e bool, %f ptr) void {
	return
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	movsd qword [rbp - 24], xmm0
	movsd qword [rbp - 32], xmm1
	mov qword [rbp - 40], rdx
	mov qword [rbp - 48], rcx
	leave
	ret
	leave
	ret
```

```lowered
func @parametersOnTheStack "parametersOnTheStack" (%a int64, %b int64, %c int64, %d int64, %e int64, %f int64, %g int64, %h int16) int16 {
	return %h
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov qword [rbp - 24], rdx
	mov qword [rbp - 32], rcx
	mov qword [rbp - 40], r8
	mov qword [rbp - 48], r9
	mov rax, qword [rbp + 16]
	mov qword [rbp - 56], rax
	mov rax, qword [rbp + 24]
	mov qword [rbp - 64], rax
	lea rax, [rbp - 64]
	movsx rax, word [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @parameterOfNoBytes "parameterOfNoBytes" (%a Nothing, %b int64) int64 {
	return %b
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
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
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	lea rax, [rbp - 35]
	mov qword [rax], 0
	mov qword [rax + 8], 0
	mov qword [rax + 16], 0
	mov qword [rax + 24], 0
	mov word [rax + 32], 0
	mov byte [rax + 34], 0
	leave
	ret
	leave
	ret
```

**A frame at a multiple of 32.** When something in the frame has an alignment of 32 (the elements of a vector of 256 bits), `rbp` is rounded down to one, and the first place of the frame keeps what `rsp` was. The start is `push rbp`, `mov r11, rsp`, `mov rbp, rsp`, `and rbp, -32`, `mov rsp, rbp`, `push r11`, `mov r11, <size less 8>`, `sub rsp, r11`, `mov r10, [rbp - 8]`. The arguments on the stack are found from `r10`, and the end is `mov rsp, [rbp - 8]`, `pop rbp`, `ret`.

```lowered
func @wide "wide" (%a int64, %b int64, %c int64, %d int64, %e int64, %f int64, %g int64) void {
	var %v Lanes
	return
}
```
```asm
	push rbp
	mov r11, rsp
	mov rbp, rsp
	and rbp, -32
	mov rsp, rbp
	push r11
	mov r11d, 88
	sub rsp, r11
	mov r10, qword [rbp - 8]
	mov qword [rbp - 16], rdi
	mov qword [rbp - 24], rsi
	mov qword [rbp - 32], rdx
	mov qword [rbp - 40], rcx
	mov qword [rbp - 48], r8
	mov qword [rbp - 56], r9
	mov rax, qword [r10 + 16]
	mov qword [rbp - 64], rax
	lea rax, [rbp - 96]
	mov qword [rax], 0
	mov qword [rax + 8], 0
	mov qword [rax + 16], 0
	mov qword [rax + 24], 0
	mov rsp, qword [rbp - 8]
	pop rbp
	ret
	mov rsp, qword [rbp - 8]
	pop rbp
	ret
```

## Copying and making zero

**A copy** of n bytes goes from where `rcx` points to where `rax` points. Up to 64 bytes it is done in words by way of `rdx`: as many of 8 bytes as there are, then at most one each of 4, 2 and 1. More than 64 are copied by `rep movsb`, with `rdi`, `rsi` and `rcx` set from `rax`, `rcx` and the number.

**Making n bytes zero** where `rax` points has the same two forms: a `mov` of 0 for each word, and `rep stosb` for more than 64.

The parameters and the results below show both. A struct is returned by copying it to the address that the caller gave.

```lowered
func @smallStruct "smallStruct" (%p Pair) Pair {
	return %p
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov rcx, qword [rbp - 8]
	lea rax, [rbp - 32]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	lea rax, [rbp - 32]
	mov rcx, rax
	mov rax, qword [rbp - 16]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	leave
	ret
	leave
	ret
```

```lowered
func @oddStruct "oddStruct" (%p *[15]uint8) [15]uint8 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rcx, rax
	mov rax, qword [rbp - 16]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov edx, dword [rcx + 8]
	mov dword [rax + 8], edx
	mov dx, word [rcx + 12]
	mov word [rax + 12], dx
	mov dl, byte [rcx + 14]
	mov byte [rax + 14], dl
	leave
	ret
	leave
	ret
```

```lowered
func @largeStruct "largeStruct" (%p Large) Large {
	return %p
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 96
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov rcx, qword [rbp - 8]
	lea rax, [rbp - 88]
	mov rdi, rax
	mov rsi, rcx
	mov ecx, 72
	rep movsb
	lea rax, [rbp - 88]
	mov rcx, rax
	mov rax, qword [rbp - 16]
	mov rdi, rax
	mov rsi, rcx
	mov ecx, 72
	rep movsb
	leave
	ret
	leave
	ret
```

```lowered
func @structBehindTwo "structBehindTwo" (%p Pair, %q Pair) Pair {
	return %q
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov qword [rbp - 24], rdx
	mov rcx, qword [rbp - 8]
	lea rax, [rbp - 40]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	mov rcx, qword [rbp - 24]
	lea rax, [rbp - 56]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	lea rax, [rbp - 56]
	mov rcx, rax
	mov rax, qword [rbp - 16]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	leave
	ret
	leave
	ret
```

```lowered
func @zeroStruct "zeroStruct" () Pair {
	return zero(Pair)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov rax, qword [rbp - 8]
	mov qword [rax], 0
	mov qword [rax + 8], 0
	leave
	ret
	leave
	ret
```

```lowered
func @manyVariables "manyVariables" () void {
	var %a [65]uint8
	return
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 96
	sub rsp, r11
	lea rax, [rbp - 65]
	mov rdi, rax
	mov ecx, 65
	mov eax, 0
	rep stosb
	leave
	ret
	leave
	ret
```

## Places

The address of a place is worked out into `rax`.

| Place | Code |
|---|---|
| `%x` | `lea rax, [rbp + <offset>]` |
| `@x` | `lea rax, [rel x]` |
| `(*<value>)` | the value |
| `<place>.<field>` | the place, `mov rcx, <offset of the field>`, `add rax, rcx` |
| `<place>[<index>]` | the index, `push rax`, the place, `pop rcx`, `mov rdx, <size of an element>`, `imul rcx, rdx`, `add rax, rcx` |

`&<place>`, the address as a value, is the same code.

```lowered
func @addressOfVariable "addressOfVariable" (%x int64) *int64 {
	return &%x
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfGlobal "addressOfGlobal" () *int64 {
	return &@number
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	lea rax, [rel number]
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfTarget "addressOfTarget" (%p *int64) *int64 {
	return &(*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfField "addressOfField" (%p *Pair) *int32 {
	return &(*%p).b
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov ecx, 8
	add rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfElement "addressOfElement" (%p *[10]Pair, %i int64) *Pair {
	return &(*%p)[%i]
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov edx, 16
	imul rcx, rdx
	add rax, rcx
	leave
	ret
	leave
	ret
```

## Values

A value that is no struct and no array is worked out into `rax`, as all 64 bits of it: an integer of fewer bits is extended, with its sign when its type has one and with zeros when not; a truth value is 0 or 1; a float is its bits, with zeros above those of a `float32`: it comes out of a register for floats by `movq rax, xmm0`, or as a `float32` by `movd eax, xmm0`, which makes the upper half zero. (Some instructions leave there what the register held before.) An operation that can leave the range of its type is followed by **the extension** of the result, which depends on the type alone:

| Type | Load from `[rax]` | Extension |
|---|---|---|
| `int8` | `movsx rax, byte [rax]` | `movsx rax, al` |
| `int16` | `movsx rax, word [rax]` | `movsx rax, ax` |
| `int32` | `movsxd rax, dword [rax]` | `movsxd rax, eax` |
| `uint8`, `bool` | `movzx eax, byte [rax]` | `movzx eax, al` |
| `uint16` | `movzx eax, word [rax]` | `movzx eax, ax` |
| `uint32`, `float32` | `mov eax, dword [rax]` | `mov eax, eax` |
| all others | `mov rax, qword [rax]` | none |

**A constant** is `mov rax, <number>`: the number as the register holds it. **The zero value** is `mov rax, 0`. The address of a function or of constant bytes is `lea rax, [rel x]`.

```lowered
func @constantSmall "constantSmall" () int64 {
	return 7
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov eax, 7
	leave
	ret
	leave
	ret
```

```lowered
func @constantNegative "constantNegative" () int32 {
	return -7:int32
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov rax, -7
	leave
	ret
	leave
	ret
```

```lowered
func @constantLarge "constantLarge" () int64 {
	return 81985529216486895
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov rax, 81985529216486895
	leave
	ret
	leave
	ret
```

```lowered
func @constantFloat "constantFloat" () float64 {
	return 1.5:float64
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov rax, 4609434218613702656
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @constantFloat32 "constantFloat32" () float32 {
	return 1.5:float32
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov eax, 1069547520
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @constantTrue "constantTrue" () bool {
	return true
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov eax, 1
	leave
	ret
	leave
	ret
```

```lowered
func @zeroValue "zeroValue" () float64 {
	return zero(float64)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	mov eax, 0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfFunction "addressOfFunction" () func(*Context, int64) int64 {
	return fn(@callee)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	lea rax, [rel callee]
	leave
	ret
	leave
	ret
```

```lowered
func @addressOfData "addressOfData" () *uint8 {
	return data(@text)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	lea rax, [rel text]
	leave
	ret
	leave
	ret
```

**A value in a place** is the address of the place and the load of its type.

```lowered
func @load_int8 "load_int8" (%p *int8) int8 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsx rax, byte [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_int16 "load_int16" (%p *int16) int16 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsx rax, word [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_int32 "load_int32" (%p *int32) int32 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsxd rax, dword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_int64 "load_int64" (%p *int64) int64 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_uint8 "load_uint8" (%p *uint8) uint8 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, byte [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_uint16 "load_uint16" (%p *uint16) uint16 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, word [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_uint32 "load_uint32" (%p *uint32) uint32 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov eax, dword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_uint64 "load_uint64" (%p *uint64) uint64 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_bool "load_bool" (%p *bool) bool {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, byte [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_ptr "load_ptr" (%p *ptr) ptr {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @load_float32 "load_float32" (%p *float32) float32 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov eax, dword [rax]
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @load_float64 "load_float64" (%p *float64) float64 {
	return (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rax, qword [rax]
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

**What the processor has** is a call of the function `vr_cpu_features`, which the compiler adds to a program that asks.

```lowered
func @cpuFeatures "cpuFeatures" () uint32 {
	return cpufeatures
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	call vr_cpu_features
	leave
	ret
	leave
	ret
```

The function has no other form than this one, byte for byte. It is the only code that the compiler writes without a function of the lowered form. The bits of the result are those of `internal/cpu`: 1 SSSE3, 2 SSE4.1, 4 SSE4.2, 8 AVX, 16 AVX2, 32 BMI2, 64 AES, 128 PCLMUL, 256 SHA. `esi` is 1 when the system saves the registers `ymm`, and AVX and AVX2 count only then.

```cpu
53                    push rbx
45 31 c0              xor r8d, r8d
31 c0                 xor eax, eax
31 c9                 xor ecx, ecx
0f a2                 cpuid
41 89 c1              mov r9d, eax
b8 01 00 00 00        mov eax, 1
31 c9                 xor ecx, ecx
0f a2                 cpuid
41 89 ca              mov r10d, ecx
31 f6                 xor esi, esi
41 f7 c2 00 00 00 08  test r10d, 134217728
0f 84 0f 00 00 00     je 0x37
31 c9                 xor ecx, ecx
0f 01 d0              xgetbv
83 e0 06              and eax, 6
83 f8 06              cmp eax, 6
40 0f 94 c6           sete sil
44 89 d0              mov eax, r10d
d1 e8                 shr eax, 1
83 e0 01              and eax, 1
f7 d8                 neg eax
25 80 00 00 00        and eax, 128
41 09 c0              or r8d, eax
44 89 d0              mov eax, r10d
c1 e8 09              shr eax, 9
83 e0 01              and eax, 1
f7 d8                 neg eax
83 e0 01              and eax, 1
41 09 c0              or r8d, eax
44 89 d0              mov eax, r10d
c1 e8 13              shr eax, 19
83 e0 01              and eax, 1
f7 d8                 neg eax
83 e0 02              and eax, 2
41 09 c0              or r8d, eax
44 89 d0              mov eax, r10d
c1 e8 14              shr eax, 20
83 e0 01              and eax, 1
f7 d8                 neg eax
83 e0 04              and eax, 4
41 09 c0              or r8d, eax
44 89 d0              mov eax, r10d
c1 e8 19              shr eax, 25
83 e0 01              and eax, 1
f7 d8                 neg eax
83 e0 40              and eax, 64
41 09 c0              or r8d, eax
44 89 d0              mov eax, r10d
c1 e8 1c              shr eax, 28
83 e0 01              and eax, 1
21 f0                 and eax, esi
f7 d8                 neg eax
83 e0 08              and eax, 8
41 09 c0              or r8d, eax
41 83 f9 07           cmp r9d, 7
0f 82 3d 00 00 00     jb 0xe7
b8 07 00 00 00        mov eax, 7
31 c9                 xor ecx, ecx
0f a2                 cpuid
89 d8                 mov eax, ebx
c1 e8 05              shr eax, 5
83 e0 01              and eax, 1
21 f0                 and eax, esi
f7 d8                 neg eax
83 e0 10              and eax, 16
41 09 c0              or r8d, eax
89 d8                 mov eax, ebx
c1 e8 08              shr eax, 8
83 e0 01              and eax, 1
f7 d8                 neg eax
83 e0 20              and eax, 32
41 09 c0              or r8d, eax
89 d8                 mov eax, ebx
c1 e8 1d              shr eax, 29
83 e0 01              and eax, 1
f7 d8                 neg eax
25 00 01 00 00        and eax, 256
41 09 c0              or r8d, eax
44 89 c0              mov eax, r8d
5b                    pop rbx
c3                    ret
```

## Operations on one value

The value is worked out into `rax`, and then:

| Operation | Code |
|---|---|
| `neg` of an integer | `neg rax`, the extension |
| `neg` of a float | `mov rcx, <the bit of the sign>`, `xor rax, rcx` |
| `not` | `xor rax, 1` |
| `compl` | `not rax`, the extension |
| `sqrt` | `movq xmm0, rax`, `sqrtsd xmm0, xmm0`, `movq rax, xmm0` |
| `bitlen` | `mov rcx, -1`, `bsr rax, rax`, `cmove rax, rcx`, `add rax, 1`: `bsr` sets the flag "equal" for 0 |
| `trailingzeros` | `mov rcx, 64`, `bsf rax, rax`, `cmove rax, rcx` |

```lowered
func @negate "negate" (%x int64) int64 {
	return neg(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	neg rax
	leave
	ret
	leave
	ret
```

```lowered
func @negate8 "negate8" (%x int8) int8 {
	return neg(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movsx rax, byte [rax]
	neg rax
	movsx rax, al
	leave
	ret
	leave
	ret
```

```lowered
func @negateFloat64 "negateFloat64" (%x float64) float64 {
	return neg(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rcx, 9223372036854775808
	xor rax, rcx
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @negateFloat32 "negateFloat32" (%x float32) float32 {
	return neg(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	mov ecx, 2147483648
	xor rax, rcx
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @notOf "notOf" (%x bool) bool {
	return not(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	xor rax, 1
	leave
	ret
	leave
	ret
```

```lowered
func @complement "complement" (%x uint16) uint16 {
	return compl(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movzx eax, word [rax]
	not rax
	movzx eax, ax
	leave
	ret
	leave
	ret
```

```lowered
func @squareRoot "squareRoot" (%x float64) float64 {
	return sqrt(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	sqrtsd xmm0, xmm0
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @bitLength "bitLength" (%x uint64) uint64 {
	return bitlen(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rcx, -1
	bsr rax, rax
	cmove rax, rcx
	add rax, 1
	leave
	ret
	leave
	ret
```

```lowered
func @trailingZeros "trailingZeros" (%x uint64) uint64 {
	return trailingzeros(%x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov ecx, 64
	bsf rax, rax
	cmove rax, rcx
	leave
	ret
	leave
	ret
```

## Operations on two integers, truth values or pointers

The second value is worked out into `rax` and waits on the stack (`push rax`), the first one is worked out into `rax`, and `pop rcx` brings the second one back. Then the operation works on all 64 bits of both, and the extension of the type of the operands follows. (For a type of 64 bits there is none.)

| Operation | Code |
|---|---|
| `+`, `-`, `&`, `\|`, `^` | `add`, `sub`, `and`, `or`, `xor` with `rax, rcx` |
| `*` | `imul rax, rcx` |
| `&^` | `not rcx`, `and rax, rcx` |
| `*high` | `mul rcx`, `mov rax, rdx` |
| `+ptr` | `mov rdx, <size of what the pointer points to>`, `imul rcx, rdx`, `add rax, rcx`; the size is 1 for a `ptr` |

```lowered
func @add "add" (%x int64, %y int64) int64 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	add rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @subtract "subtract" (%x int64, %y int64) int64 {
	return (%x - %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	sub rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @and "and" (%x int64, %y int64) int64 {
	return (%x & %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	and rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @or "or" (%x int64, %y int64) int64 {
	return (%x | %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	or rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @xor "xor" (%x int64, %y int64) int64 {
	return (%x ^ %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	xor rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @multiply "multiply" (%x int64, %y int64) int64 {
	return (%x * %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	imul rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @andNot "andNot" (%x int64, %y int64) int64 {
	return (%x &^ %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	not rcx
	and rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @multiplyHigh "multiplyHigh" (%x uint64, %y uint64) uint64 {
	return (%x *high %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mul rcx
	mov rax, rdx
	leave
	ret
	leave
	ret
```

The extension, once for each type:

```lowered
func @add_int8 "add_int8" (%x int8, %y int8) int8 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsx rax, byte [rax]
	push rax
	lea rax, [rbp - 8]
	movsx rax, byte [rax]
	pop rcx
	add rax, rcx
	movsx rax, al
	leave
	ret
	leave
	ret
```

```lowered
func @add_int16 "add_int16" (%x int16, %y int16) int16 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsx rax, word [rax]
	push rax
	lea rax, [rbp - 8]
	movsx rax, word [rax]
	pop rcx
	add rax, rcx
	movsx rax, ax
	leave
	ret
	leave
	ret
```

```lowered
func @add_int32 "add_int32" (%x int32, %y int32) int32 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	add rax, rcx
	movsxd rax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @add_uint8 "add_uint8" (%x uint8, %y uint8) uint8 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movzx eax, byte [rax]
	push rax
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	pop rcx
	add rax, rcx
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @add_uint16 "add_uint16" (%x uint16, %y uint16) uint16 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movzx eax, word [rax]
	push rax
	lea rax, [rbp - 8]
	movzx eax, word [rax]
	pop rcx
	add rax, rcx
	movzx eax, ax
	leave
	ret
	leave
	ret
```

```lowered
func @add_uint32 "add_uint32" (%x uint32, %y uint32) uint32 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	pop rcx
	add rax, rcx
	mov eax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @add_uint64 "add_uint64" (%x uint64, %y uint64) uint64 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	add rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @andOfBools "andOfBools" (%x bool, %y bool) bool {
	return (%x & %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movzx eax, byte [rax]
	push rax
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	pop rcx
	and rax, rcx
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @elementOf "elementOf" (%p *Pair, %i int64) *Pair {
	return (%p +ptr %i)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov edx, 16
	imul rcx, rdx
	add rax, rcx
	leave
	ret
	leave
	ret
```

```lowered
func @byteOf "byteOf" (%p ptr, %i int64) ptr {
	return (%p +ptr %i)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov edx, 1
	imul rcx, rdx
	add rax, rcx
	leave
	ret
	leave
	ret
```

**A division** of numbers without a sign is `xor rdx, rdx`, `div rcx`. With a sign, the smallest value by -1 is what the processor refuses, so a divisor of -1 takes a way of its own: the quotient is the negation, and the remainder 0. The remainder is in `rdx` and goes to `rax`. (The divisor is not 0: a statement before has looked.)

```lowered
func @divide_int64 "divide_int64" (%x int64, %y int64) int64 {
	return (%x / %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rcx, -1
	je .1
	cqo
	idiv rcx
	jmp .2
.1:
	neg rax
.2:
	leave
	ret
	leave
	ret
```

```lowered
func @remainder_int64 "remainder_int64" (%x int64, %y int64) int64 {
	return (%x % %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rcx, -1
	je .1
	cqo
	idiv rcx
	mov rax, rdx
	jmp .2
.1:
	mov eax, 0
.2:
	leave
	ret
	leave
	ret
```

```lowered
func @divide_int32 "divide_int32" (%x int32, %y int32) int32 {
	return (%x / %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rcx, -1
	je .1
	cqo
	idiv rcx
	jmp .2
.1:
	neg rax
.2:
	movsxd rax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @remainder_int32 "remainder_int32" (%x int32, %y int32) int32 {
	return (%x % %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rcx, -1
	je .1
	cqo
	idiv rcx
	mov rax, rdx
	jmp .2
.1:
	mov eax, 0
.2:
	movsxd rax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @divide_uint64 "divide_uint64" (%x uint64, %y uint64) uint64 {
	return (%x / %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	xor rdx, rdx
	div rcx
	leave
	ret
	leave
	ret
```

```lowered
func @remainder_uint64 "remainder_uint64" (%x uint64, %y uint64) uint64 {
	return (%x % %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	xor rdx, rdx
	div rcx
	mov rax, rdx
	leave
	ret
	leave
	ret
```

```lowered
func @divide_uint32 "divide_uint32" (%x uint32, %y uint32) uint32 {
	return (%x / %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	pop rcx
	xor rdx, rdx
	div rcx
	mov eax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @remainder_uint32 "remainder_uint32" (%x uint32, %y uint32) uint32 {
	return (%x % %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	pop rcx
	xor rdx, rdx
	div rcx
	mov rax, rdx
	mov eax, eax
	leave
	ret
	leave
	ret
```

**A shift** moves all 64 bits by `cl`, of which the processor takes the low six. `<<?` and `>>?` are for a count that may be the width or more. To the left, and to the right without a sign, `rdx` becomes all ones for a count below 64 and zero otherwise, and is combined with the result. To the right with a sign, a count above 63 becomes 63. (A count from the width of a smaller type up to 63 needs no care: the 64 bits are shifted, and the extension follows.)

```lowered
func @shift_left "shift_left" (%x int64, %n uint64) int64 {
	return (%x << %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	shl rax, cl
	leave
	ret
	leave
	ret
```

```lowered
func @shift_leftAny "shift_leftAny" (%x int64, %n uint64) int64 {
	return (%x <<? %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	shl rax, cl
	cmp rcx, 64
	sbb rdx, rdx
	and rax, rdx
	leave
	ret
	leave
	ret
```

```lowered
func @shift_right "shift_right" (%x uint64, %n uint64) uint64 {
	return (%x >> %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	shr rax, cl
	leave
	ret
	leave
	ret
```

```lowered
func @shift_rightAny "shift_rightAny" (%x uint64, %n uint64) uint64 {
	return (%x >>? %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	shr rax, cl
	cmp rcx, 64
	sbb rdx, rdx
	and rax, rdx
	leave
	ret
	leave
	ret
```

```lowered
func @shift_rightSigned "shift_rightSigned" (%x int64, %n uint64) int64 {
	return (%x >> %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	sar rax, cl
	leave
	ret
	leave
	ret
```

```lowered
func @shift_rightSignedAny "shift_rightSignedAny" (%x int64, %n uint64) int64 {
	return (%x >>? %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov edx, 63
	cmp rcx, rdx
	cmova rcx, rdx
	sar rax, cl
	leave
	ret
	leave
	ret
```

```lowered
func @shift_left8Any "shift_left8Any" (%x uint8, %n uint64) uint8 {
	return (%x <<? %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	pop rcx
	shl rax, cl
	cmp rcx, 64
	sbb rdx, rdx
	and rax, rdx
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @shift_rightSigned16Any "shift_rightSigned16Any" (%x int16, %n uint64) int16 {
	return (%x >>? %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	movsx rax, word [rax]
	pop rcx
	mov edx, 63
	cmp rcx, rdx
	cmova rcx, rdx
	sar rax, cl
	movsx rax, ax
	leave
	ret
	leave
	ret
```

**A comparison** is `cmp rax, rcx`, a `set` for the condition, and `movzx eax, al`. The orders of numbers with a sign are `setl`, `setle`, `setg` and `setge`, those of all others `setb`, `setbe`, `seta` and `setae`.

```lowered
func @equal "equal" (%x int32, %y int32) bool {
	return (%x == %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	sete al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @notEqual "notEqual" (%x int32, %y int32) bool {
	return (%x != %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	setne al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @less "less" (%x int32, %y int32) bool {
	return (%x < %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	setl al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @lessOrEqual "lessOrEqual" (%x int32, %y int32) bool {
	return (%x <= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	setle al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @greater "greater" (%x int32, %y int32) bool {
	return (%x > %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	setg al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @greaterOrEqual "greaterOrEqual" (%x int32, %y int32) bool {
	return (%x >= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	movsxd rax, dword [rax]
	pop rcx
	cmp rax, rcx
	setge al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @below "below" (%x uint64, %y uint64) bool {
	return (%x < %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rax, rcx
	setb al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @belowOrEqual "belowOrEqual" (%x uint64, %y uint64) bool {
	return (%x <= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rax, rcx
	setbe al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @above "above" (%x uint64, %y uint64) bool {
	return (%x > %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rax, rcx
	seta al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @aboveOrEqual "aboveOrEqual" (%x uint64, %y uint64) bool {
	return (%x >= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rax, rcx
	setae al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @isNil "isNil" (%p *Pair) bool {
	return (%p == nil:*Pair)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov eax, 0
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	cmp rax, rcx
	sete al
	movzx eax, al
	leave
	ret
	leave
	ret
```

## Operations on two floats

The two values are worked out as above, and `movq xmm0, rax`, `movq xmm1, rcx` bring them to where the processor works on floats. `+`, `-`, `*` and `/` are `addsd`, `subsd`, `mulsd` and `divsd` with `xmm0, xmm1`, or those that end with `ss` for a `float32`, and `movq rax, xmm0`, or `movd eax, xmm0`, brings the result back. No operation is put together with another one, so each is rounded by itself.

`ucomisd` sets the flags as for two numbers without a sign, and for a NaN "below", "equal" and "parity" at once. So an order is asked as "above" or "above or equal", for `<` and `<=` with the sides changed; equality asks for "no parity" besides, and its opposite for "parity".

```lowered
func @addFloats "addFloats" (%x float64, %y float64) float64 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	addsd xmm0, xmm1
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @subtractFloats "subtractFloats" (%x float64, %y float64) float64 {
	return (%x - %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	subsd xmm0, xmm1
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @multiplyFloats "multiplyFloats" (%x float64, %y float64) float64 {
	return (%x * %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	mulsd xmm0, xmm1
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @divideFloats "divideFloats" (%x float64, %y float64) float64 {
	return (%x / %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	divsd xmm0, xmm1
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @addFloats32 "addFloats32" (%x float32, %y float32) float32 {
	return (%x + %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	addss xmm0, xmm1
	movd eax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @equalFloats "equalFloats" (%x float64, %y float64) bool {
	return (%x == %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	sete al
	setnp cl
	and rax, rcx
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @notEqualFloats "notEqualFloats" (%x float64, %y float64) bool {
	return (%x != %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	setne al
	setp cl
	or rax, rcx
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @lessFloats "lessFloats" (%x float64, %y float64) bool {
	return (%x < %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm1, xmm0
	seta al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @lessOrEqualFloats "lessOrEqualFloats" (%x float64, %y float64) bool {
	return (%x <= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm1, xmm0
	setae al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @greaterFloats "greaterFloats" (%x float64, %y float64) bool {
	return (%x > %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	seta al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @greaterOrEqualFloats "greaterOrEqualFloats" (%x float64, %y float64) bool {
	return (%x >= %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	setae al
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @lessFloats32 "lessFloats32" (%x float32, %y float32) bool {
	return (%x < %y)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	movsd qword [rbp - 16], xmm1
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	pop rcx
	movq xmm0, rax
	movq xmm1, rcx
	ucomiss xmm1, xmm0
	seta al
	movzx eax, al
	leave
	ret
	leave
	ret
```

## Conversions

The value is worked out into `rax`, and then:

- **Between integers, truth values and addresses**: the extension of the new type. The reason of a conversion of an address (`convert.source`) changes nothing.
- **Between floats**: `movq xmm0, rax`, `cvtss2sd` and `movq rax, xmm0`, or `cvtsd2ss` and `movd eax, xmm0`; nothing when both are one type.
- **An integer to a float**: `cvtsi2sd` or `cvtsi2ss` from all 64 bits of `rax`, and `movq rax, xmm0` or `movd eax, xmm0`. A `uint64` with the highest bit set is halved first and doubled afterwards; the bit that the halving drops goes into the lowest one, where it decides the rounding.
- **A float to an integer**: a `float32` becomes a `float64`, which is exact, and `cvttsd2si rax, xmm0` cuts the fraction. For a `uint64`, a value from 2^63 on is made smaller by that much first, and gets the highest bit afterwards.
- **`saturate`**: before that, a NaN gives 0, a value up to the smallest one of the type gives that, and a value from the largest one on gives that. The largest `int64` and `uint64` are no `float64`; the number that is compared with is the power of two above.

```lowered
func @toInt_int8 "toInt_int8" (%x int64) int8 {
	return convert(int8, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsx rax, al
	leave
	ret
	leave
	ret
```

```lowered
func @toInt_int32 "toInt_int32" (%x int64) int32 {
	return convert(int32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsxd rax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @toInt_uint8 "toInt_uint8" (%x int64) uint8 {
	return convert(uint8, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, al
	leave
	ret
	leave
	ret
```

```lowered
func @toInt_uint32 "toInt_uint32" (%x int64) uint32 {
	return convert(uint32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov eax, eax
	leave
	ret
	leave
	ret
```

```lowered
func @toInt_uint64 "toInt_uint64" (%x int64) uint64 {
	return convert(uint64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @pointerToWord "pointerToWord" (%p *Pair) uint64 {
	return convert.source(uint64, %p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @toFloat64 "toFloat64" (%x float32) float64 {
	return convert(float64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	movq xmm0, rax
	cvtss2sd xmm0, xmm0
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @toFloat32 "toFloat32" (%x float64) float32 {
	return convert(float32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	cvtsd2ss xmm0, xmm0
	movd eax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @sameFloat "sameFloat" (%x float64) float64 {
	return convert(float64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @intToFloat64 "intToFloat64" (%x int64) float64 {
	return convert(float64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	cvtsi2sd xmm0, rax
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @smallToFloat32 "smallToFloat32" (%x uint32) float32 {
	return convert(float32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	cvtsi2ss xmm0, rax
	movd eax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @unsignedToFloat64 "unsignedToFloat64" (%x uint64) float64 {
	return convert(float64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	test rax, rax
	js .1
	cvtsi2sd xmm0, rax
	jmp .2
.1:
	mov rcx, rax
	shr rcx, 1
	and rax, 1
	or rcx, rax
	cvtsi2sd xmm0, rcx
	addsd xmm0, xmm0
.2:
	movq rax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @unsignedToFloat32 "unsignedToFloat32" (%x uint64) float32 {
	return convert(float32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	test rax, rax
	js .1
	cvtsi2ss xmm0, rax
	jmp .2
.1:
	mov rcx, rax
	shr rcx, 1
	and rax, 1
	or rcx, rax
	cvtsi2ss xmm0, rcx
	addss xmm0, xmm0
.2:
	movd eax, xmm0
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @floatToInt "floatToInt" (%x float64) int64 {
	return convert(int64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	cvttsd2si rax, xmm0
	leave
	ret
	leave
	ret
```

```lowered
func @float32ToInt32 "float32ToInt32" (%x float32) int32 {
	return convert(int32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	movq xmm0, rax
	cvtss2sd xmm0, xmm0
	cvttsd2si rax, xmm0
	leave
	ret
	leave
	ret
```

```lowered
func @floatToUint64 "floatToUint64" (%x float64) uint64 {
	return convert(uint64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	mov rcx, 4890909195324358656
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
	jmp .2
.1:
	subsd xmm0, xmm1
	cvttsd2si rax, xmm0
	mov rcx, 9223372036854775808
	xor rax, rcx
.2:
	leave
	ret
	leave
	ret
```

```lowered
func @saturate_int8 "saturate_int8" (%x float64) int8 {
	return saturate(int8, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	mov eax, 0
	ucomisd xmm0, xmm0
	jp .1
	mov rcx, 13862079653046386688
	movq xmm1, rcx
	mov rax, -128
	ucomisd xmm1, xmm0
	jae .1
	mov rcx, 4638637247447433216
	movq xmm1, rcx
	mov eax, 127
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
.1:
	leave
	ret
	leave
	ret
```

```lowered
func @saturate_int64 "saturate_int64" (%x float64) int64 {
	return saturate(int64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	mov eax, 0
	ucomisd xmm0, xmm0
	jp .1
	mov rcx, 14114281232179134464
	movq xmm1, rcx
	mov rax, 9223372036854775808
	ucomisd xmm1, xmm0
	jae .1
	mov rcx, 4890909195324358656
	movq xmm1, rcx
	mov rax, 9223372036854775807
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
.1:
	leave
	ret
	leave
	ret
```

```lowered
func @saturate_uint32 "saturate_uint32" (%x float64) uint32 {
	return saturate(uint32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	mov eax, 0
	ucomisd xmm0, xmm0
	jp .1
	mov ecx, 0
	movq xmm1, rcx
	mov eax, 0
	ucomisd xmm1, xmm0
	jae .1
	mov rcx, 4751297606873776128
	movq xmm1, rcx
	mov eax, 4294967295
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
.1:
	leave
	ret
	leave
	ret
```

```lowered
func @saturate_uint64 "saturate_uint64" (%x float64) uint64 {
	return saturate(uint64, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movq xmm0, rax
	mov eax, 0
	ucomisd xmm0, xmm0
	jp .2
	mov ecx, 0
	movq xmm1, rcx
	mov eax, 0
	ucomisd xmm1, xmm0
	jae .2
	mov rcx, 4895412794951729152
	movq xmm1, rcx
	mov rax, -1
	ucomisd xmm0, xmm1
	jae .2
	mov rcx, 4890909195324358656
	movq xmm1, rcx
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
	jmp .2
.1:
	subsd xmm0, xmm1
	cvttsd2si rax, xmm0
	mov rcx, 9223372036854775808
	xor rax, rcx
.2:
	leave
	ret
	leave
	ret
```

```lowered
func @saturateFloat32 "saturateFloat32" (%x float32) int32 {
	return saturate(int32, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	movsd qword [rbp - 8], xmm0
	lea rax, [rbp - 8]
	mov eax, dword [rax]
	movq xmm0, rax
	cvtss2sd xmm0, xmm0
	mov eax, 0
	ucomisd xmm0, xmm0
	jp .1
	mov rcx, 13970166044103278592
	movq xmm1, rcx
	mov rax, -2147483648
	ucomisd xmm1, xmm0
	jae .1
	mov rcx, 4746794007244308480
	movq xmm1, rcx
	mov eax, 2147483647
	ucomisd xmm0, xmm1
	jae .1
	cvttsd2si rax, xmm0
.1:
	leave
	ret
	leave
	ret
```

## Assignments

A value in a register is worked out, waits on the stack while the address of the place is worked out, comes back into `rcx`, and is stored with the width of its type: `mov byte [rax], cl` and the like. A struct or an array is copied from its address to that of the place, and its zero value is made there. A type of no bytes has no code.

```lowered
func @store_int8 "store_int8" (%p *int8, %x int8) void {
	(*%p) = %x
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movsx rax, byte [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov byte [rax], cl
	leave
	ret
```

```lowered
func @store_uint16 "store_uint16" (%p *uint16, %x uint16) void {
	(*%p) = %x
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movzx eax, word [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov word [rax], cx
	leave
	ret
```

```lowered
func @store_float32 "store_float32" (%p *float32, %x float32) void {
	(*%p) = %x
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	movsd qword [rbp - 16], xmm0
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov dword [rax], ecx
	leave
	ret
```

```lowered
func @store_int64 "store_int64" (%p *int64, %x int64) void {
	(*%p) = %x
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	push rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	pop rcx
	mov qword [rax], rcx
	leave
	ret
```

```lowered
func @storeStruct "storeStruct" (%p *Pair) void {
	@pair = (*%p)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	push rax
	lea rax, [rel pair]
	pop rcx
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	leave
	ret
```

```lowered
func @storeZeroStruct "storeZeroStruct" (%p *Large) void {
	(*%p) = zero(Large)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov rdi, rax
	mov ecx, 72
	mov eax, 0
	rep stosb
	leave
	ret
```

```lowered
func @storeNothing "storeNothing" (%p *Nothing) void {
	(*%p) = zero(Nothing)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	leave
	ret
```

## Ways through a function

`if` works out the condition, `test rax, rax`, and goes to the second part with `je` when it is 0. The first part ends with a jump over the second one, also when that is empty. `loop` ends with a jump to its start. `break` is a jump behind the loop or the block that it names. `return` puts the value into `rax`, or into `xmm0` for a float, or copies a struct to where the caller wants it, and has the end of a function behind it.

```lowered
func @ifOnly "ifOnly" (%b bool) void {
	if %b {
		@number = 1
	}
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	test rax, rax
	je .1
	mov eax, 1
	push rax
	lea rax, [rel number]
	pop rcx
	mov qword [rax], rcx
	jmp .1
.1:
	leave
	ret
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
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	test rax, rax
	je .1
	mov eax, 1
	push rax
	lea rax, [rel number]
	pop rcx
	mov qword [rax], rcx
	jmp .2
.1:
	mov eax, 2
	push rax
	lea rax, [rel number]
	pop rcx
	mov qword [rax], rcx
.2:
	leave
	ret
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
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
.1:
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, byte [rax]
	test rax, rax
	je .2
	jmp .3
	jmp .2
.2:
	jmp .1
.3:
	leave
	ret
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
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	movzx eax, byte [rax]
	test rax, rax
	je .1
	jmp .2
	jmp .1
.1:
	mov eax, 1
	push rax
	lea rax, [rel number]
	pop rcx
	mov qword [rax], rcx
.2:
	leave
	ret
```

## Calls

Each word that the callee gets (The frame, 1) is worked out, in the order of the convention, and kept in 8 bytes of the frame: a value; for a struct or an array the address of a copy of it that is made in the frame; for the result of a struct or an array the address of the place where it is wanted, or of one in the frame when it is not wanted. A function that is no name is worked out first of all and kept in the same way.

Then the words go to where the callee looks for them: those for the stack first, by way of `rax`, and those for the registers after them. `call` names the function, or is `call rax`. In front of a `call` that names a function with `variadic`, `mov rax, <n>` says how many words are in registers of floats.

The result, in `rax` or for a float in `xmm0` (`movq rax, xmm0` or `movd eax, xmm0`), is stored as by an assignment.

```lowered
func @call "call" (%ctx *Context, %x int64) int64 {
	var %t int64
	%t = call fn(@callee)(%ctx, (%x + 1))
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 24]
	mov qword [rax], 0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	mov eax, 1
	push rax
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	pop rcx
	add rax, rcx
	mov qword [rbp - 40], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 40]
	call callee
	push rax
	lea rax, [rbp - 24]
	pop rcx
	mov qword [rax], rcx
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @callDropped "callDropped" (%ctx *Context, %x int64) void {
	call fn(@callee)(%ctx, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	mov rdi, qword [rbp - 24]
	mov rsi, qword [rbp - 32]
	call callee
	leave
	ret
```

```lowered
func @callTwice "callTwice" (%ctx *Context, %x int64) void {
	call fn(@callee)(%ctx, %x)
	call fn(@callee)(%ctx, 2)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	mov rdi, qword [rbp - 24]
	mov rsi, qword [rbp - 32]
	call callee
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	mov eax, 2
	mov qword [rbp - 32], rax
	mov rdi, qword [rbp - 24]
	mov rsi, qword [rbp - 32]
	call callee
	leave
	ret
```

```lowered
func @callVariadic "callVariadic" (%ctx *Context, %x int64, %y float64) void {
	call fn(@report)(nil:*uint8, %x, %y, %y, nil:*uint8)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	movsd qword [rbp - 24], xmm0
	mov eax, 0
	mov qword [rbp - 32], rax
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 40], rax
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	mov qword [rbp - 48], rax
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	mov qword [rbp - 56], rax
	mov eax, 0
	mov qword [rbp - 64], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 40]
	movsd xmm0, qword [rbp - 48]
	movsd xmm1, qword [rbp - 56]
	mov rdx, qword [rbp - 64]
	mov eax, 2
	call report
	leave
	ret
```

```lowered
func @callByAddress "callByAddress" (%ctx *Context, %f func(*Context, float64, float32) float64, %x float64, %y float32) float64 {
	var %t float64
	%t = call %f(%ctx, %x, %y)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 96
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	movsd qword [rbp - 24], xmm0
	movsd qword [rbp - 32], xmm1
	lea rax, [rbp - 40]
	mov qword [rax], 0
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 48], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 56], rax
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	mov qword [rbp - 64], rax
	lea rax, [rbp - 32]
	mov eax, dword [rax]
	mov qword [rbp - 72], rax
	mov rdi, qword [rbp - 56]
	movsd xmm0, qword [rbp - 64]
	movsd xmm1, qword [rbp - 72]
	mov rax, qword [rbp - 48]
	call rax
	movq rax, xmm0
	push rax
	lea rax, [rbp - 40]
	pop rcx
	mov qword [rax], rcx
	lea rax, [rbp - 40]
	mov rax, qword [rax]
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @callForFloat32 "callForFloat32" (%ctx *Context, %f func(*Context) float32) float32 {
	var %t float32
	%t = call %f(%ctx)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 20]
	mov dword [rax], 0
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 40], rax
	mov rdi, qword [rbp - 40]
	mov rax, qword [rbp - 32]
	call rax
	movd eax, xmm0
	push rax
	lea rax, [rbp - 20]
	pop rcx
	mov dword [rax], ecx
	lea rax, [rbp - 20]
	mov eax, dword [rax]
	movq xmm0, rax
	leave
	ret
	leave
	ret
```

```lowered
func @callWithStruct "callWithStruct" (%ctx *Context, %f func(*Context, Pair, Large) Pair, %p *Pair, %q *Large) void {
	var %t Pair
	%t = call %f(%ctx, (*%p), (*%q))
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 192
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov qword [rbp - 24], rdx
	mov qword [rbp - 32], rcx
	lea rax, [rbp - 48]
	mov qword [rax], 0
	mov qword [rax + 8], 0
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 56], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 64], rax
	lea rax, [rbp - 48]
	mov qword [rbp - 72], rax
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	mov rcx, rax
	lea rax, [rbp - 88]
	mov rdx, qword [rcx]
	mov qword [rax], rdx
	mov rdx, qword [rcx + 8]
	mov qword [rax + 8], rdx
	lea rax, [rbp - 88]
	mov qword [rbp - 96], rax
	lea rax, [rbp - 32]
	mov rax, qword [rax]
	mov rcx, rax
	lea rax, [rbp - 168]
	mov rdi, rax
	mov rsi, rcx
	mov ecx, 72
	rep movsb
	lea rax, [rbp - 168]
	mov qword [rbp - 176], rax
	mov rdi, qword [rbp - 64]
	mov rsi, qword [rbp - 72]
	mov rdx, qword [rbp - 96]
	mov rcx, qword [rbp - 176]
	mov rax, qword [rbp - 56]
	call rax
	leave
	ret
```

```lowered
func @callStructDropped "callStructDropped" (%ctx *Context, %f func(*Context) Pair) void {
	call %f(%ctx)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 48]
	mov qword [rbp - 56], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 56]
	mov rax, qword [rbp - 24]
	call rax
	leave
	ret
```

```lowered
func @callZeroStruct "callZeroStruct" (%ctx *Context, %f func(*Context, Pair, Nothing) void) void {
	call %f(%ctx, zero(Pair), zero(Nothing))
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 48]
	mov qword [rax], 0
	mov qword [rax + 8], 0
	lea rax, [rbp - 48]
	mov qword [rbp - 56], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 56]
	mov rax, qword [rbp - 24]
	call rax
	leave
	ret
```

```lowered
func @callWithStack "callWithStack" (%ctx *Context, %f func(*Context, int64, int64, int64, int64, int64, int64, int8) void) void {
	call %f(%ctx, 1, 2, 3, 4, 5, 6, -7:int8)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 128
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	mov eax, 1
	mov qword [rbp - 40], rax
	mov eax, 2
	mov qword [rbp - 48], rax
	mov eax, 3
	mov qword [rbp - 56], rax
	mov eax, 4
	mov qword [rbp - 64], rax
	mov eax, 5
	mov qword [rbp - 72], rax
	mov eax, 6
	mov qword [rbp - 80], rax
	mov rax, -7
	mov qword [rbp - 88], rax
	mov rax, qword [rbp - 80]
	mov qword [rsp], rax
	mov rax, qword [rbp - 88]
	mov qword [rsp + 8], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 40]
	mov rdx, qword [rbp - 48]
	mov rcx, qword [rbp - 56]
	mov r8, qword [rbp - 64]
	mov r9, qword [rbp - 72]
	mov rax, qword [rbp - 24]
	call rax
	leave
	ret
```

**`panic`** is a call of the function of the line `check` with the context, the number of the kind as an `int32`, and three `int64`: the values, and 0 for those that there are not. Behind it stands an instruction that the processor refuses, `ud2`: the function does not come back. In a function without a context, or a program without that function, there is only `ud2`.

```lowered
func @panics "panics" (%ctx *Context, %i int64, %n uint32) void {
	panic IndexOutOfRange(%i, %n)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov qword [rbp - 24], rdx
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	mov eax, 2
	mov qword [rbp - 40], rax
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 48], rax
	lea rax, [rbp - 24]
	mov eax, dword [rax]
	mov qword [rbp - 56], rax
	mov eax, 0
	mov qword [rbp - 64], rax
	mov rdi, qword [rbp - 32]
	mov rsi, qword [rbp - 40]
	mov rdx, qword [rbp - 48]
	mov rcx, qword [rbp - 56]
	mov r8, qword [rbp - 64]
	call runtime_check
	ud2
	leave
	ret
```

```lowered
func @panicsWithoutContext "panicsWithoutContext" () void {
	panic Unreachable()
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 0
	sub rsp, r11
	ud2
	leave
	ret
```

**`at <n>`** behind a `panic`, or behind a `notnil`, is a part of the number of the kind: 256 times `n` is added to it.

```lowered
func @panicsAtAPlace "panicsAtAPlace" (%ctx *Context) void {
	panic DivideByZero() at 17
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 16], rax
	mov eax, 4353
	mov qword [rbp - 24], rax
	mov eax, 0
	mov qword [rbp - 32], rax
	mov eax, 0
	mov qword [rbp - 40], rax
	mov eax, 0
	mov qword [rbp - 48], rax
	mov rdi, qword [rbp - 16]
	mov rsi, qword [rbp - 24]
	mov rdx, qword [rbp - 32]
	mov rcx, qword [rbp - 40]
	mov r8, qword [rbp - 48]
	call runtime_check
	ud2
	leave
	ret
```

**`notnil`**, which only a program with the safety profile has (SPEC §22.8, SP-10), works out the pointer, `test rax, rax`, and goes with `jne` over the call that `panic NilPointer()` is.

```lowered
func @notNil "notNil" (%ctx *Context, %p *int64) void {
	notnil %p
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	test rax, rax
	jne .1
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	mov eax, 11
	mov qword [rbp - 32], rax
	mov eax, 0
	mov qword [rbp - 40], rax
	mov eax, 0
	mov qword [rbp - 48], rax
	mov eax, 0
	mov qword [rbp - 56], rax
	mov rdi, qword [rbp - 24]
	mov rsi, qword [rbp - 32]
	mov rdx, qword [rbp - 40]
	mov rcx, qword [rbp - 48]
	mov r8, qword [rbp - 56]
	call runtime_check
	ud2
.1:
	leave
	ret
```

## Atomic operations

The values are worked out and kept in the frame, then the address is worked out and goes to `r8`, and the first value to `rcx`. The result is in `rax` and is stored as by an assignment.

| Operation | Code |
|---|---|
| `load`, `registerload` | the load of the type, from `[rax]`: the address needs no other register |
| `store` | `xchg [r8], rcx`, which waits until every thread sees the value |
| `registerstore` | `mov [r8], rcx` |
| `swap` | `xchg [r8], rcx`, `mov rax, rcx` |
| `add` | `mov rax, rcx`, `lock xadd [r8], rax`, `add rax, rcx` |
| `and`, `or` | `mov rax, [r8]`, then `mov rdx, rax`, `and rdx, rcx` or `or rdx, rcx`, `lock cmpxchg [r8], rdx`, again while another thread came between |
| `cas` | `mov rdx, <the second value>`, `mov rax, rcx`, `lock cmpxchg [r8], rdx`, `sete al` |

The instructions that touch the memory have the width of the type.

```lowered
func @atomicLoad "atomicLoad" (%p *int32) int32 {
	var %t int32
	%t = atomic load(%p)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 12]
	mov dword [rax], 0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movsxd rax, dword [rax]
	push rax
	lea rax, [rbp - 12]
	pop rcx
	mov dword [rax], ecx
	lea rax, [rbp - 12]
	movsxd rax, dword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @atomicStore "atomicStore" (%p *int64, %x int64) void {
	atomic store(%p, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 24]
	xchg qword [r8], rcx
	leave
	ret
```

```lowered
func @atomicSwap "atomicSwap" (%p *uint32, %x uint32) uint32 {
	var %t uint32
	%t = atomic swap(%p, %x)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 20]
	mov dword [rax], 0
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 32]
	xchg dword [r8], ecx
	mov rax, rcx
	push rax
	lea rax, [rbp - 20]
	pop rcx
	mov dword [rax], ecx
	lea rax, [rbp - 20]
	mov eax, dword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @atomicAdd "atomicAdd" (%p *int64, %x int64) int64 {
	var %t int64
	%t = atomic add(%p, %x)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 24]
	mov qword [rax], 0
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 32]
	mov rax, rcx
	lock xadd qword [r8], rax
	add rax, rcx
	push rax
	lea rax, [rbp - 24]
	pop rcx
	mov qword [rax], rcx
	lea rax, [rbp - 24]
	mov rax, qword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @atomicAnd "atomicAnd" (%p *uint32, %x uint32) uint32 {
	var %t uint32
	%t = atomic and(%p, %x)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 20]
	mov dword [rax], 0
	lea rax, [rbp - 16]
	mov eax, dword [rax]
	mov qword [rbp - 32], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 32]
	mov eax, dword [r8]
.1:
	mov rdx, rax
	and rdx, rcx
	lock cmpxchg dword [r8], edx
	jne .1
	push rax
	lea rax, [rbp - 20]
	pop rcx
	mov dword [rax], ecx
	lea rax, [rbp - 20]
	mov eax, dword [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @atomicOr "atomicOr" (%p *uint64, %x uint64) void {
	atomic or(%p, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	mov rax, qword [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 24]
	mov rax, qword [r8]
.1:
	mov rdx, rax
	or rdx, rcx
	lock cmpxchg qword [r8], rdx
	jne .1
	leave
	ret
```

```lowered
func @atomicCompareAndSwap "atomicCompareAndSwap" (%p *int32, %old int32, %new int32) bool {
	var %t bool
	%t = atomic cas(%p, %old, %new)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 64
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	mov qword [rbp - 24], rdx
	lea rax, [rbp - 25]
	mov byte [rax], 0
	lea rax, [rbp - 16]
	movsxd rax, dword [rax]
	mov qword [rbp - 40], rax
	lea rax, [rbp - 24]
	movsxd rax, dword [rax]
	mov qword [rbp - 48], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 40]
	mov rdx, qword [rbp - 48]
	mov rax, rcx
	lock cmpxchg dword [r8], edx
	sete al
	push rax
	lea rax, [rbp - 25]
	pop rcx
	mov byte [rax], cl
	lea rax, [rbp - 25]
	movzx eax, byte [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @registerLoad "registerLoad" (%p *uint8) uint8 {
	var %t uint8
	%t = atomic registerload(%p)
	return %t
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	lea rax, [rbp - 9]
	mov byte [rax], 0
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	movzx eax, byte [rax]
	push rax
	lea rax, [rbp - 9]
	pop rcx
	mov byte [rax], cl
	lea rax, [rbp - 9]
	movzx eax, byte [rax]
	leave
	ret
	leave
	ret
```

```lowered
func @registerStore "registerStore" (%p *uint16, %x uint16) void {
	atomic registerstore(%p, %x)
}
```
```asm
	push rbp
	mov rbp, rsp
	mov r11d, 32
	sub rsp, r11
	mov qword [rbp - 8], rdi
	mov qword [rbp - 16], rsi
	lea rax, [rbp - 16]
	movzx eax, word [rax]
	mov qword [rbp - 24], rax
	lea rax, [rbp - 8]
	mov rax, qword [rax]
	mov r8, rax
	mov rcx, qword [rbp - 24]
	mov word [r8], cx
	leave
	ret
```

## Functions that are not compiled from their source

The lowering gives some functions of the library another body than the one that the source has, or writes an operation in the place of a call. `testdata/run/29.2-one-instruction` compares each with a copy of its source, for values that have the limits of the types among them.

| Function | In the lowered form |
|---|---|
| `math.Sqrt` | `sqrt`. The body of the source works the root out bit by bit; both are correctly rounded |
| `Load`, `Store`, `Swap`, `Add`, `And`, `Or`, `CompareAndSwap` with the name of a type in `sync/atomic`, and those of `runtime` with `atomic` in front | one `atomic` statement. The body of the source does the same without other threads |
| `math/bits`: `Mul64`, `Add64`, `Sub64`, `Len64`, `Len32`, `LeadingZeros64`, `TrailingZeros64`, `TrailingZeros32`, and `Mul`, `Add`, `Sub`, `Len`, `LeadingZeros`, `TrailingZeros` | a call is `*high` and `*`, a sum and its carry, `bitlen` or `trailingzeros`. The functions keep their bodies for who uses one as a value |
| `unsafe.Load`, `unsafe.Store` | `registerload`, `registerstore`; there is no source |

Some functions of the package `runtime` have no body of their own, or one that stands for "nothing": the compiler writes tables and answers about the program into them (`simd.Enabled` is `false` in the checked mode). What it writes is in the file of the lowered form like any other function.

The assembly files of `std/runtime`, and those of a program, are taken as they are.
