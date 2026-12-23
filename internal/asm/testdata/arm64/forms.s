// Every form of an operand, and every way to write one.

first:
	ret
main:
	nop
	mov w0, 10 // a # may stand before a number
	mov w0, #10
	mov w0, 0x10
	mov w0, 0b101
	mov w0, 0o17
	mov x0, 65_536
	mov w0, -1
	mov w0, #-1
	mov x0, 0xffffffffffffffff // as 64 bits, so -1
	mov x0, 0x8000000000000000
	movz x3, 0x1234, lsl #32
	movk x3, #0x5678, lsl 16
	add x0, sp, #16
	add sp, x29, 1, lsl 12
	add x0, x1, x2, lsl #3
	add x0, x1, w2, sxtw
	add x0, x1, w2, uxtb #2
	mov x29, sp
	mov xzr, lr
	mov x1, fp
	and x0, x1, 0xff00ff00ff00ff00
	csel x0, x1, x2, eq
	cset w0, hs
	cset w0, cs
	dmb ish
	fmov d0, 1.5
	fmov d0, #-0.5
	fmov s1, #2.0
	fcmp d0, #0.0
	svc 0
	svc #0

	ldr x0, [x1]
	ldr x0, [sp]
	ldr x0, [x1, 8]
	ldr x0, [x1, #8]
	ldr x0, [x1, #-8]
	ldr x0, [x1, #-8]!
	ldr x0, [x1, 0]!
	ldr x0, [x1], #8
	ldr x0, [x1], -8
	ldr x0, [x1, x2]
	ldr x0, [x1, xzr]
	ldr x0, [x1, x2, lsl #3]
	ldr x0, [x1, w2, uxtw]
	ldr x0, [x1, w2, sxtw #3]
	ldr x0, [x1, x2, sxtx 3]
	ldp x0, x1, [sp, #16]
	ldp q0, q1, [x2], #32
	stp x29, x30, [sp, #-16]!
	strb wzr, [x3, 4095]
	ldaxr x0, [x1]
	stlxr w2, x0, [x1]

	adrp x0, table
	add x0, x0, :lo12:table
	adrp x0, table + 8
	add x0, x0, #:lo12:table + 8
	adrp x0, other + 4096 - 8
	ldr x1, [x0, :lo12:other + 4096 - 8]
	ldr x1, [x0, #:lo12:table]
	ldrb w1, [x0, :lo12:other + 3]
	ldrh w1, [x0, :lo12:other]
	str s1, [x0, :lo12:other]
	str q1, [x0, :lo12:other]
	adrp x0, .far
	add x0, x0, :lo12:main.far
	adr x0, .far
	adr x0, first
	ldr x5, .number

	b first
	b .far
	b .near
	b.eq .far
	b.lo first
	cbz x0, .near
	cbnz w0, first
	tbz x0, #63, .far
	tbnz w0, 3, first
	bl first
	bl after
	bl other
	bl other + 8
	bl helper.part
	b other
	br x16
	blr x17
	ret x3
.near:
	b .near
	b.mi .near
	b first
	.zero 200
	b .near
.far:	ret
	.align 8
.number: .quad 0x123456789abcdef0, first, .far

after:
.loop: b .loop
	b main.far
	b main

.section .text.unlikely
	bl main
	b after
	b .cold
.cold: ret

.data
table: .quad 1, 2
