package native

import "testing"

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
