// The call of a function by its address, for the package reflect, on Windows
// (SPEC §16.4, §24.6, std/runtime/call.vare): what call_amd64.s does, with the
// calling convention of Windows. The first four arguments are in the registers of
// their numbers, whatever their class, so each word goes to both that it could be
// in, and the classes of the words need not be read. The others go on the stack from
// the last to the first: so the stack grows by 8 bytes at a time, as Windows wants it.

.text

// vr_reflect_call(ctx *Context, fr *CallFrame) makes the call that the frame
// says. call_amd64.s has the places in the frame.
.global vr_reflect_call
vr_reflect_call:
	push rbp
	mov rbp, rsp
	push rbx
	sub rsp, 8                  // rsp is a multiple of 16
	mov rbx, rdx                // the frame; the context stays in rcx
	mov r10, qword [rbx + 24]   // the words
	mov r11, qword [rbx + 16]   // how many
	cmp r11, 3
	jbe .registers
	test r11, 1
	jne .push
	sub rsp, 8                  // an odd number of words goes on the stack
.push:
	dec r11
	push qword [r10 + r11*8]
	cmp r11, 3
	ja .push

.registers:
	mov r11, qword [rbx + 16]
	cmp r11, 1
	jb .ready
	mov rdx, qword [r10]
	movq xmm1, rdx
	cmp r11, 2
	jb .ready
	mov r8, qword [r10 + 8]
	movq xmm2, r8
	cmp r11, 3
	jb .ready
	mov r9, qword [r10 + 16]
	movq xmm3, r9
.ready:
	sub rsp, 32                 // the room of the function that is called
	call qword [rbx]

	mov qword [rbx + 40], rax
	movq qword [rbx + 48], xmm0
	mov rbx, qword [rbp - 8]
	leave
	ret
