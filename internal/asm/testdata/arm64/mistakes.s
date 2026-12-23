// Every kind of mistake that a file for arm64 can have of its own, one a line.

main:
	frob x0, 1
	syscall
	mov x0, w1
	mov eax, 1
	mov w0, 0x1ffffffff
	mov x0, 0x123456789
	add x0, x1, 4097
	add x0, x1, 0xffffffffffffffff
	add w0, w1, 0xffffffffffffffff
	and x0, x1, 5
	fmov d0, 0.1
	fmov d0, 1.2.3
	mov x0, 5000000000000000000000
	ldr x0, [w1]
	ldr x0, [xzr]
	ldr x0, [d1]
	ldr x0, [5]
	ldr x0, [name]
	ldr x0, [x1
	ldr x0, [x1, 3]
	ldr x0, [x1, 32768]
	ldr x0, [x1, 256]!
	ldr x0, [x1, 8], 8
	ldr x0, [x1, x2], 8
	ldr x0, [x1, :lo12:main], 8
	ldr x0, [x1, d2]
	ldr x0, [x1, w2]
	ldr x0, [x1, x2, sxtw]
	ldr x0, [x1, w2, sxtx]
	ldr x0, [x1, x2, 3]
	ldr x0, [x1, x2, x3]
	ldr x0, [x1, x2, lsl]
	ldr x0, [x1, x2, lsl 2]
	ldr x0, [x1, x2, lsl x3]
	ldr x0, [x1, main]
	ldr x0, [x1, 1.5]
	ldr x0, main + 4
	ldr x0, other
	add x0, x1, x2, lsl 64
	add x0, x1, x2, lsl -1
	add x0, x1, :hi12:main
	add x0, x1, :lo12:5
	add x0, x1, :lo12:x3
	add x0, x1, :lo12
	add x0, x1, :lo12:.nowhere
	add x0, x1, "x2"
	add x0, x1 x2
	add x0, x1,
	add x0, x1
	adr x0, other
	adrp x0, .nowhere
	b .nowhere
	b main + 4
	b x0
	bl [x0]
	cbz x0, other
	b.ne other
	b.xx main
	tbz w0, 32, main
	csel x0, x1, x2, 1
	dmb 11
	svc 65536
	add x0, x1, x2 ; a comment
	add x0, x1, $2
	add x0, x1, #x2
	!
	5
x3: ret
sp: ret
eq: ret
ish: ret
lsl: ret
v0: ret
d0: ret
main:
	.code32
	.code64
	.byte #256
	.long x0
	.global x0
.odd:
	.byte 1
	ret
	.align 4
	tbz x0, 1, .away
	ret
	.zero 32768
.away:
	b.eq main
	tbnz x0, 1, main
	ldr x0, .odd
.rodata
	ret
.data
	.quad 1.5
