// A system call with six arguments. The function is declared in Varemara as
//
//	//vare:extern raw_syscall6
//	func rawSyscall6(n, a1, a2, a3, a4, a5, a6 uintptr) uintptr
//
// and gets its arguments by the C convention: n in x0 and a1 to a6 in x1 to x6.
// The kernel wants n in x8 and the others in x0 to x5.

.text
.global raw_syscall6
.align 16
raw_syscall6:
	mov x8, x0
	mov x0, x1
	mov x1, x2
	mov x2, x3
	mov x3, x4
	mov x4, x5
	mov x5, x6
	svc 0
	ret // x0 is the result, or minus the number of the error
