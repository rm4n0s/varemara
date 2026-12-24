// count_calls(by int64) int64 adds by to a variable of this file, and returns
// what it was before.
.data
calls:
	.quad 100

.text
.global count_calls
count_calls:
	adrp x9, calls
	add x9, x9, :lo12:calls
	ldr x10, [x9]
	add x11, x10, x0
	str x11, [x9]
	mov x0, x10
	ret
