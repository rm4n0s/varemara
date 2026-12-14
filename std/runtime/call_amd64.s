// The call of a function by its address, for the package reflect (SPEC §16.4,
// §24.6, std/runtime/call.vare): it puts the arguments of a call from a block
// of memory where the calling convention of the system wants them, makes the
// call, and takes what the function returns. It touches no system call, so
// the file is the same for every layer; a program that does not call through
// reflect has none of it.
//
// It follows the System V calling convention of x86-64: it keeps rbx, rbp and
// r12 to r15 for its caller, leaves the red zone alone (it moves rsp before it
// writes below it), and has a frame of its own at a multiple of 16 when it
// calls. It keeps rbp as the frame pointer, so that a debugger and a walk of
// the frame pointers find its caller. It uses the stack of the thread that
// calls it, and no memory of its own: any number of threads, and a call that
// makes another one, are fine.

.text

// vr_reflect_call(ctx *Context, fr *CallFrame) makes the call that the frame
// says. The frame (runtime.CallFrame):
//
//	 0  Fn       the code to call
//	 8  Shape    the number of the signature, for the C backend: not read here
//	16  N        the number of words
//	24  Words    N words, the arguments after the context, in order
//	32  Classes  N bytes: 0 for a word that goes to a register of integers, 1
//	             for one that goes to a register of floats
//	40  Ret      rax after the call
//	48  RetF     xmm0 after the call
//
// The context is the first argument. A word goes to the next free register of
// its class (rdi, rsi, rdx, rcx, r8, r9; xmm0 to xmm7); when there is none it
// goes to the next 8 bytes of the stack, in the order of the words.
.global vr_reflect_call
vr_reflect_call:
	push rbp
	mov rbp, rsp
	push rbx
	push r12
	push r13
	push r14
	mov rbx, rsi                // the frame
	mov r12, rdi                // the context
	sub rsp, 112                // the registers of the call: six of integers, eight of floats, at rbp - 144

	// How many words do not find a register?
	mov r8, qword [rbx + 16]
	mov r9, qword [rbx + 32]
	xor ecx, ecx
	mov edx, 1                  // integer registers used: the context has one
	xor esi, esi                // float registers used
	xor r13d, r13d              // words for the stack
.count:
	cmp rcx, r8
	jae .counted
	cmp byte [r9 + rcx], 0
	jne .countfloat
	cmp edx, 6
	jae .countstack
	inc edx
	jmp .countnext
.countfloat:
	cmp esi, 8
	jae .countstack
	inc esi
	jmp .countnext
.countstack:
	inc r13
.countnext:
	inc rcx
	jmp .count
.counted:

	// The words for the stack lie at rsp when the function is called, at a
	// multiple of 16.
	lea rax, [r13*8 + 15]
	and rax, -16
	sub rsp, rax

	// Put every word where it goes.
	mov qword [rbp - 144], r12
	mov r10, qword [rbx + 24]
	xor ecx, ecx
	mov edx, 1
	xor esi, esi
	xor r13d, r13d
.place:
	cmp rcx, r8
	jae .placed
	mov rax, qword [r10 + rcx*8]
	cmp byte [r9 + rcx], 0
	jne .placefloat
	cmp edx, 6
	jae .placestack
	mov qword [rbp + rdx*8 - 144], rax
	inc edx
	jmp .placenext
.placefloat:
	cmp esi, 8
	jae .placestack
	mov qword [rbp + rsi*8 - 96], rax
	inc esi
	jmp .placenext
.placestack:
	mov qword [rsp + r13*8], rax
	inc r13
.placenext:
	inc rcx
	jmp .place
.placed:

	mov rdi, qword [rbp - 144]
	mov rsi, qword [rbp - 136]
	mov rdx, qword [rbp - 128]
	mov rcx, qword [rbp - 120]
	mov r8, qword [rbp - 112]
	mov r9, qword [rbp - 104]
	movq xmm0, qword [rbp - 96]
	movq xmm1, qword [rbp - 88]
	movq xmm2, qword [rbp - 80]
	movq xmm3, qword [rbp - 72]
	movq xmm4, qword [rbp - 64]
	movq xmm5, qword [rbp - 56]
	movq xmm6, qword [rbp - 48]
	movq xmm7, qword [rbp - 40]
	call qword [rbx]

	mov qword [rbx + 40], rax
	movq qword [rbx + 48], xmm0
	lea rsp, [rbp - 32]
	pop r14
	pop r13
	pop r12
	pop rbx
	pop rbp
	ret
