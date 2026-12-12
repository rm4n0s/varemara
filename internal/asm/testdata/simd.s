// Vectors: the registers of 256 bits, the sizes of memory that they bring, and
// names in their operands.

.global features
features: // (leaf, sub uint32, out *[4]uint32)
	push rbx
	mov r8, rdx
	mov eax, edi
	mov ecx, esi
	cpuid
	mov [r8], eax
	mov [r8 + 4], ebx
	mov [r8 + 8], ecx
	mov [r8 + 12], edx
	pop rbx
	ret

.global state
state: // () uint32
	xor ecx, ecx
	xgetbv
	ret

.global count // (s *byte, n int, c byte) int, for n a multiple of 32
count:
	vmovd xmm0, edx
	vpbroadcastb ymm0, xmm0
	xor eax, eax
	jmp .test
.next:
	vpcmpeqb ymm1, ymm0, ymmword [rdi + rsi]
	vpmovmskb ecx, ymm1
	popcnt ecx, ecx
	add rax, rcx
.test:
	sub rsi, 32
	jns .next
	vzeroupper
	ret

reverse:
	movdqu xmm0, [rdi]
	pshufb xmm0, [rel order]
	paddb xmm0, xmmword [rel order + 16]
	vpalignr ymm1, ymm2, [rel order], 4
	vcvtpd2ps xmm1, ymmword [rel order]
	vcvtpd2ps xmm1, xmmword [rdi + rax*8]
	movups xmmword [rdi], xmm0
	ret

.rodata
.align 16
order: .byte 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0
.zero 16
