// Mistakes with vectors, one a line.

main:
	paddd ymm1, ymm2
	vpaddd ymm1, ymm2
	vpaddd ymm1, ymm2, xmm3
	vpaddd ymm1, ymm2, xmmword [rax]
	vcvtpd2ps xmm1, [rax]
	mov eax, xmmword [rax]
	pshufd xmm1, xmm2
	pshufd xmm1, xmm2, 256
	cmpps xmm1, xmm2, 8
	vpermilpd ymm1, ymm2, 3
	movaps xmm16, xmm1
	vmovaps [ymm1], ymm2
	vpaddd xmm1, xmm2, xmm3, xmm4, xmm5
	pxor xmm0, xmm0, xmm0
	lock paddd [rax], xmm1
xmmword: ret
ymm3: ret
.code32
	vpxor xmm0, xmm0, xmm0
