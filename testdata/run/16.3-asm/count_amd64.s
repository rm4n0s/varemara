// count_calls(by int64) int64 adds by to a variable of this file, and returns
// what it was before.
.data
calls:
	.quad 100

.text
.global count_calls
count_calls:
	mov rax, qword [rel calls]
	add qword [rel calls], rdi
	ret
