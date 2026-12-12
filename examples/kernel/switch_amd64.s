// The change from one thread to another. A thread that does not run has the
// registers that a function must keep on its stack, below them the address
// that it goes on at, and sched.vare has the address of the stack's end.

// switchTo(from *uintptr, to uintptr) stores the end of this thread's stack in
// *from and goes on with the thread whose stack ends at to. It returns when
// somebody switches back.
.global switchTo
switchTo:
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15
	mov [rdi], rsp
	mov rsp, rsi
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret

// firstRun is where a thread starts that has not run yet. startTask left the
// function in rbx and what it is called with in r12.
.global firstRun
firstRun:
	mov rdi, r12
	call rbx
	ud2 // the function ends the thread and does not return
