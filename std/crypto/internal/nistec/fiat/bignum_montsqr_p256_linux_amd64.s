// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0 OR ISC OR MIT-0
//
// Adapted under ISC from AWS-LC 5.16.0, s2n-bignum,
// x86_att/p256/bignum_montsqr_p256.S. See third_party/s2n-bignum/LICENSE.
// Expanded for System V and translated to Varemara assembly.
// Requires both BMI2 and ADX.
// Standard x86-64 ABI: RDI = z, RSI = x

.text
.global vr_bignum_montsqr_p256
vr_bignum_montsqr_p256:
	endbr64

// Save more registers to play with
	push rbx
	push rbp
	push r12
	push r13
	push r14
	push r15

// Compute [r15;r8] = [00] which we use later, but mainly
// set up an initial window [r14;...;r9] = [23;03;01]
	mov rdx, qword [rsi]
	mulx r15, r8, rdx
	mulx r10, r9, qword [rsi + 8]
	mulx r12, r11, qword [rsi + 24]
	mov rdx, qword [rsi + 16]
	mulx r14, r13, qword [rsi + 24]

// Clear our zero register, and also initialize the flags for the carry chain
	xor ebp, ebp

// Chain in the addition of 02 + 12 + 13 to that window (no carry-out possible)
// This gives all the "heterogeneous" terms of the squaring ready to double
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

// Double and add to the 00 + 11 + 22 + 33 terms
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

// First two waves of Montgomery reduction. Consolidate the double carries
// in r9 and propagate up to the top in r8, which is no longer needed otherwise.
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

// Now two more steps of Montgomery reduction, again with r8 = top carry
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

// Load [rax;r11;rbp;rdx;rcx] = 2^320 - p_256, re-using earlier numbers a bit
// Do [rax;r11;rbp;rdx;rcx] = [r8;r15;r14;r13;r12] + (2^320 - p_256)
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

// Now carry is set if r + (2^320 - p_256) >= 2^320, i.e. r >= p_256
// where r is the pre-reduced form. So conditionally select the
// output accordingly.
	cmovb r12, rcx
	cmovb r13, rdx
	cmovb r14, rbp
	cmovb r15, r11

// Write back reduced value
	mov qword [rdi], r12
	mov qword [rdi + 8], r13
	mov qword [rdi + 16], r14
	mov qword [rdi + 24], r15

// Restore saved registers and return
	pop r15
	pop r14
	pop r13
	pop r12
	pop rbp
	pop rbx
	ret
