// Jumping back (jump.vare) on Windows, whose functions keep other registers for
// their callers than those of Unix: rdi, rsi and xmm6 to xmm15 besides rbx, rbp and
// r12 to r15. The arguments come in rcx and edx.

// vr_jump_save(buf *JumpBuf) int32 stores the registers that a function
// keeps for its caller, the stack and the address that it returns to, and
// returns 0.
.global vr_jump_save
vr_jump_save:
	mov qword [rcx], rbx
	mov qword [rcx + 8], rbp
	mov qword [rcx + 16], r12
	mov qword [rcx + 24], r13
	mov qword [rcx + 32], r14
	mov qword [rcx + 40], r15
	mov qword [rcx + 48], rdi
	mov qword [rcx + 56], rsi
	lea rax, [rsp + 8]          // the stack after the return
	mov qword [rcx + 64], rax
	mov rax, qword [rsp]
	mov qword [rcx + 72], rax
	movups [rcx + 80], xmm6
	movups [rcx + 96], xmm7
	movups [rcx + 112], xmm8
	movups [rcx + 128], xmm9
	movups [rcx + 144], xmm10
	movups [rcx + 160], xmm11
	movups [rcx + 176], xmm12
	movups [rcx + 192], xmm13
	movups [rcx + 208], xmm14
	movups [rcx + 224], xmm15
	xor eax, eax
	ret

// vr_jump(buf *JumpBuf, value int32) returns value from the vr_jump_save
// that filled buf.
.global vr_jump
vr_jump:
	mov eax, edx
	mov rbx, qword [rcx]
	mov rbp, qword [rcx + 8]
	mov r12, qword [rcx + 16]
	mov r13, qword [rcx + 24]
	mov r14, qword [rcx + 32]
	mov r15, qword [rcx + 40]
	mov rdi, qword [rcx + 48]
	mov rsi, qword [rcx + 56]
	movups xmm6, [rcx + 80]
	movups xmm7, [rcx + 96]
	movups xmm8, [rcx + 112]
	movups xmm9, [rcx + 128]
	movups xmm10, [rcx + 144]
	movups xmm11, [rcx + 160]
	movups xmm12, [rcx + 176]
	movups xmm13, [rcx + 192]
	movups xmm14, [rcx + 208]
	movups xmm15, [rcx + 224]
	mov rsp, qword [rcx + 64]
	jmp qword [rcx + 72]
