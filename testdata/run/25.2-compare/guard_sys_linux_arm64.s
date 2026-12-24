// guard_protect(p unsafe.Pointer, n uintptr, prot int32) int is mprotect of
// Linux, the system call 226.
.text
.global guard_protect
guard_protect:
	mov w8, 226
	svc 0
	ret
