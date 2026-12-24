.text
.global count_lost
count_lost: // () int
	push rbp
	mov rbp, rsp
	push rbx
	push r12
	push r13
	push r14
	push r15
	sub rsp, 8
	mov ebx, 103
	mov r12d, 112
	mov r13d, 113
	mov r14d, 114
	mov r15d, 115
	call call_through_reflect
	xor eax, eax
	cmp rbx, 103
	je .rbx
	inc eax
.rbx:
	cmp r12, 112
	je .r12
	inc eax
.r12:
	cmp r13, 113
	je .r13
	inc eax
.r13:
	cmp r14, 114
	je .r14
	inc eax
.r14:
	cmp r15, 115
	je .r15
	inc eax
.r15:
	add rsp, 8
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbx
	pop rbp
	ret
