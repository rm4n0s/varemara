// vr_windows_call5(a, b, c, d, e, fn) calls the function of Windows at fn with the
// arguments a to e: they are where fn expects them, so it is entered with a jump, and
// it returns to the caller of this one. fn is the sixth argument, on the stack above
// the return address, the room for four arguments and the fifth.
.global vr_windows_call5
vr_windows_call5:
	mov rax, qword [rsp + 48]
	jmp rax
