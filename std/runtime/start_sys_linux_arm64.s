// The entry of a program that is built without C (SPEC §16.6).

.text

// The kernel starts a program here, with the number of its arguments at the
// top of the stack, the addresses of the arguments behind it, then a nil and
// the environment. There is no caller: x29 and x30 are 0, which ends the chain
// of frames for a debugger.
.global _start
_start:
	mov x29, 0
	mov x30, 0
	ldr w1, [sp]                // the number of arguments
	add x2, sp, 8               // the address of their table

	// A zero Context (SPEC §21) on the stack: ten words, which keep the
	// alignment that the kernel gave the stack.
	stp xzr, xzr, [sp, -80]!
	stp xzr, xzr, [sp, 16]
	stp xzr, xzr, [sp, 32]
	stp xzr, xzr, [sp, 48]
	stp xzr, xzr, [sp, 64]

	mov x0, sp
	bl runtime_rt0
	udf 0                       // it does not return
