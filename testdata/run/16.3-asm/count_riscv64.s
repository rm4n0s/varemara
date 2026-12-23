// count_calls(by int64) int64 adds by to a variable of this file, and returns
// what it was before.
.data
	.align 8
calls:
	.quad 100

.text
.global count_calls
count_calls:
	mv t0, a0
	ld a0, [rel calls]
	add t0, t0, a0
	sd t0, [rel calls], t1
	ret
