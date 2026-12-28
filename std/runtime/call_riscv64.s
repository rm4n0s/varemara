// The call of a function by its address, for the package reflect (SPEC §16.4,
// §24.6, std/runtime/call.vare): it puts the arguments of a call from a block
// of memory where the calling convention of the system wants them, makes the
// call, and takes what the function returns. It touches no system call, so
// the file is the same for every layer; a program that does not call through
// reflect has none of it.
//
// It follows the calling convention of RISC-V (lp64d): it keeps s1 for its
// caller, and has a frame of its own at a multiple of 16 when it calls, with s0 as
// the frame pointer, so that a walk of the frames finds its caller. It uses the
// stack of the thread that calls it, and no memory of its own: any number of
// threads, and a call that makes another one, are fine.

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
//	40  Ret      a0 after the call
//	48  RetF     fa0 after the call
//
// The context is the first argument. A word goes to the next free register of
// its class (a0 to a7; fa0 to fa7). A float that finds none left takes one of the
// others; a word that finds none at all goes to the next 8 bytes of the stack, in
// the order of the words.
//
// A float32 is the lower half of its word, whatever the upper half is. The processor
// would take it for a NaN unless that is all ones; but every function of Varemara
// stores its parameters before it uses them, and a store does not look.
.global vr_reflect_call
vr_reflect_call:
	addi sp, sp, -48
	sd ra, [sp + 40]
	sd s0, [sp + 32]
	sd s1, [sp + 24]
	addi s0, sp, 48
	mv s1, a1                   // the frame
	addi sp, sp, -128           // the registers of the call: eight of integers, eight of floats
	mv t0, sp                   // where the next word for a register of integers goes
	addi t1, sp, 64             // and the end of these
	mv t2, t1                   // the same for floats
	addi t3, sp, 128
	sd a0, [t0]                 // the context
	addi t0, t0, 8

	// The words that find no register lie at sp when the function is called, at a
	// multiple of 16. There are at most as many as there are words.
	ld t4, [s1 + 16]
	ld t5, [s1 + 24]
	ld t6, [s1 + 32]
	slli a2, t4, 3
	addi a2, a2, 15
	andi a2, a2, -16
	mv a3, sp                   // the registers
	sub sp, sp, a2
	mv a4, sp                   // the next word on the stack
	add t4, t4, t6              // the end of the classes
.place:
	beq t6, t4, .placed
	ld a5, [t5]
	lbu a6, [t6]
	addi t5, t5, 8
	addi t6, t6, 1
	beqz a6, .integer
	beq t2, t3, .integer
	sd a5, [t2]
	addi t2, t2, 8
	j .place
.integer:
	beq t0, t1, .stack
	sd a5, [t0]
	addi t0, t0, 8
	j .place
.stack:
	sd a5, [a4]
	addi a4, a4, 8
	j .place
.placed:

	mv t0, a3
	fld fa0, [t0 + 64]
	fld fa1, [t0 + 72]
	fld fa2, [t0 + 80]
	fld fa3, [t0 + 88]
	fld fa4, [t0 + 96]
	fld fa5, [t0 + 104]
	fld fa6, [t0 + 112]
	fld fa7, [t0 + 120]
	ld a0, [t0]
	ld a1, [t0 + 8]
	ld a2, [t0 + 16]
	ld a3, [t0 + 24]
	ld a4, [t0 + 32]
	ld a5, [t0 + 40]
	ld a6, [t0 + 48]
	ld a7, [t0 + 56]
	ld t1, [s1]
	jalr t1

	sd a0, [s1 + 40]
	fsd fa0, [s1 + 48]
	addi sp, s0, -48
	ld ra, [sp + 40]
	ld s0, [sp + 32]
	ld s1, [sp + 24]
	addi sp, sp, 48
	ret
