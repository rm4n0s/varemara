.text

// wide_add(ah, al, bh, bl uint64, high *uint64) uint64
.global wide_add
wide_add:
	add a1, a1, a3
	sltu t0, a1, a3             // the sum is smaller than a part of it: it was too large
	add a0, a0, a2
	add a0, a0, t0
	sd a0, [a4]
	mv a0, a1
	ret

// wide_mul(a, b uint64, high *uint64) uint64
.global wide_mul
wide_mul:
	mulhu t0, a0, a1
	sd t0, [a2]
	mul a0, a0, a1
	ret

// wide_hypot(x, y float64) float64
.global wide_hypot
wide_hypot:
	fmul.d fa0, fa0, fa0
	fmul.d fa1, fa1, fa1
	fadd.d fa0, fa0, fa1
	fsqrt.d fa0, fa0
	ret

// wide_sum(p *int32, n int64) int64: a loop, with a call of a function that
// only this file knows.
.global wide_sum
wide_sum:
	addi sp, sp, -16
	sd ra, [sp + 8]
	mv t1, a0
	li a0, 0
.next:
	call load
	add a0, a0, t0
	addi a1, a1, -1
	bnez a1, .next
	ld ra, [sp + 8]
	addi sp, sp, 16
	ret

// load reads the number at t1 into t0, and moves t1 to the next.
load:
	lw t0, [t1]
	addi t1, t1, 4
	ret
