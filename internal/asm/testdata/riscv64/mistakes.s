// Every kind of mistake that a file for RISC-V can have of its own, one a line.

main:
	frob a0, 1
	syscall
	c.nop
	mv a0, 1
	mov a0, a1
	mv x10, a1
	addi a0, a1, 2048
	addi a0, a1, 0xffffffffffffffff
	addi a0, a1, a2
	add a0, a1, 5
	add a0, a1, fa2
	fadd.d fa0, fa1, a2
	fadd.d fa0, fa1, fa2, rxx
	fadd.d fa0, fa1, fa2, rw
	lui a0, 0x100000
	lui a0, -1
	slli a0, a1, 64
	srliw a0, a1, 32
	li a0, 5000000000000000000000
	li a0, 1.5
	li a0, main
	ld a0, 8(a1)
	ld a0, [fa1]
	ld a0, [5]
	ld a0, [name]
	ld a0, [a1
	ld a0, [a1 + a2]
	ld a0, [a1, 8]
	ld a0, [a1 + 2048]
	ld a0, [a1 + 0x100000000]
	ld a0, [rel 5]
	ld a0, [rel a1]
	ld a0, [rel main + a1]
	ld a0, [rel main, 8]
	ld a0, [rel .nowhere]
	ld a0, rel
	ld a0, main
	ld zero, [rel main]
	sd a0, [rel main]
	sd a0, [rel main], a0
	sd a0, [rel main], zero
	sd a0, [a1], t0
	fld fa0, [rel main]
	la a0, 5
	la zero, main
	lr.d a0, [a1 + 8]
	lr.d a0, [rel main]
	add a0, a1, "a2"
	add a0, a1 a2
	add a0, a1,
	add a0, a1
	j .nowhere
	j main + 4
	j a0
	j other
	jal [a0]
	call main + 4
	call a0
	beqz a0, other
	beq a0, main
	fence rw
	fence wr, rw
	fence 5, rw
	addi a0, a1, 1 ; a comment
	addi a0, a1, #1
	5
a3: ret
sp: ret
fp: ret
ft0: ret
rel: ret
rw: ret
main:
	.code32
	.code64
	.long a0
	.global a0
.odd:
	.byte 1
	ret
	.align 4
	beqz a0, .away
	ret
	.zero 4096
.away:
	beqz a0, main
	j .odd
.rodata
	ret
.data
	.quad 1.5
