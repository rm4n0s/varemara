// Labels that stand at no multiple of 4, which a jump cannot reach.
main:
	b .a
	b.eq .a
	cbz x0, .a
	tbz x0, 1, .a
	ldr x1, .a
	adr x1, .a
	adr x1, .b
	.byte 1
.a:	.byte 1
	.align 4
.b:
	b .a
	bl .a
	ldr w1, .a
	adr x1, .a
