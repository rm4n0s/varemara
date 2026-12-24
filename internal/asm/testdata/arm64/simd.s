// The instructions for vectors (SPEC §14.3): the registers with an arrangement, an
// element of one, and the table of a tbl. The instructions for AES, SHA and the
// product without carries are for a processor that has them (SPEC §5.4).

.text
.global sum
sum: // (p *float32, n int) float32, for a multiple of 4
	movi v0.16b, #0
.next:
	ldr q1, [x0], 16
	fadd v0.4s, v0.4s, v1.4s
	subs x1, x1, 4
	b.ne .next
	faddp v0.4s, v0.4s, v0.4s
	faddp v0.4s, v0.4s, v0.4s
	ret

moves:
	orr v1.16b, v2.16b, v2.16b
	dup v3.4s, w4
	dup v3.2d, v4.d[1]
	ins v5.b[15], w6
	ins v5.h[0], v6.h[7]
	umov w7, v8.s[3]
	umov x7, v8.d[1]
	ext v0.16b, v1.16b, v2.16b, #15
	tbl v0.16b, { v1.16b }, v2.16b
	tbl v0.16b, {v31.16b, v0.16b}, v2.16b

elements:
	add v0.2d, v1.2d, v2.2d
	cmhi v0.8h, v1.8h, v2.8h
	bsl v0.16b, v1.16b, v2.16b
	shl v0.8h, v1.8h, 15
	sshr v0.2d, v1.2d, #64
	ushll v0.8h, v1.8b, 0
	ushll2 v0.8h, v1.16b, 0
	xtn v0.8b, v1.8h
	xtn2 v0.16b, v1.8h
	fcvtzs v0.4s, v1.4s

crypto:
	aese v0.16b, v1.16b
	aesmc v0.16b, v0.16b
	pmull v0.1q, v1.1d, v2.1d
	pmull2 v0.1q, v1.2d, v2.2d
	sha256h q0, q1, v2.4s
	sha1su1 v0.4s, v1.4s
