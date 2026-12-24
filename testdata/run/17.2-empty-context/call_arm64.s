// call(f unsafe.Pointer, n int32) int32
.global call
call:
	stp x29, x30, [sp, -16]!
	mov x29, sp
	mov x9, x0
	mov w0, w1
	blr x9
	ldp x29, x30, [sp], 16
	ret
