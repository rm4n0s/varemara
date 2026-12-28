// The entry of a program that is built without C (SPEC §16.6).

.text

// The kernel starts a program here, with the number of its arguments at the
// top of the stack, the addresses of the arguments behind it, then a nil and
// the environment. There is no caller: s0 and ra are 0, which ends the chain
// of frames for a debugger.
.global _start
_start:
	li s0, 0
	li ra, 0
	lw a1, [sp]                 // the number of arguments
	addi a2, sp, 8              // the address of their table

	// A zero Context (SPEC §21) on the stack: ten words, which keep the
	// alignment that the kernel gave the stack.
	addi sp, sp, -80
	sd zero, [sp]
	sd zero, [sp + 8]
	sd zero, [sp + 16]
	sd zero, [sp + 24]
	sd zero, [sp + 32]
	sd zero, [sp + 40]
	sd zero, [sp + 48]
	sd zero, [sp + 56]
	sd zero, [sp + 64]
	sd zero, [sp + 72]

	mv a0, sp
	call runtime_rt0
	unimp                       // it does not return
