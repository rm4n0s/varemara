// A system call with six arguments. The function is declared in Varemara as
//
//	//vare:extern raw_syscall6
//	func rawSyscall6(n, a1, a2, a3, a4, a5, a6 uintptr) uintptr
//
// and gets its arguments by the C convention: n in rdi, a1 to a5 in rsi, rdx,
// rcx, r8 and r9, and a6 on the stack above the return address. The kernel
// wants n in rax and the others in rdi, rsi, rdx, r10, r8 and r9.

.text
.global raw_syscall6
.align 16
raw_syscall6:
	mov rax, rdi
	mov rdi, rsi
	mov rsi, rdx
	mov rdx, rcx
	mov r10, r8
	mov r8, r9
	mov r9, [rsp + 8]
	syscall
	ret // rax is the result, or minus the number of the error
