// Distances that the instructions do not reach.
near:
	tbz x0, 0, .a
	.zero 32764
.a:	tbz x0, 0, .b
	.zero 32768
.b:	tbz x0, 0, near
	b.eq .c
	.zero 1048576
.c:	cbz x0, .b
	b.ne near
	b near
	ldr x0, near
