// call(f unsafe.Pointer)
.global call
call:
	addi sp, sp, -16
	sd ra, [sp + 8]
	jalr a0
	ld ra, [sp + 8]
	addi sp, sp, 16
	ret
