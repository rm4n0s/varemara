package native

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestReturns changes the end of a function and what a return gives.
func TestReturns(t *testing.T) {
	void := [2]string{"", "func @f \"f\" () void {\n}\n"}
	none := [2]string{}
	const begin = "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; "
	const wide = "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 24; sub rsp, r11; mov r10, qword [rbp - 8]; "
	verdicts(t, "global @gone int64\n", []codeCase{
		{"another value", "load_int64", none, [2]string{"mov rax, qword [rax]; leave; ret; leave", "mov rax, qword [rax]; add rax, 8; leave; ret; leave"}, "1: ret: returns (mem64[mem64[(rbp + -8)]] + 8), and the lowered form mem64[mem64[(rbp + -8)]]: in `return (*%p)`"},
		{"a part of the value", "load_int64", none, [2]string{"mov rax, qword [rax]; leave; ret; leave", "mov eax, dword [rax]; leave; ret; leave"}, "1: mov eax, dword [rax]: reads memory that the lowered form does not read: mem32[mem64[(rbp + -8)]]: in `return (*%p)`"},
		{"a float in the register for numbers", "load_float64", none, [2]string{"movq xmm0, rax; ", ""}, "1: ret: returns xmm0 of the caller, and the lowered form mem64[mem64[(rbp + -8)]]: in `return (*%p)`"},
		{"a float in another register", "load_float64", none, [2]string{"movq xmm0, rax; ", "movq xmm1, rax; "}, "1: ret: returns xmm0 of the caller, and the lowered form mem64[mem64[(rbp + -8)]]: in `return (*%p)`"},
		{"no read", "load_int64", [2]string{"return (*%p)", "return ((*%p) & 0)"}, [2]string{"mov rax, qword [rax]; leave; ret; leave", "mov eax, 0; leave; ret; leave"}, "1: ret: does not read what the lowered form reads: mem64[mem64[(rbp + -8)]]: in `return ((*%p) & 0)`"},
		{"no leave", "", void, [2]string{"", begin + "ret;"}, "1: ret: returns with the stack pointer at (rbp + -32)"},
		{"two leaves", "", void, [2]string{"", begin + "leave; leave; ret;"}, "1: leave: reads memory that the lowered form does not read: mem64[rbp of the caller]"},
		{"a leave by its parts", "", void, [2]string{"", begin + "mov rsp, rbp; pop rbp; ret;"}, "shown"},
		{"a leave without the frame pointer", "", void, [2]string{"", begin + "mov rsp, rbp; pop rcx; ret;"}, "1: ret: returns with another frame pointer than the one of the caller: rbp"},
		{"a frame pointer that changes behind the leave", "", void, [2]string{"", begin + "leave; mov rbp, rax; ret;"}, "1: ret: returns with another frame pointer than the one of the caller: rax of the caller"},
		{"rbx is changed", "", void, [2]string{"", begin + "mov rbx, rax; leave; ret;"}, "1: ret: rbx is not what it was for the caller"},
		{"r12 is changed", "", void, [2]string{"", begin + "mov r12, rax; leave; ret;"}, "1: ret: r12 is not what it was for the caller"},
		{"r13 is changed", "", void, [2]string{"", begin + "mov r13, rax; leave; ret;"}, "1: ret: r13 is not what it was for the caller"},
		{"r14 is changed", "", void, [2]string{"", begin + "mov r14, rax; leave; ret;"}, "1: ret: r14 is not what it was for the caller"},
		{"r15 is changed", "", void, [2]string{"", begin + "mov r15, rax; leave; ret;"}, "1: ret: r15 is not what it was for the caller"},
		{"rbx is changed and put back", "", void, [2]string{"", begin + "push rbx; mov rbx, rax; pop rbx; leave; ret;"}, "shown"},
		{"every other register is changed", "", void, [2]string{"", begin + "mov rcx, rax; mov rdx, rax; mov rsi, rax; mov rdi, rax; mov r8, rax; mov r9, rax; mov r10, rax; mov r11, rax; leave; ret;"}, "shown"},
		{"no end", "", void, [2]string{"", begin}, "0: -: goes on behind the end of the function"},
		{"ud2 at the end", "", void, [2]string{"", begin + "ud2;"}, "1: ud2: stops the program where the lowered form goes on"},
		{"a call at the end", "", void, [2]string{"", begin + "call callee; leave; ret;"}, "1: call callee+0: calls callee, and the lowered form does not"},
		{"a store at the end", "", void, [2]string{"", begin + "lea rax, [rel number]; mov qword [rax], 0; leave; ret;"}, "1: mov qword [rax], 0: writes to memory where the lowered form does not: number+0"},
		{"a read at the end", "", void, [2]string{"", begin + "mov rax, qword [rel number]; leave; ret;"}, "1: mov rax, qword [rel number+0]: reads memory that the lowered form does not read: mem64[number+0]"},
		{"an end that parts", "", void, [2]string{"", begin + "test rax, rax; je .1; leave; ret; .1:; leave; ret;"}, "2: ret: returns, and the lowered form does not"},
		{"an end that parts and meets", "", void, [2]string{"", begin + "test rax, rax; je .1; mov eax, 1; .1:; leave; ret;"}, "shown"},
		{"no result at the end", "", [2]string{"", "func @f \"f\" () int64 {\n}\n"}, [2]string{"", begin + "leave; ret;"}, "1: leave: the lowered form comes to the end of a function that has a result"},
		{"a name that the program does not have", "", [2]string{"", "func @f \"f\" () int64 {\n\treturn @gone\n}\n"}, [2]string{"", begin + "mov eax, 0; mov rax, qword [rax]; leave; ret;"}, "1: mov eax, 0: the program has no name gone: in `return @gone`"},

		{"a wide frame", "", void, [2]string{"", wide + "mov rsp, qword [rbp - 8]; pop rbp; ret;"}, "shown"},
		{"a wide frame, and a read over two of its words", "", [2]string{"", "func @f \"f\" (%x int64) void {\n}\n"}, [2]string{"", "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 24; sub rsp, r11; mov r10, qword [rbp - 8]; mov qword [rbp - 16], rdi; mov rax, qword [rbp - 12]; mov rsp, qword [rbp - 8]; pop rbp; ret;"}, "1: mov rax, qword [rbp - 12]: reads a place of the frame that holds nothing: (rbp + -12)"},
		{"a wide frame through r10", "", void, [2]string{"", wide + "mov rsp, r10; pop rbp; ret;"}, "1: mov rsp, r10: the stack pointer becomes r10 of the caller"},
		{"a wide frame with the other end", "", void, [2]string{"", wide + "leave; ret;"}, "1: leave: reads a place of the frame that holds nothing: rbp"},
		{"a wide frame with an end that is 8 bytes off", "", void, [2]string{"", wide + "mov rsp, qword [rbp - 8]; mov rbp, qword [rsp]; ret;"}, "1: ret: returns with the stack pointer at the frame of the caller"},
		{"a wide frame whose end reads below", "", void, [2]string{"", wide + "mov rsp, qword [rbp - 16]; pop rbp; ret;"}, "1: mov rsp, qword [rbp - 16]: reads 8 bytes that the code did not keep: (rbp + -16)"},

		{"a struct that is copied too far", "smallStruct", none, [2]string{"mov qword [rax + 8], rdx; leave;", "mov qword [rax + 8], rdx; mov qword [rax + 16], rdx; leave;"}, "1: mov qword [rax + 16], rdx: writes to memory where the lowered form does not: (rsi of the caller + 16): in `return %p`"},
		{"a struct with the last bytes missing", "oddStruct", none, [2]string{"mov byte [rax + 14], dl; ", ""}, "1: ret: returns, and the lowered form does not: in `return (*%p)`"},
		{"a struct with a word over its end", "oddStruct", none, [2]string{"mov dl, byte [rcx + 14]; mov byte [rax + 14], dl; ", "mov dx, word [rcx + 14]; mov word [rax + 14], dx; "}, "1: mov dx, word [rcx + 14]: reads memory in the middle of a copy: (mem64[(rbp + -8)] + 14): in `return (*%p)`"},
		{"a struct in other pieces", "oddStruct", none, [2]string{"mov edx, dword [rcx + 8]; mov dword [rax + 8], edx; mov dx, word [rcx + 12]; mov word [rax + 12], dx;", "mov dx, word [rcx + 8]; mov word [rax + 8], dx; mov edx, dword [rcx + 10]; mov dword [rax + 10], edx;"}, "shown"},
		{"a struct through another address", "smallStruct", none, [2]string{"mov rcx, rax; mov rax, qword [rbp - 16];", "mov rcx, rax; mov rax, qword [rbp - 8];"}, "1: mov qword [rax], rdx: writes to rdi of the caller, and the lowered form to rsi of the caller: in `return %p`"},
		{"a struct from another place", "structBehindTwo", none, [2]string{"lea rax, [rbp - 56]; mov rcx, rax; mov rax", "lea rax, [rbp - 40]; mov rcx, rax; mov rax"}, "1: mov rdx, qword [rcx]: reads memory that the lowered form does not read: mem64[(rbp + -40)]: in `return %q`"},
		{"a struct whose address is not kept", "smallStruct", none, [2]string{"mov rcx, rax; mov rax, qword [rbp - 16];", "mov rcx, rax; mov eax, dword [rbp - 16];"}, "1: mov eax, dword [rbp - 16]: reads 4 bytes that the code did not keep: (rbp + -16): in `return %p`"},
		{"a write to the words that were kept", "smallStruct", none, [2]string{"mov rcx, rax; mov rax, qword [rbp - 16];", "mov rcx, rax; mov qword [rbp - 8], rcx; mov rax, qword [rbp - 16];"}, "1: mov qword [rbp - 8], rcx: writes to a place of the frame that is not its own: (rbp + -8): in `return %p`"},
		{"zeros for a struct", "smallStruct", none, [2]string{"mov rcx, rax; mov rax, qword [rbp - 16]; mov rdx, qword [rcx]; mov qword [rax], rdx;", "mov rcx, rax; mov rax, qword [rbp - 16]; mov qword [rax], 0;"}, "1: mov qword [rax], 0: writes 0, and the lowered form mem64[(rbp + -32)]: in `return %p`"},
	})
}

// TestStores changes what a statement writes, and what it keeps on the stack.
func TestStores(t *testing.T) {
	none := [2]string{}
	const last = "pop rcx; mov qword [rax], rcx; leave;"
	verdicts(t, "", []codeCase{
		{"another address", "store_int64", none, [2]string{last, "pop rcx; mov qword [rax + 8], rcx; leave;"}, "1: mov qword [rax + 8], rcx: writes to (mem64[(rbp + -8)] + 8), and the lowered form to mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"a value over two that the function keeps", "store_int64", none, [2]string{"lea rax, [rbp - 16]; mov rax, qword [rax];", "mov rax, qword [rbp - 15];"}, "1: mov rax, qword [rbp - 15]: reads a place of the frame that holds nothing: (rbp + -15): in `(*%p) = %x`"},
		{"a value over two others, one byte off", "store_int64", none, [2]string{"lea rax, [rbp - 16]; mov rax, qword [rax];", "mov rax, qword [rbp - 9];"}, "1: mov rax, qword [rbp - 9]: reads a place of the frame that holds nothing: (rbp + -9): in `(*%p) = %x`"},
		{"a value over the frame pointer of the caller", "store_int64", none, [2]string{"lea rax, [rbp - 16]; mov rax, qword [rax];", "mov rax, qword [rbp - 7];"}, "1: mov rax, qword [rbp - 7]: reads a place of the frame that holds nothing: (rbp + -7): in `(*%p) = %x`"},
		{"a value over two addresses that the function keeps", "smallStruct", none, [2]string{"mov rcx, rax; mov rax, qword [rbp - 16];", "mov rcx, rax; mov rax, qword [rbp - 12];"}, "1: mov rax, qword [rbp - 12]: reads a place of the frame that holds nothing: (rbp + -12): in `return %p`"},
		{"another size", "store_int64", none, [2]string{last, "pop rcx; mov dword [rax], ecx; leave;"}, "1: mov dword [rax], ecx: writes 4 bytes, and the lowered form 8: in `(*%p) = %x`"},
		{"another value", "store_int64", none, [2]string{last, "pop rcx; mov qword [rax], rax; leave;"}, "1: mov qword [rax], rax: writes mem64[(rbp + -8)], and the lowered form mem64[(rbp + -16)]: in `(*%p) = %x`"},
		{"a float32 of another value", "store_float32", none, [2]string{"mov dword [rax], ecx;", "mov dword [rax], eax;"}, "1: mov dword [rax], eax: writes low32(mem64[(rbp + -8)]), and the lowered form mem32[(rbp + -16)]: in `(*%p) = %x`"},
		{"a byte of a longer value", "store_int8", none, [2]string{"pop rcx;", "pop rcx; add rcx, 256;"}, "1: mov byte [rax], cl: writes low8((signed8(mem8[(rbp + -16)]) + 256)), and the lowered form mem8[(rbp + -16)]: in `(*%p) = %x`"},
		{"a byte of a value and one more", "store_int8", none, [2]string{"pop rcx;", "pop rcx; add rcx, 1;"}, "1: mov byte [rax], cl: writes low8((signed8(mem8[(rbp + -16)]) + 1)), and the lowered form mem8[(rbp + -16)]: in `(*%p) = %x`"},
		{"the frame of the caller", "store_int64", none, [2]string{last, "pop rcx; mov qword [rbp + 16], rcx; leave;"}, "1: mov qword [rbp + 16], rcx: writes to a place of the frame that is not its own: (rbp + 16): in `(*%p) = %x`"},
		{"the return address", "store_int64", none, [2]string{last, "pop rcx; mov qword [rbp + 8], rcx; leave;"}, "1: mov qword [rbp + 8], rcx: writes to a place of the frame that is not its own: (rbp + 8): in `(*%p) = %x`"},
		{"below the stack", "store_int64", none, [2]string{last, "pop rcx; mov qword [rsp - 8], rcx; leave;"}, "1: mov qword [rsp - 8], rcx: writes to a place of the frame that is not its own: (rbp + -40): in `(*%p) = %x`"},
		{"over the end of the words", "store_int64", none, [2]string{last, "pop rcx; mov qword [rbp - 20], rcx; leave;"}, "1: mov qword [rbp - 20], rcx: writes to a place of the frame that is not its own: (rbp + -20): in `(*%p) = %x`"},
		{"a parameter", "store_int64", none, [2]string{last, "pop rcx; mov qword [rbp - 16], rcx; leave;"}, "1: mov qword [rbp - 16], rcx: writes to (rbp + -16), and the lowered form to mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"a value twice", "store_int64", none, [2]string{last, "pop rcx; mov qword [rax], rcx; mov qword [rax], rcx; leave;"}, "1: mov qword [rax], rcx: writes to memory where the lowered form does not: rax of the caller"},
		{"nothing", "store_int64", none, [2]string{last, "pop rcx; leave;"}, "1: ret: returns, and the lowered form does not: in `(*%p) = %x`"},
		{"on a condition", "store_int64", none, [2]string{last, "pop rcx; test rcx, rcx; je .1; mov qword [rax], rcx; .1:; leave;"}, "2: mov qword [rax], rcx: writes on a condition that the lowered form does not have: mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"on both ways of a condition", "store_int64", none, [2]string{last, "pop rcx; test rcx, rcx; je .1; mov qword [rax], rcx; jmp .2; .1:; mov qword [rax], rcx; .2:; leave;"}, "2: mov qword [rax], rcx: writes on a condition that the lowered form does not have: mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"a value of a condition", "store_int64", none, [2]string{last, "pop rcx; test rcx, rcx; je .1; mov rdx, rcx; jmp .2; .1:; mov eax, 0; .2:; mov qword [rax], rcx; leave;"}, "4: mov qword [rax], rcx: writes to ((mem64[(rbp + -16)] == 0) ? 0 : mem64[(rbp + -8)]), and the lowered form to mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"a value that is the same on both ways", "store_int64", none, [2]string{last, "pop rcx; test rcx, rcx; je .1; mov rdx, rcx; jmp .2; .1:; mov edx, 0; .2:; mov qword [rax], rcx; leave;"}, "shown"},
		{"a value that is the same number", "store_int64", none, [2]string{last, "pop rcx; add rcx, 5; sub rcx, 5; mov qword [rax], rcx; leave;"}, "shown"},

		{"a push without its pop", "store_int64", none, [2]string{last, "mov rcx, qword [rsp]; mov qword [rax], rcx; leave;"}, "1: mov qword [rax], rcx: the stack pointer is (rbp + -40) between two statements: in `(*%p) = %x`"},
		{"a push without its pop in front of a statement", "callTwice", none, [2]string{"call callee; lea rax", "call callee; push rax; lea rax"}, "1: call callee+0: the stack pointer is (rbp + -40) between two statements: in `call fn(@callee)(%ctx, 2)`"},
		{"a stack pointer that is lower between two statements", "callTwice", none, [2]string{"mov rsi, qword [rbp - 32]; call callee; lea rax", "mov rsi, qword [rbp - 32]; push rax; call callee; lea rax"}, "1: call callee+0: the stack pointer is (rbp + -40) between two statements: in `call fn(@callee)(%ctx, %x)`"},
		{"another frame pointer between two statements", "callTwice", none, [2]string{"mov rsi, qword [rbp - 32]; call callee; lea rax", "mov rsi, qword [rbp - 32]; lea rbp, [rbp - 8]; call callee; lea rax"}, "1: call callee+0: the frame pointer is (rbp + -8) between two statements: in `call fn(@callee)(%ctx, %x)`"},
		{"another rbx between two statements", "callTwice", none, [2]string{"mov rsi, qword [rbp - 32]; call callee; lea rax", "mov rsi, qword [rbp - 32]; mov rbx, rdi; call callee; lea rax"}, "1: call callee+0: rbx is not what it was for the caller: in `call fn(@callee)(%ctx, %x)`"},
		{"a stack pointer that is no address of the stack", "store_int64", none, [2]string{last, "mov rsp, rax; " + last}, "1: mov rsp, rax: the stack pointer becomes mem64[(rbp + -8)]: in `(*%p) = %x`"},
		{"a stack pointer by another way", "store_int64", none, [2]string{last, "lea rsp, [rbp - 40]; " + last}, "shown"},
		{"a value from below the stack", "store_int64", none, [2]string{last, "pop rcx; mov rcx, qword [rsp - 8]; mov qword [rax], rcx; leave;"}, "1: mov rcx, qword [rsp - 8]: reads a place of the frame that holds nothing: (rbp + -40): in `(*%p) = %x`"},
		{"a value from the stack that nobody kept", "store_int64", none, [2]string{last, "pop rcx; mov rcx, qword [rsp]; mov qword [rax], rcx; leave;"}, "1: mov rcx, qword [rsp]: reads 8 bytes that the code did not keep: (rbp + -32): in `(*%p) = %x`"},
		{"a part of a value that was kept", "store_int64", none, [2]string{last, "mov ecx, dword [rsp]; pop rcx; mov qword [rax], rcx; leave;"}, "1: mov ecx, dword [rsp]: reads 4 bytes that the code did not keep: (rbp + -40): in `(*%p) = %x`"},
		{"a value that was written over", "store_int64", none, [2]string{last, "mov dword [rsp + 4], eax; " + last}, "1: pop rcx: reads 8 bytes that the code did not keep: (rbp + -40): in `(*%p) = %x`"},
		{"a value whose neighbour below was written", "store_int64", none, [2]string{last, "push rax; pop rdx; " + last}, "shown"},
		{"a value that was written over by another", "store_int64", none, [2]string{last, "mov qword [rsp], rax; " + last}, "1: mov qword [rax], rcx: writes mem64[(rbp + -8)], and the lowered form mem64[(rbp + -16)]: in `(*%p) = %x`"},
		{"a value behind a leave", "store_int64", none, [2]string{last, "pop rcx; leave; mov qword [rax], rcx; ret;"}, "1: mov qword [rax], rcx: the stack pointer is (rbp + 8) between two statements: in `(*%p) = %x`"},

		{"zeros in place of a copy", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx;", "mov rdx, qword [rcx]; mov qword [rax], 0;"}, "1: mov qword [rax], 0: writes 0, and the lowered form mem64[mem64[(rbp + -8)]]: in `@pair = (*%p)`"},
		{"a copy in one instruction", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rcx; mov ecx, 16; rep movsb;"}, "shown"},
		{"a copy from another place", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; lea rsi, [rcx + 8]; mov ecx, 8; rep movsb;"}, "1: rep movsb: copies from (mem64[(rbp + -8)] + 8), and the lowered form from mem64[(rbp + -8)]: in `@pair = (*%p)`"},
		{"a copy to another place", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "lea rdi, [rax + 8]; mov rsi, rcx; mov ecx, 16; rep movsb;"}, "1: rep movsb: writes to pair+8, and the lowered form to pair+0: in `@pair = (*%p)`"},
		{"a copy in two instructions", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rcx; mov ecx, 8; rep movsb; mov ecx, 8; rep movsb;"}, "shown"},
		{"the second half from the first", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov r8, rcx; mov rdi, rax; mov rsi, r8; mov ecx, 8; rep movsb; mov rsi, r8; mov ecx, 8; rep movsb;"}, "1: rep movsb: copies from mem64[(rbp + -8)], and the lowered form from (mem64[(rbp + -8)] + 8): in `@pair = (*%p)`"},
		{"a copy of too many bytes", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rcx; mov ecx, 17; rep movsb;"}, "1: rep movsb: copies memory that the lowered form does not read: mem64[(rbp + -8)]: in `@pair = (*%p)`"},
		{"a copy of an unknown number of bytes", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rcx; rep movsb;"}, "1: rep movsb: copies a number of bytes that is not known: mem64[(rbp + -8)]: in `@pair = (*%p)`"},
		{"a copy of what the code keeps", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rsp; mov ecx, 16; rep movsb;"}, "1: rep movsb: copies from a place that the code keeps for itself: (rbp + -32): in `@pair = (*%p)`"},
		{"a copy over what the caller keeps", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rbp; mov rsi, rcx; mov ecx, 16; rep movsb;"}, "1: rep movsb: writes to a place of the frame that is not its own: rbp: in `@pair = (*%p)`"},
		{"a copy on a condition", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx; mov rdx, qword [rcx + 8]; mov qword [rax + 8], rdx;", "mov rdi, rax; mov rsi, rcx; mov ecx, 16; test rax, rax; je .1; rep movsb; .1:;"}, "2: rep movsb: writes to memory where the lowered form does not: pair+0: in `@pair = (*%p)`"},
		{"a copy by way of the stack", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov qword [rax], rdx;", "push rax; push rax; mov rdi, rsp; mov rsi, rcx; mov r8, rcx; mov ecx, 16; rep movsb; mov rcx, r8; pop rdx; pop rdx; mov rdx, qword [rcx]; mov qword [rax], rdx;"}, "1: pop rdx: reads 8 bytes that the code did not keep: (rbp + -48): in `@pair = (*%p)`"},
		{"a read in the middle of a copy", "storeStruct", none, [2]string{"mov rdx, qword [rcx + 8];", "mov rdx, qword [rax]; mov rdx, qword [rcx + 8];"}, "1: mov rdx, qword [rax]: reads memory in the middle of a copy: pair+0: in `@pair = (*%p)`"},
		{"a read of the source in the middle of a copy", "storeStruct", none, [2]string{"mov rdx, qword [rcx + 8];", "mov rdx, qword [rcx]; mov rdx, qword [rcx + 8];"}, "shown"},
		{"a read behind the source", "storeStruct", none, [2]string{"mov rdx, qword [rcx + 8];", "mov rdx, qword [rcx + 9]; mov rdx, qword [rcx + 8];"}, "1: mov rdx, qword [rcx + 9]: reads memory in the middle of a copy: (mem64[(rbp + -8)] + 9): in `@pair = (*%p)`"},
		{"a read in front of the source", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov", "mov rdx, qword [rcx - 1]; mov rdx, qword [rcx]; mov"}, "1: mov rdx, qword [rcx - 1]: reads memory that the lowered form does not read: mem64[(mem64[(rbp + -8)] + -1)]: in `@pair = (*%p)`"},
		{"a read of the target in front of a copy", "storeStruct", none, [2]string{"mov rdx, qword [rcx]; mov", "mov rdx, qword [rax]; mov rdx, qword [rcx]; mov"}, "1: mov rdx, qword [rax]: reads memory that the lowered form does not read: mem64[pair+0]: in `@pair = (*%p)`"},
		{"zeros of another number", "storeZeroStruct", none, [2]string{"mov ecx, 72;", "mov ecx, 71;"}, "1: ret: returns, and the lowered form does not: in `(*%p) = zero(Large)`"},
		{"too many zeros", "storeZeroStruct", none, [2]string{"mov ecx, 72;", "mov ecx, 73;"}, "1: rep stosb: writes 1 bytes too many: in `(*%p) = zero(Large)`"},
		{"no zeros", "storeZeroStruct", none, [2]string{"mov ecx, 72;", "mov ecx, 0;"}, "1: rep stosb: fills 0 bytes with 0: in `(*%p) = zero(Large)`"},
		{"zeros of an unknown number", "storeZeroStruct", none, [2]string{"mov ecx, 72;", "mov rcx, rdi;"}, "1: rep stosb: fills mem64[(rbp + -8)] bytes with 0: in `(*%p) = zero(Large)`"},
		{"a value whose lowest byte is zero", "storeZeroStruct", none, [2]string{"mov eax, 0;", "mov eax, 256;"}, "shown"},
		{"zeros into what the code keeps", "storeZeroStruct", none, [2]string{"mov ecx, 72;", "push rax; mov rdi, rsp; mov ecx, 8; mov eax, 0; rep stosb; pop rcx; mov rdi, qword [rbp - 8]; mov ecx, 72;"}, "shown"},
		{"zeros and then a copy", "storeZeroStruct", none, [2]string{"mov ecx, 72; mov eax, 0; rep stosb;", "mov rsi, rax; mov ecx, 72; rep movsb;"}, "1: rep movsb: copies memory that the lowered form does not read: mem64[(rbp + -8)]: in `(*%p) = zero(Large)`"},
		{"zeros where nothing is stored", "storeNothing", none, [2]string{"leave;", "mov rdi, qword [rbp - 8]; mov ecx, 72; mov eax, 0; rep stosb; leave;"}, "1: mov rdi, qword [rbp - 8]: reads memory that the lowered form does not read: mem64[(rbp + -8)]"},
	})
}

// TestJumps changes the ways through a function.
func TestJumps(t *testing.T) {
	none := [2]string{}
	const begin = "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; "
	loop := func(body string) [2]string { return [2]string{"", "func @f \"f\" (%b bool) void {\n" + body + "}\n"} }
	verdicts(t, "", []codeCase{
		{"the sides changed", "ifElse", none, [2]string{"je .1;", "jne .1;"}, "2: mov qword [rax], rcx: writes 1, and the lowered form 2: in `@number = 2`"},
		{"another condition", "ifElse", none, [2]string{"test rax, rax;", "cmp rax, 1;"}, "1: je +49: jumps on (mem8[(rbp + -8)] == 1), and the lowered form asks mem8[(rbp + -8)]: in `if %b {`"},
		{"a condition by its number", "ifElse", none, [2]string{"test rax, rax; je", "cmp rax, 0; je"}, "shown"},
		{"no jump", "ifElse", none, [2]string{"je .1; ", ""}, "1: mov qword [rax], rcx: writes to memory where the lowered form does not: number+0: in `if %b {`"},
		{"a jump behind both sides", "ifElse", none, [2]string{"je .1;", "je .2;"}, "4: ret: returns, and the lowered form does not: in `@number = 2`"},
		{"a jump into an instruction", "ifElse", none, [2]string{"je .1;", "je .1 + 1;"}, "1: je +49: jumps to +49, where no instruction of the function starts"},
		{"a jump out of the function", "ifElse", none, [2]string{"je .1;", "je .2 + 2;"}, "1: je +67: jumps to +67, where no instruction of the function starts"},
		{"a jump in front of the function", "ifElse", none, [2]string{"jmp .2;", "jmp .1 - 400;"}, "2: jmp elsewhere: jumps to elsewhere, where no instruction of the function starts"},
		{"bytes that are no instruction", "ifElse", none, [2]string{".2:;", "nop; .2:;"}, "3: ?: the instruction is not in the model"},
		{"a jump that is not needed", "ifElse", none, [2]string{"jmp .2;", "jmp .3; .3:; jmp .2;"}, "shown"},
		{"a condition that is asked twice", "ifElse", none, [2]string{"je .1;", "je .1; test rax, rax; je .1;"}, "3: mov qword [rax], rcx: writes on a condition that the lowered form does not have: number+0: in `@number = 1`"},
		{"two conditions, of which one is another", "ifElse", none, [2]string{"test rax, rax; je .1;", "cmp rax, 1; je .1; test rax, rax; je .1;"}, "1: je +54: jumps on (mem8[(rbp + -8)] == 1), and the lowered form asks mem8[(rbp + -8)]: in `if %b {`"},
		{"a read less", "ifElse", [2]string{"if %b", "if (%b & false)"}, [2]string{"lea rax, [rbp - 8]; movzx eax, byte [rax];", "mov eax, 0;"}, "1: je +46: does not read what the lowered form reads: mem8[(rbp + -8)]: in `if (%b & false) {`"},
		{"a read before a side", "ifElse", none, [2]string{"je .1;", "je .1; mov rax, qword [rel number];"}, "2: mov rax, qword [rel number+0]: reads memory that the lowered form does not read: mem64[number+0]: in `@number = 1`"},
		{"a frame pointer that is lost at a condition", "ifElse", none, [2]string{"test rax, rax; je", "lea rbp, [rbp - 8]; test rax, rax; je"}, "1: je +52: the frame pointer is (rbp + -8) between two statements: in `if %b {`"},
		{"a push in front of a condition", "ifElse", none, [2]string{"test rax, rax; je", "push rax; test rax, rax; je"}, "1: je +49: the stack pointer is (rbp + -40) between two statements: in `if %b {`"},

		{"a loop that does nothing", "", loop("\tloop L1 {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .1;"}, "shown"},
		{"a loop that does nothing in two jumps", "", loop("\tloop L1 {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .2; .2:; jmp .1;"}, "shown"},
		{"a loop of loops that does nothing", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t\tbreak L2\n\t\t}\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .1;"}, "shown"},
		{"a loop in a loop, and neither ends", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t}\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .1;"}, "shown"},
		{"a loop that never ends behind another in a loop", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t\tbreak L2\n\t\t}\n\t\tloop L3 {\n\t\t}\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .1;"}, "shown"},
		{"a loop that does nothing and ends", "", loop("\tloop L1 {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; leave; ret;"}, "1: ret: returns, and the lowered form does not: in `loop L1 {`"},
		{"a loop that does nothing and writes", "", loop("\tloop L1 {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; lea rax, [rel number]; .1:; mov qword [rax], 0; jmp .1;"}, "2: mov qword [rax], 0: writes to memory where the lowered form does not: number+0: in `loop L1 {`"},
		{"a loop that does nothing and stops the program", "", loop("\tloop L1 {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; ud2;"}, "1: ud2: stops the program where the lowered form goes on: in `loop L1 {`"},
		{"a loop that is left at once", "", loop("\tloop L1 {\n\t\tbreak L1\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; leave; ret;"}, "shown"},
		{"a loop that is left at once, and goes round", "", loop("\tloop L1 {\n\t\tbreak L1\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; jmp .1;"}, "2: jmp +17: goes round without doing what the lowered form does"},
		{"a loop with a statement", "", loop("\tloop L1 {\n\t\t@number = 0\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; lea rax, [rel number]; mov qword [rax], 0; jmp .1;"}, "shown"},
		{"a loop with a statement that is run once", "", loop("\tloop L1 {\n\t\t@number = 0\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; lea rax, [rel number]; mov qword [rax], 0; .1:; jmp .1;"}, "2: jmp +31: goes round without doing what the lowered form does: in `@number = 0`"},
		{"a loop with a statement that is written twice", "", loop("\tloop L1 {\n\t\t@number = 0\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; lea rax, [rel number]; mov qword [rax], 0; lea rax, [rel number]; mov qword [rax], 0; jmp .1;"}, "shown"},
		{"a break out of two loops", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t\tif %b {\n\t\t\t\tbreak L1\n\t\t\t}\n\t\t}\n\t}\n\t@number = 0\n"),
			[2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; movzx eax, byte [rbp - 8]; test rax, rax; je .1; lea rax, [rel number]; mov qword [rax], 0; leave; ret;"}, "shown"},
		{"a break out of the inner loop", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t\tif %b {\n\t\t\t\tbreak L2\n\t\t\t}\n\t\t}\n\t}\n\t@number = 0\n"),
			[2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; movzx eax, byte [rbp - 8]; test rax, rax; je .1; lea rax, [rel number]; mov qword [rax], 0; leave; ret;"}, "3: mov qword [rax], 0: writes to memory where the lowered form does not: number+0: in `if %b {`"},
		{"a break out of the inner loop, in the code too", "", loop("\tloop L1 {\n\t\tloop L2 {\n\t\t\tif %b {\n\t\t\t\tbreak L2\n\t\t\t}\n\t\t}\n\t}\n\t@number = 0\n"),
			[2]string{"", begin + "mov qword [rbp - 8], rdi; .1:; movzx eax, byte [rbp - 8]; test rax, rax; je .1; jmp .1;"}, "shown"},
		{"two loops with one label", "", loop("\tblock L1 {\n\t\tif %b {\n\t\t\tbreak L1\n\t\t}\n\t\t@number = 0\n\t}\n\tblock L1 {\n\t\tbreak L1\n\t}\n\t@number = 1\n"),
			[2]string{"", begin + "mov qword [rbp - 8], rdi; movzx eax, byte [rbp - 8]; test rax, rax; jne .1; lea rax, [rel number]; mov qword [rax], 0; .1:; lea rax, [rel number]; mov qword [rax], 1; leave; ret;"}, "shown"},
		{"an if with nothing in it", "", loop("\tif %b {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; movzx eax, byte [rbp - 8]; test rax, rax; je .1; .1:; leave; ret;"}, "shown"},
		{"an if with nothing in it and no jump", "", loop("\tif %b {\n\t}\n"), [2]string{"", begin + "mov qword [rbp - 8], rdi; movzx eax, byte [rbp - 8]; leave; ret;"}, "1: ret: returns, and the lowered form does not: in `if %b {`"},
	})
}

// TestOperations changes the ways inside of an operation, and the divisions.
func TestOperations(t *testing.T) {
	none := [2]string{}
	verdicts(t, "", []codeCase{
		{"a division without its question", "divide_int64", none, [2]string{"cmp rcx, -1; je .1; ", ""}, "1: idiv rcx: divides by a number that may be -1: mem64[(rbp + -16)]: in `return (%x / %y)`"},
		{"a division on the wrong way", "divide_int64", none, [2]string{"je .1;", "jne .1;"}, "2: idiv rcx: divides by a number that may be -1: mem64[(rbp + -16)]: in `return (%x / %y)`"},
		{"a division by another number", "divide_int64", none, [2]string{"idiv rcx;", "mov rsi, rax; idiv rsi;"}, "2: idiv rsi: divides mem64[(rbp + -8)] by mem64[(rbp + -8)], and the lowered form does not: in `return (%x / %y)`"},
		{"a division without a sign", "divide_int64", none, [2]string{"cqo; idiv rcx;", "xor rdx, rdx; div rcx;"}, "2: div rcx: divides mem64[(rbp + -8)] by mem64[(rbp + -16)], and the lowered form does not: in `return (%x / %y)`"},
		{"a division with a sign", "divide_uint64", none, [2]string{"xor rdx, rdx; div rcx;", "cqo; idiv rcx;"}, "1: idiv rcx: divides mem64[(rbp + -8)] by mem64[(rbp + -16)], and the lowered form does not: in `return (%x / %y)`"},
		{"the rest of a division", "divide_uint64", none, [2]string{"div rcx;", "div rcx; mov rax, rdx;"}, "1: ret: returns (mem64[(rbp + -8)] % mem64[(rbp + -16)]), and the lowered form (mem64[(rbp + -8)] / mem64[(rbp + -16)]): in `return (%x / %y)`"},
		{"a division twice", "divide_uint64", none, [2]string{"xor rdx, rdx; div rcx;", "mov rsi, rax; xor rdx, rdx; div rcx; mov rax, rsi; xor rdx, rdx; div rcx;"}, "shown"},
		{"a division by a number that is not -1", "divide_int64", [2]string{"/ %y)", "/ 3)"}, [2]string{"lea rax, [rbp - 16]; mov rax, qword [rax]; push rax;", "mov eax, 3; push rax;"}, "shown"},
		{"a division by such a number without the question", "divide_int64", [2]string{"/ %y)", "/ 3)"}, [2]string{"lea rax, [rbp - 16]; mov rax, qword [rax]; push rax; lea rax, [rbp - 8]; mov rax, qword [rax]; pop rcx; cmp rcx, -1; je .1; cqo; idiv rcx; jmp .2; .1:; neg rax; .2:;",
			"mov rax, qword [rbp - 8]; mov ecx, 3; cqo; idiv rcx;"}, "shown"},
		{"no opposite", "divide_int64", none, [2]string{"neg rax; ", ""}, "3: ret: returns ((mem64[(rbp + -16)] == -1) ? mem64[(rbp + -8)] : (mem64[(rbp + -8)] /s mem64[(rbp + -16)])), and the lowered form ((mem64[(rbp + -16)] == -1) ? neg(mem64[(rbp + -8)]) : (mem64[(rbp + -8)] /s mem64[(rbp + -16)])): in `return (%x / %y)`"},
		{"a way that is never left", "divide_int64", none, [2]string{"neg rax; ", "jmp .1; "}, "3: jmp +50: goes round without doing what the lowered form does: in `return (%x / %y)`"},
		{"a way that ends the function", "divide_int64", none, [2]string{"neg rax; ", "leave; ret; "}, "3: ret: returns, and the lowered form does not: in `return (%x / %y)`"},
		{"a way that stops the program", "divide_int64", none, [2]string{"neg rax; ", "ud2; "}, "3: ud2: stops the program where the lowered form goes on: in `return (%x / %y)`"},
		{"a way that calls", "divide_int64", none, [2]string{"neg rax; ", "call callee; "}, "3: call callee+0: calls callee, and the lowered form does not: in `return (%x / %y)`"},
		{"a shift without its question", "shift_leftAny", none, [2]string{"and rax, rdx; ", ""}, "1: ret: returns (mem64[(rbp + -8)] << mem64[(rbp + -16)]), and the lowered form ((mem64[(rbp + -16)] below+less|below+greater 64) ? (mem64[(rbp + -8)] << mem64[(rbp + -16)]) : 0): in `return (%x <<? %n)`"},
		{"a shift with another question", "shift_leftAny", none, [2]string{"cmp rcx, 64;", "cmp rcx, 63;"}, "1: ret: returns ((mem64[(rbp + -16)] below+less|below+greater 63) ? (mem64[(rbp + -8)] << mem64[(rbp + -16)]) : 0), and the lowered form ((mem64[(rbp + -16)] below+less|below+greater 64) ? (mem64[(rbp + -8)] << mem64[(rbp + -16)]) : 0): in `return (%x <<? %n)`"},
		{"no question for a NaN", "saturate_int8", none, [2]string{"jp .1; ", ""}, "4: ret: returns ((mem64[(rbp + -8)] ==|< -4584664420663164928) ? -128 : ((mem64[(rbp + -8)] ==|> 0x405fc00000000000) ? 127 : toint64(mem64[(rbp + -8)]))), and the lowered form ((mem64[(rbp + -8)] == mem64[(rbp + -8)]) ? ((mem64[(rbp + -8)] ==|< -4584664420663164928) ? -128 : ((mem64[(rbp + -8)] ==|> 0x405fc00000000000) ? 127 : toint64(mem64[(rbp + -8)]))) : 0): in `return saturate(int8, %x)`"},
		{"another most", "saturate_int8", none, [2]string{"mov eax, 127;", "mov eax, 126;"}, "5: ret: returns ((mem64[(rbp + -8)] == mem64[(rbp + -8)]) ? ((mem64[(rbp + -8)] ==|< -4584664420663164928) ? -128 : ((mem64[(rbp + -8)] ==|> 0x405fc00000000000) ? 126 : toint64(mem64[(rbp + -8)]))) : 0), and the lowered form ((mem64[(rbp + -8)] == mem64[(rbp + -8)]) ? ((mem64[(rbp + -8)] ==|< -4584664420663164928) ? -128 : ((mem64[(rbp + -8)] ==|> 0x405fc00000000000) ? 127 : toint64(mem64[(rbp + -8)]))) : 0): in `return saturate(int8, %x)`"},
		{"a feature that is asked for", "cpuFeatures", none, none, "shown"},
		{"a feature that is asked for twice", "cpuFeatures", none, [2]string{"call vr_cpu_features;", "call vr_cpu_features; call vr_cpu_features;"}, "shown"},
		{"a feature that nobody wants", "constantSmall", none, [2]string{"mov eax,", "call vr_cpu_features; mov eax,"}, "1: call vr_cpu_features+0: calls vr_cpu_features+0, and the lowered form does not: in `return 7`"},
		{"a register behind the question for the features", "cpuFeatures", none, [2]string{"call vr_cpu_features;", "mov rcx, rbp; call vr_cpu_features; add rax, rcx; sub rax, rbp;"}, "1: ret: returns ((what the processor has + undefined) - rbp), and the lowered form what the processor has: in `return cpufeatures`"},
	})
}

// TestCalls changes the calls of a function.
func TestCalls(t *testing.T) {
	none := [2]string{}
	const own = "func @bytes \"bytes\" (%a [33]uint8, %b [3]uint8) void\nfunc @lanes \"lanes\" (%a Lanes) void\nfunc @pairs \"pairs\" (%a Pair, %b Pair) Pair\n"
	const begin = "push rbp; mov rbp, rsp; mov r11d, 96; sub rsp, r11; "
	pairs := [2]string{"", "func @f \"f\" (%p *Pair) void {\n\tcall fn(@pairs)((*%p), zero(Pair))\n}\n"}
	// The copies lie at -32 and -48, and the place for the result at -64.
	pairsCode := func(copies, arguments string) [2]string {
		if copies == "" {
			copies = "mov rdx, qword [rcx]; mov qword [rbp - 32], rdx; mov rdx, qword [rcx + 8]; mov qword [rbp - 24], rdx; mov qword [rbp - 48], 0; mov qword [rbp - 40], 0; "
		}
		if arguments == "" {
			arguments = "lea rdi, [rbp - 32]; lea rsi, [rbp - 64]; lea rdx, [rbp - 48]; "
		}
		return [2]string{"", begin + "mov qword [rbp - 8], rdi; mov rcx, qword [rbp - 8]; " + copies + arguments + "call pairs; leave; ret;"}
	}
	verdicts(t, own, []codeCase{
		{"another function", "callDropped", none, [2]string{"call callee;", "call runtime_check;"}, "1: call runtime_check+0: calls runtime_check, and the lowered form callee: in `call fn(@callee)(%ctx, %x)`"},
		{"an address that is no function", "callDropped", none, [2]string{"call callee;", "mov rax, rsi; call rax;"}, "1: call rax: calls mem64[(rbp + -16)], and the lowered form callee: in `call fn(@callee)(%ctx, %x)`"},
		{"a call by address", "callDropped", none, [2]string{"call callee;", "lea rax, [rel callee]; call rax;"}, "shown"},
		{"no call", "callDropped", none, [2]string{"call callee; ", ""}, "1: ret: returns, and the lowered form does not: in `call fn(@callee)(%ctx, %x)`"},
		{"a call with a ...", "callVariadic", none, none, "shown"},
		{"too few floats said to a ...", "callVariadic", none, [2]string{"mov eax, 2; call report", "mov eax, 1; call report"}, "1: call elsewhere: rax says how many arguments are in registers of floats, and it is 1 and not 2: in `call fn(@report)(nil:*uint8, %x, %y, %y, nil:*uint8)`"},
		{"floats not said to a ...", "callVariadic", none, [2]string{"mov eax, 2; call report", "call report"}, "1: call elsewhere: rax says how many arguments are in registers of floats, and it is 0 and not 2: in `call fn(@report)(nil:*uint8, %x, %y, %y, nil:*uint8)`"},
		{"floats said to a function without a ...", "callDropped", none, [2]string{"call callee;", "mov eax, 2; call callee;"}, "shown"},
		{"a call twice", "callDropped", none, [2]string{"call callee;", "call callee; call callee;"}, "1: call callee+0: calls callee, and the lowered form does not"},
		{"a call on a condition", "callDropped", none, [2]string{"call callee;", "test rsi, rsi; je .1; call callee; .1:;"}, "2: call callee+0: calls callee, and the lowered form does not: in `call fn(@callee)(%ctx, %x)`"},
		{"a call where a value is stored", "store_int64", none, [2]string{"pop rcx;", "pop rcx; call callee;"}, "1: call callee+0: calls callee, and the lowered form does not: in `(*%p) = %x`"},
		{"a store where a call is", "callDropped", none, [2]string{"call callee;", "lea rax, [rel number]; mov qword [rax], 0; call callee;"}, "1: mov qword [rax], 0: writes to memory where the lowered form does not: number+0: in `call fn(@callee)(%ctx, %x)`"},
		{"another first argument", "callDropped", none, [2]string{"mov rdi, qword [rbp - 24];", "mov rdi, qword [rbp - 32];"}, "1: call callee+0: argument 1 of the call is mem64[(rbp + -16)], and in the lowered form mem64[(rbp + -8)]: in `call fn(@callee)(%ctx, %x)`"},
		{"another second argument", "callDropped", none, [2]string{"mov rsi, qword [rbp - 32];", "mov rsi, qword [rbp - 24];"}, "1: call callee+0: argument 2 of the call is mem64[(rbp + -8)], and in the lowered form mem64[(rbp + -16)]: in `call fn(@callee)(%ctx, %x)`"},
		{"an argument in another register", "callDropped", none, [2]string{"mov rsi, qword [rbp - 32];", "mov rdx, qword [rbp - 32];"}, "1: call callee+0: argument 2 of the call is rsi of the caller, and in the lowered form mem64[(rbp + -16)]: in `call fn(@callee)(%ctx, %x)`"},
		{"a call with another stack pointer", "callDropped", none, [2]string{"call callee;", "push rax; call callee; pop rax;"}, "1: call callee+0: the stack pointer is (rbp + -40) between two statements: in `call fn(@callee)(%ctx, %x)`"},
		{"another result", "call", none, [2]string{"call callee; push rax;", "call callee; push rcx;"}, "1: mov qword [rax], rcx: writes undefined, and the lowered form the result of the call: in `%t = call fn(@callee)(%ctx, (%x + 1))`"},
		{"a register behind a call", "call", none, [2]string{"call callee; push rax;", "call callee; push rsi;"}, "1: mov qword [rax], rcx: writes undefined, and the lowered form the result of the call: in `%t = call fn(@callee)(%ctx, (%x + 1))`"},
		{"a result that is not stored", "call", none, [2]string{"push rax; lea rax, [rbp - 24]; pop rcx; mov qword [rax], rcx; ", ""}, "1: mov rax, qword [rax]: reads memory that the lowered form does not read: mem64[(rbp + -24)]: in `%t = call fn(@callee)(%ctx, (%x + 1))`"},
		{"a float argument in another register", "callByAddress", none, [2]string{"movsd xmm1, qword [rbp - 72];", "movsd xmm2, qword [rbp - 72];"}, "1: call rax: argument 3 of the call is xmm1 of the caller, and in the lowered form mem32[(rbp + -32)]: in `%t = call %f(%ctx, %x, %y)`"},
		{"another float argument", "callByAddress", none, [2]string{"movsd xmm1, qword [rbp - 72];", "movsd xmm1, qword [rbp - 64];"}, "1: call rax: argument 3 of the call is mem64[(rbp + -24)], and in the lowered form mem32[(rbp + -32)]: in `%t = call %f(%ctx, %x, %y)`"},
		{"a float result from the other register", "callByAddress", none, [2]string{"call rax; movq rax, xmm0;", "call rax;"}, "1: mov qword [rax], rcx: writes undefined, and the lowered form the result of the call: in `%t = call %f(%ctx, %x, %y)`"},
		{"a float behind a call", "callByAddress", none, [2]string{"call rax; movq rax, xmm0;", "call rax; movq rax, xmm1;"}, "1: mov qword [rax], rcx: writes undefined, and the lowered form the result of the call: in `%t = call %f(%ctx, %x, %y)`"},
		{"an argument on the stack missing", "callWithStack", none, [2]string{"mov qword [rsp + 8], rax; ", ""}, "1: call rax: argument 8 of the call is not there: in `call %f(%ctx, 1, 2, 3, 4, 5, 6, -7:int8)`"},
		{"another argument on the stack", "callWithStack", none, [2]string{"mov rax, qword [rbp - 88]; mov qword [rsp + 8], rax;", "mov qword [rsp + 8], rax;"}, "1: call rax: argument 8 of the call is 6, and in the lowered form -7: in `call %f(%ctx, 1, 2, 3, 4, 5, 6, -7:int8)`"},
		{"arguments on the stack that are read again", "callWithStack", none, [2]string{"call rax;", "call rax; mov rax, qword [rsp];"}, "1: mov rax, qword [rsp]: reads 8 bytes that the code did not keep: (rbp + -128)"},
		{"the second one that is read again", "callWithStack", none, [2]string{"call rax;", "call rax; mov rax, qword [rsp + 8];"}, "1: mov rax, qword [rsp + 8]: reads 8 bytes that the code did not keep: (rbp + -120)"},
		{"what lies behind them that is read again", "callWithStack", [2]string{"-7:int8)\n", "-7:int8)\n\treturn\n"}, [2]string{"call rax;", "call rax; mov rax, qword [rbp - 88];"}, "1: mov rax, qword [rbp - 88]: reads 8 bytes that the code did not keep: (rbp + -88): in `return`"},
		{"a kept value that is read behind a call", "call", none, [2]string{"call callee; push rax;", "call callee; mov rcx, qword [rbp - 40]; push rax;"}, "shown"},

		{"two structs", "", pairs, pairsCode("", ""), "shown"},
		{"a struct that is not copied", "", pairs, pairsCode("mov qword [rbp - 48], 0; mov qword [rbp - 40], 0; ", ""), "1: call pairs+0: argument 1 of the call is not copied from byte 0 on: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"half a struct", "", pairs, pairsCode("mov rdx, qword [rcx]; mov qword [rbp - 32], rdx; mov qword [rbp - 48], 0; mov qword [rbp - 40], 0; ", ""), "1: call pairs+0: argument 1 of the call is not copied from byte 8 on: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"halves the other way round", "", pairs, pairsCode("mov rdx, qword [rcx + 8]; mov qword [rbp - 32], rdx; mov rdx, qword [rcx]; mov qword [rbp - 24], rdx; mov qword [rbp - 48], 0; mov qword [rbp - 40], 0; ", ""), "1: call pairs+0: argument 1 of the call has another value at byte 0: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"copies in one instruction", "", pairs, pairsCode("mov rsi, rcx; lea rdi, [rbp - 32]; mov ecx, 16; rep movsb; lea rdi, [rbp - 48]; mov ecx, 16; mov eax, 0; rep stosb; ", ""), "shown"},
		{"zeros for the first struct", "", pairs, pairsCode("lea rdi, [rbp - 48]; mov ecx, 32; mov eax, 0; rep stosb; ", ""), "1: call pairs+0: argument 1 of the call is not copied from byte 0 on: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"zeros for the first struct in one instruction", "", pairs, pairsCode("lea rdi, [rbp - 48]; mov ecx, 16; mov eax, 0; rep stosb; lea rdi, [rbp - 32]; mov ecx, 16; rep stosb; ", ""), "1: call pairs+0: argument 1 of the call has another value at byte 0: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a copy for the zeros", "", pairs, pairsCode("mov r8, rcx; mov rsi, rcx; lea rdi, [rbp - 32]; mov ecx, 16; rep movsb; mov rsi, r8; lea rdi, [rbp - 48]; mov ecx, 16; rep movsb; ", ""), "1: call pairs+0: argument 2 of the call has another value at byte 0: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a one among the zeros", "", pairs, pairsCode("mov rdx, qword [rcx]; mov qword [rbp - 32], rdx; mov rdx, qword [rcx + 8]; mov qword [rbp - 24], rdx; mov qword [rbp - 48], 0; mov qword [rbp - 40], 1; ", ""), "1: call pairs+0: argument 2 of the call has another value at byte 8: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"the structs the other way round", "", pairs, pairsCode("", "lea rdi, [rbp - 48]; lea rsi, [rbp - 64]; lea rdx, [rbp - 32]; "), "1: call pairs+0: argument 1 of the call has another value at byte 0: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"no copy but the struct itself", "", pairs, pairsCode("mov rdx, qword [rcx]; mov rdx, qword [rcx + 8]; mov qword [rbp - 48], 0; mov qword [rbp - 40], 0; ", "mov rdi, qword [rbp - 8]; lea rsi, [rbp - 64]; lea rdx, [rbp - 48]; "), "1: call pairs+0: argument 1 of the call is no address of a place of its own: mem64[(rbp + -8)]: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result over a copy", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 32]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call lies over another argument: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result over a part of a copy", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 40]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call lies over another argument: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result over a part of the second copy", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 56]; lea rdx, [rbp - 48]; "), "1: call pairs+0: argument 2 of the call lies over another argument: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result at an odd place", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 68]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call is no address of a place of its own: (rbp + -68): in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result over the words", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 16]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call is no address of a place of its own: (rbp + -16): in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result at the end of the frame", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 96]; lea rdx, [rbp - 48]; "), "shown"},
		{"a result below the frame", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rsi, [rbp - 104]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call is no address of a place of its own: (rbp + -104): in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a result somewhere", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; mov rsi, qword [rbp - 8]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call is no address of a place of its own: mem64[(rbp + -8)]: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"a register for a result", "", pairs, pairsCode("", "lea rdi, [rbp - 32]; lea rdx, [rbp - 48]; "), "1: call pairs+0: the address for the result of the call is no address of a place of its own: rsi of the caller: in `call fn(@pairs)((*%p), zero(Pair))`"},
		{"arrays that lie beside each other", "", [2]string{"", "func @f \"f\" (%p *[33]uint8) void {\n\tcall fn(@bytes)(zero([33]uint8), zero([3]uint8))\n}\n"},
			[2]string{"", begin + "mov qword [rbp - 8], rdi; lea rdi, [rbp - 64]; mov ecx, 33; mov eax, 0; rep stosb; lea rdi, [rbp - 64]; mov word [rbp - 67], 0; mov byte [rbp - 65], 0; lea rsi, [rbp - 67]; call bytes; leave; ret;"}, "shown"},
		{"arrays that end in the middle of a word", "", [2]string{"", "func @f \"f\" (%p *[33]uint8) void {\n\tcall fn(@bytes)(zero([33]uint8), zero([3]uint8))\n}\n"},
			[2]string{"", begin + "mov qword [rbp - 8], rdi; lea rdi, [rbp - 64]; mov ecx, 33; mov eax, 0; rep stosb; lea rdi, [rbp - 64]; mov dword [rbp - 68], 0; lea rsi, [rbp - 68]; call bytes; leave; ret;"}, "1: call bytes+0: argument 2 of the call has another value at byte 0: in `call fn(@bytes)(zero([33]uint8), zero([3]uint8))`"},
		{"a vector in a frame that is not wide", "", [2]string{"", "func @f \"f\" () void {\n\tcall fn(@lanes)(zero(Lanes))\n}\n"},
			[2]string{"", begin + "lea rdi, [rbp - 32]; mov ecx, 32; mov eax, 0; rep stosb; lea rdi, [rbp - 32]; call lanes; leave; ret;"}, "1: call lanes+0: argument 1 of the call is no address of a place of its own: (rbp + -32): in `call fn(@lanes)(zero(Lanes))`"},
		{"a vector in a wide frame", "", [2]string{"", "func @f \"f\" () void {\n\tcall fn(@lanes)(zero(Lanes))\n}\n"},
			[2]string{"", "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 88; sub rsp, r11; mov r10, qword [rbp - 8]; lea rdi, [rbp - 64]; mov ecx, 32; mov eax, 0; rep stosb; lea rdi, [rbp - 64]; call lanes; mov rsp, qword [rbp - 8]; pop rbp; ret;"}, "shown"},
		{"a vector at a multiple of 16", "", [2]string{"", "func @f \"f\" () void {\n\tcall fn(@lanes)(zero(Lanes))\n}\n"},
			[2]string{"", "push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32; mov rsp, rbp; push r11; mov r11d, 88; sub rsp, r11; mov r10, qword [rbp - 8]; lea rdi, [rbp - 48]; mov ecx, 32; mov eax, 0; rep stosb; lea rdi, [rbp - 48]; call lanes; mov rsp, qword [rbp - 8]; pop rbp; ret;"}, "1: call lanes+0: argument 1 of the call is no address of a place of its own: (rbp + -48): in `call fn(@lanes)(zero(Lanes))`"},

		{"another number of a panic", "panics", none, [2]string{"mov eax, 2;", "mov eax, 3;"}, "1: call runtime_check+0: argument 2 of the call is 3, and in the lowered form 2: in `panic IndexOutOfRange(%i, %n)`"},
		{"another context of a panic", "panics", none, [2]string{"mov rdi, qword [rbp - 32];", "mov rdi, qword [rbp - 40];"}, "1: call runtime_check+0: argument 1 of the call is 2, and in the lowered form mem64[(rbp + -8)]: in `panic IndexOutOfRange(%i, %n)`"},
		{"another value of a panic", "panics", none, [2]string{"mov r8, qword [rbp - 64];", "mov r8, qword [rbp - 56];"}, "1: call runtime_check+0: argument 5 of the call is mem32[(rbp + -24)], and in the lowered form 0: in `panic IndexOutOfRange(%i, %n)`"},
		{"a panic that calls another function", "panics", none, [2]string{"call runtime_check;", "call callee;"}, "1: call callee+0: calls callee, and the lowered form runtime_check: in `panic IndexOutOfRange(%i, %n)`"},
		{"a panic that comes back", "panics", none, [2]string{"ud2; ", ""}, "1: ret: returns, and the lowered form does not: in `panic IndexOutOfRange(%i, %n)`"},
		{"a panic without its call", "panics", none, [2]string{"call runtime_check; ", ""}, "1: ud2: stops the program where the lowered form goes on: in `panic IndexOutOfRange(%i, %n)`"},
		{"a panic on a condition", "panicsWithoutContext", none, [2]string{"ud2;", "test rax, rax; je .1; ud2; .1:;"}, "2: ud2: stops the program where the lowered form goes on: in `panic Unreachable()`"},
		{"a panic without a context that calls", "panicsWithoutContext", none, [2]string{"ud2;", "call runtime_check; ud2;"}, "1: call runtime_check+0: calls runtime_check, and the lowered form does not: in `panic Unreachable()`"},
	})
}

// TestAtomics changes the atomic operations.
func TestAtomics(t *testing.T) {
	none := [2]string{}
	const try = ".1:; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; jne .1;"
	verdicts(t, "", []codeCase{
		{"a load of another size", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "movsx rax, word [rax]; push"}, "1: movsx rax, word [rax]: reads memory that the lowered form does not read: mem16[mem64[(rbp + -8)]]: in `%t = atomic load(%p)`"},
		{"a load twice", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "mov rdx, rax; movsxd rax, dword [rdx]; movsxd rax, dword [rdx]; push"}, "1: movsxd rax, dword [rdx]: reads memory that the lowered form does not read: mem32[mem64[(rbp + -8)]]: in `%t = atomic load(%p)`"},
		{"a load without a sign", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "mov eax, dword [rax]; push"}, "shown"},
		{"a load that is an exchange", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "mov rcx, rax; mov eax, 0; xchg dword [rcx], eax; push"}, "1: xchg dword [rcx], eax: does an atomic operation, and the lowered form does an atomic load: in `%t = atomic load(%p)`"},
		{"a load whose highest bits are taken away", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "movsxd rax, dword [rax]; mov rcx, 268435455; and rax, rcx; push"}, "1: mov dword [rax], ecx: writes (what the atomic operation found & 0xfffffff), and the lowered form what the atomic operation found: in `%t = atomic load(%p)`"},
		{"an or whose load loses its highest bits", "atomicOr", none, [2]string{"mov rax, qword [r8]; .1:;", "mov rax, qword [r8]; mov rdx, 0xffffffffffffff; and rax, rdx; .1:;"}, "2: lock cmpxchg qword [r8], rdx: exchanges something else than what it read before: in `atomic or(%p, %x)`"},
		{"an and that is tried again at the end of the function", "atomicAnd", none, [2]string{"jne .1; push rax; lea rax, [rbp - 20]; pop rcx; mov dword [rax], ecx; lea rax, [rbp - 20]; mov eax, dword [rax]; leave; ret; leave; ret;", "jne .2; push rax; lea rax, [rbp - 20]; pop rcx; mov dword [rax], ecx; lea rax, [rbp - 20]; mov eax, dword [rax]; leave; ret; leave; ret; .2:; mov rsi, rsi; mov rsi, rsi;"}, "1: jne +89: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"a load on a condition", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "test rax, rax; je .1; movsxd rax, dword [rax]; .1:; push"}, "2: movsxd rax, dword [rax]: does an atomic operation on a condition that the lowered form does not have: in `%t = atomic load(%p)`"},
		{"no load", "atomicLoad", none, [2]string{"movsxd rax, dword [rax]; push", "push"}, "1: mov dword [rax], ecx: writes to memory where the lowered form does not: (rbp + -12): in `%t = atomic load(%p)`"},
		{"a load of a register of a device", "registerLoad", none, none, "shown"},
		{"such a load twice", "registerLoad", none, [2]string{"movzx eax, byte [rax]; push", "mov rdx, rax; movzx eax, byte [rdx]; movzx eax, byte [rdx]; push"}, "1: movzx eax, byte [rdx]: reads memory that the lowered form does not read: mem8[mem64[(rbp + -8)]]: in `%t = atomic registerload(%p)`"},
		{"a store of a register of a device twice", "registerStore", none, [2]string{"mov word [r8], cx;", "mov word [r8], cx; mov word [r8], cx;"}, "1: mov word [r8], cx: writes to memory where the lowered form does not: r8 of the caller"},
		{"such a store as an exchange", "registerStore", none, [2]string{"mov word [r8], cx;", "xchg word [r8], cx;"}, "1: xchg word [r8], cx: does an atomic operation where the lowered form does none: in `atomic registerstore(%p, %x)`"},
		{"a store without the lock", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "mov qword [r8], rcx;"}, "1: mov qword [r8], rcx: writes to memory where the lowered form does not: mem64[(rbp + -8)]: in `atomic store(%p, %x)`"},
		{"a store of another value", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "xchg qword [r8], rax;"}, "1: xchg qword [r8], rax: does another atomic operation than the lowered form, or with another value: mem64[(rbp + -8)] in place of mem64[(rbp + -16)]: in `atomic store(%p, %x)`"},
		{"a store at another address", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "xchg qword [r8 + 8], rcx;"}, "1: xchg qword [r8 + 8], rcx: does an atomic operation on 8 bytes at (mem64[(rbp + -8)] + 8), and the lowered form on 8 at mem64[(rbp + -8)]: in `atomic store(%p, %x)`"},
		{"a store of another size", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "xchg dword [r8], ecx;"}, "1: xchg dword [r8], ecx: does an atomic operation on 4 bytes at mem64[(rbp + -8)], and the lowered form on 8 at mem64[(rbp + -8)]: in `atomic store(%p, %x)`"},
		{"a store that adds", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "lock xadd qword [r8], rcx;"}, "1: lock xadd qword [r8], rcx: does another atomic operation than the lowered form, or with another value: mem64[(rbp + -16)] in place of mem64[(rbp + -16)]: in `atomic store(%p, %x)`"},
		{"a store on a condition", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "test rcx, rcx; je .1; xchg qword [r8], rcx; .1:;"}, "2: xchg qword [r8], rcx: does an atomic operation where the lowered form does none: in `atomic store(%p, %x)`"},
		{"an exchange in the frame", "atomicStore", none, [2]string{"xchg qword [r8], rcx;", "xchg qword [rbp - 24], rcx;"}, "1: xchg qword [rbp - 24], rcx: does an atomic operation on 8 bytes at (rbp + -24), and the lowered form on 8 at mem64[(rbp + -8)]: in `atomic store(%p, %x)`"},
		{"a swap whose value is changed first", "atomicSwap", none, [2]string{"xchg dword [r8], ecx;", "add rcx, 1; xchg dword [r8], ecx;"}, "1: xchg dword [r8], ecx: does another atomic operation than the lowered form, or with another value: low32((mem32[(rbp + -16)] + 1)) in place of mem32[(rbp + -16)]: in `%t = atomic swap(%p, %x)`"},
		{"a swap with bytes above the value", "atomicSwap", none, [2]string{"mov rcx, qword [rbp - 32]; xchg dword [r8], ecx;", "mov rcx, qword [rbp - 32]; mov rdx, 0x100000000; add rcx, rdx; xchg dword [r8], ecx;"}, "1: xchg dword [r8], ecx: does another atomic operation than the lowered form, or with another value: low32((mem32[(rbp + -16)] + 0x100000000)) in place of mem32[(rbp + -16)]: in `%t = atomic swap(%p, %x)`"},
		{"an add that swaps", "atomicAdd", none, [2]string{"lock xadd qword [r8], rax;", "xchg qword [r8], rax;"}, "1: xchg qword [r8], rax: does another atomic operation than the lowered form, or with another value: mem64[(rbp + -16)] in place of mem64[(rbp + -16)]: in `%t = atomic add(%p, %x)`"},
		{"an add of another value", "atomicAdd", none, [2]string{"mov rax, rcx; lock", "mov rax, r8; lock"}, "1: lock xadd qword [r8], rax: does another atomic operation than the lowered form, or with another value: mem64[(rbp + -8)] in place of mem64[(rbp + -16)]: in `%t = atomic add(%p, %x)`"},
		{"the value from before an add", "atomicAdd", none, [2]string{"add rax, rcx; ", ""}, "1: mov qword [rax], rcx: writes what the atomic operation found, and the lowered form (what the atomic operation found + mem64[(rbp + -16)]): in `%t = atomic add(%p, %x)`"},

		{"another expected value", "atomicCompareAndSwap", none, [2]string{"mov rax, rcx; lock", "mov rax, rdx; lock"}, "1: lock cmpxchg dword [r8], edx: expects mem32[(rbp + -24)], and the lowered form mem32[(rbp + -16)]: in `%t = atomic cas(%p, %old, %new)`"},
		{"another new value", "atomicCompareAndSwap", none, [2]string{"mov rdx, qword [rbp - 48];", "mov rdx, qword [rbp - 40];"}, "1: lock cmpxchg dword [r8], edx: does another atomic operation than the lowered form, or with another value: mem32[(rbp + -16)] in place of mem32[(rbp + -24)]: in `%t = atomic cas(%p, %old, %new)`"},
		{"an exchange without a question", "atomicCompareAndSwap", none, [2]string{"lock cmpxchg dword [r8], edx;", "xchg dword [r8], edx;"}, "1: xchg dword [r8], edx: does another atomic operation than the lowered form, or with another value: mem32[(rbp + -24)] in place of mem32[(rbp + -24)]: in `%t = atomic cas(%p, %old, %new)`"},
		{"what was found for the answer", "atomicCompareAndSwap", none, [2]string{"sete al; ", ""}, "1: mov byte [rax], cl: writes low8(what the atomic operation found), and the lowered form (mem32[(rbp + -16)] == what the atomic operation found): in `%t = atomic cas(%p, %old, %new)`"},

		{"an and without its load", "atomicAnd", none, [2]string{"mov eax, dword [r8]; ", ""}, "2: lock cmpxchg dword [r8], edx: exchanges something else than what it read before: in `%t = atomic and(%p, %x)`"},
		{"an and that loads twice", "atomicAnd", none, [2]string{"mov eax, dword [r8]; ", "mov eax, dword [r8]; mov eax, dword [r8]; "}, "1: mov eax, dword [r8]: reads memory that the lowered form does not read: mem64[(rbp + -8)]: in `%t = atomic and(%p, %x)`"},
		{"an and of another value", "atomicAnd", none, [2]string{"and rdx, rcx;", "and rdx, r8;"}, "2: lock cmpxchg dword [r8], edx: does another atomic operation than the lowered form, or with another value: (what the first load found & low32(mem64[(rbp + -8)])) in place of (what the first load found & mem32[(rbp + -16)]): in `%t = atomic and(%p, %x)`"},
		{"an or for an and", "atomicAnd", none, [2]string{"and rdx, rcx;", "or rdx, rcx;"}, "2: lock cmpxchg dword [r8], edx: does another atomic operation than the lowered form, or with another value: (what the first load found | mem32[(rbp + -16)]) in place of (what the first load found & mem32[(rbp + -16)]): in `%t = atomic and(%p, %x)`"},
		{"an and for an or", "atomicOr", none, [2]string{"or rdx, rcx;", "and rdx, rcx;"}, "2: lock cmpxchg qword [r8], rdx: does another atomic operation than the lowered form, or with another value: (what the first load found & mem64[(rbp + -16)]) in place of (what the first load found | mem64[(rbp + -16)]): in `atomic or(%p, %x)`"},
		{"an and that swaps", "atomicAnd", none, [2]string{"lock cmpxchg dword [r8], edx; jne .1;", "xchg dword [r8], edx;"}, "1: xchg dword [r8], edx: exchanges something else than what it read before: in `%t = atomic and(%p, %x)`"},
		{"an and that expects something else", "atomicAnd", none, [2]string{"and rdx, rcx;", "and rdx, rcx; mov rax, rcx;"}, "2: lock cmpxchg dword [r8], edx: exchanges something else than what it read before: in `%t = atomic and(%p, %x)`"},
		{"an and of 8 bytes", "atomicAnd", none, [2]string{"lock cmpxchg dword [r8], edx;", "lock cmpxchg qword [r8], rdx;"}, "2: lock cmpxchg qword [r8], rdx: does an atomic operation on 8 bytes at mem64[(rbp + -8)], and the lowered form on 4 at mem64[(rbp + -8)]: in `%t = atomic and(%p, %x)`"},
		{"an and that is tried once", "atomicAnd", none, [2]string{"jne .1; ", ""}, "1: mov dword [rax], ecx: writes to memory where the lowered form does not: (rbp + -20): in `%t = atomic and(%p, %x)`"},
		{"an and that is tried again from the load", "atomicAnd", none, [2]string{"mov eax, dword [r8]; .1:;", ".1:; mov eax, dword [r8];"}, "2: jne +55: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and that is tried again from another place", "atomicAnd", none, [2]string{try, "mov rdx, rax; .1:; and rdx, rcx; lock cmpxchg dword [r8], edx; jne .1;"}, "2: jne +61: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and that is tried again by another way", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; je .2; jmp .1; .2:;"}, "2: je +73: tries an atomic operation again on another condition than that it failed: in `%t = atomic and(%p, %x)`"},
		{"an and that is tried again with the parts changed", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rcx; and rdx, rax; lock cmpxchg dword [r8], edx; jne .1;"}, "2: lock cmpxchg dword [r8], edx: does another atomic operation than the lowered form, or with another value: (mem32[(rbp + -16)] & what the first load found) in place of (what the first load found & mem32[(rbp + -16)]): in `%t = atomic and(%p, %x)`"},
		{"an and whose address changes", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; mov r8, rcx; jne .1;"}, "2: jne +58: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and whose value changes", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; mov rcx, rax; jne .1;"}, "2: jne +58: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and whose found value changes", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; mov rax, rcx; jne .1;"}, "2: jne +58: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and that is tried again in nine steps", "atomicAnd", none, [2]string{try, ".1:; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; jne .1;"}, "shown"},
		{"an and that is tried again in ten steps", "atomicAnd", none, [2]string{try, ".1:; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rsi, rax; mov rdx, rax; and rdx, rcx; lock cmpxchg dword [r8], edx; jne .1;"}, "2: jne +58: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"an and that writes to memory when it is tried again", "atomicAnd", none, [2]string{try, ".1:; mov rdx, rax; and rdx, rcx; mov qword [rbp - 32], rdx; lock cmpxchg dword [r8], edx; jne .1;"}, "2: jne +58: tries an atomic operation again in another way than the first time: in `%t = atomic and(%p, %x)`"},
		{"a cas that compares itself, once with the sign and once without", "", [2]string{"", "func @f \"f\" (%p *int8, %old int8, %new int8) bool {\n\tvar %t bool\n\t%t = atomic cas(%p, %old, %new)\n\treturn %t\n}\n"},
			[2]string{"", "push rbp; mov rbp, rsp; mov r11d, 64; sub rsp, r11; mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi; mov qword [rbp - 24], rdx; lea rax, [rbp - 25]; mov byte [rax], 0; lea rax, [rbp - 16]; movzx eax, byte [rax]; mov rcx, rax; lea rdx, [rbp - 24]; movsx rdx, byte [rdx]; lea r8, [rbp - 8]; mov r8, qword [r8]; lock cmpxchg byte [r8], dl; movsx rax, al; cmp rax, rcx; sete al; lea rcx, [rbp - 25]; mov byte [rcx], al; lea rax, [rbp - 25]; movzx eax, byte [rax]; leave; ret;"}, "1: mov byte [rcx], al: writes (mem8[(rbp + -16)] == signed8(what the atomic operation found)), and the lowered form (mem8[(rbp + -16)] == what the atomic operation found): in `%t = atomic cas(%p, %old, %new)`"},
		{"an and that compares itself, once with the sign and once without", "", [2]string{"", "func @f \"f\" (%p *int8, %x int8) void {\n\tatomic and(%p, %x)\n}\n"},
			[2]string{"", "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; mov qword [rbp - 8], rdi; mov qword [rbp - 16], rsi; lea rcx, [rbp - 16]; movsx rcx, byte [rcx]; lea r8, [rbp - 8]; mov r8, qword [r8]; movzx eax, byte [r8]; movsx r9, al; .1:; mov rdx, rax; and rdx, rcx; lock cmpxchg byte [r8], dl; movzx r10d, al; cmp r10, r9; jne .1; leave; ret;"}, "2: jne +44: tries an atomic operation again on another condition than that it failed: in `atomic and(%p, %x)`"},
		{"an and that jumps behind the end", "atomicAnd", none, [2]string{"jne .1;", "jne .1 + 400;"}, "1: jne elsewhere: jumps to elsewhere, where no instruction of the function starts"},
	})
}

// TestEveryOther compares the code of every function of the document with the
// lowered form of every other one. The list has the functions that are shown by the
// code of others: that code gives the same value, or has it in the register for the
// result among other work that nobody can see. The two that do nothing are shown by
// all code that only works with registers, and are left out.
func TestEveryOther(t *testing.T) {
	right := map[string]string{
		"add":                "add_uint64",
		"add_uint64":         "add",
		"addressOfElement":   "elementOf",
		"addressOfTarget":    "parameterOfNoBytes pointerToWord toInt_uint64",
		"callStructDropped":  "callZeroStruct",
		"elementOf":          "addressOfElement",
		"load_bool":          "load_uint8 registerLoad",
		"load_int32":         "atomicLoad",
		"load_int64":         "load_float64 load_ptr load_uint64",
		"load_ptr":           "load_float64 load_int64 load_uint64",
		"load_uint32":        "load_float32",
		"load_uint64":        "load_float64 load_int64 load_ptr",
		"load_uint8":         "load_bool registerLoad",
		"parameterOfNoBytes": "addressOfTarget pointerToWord toInt_uint64",
		"pointerToWord":      "addressOfTarget parameterOfNoBytes toInt_uint64",
		"registerStore":      "store_uint16",
		"sameFloat":          "equalFloats floatToInt greaterFloats greaterOrEqualFloats lessFloats lessOrEqualFloats notEqualFloats saturate_int64 saturate_int8 saturate_uint32",
		"store_uint16":       "registerStore",
		"toFloat64":          "float32ToInt32 saturateFloat32",
		"toInt_uint64":       "addressOfTarget parameterOfNoBytes pointerToWord",
	}
	around, blocks := shapeBlocks(t)
	p, img := assembleBlocks(t, around, blocks)
	for _, f := range p.Functions {
		if !f.HasBody || f.Name == "nothing" || f.Name == "storeNothing" {
			continue
		}
		var by []string
		for _, other := range p.Functions {
			if !other.HasBody || other == f {
				continue
			}
			code, _ := img.Bytes(other.Name)
			at, _ := img.Address(other.Name)
			if v := codeOf(p, img, f, code, at); v.Shown {
				by = append(by, other.Name)
			}
		}
		slices.Sort(by)
		if got := strings.Join(by, " "); got != right[f.Name] {
			t.Errorf("%s is shown by the code of %s, want %s", f.Name, got, right[f.Name])
		}
	}
}

// codeOf is the verdict on a function with other code, at the address of that code.
func codeOf(p *lowered.Program, img *Image, f *lowered.Function, code []byte, at uint64) Verdict {
	other := img.With(f.Name, code)
	other.names = maps.Clone(img.names)
	other.names[f.Name] = at
	return Function(p, other, f)
}
