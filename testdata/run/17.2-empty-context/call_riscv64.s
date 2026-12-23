// call(f unsafe.Pointer, n int32) int32
.global call
call:
	addi sp, sp, -16
	sd ra, [sp + 8]
	mv t0, a0
	mv a0, a1
	jalr t0
	ld ra, [sp + 8]
	addi sp, sp, 16
	ret
