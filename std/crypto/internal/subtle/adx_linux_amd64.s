.text
.global vr_crypto_has_adx_bmi2
vr_crypto_has_adx_bmi2:
	push rbx
	xor eax, eax
	cpuid
	cmp eax, 7
	jb .absent
	mov eax, 7
	xor ecx, ecx
	cpuid
	// Leaf 7, subleaf 0, EBX bits 8 (BMI2) and 19 (ADX).
	and ebx, 0x80100
	xor eax, eax
	cmp ebx, 0x80100
	sete al
	pop rbx
	ret
.absent:
	xor eax, eax
	pop rbx
	ret
