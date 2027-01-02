// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0 OR ISC OR MIT-0
//
// Adapted under ISC from AWS-LC 5.16.0, s2n-bignum,
// x86_att/p256/p256_scalarmulbase.S. See third_party/s2n-bignum/LICENSE.
// Expanded for System V and translated to Varemara assembly.
// Requires both BMI2 and ADX.
// Standard x86-64 ABI: RDI = res, RSI = scalar, RDX = blocksize, RCX = table

.text
.global vr_p256_scalarmulbase
vr_p256_scalarmulbase:
	endbr64

	push r15
	push r14
	push r13
	push r12
	push rbp
	push rbx
	sub rsp, 0x160

// Preserve the input arguments except the scalar, since that gets absorbed
// immediately. The "table" value subsequently gets shifted up each iteration
// of the loop, while "res" and "blocksize" are static throughout.
	mov qword [rsp + 288], rdi
	mov qword [rsp + 296], rdx
	mov qword [rsp + 304], rcx

// Load the digits of group order n_256 = [r15;r14;r13;r12]
	mov r12, 0xf3b9cac2fc632551
	mov r13, 0xbce6faada7179e84
	mov r14, -1
	mov r15, 0xffffffff00000000

// First, reduce the input scalar mod n_256, i.e. conditionally subtract n_256
// Store it to "rscalar" (reduced scalar)
	mov r8, qword [rsi]
	sub r8, r12
	mov r9, qword [rsi + 8]
	sbb r9, r13
	mov r10, qword [rsi + 16]
	sbb r10, r14
	mov r11, qword [rsi + 24]
	sbb r11, r15
	cmovb r8, qword [rsi]
	cmovb r9, qword [rsi + 8]
	cmovb r10, qword [rsi + 16]
	cmovb r11, qword [rsi + 24]
	mov qword [rsp], r8
	mov qword [rsp + 8], r9
	mov qword [rsp + 16], r10
	mov qword [rsp + 24], r11

// Initialize the accumulator to all zeros and the "carry flag" cf to 0
	xor eax, eax
	mov qword [rsp + 32], rax
	mov qword [rsp + 40], rax
	mov qword [rsp + 48], rax
	mov qword [rsp + 56], rax
	mov qword [rsp + 64], rax
	mov qword [rsp + 72], rax
	mov qword [rsp + 80], rax
	mov qword [rsp + 88], rax
	mov qword [rsp + 96], rax
	mov qword [rsp + 104], rax
	mov qword [rsp + 112], rax
	mov qword [rsp + 120], rax
	mov qword [rsp + 328], rax

// Main loop over {i >= 0 | blocksize * i <= 256}. Note the non-strict
// inequality, to allow top carry for any choices of blocksize.
	mov qword [rsp + 312], rax
.loop:

// The next raw bitfield is bf = bitfield(blocksize * i,blocksize) + cf,
// adding in the deferred carry cf. We then shift the whole scalar right
// by blocksize so we can keep picking bitfield(0,blocksize).
	mov r8, qword [rsp]
	mov r9, qword [rsp + 8]
	mov r10, qword [rsp + 16]
	mov r11, qword [rsp + 24]
	mov rcx, qword [rsp + 296]
	mov eax, 0x1
	shl rax, cl
	dec rax
	and rax, r8
	shrd r8, r9, cl
	shrd r9, r10, cl
	shrd r10, r11, cl
	shr r11, cl
	add rax, qword [rsp + 328]
	mov qword [rsp + 320], rax
	mov qword [rsp], r8
	mov qword [rsp + 8], r9
	mov qword [rsp + 16], r10
	mov qword [rsp + 24], r11

// Now if bf <= B we just select entry j, unnegated and set cf = 0.
// If bf > B we set j = 2 * B - bf and negate the j'th entry, setting cf = 1.
// In either case we ultimately add bf, in the latter case with deferred
// carry as 2 * B - (2 * B - bf) = bf.
	mov eax, 0x1
	mov rcx, qword [rsp + 296]
	shl rax, cl
	mov rbx, rax
	shr rax, 1
	sub rbx, qword [rsp + 320]
	cmp rax, qword [rsp + 320]
	cmovae rbx, qword [rsp + 320]
	sbb rax, rax
	mov qword [rsp + 336], rbx
	neg rax
	mov qword [rsp + 328], rax

// Load table entry j - 1 for nonzero j in constant-time style.
	mov rcx, qword [rsp + 296]
	dec rcx
	mov esi, 0x1
	shl rsi, cl
	mov r12, qword [rsp + 336]
	mov rbp, qword [rsp + 304]
.tabloop:
	sub r12, 0x1
	cmove rax, qword [rbp + 0]
	cmove rbx, qword [rbp + 8]
	cmove rcx, qword [rbp + 16]
	cmove rdx, qword [rbp + 24]
	cmove r8, qword [rbp + 32]
	cmove r9, qword [rbp + 40]
	cmove r10, qword [rbp + 48]
	cmove r11, qword [rbp + 56]
	add rbp, 0x40
	dec rsi
	jne .tabloop
	mov qword [rsp + 304], rbp

// Before storing back, optionally negate the y coordinate of the table entry
	xor r14d, r14d
	lea r12, [r14 - 1]
	mov r15, 0xffffffff
	mov r13, r15
	neg r15
	sub r12, r8
	sbb r13, r9
	sbb r14, r10
	sbb r15, r11
	mov qword [rsp + 224], rax
	mov qword [rsp + 232], rbx
	mov qword [rsp + 240], rcx
	mov qword [rsp + 248], rdx
	mov rax, qword [rsp + 328]
	test rax, rax
	cmovne r8, r12
	cmovne r9, r13
	cmovne r10, r14
	cmovne r11, r15
	mov qword [rsp + 256], r8
	mov qword [rsp + 264], r9
	mov qword [rsp + 272], r10
	mov qword [rsp + 280], r11

// Add the adjusted table point to the accumulator
	lea rdi, [rsp + 128]
	lea rsi, [rsp + 32]
	lea rdx, [rsp + 224]
	call .local_p256_montjmixadd

// However, only commit that update to the accumulator if j is nonzero,
// because the mixed addition function does not handle this case directly,
// and in any case we didn't choose the table entry appropriately.
	mov rax, qword [rsp + 336]
	test rax, rax
	mov rax, qword [rsp + 32]
	cmovne rax, qword [rsp + 128]
	mov qword [rsp + 32], rax
	mov rax, qword [rsp + 40]
	cmovne rax, qword [rsp + 136]
	mov qword [rsp + 40], rax
	mov rax, qword [rsp + 48]
	cmovne rax, qword [rsp + 144]
	mov qword [rsp + 48], rax
	mov rax, qword [rsp + 56]
	cmovne rax, qword [rsp + 152]
	mov qword [rsp + 56], rax
	mov rax, qword [rsp + 64]
	cmovne rax, qword [rsp + 160]
	mov qword [rsp + 64], rax
	mov rax, qword [rsp + 72]
	cmovne rax, qword [rsp + 168]
	mov qword [rsp + 72], rax
	mov rax, qword [rsp + 80]
	cmovne rax, qword [rsp + 176]
	mov qword [rsp + 80], rax
	mov rax, qword [rsp + 88]
	cmovne rax, qword [rsp + 184]
	mov qword [rsp + 88], rax
	mov rax, qword [rsp + 96]
	cmovne rax, qword [rsp + 192]
	mov qword [rsp + 96], rax
	mov rax, qword [rsp + 104]
	cmovne rax, qword [rsp + 200]
	mov qword [rsp + 104], rax
	mov rax, qword [rsp + 112]
	cmovne rax, qword [rsp + 208]
	mov qword [rsp + 112], rax
	mov rax, qword [rsp + 120]
	cmovne rax, qword [rsp + 216]
	mov qword [rsp + 120], rax

// Loop while blocksize * i <= 256
	mov rax, qword [rsp + 312]
	inc rax
	mov qword [rsp + 312], rax
	imul rax, qword [rsp + 296]
	cmp rax, 0x101
	jb .loop

// That's the end of the main loop, and we just need to translate
// back from the Jacobian representation to affine. First of all,
// let z2 = 1/z^2 and z3 = 1/z^3, both without Montgomery form
	lea rdi, [rsp + 128]
	lea rsi, [rsp + 96]
	call .local_montsqr_p256
	lea rdi, [rsp + 160]
	lea rsi, [rsp + 96]
	lea rdx, [rsp + 128]
	call .local_montmul_p256
	lea rdi, [rsp + 128]
	lea rsi, [rsp + 160]
	call .local_demont_p256
	lea rdi, [rsp + 160]
	lea rsi, [rsp + 128]
	call .local_inv_p256
	lea rdi, [rsp + 128]
	lea rsi, [rsp + 96]
	lea rdx, [rsp + 160]
	call .local_montmul_p256

// Convert back from Jacobian (X, Y, Z) |-> (X/Z^2, Y/Z^3)
	mov rdi, qword [rsp + 288]
	lea rsi, [rsp + 32]
	lea rdx, [rsp + 128]
	mov rbx, rdi
	call .local_montmul_p256
	lea rdi, [rbx + 32]
	lea rsi, [rsp + 64]
	lea rdx, [rsp + 160]
	call .local_montmul_p256

// Restore stack and registers and return
	add rsp, 0x160
	pop rbx
	pop rbp
	pop r12
	pop r13
	pop r14
	pop r15
	ret

// Local copies of subroutines, complete clones at the moment
.local_demont_p256:
	push rbx
	mov r8, qword [rsi]
	mov r9, qword [rsi + 8]
	mov r10, qword [rsi + 16]
	mov r11, qword [rsi + 24]
	xor rbx, rbx
	xor rsi, rsi
	mov rdx, 0x100000000
	mulx rcx, rax, r8
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r9
	adcx r10, rax
	adox r11, rcx
	mov rdx, 0xffffffff00000001
	mulx rcx, rax, r8
	adcx r11, rax
	adox rbx, rcx
	mulx rcx, rax, r9
	adcx rbx, rax
	adox rsi, rcx
	mov r8d, 0x0
	adcx rsi, r8
	xor r9, r9
	mov rdx, 0x100000000
	mulx rcx, rax, r10
	adcx r11, rax
	adox rbx, rcx
	mulx rcx, rax, r11
	adcx rbx, rax
	adox rsi, rcx
	mov rdx, 0xffffffff00000001
	mulx rcx, rax, r10
	adcx rsi, rax
	adox r8, rcx
	mulx rcx, rax, r11
	adcx r8, rax
	adox r9, rcx
	mov r10d, 0x0
	adcx r9, r10
	mov qword [rdi], rbx
	mov qword [rdi + 8], rsi
	mov qword [rdi + 16], r8
	mov qword [rdi + 24], r9
	pop rbx
	ret
.local_inv_p256:
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15
	sub rsp, 0xf0
	mov qword [rsp + 224], rdi
	xor ecx, ecx
	mov edx, 0xffffffff
	mov rbx, rdx
	lea rax, [rcx - 1]
	neg rdx
	mov qword [rsp], rax
	mov qword [rsp + 8], rbx
	mov qword [rsp + 16], rcx
	mov qword [rsp + 24], rdx
	mov qword [rsp + 32], rcx
	mov r8, qword [rsi]
	mov r9, qword [rsi + 8]
	mov r10, qword [rsi + 16]
	mov r11, qword [rsi + 24]
	lea rax, [rcx + 1]
	add rax, r8
	lea rbx, [rdx - 1]
	adc rbx, r9
	not rcx
	adc rcx, r10
	not rdx
	adc rdx, r11
	cmovae rax, r8
	cmovae rbx, r9
	cmovae rcx, r10
	cmovae rdx, r11
	mov qword [rsp + 40], rax
	mov qword [rsp + 48], rbx
	mov qword [rsp + 56], rcx
	mov qword [rsp + 64], rdx
	xor eax, eax
	mov qword [rsp + 72], rax
	xor eax, eax
	mov qword [rsp + 80], rax
	mov qword [rsp + 88], rax
	mov qword [rsp + 96], rax
	mov qword [rsp + 104], rax
	mov rcx, 0x4000000000000
	mov qword [rsp + 120], rcx
	mov qword [rsp + 128], rax
	mov qword [rsp + 136], rax
	mov qword [rsp + 144], rax
	mov qword [rsp + 176], 0xa
	mov qword [rsp + 184], 0x1
	jmp .inv_midloop
.inv_loop:
	mov r9, r8
	sar r9, 0x3f
	xor r8, r9
	sub r8, r9
	mov r11, r10
	sar r11, 0x3f
	xor r10, r11
	sub r10, r11
	mov r13, r12
	sar r13, 0x3f
	xor r12, r13
	sub r12, r13
	mov r15, r14
	sar r15, 0x3f
	xor r14, r15
	sub r14, r15
	mov rax, r8
	and rax, r9
	mov rdi, r10
	and rdi, r11
	add rdi, rax
	mov qword [rsp + 160], rdi
	mov rax, r12
	and rax, r13
	mov rsi, r14
	and rsi, r15
	add rsi, rax
	mov qword [rsp + 168], rsi
	xor ebx, ebx
	mov rax, qword [rsp]
	xor rax, r9
	mul r8
	add rdi, rax
	adc rbx, rdx
	mov rax, qword [rsp + 40]
	xor rax, r11
	mul r10
	add rdi, rax
	adc rbx, rdx
	xor ebp, ebp
	mov rax, qword [rsp]
	xor rax, r13
	mul r12
	add rsi, rax
	adc rbp, rdx
	mov rax, qword [rsp + 40]
	xor rax, r15
	mul r14
	add rsi, rax
	adc rbp, rdx
	xor ecx, ecx
	mov rax, qword [rsp + 8]
	xor rax, r9
	mul r8
	add rbx, rax
	adc rcx, rdx
	mov rax, qword [rsp + 48]
	xor rax, r11
	mul r10
	add rbx, rax
	adc rcx, rdx
	shrd rdi, rbx, 0x3b
	mov qword [rsp], rdi
	xor edi, edi
	mov rax, qword [rsp + 8]
	xor rax, r13
	mul r12
	add rbp, rax
	adc rdi, rdx
	mov rax, qword [rsp + 48]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rdi, rdx
	shrd rsi, rbp, 0x3b
	mov qword [rsp + 40], rsi
	xor esi, esi
	mov rax, qword [rsp + 16]
	xor rax, r9
	mul r8
	add rcx, rax
	adc rsi, rdx
	mov rax, qword [rsp + 56]
	xor rax, r11
	mul r10
	add rcx, rax
	adc rsi, rdx
	shrd rbx, rcx, 0x3b
	mov qword [rsp + 8], rbx
	xor ebx, ebx
	mov rax, qword [rsp + 16]
	xor rax, r13
	mul r12
	add rdi, rax
	adc rbx, rdx
	mov rax, qword [rsp + 56]
	xor rax, r15
	mul r14
	add rdi, rax
	adc rbx, rdx
	shrd rbp, rdi, 0x3b
	mov qword [rsp + 48], rbp
	mov rax, qword [rsp + 24]
	xor rax, r9
	mov rbp, qword [rsp + 32]
	xor rbp, r9
	and rbp, r8
	neg rbp
	mul r8
	add rsi, rax
	adc rbp, rdx
	mov rax, qword [rsp + 64]
	xor rax, r11
	mov rdx, qword [rsp + 72]
	xor rdx, r11
	and rdx, r10
	sub rbp, rdx
	mul r10
	add rsi, rax
	adc rbp, rdx
	shrd rcx, rsi, 0x3b
	mov qword [rsp + 16], rcx
	shrd rsi, rbp, 0x3b
	sar rbp, 0x3b
	mov rax, qword [rsp + 24]
	mov qword [rsp + 24], rsi
	mov rsi, qword [rsp + 32]
	mov qword [rsp + 32], rbp
	xor rax, r13
	xor rsi, r13
	and rsi, r12
	neg rsi
	mul r12
	add rbx, rax
	adc rsi, rdx
	mov rax, qword [rsp + 64]
	xor rax, r15
	mov rdx, qword [rsp + 72]
	xor rdx, r15
	and rdx, r14
	sub rsi, rdx
	mul r14
	add rbx, rax
	adc rsi, rdx
	shrd rdi, rbx, 0x3b
	mov qword [rsp + 56], rdi
	shrd rbx, rsi, 0x3b
	mov qword [rsp + 64], rbx
	sar rsi, 0x3b
	mov qword [rsp + 72], rsi
	mov rbx, qword [rsp + 160]
	mov rbp, qword [rsp + 168]
	xor ecx, ecx
	mov rax, qword [rsp + 80]
	xor rax, r9
	mul r8
	add rbx, rax
	adc rcx, rdx
	mov rax, qword [rsp + 120]
	xor rax, r11
	mul r10
	add rbx, rax
	adc rcx, rdx
	xor esi, esi
	mov rax, qword [rsp + 80]
	xor rax, r13
	mul r12
	mov qword [rsp + 80], rbx
	add rbp, rax
	adc rsi, rdx
	mov rax, qword [rsp + 120]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rsi, rdx
	mov qword [rsp + 120], rbp
	xor ebx, ebx
	mov rax, qword [rsp + 88]
	xor rax, r9
	mul r8
	add rcx, rax
	adc rbx, rdx
	mov rax, qword [rsp + 128]
	xor rax, r11
	mul r10
	add rcx, rax
	adc rbx, rdx
	xor ebp, ebp
	mov rax, qword [rsp + 88]
	xor rax, r13
	mul r12
	mov qword [rsp + 88], rcx
	add rsi, rax
	adc rbp, rdx
	mov rax, qword [rsp + 128]
	xor rax, r15
	mul r14
	add rsi, rax
	adc rbp, rdx
	mov qword [rsp + 128], rsi
	xor ecx, ecx
	mov rax, qword [rsp + 96]
	xor rax, r9
	mul r8
	add rbx, rax
	adc rcx, rdx
	mov rax, qword [rsp + 136]
	xor rax, r11
	mul r10
	add rbx, rax
	adc rcx, rdx
	xor esi, esi
	mov rax, qword [rsp + 96]
	xor rax, r13
	mul r12
	mov qword [rsp + 96], rbx
	add rbp, rax
	adc rsi, rdx
	mov rax, qword [rsp + 136]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rsi, rdx
	mov qword [rsp + 136], rbp
	mov rax, qword [rsp + 104]
	xor rax, r9
	mov rbx, r9
	and rbx, r8
	neg rbx
	mul r8
	add rcx, rax
	adc rbx, rdx
	mov rax, qword [rsp + 144]
	xor rax, r11
	mov rdx, r11
	and rdx, r10
	sub rbx, rdx
	mul r10
	add rcx, rax
	adc rdx, rbx
	mov rax, qword [rsp + 104]
	mov qword [rsp + 104], rcx
	mov qword [rsp + 112], rdx
	xor rax, r13
	mov rcx, r13
	and rcx, r12
	neg rcx
	mul r12
	add rsi, rax
	adc rcx, rdx
	mov rax, qword [rsp + 144]
	xor rax, r15
	mov rdx, r15
	and rdx, r14
	sub rcx, rdx
	mul r14
	add rsi, rax
	adc rdx, rcx
	mov qword [rsp + 144], rsi
	mov qword [rsp + 152], rdx
	mov r8, 0xe000000000000000
	add r8, qword [rsp + 80]
	mov r9, -1
	adc r9, qword [rsp + 88]
	mov r10, 0x1fffffff
	adc r10, qword [rsp + 96]
	mov r11, 0x2000000000000000
	adc r11, qword [rsp + 104]
	mov r12, 0x1fffffffe0000000
	adc r12, qword [rsp + 112]
	mov rbx, r8
	shl rbx, 0x20
	mov rax, 0xffffffff00000001
	mul r8
	shr r8, 0x20
	add r9, rbx
	adc r10, r8
	adc r11, rax
	adc r12, rdx
	sbb rax, rax
	mov ebx, 0xffffffff
	and rbx, rax
	mov rdx, 0xffffffff00000001
	and rdx, rax
	sub r9, rax
	mov qword [rsp + 80], r9
	sbb r10, rbx
	mov qword [rsp + 88], r10
	sbb r11, 0x0
	mov qword [rsp + 96], r11
	sbb r12, rdx
	mov qword [rsp + 104], r12
	mov r8, 0xe000000000000000
	add r8, qword [rsp + 120]
	mov r9, -1
	adc r9, qword [rsp + 128]
	mov r10, 0x1fffffff
	adc r10, qword [rsp + 136]
	mov r11, 0x2000000000000000
	adc r11, qword [rsp + 144]
	mov r12, 0x1fffffffe0000000
	adc r12, qword [rsp + 152]
	mov rbx, r8
	shl rbx, 0x20
	mov rax, 0xffffffff00000001
	mul r8
	shr r8, 0x20
	add r9, rbx
	adc r10, r8
	adc r11, rax
	adc r12, rdx
	sbb rax, rax
	mov ebx, 0xffffffff
	and rbx, rax
	mov rdx, 0xffffffff00000001
	and rdx, rax
	sub r9, rax
	mov qword [rsp + 120], r9
	sbb r10, rbx
	mov qword [rsp + 128], r10
	sbb r11, 0x0
	mov qword [rsp + 136], r11
	sbb r12, rdx
	mov qword [rsp + 144], r12
.inv_midloop:
	mov rsi, qword [rsp + 184]
	mov rdx, qword [rsp]
	mov rcx, qword [rsp + 40]
	mov rbx, rdx
	and rbx, 0xfffff
	mov rax, 0xfffffe0000000000
	or rbx, rax
	and rcx, 0xfffff
	mov rax, 0xc000000000000000
	or rcx, rax
	mov rax, -2
	xor ebp, ebp
	mov edx, 0x2
	mov rdi, rbx
	mov r8, rax
	test rsi, rsi
	cmovs r8, rbp
	test rcx, 0x1
	cmove r8, rbp
	cmove rdi, rbp
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	sar rcx, 1
	mov eax, 0x100000
	lea rdx, [rbx+rax*1]
	lea rdi, [rcx+rax*1]
	shl rdx, 0x16
	shl rdi, 0x16
	sar rdx, 0x2b
	sar rdi, 0x2b
	mov rax, 0x20000100000
	lea rbx, [rbx+rax*1]
	lea rcx, [rcx+rax*1]
	sar rbx, 0x2a
	sar rcx, 0x2a
	mov qword [rsp + 192], rdx
	mov qword [rsp + 200], rbx
	mov qword [rsp + 208], rdi
	mov qword [rsp + 216], rcx
	mov r12, qword [rsp]
	imul rdi, r12
	imul r12, rdx
	mov r13, qword [rsp + 40]
	imul rbx, r13
	imul r13, rcx
	add r12, rbx
	add r13, rdi
	sar r12, 0x14
	sar r13, 0x14
	mov rbx, r12
	and rbx, 0xfffff
	mov rax, 0xfffffe0000000000
	or rbx, rax
	mov rcx, r13
	and rcx, 0xfffff
	mov rax, 0xc000000000000000
	or rcx, rax
	mov rax, -2
	mov edx, 0x2
	mov rdi, rbx
	mov r8, rax
	test rsi, rsi
	cmovs r8, rbp
	test rcx, 0x1
	cmove r8, rbp
	cmove rdi, rbp
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	sar rcx, 1
	mov eax, 0x100000
	lea r8, [rbx+rax*1]
	lea r10, [rcx+rax*1]
	shl r8, 0x16
	shl r10, 0x16
	sar r8, 0x2b
	sar r10, 0x2b
	mov rax, 0x20000100000
	lea r15, [rbx+rax*1]
	lea r11, [rcx+rax*1]
	sar r15, 0x2a
	sar r11, 0x2a
	mov rbx, r13
	mov rcx, r12
	imul r12, r8
	imul rbx, r15
	add r12, rbx
	imul r13, r11
	imul rcx, r10
	add r13, rcx
	sar r12, 0x14
	sar r13, 0x14
	mov rbx, r12
	and rbx, 0xfffff
	mov rax, 0xfffffe0000000000
	or rbx, rax
	mov rcx, r13
	and rcx, 0xfffff
	mov rax, 0xc000000000000000
	or rcx, rax
	mov rax, qword [rsp + 192]
	imul rax, r8
	mov rdx, qword [rsp + 208]
	imul rdx, r15
	imul r8, qword [rsp + 200]
	imul r15, qword [rsp + 216]
	add r15, r8
	lea r9, [rax+rdx*1]
	mov rax, qword [rsp + 192]
	imul rax, r10
	mov rdx, qword [rsp + 208]
	imul rdx, r11
	imul r10, qword [rsp + 200]
	imul r11, qword [rsp + 216]
	add r11, r10
	lea r13, [rax+rdx*1]
	mov rax, -2
	mov edx, 0x2
	mov rdi, rbx
	mov r8, rax
	test rsi, rsi
	cmovs r8, rbp
	test rcx, 0x1
	cmove r8, rbp
	cmove rdi, rbp
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	cmovs r8, rbp
	mov rdi, rbx
	test rcx, rdx
	cmove r8, rbp
	cmove rdi, rbp
	sar rcx, 1
	xor rdi, r8
	xor rsi, r8
	bt r8, 0x3f
	cmovb rbx, rcx
	mov r8, rax
	sub rsi, rax
	lea rcx, [rcx+rdi*1]
	sar rcx, 1
	mov eax, 0x100000
	lea r8, [rbx+rax*1]
	lea r12, [rcx+rax*1]
	shl r8, 0x15
	shl r12, 0x15
	sar r8, 0x2b
	sar r12, 0x2b
	mov rax, 0x20000100000
	lea r10, [rbx+rax*1]
	lea r14, [rcx+rax*1]
	sar r10, 0x2b
	sar r14, 0x2b
	mov rax, r9
	imul rax, r8
	mov rdx, r13
	imul rdx, r10
	imul r8, r15
	imul r10, r11
	add r10, r8
	lea r8, [rax+rdx*1]
	mov rax, r9
	imul rax, r12
	mov rdx, r13
	imul rdx, r14
	imul r12, r15
	imul r14, r11
	add r14, r12
	lea r12, [rax+rdx*1]
	mov qword [rsp + 184], rsi
	dec qword [rsp + 176]
	jne .inv_loop
	mov rax, qword [rsp]
	mov rcx, qword [rsp + 40]
	imul rax, r8
	imul rcx, r10
	add rax, rcx
	sar rax, 0x3f
	mov r9, r8
	sar r9, 0x3f
	xor r8, r9
	sub r8, r9
	xor r9, rax
	mov r11, r10
	sar r11, 0x3f
	xor r10, r11
	sub r10, r11
	xor r11, rax
	mov r13, r12
	sar r13, 0x3f
	xor r12, r13
	sub r12, r13
	xor r13, rax
	mov r15, r14
	sar r15, 0x3f
	xor r14, r15
	sub r14, r15
	xor r15, rax
	mov rax, r8
	and rax, r9
	mov r12, r10
	and r12, r11
	add r12, rax
	xor r13d, r13d
	mov rax, qword [rsp + 80]
	xor rax, r9
	mul r8
	add r12, rax
	adc r13, rdx
	mov rax, qword [rsp + 120]
	xor rax, r11
	mul r10
	add r12, rax
	adc r13, rdx
	xor r14d, r14d
	mov rax, qword [rsp + 88]
	xor rax, r9
	mul r8
	add r13, rax
	adc r14, rdx
	mov rax, qword [rsp + 128]
	xor rax, r11
	mul r10
	add r13, rax
	adc r14, rdx
	xor r15d, r15d
	mov rax, qword [rsp + 96]
	xor rax, r9
	mul r8
	add r14, rax
	adc r15, rdx
	mov rax, qword [rsp + 136]
	xor rax, r11
	mul r10
	add r14, rax
	adc r15, rdx
	mov rax, qword [rsp + 104]
	xor rax, r9
	and r9, r8
	neg r9
	mul r8
	add r15, rax
	adc r9, rdx
	mov rax, qword [rsp + 144]
	xor rax, r11
	mov rdx, r11
	and rdx, r10
	sub r9, rdx
	mul r10
	add r15, rax
	adc r9, rdx
	mov qword [rsp + 80], r12
	mov qword [rsp + 88], r13
	mov qword [rsp + 96], r14
	mov qword [rsp + 104], r15
	mov qword [rsp + 112], r9
	mov r8, 0xe000000000000000
	add r8, qword [rsp + 80]
	mov r9, -1
	adc r9, qword [rsp + 88]
	mov r10, 0x1fffffff
	adc r10, qword [rsp + 96]
	mov r11, 0x2000000000000000
	adc r11, qword [rsp + 104]
	mov r12, 0x1fffffffe0000000
	adc r12, qword [rsp + 112]
	mov rbx, r8
	shl rbx, 0x20
	mov rax, 0xffffffff00000001
	mul r8
	shr r8, 0x20
	add r9, rbx
	adc r10, r8
	adc r11, rax
	adc r12, rdx
	sbb rax, rax
	mov ebx, 0xffffffff
	and rbx, rax
	mov rdx, 0xffffffff00000001
	and rdx, rax
	sub r9, rax
	mov qword [rsp + 80], r9
	sbb r10, rbx
	mov qword [rsp + 88], r10
	sbb r11, 0x0
	mov qword [rsp + 96], r11
	sbb r12, rdx
	mov qword [rsp + 104], r12
	mov r8, qword [rsp + 80]
	mov r9, qword [rsp + 88]
	mov r10, qword [rsp + 96]
	mov r11, qword [rsp + 104]
	mov eax, 0x1
	mov ebx, 0xffffffff
	lea rcx, [rax - 2]
	lea rdx, [rbx - 1]
	not rbx
	add rax, r8
	adc rbx, r9
	adc rcx, r10
	adc rdx, r11
	cmovae rax, r8
	cmovae rbx, r9
	cmovae rcx, r10
	cmovae rdx, r11
	mov rdi, qword [rsp + 224]
	mov qword [rdi], rax
	mov qword [rdi + 8], rbx
	mov qword [rdi + 16], rcx
	mov qword [rdi + 24], rdx
	add rsp, 0xf0
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret
.local_montmul_p256:
	push rbx
	push r12
	push r13
	push r14
	push r15
	mov rcx, rdx
	xor r13d, r13d
	mov rdx, qword [rcx]
	mulx r9, r8, qword [rsi]
	mulx r10, rbx, qword [rsi + 8]
	adc r9, rbx
	mulx r11, rbx, qword [rsi + 16]
	adc r10, rbx
	mulx r12, rbx, qword [rsi + 24]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rcx + 8]
	xor r14d, r14d
	mulx rbx, rax, qword [rsi]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsi + 8]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 16]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 24]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rcx + 16]
	xor r8d, r8d
	mulx rbx, rax, qword [rsi]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 8]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 16]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsi + 24]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rcx + 24]
	xor r9d, r9d
	mulx rbx, rax, qword [rsi]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 8]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsi + 16]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsi + 24]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r14
	mov qword [rdi + 24], r15
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbx
	ret
.local_montsqr_p256:
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15
	mov rdx, qword [rsi]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsi + 8]
	mulx r12, r11, qword [rsi + 24]
	mov rdx, qword [rsi + 16]
	mulx r14, r13, qword [rsi + 24]
	xor ebp, ebp
	mulx rbx, rax, qword [rsi]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 8]
	adcx r11, rax
	adox r12, rbx
	mov rdx, qword [rsi + 24]
	mulx rbx, rax, qword [rsi + 8]
	adcx r12, rax
	adox r13, rbx
	adcx r13, rbp
	adox r14, rbp
	adc r14, rbp
	xor ebp, ebp
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsi + 8]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsi + 16]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsi + 24]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbp
	adox r15, rbp
	xor ebp, ebp
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, rbp
	mov r9d, ebp
	adox r9, rbp
	adcx r9, rbp
	add r14, r9
	adc r15, rbp
	mov r8d, ebp
	adc r8, rbp
	xor ebp, ebp
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, rbp
	adox r8, rbp
	adc r8, rbp
	mov ecx, 0x1
	add rcx, r12
	lea rdx, [rdx - 1]
	adc rdx, r13
	lea rbp, [rbp - 1]
	mov rax, rbp
	adc rbp, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, rbp
	cmovb r15, r11
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r14
	mov qword [rdi + 24], r15
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret
.local_p256_montjmixadd:
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15
	sub rsp, 0xc0
	mov rbp, rdx
	mov rdx, qword [rsi + 64]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsi + 72]
	mulx r12, r11, qword [rsi + 88]
	mov rdx, qword [rsi + 80]
	mulx r14, r13, qword [rsi + 88]
	xor ecx, ecx
	mulx rbx, rax, qword [rsi + 64]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 72]
	adcx r11, rax
	adox r12, rbx
	mov rdx, qword [rsi + 88]
	mulx rbx, rax, qword [rsi + 72]
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	adox r14, rcx
	adc r14, rcx
	xor ecx, ecx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsi + 72]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsi + 80]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsi + 88]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rcx
	adox r15, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	mov r9d, ecx
	adox r9, rcx
	adcx r9, rcx
	add r14, r9
	adc r15, rcx
	mov r8d, ecx
	adc r8, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, rcx
	adox r8, rcx
	adc r8, rcx
	mov r8d, 0x1
	lea rdx, [rdx - 1]
	lea rax, [rcx - 1]
	mov r11d, 0xfffffffe
	cmove r8, rcx
	cmove rdx, rcx
	cmove rax, rcx
	cmove r11, rcx
	add r12, r8
	adc r13, rdx
	adc r14, rax
	adc r15, r11
	mov qword [rsp], r12
	mov qword [rsp + 8], r13
	mov qword [rsp + 16], r14
	mov qword [rsp + 24], r15
	xor r13d, r13d
	mov rdx, qword [rbp + 32]
	mulx r9, r8, qword [rsi + 64]
	mulx r10, rbx, qword [rsi + 72]
	adc r9, rbx
	mulx r11, rbx, qword [rsi + 80]
	adc r10, rbx
	mulx r12, rbx, qword [rsi + 88]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rbp + 40]
	xor r14d, r14d
	mulx rbx, rax, qword [rsi + 64]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsi + 72]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 80]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 88]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rbp + 48]
	xor r8d, r8d
	mulx rbx, rax, qword [rsi + 64]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsi + 72]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 80]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsi + 88]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rbp + 56]
	xor r9d, r9d
	mulx rbx, rax, qword [rsi + 64]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsi + 72]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsi + 80]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsi + 88]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 32], r12
	mov qword [rsp + 40], r13
	mov qword [rsp + 48], r14
	mov qword [rsp + 56], r15
	xor r13d, r13d
	mov rdx, qword [rbp + 0]
	mulx r9, r8, qword [rsp]
	mulx r10, rbx, qword [rsp + 8]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 16]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 24]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rbp + 8]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 24]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rbp + 16]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 24]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rbp + 24]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 24]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 64], r12
	mov qword [rsp + 72], r13
	mov qword [rsp + 80], r14
	mov qword [rsp + 88], r15
	xor r13d, r13d
	mov rdx, qword [rsp + 32]
	mulx r9, r8, qword [rsp]
	mulx r10, rbx, qword [rsp + 8]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 16]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 24]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsp + 40]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 24]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsp + 48]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 24]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsp + 56]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 8]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 16]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 24]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 32], r12
	mov qword [rsp + 40], r13
	mov qword [rsp + 48], r14
	mov qword [rsp + 56], r15
	mov rax, qword [rsp + 64]
	sub rax, qword [rsi]
	mov rcx, qword [rsp + 72]
	sbb rcx, qword [rsi + 8]
	mov r8, qword [rsp + 80]
	sbb r8, qword [rsi + 16]
	mov r9, qword [rsp + 88]
	sbb r9, qword [rsi + 24]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp + 160], rax
	adc rcx, r10
	mov qword [rsp + 168], rcx
	adc r8, 0x0
	mov qword [rsp + 176], r8
	adc r9, rdx
	mov qword [rsp + 184], r9
	mov rax, qword [rsp + 32]
	sub rax, qword [rsi + 32]
	mov rcx, qword [rsp + 40]
	sbb rcx, qword [rsi + 40]
	mov r8, qword [rsp + 48]
	sbb r8, qword [rsi + 48]
	mov r9, qword [rsp + 56]
	sbb r9, qword [rsi + 56]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp + 32], rax
	adc rcx, r10
	mov qword [rsp + 40], rcx
	adc r8, 0x0
	mov qword [rsp + 48], r8
	adc r9, rdx
	mov qword [rsp + 56], r9
	mov rdx, qword [rsp + 160]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 168]
	mulx r12, r11, qword [rsp + 184]
	mov rdx, qword [rsp + 176]
	mulx r14, r13, qword [rsp + 184]
	xor ecx, ecx
	mulx rbx, rax, qword [rsp + 160]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 168]
	adcx r11, rax
	adox r12, rbx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 168]
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	adox r14, rcx
	adc r14, rcx
	xor ecx, ecx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 168]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 176]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 184]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rcx
	adox r15, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	mov r9d, ecx
	adox r9, rcx
	adcx r9, rcx
	add r14, r9
	adc r15, rcx
	mov r8d, ecx
	adc r8, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, rcx
	adox r8, rcx
	adc r8, rcx
	mov r8d, 0x1
	lea rdx, [rdx - 1]
	lea rax, [rcx - 1]
	mov r11d, 0xfffffffe
	cmove r8, rcx
	cmove rdx, rcx
	cmove rax, rcx
	cmove r11, rcx
	add r12, r8
	adc r13, rdx
	adc r14, rax
	adc r15, r11
	mov qword [rsp + 96], r12
	mov qword [rsp + 104], r13
	mov qword [rsp + 112], r14
	mov qword [rsp + 120], r15
	mov rdx, qword [rsp + 32]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 40]
	mulx r12, r11, qword [rsp + 56]
	mov rdx, qword [rsp + 48]
	mulx r14, r13, qword [rsp + 56]
	xor ecx, ecx
	mulx rbx, rax, qword [rsp + 32]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 40]
	adcx r11, rax
	adox r12, rbx
	mov rdx, qword [rsp + 56]
	mulx rbx, rax, qword [rsp + 40]
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	adox r14, rcx
	adc r14, rcx
	xor ecx, ecx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 40]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 48]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 56]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rcx
	adox r15, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, rcx
	mov r9d, ecx
	adox r9, rcx
	adcx r9, rcx
	add r14, r9
	adc r15, rcx
	mov r8d, ecx
	adc r8, rcx
	xor ecx, ecx
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	mov rdx, 0xffffffff00000001
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, rcx
	adox r8, rcx
	adc r8, rcx
	mov ebx, 0x1
	add rbx, r12
	lea rdx, [rdx - 1]
	adc rdx, r13
	lea rcx, [rcx - 1]
	mov rax, rcx
	adc rcx, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rbx
	cmovb r13, rdx
	cmovb r14, rcx
	cmovb r15, r11
	mov qword [rsp], r12
	mov qword [rsp + 8], r13
	mov qword [rsp + 16], r14
	mov qword [rsp + 24], r15
	xor r13d, r13d
	mov rdx, qword [rsi]
	mulx r9, r8, qword [rsp + 96]
	mulx r10, rbx, qword [rsp + 104]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 112]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 120]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsi + 8]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp + 96]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 120]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsi + 16]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 120]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsi + 24]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp + 96]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 120]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 128], r12
	mov qword [rsp + 136], r13
	mov qword [rsp + 144], r14
	mov qword [rsp + 152], r15
	xor r13d, r13d
	mov rdx, qword [rsp + 64]
	mulx r9, r8, qword [rsp + 96]
	mulx r10, rbx, qword [rsp + 104]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 112]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 120]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsp + 72]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp + 96]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 120]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsp + 80]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 120]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsp + 88]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp + 96]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 120]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 64], r12
	mov qword [rsp + 72], r13
	mov qword [rsp + 80], r14
	mov qword [rsp + 88], r15
	mov rax, qword [rsp]
	sub rax, qword [rsp + 128]
	mov rcx, qword [rsp + 8]
	sbb rcx, qword [rsp + 136]
	mov r8, qword [rsp + 16]
	sbb r8, qword [rsp + 144]
	mov r9, qword [rsp + 24]
	sbb r9, qword [rsp + 152]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp], rax
	adc rcx, r10
	mov qword [rsp + 8], rcx
	adc r8, 0x0
	mov qword [rsp + 16], r8
	adc r9, rdx
	mov qword [rsp + 24], r9
	mov rax, qword [rsp + 64]
	sub rax, qword [rsp + 128]
	mov rcx, qword [rsp + 72]
	sbb rcx, qword [rsp + 136]
	mov r8, qword [rsp + 80]
	sbb r8, qword [rsp + 144]
	mov r9, qword [rsp + 88]
	sbb r9, qword [rsp + 152]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp + 96], rax
	adc rcx, r10
	mov qword [rsp + 104], rcx
	adc r8, 0x0
	mov qword [rsp + 112], r8
	adc r9, rdx
	mov qword [rsp + 120], r9
	xor r13d, r13d
	mov rdx, qword [rsi + 64]
	mulx r9, r8, qword [rsp + 160]
	mulx r10, rbx, qword [rsp + 168]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 176]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 184]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsi + 72]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp + 160]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 168]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 176]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 184]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsi + 80]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp + 160]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 168]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 176]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 184]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsi + 88]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp + 160]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 168]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 176]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 184]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 160], r12
	mov qword [rsp + 168], r13
	mov qword [rsp + 176], r14
	mov qword [rsp + 184], r15
	mov rax, qword [rsp]
	sub rax, qword [rsp + 64]
	mov rcx, qword [rsp + 8]
	sbb rcx, qword [rsp + 72]
	mov r8, qword [rsp + 16]
	sbb r8, qword [rsp + 80]
	mov r9, qword [rsp + 24]
	sbb r9, qword [rsp + 88]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp], rax
	adc rcx, r10
	mov qword [rsp + 8], rcx
	adc r8, 0x0
	mov qword [rsp + 16], r8
	adc r9, rdx
	mov qword [rsp + 24], r9
	mov rax, qword [rsp + 128]
	sub rax, qword [rsp]
	mov rcx, qword [rsp + 136]
	sbb rcx, qword [rsp + 8]
	mov r8, qword [rsp + 144]
	sbb r8, qword [rsp + 16]
	mov r9, qword [rsp + 152]
	sbb r9, qword [rsp + 24]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp + 128], rax
	adc rcx, r10
	mov qword [rsp + 136], rcx
	adc r8, 0x0
	mov qword [rsp + 144], r8
	adc r9, rdx
	mov qword [rsp + 152], r9
	xor r13d, r13d
	mov rdx, qword [rsi + 32]
	mulx r9, r8, qword [rsp + 96]
	mulx r10, rbx, qword [rsp + 104]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 112]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 120]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsi + 40]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp + 96]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 120]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsi + 48]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 120]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsi + 56]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp + 96]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 120]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 96], r12
	mov qword [rsp + 104], r13
	mov qword [rsp + 112], r14
	mov qword [rsp + 120], r15
	xor r13d, r13d
	mov rdx, qword [rsp + 128]
	mulx r9, r8, qword [rsp + 32]
	mulx r10, rbx, qword [rsp + 40]
	adc r9, rbx
	mulx r11, rbx, qword [rsp + 48]
	adc r10, rbx
	mulx r12, rbx, qword [rsp + 56]
	adc r11, rbx
	adc r12, r13
	mov rdx, qword [rsp + 136]
	xor r14d, r14d
	mulx rbx, rax, qword [rsp + 32]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 40]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 48]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 56]
	adcx r12, rax
	adox r13, rbx
	adc r13, r14
	xor r15d, r15d
	mov rdx, 0x100000000
	mulx rbx, rax, r8
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r9
	adcx r10, rax
	adox r11, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r8
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r9
	adcx r12, rax
	adox r13, rbx
	adcx r13, r15
	adox r14, r15
	adc r14, r15
	mov rdx, qword [rsp + 144]
	xor r8d, r8d
	mulx rbx, rax, qword [rsp + 32]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 40]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 48]
	adcx r12, rax
	adox r13, rbx
	adox r14, r8
	mulx rbx, rax, qword [rsp + 56]
	adc r13, rax
	adc r14, rbx
	adc r15, r8
	mov rdx, qword [rsp + 152]
	xor r9d, r9d
	mulx rbx, rax, qword [rsp + 32]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 40]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 48]
	adcx r13, rax
	adox r14, rbx
	adox r15, r9
	mulx rbx, rax, qword [rsp + 56]
	adc r14, rax
	adc r15, rbx
	adc r8, r9
	xor r9d, r9d
	mov rdx, 0x100000000
	mulx rbx, rax, r10
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, r11
	adcx r12, rax
	adox r13, rbx
	not rdx
	lea rdx, [rdx + 2]
	mulx rbx, rax, r10
	adcx r13, rax
	adox r14, rbx
	mulx rbx, rax, r11
	adcx r14, rax
	adox r15, rbx
	adcx r15, r9
	adox r8, r9
	adc r8, r9
	mov ecx, 0x1
	add rcx, r12
	dec rdx
	adc rdx, r13
	dec r9
	mov rax, r9
	adc r9, r14
	mov r11d, 0xfffffffe
	adc r11, r15
	adc rax, r8
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11
	mov qword [rsp + 128], r12
	mov qword [rsp + 136], r13
	mov qword [rsp + 144], r14
	mov qword [rsp + 152], r15
	mov rax, qword [rsp + 128]
	sub rax, qword [rsp + 96]
	mov rcx, qword [rsp + 136]
	sbb rcx, qword [rsp + 104]
	mov r8, qword [rsp + 144]
	sbb r8, qword [rsp + 112]
	mov r9, qword [rsp + 152]
	sbb r9, qword [rsp + 120]
	mov r10d, 0xffffffff
	sbb r11, r11
	xor rdx, rdx
	and r10, r11
	sub rdx, r10
	add rax, r11
	mov qword [rsp + 128], rax
	adc rcx, r10
	mov qword [rsp + 136], rcx
	adc r8, 0x0
	mov qword [rsp + 144], r8
	adc r9, rdx
	mov qword [rsp + 152], r9
	mov rax, qword [rsi + 64]
	mov rdx, qword [rsi + 72]
	or rax, qword [rsi + 80]
	or rdx, qword [rsi + 88]
	or rax, rdx
	mov r8, qword [rsp]
	mov rax, qword [rbp + 0]
	cmove r8, rax
	mov r9, qword [rsp + 8]
	mov rax, qword [rbp + 8]
	cmove r9, rax
	mov r10, qword [rsp + 16]
	mov rax, qword [rbp + 16]
	cmove r10, rax
	mov r11, qword [rsp + 24]
	mov rax, qword [rbp + 24]
	cmove r11, rax
	mov r12, qword [rsp + 128]
	mov rax, qword [rbp + 32]
	cmove r12, rax
	mov r13, qword [rsp + 136]
	mov rax, qword [rbp + 40]
	cmove r13, rax
	mov r14, qword [rsp + 144]
	mov rax, qword [rbp + 48]
	cmove r14, rax
	mov r15, qword [rsp + 152]
	mov rax, qword [rbp + 56]
	cmove r15, rax
	mov qword [rdi], r8
	mov qword [rdi + 8], r9
	mov qword [rdi + 16], r10
	mov qword [rdi + 24], r11
	mov qword [rdi + 32], r12
	mov qword [rdi + 40], r13
	mov qword [rdi + 48], r14
	mov qword [rdi + 56], r15
	mov r8, qword [rsp + 160]
	mov r9, qword [rsp + 168]
	mov r10, qword [rsp + 176]
	mov r11, qword [rsp + 184]
	mov eax, 0x1
	cmove r8, rax
	mov rax, 0xffffffff00000000
	cmove r9, rax
	mov rax, -1
	cmove r10, rax
	mov eax, 0xfffffffe
	cmove r11, rax
	mov qword [rdi + 64], r8
	mov qword [rdi + 72], r9
	mov qword [rdi + 80], r10
	mov qword [rdi + 88], r11
	add rsp, 0xc0
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret
