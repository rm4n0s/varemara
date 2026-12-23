// The mistakes with the registers of vectors, one a line.
main:
	add v0.4s, v1.4s, v2.8h
	add v0.4s, v1.4s, d2
	add v0.4s, v1.4s, x2
	add v0.5s, v1.5s, v2.5s
	add v0, v1, v2
	add v32.4s, v1.4s, v2.4s
	mul v0.2d, v1.2d, v2.2d
	shl v0.8h, v1.8h, 16
	ushr v0.8h, v1.8h, 0
	dup v0.4s, x1
	ins v0.s, w1
	ins v0.s[4], w1
	ins v0.s[-1], w1
	ins v0.s[1.5], w1
	ins v0.s[1, w1
	ins v0.s[x1], w1
	umov w0, v1.d[0]
	tbl v0.16b, {}, v1.16b
	tbl v0.16b, {v1.16b, v3.16b}, v1.16b
	tbl v0.16b, {v1.4s}, v1.16b
	tbl v0.16b, {v1.16b, v2.16b, v3.16b}, v1.16b
	tbl v0.16b, {v1.16b v2.16b}, v1.16b
	tbl v0.16b, v1.16b, v1.16b
	{v1.16b}
	movi v0.16b, 256
	ldr v0.16b, [x0]
	ldr x0, [v1.2d]
v1.4s: ret
v1.s: ret
