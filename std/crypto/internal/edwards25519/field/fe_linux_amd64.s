// Copyright (c) 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Ported to Varemara from Go 1.27.3, src/crypto/internal/fips140/edwards25519/field/fe_amd64.s.

.text

// System V passes out, a and b in rdi, rsi and rdx. Preserve the
// callee-saved registers and keep out on the stack until all loads finish.
.global vr_field25519_mul
vr_field25519_mul:
	push rbx
	push r12
	push r13
	push r14
	push r15
	push rdi
	mov rcx, rsi
	mov rbx, rdx
	// r0 = a0×b0
	mov rax, qword [rcx]
	mul qword [rbx]
	mov rdi, rax
	mov rsi, rdx

	// r0 += 19×a1×b4
	mov rdx, qword [rcx + 8]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 32]
	add rdi, rax
	adc rsi, rdx

	// r0 += 19×a2×b3
	mov rdx, qword [rcx + 16]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 24]
	add rdi, rax
	adc rsi, rdx

	// r0 += 19×a3×b2
	mov rdx, qword [rcx + 24]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 16]
	add rdi, rax
	adc rsi, rdx

	// r0 += 19×a4×b1
	mov rdx, qword [rcx + 32]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 8]
	add rdi, rax
	adc rsi, rdx

	// r1 = a0×b1
	mov rax, qword [rcx]
	mul qword [rbx + 8]
	mov r9, rax
	mov r8, rdx

	// r1 += a1×b0
	mov rax, qword [rcx + 8]
	mul qword [rbx]
	add r9, rax
	adc r8, rdx

	// r1 += 19×a2×b4
	mov rdx, qword [rcx + 16]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 32]
	add r9, rax
	adc r8, rdx

	// r1 += 19×a3×b3
	mov rdx, qword [rcx + 24]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 24]
	add r9, rax
	adc r8, rdx

	// r1 += 19×a4×b2
	mov rdx, qword [rcx + 32]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 16]
	add r9, rax
	adc r8, rdx

	// r2 = a0×b2
	mov rax, qword [rcx]
	mul qword [rbx + 16]
	mov r11, rax
	mov r10, rdx

	// r2 += a1×b1
	mov rax, qword [rcx + 8]
	mul qword [rbx + 8]
	add r11, rax
	adc r10, rdx

	// r2 += a2×b0
	mov rax, qword [rcx + 16]
	mul qword [rbx]
	add r11, rax
	adc r10, rdx

	// r2 += 19×a3×b4
	mov rdx, qword [rcx + 24]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 32]
	add r11, rax
	adc r10, rdx

	// r2 += 19×a4×b3
	mov rdx, qword [rcx + 32]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 24]
	add r11, rax
	adc r10, rdx

	// r3 = a0×b3
	mov rax, qword [rcx]
	mul qword [rbx + 24]
	mov r13, rax
	mov r12, rdx

	// r3 += a1×b2
	mov rax, qword [rcx + 8]
	mul qword [rbx + 16]
	add r13, rax
	adc r12, rdx

	// r3 += a2×b1
	mov rax, qword [rcx + 16]
	mul qword [rbx + 8]
	add r13, rax
	adc r12, rdx

	// r3 += a3×b0
	mov rax, qword [rcx + 24]
	mul qword [rbx]
	add r13, rax
	adc r12, rdx

	// r3 += 19×a4×b4
	mov rdx, qword [rcx + 32]
	lea rax, [rdx + rdx*8]
	lea rax, [rdx + rax*2]
	mul qword [rbx + 32]
	add r13, rax
	adc r12, rdx

	// r4 = a0×b4
	mov rax, qword [rcx]
	mul qword [rbx + 32]
	mov r15, rax
	mov r14, rdx

	// r4 += a1×b3
	mov rax, qword [rcx + 8]
	mul qword [rbx + 24]
	add r15, rax
	adc r14, rdx

	// r4 += a2×b2
	mov rax, qword [rcx + 16]
	mul qword [rbx + 16]
	add r15, rax
	adc r14, rdx

	// r4 += a3×b1
	mov rax, qword [rcx + 24]
	mul qword [rbx + 8]
	add r15, rax
	adc r14, rdx

	// r4 += a4×b0
	mov rax, qword [rcx + 32]
	mul qword [rbx]
	add r15, rax
	adc r14, rdx

	// First reduction chain
	mov rax, 0x0007ffffffffffff
	// Expand each double shift into fixed shifts and an OR.
	shl rsi, 13
	mov rdx, rdi
	shr rdx, 51
	or rsi, rdx
	shl r8, 13
	mov rdx, r9
	shr rdx, 51
	or r8, rdx
	shl r10, 13
	mov rdx, r11
	shr rdx, 51
	or r10, rdx
	shl r12, 13
	mov rdx, r13
	shr rdx, 51
	or r12, rdx
	shl r14, 13
	mov rdx, r15
	shr rdx, 51
	or r14, rdx
	and rdi, rax
	imul r14, r14, 19
	add rdi, r14
	and r9, rax
	add r9, rsi
	and r11, rax
	add r11, r8
	and r13, rax
	add r13, r10
	and r15, rax
	add r15, r12

	// Second reduction chain (carryPropagate)
	mov rsi, rdi
	shr rsi, 51
	mov r8, r9
	shr r8, 51
	mov r10, r11
	shr r10, 51
	mov r12, r13
	shr r12, 51
	mov r14, r15
	shr r14, 51
	and rdi, rax
	imul r14, r14, 19
	add rdi, r14
	and r9, rax
	add r9, rsi
	and r11, rax
	add r11, r8
	and r13, rax
	add r13, r10
	and r15, rax
	add r15, r12

	// Store output
	pop rax
	mov qword [rax], rdi
	mov qword [rax + 8], r9
	mov qword [rax + 16], r11
	mov qword [rax + 24], r13
	mov qword [rax + 32], r15
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbx
	ret
