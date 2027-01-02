// Copyright 2014-2016 The OpenSSL Project Authors. All Rights Reserved.
// Copyright (c) 2014, Intel Corporation. All Rights Reserved.
// Copyright (c) 2015 CloudFlare, Inc.
// SPDX-License-Identifier: Apache-2.0
//
// Originally written by Shay Gueron and Vlad Krasnov.
// Adapted from AWS-LC 5.16.0, p256-x86_64-asm.S, ord_mul_montx and
// ord_sqr_montx. See third_party/aws-lc/LICENSE. Translated to Varemara
// assembly for System V. Feature checks are in the Varemara callers.
// Use plain ret and movq in place of the prefixed equivalents.
// These operations use the group order, distinct from the field prime.

.rodata
.align 32
vr_p256_order:
	.quad 0xf3b9cac2fc632551, 0xbce6faada7179e84, 0xffffffffffffffff, 0xffffffff00000000
	.quad 0xccd1c8aaee00bc4f

.text

// rdi = out, rsi = x, rdx = y
.align 32
.global vr_p256_order_mul
vr_p256_order_mul:
	push rbp
	push rbx
	push r12
	push r13
	push r14
	push r15
	mov rbx, rdx
	mov rdx, qword [rdx]
	mov r9, qword [rsi]
	mov r10, qword [rsi + 8]
	mov r11, qword [rsi + 16]
	mov r12, qword [rsi + 24]
	lea rsi, [rsi - 128]
	lea r14, [rel vr_p256_order - 128]
	mov r15, qword [rel vr_p256_order + 32]
	mulx r9, r8, r9
	mulx r10, rcx, r10
	mulx r11, rbp, r11
	add r9, rcx
	mulx r12, rcx, r12
	mov rdx, r8
	mulx rax, rdx, r15
	adc r10, rbp
	adc r11, rcx
	adc r12, 0x0
	xor r13, r13
	mulx rbp, rcx, qword [r14 + 128]
	adcx r8, rcx
	adox r9, rbp
	mulx rbp, rcx, qword [r14 + 136]
	adcx r9, rcx
	adox r10, rbp
	mulx rbp, rcx, qword [r14 + 144]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [r14 + 152]
	mov rdx, qword [rbx + 8]
	adcx r11, rcx
	adox r12, rbp
	adcx r12, r8
	adox r13, r8
	adc r13, 0x0
	mulx rbp, rcx, qword [rsi + 128]
	adcx r9, rcx
	adox r10, rbp
	mulx rbp, rcx, qword [rsi + 136]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [rsi + 144]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [rsi + 152]
	mov rdx, r9
	mulx rax, rdx, r15
	adcx r12, rcx
	adox r13, rbp
	adcx r13, r8
	adox r8, r8
	adc r8, 0x0
	mulx rbp, rcx, qword [r14 + 128]
	adcx r9, rcx
	adox r10, rbp
	mulx rbp, rcx, qword [r14 + 136]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [r14 + 144]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [r14 + 152]
	mov rdx, qword [rbx + 16]
	adcx r12, rcx
	adox r13, rbp
	adcx r13, r9
	adox r8, r9
	adc r8, 0x0
	mulx rbp, rcx, qword [rsi + 128]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [rsi + 136]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [rsi + 144]
	adcx r12, rcx
	adox r13, rbp
	mulx rbp, rcx, qword [rsi + 152]
	mov rdx, r10
	mulx rax, rdx, r15
	adcx r13, rcx
	adox r8, rbp
	adcx r8, r9
	adox r9, r9
	adc r9, 0x0
	mulx rbp, rcx, qword [r14 + 128]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [r14 + 136]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [r14 + 144]
	adcx r12, rcx
	adox r13, rbp
	mulx rbp, rcx, qword [r14 + 152]
	mov rdx, qword [rbx + 24]
	adcx r13, rcx
	adox r8, rbp
	adcx r8, r10
	adox r9, r10
	adc r9, 0x0
	mulx rbp, rcx, qword [rsi + 128]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [rsi + 136]
	adcx r12, rcx
	adox r13, rbp
	mulx rbp, rcx, qword [rsi + 144]
	adcx r13, rcx
	adox r8, rbp
	mulx rbp, rcx, qword [rsi + 152]
	mov rdx, r11
	mulx rax, rdx, r15
	adcx r8, rcx
	adox r9, rbp
	adcx r9, r10
	adox r10, r10
	adc r10, 0x0
	mulx rbp, rcx, qword [r14 + 128]
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, qword [r14 + 136]
	adcx r12, rcx
	adox r13, rbp
	mulx rbp, rcx, qword [r14 + 144]
	adcx r13, rcx
	adox r8, rbp
	mulx rbp, rcx, qword [r14 + 152]
	lea r14, [r14 + 128]
	mov rbx, r12
	adcx r8, rcx
	adox r9, rbp
	mov rdx, r13
	adcx r9, r11
	adox r10, r11
	adc r10, 0x0
	mov rcx, r8
	sub r12, qword [r14]
	sbb r13, qword [r14 + 8]
	sbb r8, qword [r14 + 16]
	mov rbp, r9
	sbb r9, qword [r14 + 24]
	sbb r10, 0x0
	cmovb r12, rbx
	cmovb r13, rdx
	cmovb r8, rcx
	cmovb r9, rbp
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r8
	mov qword [rdi + 24], r9
	mov r15, qword [rsp]
	mov r14, qword [rsp + 8]
	mov r13, qword [rsp + 16]
	mov r12, qword [rsp + 24]
	mov rbx, qword [rsp + 32]
	mov rbp, qword [rsp + 40]
	lea rsp, [rsp + 48]
	ret

// rdi = out, rsi = x, rdx = positive repetition count
.align 32
.global vr_p256_order_sqr
vr_p256_order_sqr:
	push rbp
	push rbx
	push r12
	push r13
	push r14
	push r15
	mov rbx, rdx
	mov rdx, qword [rsi]
	mov r14, qword [rsi + 8]
	mov r15, qword [rsi + 16]
	mov r8, qword [rsi + 24]
	lea rsi, [rel vr_p256_order]
	jmp .loop
.align 32
.loop:
	mulx r10, r9, r14
	mulx r11, rcx, r15
	mov rax, rdx
	movq xmm1, r14
	mulx r12, rbp, r8
	mov rdx, r14
	add r10, rcx
	movq xmm2, r15
	adc r11, rbp
	adc r12, 0x0
	xor r13, r13
	mulx rbp, rcx, r15
	adcx r11, rcx
	adox r12, rbp
	mulx rbp, rcx, r8
	mov rdx, r15
	adcx r12, rcx
	adox r13, rbp
	adc r13, 0x0
	mulx r14, rcx, r8
	mov rdx, rax
	movq xmm3, r8
	xor r15, r15
	adcx r9, r9
	adox r13, rcx
	adcx r10, r10
	adox r14, r15
	mulx rbp, r8, rdx
	movq rdx, xmm1
	adcx r11, r11
	adox r9, rbp
	adcx r12, r12
	mulx rax, rcx, rdx
	movq rdx, xmm2
	adcx r13, r13
	adox r10, rcx
	adcx r14, r14
	mulx rbp, rcx, rdx
	movq rdx, xmm3
	adox r11, rax
	adcx r15, r15
	adox r12, rcx
	adox r13, rbp
	mulx rax, rcx, rdx
	adox r14, rcx
	adox r15, rax
	mov rdx, r8
	mulx rcx, rdx, qword [rsi + 32]
	xor rax, rax
	mulx rbp, rcx, qword [rsi]
	adcx r8, rcx
	adox r9, rbp
	mulx rbp, rcx, qword [rsi + 8]
	adcx r9, rcx
	adox r10, rbp
	mulx rbp, rcx, qword [rsi + 16]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [rsi + 24]
	adcx r11, rcx
	adox r8, rbp
	adcx r8, rax
	mov rdx, r9
	mulx rcx, rdx, qword [rsi + 32]
	mulx rbp, rcx, qword [rsi]
	adox r9, rcx
	adcx r10, rbp
	mulx rbp, rcx, qword [rsi + 8]
	adox r10, rcx
	adcx r11, rbp
	mulx rbp, rcx, qword [rsi + 16]
	adox r11, rcx
	adcx r8, rbp
	mulx rbp, rcx, qword [rsi + 24]
	adox r8, rcx
	adcx r9, rbp
	adox r9, rax
	mov rdx, r10
	mulx rcx, rdx, qword [rsi + 32]
	mulx rbp, rcx, qword [rsi]
	adcx r10, rcx
	adox r11, rbp
	mulx rbp, rcx, qword [rsi + 8]
	adcx r11, rcx
	adox r8, rbp
	mulx rbp, rcx, qword [rsi + 16]
	adcx r8, rcx
	adox r9, rbp
	mulx rbp, rcx, qword [rsi + 24]
	adcx r9, rcx
	adox r10, rbp
	adcx r10, rax
	mov rdx, r11
	mulx rcx, rdx, qword [rsi + 32]
	mulx rbp, rcx, qword [rsi]
	adox r11, rcx
	adcx r8, rbp
	mulx rbp, rcx, qword [rsi + 8]
	adox r8, rcx
	adcx r9, rbp
	mulx rbp, rcx, qword [rsi + 16]
	adox r9, rcx
	adcx r10, rbp
	mulx rbp, rcx, qword [rsi + 24]
	adox r10, rcx
	adcx r11, rbp
	adox r11, rax
	add r12, r8
	adc r9, r13
	mov rdx, r12
	adc r10, r14
	adc r11, r15
	mov r14, r9
	adc rax, 0x0
	sub r12, qword [rsi]
	mov r15, r10
	sbb r9, qword [rsi + 8]
	sbb r10, qword [rsi + 16]
	mov r8, r11
	sbb r11, qword [rsi + 24]
	sbb rax, 0x0
	cmovae rdx, r12
	cmovae r14, r9
	cmovae r15, r10
	cmovae r8, r11
	dec rbx
	jne .loop
	mov qword [rdi], rdx
	mov qword [rdi + 8], r14
	pxor xmm1, xmm1
	mov qword [rdi + 16], r15
	pxor xmm2, xmm2
	mov qword [rdi + 24], r8
	pxor xmm3, xmm3
	mov r15, qword [rsp]
	mov r14, qword [rsp + 8]
	mov r13, qword [rsp + 16]
	mov r12, qword [rsp + 24]
	mov rbx, qword [rsp + 32]
	mov rbp, qword [rsp + 40]
	lea rsp, [rsp + 48]
	ret
