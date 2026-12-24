// The start of a thread (os_sys_linux.vare), for a program that has signals
// (os/signal, step 41.6): thread_sys_linux_amd64.s with one more thing at the end.
// A signal that the system delivers to a thread is a frame that it writes on
// the stack of the thread, and the thread gives its stack back before it ends:
// a signal that came in between would write to memory that is not there, and
// the program would end with SIGSEGV. So the thread blocks every signal while
// its stack is still its own. A program without signals has
// thread_sys_linux_amd64.s, which does not (no handler of the program can run).

.text

// vr_thread_start(stack unsafe.Pointer, size uintptr, arg unsafe.Pointer) int
// starts a thread on the stack given, which calls threadMain(arg) with a zero
// context, gives the stack back to the system and ends. It returns what the
// system call clone does: the number of the thread, or an error number with
// its sign changed.
.global vr_thread_start
vr_thread_start:
	// What the thread must know waits at the upper end of its stack.
	lea rax, [rdi + rsi - 32]
	mov qword [rax], rdx
	mov qword [rax + 8], rdi
	mov qword [rax + 16], rsi
	mov rsi, rax
	// The thread shares the memory, the directory, the open files, the
	// handlers of signals and the process: CLONE_VM, CLONE_FS, CLONE_FILES,
	// CLONE_SIGHAND, CLONE_THREAD and CLONE_SYSVSEM.
	mov edi, 0x50f00
	xor edx, edx
	xor r10d, r10d
	xor r8d, r8d
	mov eax, 56                 // clone
	syscall
	test rax, rax
	je .thread
	ret

.thread:
	xor ebp, ebp
	mov rsi, qword [rsp]
	mov ecx, 10                 // a zero Context, as in _start
.zero:
	push 0
	dec ecx
	jne .zero
	mov rdi, rsp
	call runtime_threadMain
	// No signal from here on: its frame would be written on the stack that
	// goes next. rt_sigprocmask(SIG_BLOCK, all signals, nil, 8).
	push -1
	mov rsi, rsp
	xor edi, edi
	xor edx, edx
	mov r10d, 8
	mov eax, 14
	syscall
	pop rax
	// From here on there is no stack: the thread gives it back and ends.
	mov rdi, qword [rsp + 88]
	mov rsi, qword [rsp + 96]
	mov eax, 11                 // munmap
	syscall
	xor edi, edi
	mov eax, 60                 // exit
	syscall
	ud2
