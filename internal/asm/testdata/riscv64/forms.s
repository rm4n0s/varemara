// Every form of an operand, and every way to write one.

first:
	ret
main:
	nop
	li a0, 10
	li a0, 0x10
	li a0, 0b101
	li a0, 0o17
	li a0, 65_536
	li a0, -1
	li a0, 0xffffffffffffffff // as 64 bits, so -1
	li a0, 0x80000000
	addi a0, a0, -2048
	lui a0, 0xfffff
	auipc a0, 1
	mv fp, sp
	mv zero, t6
	slli a0, a1, 63
	sraiw a0, a1, 31
	sext.w a0, a1
	sgtz a0, a1
	mulhsu s10, s11, tp

	ld a0, [a1]
	ld a0, [sp + 8]
	ld a0, [a1 - 8]
	ld a0, [a1 + 16 - 8]
	ld a0, [a1 + 2047]
	ld a0, [a1 - 2048]
	lbu a0, [gp]
	sd a0, [a1 + 2047]
	sb zero, [a1 - 2048]
	fld fa0, [a1 + 8]
	fsw ft11, [a1 - 4]
	lr.d.aqrl a0, [a1]
	sc.d.rl a0, a2, [a1]
	amoadd.w.aqrl zero, a2, [a1]

	fadd.d fa0, fa1, fa2
	fadd.d fa0, fa1, fa2, rtz
	fcvt.w.d a0, fa0, rtz
	fcvt.lu.s a0, fa0, dyn
	fcvt.d.w fa0, a0
	fmadd.s fs0, fs1, fs2, fs3, rmm
	fence
	fence rw, w
	fence iorw, iorw
	fence i, o
	fence.i
	ecall
	ebreak
	unimp

	la a0, table
	la a0, table + 8
	la a0, other + 4096 - 8
	ld a1, [rel table]
	lbu a1, [rel other + 3]
	lw a1, [rel other - 4]
	sd a1, [rel table + 8], t0
	sb zero, [rel other], t1
	flw fa1, [rel other], t2
	fsd fa1, [rel table], t3
	la a0, .far
	la a0, main.far
	la a0, first + 4
	ld t5, [rel .number]
	la a0, rne // no way to round here, and below no letters of a fence
	call rw

	j first
	j .far
	j .near
	beq a0, a1, .far
	bltu a0, a1, first
	bgt a0, a1, .near
	bleu a0, a1, .near
	beqz a0, .near
	blez a0, first
	jal .far
	jal t0, .far
	jr t3
	jalr t4
	jalr t0, t1, -4
	call first
	call after
	call other
	call helper.part
	tail other
.near:
	j .near
	bnez a0, .near
	j first
	.zero 200
	j .near
.far:	ret
	.align 8
.number: .quad 0x123456789abcdef0, first, .far

after:
.loop: j .loop
	j main.far
	j main

.section .text.unlikely
	call main
	tail after
	j .cold
.cold: ret

.data
table: .quad 1, 2
