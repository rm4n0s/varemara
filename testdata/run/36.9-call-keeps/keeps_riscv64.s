.text
.global count_lost
count_lost: // () int
	addi sp, sp, -112
	sd ra, [sp + 104]
	sd s0, [sp + 96]
	sd s1, [sp + 0]
	sd s2, [sp + 8]
	sd s3, [sp + 16]
	sd s4, [sp + 24]
	sd s5, [sp + 32]
	sd s6, [sp + 40]
	sd s7, [sp + 48]
	sd s8, [sp + 56]
	sd s9, [sp + 64]
	sd s10, [sp + 72]
	sd s11, [sp + 80]
	addi s0, sp, 112
	li s1, 101
	li s2, 102
	li s3, 103
	li s4, 104
	li s5, 105
	li s6, 106
	li s7, 107
	li s8, 108
	li s9, 109
	li s10, 110
	li s11, 111
	call call_through_reflect
	li a0, 0
	addi t0, s1, -101
	snez t0, t0
	add a0, a0, t0
	addi t0, s2, -102
	snez t0, t0
	add a0, a0, t0
	addi t0, s3, -103
	snez t0, t0
	add a0, a0, t0
	addi t0, s4, -104
	snez t0, t0
	add a0, a0, t0
	addi t0, s5, -105
	snez t0, t0
	add a0, a0, t0
	addi t0, s6, -106
	snez t0, t0
	add a0, a0, t0
	addi t0, s7, -107
	snez t0, t0
	add a0, a0, t0
	addi t0, s8, -108
	snez t0, t0
	add a0, a0, t0
	addi t0, s9, -109
	snez t0, t0
	add a0, a0, t0
	addi t0, s10, -110
	snez t0, t0
	add a0, a0, t0
	addi t0, s11, -111
	snez t0, t0
	add a0, a0, t0
	ld s1, [sp + 0]
	ld s2, [sp + 8]
	ld s3, [sp + 16]
	ld s4, [sp + 24]
	ld s5, [sp + 32]
	ld s6, [sp + 40]
	ld s7, [sp + 48]
	ld s8, [sp + 56]
	ld s9, [sp + 64]
	ld s10, [sp + 72]
	ld s11, [sp + 80]
	ld s0, [sp + 96]
	ld ra, [sp + 104]
	addi sp, sp, 112
	ret
