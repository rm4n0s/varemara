// What the layer for Linux (os_sys_linux.vare) cannot say in Varemara: system
// calls, a jump back to a function that still runs, and the copying of
// memory with the widest registers that every x86-64 has. The functions
// follow the C calling convention of the system (SPEC §14.3).

.text

// vr_syscall(n, a, b, c, d, e, f uintptr) int makes the system call n. The
// kernel takes the arguments in other registers than a function does, and
// changes rcx and r11.
.global vr_syscall
vr_syscall:
	mov rax, rdi
	mov rdi, rsi
	mov rsi, rdx
	mov rdx, rcx
	mov r10, r8
	mov r8, r9
	mov r9, qword [rsp + 8]
	syscall
	ret

// vr_spawn(calls *SpawnCall, n uintptr) int starts a process that makes the n
// system calls one after the other, the last of which is execve, and returns
// its number, or an error number with its sign changed. Each is five words:
// the number of the call and four arguments. The row at calls is no call but
// room for the new process; the n calls stand behind it.
//
// The process shares the memory of the caller, whose thread waits until the
// other program runs or the process has ended (CLONE_VM and CLONE_VFORK, with
// SIGCHLD at its end). So it touches nothing but its registers and the list,
// and it needs no stack. A call that fails, other than a close, ends the
// process: the number of the call in the list becomes what the kernel
// returned, which is how the caller knows.
//
// The caller has blocked every signal. The process first gives each signal
// that has a handler its default action, since the handlers are the caller's
// code, with the caller's memory, and leaves the ones that are ignored: what
// clearSignalHandlers of Go's runtime does (runtime/signal_unix.go), with the
// question to the system for each signal that posix_spawn of the C libraries
// asks. A call of the list then gives it the mask that the caller had.
.global vr_spawn
vr_spawn:
	mov r8, rdi                 // registers that the kernel keeps
	mov r9, rsi
	mov edi, 0x4111
	xor esi, esi
	xor edx, edx
	xor r10d, r10d
	mov eax, 56                 // clone
	syscall
	test rax, rax
	je .child
	ret
.child:
	mov ebx, 1                  // the signals 1 to 64
.signal:
	mov edi, ebx
	xor esi, esi
	mov rdx, r8
	mov r10d, 8
	mov eax, 13                 // rt_sigaction: what is its action?
	syscall
	test rax, rax
	jne .other
	cmp qword [r8], 1           // 0 is the default action, 1 ignoring
	jbe .other
	mov qword [r8], 0
	mov qword [r8 + 8], 0
	mov edi, ebx
	mov rsi, r8
	xor edx, edx
	mov r10d, 8
	mov eax, 13                 // rt_sigaction: the default one
	syscall
.other:
	inc ebx
	cmp ebx, 64
	jbe .signal
	add r8, 40
.call:
	mov rax, qword [r8]
	mov rdi, qword [r8 + 8]
	mov rsi, qword [r8 + 16]
	mov rdx, qword [r8 + 24]
	mov r10, qword [r8 + 32]
	syscall
	cmp rax, -4096
	jbe .next
	cmp qword [r8], 3           // close: nothing was there
	je .next
	mov qword [r8], rax
	mov edi, 127
	mov eax, 231                // exit_group
	syscall
	ud2
.next:
	add r8, 40
	dec r9
	jne .call
	ud2

// vr_jump_save(buf *JumpBuf) int32 stores the registers that a function
// keeps for its caller, the stack and the address that it returns to, and
// returns 0.
.global vr_jump_save
vr_jump_save:
	mov qword [rdi], rbx
	mov qword [rdi + 8], rbp
	mov qword [rdi + 16], r12
	mov qword [rdi + 24], r13
	mov qword [rdi + 32], r14
	mov qword [rdi + 40], r15
	lea rax, [rsp + 8]          // the stack after the return
	mov qword [rdi + 48], rax
	mov rax, qword [rsp]
	mov qword [rdi + 56], rax
	xor eax, eax
	ret

// vr_jump(buf *JumpBuf, value int32) returns value from the vr_jump_save
// that filled buf.
.global vr_jump
vr_jump:
	mov eax, esi
	mov rbx, qword [rdi]
	mov rbp, qword [rdi + 8]
	mov r12, qword [rdi + 16]
	mov r13, qword [rdi + 24]
	mov r14, qword [rdi + 32]
	mov r15, qword [rdi + 40]
	mov rsp, qword [rdi + 48]
	jmp qword [rdi + 56]

// vr_memmove(dst, src unsafe.Pointer, n uintptr) copies n bytes, which may
// lie over each other. Up to 32 bytes are read before any is written, as two
// parts that may overlap. More are copied 16 at a time, from the end when dst
// lies behind the start of src, and the part that is left over was read
// before the rest could be written over it.
.global vr_memmove
vr_memmove:
	cmp rdx, 16
	jb .small
	cmp rdx, 32
	ja .large
	movups xmm0, [rsi]
	movups xmm1, [rsi + rdx - 16]
	movups [rdi], xmm0
	movups [rdi + rdx - 16], xmm1
	ret
.small:
	cmp edx, 8
	jae .eight
	cmp edx, 4
	jae .four
	cmp edx, 2
	jae .two
	test edx, edx
	je .done
	movzx eax, byte [rsi]
	mov byte [rdi], al
.done:
	ret
.two:
	movzx eax, word [rsi]
	movzx ecx, word [rsi + rdx - 2]
	mov word [rdi], ax
	mov word [rdi + rdx - 2], cx
	ret
.four:
	mov eax, dword [rsi]
	mov ecx, dword [rsi + rdx - 4]
	mov dword [rdi], eax
	mov dword [rdi + rdx - 4], ecx
	ret
.eight:
	mov rax, qword [rsi]
	mov rcx, qword [rsi + rdx - 8]
	mov qword [rdi], rax
	mov qword [rdi + rdx - 8], rcx
	ret

.large:
	mov rax, rdi
	sub rax, rsi
	je .done
	cmp rax, rdx
	jb .backward                // 0 < dst - src < n: from the end
	movups xmm1, [rsi + rdx - 16]
	lea r8, [rdi + rdx - 16]
	cmp rdx, 2048
	jae .repeat
.forward:
	movups xmm0, [rsi]
	movups [rdi], xmm0
	add rsi, 16
	add rdi, 16
	sub rdx, 16
	cmp rdx, 16
	ja .forward
	movups [r8], xmm1
	ret
// A long block: the processor copies it faster by itself, unless the two lie
// close together.
.repeat:
	neg rax                     // src - dst, or a large number
	cmp rax, 64
	jb .forward
	mov rcx, rdx
	rep movsb
	ret
.backward:
	movups xmm1, [rsi]
.back:
	movups xmm0, [rsi + rdx - 16]
	movups [rdi + rdx - 16], xmm0
	sub rdx, 16
	cmp rdx, 16
	ja .back
	movups [rdi], xmm1
	ret

// vr_memzero(p unsafe.Pointer, n uintptr) makes n bytes zero.
.global vr_memzero
vr_memzero:
	xorps xmm0, xmm0
	cmp rsi, 16
	jb .small
	cmp rsi, 1024
	jae .repeat
	lea rax, [rdi + rsi - 16]
.next:
	movups [rdi], xmm0
	add rdi, 16
	cmp rdi, rax
	jb .next
	movups [rax], xmm0
	ret
.repeat:
	mov rcx, rsi
	xor eax, eax
	rep stosb
	ret
.small:
	xor eax, eax
	cmp esi, 8
	jb .bytes
	mov qword [rdi], rax
	mov qword [rdi + rsi - 8], rax
	ret
.bytes:
	test esi, esi
	je .done
	mov byte [rdi + rsi - 1], al
	dec esi
	jmp .bytes
.done:
	ret

// vr_memcmp(a, b unsafe.Pointer, n uintptr) int compares bytes: a number
// below, equal to or above zero. From 16 bytes on they are compared a vector
// at a time, 64 bytes in a turn while there are so many, and the bits of the
// equal ones say where the first difference is. The bytes that are left are
// taken with the last 16. Below 16, eight are compared while they are the
// same; the first that differs is looked for one by one.
.global vr_memcmp
vr_memcmp:
	cmp rdx, 16
	jb .short
	xor ecx, ecx                // the place
	lea r8, [rdx - 16]          // the last place of 16 bytes
	cmp rdx, 64
	jb .sixteen
	lea r9, [rdx - 64]          // the last place of 64 bytes
.sixtyfour:
	movdqu xmm0, [rdi + rcx]
	movdqu xmm1, [rdi + rcx + 16]
	movdqu xmm2, [rdi + rcx + 32]
	movdqu xmm3, [rdi + rcx + 48]
	movdqu xmm4, [rsi + rcx]
	movdqu xmm5, [rsi + rcx + 16]
	movdqu xmm6, [rsi + rcx + 32]
	movdqu xmm7, [rsi + rcx + 48]
	pcmpeqb xmm0, xmm4
	pcmpeqb xmm1, xmm5
	pcmpeqb xmm2, xmm6
	pcmpeqb xmm3, xmm7
	pand xmm0, xmm1
	pand xmm2, xmm3
	pand xmm0, xmm2
	pmovmskb eax, xmm0
	cmp eax, 0xffff
	jne .sixteen                // one of these 64 differs
	add rcx, 64
	cmp rcx, r9
	jbe .sixtyfour
.sixteen:
	cmp rcx, r8
	ja .last
	movdqu xmm0, [rdi + rcx]
	movdqu xmm1, [rsi + rcx]
	pcmpeqb xmm0, xmm1
	pmovmskb eax, xmm0
	xor eax, 0xffff
	jne .differ
	add rcx, 16
	jmp .sixteen
.last:
	cmp rcx, rdx
	je .same
	mov rcx, r8
	movdqu xmm0, [rdi + rcx]
	movdqu xmm1, [rsi + rcx]
	pcmpeqb xmm0, xmm1
	pmovmskb eax, xmm0
	xor eax, 0xffff
	je .same
.differ:
	bsf eax, eax
	add rcx, rax
	movzx eax, byte [rdi + rcx]
	movzx edx, byte [rsi + rcx]
	sub rax, rdx
	ret
.short:
	cmp rdx, 8
	jb .bytes
	mov rax, qword [rdi]
	cmp rax, qword [rsi]
	jne .bytes
	add rdi, 8
	add rsi, 8
	sub rdx, 8
.bytes:
	test rdx, rdx
	je .same
	movzx eax, byte [rdi]
	movzx ecx, byte [rsi]
	sub rax, rcx
	jne .done
	inc rdi
	inc rsi
	dec rdx
	jmp .bytes
.same:
	xor eax, eax
.done:
	ret
