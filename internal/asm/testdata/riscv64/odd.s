// Labels that stand at no multiple of 4, which a jump cannot reach.
main:
	j .a
	beqz a0, .a
	jal .a
	la a0, .a
	.byte 1
.a:	.byte 1
	.align 4
.b:
	j .a
	bnez a0, .a
	la a1, .a
	call .a
