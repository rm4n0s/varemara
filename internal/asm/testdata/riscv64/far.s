// Distances that the instructions do not reach.
near:
	beq a0, a1, .a
	.zero 4088
.a:	beq a0, a1, .b
	.zero 4092
.b:	beqz a0, .c
	.zero 4092
.c:	bnez a0, .b
	bnez a0, .b
	j .d
	.zero 1048568
.d:	j .e
	.zero 1048572
.e:	j .d
	j .d
	call near
	la a0, near
