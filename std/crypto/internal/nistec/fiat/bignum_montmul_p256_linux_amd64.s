// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0 OR ISC OR MIT-0
//
// Adapted under ISC from AWS-LC 5.16.0, s2n-bignum,
// x86_att/p256/bignum_montmul_p256.S. See third_party/s2n-bignum/LICENSE.
// Expanded for System V and translated to Varemara assembly.
// Requires both BMI2 and ADX.
// Standard x86-64 ABI: RDI = z, RSI = x, RDX = y

.text
.global vr_bignum_montmul_p256
vr_bignum_montmul_p256:
	endbr64

// Save more registers to play with
	push rbx
	push r12
	push r13
	push r14
	push r15

// Copy y into a safe register to start with
	mov rcx, rdx

// Do row 0 computation, which is a bit different:
// set up initial window [r12,r11,r10,r9,r8] = y[0] * x
// Unlike later, we only need a single carry chain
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

// Add row 1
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

// Montgomery reduce windows 0 and 1 together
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

// Add row 2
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

// Add row 3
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

// Montgomery reduce windows 2 and 3 together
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

// We now have a pre-reduced 5-word form [r8; r15;r14;r13;r12]
// Load [rax;r11;rbx;rdx;rcx] = 2^320 - p_256, re-using earlier numbers a bit
// Do [rax;r11;rbx;rdx;rcx] = [r8;r15;r14;r13;r12] + (2^320 - p_256)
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

// Now carry is set if r + (2^320 - p_256) >= 2^320, i.e. r >= p_256
// where r is the pre-reduced form. So conditionally select the
// output accordingly.
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, r9
	cmovb r15, r11

// Write back reduced value
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r14
	mov qword [rdi + 24], r15

// Restore registers and return
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbx
	ret
