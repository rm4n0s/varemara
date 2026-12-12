// The entry of a program that is built without C (SPEC §16.6).

.text

// The kernel starts a program here, with the number of its arguments at the
// top of the stack, the addresses of the arguments behind it, then a nil and
// the environment. There is no caller: rbp is 0, which ends the chain of
// frames for a debugger.
.global _start
_start:
	xor ebp, ebp
	mov esi, dword [rsp]        // the number of arguments
	lea rdx, [rsp + 8]          // the address of their table
	and rsp, -16

	// A zero Context (SPEC §21) on the stack: nine words, and one more for
	// the alignment.
	mov ecx, 10
.zero:
	push 0
	dec ecx
	jne .zero

	mov rdi, rsp
	call runtime_rt0
	ud2                         // it does not return
