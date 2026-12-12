// call(f unsafe.Pointer)
.global call
call:
	push rbp
	mov rbp, rsp
	call rdi
	pop rbp
	ret
