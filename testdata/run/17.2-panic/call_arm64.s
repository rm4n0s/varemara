// call(f unsafe.Pointer)
.global call
call:
	stp x29, x30, [sp, -16]!
	mov x29, sp
	blr x0
	ldp x29, x30, [sp], 16
	ret
