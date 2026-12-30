// guard_protect(p unsafe.Pointer, n uintptr, prot int32) int is mprotect of
// Linux, the system call 10.
.text
.global guard_protect
guard_protect:
	mov eax, 10
	syscall
	ret
