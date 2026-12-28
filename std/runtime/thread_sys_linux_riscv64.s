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
	add t0, a0, a1
	sd a0, [t0 - 16]
	sd a1, [t0 - 8]
	sd a2, [t0 - 32]
	addi a1, t0, -32
	// The thread shares the memory, the directory, the open files, the
	// handlers of signals and the process: CLONE_VM, CLONE_FS, CLONE_FILES,
	// CLONE_SIGHAND, CLONE_THREAD and CLONE_SYSVSEM.
	li a0, 0x50f00
	li a2, 0
	li a3, 0
	li a4, 0
	li a7, 220                  // clone
	ecall
	beqz a0, .thread
	ret

.thread:
	li s0, 0
	li ra, 0
	ld a1, [sp]
	addi sp, sp, -80            // a zero Context, as in _start
	sd zero, [sp]
	sd zero, [sp + 8]
	sd zero, [sp + 16]
	sd zero, [sp + 24]
	sd zero, [sp + 32]
	sd zero, [sp + 40]
	sd zero, [sp + 48]
	sd zero, [sp + 56]
	sd zero, [sp + 64]
	sd zero, [sp + 72]
	mv a0, sp
	call runtime_threadMain
	// From here on there is no stack: the thread gives it back and ends.
	ld a0, [sp + 96]
	ld a1, [sp + 104]
	li a7, 215                  // munmap
	ecall
	li a0, 0
	li a7, 93                   // exit
	ecall
	unimp
