.text

// wide_add(ah, al, bh, bl uint64, high *uint64) uint64
.global wide_add
wide_add:
	adds x1, x1, x3
	adc x0, x0, x2
	str x0, [x4]
	mov x0, x1
	ret

// wide_mul(a, b uint64, high *uint64) uint64
.global wide_mul
wide_mul:
	umulh x9, x0, x1
	str x9, [x2]
	mul x0, x0, x1
	ret

// wide_hypot(x, y float64) float64
.global wide_hypot
wide_hypot:
	fmul d0, d0, d0
	fmul d1, d1, d1
	fadd d0, d0, d1
	fsqrt d0, d0
	ret

// wide_sum(p *int32, n int64) int64: a loop, with a call of a function that
// only this file knows.
.global wide_sum
wide_sum:
	mov x12, x30                // the call writes x30
	mov x9, x0
	mov x0, 0
.next:
	bl load
	add x0, x0, x10
	subs x1, x1, 1
	b.ne .next
	mov x30, x12
	ret

// load reads the number at x9 into x10, and moves x9 to the next.
load:
	ldrsw x10, [x9], 4
	ret
