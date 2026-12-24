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
	// From here on there is no stack: the thread gives it back and ends.
	ldp x0, x1, [sp, 96]
	mov w8, 215                 // munmap
	svc 0
	mov w0, 0
	mov w8, 93                  // exit
	svc 0
	udf 0
