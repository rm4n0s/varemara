package native

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestStarts changes the start of a function: the frame, the words that come, the
// copies and the zeros.
func TestStarts(t *testing.T) {
	verdicts(t, "", []codeCase{
		{"no start", "", [2]string{"", "func @f \"f\" () void {\n}\n"}, [2]string{"", "leave; ret;"}, "0: -: the function has no start"},
		{"a part of a start", "", [2]string{"", "func @f \"f\" () void {\n}\n"}, [2]string{"", "push rbp; mov rbp, rsp; mov r11d, 0;"}, "0: -: the function has no start"},
		{"nothing behind the start", "", [2]string{"", "func @f \"f\" () void {\n}\n"}, [2]string{"", "push rbp; mov rbp, rsp; mov r11d, 0; sub rsp, r11;"}, "0: -: goes on behind the end of the function"},
		{"no push", "nothing", [2]string{}, [2]string{"push rbp;", "push rbx;"}, "1: push rbx: the function starts with `push rbx` in place of `push rbp`"},
		{"another frame pointer", "nothing", [2]string{}, [2]string{"mov rbp, rsp;", "mov rsp, rbp;"}, "1: mov rsp, rbp: the function starts with `mov rsp, rbp` in place of `mov rbp, rsp`"},
		{"the size in another register", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r10d, 0;"}, "1: mov r10d, 0: the function starts with `mov r10d, 0` in place of `mov r11d, *`"},
		{"the size from a register", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r11d, eax;"}, "1: mov r11d, eax: the function starts with `mov r11d, eax` in place of `mov r11d, *`"},
		{"the size added", "nothing", [2]string{}, [2]string{"sub rsp, r11;", "add rsp, r11;"}, "1: add rsp, r11: the function starts with `add rsp, r11` in place of `sub rsp, r11`"},
		{"a larger frame", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r11d, 16;"}, "shown"},
		{"a frame of 8 bytes", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r11d, 8;"}, "1: sub rsp, r11: a frame of 8 bytes is no multiple of 16, or too small for the variables"},
		{"a frame of 24 bytes", "addressOfVariable", [2]string{}, [2]string{"mov r11d, 32;", "mov r11d, 24;"}, "1: sub rsp, r11: a frame of 24 bytes is no multiple of 16, or too small for the variables"},
		{"a frame that is too small", "addressOfVariable", [2]string{}, [2]string{"mov r11d, 32;", "mov r11d, 0;"}, "1: sub rsp, r11: a frame of 0 bytes is no multiple of 16, or too small for the variables"},
		{"a frame that is large enough", "addressOfVariable", [2]string{}, [2]string{"mov r11d, 32;", "mov r11d, 16;"}, "shown"},
		{"a frame of 2 GB", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r11d, 0x80000000;"}, "shown"},
		{"a frame of more", "nothing", [2]string{}, [2]string{"mov r11d, 0;", "mov r11d, 0x80000010;"}, "1: sub rsp, r11: a frame of 2147483664 bytes is no multiple of 16, or too small for the variables"},
		{"a wide frame without its start", "wide", [2]string{}, [2]string{"mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 88; sub rsp, r11; mov r10, qword [rbp - 8]", "mov rbp, rsp; mov r11d, 96; sub rsp, r11"}, "1: sub rsp, r11: something in the frame needs a multiple of 32, and the frame does not start at one"},
		{"a wide frame of another multiple", "wide", [2]string{}, [2]string{"and rbp, -32", "and rbp, -16"}, "1: and rbp, -16: the function starts with `and rbp, -16` in place of `and rbp, -32`"},
		{"a wide frame that is 8 bytes smaller", "wide", [2]string{}, [2]string{"mov r11d, 88", "mov r11d, 80"}, "1: mov r10, qword [rbp - 8]: a frame of 88 bytes is no multiple of 16, or too small for the variables"},
		{"a wide frame that is 16 bytes smaller", "wide", [2]string{}, [2]string{"mov r11d, 88", "mov r11d, 72"}, "1: mov r10, qword [rbp - 8]: a frame of 80 bytes is no multiple of 16, or too small for the variables"},
		{"a wide frame that is 16 bytes larger", "wide", [2]string{}, [2]string{"mov r11d, 88", "mov r11d, 104"}, "shown"},
		{"a wide frame without need", "nothing", [2]string{}, [2]string{"mov rbp, rsp; mov r11d, 0; sub rsp, r11; leave; ret; leave; ret;",
			"mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 24; sub rsp, r11; mov r10, qword [rbp - 8]; mov rsp, qword [rbp - 8]; pop rbp; ret;"}, "shown"},

		{"a word missing", "parameters", [2]string{}, [2]string{"mov qword [rbp - 8], rdi; ", ""}, "1: mov qword [rbp - 16], rsi: writes to (rbp + -16), and the lowered form to (rbp + -8)"},
		{"words the other way round", "parameters", [2]string{}, [2]string{"mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi;", "mov qword [rbp - 16], rsi; mov qword [rbp - 8], rdi;"}, "1: mov qword [rbp - 16], rsi: writes to (rbp + -16), and the lowered form to (rbp + -8)"},
		{"another word", "parameters", [2]string{}, [2]string{"mov qword [rbp - 16], rsi;", "mov qword [rbp - 16], rdi;"}, "1: mov qword [rbp - 16], rdi: writes rdi of the caller, and the lowered form rsi of the caller"},
		{"half a word", "parameters", [2]string{}, [2]string{"mov qword [rbp - 16], rsi;", "mov dword [rbp - 16], esi;"}, "1: mov dword [rbp - 16], esi: writes 4 bytes, and the lowered form 8"},
		{"another float", "parameters", [2]string{}, [2]string{"movsd qword [rbp - 32], xmm1;", "movsd qword [rbp - 32], xmm0;"}, "1: movsd qword [rbp - 32], xmm0: writes xmm0 of the caller, and the lowered form xmm1 of the caller"},
		{"another word of the stack", "parametersOnTheStack", [2]string{}, [2]string{"mov rax, qword [rbp + 24];", "mov rax, qword [rbp + 16];"}, "1: mov qword [rbp - 64], rax: writes word 1 on the stack, and the lowered form word 2 on the stack"},
		{"a word of the stack that did not come", "parametersOnTheStack", [2]string{}, [2]string{"mov rax, qword [rbp + 24];", "mov rax, qword [rbp + 32];"}, "1: mov rax, qword [rbp + 32]: reads 8 bytes that the code did not keep: (rbp + 32)"},
		{"the return address for a word", "parametersOnTheStack", [2]string{}, [2]string{"mov rax, qword [rbp + 16];", "mov rax, qword [rbp + 8];"}, "1: mov qword [rbp - 56], rax: writes the return address, and the lowered form word 1 on the stack"},
		{"the frame pointer of the caller for a word", "parametersOnTheStack", [2]string{}, [2]string{"mov rax, qword [rbp + 16];", "mov rax, qword [rbp];"}, "1: mov qword [rbp - 56], rax: writes rbp of the caller, and the lowered form word 1 on the stack"},
		{"a word of the stack through r10", "wide", [2]string{}, [2]string{"mov rax, qword [r10 + 16];", "mov rax, qword [r10 + 8];"}, "1: mov qword [rbp - 64], rax: writes the return address, and the lowered form word 1 on the stack"},
		{"a word below the frame of the caller", "wide", [2]string{}, [2]string{"mov rax, qword [r10 + 16];", "mov rax, qword [r10 - 8];"}, "1: mov rax, qword [r10 - 8]: reads a place of the frame that holds nothing: (the frame of the caller + -8)"},
		{"a word over the frame pointer", "wide", [2]string{}, [2]string{"mov rax, qword [r10 + 16];", "mov rax, qword [rbp + 16];"}, "1: mov rax, qword [rbp + 16]: reads a place of the frame that holds nothing: (rbp + 16)"},
		{"a word too many", "parameters", [2]string{}, [2]string{"mov qword [rbp - 48], rcx;", "mov qword [rbp - 48], rcx; mov qword [rbp - 56], rcx;"}, "shown"},
		{"a write over a word that was kept", "smallStruct", [2]string{}, [2]string{"mov qword [rbp - 16], rsi;", "mov qword [rbp - 16], rsi; mov qword [rbp - 8], rsi;"}, "1: mov qword [rbp - 8], rsi: writes to (rbp + -8), and the lowered form to (rbp + -32)"},

		{"a copy of another struct", "structBehindTwo", [2]string{}, [2]string{"mov rcx, qword [rbp - 24];", "mov rcx, qword [rbp - 8];"}, "1: mov qword [rax], rdx: writes mem64[rdi of the caller], and the lowered form mem64[rdx of the caller]"},
		{"a copy to another place", "smallStruct", [2]string{}, [2]string{"mov rcx, qword [rbp - 8]; lea rax, [rbp - 32];", "mov rcx, qword [rbp - 8]; lea rax, [rbp - 40];"}, "1: mov qword [rax], rdx: writes to a place of the frame that is not its own: (rbp + -40)"},
		{"a copy that is too short", "largeStruct", [2]string{}, [2]string{"mov rdi, rax; mov rsi, rcx; mov ecx, 72; rep movsb; lea rax", "mov rdi, rax; mov rsi, rcx; mov ecx, 64; rep movsb; lea rax"}, "1: rep movsb: copies memory that the lowered form does not read: (rbp + -88)"},
		{"a copy that is too long", "largeStruct", [2]string{}, [2]string{"mov rdi, rax; mov rsi, rcx; mov ecx, 72; rep movsb; lea rax", "mov rdi, rax; mov rsi, rcx; mov ecx, 73; rep movsb; lea rax"}, "1: rep movsb: copies memory that the lowered form does not read: rdi of the caller"},
		{"a copy of an unknown number of bytes", "largeStruct", [2]string{}, [2]string{"mov rdi, rax; mov rsi, rcx; mov ecx, 72; rep movsb; lea rax", "mov rdi, rax; mov rsi, rcx; rep movsb; lea rax"}, "1: rep movsb: copies a number of bytes that is not known: rdi of the caller"},
		{"a copy of no bytes", "largeStruct", [2]string{}, [2]string{"mov rdi, rax; mov rsi, rcx; mov ecx, 72; rep movsb; lea rax", "mov rdi, rax; mov rsi, rcx; mov ecx, 0; rep movsb; lea rax"}, "1: rep movsb: copies a number of bytes that is not known: 0"},
		{"zeros for a copy", "largeStruct", [2]string{}, [2]string{"mov rdi, rax; mov rsi, rcx; mov ecx, 72; rep movsb; lea rax", "mov rdi, rax; mov rsi, rcx; mov eax, 0; mov ecx, 72; rep stosb; lea rax"}, "1: rep stosb: writes a copy in place of zeros, or zeros in place of a copy"},

		{"zeros missing", "variables", [2]string{}, [2]string{"mov byte [rax + 34], 0; ", ""}, "1: ret: returns, and the lowered form does not"},
		{"zeros in another order", "variables", [2]string{}, [2]string{"mov qword [rax], 0; mov qword [rax + 8], 0;", "mov qword [rax + 8], 0; mov qword [rax], 0;"}, "1: mov qword [rax + 8], 0: writes to (rbp + -27), and the lowered form to (rbp + -35)"},
		{"a one among the zeros", "variables", [2]string{}, [2]string{"mov byte [rax + 34], 0;", "mov byte [rax + 34], 1;"}, "1: mov byte [rax + 34], 1: writes 1, and the lowered form 0"},
		{"zeros over the end", "variables", [2]string{}, [2]string{"mov byte [rax + 34], 0;", "mov word [rax + 34], 0;"}, "1: mov word [rax + 34], 0: writes to a place of the frame that is not its own: (rbp + -1)"},
		{"zeros in one instruction", "manyVariables", [2]string{}, [2]string{}, "shown"},
		{"ones in one instruction", "manyVariables", [2]string{}, [2]string{"mov eax, 0;", "mov eax, 1;"}, "1: rep stosb: fills 65 bytes with 1"},
		{"fewer zeros in one instruction", "manyVariables", [2]string{}, [2]string{"mov ecx, 65;", "mov ecx, 64;"}, "1: ret: returns, and the lowered form does not"},
		{"zeros on a condition", "variables", [2]string{}, [2]string{"mov byte [rax + 34], 0;", "test rdi, rdi; je .1; mov byte [rax + 34], 0; .1:;"}, "2: mov byte [rax + 34], 0: writes on a condition that the lowered form does not have: (rbp + -1)"},
		{"a start that parts and does not meet", "variables", [2]string{}, [2]string{"mov byte [rax + 34], 0; leave; ret;", "test rdi, rdi; je .1; .1:; mov byte [rax + 34], 0; leave; ret;"}, "shown"},
		{"a division in the start", "nothing", [2]string{}, [2]string{"sub rsp, r11; leave; ret;", "sub rsp, r11; xor rdx, rdx; div rcx; leave; ret;"}, "1: div rcx: divides rax of the caller by rcx of the caller, and the lowered form does not: in `return`"},
	})
}

// TestWidths takes a value that may have every one of its 64 bits, and code that is
// right only when the highest one is 0. Every value that a function starts with is
// asked for.
// covers native: VR-1996
func TestWidths(t *testing.T) {
	const begin, end = "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; ", "leave; ret; leave; ret;"
	const wide, wideEnd = "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 24; sub rsp, r11; mov r10, qword [rbp - 8]; ", "mov rsp, qword [rbp - 8]; pop rbp; ret;"
	const mask = "mov rax, 0x7fffffffffffffff; "
	none := [2]string{"", "func @f \"f\" () uint64 {\n\treturn 0:uint64\n}\n"}
	six := [2]string{"", "func @f \"f\" (%a int64, %b int64, %c int64, %d int64, %e int64, %f int64, %g int64) uint64 {\n\treturn 0:uint64\n}\n"}
	verdicts(t, "", []codeCase{
		{"a register", "", none, [2]string{"", begin + "mov rax, rbx; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (rbx of the caller >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"a register of the start", "", [2]string{"", "func @f \"f\" (%a int64) void {\n}\n"}, [2]string{"", begin + mask + "and rax, rdi; mov qword [rbp - 8], rax; leave; ret;"}, "1: mov qword [rbp - 8], rax: writes (0x7fffffffffffffff & rdi of the caller), and the lowered form rdi of the caller"},
		{"a register for floats", "", none, [2]string{"", begin + "movq rax, xmm5; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (xmm5 of the caller >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the frame pointer", "", none, [2]string{"", begin + "mov rax, rbp; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (rbp >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the frame pointer of the caller", "", none, [2]string{"", begin + "mov rax, qword [rbp]; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (rbp of the caller >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the return address", "", none, [2]string{"", begin + "mov rax, qword [rbp + 8]; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (the return address >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the stack pointer of the caller", "", none, [2]string{"", wide + "mov rax, qword [rbp - 8]; mov ecx, 63; shr rax, cl; " + wideEnd}, "1: ret: returns (the frame of the caller >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"a word on the stack", "", six, [2]string{"", "push rbp; mov rbp, rsp; mov r11d, 64; sub rsp, r11; mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi; mov qword [rbp - 24], rdx; mov qword [rbp - 32], rcx; mov qword [rbp - 40], r8; mov qword [rbp - 48], r9; mov rax, qword [rbp + 16]; mov qword [rbp - 56], rax; mov rax, qword [rbp + 16]; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (word 1 on the stack >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the result of a call", "", [2]string{"", "func @f \"f\" (%ctx *Context) int64 {\n\tvar %t int64\n\t%t = call fn(@callee)(%ctx, 1)\n\treturn %t\n}\n"},
			[2]string{"", "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; mov qword [rbp - 8], rdi; lea rax, [rbp - 16]; mov qword [rax], 0; mov rdi, qword [rbp - 8]; mov esi, 1; call callee; mov rcx, 0x7fffffffffffffff; and rax, rcx; mov qword [rbp - 16], rax; mov rax, qword [rbp - 16]; leave; ret;"}, "1: mov qword [rbp - 16], rax: writes (the result of the call & 0x7fffffffffffffff), and the lowered form the result of the call: in `%t = call fn(@callee)(%ctx, 1)`"},
		{"a flag is one bit", "", none, [2]string{"", begin + "setb al; movzx eax, al; mov ecx, 1; and rax, rcx; " + end}, "1: ret: returns (a flag of the caller & 1), and the lowered form 0: in `return 0:uint64`"},
		{"a flag may be 1", "", none, [2]string{"", begin + "setb al; movzx eax, al; " + end}, "1: ret: returns a flag of the caller, and the lowered form 0: in `return 0:uint64`"},
		{"r11 behind the start", "", [2]string{"", "func @f \"f\" (%a int64) void {\n}\n"}, [2]string{"", begin + "mov qword [rbp - 8], r11; leave; ret;"}, "1: mov qword [rbp - 8], r11: writes undefined, and the lowered form rdi of the caller"},
		{"r10 in a frame that is not wide", "", none, [2]string{"", begin + "mov rax, r10; mov ecx, 63; shr rax, cl; " + end}, "1: ret: returns (r10 of the caller >> 63), and the lowered form 0: in `return 0:uint64`"},
		{"the first place of a frame that is not wide", "", none, [2]string{"", begin + "mov rax, qword [rbp - 8]; " + end}, "1: mov rax, qword [rbp - 8]: reads 8 bytes that the code did not keep: (rbp + -8): in `return 0:uint64`"},
		{"a register that the start changes", "", [2]string{"", "func @f \"f\" (%a int64) void {\n}\n"}, [2]string{"", begin + "mov rbx, rdi; mov qword [rbp - 8], rdi; leave; ret;"}, "1: mov qword [rbp - 8], rdi: rbx is not what it was for the caller"},
		{"one instruction", "", none, [2]string{"", "ret;"}, "0: -: the function has no start"},
		{"a jump to the start", "", none, [2]string{"", ".1:; push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; jmp .1; "}, "1: jmp +0: goes round without doing what the lowered form does: in `return 0:uint64`"},
		{"a block that nothing leads to", "", none, [2]string{"", begin + "jmp .1; leave; ret; leave; .1:; ud2;"}, "4: ud2: stops the program where the lowered form goes on: in `return 0:uint64`"},
		{"a condition that is no truth value", "", [2]string{"", "func @f \"f\" (%a int64) void {\n\tif %a {\n\t}\n}\n"}, [2]string{"", begin + end}, "0: -: the lowered form does not fit its types: if %a {: the condition is of the type int64"},
	})
}

// TestOrder reads or writes something at another time than the lowered form does.
// covers native: VR-1996
func TestOrder(t *testing.T) {
	const begin = "push rbp; mov rbp, rsp; mov r11d, 64; sub rsp, r11; "
	const two = begin + "mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi; "
	none := [2]string{}
	low := func(text string) [2]string { return [2]string{"", "func @f \"f\" " + text + "}\n"} }
	verdicts(t, "", []codeCase{
		{"a word that is read before it is there", "smallStruct", none, [2]string{"mov qword [rbp - 8], rdi;", "mov rax, qword [rbp - 8]; mov qword [rbp - 8], rax;"}, "1: mov rax, qword [rbp - 8]: reads 8 bytes that the code did not keep: (rbp + -8)"},
		{"a word that is read when it is there", "smallStruct", none, [2]string{"mov qword [rbp - 8], rdi;", "mov qword [rbp - 8], rdi; mov rax, qword [rbp - 8];"}, "shown"},
		{"the word behind the one that is there", "smallStruct", none, [2]string{"mov qword [rbp - 8], rdi;", "mov qword [rbp - 8], rdi; mov rax, qword [rbp - 16];"}, "1: mov rax, qword [rbp - 16]: reads 8 bytes that the code did not keep: (rbp + -16)"},
		{"two structs that come", "", low("(%a [3]uint8, %b [1]uint8) void {\n"), [2]string{"", two + "mov rcx, qword [rbp - 8]; mov dl, byte [rcx]; mov byte [rbp - 19], dl; mov dl, byte [rcx + 1]; mov byte [rbp - 18], dl; mov dl, byte [rcx + 2]; mov byte [rbp - 17], dl; mov rcx, qword [rbp - 16]; mov dl, byte [rcx]; mov byte [rbp - 20], dl; leave; ret;"}, "shown"},
		{"a pointer that is read behind the first byte of a copy", "", low("(%p *[3]uint8, %q *[3]uint8) void {\n\t(*%p) = (*%q)\n"), [2]string{"", two + "mov rax, qword [rbp - 8]; mov rcx, qword [rbp - 16]; mov dl, byte [rcx]; mov byte [rax], dl; mov rcx, qword [rbp - 16]; mov dl, byte [rcx + 1]; mov byte [rax + 1], dl; mov dl, byte [rcx + 2]; mov byte [rax + 2], dl; leave; ret;"}, "1: mov rcx, qword [rbp - 16]: reads memory in the middle of a copy: (rbp + -16): in `(*%p) = (*%q)`"},
		{"a pointer that is read before", "", low("(%p *[3]uint8, %q *[3]uint8) void {\n\t(*%p) = (*%q)\n"), [2]string{"", two + "mov rax, qword [rbp - 8]; mov rcx, qword [rbp - 16]; mov dl, byte [rcx]; mov byte [rax], dl; mov dl, byte [rcx + 1]; mov byte [rax + 1], dl; mov dl, byte [rcx + 2]; mov byte [rax + 2], dl; leave; ret;"}, "shown"},
		{"a copy of a byte in one instruction", "", low("(%p *[1]uint8, %q *[1]uint8) void {\n\t(*%p) = (*%q)\n"), [2]string{"", two + "mov rdi, qword [rbp - 8]; mov rsi, qword [rbp - 16]; mov ecx, 1; rep movsb; leave; ret;"}, "shown"},
		{"a zero of a byte in one instruction", "", low("(%p *[1]uint8, %q *[1]uint8) void {\n\t(*%p) = zero([1]uint8)\n"), [2]string{"", two + "mov rdi, qword [rbp - 8]; mov eax, 0; mov ecx, 1; rep stosb; leave; ret;"}, "shown"},
		{"8 bytes that go through a copy", "", low("(%p *Context, %q *Context) void {\n\t(*%p) = (*%q)\n"), [2]string{"", two + "lea rdi, [rbp - 32]; mov rsi, qword [rbp - 16]; mov ecx, 8; rep movsb; mov rax, qword [rbp - 32]; mov rdi, qword [rbp - 8]; mov qword [rdi], rax; leave; ret;"}, "1: mov rax, qword [rbp - 32]: reads 8 bytes that the code did not keep: (rbp + -32): in `(*%p) = (*%q)`"},
		{"zeros where the function ends", "", low("(%p *Context, %q *Context) void {\n"), [2]string{"", two + "lea rdi, [rel number]; mov eax, 0; mov ecx, 8; rep stosb; leave; ret;"}, "1: rep stosb: writes to memory where the lowered form does not: number+0"},
		{"a division whose upper half is not the sign", "", low("(%a int64, %b int64) int64 {\n\treturn (%a / %b)\n"), [2]string{"", two + "mov rax, qword [rbp - 8]; mov rcx, qword [rbp - 16]; mov edx, 0; idiv rcx; leave; ret;"}, "1: idiv rcx: the upper half of what idiv divides is not the sign of the lower one: in `return (%a / %b)`"},
		{"a division whose upper half is not 0", "", low("(%a uint64, %b uint64) uint64 {\n\treturn (%a / %b)\n"), [2]string{"", two + "mov rax, qword [rbp - 8]; mov rcx, qword [rbp - 16]; mov rdx, rcx; div rcx; leave; ret;"}, "1: div rcx: the upper half of what div divides is not zero: in `return (%a / %b)`"},
		{"two parameters that are not read", "", low("(%a int64, %b int64) int64 {\n\treturn ((%b & 0) + (%a & 0))\n"), [2]string{"", two + "mov eax, 0; leave; ret;"}, "1: ret: does not read what the lowered form reads: mem64[(rbp + -16)]: in `return ((%b & 0) + (%a & 0))`"},
		{"two parameters that are not read, the other way round", "", low("(%a int64, %b int64) int64 {\n\treturn ((%a & 0) + (%b & 0))\n"), [2]string{"", two + "mov eax, 0; leave; ret;"}, "1: ret: does not read what the lowered form reads: mem64[(rbp + -16)]: in `return ((%a & 0) + (%b & 0))`"},
		{"a struct that is read again behind its copy", "", low("(%p *[1]uint8) [1]uint8 {\n\treturn (*%p)\n"), [2]string{"", two + "mov rcx, qword [rbp - 8]; mov rax, qword [rbp - 16]; mov dl, byte [rcx]; mov byte [rax], dl; mov dl, byte [rcx]; leave; ret;"}, "1: mov dl, byte [rcx]: reads memory that the lowered form does not read: mem8[mem64[(rbp + -8)]]: in `return (*%p)`"},
		{"a parameter that is read again behind a copy", "", low("(%p *[1]uint8) [1]uint8 {\n\treturn (*%p)\n"), [2]string{"", two + "mov rcx, qword [rbp - 8]; mov rax, qword [rbp - 16]; mov dl, byte [rcx]; mov byte [rax], dl; mov rcx, qword [rbp - 8]; leave; ret;"}, "1: mov rcx, qword [rbp - 8]: reads memory that the lowered form does not read: mem64[(rbp + -8)]: in `return (*%p)`"},
		{"a wide frame that ends like another", "", low("() void {\n"), [2]string{"", "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 24; sub rsp, r11; mov r10, qword [rbp - 8]; lea rsp, [rbp + 8]; ret;"}, "1: ret: returns with the stack pointer at (rbp + 8)"},
	})
}

// TestStack asks for the words on the stack of a call, for places that a way through
// the code left, and for what is said when the ways have come together again.
// covers native: VR-1996
func TestStack(t *testing.T) {
	low := func(text string) [2]string { return [2]string{"", "func @f \"f\" " + text + "}\n"} }
	const start = "push rbp; mov rbp, rsp; mov r11d, 80; sub rsp, r11; mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi; "
	const end = "mov qword [rbp - 24], rax; mov rax, qword [rbp - 24]; leave; ret;"
	const call = start + "mov qword [rbp - 24], 0; mov rax, qword [rbp - 16]; mov qword [rsp], 6; mov qword [rsp + 8], 7; mov qword [rsp + 16], 8; mov rdi, qword [rbp - 8]; mov esi, 1; mov edx, 2; mov ecx, 3; mov r8d, 4; mov r9d, 5; "
	seven := low("(%ctx *Context, %f func(*Context, int64, int64, int64, int64, int64, int64, int64) int64) int64 {\n\tvar %t int64\n\t%t = call %f(%ctx, 1, 2, 3, 4, 5, 6, 7)\n\treturn %t\n")
	zeros := low("(%ctx *Context, %f func(*Context, int64, int64, int64, int64, Pair, int64, int64) void) void {\n\tcall %f(%ctx, 1, 2, 3, 4, zero(Pair), 0, 0)\n")
	const before = start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov esi, 1; mov edx, 2; mov ecx, 3; mov r8d, 4; mov qword [rsp], 0; mov qword [rsp + 8], 0; mov qword [rsp + 16], 0; mov qword [rsp + 24], 0; "
	four := low("(%ctx *Context, %f func(*Context, Four) void) void {\n\tcall %f(%ctx, zero(Four))\n")
	const ask = "push rbp; mov rbp, rsp; mov r11d, 64; sub rsp, r11; mov qword [rbp - 8], rdi; "
	verdicts(t, "type Four size 16 align 16 vector [4]int32 {\n\tv [4]int32 at 0\n}\n", []codeCase{
		{"words on the stack", "", seven, [2]string{"", call + "call rax; " + end}, "shown"},
		{"the first word on the stack behind the call", "", seven, [2]string{"", call + "call rax; mov rcx, qword [rsp]; " + end}, "1: mov rcx, qword [rsp]: reads 8 bytes that the code did not keep: (rbp + -80): in `%t = call %f(%ctx, 1, 2, 3, 4, 5, 6, 7)`"},
		{"the last word on the stack behind the call", "", seven, [2]string{"", call + "call rax; mov rcx, qword [rsp + 8]; " + end}, "1: mov rcx, qword [rsp + 8]: reads 8 bytes that the code did not keep: (rbp + -72): in `%t = call %f(%ctx, 1, 2, 3, 4, 5, 6, 7)`"},
		{"what lies over the words on the stack", "", seven, [2]string{"", call + "call rax; mov rcx, qword [rsp + 16]; " + end}, "shown"},
		{"a call with another stack pointer, which comes back", "", seven, [2]string{"", call + "mov r11d, 16; sub rsp, r11; call rax; mov r11d, 16; add rsp, r11; " + end}, "1: call rax: the stack pointer is (rbp + -96) between two statements: in `%t = call %f(%ctx, 1, 2, 3, 4, 5, 6, 7)`"},
		{"a struct over the words on the stack", "", zeros, [2]string{"", before + "lea r9, [rsp + 16]; call rax; leave; ret;"}, "shown"},
		{"a struct among the words on the stack", "", zeros, [2]string{"", before + "lea r9, [rsp + 8]; call rax; leave; ret;"}, "1: call rax: argument 6 of the call is no address of a place of its own: (rbp + -72): in `call %f(%ctx, 1, 2, 3, 4, zero(Pair), 0, 0)`"},
		{"a struct for the words on the stack", "", zeros, [2]string{"", before + "mov r9, rsp; call rax; leave; ret;"}, "1: call rax: argument 6 of the call is no address of a place of its own: (rbp + -80): in `call %f(%ctx, 1, 2, 3, 4, zero(Pair), 0, 0)`"},
		{"a byte in the last byte of the words on the stack", "", low("(%ctx *Context, %f func(*Context, int64, int64, int64, int64, [1]uint8, int64) void) void {\n\tcall %f(%ctx, 1, 2, 3, 4, zero([1]uint8), 0)\n"), [2]string{"", before + "lea r9, [rsp + 7]; call rax; leave; ret;"}, "1: call rax: argument 6 of the call is no address of a place of its own: (rbp + -73): in `call %f(%ctx, 1, 2, 3, 4, zero([1]uint8), 0)`"},
		{"a byte right above the words on the stack", "", low("(%ctx *Context, %f func(*Context, int64, int64, int64, int64, [1]uint8, int64) void) void {\n\tcall %f(%ctx, 1, 2, 3, 4, zero([1]uint8), 0)\n"), [2]string{"", before + "mov byte [rsp + 8], 0; lea r9, [rsp + 8]; call rax; leave; ret;"}, "shown"},
		{"a struct at a multiple of 16", "", four, [2]string{"", start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov qword [rsp], 0; mov qword [rsp + 8], 0; mov rsi, rsp; call rax; leave; ret;"}, "shown"},
		{"a struct right below the place for a result", "", low("(%ctx *Context, %f func(*Context, Pair) Pair) void {\n\tcall %f(%ctx, zero(Pair))\n"), [2]string{"", start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov qword [rsp], 0; mov qword [rsp + 8], 0; mov rdx, rsp; lea rsi, [rsp + 16]; call rax; leave; ret;"}, "shown"},
		{"a struct right above the place for a result", "", low("(%ctx *Context, %f func(*Context, Pair) Pair) void {\n\tcall %f(%ctx, zero(Pair))\n"), [2]string{"", start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov qword [rsp + 16], 0; mov qword [rsp + 24], 0; lea rdx, [rsp + 16]; mov rsi, rsp; call rax; leave; ret;"}, "shown"},
		{"a struct over the end of the place for a result", "", low("(%ctx *Context, %f func(*Context, Pair) Pair) void {\n\tcall %f(%ctx, zero(Pair))\n"), [2]string{"", start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov qword [rsp + 16], 0; mov qword [rsp + 24], 0; lea rdx, [rsp + 16]; lea rsi, [rsp + 8]; call rax; leave; ret;"}, "1: call rax: argument 2 of the call lies over another argument: in `call %f(%ctx, zero(Pair))`"},
		{"a struct at a multiple of 8", "", four, [2]string{"", start + "mov rax, qword [rbp - 16]; mov rdi, qword [rbp - 8]; mov qword [rsp + 8], 0; mov qword [rsp + 16], 0; lea rsi, [rsp + 8]; call rax; leave; ret;"}, "1: call rax: argument 2 of the call is no address of a place of its own: (rbp + -72): in `call %f(%ctx, zero(Four))`"},

		{"a value that one way keeps", "", low("(%a int64) int64 {\n\treturn 1\n"), [2]string{"", ask + "mov rcx, rsp; test rcx, rcx; jne .1; jmp .2; .1:; mov qword [rbp - 40], 1; .2:; mov rax, qword [rbp - 40]; leave; ret;"}, "4: mov rax, qword [rbp - 40]: reads 8 bytes that the code did not keep: (rbp + -40): in `return 1`"},
		{"a value that the other way keeps", "", low("(%a int64) int64 {\n\treturn 1\n"), [2]string{"", ask + "mov rcx, rsp; test rcx, rcx; jne .1; mov qword [rbp - 40], 1; .1:; mov rax, qword [rbp - 40]; leave; ret;"}, "3: mov rax, qword [rbp - 40]: reads 8 bytes that the code did not keep: (rbp + -40): in `return 1`"},
		{"a value that both ways keep", "", low("(%a int64) int64 {\n\treturn 1\n"), [2]string{"", ask + "mov qword [rbp - 40], 1; mov rcx, rsp; test rcx, rcx; jne .1; jmp .2; .1:; mov ecx, 5; .2:; mov rax, qword [rbp - 40]; leave; ret;"}, "shown"},
		{"a mistake behind two ways that have come together", "", low("(%a bool) void {\n\tif %a {\n\t\t@number = 1\n\t}\n"), [2]string{"", ask + "movzx eax, byte [rbp - 8]; mov rcx, rsp; test rcx, rcx; jne .1; mov ecx, 5; .1:; ud2;"}, "3: ud2: stops the program where the lowered form goes on: in `if %a {`"},
		{"a mistake on one of two ways", "", low("(%a bool) void {\n\tif %a {\n\t\t@number = 1\n\t}\n"), [2]string{"", ask + "movzx eax, byte [rbp - 8]; mov rcx, rsp; test rcx, rcx; jne .1; ud2; .1:; ud2;"}, "1: jne +31: jumps on ((rbp + -64) below+less|below+greater|above+less|above+greater 0), and the lowered form asks mem8[(rbp + -8)]: in `if %a {`"},
	})
}

// functionOf is a function of the lowered form with the types of the shapes document;
// the text has everything between its names and its last bracket.
func functionOf(t *testing.T, text string) *lowered.Function {
	t.Helper()
	around, _ := shapeBlocks(t)
	declared, _, _ := strings.Cut(around, "\ncheck ")
	if !strings.Contains(text, "{") {
		text += " {\n"
	}
	count := func(word string) int { return strings.Count("\n"+declared, "\n"+word+" ") }
	p, err := lowered.Read([]byte("varemara lowered 2\nfile 1 \"x\"\ntype Context size 8 align 8 builtin {\n\troute ptr at 0\n}\n" + declared + "\nfunc @f \"f\" " + text + "}\n" +
		fmt.Sprintf("end %d %d %d %d\n", count("type")+1, count("data"), count("global"), count("func")+1)))
	if err != nil {
		t.Fatal(err)
	}
	return p.Function("f")
}

// TestPlacesOfFrames works out frames, and compares the places with those that
// follow from the five sentences of the shapes document.
// covers native: VR-1996
func TestPlacesOfFrames(t *testing.T) {
	for _, c := range []struct{ name, function, want string }{
		{"nothing", "() void", "; parameters [], 0, copies 0; variables [], 0; a multiple of 1;  | wide: ; parameters [], -8, copies -8; variables [], -8; a multiple of 1; "},
		{"a word", "(%a int64) void", "0 of rdi at -8; parameters [-8], -8, copies -8; variables [], -8; a multiple of 8;  | wide: 0 of rdi at -16; parameters [-16], -16, copies -16; variables [], -16; a multiple of 8; "},
		{"a float between integers", "(%a int8, %b float32, %c uint32) void", "0 of rdi at -8, 1 of xmm0 at -16, 2 of rsi at -24; parameters [-8 -16 -24], -24, copies -24; variables [], -24; a multiple of 8;  | wide: 0 of rdi at -16, 1 of xmm0 at -24, 2 of rsi at -32; parameters [-16 -24 -32], -32, copies -32; variables [], -32; a multiple of 8; "},
		{"a result of a struct", "() Pair", "-1 of rdi at -8; parameters [], -8, copies -8; variables [], -8; a multiple of 8;  | wide: -1 of rdi at -16; parameters [], -16, copies -16; variables [], -16; a multiple of 8; "},
		{"a result of a struct and a parameter", "(%a int64) Pair", "0 of rdi at -8, -1 of rsi at -16; parameters [-8], -16, copies -16; variables [], -16; a multiple of 8;  | wide: 0 of rdi at -16, -1 of rsi at -24; parameters [-16], -24, copies -24; variables [], -24; a multiple of 8; "},
		{"a result of a struct and two parameters", "(%a int64, %b int64) Pair", "0 of rdi at -8, -1 of rsi at -16, 1 of rdx at -24; parameters [-8 -24], -24, copies -24; variables [], -24; a multiple of 8;  | wide: 0 of rdi at -16, -1 of rsi at -24, 1 of rdx at -32; parameters [-16 -32], -32, copies -32; variables [], -32; a multiple of 8; "},
		{"a result of a struct and a float", "(%a float64, %b int64) Pair", "0 of xmm0 at -8, -1 of rdi at -16, 1 of rsi at -24; parameters [-8 -24], -24, copies -24; variables [], -24; a multiple of 8;  | wide: 0 of xmm0 at -16, -1 of rdi at -24, 1 of rsi at -32; parameters [-16 -32], -32, copies -32; variables [], -32; a multiple of 8; "},
		{"a result of no bytes", "(%a int64, %b int64) Nothing", "0 of rdi at -8, 1 of rsi at -16; parameters [-8 -16], -16, copies -16; variables [], -16; a multiple of 8;  | wide: 0 of rdi at -16, 1 of rsi at -24; parameters [-16 -24], -24, copies -24; variables [], -24; a multiple of 8; "},
		{"a parameter of no bytes", "(%a Nothing) void", "; parameters [0], 0, copies 0; variables [], 0; a multiple of 1;  | wide: ; parameters [-8], -8, copies -8; variables [], -8; a multiple of 1; "},
		{"a parameter of no bytes, and a result of a struct", "(%a Nothing) Pair", "-1 of rdi at -8; parameters [0], -8, copies -8; variables [], -8; a multiple of 8;  | wide: -1 of rdi at -16; parameters [-8], -16, copies -16; variables [], -16; a multiple of 8; "},
		{"a parameter of no bytes, another, and a result of a struct", "(%a Nothing, %b int64) Pair", "-1 of rdi at -8, 1 of rsi at -16; parameters [0 -16], -16, copies -16; variables [], -16; a multiple of 8;  | wide: -1 of rdi at -16, 1 of rsi at -24; parameters [-8 -24], -24, copies -24; variables [], -24; a multiple of 8; "},
		{"parameters of no bytes at each place", "(%a Nothing, %b int64, %c [0]int64, %d Pair, %e Nothing) void", "1 of rdi at -8, 3 of rsi at -16; parameters [0 -8 -8 -32 -16], -16, copies -32; variables [], -32; a multiple of 8;  | wide: 1 of rdi at -16, 3 of rsi at -24; parameters [-8 -16 -16 -40 -24], -24, copies -40; variables [], -40; a multiple of 8; "},
		{"no bytes at a multiple of 32", "(%a int64, %b [0]Lanes, %c int64) void", "0 of rdi at -8, 2 of rsi at -40; parameters [-8 -32 -40], -40, copies -40; variables [], -40; a multiple of 32; something in the frame needs a multiple of 32, and the frame does not start at one | wide: 0 of rdi at -16, 2 of rsi at -40; parameters [-16 -32 -40], -40, copies -40; variables [], -40; a multiple of 32; "},
		{"a parameter of no bytes behind the address of the result", "(%a int64, %b Nothing, %c int64) Pair", "0 of rdi at -8, -1 of rsi at -16, 2 of rdx at -24; parameters [-8 -16 -24], -24, copies -24; variables [], -24; a multiple of 8;  | wide: 0 of rdi at -16, -1 of rsi at -24, 2 of rdx at -32; parameters [-16 -24 -32], -32, copies -32; variables [], -32; a multiple of 8; "},
		{"a vector in front of a word", "(%a Lanes, %b int64) void", "0 of rdi at -8, 1 of rsi at -16; parameters [-64 -16], -16, copies -64; variables [], -64; a multiple of 32; something in the frame needs a multiple of 32, and the frame does not start at one | wide: 0 of rdi at -16, 1 of rsi at -24; parameters [-64 -24], -24, copies -64; variables [], -64; a multiple of 32; "},
		{"six integers and the address of the result", "(%a int64, %b int64, %c int64, %d int64, %e int64, %f int64) Pair", "0 of rdi at -8, -1 of rsi at -16, 1 of rdx at -24, 2 of rcx at -32, 3 of r8 at -40, 4 of r9 at -48, 5 of stack 0 at -56; parameters [-8 -24 -32 -40 -48 -56], -56, copies -56; variables [], -56; a multiple of 8;  | wide: 0 of rdi at -16, -1 of rsi at -24, 1 of rdx at -32, 2 of rcx at -40, 3 of r8 at -48, 4 of r9 at -56, 5 of stack 0 at -64; parameters [-16 -32 -40 -48 -56 -64], -64, copies -64; variables [], -64; a multiple of 8; "},
		{"ten floats", "(%a float64, %b float64, %c float64, %d float64, %e float64, %f float64, %g float64, %h float64, %i float64, %j float32) void", "0 of xmm0 at -8, 1 of xmm1 at -16, 2 of xmm2 at -24, 3 of xmm3 at -32, 4 of xmm4 at -40, 5 of xmm5 at -48, 6 of xmm6 at -56, 7 of xmm7 at -64, 8 of stack 0 at -72, 9 of stack 1 at -80; parameters [-8 -16 -24 -32 -40 -48 -56 -64 -72 -80], -80, copies -80; variables [], -80; a multiple of 8;  | wide: 0 of xmm0 at -16, 1 of xmm1 at -24, 2 of xmm2 at -32, 3 of xmm3 at -40, 4 of xmm4 at -48, 5 of xmm5 at -56, 6 of xmm6 at -64, 7 of xmm7 at -72, 8 of stack 0 at -80, 9 of stack 1 at -88; parameters [-16 -24 -32 -40 -48 -56 -64 -72 -80 -88], -88, copies -88; variables [], -88; a multiple of 8; "},
		{"a struct on the stack", "(%a int64, %b int64, %c int64, %d int64, %e int64, %f int64, %g Pair, %h float64) void", "0 of rdi at -8, 1 of rsi at -16, 2 of rdx at -24, 3 of rcx at -32, 4 of r8 at -40, 5 of r9 at -48, 6 of stack 0 at -56, 7 of xmm0 at -64; parameters [-8 -16 -24 -32 -40 -48 -80 -64], -64, copies -80; variables [], -80; a multiple of 8;  | wide: 0 of rdi at -16, 1 of rsi at -24, 2 of rdx at -32, 3 of rcx at -40, 4 of r8 at -48, 5 of r9 at -56, 6 of stack 0 at -64, 7 of xmm0 at -72; parameters [-16 -24 -32 -40 -48 -56 -88 -72], -72, copies -88; variables [], -88; a multiple of 8; "},
		{"copies in their order", "(%a Pair, %b int8, %c [3]uint8, %d Pair) void", "0 of rdi at -8, 1 of rsi at -16, 2 of rdx at -24, 3 of rcx at -32; parameters [-48 -16 -51 -72], -32, copies -72; variables [], -72; a multiple of 8;  | wide: 0 of rdi at -16, 1 of rsi at -24, 2 of rdx at -32, 3 of rcx at -40; parameters [-56 -24 -59 -80], -40, copies -80; variables [], -80; a multiple of 8; "},
		{"a variable of 32 bytes", "() void {\n\tvar %a int8\n\tvar %b Lanes\n\tvar %c int16\n", "; parameters [], 0, copies 0; variables [-1 -64 -66], -66; a multiple of 32; something in the frame needs a multiple of 32, and the frame does not start at one | wide: ; parameters [], -8, copies -8; variables [-9 -64 -66], -66; a multiple of 32; "},
		{"a variable of no bytes", "(%a int8) void {\n\tvar %b int8\n\tvar %c [0]int32\n\tvar %d int8\n", "0 of rdi at -8; parameters [-8], -8, copies -8; variables [-9 -12 -13], -13; a multiple of 8;  | wide: 0 of rdi at -16; parameters [-16], -16, copies -16; variables [-17 -20 -21], -21; a multiple of 8; "},
	} {
		f := functionOf(t, c.function)
		var have []string
		for _, wide := range []bool{false, true} {
			fr := newFrame(f, wide)
			var words []string
			for _, w := range fr.words {
				from := w.reg.Name(8)
				switch {
				case w.stack >= 0:
					from = fmt.Sprintf("stack %d", w.stack)
				case w.float:
					from = fmt.Sprintf("xmm%d", w.reg)
				}
				words = append(words, fmt.Sprintf("%d of %s at %d", w.param, from, w.offset))
			}
			got := fmt.Sprintf("%s; parameters %d, %d, copies %d; variables %d, %d; a multiple of %d; %s", strings.Join(words, ", "), fr.params, fr.wordsEnd, fr.copies, fr.vars, fr.end, fr.align, fr.problem(f))
			if have = append(have, got); wide {
				have[1] = "wide: " + have[1]
			}
		}
		if got := strings.Join(have, " | "); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestWrongPlaces moves the places of a frame.
// covers native: VR-1996
func TestWrongPlaces(t *testing.T) {
	const over, outside, narrow = "two places of the frame lie over each other", "a place is outside the frame, or not at a multiple of its alignment",
		"something in the frame needs a multiple of 32, and the frame does not start at one"
	f := functionOf(t, "(%a int64, %b Pair, %c [0]int64) void {\n\tvar %d int32\n\tvar %e [0]Lanes\n\tvar %f int8\n")
	for _, c := range []struct {
		name   string
		wide   bool
		change func(fr *frame)
		want   string
	}{
		{"nothing", true, func(*frame) {}, ""},
		{"no need of more than 16", false, func(fr *frame) { fr.align = 16 }, ""},
		{"a need of 32", false, func(fr *frame) { fr.align = 32 }, narrow},
		{"a word at the frame pointer", false, func(fr *frame) { fr.align = 8; fr.words[0].offset = 0 }, over},
		{"a word one byte lower", false, func(fr *frame) { fr.align = 8; fr.words[0].offset-- }, over},
		{"a word over the first place of a wide frame", true, func(fr *frame) { fr.words[0].offset = -8 }, over},
		{"a word 4 bytes lower", false, func(fr *frame) {
			fr.align = 8
			fr.words[1].offset -= 4
			fr.params[1] -= 8
			fr.vars[0] -= 32
			fr.vars[2] -= 32
			fr.end -= 32
		}, outside},
		{"a copy one word lower", false, func(fr *frame) { fr.align = 8; fr.params[1] -= 8; fr.vars[0] -= 8; fr.vars[2] -= 8; fr.end -= 8 }, ""},
		{"a copy one word higher", false, func(fr *frame) { fr.align = 8; fr.params[1] += 8 }, over},
		{"a variable at the end", false, func(fr *frame) { fr.align = 8; fr.vars[2] = fr.end }, ""},
		{"a variable behind the end", false, func(fr *frame) { fr.align = 8; fr.vars[2] = fr.end - 1 }, outside},
		{"a variable at another multiple", false, func(fr *frame) { fr.align = 8; fr.vars[0]--; fr.vars[2]--; fr.end-- }, outside},
		{"a place of no bytes somewhere else", false, func(fr *frame) { fr.align = 8; fr.vars[1] = 1; fr.params[2] = 1 }, ""},
	} {
		fr := newFrame(f, c.wide)
		c.change(fr)
		if got := fr.problem(f); got != c.want {
			t.Errorf("%s: %q, and not %q: %+v", c.name, got, c.want, fr)
		}
	}
	for _, c := range []struct {
		name, function string
		wide           bool
		change         func(fr *frame)
		want           string
	}{
		{"a copy of a byte at its word", "(%a [1]uint8) void", false, func(fr *frame) { fr.params[0] = -8 }, over},
		{"a copy of a byte behind the end", "(%a [1]uint8) void", false, func(fr *frame) { fr.params[0] = -10 }, outside},
		{"a byte at the frame pointer", "() void {\n\tvar %a int8\n", false, func(fr *frame) { fr.vars[0] = 0 }, over},
		{"a byte below the frame pointer", "() void {\n\tvar %a int8\n", false, func(*frame) {}, ""},
		{"a byte in the first place of a wide frame", "() void {\n\tvar %a int8\n", true, func(fr *frame) { fr.vars[0] = -8 }, over},
		{"a byte below the first place of a wide frame", "() void {\n\tvar %a int8\n", true, func(*frame) {}, ""},
	} {
		f := functionOf(t, c.function)
		fr := newFrame(f, c.wide)
		c.change(fr)
		if got := fr.problem(f); got != c.want {
			t.Errorf("%s: %q, and not %q: %+v", c.name, got, c.want, fr)
		}
	}
}
