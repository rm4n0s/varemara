// The function that a handler of a signal returns to (signal_sys_linux.vare), for
// a program that is built without the C library and that has signals: the
// system call rt_sigreturn, which puts back the registers and the mask that the
// system saved when it called the handler. Only a program that reaches
// vr_sigreturn has this file in it.

.text

// vr_sigreturn() does not return to its caller: the kernel made the stack
// frame that it reads.
.global vr_sigreturn
vr_sigreturn:
	mov eax, 15                 // rt_sigreturn
	syscall
	ud2
