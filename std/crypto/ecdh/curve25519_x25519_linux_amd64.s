// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0 OR ISC OR MIT-0
//
// Adapted under ISC from AWS-LC 5.16.0, s2n-bignum,
// x86_att/curve25519/curve25519_x25519.S. See third_party/s2n-bignum/LICENSE.
// Expanded for System V and translated to Varemara assembly.
// Requires both BMI2 and ADX.
// Standard x86-64 ABI: RDI = res, RSI = scalar, RDX = point

.text
.global vr_curve25519_x25519
vr_curve25519_x25519:
	endbr64

// Save registers, make room for temps, preserve input arguments.
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15
	sub rsp, 0x1a0

// Move the output pointer to a stable place
	mov qword [rsp + 384], rdi

// Copy the inputs to the local variables with minimal mangling:
//
//  - The scalar is in principle turned into 01xxx...xxx000 but
//    in the structure below the special handling of these bits is
//    explicit in the main computation; the scalar is just copied.
//
//  - The point x coord is reduced mod 2^255 by masking off the
//    top bit. In the main loop we only need reduction < 2 * p_25519.
	mov rax, qword [rsi]
	mov qword [rsp], rax
	mov rax, qword [rsi + 8]
	mov qword [rsp + 8], rax
	mov rax, qword [rsi + 16]
	mov qword [rsp + 16], rax
	mov rax, qword [rsi + 24]
	mov qword [rsp + 24], rax
	mov r8, qword [rdx]
	mov r9, qword [rdx + 8]
	mov r10, qword [rdx + 16]
	mov r11, qword [rdx + 24]
	btr r11, 0x3f
	mov qword [rsp + 32], r8
	mov qword [rsp + 40], r9
	mov qword [rsp + 48], r10
	mov qword [rsp + 56], r11

// Initialize with explicit doubling in order to handle set bit 254.
// Set swap = 1 and (xm,zm) = (x,1) then double as (xn,zn) = 2 * (x,1).
// We use the fact that the point x coordinate is still in registers.
// Since zm = 1 we could do the doubling with an operation count of
// 2 * S + M instead of 2 * S + 2 * M, but it doesn't seem worth
// the slight complication arising from a different linear combination.
	mov eax, 0x1
	mov qword [rsp + 400], rax
	mov qword [rsp + 256], r8
	mov qword [rsp + 96], rax
	xor eax, eax
	mov qword [rsp + 264], r9
	mov qword [rsp + 104], rax
	mov qword [rsp + 272], r10
	mov qword [rsp + 112], rax
	mov qword [rsp + 280], r11
	mov qword [rsp + 120], rax
	mov r8, qword [rsp + 256]
	xor ebx, ebx
	sub r8, qword [rsp + 96]
	mov r9, qword [rsp + 264]
	sbb r9, qword [rsp + 104]
	mov ecx, 0x26
	mov r10, qword [rsp + 272]
	sbb r10, qword [rsp + 112]
	mov rax, qword [rsp + 280]
	sbb rax, qword [rsp + 120]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], rax
	mov r8, qword [rsp + 256]
	xor ecx, ecx
	add r8, qword [rsp + 96]
	mov r9, qword [rsp + 264]
	adc r9, qword [rsp + 104]
	mov r10, qword [rsp + 272]
	adc r10, qword [rsp + 112]
	mov r11, qword [rsp + 280]
	adc r11, qword [rsp + 120]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov rdx, qword [rsp + 352]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 360]
	mulx r12, r11, qword [rsp + 376]
	mov rdx, qword [rsp + 368]
	mulx r14, r13, qword [rsp + 376]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 352]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 360]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 376]
	mulx rcx, rax, qword [rsp + 360]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 360]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 368]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 376]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], r11
	mov rdx, qword [rsp + 320]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 328]
	mulx r12, r11, qword [rsp + 344]
	mov rdx, qword [rsp + 336]
	mulx r14, r13, qword [rsp + 344]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 344]
	mulx rcx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 328]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 336]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 344]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 352]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 360]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 368]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 376]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], rax
	mov r8, qword [rsp + 352]
	mov r9, qword [rsp + 360]
	mov r10, qword [rsp + 368]
	mov r11, qword [rsp + 376]
	xor edi, edi
	mov rdx, 0x1db42
	mulx rbx, rax, qword [rsp + 192]
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 216]
	adcx r11, rax
	adox rbx, rdi
	adcx rbx, rdi
	shld rbx, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rbx, rdx
	add r8, rbx
	adc r9, rdi
	adc r10, rdi
	adc r11, rdi
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 352]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 360]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 368]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 376]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 192]
	mulx r10, rax, qword [rsp + 200]
	add r9, rax
	mulx r11, rax, qword [rsp + 208]
	adc r10, rax
	mulx r12, rax, qword [rsp + 216]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 192]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 216]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 192]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 216]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 192]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 216]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 224], r8
	mov qword [rsp + 232], r9
	mov qword [rsp + 240], r10
	mov qword [rsp + 248], r11

// The main loop over unmodified bits from i = 253, ..., i = 3 (inclusive).
// This is a classic Montgomery ladder, with the main coordinates only
// reduced mod 2 * p_25519, some intermediate results even more loosely.
	mov eax, 0xfd
	mov qword [rsp + 392], rax
.scalarloop:

// sm = xm + zm; sn = xn + zn; dm = xm - zm; dn = xn - zn
	mov r8, qword [rsp + 256]
	xor ebx, ebx
	sub r8, qword [rsp + 96]
	mov r9, qword [rsp + 264]
	sbb r9, qword [rsp + 104]
	mov ecx, 0x26
	mov r10, qword [rsp + 272]
	sbb r10, qword [rsp + 112]
	mov rax, qword [rsp + 280]
	sbb rax, qword [rsp + 120]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 64], r8
	mov qword [rsp + 72], r9
	mov qword [rsp + 80], r10
	mov qword [rsp + 88], rax
	mov r8, qword [rsp + 320]
	xor ecx, ecx
	add r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	adc r9, qword [rsp + 232]
	mov r10, qword [rsp + 336]
	adc r10, qword [rsp + 240]
	mov r11, qword [rsp + 344]
	adc r11, qword [rsp + 248]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 128], r8
	mov qword [rsp + 136], r9
	mov qword [rsp + 144], r10
	mov qword [rsp + 152], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 232]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 240]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 248]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], rax
	mov r8, qword [rsp + 256]
	xor ecx, ecx
	add r8, qword [rsp + 96]
	mov r9, qword [rsp + 264]
	adc r9, qword [rsp + 104]
	mov r10, qword [rsp + 272]
	adc r10, qword [rsp + 112]
	mov r11, qword [rsp + 280]
	adc r11, qword [rsp + 120]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 96], r8
	mov qword [rsp + 104], r9
	mov qword [rsp + 112], r10
	mov qword [rsp + 120], r11

// DOUBLING: mux d = xt - zt and s = xt + zt for appropriate choice of (xt,zt)
	mov rdx, qword [rsp + 392]
	mov rcx, rdx
	shr rdx, 0x6
	mov rdx, qword [rsp+rdx*8]
	shr rdx, cl
	and rdx, 0x1
	cmp rdx, qword [rsp + 400]
	mov qword [rsp + 400], rdx
	mov rax, qword [rsp + 64]
	mov rcx, qword [rsp + 160]
	cmove rax, rcx
	mov qword [rsp + 352], rax
	mov rax, qword [rsp + 72]
	mov rcx, qword [rsp + 168]
	cmove rax, rcx
	mov qword [rsp + 360], rax
	mov rax, qword [rsp + 80]
	mov rcx, qword [rsp + 176]
	cmove rax, rcx
	mov qword [rsp + 368], rax
	mov rax, qword [rsp + 88]
	mov rcx, qword [rsp + 184]
	cmove rax, rcx
	mov qword [rsp + 376], rax
	mov rax, qword [rsp + 96]
	mov rcx, qword [rsp + 128]
	cmove rax, rcx
	mov qword [rsp + 320], rax
	mov rax, qword [rsp + 104]
	mov rcx, qword [rsp + 136]
	cmove rax, rcx
	mov qword [rsp + 328], rax
	mov rax, qword [rsp + 112]
	mov rcx, qword [rsp + 144]
	cmove rax, rcx
	mov qword [rsp + 336], rax
	mov rax, qword [rsp + 120]
	mov rcx, qword [rsp + 152]
	cmove rax, rcx
	mov qword [rsp + 344], rax

// ADDING: dmsn = dm * sn; dnsm = sm * dn
	xor edi, edi
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 96]
	mulx r10, rax, qword [rsp + 104]
	add r9, rax
	mulx r11, rax, qword [rsp + 112]
	adc r10, rax
	mulx r12, rax, qword [rsp + 120]
	adc r11, rax
	adc r12, rdi
	xor edi, edi
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 96]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 120]
	adcx r12, rax
	adox r13, rdi
	adcx r13, rdi
	xor edi, edi
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 120]
	adcx r13, rax
	adox r14, rdi
	adcx r14, rdi
	xor edi, edi
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 96]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 120]
	adcx r14, rax
	adox r15, rdi
	adcx r15, rdi
	mov edx, 0x26
	xor edi, edi
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rdi
	adcx r12, rdi
	mov qword [rsp + 256], r8
	mov qword [rsp + 264], r9
	mov qword [rsp + 272], r10
	mov qword [rsp + 280], r11
	mov qword [rsp + 288], r12
	xor edi, edi
	mov rdx, qword [rsp + 64]
	mulx r9, r8, qword [rsp + 128]
	mulx r10, rax, qword [rsp + 136]
	add r9, rax
	mulx r11, rax, qword [rsp + 144]
	adc r10, rax
	mulx r12, rax, qword [rsp + 152]
	adc r11, rax
	adc r12, rdi
	xor edi, edi
	mov rdx, qword [rsp + 72]
	mulx rbx, rax, qword [rsp + 128]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 136]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 144]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 152]
	adcx r12, rax
	adox r13, rdi
	adcx r13, rdi
	xor edi, edi
	mov rdx, qword [rsp + 80]
	mulx rbx, rax, qword [rsp + 128]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 136]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 144]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 152]
	adcx r13, rax
	adox r14, rdi
	adcx r14, rdi
	xor edi, edi
	mov rdx, qword [rsp + 88]
	mulx rbx, rax, qword [rsp + 128]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 136]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 144]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 152]
	adcx r14, rax
	adox r15, rdi
	adcx r15, rdi
	mov edx, 0x26
	xor edi, edi
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rdi
	adcx r12, rdi
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], r11
	mov qword [rsp + 224], r12

// DOUBLING: d = (xt - zt)^2
	mov rdx, qword [rsp + 352]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 360]
	mulx r12, r11, qword [rsp + 376]
	mov rdx, qword [rsp + 368]
	mulx r14, r13, qword [rsp + 376]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 352]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 360]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 376]
	mulx rcx, rax, qword [rsp + 360]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 360]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 368]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 376]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], r11

// ADDING: dpro = (dmsn - dnsm)^2, spro = (dmsn + dnsm)^2
// DOUBLING: s = (xt + zt)^2
	mov r8, qword [rsp + 192]
	sub r8, qword [rsp + 256]
	mov r9, qword [rsp + 200]
	sbb r9, qword [rsp + 264]
	mov r10, qword [rsp + 208]
	sbb r10, qword [rsp + 272]
	mov r11, qword [rsp + 216]
	sbb r11, qword [rsp + 280]
	mov r12, qword [rsp + 224]
	sbb r12, qword [rsp + 288]
	xor ebx, ebx
	sub r8, 0x4a38
	sbb r9, rbx
	sbb r10, rbx
	sbb r11, rbx
	sbb r12, rbx
	add r12, 0x1f4
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 96], r8
	mov qword [rsp + 104], r9
	mov qword [rsp + 112], r10
	mov qword [rsp + 120], r11
	mov r8, qword [rsp + 192]
	add r8, qword [rsp + 256]
	mov r9, qword [rsp + 200]
	adc r9, qword [rsp + 264]
	mov r10, qword [rsp + 208]
	adc r10, qword [rsp + 272]
	mov r11, qword [rsp + 216]
	adc r11, qword [rsp + 280]
	mov r12, qword [rsp + 224]
	adc r12, qword [rsp + 288]
	xor ebx, ebx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 256], r8
	mov qword [rsp + 264], r9
	mov qword [rsp + 272], r10
	mov qword [rsp + 280], r11
	mov rdx, qword [rsp + 320]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 328]
	mulx r12, r11, qword [rsp + 344]
	mov rdx, qword [rsp + 336]
	mulx r14, r13, qword [rsp + 344]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 344]
	mulx rcx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 328]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 336]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 344]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov rdx, qword [rsp + 96]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 104]
	mulx r12, r11, qword [rsp + 120]
	mov rdx, qword [rsp + 112]
	mulx r14, r13, qword [rsp + 120]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 120]
	mulx rcx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 104]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 112]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 120]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 96], r8
	mov qword [rsp + 104], r9
	mov qword [rsp + 112], r10
	mov qword [rsp + 120], r11

// DOUBLING: p = 4 * xt * zt = s - d
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 352]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 360]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 368]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 376]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], rax

// ADDING: xm' = (dmsn + dnsm)^2
	mov rdx, qword [rsp + 256]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 264]
	mulx r12, r11, qword [rsp + 280]
	mov rdx, qword [rsp + 272]
	mulx r14, r13, qword [rsp + 280]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 256]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 264]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 280]
	mulx rcx, rax, qword [rsp + 264]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 264]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 272]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 280]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 256], r8
	mov qword [rsp + 264], r9
	mov qword [rsp + 272], r10
	mov qword [rsp + 280], r11

// DOUBLING: e = 121666 * p + d
	mov r8, qword [rsp + 352]
	mov r9, qword [rsp + 360]
	mov r10, qword [rsp + 368]
	mov r11, qword [rsp + 376]
	xor edi, edi
	mov rdx, 0x1db42
	mulx rbx, rax, qword [rsp + 192]
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 216]
	adcx r11, rax
	adox rbx, rdi
	adcx rbx, rdi
	shld rbx, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rbx, rdx
	add r8, rbx
	adc r9, rdi
	adc r10, rdi
	adc r11, rdi
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], r11

// DOUBLING: xn' = (xt + zt)^2 * (xt - zt)^2 = s * d
	xor ecx, ecx
	mov rdx, qword [rsp + 352]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 360]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 368]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 376]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11

// DOUBLING: zn' = (4 * xt * zt) * ((xt - zt)^2 + 121666 * (4 * xt * zt))
//               = p * (d + 121666 * p)
	xor ecx, ecx
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 192]
	mulx r10, rax, qword [rsp + 200]
	add r9, rax
	mulx r11, rax, qword [rsp + 208]
	adc r10, rax
	mulx r12, rax, qword [rsp + 216]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 192]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 216]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 192]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 216]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 192]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 216]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 224], r8
	mov qword [rsp + 232], r9
	mov qword [rsp + 240], r10
	mov qword [rsp + 248], r11

// ADDING: zm' = x * (dmsn - dnsm)^2
	xor ecx, ecx
	mov rdx, qword [rsp + 32]
	mulx r9, r8, qword [rsp + 96]
	mulx r10, rax, qword [rsp + 104]
	add r9, rax
	mulx r11, rax, qword [rsp + 112]
	adc r10, rax
	mulx r12, rax, qword [rsp + 120]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 40]
	mulx rbx, rax, qword [rsp + 96]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 120]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 48]
	mulx rbx, rax, qword [rsp + 96]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 120]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 56]
	mulx rbx, rax, qword [rsp + 96]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 104]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 112]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 120]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 96], r8
	mov qword [rsp + 104], r9
	mov qword [rsp + 112], r10
	mov qword [rsp + 120], r11

// Loop down as far as 3 (inclusive)
	mov rax, qword [rsp + 392]
	sub rax, 0x1
	mov qword [rsp + 392], rax
	cmp rax, 0x3
	jae .scalarloop

// Multiplex directly into (xn,zn) then do three pure doubling steps;
// this accounts for the implicit zeroing of the three lowest bits
// of the scalar.
	mov rdx, qword [rsp + 400]
	test rdx, rdx
	mov rax, qword [rsp + 256]
	mov rcx, qword [rsp + 320]
	cmove rax, rcx
	mov qword [rsp + 320], rax
	mov rax, qword [rsp + 264]
	mov rcx, qword [rsp + 328]
	cmove rax, rcx
	mov qword [rsp + 328], rax
	mov rax, qword [rsp + 272]
	mov rcx, qword [rsp + 336]
	cmove rax, rcx
	mov qword [rsp + 336], rax
	mov rax, qword [rsp + 280]
	mov rcx, qword [rsp + 344]
	cmove rax, rcx
	mov qword [rsp + 344], rax
	mov rax, qword [rsp + 96]
	mov rcx, qword [rsp + 224]
	cmove rax, rcx
	mov qword [rsp + 224], rax
	mov rax, qword [rsp + 104]
	mov rcx, qword [rsp + 232]
	cmove rax, rcx
	mov qword [rsp + 232], rax
	mov rax, qword [rsp + 112]
	mov rcx, qword [rsp + 240]
	cmove rax, rcx
	mov qword [rsp + 240], rax
	mov rax, qword [rsp + 120]
	mov rcx, qword [rsp + 248]
	cmove rax, rcx
	mov qword [rsp + 248], rax
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 232]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 240]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 248]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], rax
	mov r8, qword [rsp + 320]
	xor ecx, ecx
	add r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	adc r9, qword [rsp + 232]
	mov r10, qword [rsp + 336]
	adc r10, qword [rsp + 240]
	mov r11, qword [rsp + 344]
	adc r11, qword [rsp + 248]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov rdx, qword [rsp + 352]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 360]
	mulx r12, r11, qword [rsp + 376]
	mov rdx, qword [rsp + 368]
	mulx r14, r13, qword [rsp + 376]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 352]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 360]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 376]
	mulx rcx, rax, qword [rsp + 360]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 360]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 368]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 376]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], r11
	mov rdx, qword [rsp + 320]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 328]
	mulx r12, r11, qword [rsp + 344]
	mov rdx, qword [rsp + 336]
	mulx r14, r13, qword [rsp + 344]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 344]
	mulx rcx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 328]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 336]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 344]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 352]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 360]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 368]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 376]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], rax
	mov r8, qword [rsp + 352]
	mov r9, qword [rsp + 360]
	mov r10, qword [rsp + 368]
	mov r11, qword [rsp + 376]
	xor edi, edi
	mov rdx, 0x1db42
	mulx rbx, rax, qword [rsp + 192]
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 216]
	adcx r11, rax
	adox rbx, rdi
	adcx rbx, rdi
	shld rbx, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rbx, rdx
	add r8, rbx
	adc r9, rdi
	adc r10, rdi
	adc r11, rdi
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 352]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 360]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 368]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 376]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 192]
	mulx r10, rax, qword [rsp + 200]
	add r9, rax
	mulx r11, rax, qword [rsp + 208]
	adc r10, rax
	mulx r12, rax, qword [rsp + 216]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 192]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 216]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 192]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 216]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 192]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 216]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 224], r8
	mov qword [rsp + 232], r9
	mov qword [rsp + 240], r10
	mov qword [rsp + 248], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 232]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 240]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 248]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], rax
	mov r8, qword [rsp + 320]
	xor ecx, ecx
	add r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	adc r9, qword [rsp + 232]
	mov r10, qword [rsp + 336]
	adc r10, qword [rsp + 240]
	mov r11, qword [rsp + 344]
	adc r11, qword [rsp + 248]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov rdx, qword [rsp + 352]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 360]
	mulx r12, r11, qword [rsp + 376]
	mov rdx, qword [rsp + 368]
	mulx r14, r13, qword [rsp + 376]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 352]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 360]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 376]
	mulx rcx, rax, qword [rsp + 360]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 360]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 368]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 376]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], r11
	mov rdx, qword [rsp + 320]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 328]
	mulx r12, r11, qword [rsp + 344]
	mov rdx, qword [rsp + 336]
	mulx r14, r13, qword [rsp + 344]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 344]
	mulx rcx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 328]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 336]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 344]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 352]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 360]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 368]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 376]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], rax
	mov r8, qword [rsp + 352]
	mov r9, qword [rsp + 360]
	mov r10, qword [rsp + 368]
	mov r11, qword [rsp + 376]
	xor edi, edi
	mov rdx, 0x1db42
	mulx rbx, rax, qword [rsp + 192]
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 216]
	adcx r11, rax
	adox rbx, rdi
	adcx rbx, rdi
	shld rbx, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rbx, rdx
	add r8, rbx
	adc r9, rdi
	adc r10, rdi
	adc r11, rdi
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 352]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 360]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 368]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 376]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 192]
	mulx r10, rax, qword [rsp + 200]
	add r9, rax
	mulx r11, rax, qword [rsp + 208]
	adc r10, rax
	mulx r12, rax, qword [rsp + 216]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 192]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 216]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 192]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 216]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 192]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 216]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 224], r8
	mov qword [rsp + 232], r9
	mov qword [rsp + 240], r10
	mov qword [rsp + 248], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 232]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 240]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 248]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], rax
	mov r8, qword [rsp + 320]
	xor ecx, ecx
	add r8, qword [rsp + 224]
	mov r9, qword [rsp + 328]
	adc r9, qword [rsp + 232]
	mov r10, qword [rsp + 336]
	adc r10, qword [rsp + 240]
	mov r11, qword [rsp + 344]
	adc r11, qword [rsp + 248]
	mov eax, 0x26
	cmovae rax, rcx
	add r8, rax
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov rdx, qword [rsp + 352]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 360]
	mulx r12, r11, qword [rsp + 376]
	mov rdx, qword [rsp + 368]
	mulx r14, r13, qword [rsp + 376]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 352]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 360]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 376]
	mulx rcx, rax, qword [rsp + 360]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 360]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 368]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 376]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 352], r8
	mov qword [rsp + 360], r9
	mov qword [rsp + 368], r10
	mov qword [rsp + 376], r11
	mov rdx, qword [rsp + 320]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsp + 328]
	mulx r12, r11, qword [rsp + 344]
	mov rdx, qword [rsp + 336]
	mulx r14, r13, qword [rsp + 344]
	xor ebx, ebx
	mulx rcx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rcx
	mulx rcx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rcx
	mov rdx, qword [rsp + 344]
	mulx rcx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rbx
	adox r14, rbx
	adc r14, rbx
	xor ebx, ebx
	adcx r9, r9
	adox r9, r15
	mov rdx, qword [rsp + 328]
	mulx rdx, rax, rdx
	adcx r10, r10
	adox r10, rax
	adcx r11, r11
	adox r11, rdx
	mov rdx, qword [rsp + 336]
	mulx rdx, rax, rdx
	adcx r12, r12
	adox r12, rax
	adcx r13, r13
	adox r13, rdx
	mov rdx, qword [rsp + 344]
	mulx r15, rax, rdx
	adcx r14, r14
	adox r14, rax
	adcx r15, rbx
	adox r15, rbx
	mov edx, 0x26
	xor ebx, ebx
	mulx rcx, rax, r12
	adcx r8, rax
	adox r9, rcx
	mulx rcx, rax, r13
	adcx r9, rax
	adox r10, rcx
	mulx rcx, rax, r14
	adcx r10, rax
	adox r11, rcx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rbx
	adcx r12, rbx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rbx
	adc r10, rbx
	adc r11, rbx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	mov r8, qword [rsp + 320]
	xor ebx, ebx
	sub r8, qword [rsp + 352]
	mov r9, qword [rsp + 328]
	sbb r9, qword [rsp + 360]
	mov ecx, 0x26
	mov r10, qword [rsp + 336]
	sbb r10, qword [rsp + 368]
	mov rax, qword [rsp + 344]
	sbb rax, qword [rsp + 376]
	cmovae rcx, rbx
	sub r8, rcx
	sbb r9, rbx
	sbb r10, rbx
	sbb rax, rbx
	mov qword [rsp + 192], r8
	mov qword [rsp + 200], r9
	mov qword [rsp + 208], r10
	mov qword [rsp + 216], rax
	mov r8, qword [rsp + 352]
	mov r9, qword [rsp + 360]
	mov r10, qword [rsp + 368]
	mov r11, qword [rsp + 376]
	xor edi, edi
	mov rdx, 0x1db42
	mulx rbx, rax, qword [rsp + 192]
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 216]
	adcx r11, rax
	adox rbx, rdi
	adcx rbx, rdi
	shld rbx, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rbx, rdx
	add r8, rbx
	adc r9, rdi
	adc r10, rdi
	adc r11, rdi
	mov qword [rsp + 160], r8
	mov qword [rsp + 168], r9
	mov qword [rsp + 176], r10
	mov qword [rsp + 184], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 352]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 360]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 368]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 376]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 320], r8
	mov qword [rsp + 328], r9
	mov qword [rsp + 336], r10
	mov qword [rsp + 344], r11
	xor ecx, ecx
	mov rdx, qword [rsp + 160]
	mulx r9, r8, qword [rsp + 192]
	mulx r10, rax, qword [rsp + 200]
	add r9, rax
	mulx r11, rax, qword [rsp + 208]
	adc r10, rax
	mulx r12, rax, qword [rsp + 216]
	adc r11, rax
	adc r12, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 168]
	mulx rbx, rax, qword [rsp + 192]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 216]
	adcx r12, rax
	adox r13, rcx
	adcx r13, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 176]
	mulx rbx, rax, qword [rsp + 192]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 216]
	adcx r13, rax
	adox r14, rcx
	adcx r14, rcx
	xor ecx, ecx
	mov rdx, qword [rsp + 184]
	mulx rbx, rax, qword [rsp + 192]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 200]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 208]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 216]
	adcx r14, rax
	adox r15, rcx
	adcx r15, rcx
	mov edx, 0x26
	xor ecx, ecx
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rcx
	adcx r12, rcx
	shld r12, r11, 0x1
	btr r11, 0x3f
	mov edx, 0x13
	imul rdx, r12
	add r8, rdx
	adc r9, rcx
	adc r10, rcx
	adc r11, rcx
	mov qword [rsp + 224], r8
	mov qword [rsp + 232], r9
	mov qword [rsp + 240], r10
	mov qword [rsp + 248], r11

// The projective result of the scalar multiplication is now (xn,zn).
// Prepare to call the modular inverse function to get zn' = 1/zn
	lea rdi, [rsp + 224]
	lea rsi, [rsp + 224]

// Inline copy of bignum_inv_p25519, identical except for stripping out
// the prologue and epilogue saving and restoring registers and making
// and reclaiming room on the stack. For more details and explanations see
// "x86/curve25519/bignum_inv_p25519.S". Note that the stack it uses for
// its own temporaries is 208 bytes, so it has no effect on variables
// that are needed in the rest of our computation here: res, xn and zn.
	mov qword [rsp + 192], rdi
	xor eax, eax
	lea rcx, [rax - 19]
	not rax
	mov qword [rsp], rcx
	mov qword [rsp + 8], rax
	mov qword [rsp + 16], rax
	btr rax, 0x3f
	mov qword [rsp + 24], rax
	mov rdx, qword [rsi]
	mov rcx, qword [rsi + 8]
	mov r8, qword [rsi + 16]
	mov r9, qword [rsi + 24]
	mov eax, 0x1
	xor r10d, r10d
	bts r9, 0x3f
	adc rax, r10
	imul rax, rax, 0x13
	add rdx, rax
	adc rcx, r10
	adc r8, r10
	adc r9, r10
	mov eax, 0x13
	cmovb rax, r10
	sub rdx, rax
	sbb rcx, r10
	sbb r8, r10
	sbb r9, r10
	btr r9, 0x3f
	mov qword [rsp + 32], rdx
	mov qword [rsp + 40], rcx
	mov qword [rsp + 48], r8
	mov qword [rsp + 56], r9
	xor eax, eax
	mov qword [rsp + 64], rax
	mov qword [rsp + 72], rax
	mov qword [rsp + 80], rax
	mov qword [rsp + 88], rax
	mov rax, 0xa0f99e2375022099
	mov qword [rsp + 96], rax
	mov rax, 0xa8c68f3f1d132595
	mov qword [rsp + 104], rax
	mov rax, 0x6c6c893805ac5242
	mov qword [rsp + 112], rax
	mov rax, 0x276508b241770615
	mov qword [rsp + 120], rax
	mov qword [rsp + 144], 0xa
	mov qword [rsp + 152], 0x1
	jmp .midloop
.inverseloop:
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
	mov qword [rsp + 128], rdi
	mov rax, r12
	and rax, r13
	mov rsi, r14
	and rsi, r15
	add rsi, rax
	mov qword [rsp + 136], rsi
	xor ebx, ebx
	mov rax, qword [rsp]
	xor rax, r9
	mul r8
	add rdi, rax
	adc rbx, rdx
	mov rax, qword [rsp + 32]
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
	mov rax, qword [rsp + 32]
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
	mov rax, qword [rsp + 40]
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
	mov rax, qword [rsp + 40]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rdi, rdx
	shrd rsi, rbp, 0x3b
	mov qword [rsp + 32], rsi
	xor esi, esi
	mov rax, qword [rsp + 16]
	xor rax, r9
	mul r8
	add rcx, rax
	adc rsi, rdx
	mov rax, qword [rsp + 48]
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
	mov rax, qword [rsp + 48]
	xor rax, r15
	mul r14
	add rdi, rax
	adc rbx, rdx
	shrd rbp, rdi, 0x3b
	mov qword [rsp + 40], rbp
	mov rax, qword [rsp + 24]
	xor rax, r9
	mov rbp, rax
	sar rbp, 0x3f
	and rbp, r8
	neg rbp
	mul r8
	add rsi, rax
	adc rbp, rdx
	mov rax, qword [rsp + 56]
	xor rax, r11
	mov rdx, rax
	sar rdx, 0x3f
	and rdx, r10
	sub rbp, rdx
	mul r10
	add rsi, rax
	adc rbp, rdx
	shrd rcx, rsi, 0x3b
	mov qword [rsp + 16], rcx
	shrd rsi, rbp, 0x3b
	mov rax, qword [rsp + 24]
	mov qword [rsp + 24], rsi
	xor rax, r13
	mov rsi, rax
	sar rsi, 0x3f
	and rsi, r12
	neg rsi
	mul r12
	add rbx, rax
	adc rsi, rdx
	mov rax, qword [rsp + 56]
	xor rax, r15
	mov rdx, rax
	sar rdx, 0x3f
	and rdx, r14
	sub rsi, rdx
	mul r14
	add rbx, rax
	adc rsi, rdx
	shrd rdi, rbx, 0x3b
	mov qword [rsp + 48], rdi
	shrd rbx, rsi, 0x3b
	mov qword [rsp + 56], rbx
	mov rbx, qword [rsp + 128]
	mov rbp, qword [rsp + 136]
	xor ecx, ecx
	mov rax, qword [rsp + 64]
	xor rax, r9
	mul r8
	add rbx, rax
	adc rcx, rdx
	mov rax, qword [rsp + 96]
	xor rax, r11
	mul r10
	add rbx, rax
	adc rcx, rdx
	xor esi, esi
	mov rax, qword [rsp + 64]
	xor rax, r13
	mul r12
	mov qword [rsp + 64], rbx
	add rbp, rax
	adc rsi, rdx
	mov rax, qword [rsp + 96]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rsi, rdx
	mov qword [rsp + 96], rbp
	xor ebx, ebx
	mov rax, qword [rsp + 72]
	xor rax, r9
	mul r8
	add rcx, rax
	adc rbx, rdx
	mov rax, qword [rsp + 104]
	xor rax, r11
	mul r10
	add rcx, rax
	adc rbx, rdx
	xor ebp, ebp
	mov rax, qword [rsp + 72]
	xor rax, r13
	mul r12
	mov qword [rsp + 72], rcx
	add rsi, rax
	adc rbp, rdx
	mov rax, qword [rsp + 104]
	xor rax, r15
	mul r14
	add rsi, rax
	adc rbp, rdx
	mov qword [rsp + 104], rsi
	xor ecx, ecx
	mov rax, qword [rsp + 80]
	xor rax, r9
	mul r8
	add rbx, rax
	adc rcx, rdx
	mov rax, qword [rsp + 112]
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
	mov rax, qword [rsp + 112]
	xor rax, r15
	mul r14
	add rbp, rax
	adc rsi, rdx
	mov qword [rsp + 112], rbp
	mov rax, qword [rsp + 88]
	xor rax, r9
	mov rbx, r9
	and rbx, r8
	neg rbx
	mul r8
	add rcx, rax
	adc rbx, rdx
	mov rax, qword [rsp + 120]
	xor rax, r11
	mov rdx, r11
	and rdx, r10
	sub rbx, rdx
	mul r10
	add rcx, rax
	adc rdx, rbx
	mov rbx, rdx
	shld rdx, rcx, 0x1
	sar rbx, 0x3f
	add rdx, rbx
	mov eax, 0x13
	imul rdx
	mov r8, qword [rsp + 64]
	add r8, rax
	mov qword [rsp + 64], r8
	mov r8, qword [rsp + 72]
	adc r8, rdx
	mov qword [rsp + 72], r8
	mov r8, qword [rsp + 80]
	adc r8, rbx
	mov qword [rsp + 80], r8
	adc rcx, rbx
	shl rax, 0x3f
	add rcx, rax
	mov rax, qword [rsp + 88]
	mov qword [rsp + 88], rcx
	xor rax, r13
	mov rcx, r13
	and rcx, r12
	neg rcx
	mul r12
	add rsi, rax
	adc rcx, rdx
	mov rax, qword [rsp + 120]
	xor rax, r15
	mov rdx, r15
	and rdx, r14
	sub rcx, rdx
	mul r14
	add rsi, rax
	adc rdx, rcx
	mov rcx, rdx
	shld rdx, rsi, 0x1
	sar rcx, 0x3f
	mov eax, 0x13
	add rdx, rcx
	imul rdx
	mov r8, qword [rsp + 96]
	add r8, rax
	mov qword [rsp + 96], r8
	mov r8, qword [rsp + 104]
	adc r8, rdx
	mov qword [rsp + 104], r8
	mov r8, qword [rsp + 112]
	adc r8, rcx
	mov qword [rsp + 112], r8
	adc rsi, rcx
	shl rax, 0x3f
	add rsi, rax
	mov qword [rsp + 120], rsi
.midloop:
	mov rsi, qword [rsp + 152]
	mov rdx, qword [rsp]
	mov rcx, qword [rsp + 32]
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
	mov qword [rsp + 160], rdx
	mov qword [rsp + 168], rbx
	mov qword [rsp + 176], rdi
	mov qword [rsp + 184], rcx
	mov r12, qword [rsp]
	imul rdi, r12
	imul r12, rdx
	mov r13, qword [rsp + 32]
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
	mov rax, qword [rsp + 160]
	imul rax, r8
	mov rdx, qword [rsp + 176]
	imul rdx, r15
	imul r8, qword [rsp + 168]
	imul r15, qword [rsp + 184]
	add r15, r8
	lea r9, [rax+rdx*1]
	mov rax, qword [rsp + 160]
	imul rax, r10
	mov rdx, qword [rsp + 176]
	imul rdx, r11
	imul r10, qword [rsp + 168]
	imul r11, qword [rsp + 184]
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
	mov qword [rsp + 152], rsi
	dec qword [rsp + 144]
	jne .inverseloop
	mov rax, qword [rsp]
	mov rcx, qword [rsp + 32]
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
	mov rax, qword [rsp + 64]
	xor rax, r9
	mul r8
	add r12, rax
	adc r13, rdx
	mov rax, qword [rsp + 96]
	xor rax, r11
	mul r10
	add r12, rax
	adc r13, rdx
	xor r14d, r14d
	mov rax, qword [rsp + 72]
	xor rax, r9
	mul r8
	add r13, rax
	adc r14, rdx
	mov rax, qword [rsp + 104]
	xor rax, r11
	mul r10
	add r13, rax
	adc r14, rdx
	xor r15d, r15d
	mov rax, qword [rsp + 80]
	xor rax, r9
	mul r8
	add r14, rax
	adc r15, rdx
	mov rax, qword [rsp + 112]
	xor rax, r11
	mul r10
	add r14, rax
	adc r15, rdx
	mov rax, qword [rsp + 88]
	xor rax, r9
	and r9, r8
	neg r9
	mul r8
	add r15, rax
	adc r9, rdx
	mov rax, qword [rsp + 120]
	xor rax, r11
	mov rdx, r11
	and rdx, r10
	sub r9, rdx
	mul r10
	add r15, rax
	adc r9, rdx
	mov rax, r9
	shld rax, r15, 0x1
	sar r9, 0x3f
	mov ebx, 0x13
	lea rax, [rax+r9*1 + 1]
	imul rbx
	xor ebp, ebp
	add r12, rax
	adc r13, rdx
	adc r14, r9
	adc r15, r9
	shl rax, 0x3f
	add r15, rax
	cmovns rbx, rbp
	sub r12, rbx
	sbb r13, rbp
	sbb r14, rbp
	sbb r15, rbp
	btr r15, 0x3f
	mov rdi, qword [rsp + 192]
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r14
	mov qword [rdi + 24], r15

// Now the result is xn * (1/zn), fully reduced modulo p.
// Note that in the degenerate case zn = 0 (mod p_25519), the
// modular inverse code above will produce 1/zn = 0, giving
// the correct overall X25519 result of zero for the point at
// infinity.
	mov rbp, qword [rsp + 384]
	xor edi, edi
	mov rdx, qword [rsp + 224]
	mulx r9, r8, qword [rsp + 320]
	mulx r10, rax, qword [rsp + 328]
	add r9, rax
	mulx r11, rax, qword [rsp + 336]
	adc r10, rax
	mulx r12, rax, qword [rsp + 344]
	adc r11, rax
	adc r12, rdi
	xor edi, edi
	mov rdx, qword [rsp + 232]
	mulx rbx, rax, qword [rsp + 320]
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r11, rax
	adox r12, rbx
	mulx r13, rax, qword [rsp + 344]
	adcx r12, rax
	adox r13, rdi
	adcx r13, rdi
	xor edi, edi
	mov rdx, qword [rsp + 240]
	mulx rbx, rax, qword [rsp + 320]
	adcx r10, rax
	adox r11, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r12, rax
	adox r13, rbx
	mulx r14, rax, qword [rsp + 344]
	adcx r13, rax
	adox r14, rdi
	adcx r14, rdi
	xor edi, edi
	mov rdx, qword [rsp + 248]
	mulx rbx, rax, qword [rsp + 320]
	adcx r11, rax
	adox r12, rbx
	mulx rbx, rax, qword [rsp + 328]
	adcx r12, rax
	adox r13, rbx
	mulx rbx, rax, qword [rsp + 336]
	adcx r13, rax
	adox r14, rbx
	mulx r15, rax, qword [rsp + 344]
	adcx r14, rax
	adox r15, rdi
	adcx r15, rdi
	mov edx, 0x26
	xor edi, edi
	mulx rbx, rax, r12
	adcx r8, rax
	adox r9, rbx
	mulx rbx, rax, r13
	adcx r9, rax
	adox r10, rbx
	mulx rbx, rax, r14
	adcx r10, rax
	adox r11, rbx
	mulx r12, rax, r15
	adcx r11, rax
	adox r12, rdi
	adcx r12, rdi
	shld r12, r11, 0x1
	mov edx, 0x13
	inc r12
	bts r11, 0x3f
	mulx rbx, rax, r12
	add r8, rax
	adc r9, rbx
	adc r10, rdi
	adc r11, rdi
	sbb rax, rax
	not rax
	and rax, rdx
	sub r8, rax
	sbb r9, rdi
	sbb r10, rdi
	sbb r11, rdi
	btr r11, 0x3f
	mov qword [rbp + 0], r8
	mov qword [rbp + 8], r9
	mov qword [rbp + 16], r10
	mov qword [rbp + 24], r11

// Restore stack and registers
	add rsp, 0x1a0
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret
