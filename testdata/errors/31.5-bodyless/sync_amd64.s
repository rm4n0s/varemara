// The function that the runtime asks for, without a word on its stack.

.text

.global vr_os_mutex_unlock
vr_os_mutex_unlock:
	mov dword [rdi], 0
	ret
