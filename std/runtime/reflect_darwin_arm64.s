// The call of a function by its address, for the package reflect (SPEC §16.4,
// §24.6, std/runtime/call.vare), on Apple arm64: call_amd64.s has what it is for. It
// touches no system call, so the file is the same for every layer; a program that
// does not call through reflect has none of it.
//
// It follows the Apple arm64 calling convention: it keeps x19 for its
// caller, and uses none of the others that belong to the caller. It has a frame with
// x29, so that a debugger and a walk of the frames find its caller, and uses the stack
// of the thread that calls it and no memory of its own: any number of threads, and a
// call that makes another one, are fine.

.text

// vr_reflect_call(ctx *Context, fr *CallFrame) makes the call that the frame
// says. The frame (runtime.CallFrame):
//
//	 0  Fn       the code to call
//	 8  Shape    the number of the signature, for the C backend: not read here
//	16  N        the number of words
//	24  Words    N words, the arguments after the context, in order
//	32  Classes  N bytes: bit 0 selects floats, bits 1 to 3 give the width
//	             in bytes for 1, 2 and 4 byte scalars, zero otherwise
//	40  Ret      x0 after the call
//	48  RetF     d0 after the call
//
// The context is the first argument. A word goes to the next free register of
// its class (x0 to x7; d0 to d7); when there is none it goes on the stack at
// its natural alignment, in the order of the words.
.global vr_reflect_call
vr_reflect_call:
	// x29 + 16: x19; x29 + 48: x0 to x7 of the call; x29 + 112: d0 to d7
	stp x29, x30, [sp, -176]!
	mov x29, sp
	str x19, [sp, 16]
	mov x19, x1                 // the frame
	str x0, [sp, 48]            // the context

	ldr x9, [x19, 16]           // the number of words
	ldr x10, [x19, 24]
	ldr x11, [x19, 32]

	// Room for the case that every word goes to the stack, at a multiple of 16.
	lsl x12, x9, 3
	add x12, x12, 15
	and x12, x12, 0xfffffffffffffff0
	mov x13, sp
	sub x13, x13, x12
	mov sp, x13

	// Put every word where it goes.
	add x14, x29, 48
	add x15, x29, 112
	mov x16, 1                  // integer registers used: the context has one
	mov x17, 0                  // float registers used
.place:
	cbz x9, .placed
	sub x9, x9, 1
	ldr x0, [x10], 8
	ldrb w1, [x11], 1
	and w2, w1, 1
	cbnz w2, .float
	cmp x16, 8
	b.hs .stack
	str x0, [x14, x16, lsl 3]
	add x16, x16, 1
	b .place
.float:
	cmp x17, 8
	b.hs .stack
	str x0, [x15, x17, lsl 3]
	add x17, x17, 1
	b .place
.stack:
	lsr w1, w1, 1
	cmp w1, 1
	b.eq .byteArg
	cmp w1, 2
	b.eq .halfArg
	cmp w1, 4
	b.eq .wordArg
	add x13, x13, 7
	and x13, x13, 0xfffffffffffffff8
	str x0, [x13], 8
	b .place
.wordArg:
	add x13, x13, 3
	and x13, x13, 0xfffffffffffffffc
	str w0, [x13], 4
	b .place
.halfArg:
	add x13, x13, 1
	and x13, x13, 0xfffffffffffffffe
	strh w0, [x13], 2
	b .place
.byteArg:
	strb w0, [x13], 1
	b .place
.placed:

	ldp d0, d1, [x29, 112]
	ldp d2, d3, [x29, 128]
	ldp d4, d5, [x29, 144]
	ldp d6, d7, [x29, 160]
	ldp x0, x1, [x29, 48]
	ldp x2, x3, [x29, 64]
	ldp x4, x5, [x29, 80]
	ldp x6, x7, [x29, 96]
	ldr x16, [x19]
	blr x16

	str x0, [x19, 40]
	str d0, [x19, 48]
	mov sp, x29
	ldr x19, [sp, 16]
	ldp x29, x30, [sp], 176
	ret
