// call(f unsafe.Pointer, n int32) int32
.global call
call:
	push rbp
	mov rbp, rsp
	mov rax, rdi
	mov edi, esi
	call rax
	pop rbp
	ret
