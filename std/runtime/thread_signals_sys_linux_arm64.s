// The start of a thread (os_sys_linux.vare), for a program that has signals
// (os/signal, step 41.6): thread_sys_linux_arm64.s with one more thing at the end.
// A signal that the system delivers to a thread is a frame that it writes on
// the stack of the thread, and the thread gives its stack back before it ends:
// a signal that came in between would write to memory that is not there, and
// the program would end with SIGSEGV. So the thread blocks every signal while
// its stack is still its own. A program without signals has
// thread_sys_linux_arm64.s, which does not (no handler of the program can run).

.text

// vr_thread_start(stack unsafe.Pointer, size uintptr, arg unsafe.Pointer) int
// starts a thread on the stack given, which calls threadMain(arg) with a zero
// context, gives the stack back to the system and ends. It returns what the
// system call clone does: the number of the thread, or an error number with
// its sign changed.
.global vr_thread_start
vr_thread_start:
	// What the thread must know waits at the upper end of its stack.
	add x9, x0, x1
	stp x0, x1, [x9, -16]
	str x2, [x9, -32]!
	mov x1, x9
	// The thread shares the memory, the directory, the open files, the
	// handlers of signals and the process: CLONE_VM, CLONE_FS, CLONE_FILES,
	// CLONE_SIGHAND, CLONE_THREAD and CLONE_SYSVSEM.
	mov w0, 0x50000
	movk w0, 0x0f00
	mov x2, 0
	mov x3, 0
	mov x4, 0
	mov w8, 220                 // clone
	svc 0
	cbz x0, .thread
	ret

.thread:
	mov x29, 0
	mov x30, 0
	ldr x1, [sp]
	stp xzr, xzr, [sp, -80]!    // a zero Context, as in _start
	stp xzr, xzr, [sp, 16]
	stp xzr, xzr, [sp, 32]
	stp xzr, xzr, [sp, 48]
	stp xzr, xzr, [sp, 64]
	mov x0, sp
	bl runtime_threadMain
	// No signal from here on: its frame would be written on the stack that
	// goes next. rt_sigprocmask(SIG_BLOCK, all signals, nil, 8).
	mov x0, -1
	str x0, [sp, -16]!
	mov x1, sp
	mov w0, 0
	mov x2, 0
	mov x3, 8
	mov w8, 135
	svc 0
	// From here on there is no stack: the thread gives it back and ends.
	ldp x0, x1, [sp, 112]
	mov w8, 215                 // munmap
	svc 0
	mov w0, 0
	mov w8, 93                  // exit
	svc 0
	udf 0
