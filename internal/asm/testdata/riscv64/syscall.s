// A system call with six arguments. The function is declared in Varemara as
//
//	//vare:extern raw_syscall6
//	func rawSyscall6(n, a1, a2, a3, a4, a5, a6 uintptr) uintptr
//
// and gets its arguments by the C convention: n in a0 and the others in a1 to a6.
// The kernel wants n in a7 and the others in a0 to a5.

.text
.global raw_syscall6
.align 16
raw_syscall6:
	mv a7, a0
	mv a0, a1
	mv a1, a2
	mv a2, a3
	mv a3, a4
	mv a4, a5
	mv a5, a6
	ecall
	ret // a0 is the result, or minus the number of the error
