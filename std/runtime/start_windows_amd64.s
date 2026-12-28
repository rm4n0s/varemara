// The entry of a program for Windows that the compiler writes itself, without the
// start code of a C compiler (SPEC §16.6).

.text

// The system starts a program here, as if it called a function. rbp is 0, which ends
// the chain of frames for a debugger.
.global vr_windows_start
vr_windows_start:
	xor ebp, ebp
	and rsp, -16

	// A zero Context (SPEC §21) on the stack: ten words, which keep the
	// alignment.
	mov ecx, 10
.zero:
	push 0
	dec ecx
	jne .zero

	// No argument: the runtime asks the system for them (env_libc_windows.vare).
	mov rcx, rsp
	xor edx, edx
	xor r8d, r8d
	sub rsp, 32                 // the room of the function that is called
	call runtime_rt0
	ud2                         // it does not return

// The view that the address sanitizer has of the memory (SPEC §27.4,
// poison_libc.vare): these functions are written in C where a C compiler makes the
// program. Here is no sanitizer, so they do nothing, and the last one says so.
.global vr_asan_poison
vr_asan_poison:
.global vr_asan_unpoison
vr_asan_unpoison:
.global vr_asan_install
vr_asan_install:
	ret

.global vr_asan_active
vr_asan_active:
	xor eax, eax
	ret
