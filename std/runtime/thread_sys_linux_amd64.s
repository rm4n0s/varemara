// The start of a thread (os_sys_linux.vare). Only a program that starts threads
// has this file in it.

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
	// From here on there is no stack: the thread gives it back and ends.
	mov rdi, qword [rsp + 88]
	mov rsi, qword [rsp + 96]
	mov eax, 11                 // munmap
	syscall
	xor edi, edi
	mov eax, 60                 // exit
	syscall
	ud2
