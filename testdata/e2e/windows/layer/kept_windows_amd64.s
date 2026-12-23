// kept(buf *JumpBuf) int32 gives every register that a function of Windows keeps for its
// caller a value of its own, notes where it stands, changes them all, and jumps back. It
// returns how many of them have another value then: 0 to 18.
.global kept
kept:
	push rbx
	push rbp
	push rdi
	push rsi
	push r12
	push r13
	push r14
	push r15
	sub rsp, 248 // 32 for the functions that are called, xmm6 to xmm15, buf, and 16 to compare with
	movups [rsp + 32], xmm6
	movups [rsp + 48], xmm7
	movups [rsp + 64], xmm8
	movups [rsp + 80], xmm9
	movups [rsp + 96], xmm10
	movups [rsp + 112], xmm11
	movups [rsp + 128], xmm12
	movups [rsp + 144], xmm13
	movups [rsp + 160], xmm14
	movups [rsp + 176], xmm15
	mov qword [rsp + 192], rcx
	lea rax, [rel values]
	movups xmm6, [rax + 0]
	movups xmm7, [rax + 16]
	movups xmm8, [rax + 32]
	movups xmm9, [rax + 48]
	movups xmm10, [rax + 64]
	movups xmm11, [rax + 80]
	movups xmm12, [rax + 96]
	movups xmm13, [rax + 112]
	movups xmm14, [rax + 128]
	movups xmm15, [rax + 144]
	mov rbx, qword [rax + 160]
	mov rbp, qword [rax + 168]
	mov rdi, qword [rax + 176]
	mov rsi, qword [rax + 184]
	mov r12, qword [rax + 192]
	mov r13, qword [rax + 200]
	mov r14, qword [rax + 208]
	mov r15, qword [rax + 216]
	call vr_jump_save
	test eax, eax
	jne .back
	xorps xmm6, xmm6
	xorps xmm7, xmm7
	xorps xmm8, xmm8
	xorps xmm9, xmm9
	xorps xmm10, xmm10
	xorps xmm11, xmm11
	xorps xmm12, xmm12
	xorps xmm13, xmm13
	xorps xmm14, xmm14
	xorps xmm15, xmm15
	xor ebx, ebx
	xor ebp, ebp
	xor edi, edi
	xor esi, esi
	xor r12d, r12d
	xor r13d, r13d
	xor r14d, r14d
	xor r15d, r15d
	mov rcx, qword [rsp + 192]
	mov edx, 1
	call vr_jump
.back:
	xor eax, eax
	lea rcx, [rel values]
	cmp rbx, qword [rcx + 160]
	je .g0
	inc eax
.g0:
	cmp rbp, qword [rcx + 168]
	je .g1
	inc eax
.g1:
	cmp rdi, qword [rcx + 176]
	je .g2
	inc eax
.g2:
	cmp rsi, qword [rcx + 184]
	je .g3
	inc eax
.g3:
	cmp r12, qword [rcx + 192]
	je .g4
	inc eax
.g4:
	cmp r13, qword [rcx + 200]
	je .g5
	inc eax
.g5:
	cmp r14, qword [rcx + 208]
	je .g6
	inc eax
.g6:
	cmp r15, qword [rcx + 216]
	je .g7
	inc eax
.g7:
	movups [rsp + 208], xmm6
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 0]
	jne .w0
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 8]
	je .x0
.w0:
	inc eax
.x0:
	movups [rsp + 208], xmm7
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 16]
	jne .w1
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 24]
	je .x1
.w1:
	inc eax
.x1:
	movups [rsp + 208], xmm8
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 32]
	jne .w2
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 40]
	je .x2
.w2:
	inc eax
.x2:
	movups [rsp + 208], xmm9
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 48]
	jne .w3
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 56]
	je .x3
.w3:
	inc eax
.x3:
	movups [rsp + 208], xmm10
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 64]
	jne .w4
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 72]
	je .x4
.w4:
	inc eax
.x4:
	movups [rsp + 208], xmm11
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 80]
	jne .w5
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 88]
	je .x5
.w5:
	inc eax
.x5:
	movups [rsp + 208], xmm12
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 96]
	jne .w6
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 104]
	je .x6
.w6:
	inc eax
.x6:
	movups [rsp + 208], xmm13
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 112]
	jne .w7
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 120]
	je .x7
.w7:
	inc eax
.x7:
	movups [rsp + 208], xmm14
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 128]
	jne .w8
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 136]
	je .x8
.w8:
	inc eax
.x8:
	movups [rsp + 208], xmm15
	mov rdx, qword [rsp + 208]
	cmp rdx, qword [rcx + 144]
	jne .w9
	mov rdx, qword [rsp + 216]
	cmp rdx, qword [rcx + 152]
	je .x9
.w9:
	inc eax
.x9:
	movups xmm6, [rsp + 32]
	movups xmm7, [rsp + 48]
	movups xmm8, [rsp + 64]
	movups xmm9, [rsp + 80]
	movups xmm10, [rsp + 96]
	movups xmm11, [rsp + 112]
	movups xmm12, [rsp + 128]
	movups xmm13, [rsp + 144]
	movups xmm14, [rsp + 160]
	movups xmm15, [rsp + 176]
	add rsp, 248
	pop r15
	pop r14
	pop r13
	pop r12
	pop rsi
	pop rdi
	pop rbp
	pop rbx
	ret

.rodata
.align 16
values:
	.quad 0x1000200030004
	.quad 0x2000400060008
	.quad 0x300060009000c
	.quad 0x40008000c0010
	.quad 0x5000a000f0014
	.quad 0x6000c00120018
	.quad 0x7000e0015001c
	.quad 0x8001000180020
	.quad 0x90012001b0024
	.quad 0xa0014001e0028
	.quad 0xb00160021002c
	.quad 0xc001800240030
	.quad 0xd001a00270034
	.quad 0xe001c002a0038
	.quad 0xf001e002d003c
	.quad 0x10002000300040
	.quad 0x11002200330044
	.quad 0x12002400360048
	.quad 0x1300260039004c
	.quad 0x140028003c0050
	.quad 0x15002a003f0054
	.quad 0x16002c00420058
	.quad 0x17002e0045005c
	.quad 0x18003000480060
	.quad 0x190032004b0064
	.quad 0x1a0034004e0068
	.quad 0x1b00360051006c
	.quad 0x1c003800540070
