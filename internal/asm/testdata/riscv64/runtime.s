// A program out of the assembly files of the runtime for RISC-V (std/runtime): it
// takes the places of the functions of Varemara that they call, checks what each
// function of them does, and ends with 42, or with the number of the check that
// went wrong.

.text

// fail(number) ends the program.
fail:
	li a7, 94
	ecall

// zeroContext(ctx, number) checks that the ten words at ctx are zero.
zeroContext:
	li t0, 10
.next:
	ld t1, [a0]
	addi a0, a0, 8
	bnez t1, .bad
	addi t0, t0, -1
	bnez t0, .next
	ret
.bad:
	mv a0, a1
	j fail

.global runtime_rt0
runtime_rt0: // (ctx, argc int32, argv)
	mv s1, a1
	mv s2, a2
	mv s3, a0
	li a0, 1
	andi t0, sp, 15 // the stack is aligned
	bnez t0, .bad
	bne s3, sp, .bad // the context lies at its top
	bnez s0, .bad
	mv a0, s3
	li a1, 2
	call zeroContext
	// Two arguments: the name of the program, and x.
	li a0, 3
	li t0, 2
	bne s1, t0, .bad
	ld t1, [s2 + 8]
	lbu t2, [t1]
	li t0, 120
	bne t2, t0, .bad
	ld t1, [s2 + 16]
	bnez t1, .bad

	call testMove
	call testZero
	call testCompare
	call testJump
	call testSyscall
	call testSpawn
	call testThread
	call testCall
	li a0, 42
.bad:
	j fail

// fill(p) writes 512 bytes that all differ from their neighbours.
fill:
	li t0, 0
	li t3, 512
.next:
	mul t1, t0, t0
	srli t2, t0, 3
	add t1, t1, t2
	slli t2, t0, 2
	add t1, t1, t2
	add t2, a0, t0
	sb t1, [t2]
	addi t0, t0, 1
	bltu t0, t3, .next
	ret

// same(a, b, number) compares 512 bytes one by one.
same:
	li t0, 512
.next:
	lbu t1, [a0]
	lbu t2, [a1]
	bne t1, t2, .bad
	addi a0, a0, 1
	addi a1, a1, 1
	addi t0, t0, -1
	bnez t0, .next
	ret
.bad:
	mv a0, a2
	j fail

// testMove copies s1 bytes over a distance of s2 bytes, forward and backward, from
// s5 bytes behind a multiple of 8.
testMove:
	addi sp, sp, -16
	sd ra, [sp]
	li s1, 0
.size:
	li s2, -40
.distance:
	andi s5, s1, 7 // every size of the last bytes has another start,
	add s5, s5, s2
	andi s5, s5, 7 // and so has every distance
	addi s5, s5, 100
	la s3, one
	la s4, two
	mv a0, s3
	call fill
	mv a0, s4
	call fill
	// What is right: byte by byte, over a third place.
	la t0, three
	add t1, s4, s5
	li t2, 0
.read:
	bgeu t2, s1, .write
	add t3, t1, t2
	lbu t4, [t3]
	add t3, t0, t2
	sb t4, [t3]
	addi t2, t2, 1
	j .read
.write:
	add t1, t1, s2
.writing:
	beqz t2, .written
	addi t2, t2, -1
	add t3, t0, t2
	lbu t4, [t3]
	add t3, t1, t2
	sb t4, [t3]
	j .writing
.written:
	add a1, s3, s5
	add a0, a1, s2
	mv a2, s1
	call vr_memmove
	mv a0, s3
	mv a1, s4
	li a2, 10
	call same
	addi s2, s2, 1
	li t0, 40
	ble s2, t0, .distance
	addi s1, s1, 1
	li t0, 100
	bltu s1, t0, .size
	ld ra, [sp]
	addi sp, sp, 16
	ret

// testZero makes s1 bytes zero, s2 bytes behind a multiple of 16.
testZero:
	addi sp, sp, -16
	sd ra, [sp]
	li s1, 0
.size:
	li s2, 0
.offset:
	la s3, one
	la s4, two
	mv a0, s3
	call fill
	mv a0, s4
	call fill
	add t0, s4, s2
	mv t1, s1
.write:
	beqz t1, .written
	sb zero, [t0]
	addi t0, t0, 1
	addi t1, t1, -1
	j .write
.written:
	add a0, s3, s2
	mv a1, s1
	call vr_memzero
	mv a0, s3
	mv a1, s4
	li a2, 20
	call same
	addi s2, s2, 1
	li t0, 9
	bleu s2, t0, .offset
	addi s1, s1, 1
	li t0, 210
	bltu s1, t0, .size
	ld ra, [sp]
	addi sp, sp, 16
	ret

// testCompare compares s1 bytes that differ in the byte s2 and in all behind it,
// where the larger bytes are on the other side. The memories lie at every distance
// from a multiple of 8.
testCompare:
	addi sp, sp, -16
	sd ra, [sp]
	li s1, 0
.size:
	li s2, 0
.place:
	la s3, one
	la s4, two
	andi t0, s2, 7
	add s3, s3, t0
	srli t0, s2, 3
	add t0, t0, s1
	andi t0, t0, 7
	add s4, s4, t0
	mv a0, s3
	call fill
	mv a0, s4
	call fill
	add t0, s3, s2
	add t1, s4, s2
	li t2, 0x7f // against 0x80: as numbers without a sign the second is larger
	sb t2, [t0]
	li t2, 0x80
	sb t2, [t1]
	addi t3, s2, 1
.behind:
	addi t0, t0, 1
	addi t1, t1, 1
	li t2, 255
	sb t2, [t0]
	sb zero, [t1]
	addi t3, t3, 1
	li t4, 80
	bltu t3, t4, .behind
	mv a0, s3
	mv a1, s4
	mv a2, s1
	call vr_memcmp
	mv s5, a0
	mv a0, s4
	mv a1, s3
	mv a2, s1
	call vr_memcmp
	mv t1, a0
	bltu s2, s1, .differ
	li a0, 30
	bnez s5, .bad
	bnez t1, .bad
	j .next
.bad:
	j fail
.differ:
	li a0, 31
	blez t1, .bad
	li a0, 32
	bgez s5, .bad
.next:
	addi s2, s2, 1
	li t0, 70
	bltu s2, t0, .place
	addi s1, s1, 1
	li t0, 70
	bltu s1, t0, .size
	ld ra, [sp]
	addi sp, sp, 16
	ret

// testJump jumps out of a function that changed every register.
testJump:
	addi sp, sp, -16
	sd ra, [sp]
	li s0, 100
	li s1, 101
	li s2, 102
	li s3, 103
	li s4, 104
	li s5, 105
	li s6, 106
	li s7, 107
	li s8, 108
	li s9, 109
	li s10, 110
	li s11, 111
	li t0, 200
	fcvt.d.l fs0, t0
	li t0, 201
	fcvt.d.l fs1, t0
	li t0, 202
	fcvt.d.l fs2, t0
	li t0, 203
	fcvt.d.l fs3, t0
	li t0, 204
	fcvt.d.l fs4, t0
	li t0, 205
	fcvt.d.l fs5, t0
	li t0, 206
	fcvt.d.l fs6, t0
	li t0, 207
	fcvt.d.l fs7, t0
	li t0, 208
	fcvt.d.l fs8, t0
	li t0, 209
	fcvt.d.l fs9, t0
	li t0, 210
	fcvt.d.l fs10, t0
	li t0, 211
	fcvt.d.l fs11, t0
	la a0, one
	call vr_jump_save
	beqz a0, .first
	mv t1, a0
	li a0, 40
	li t0, -7 // the value that the jump was given
	bne t1, t0, .bad
	addi a0, a0, 1 // 41
	li t0, 100
	bne s0, t0, .bad
	addi a0, a0, 1 // 42
	li t0, 101
	bne s1, t0, .bad
	addi a0, a0, 1 // 43
	li t0, 102
	bne s2, t0, .bad
	addi a0, a0, 1 // 44
	li t0, 103
	bne s3, t0, .bad
	addi a0, a0, 1 // 45
	li t0, 104
	bne s4, t0, .bad
	addi a0, a0, 1 // 46
	li t0, 105
	bne s5, t0, .bad
	addi a0, a0, 1 // 47
	li t0, 106
	bne s6, t0, .bad
	addi a0, a0, 1 // 48
	li t0, 107
	bne s7, t0, .bad
	addi a0, a0, 1 // 49
	li t0, 108
	bne s8, t0, .bad
	addi a0, a0, 1 // 50
	li t0, 109
	bne s9, t0, .bad
	addi a0, a0, 1 // 51
	li t0, 110
	bne s10, t0, .bad
	addi a0, a0, 1 // 52
	li t0, 111
	bne s11, t0, .bad
	li a0, 53
	fcvt.l.d t1, fs0, rtz
	li t0, 200
	bne t1, t0, .bad
	fcvt.l.d t1, fs1, rtz
	li t0, 201
	bne t1, t0, .bad
	fcvt.l.d t1, fs2, rtz
	li t0, 202
	bne t1, t0, .bad
	fcvt.l.d t1, fs3, rtz
	li t0, 203
	bne t1, t0, .bad
	fcvt.l.d t1, fs4, rtz
	li t0, 204
	bne t1, t0, .bad
	fcvt.l.d t1, fs5, rtz
	li t0, 205
	bne t1, t0, .bad
	fcvt.l.d t1, fs6, rtz
	li t0, 206
	bne t1, t0, .bad
	fcvt.l.d t1, fs7, rtz
	li t0, 207
	bne t1, t0, .bad
	fcvt.l.d t1, fs8, rtz
	li t0, 208
	bne t1, t0, .bad
	fcvt.l.d t1, fs9, rtz
	li t0, 209
	bne t1, t0, .bad
	fcvt.l.d t1, fs10, rtz
	li t0, 210
	bne t1, t0, .bad
	fcvt.l.d t1, fs11, rtz
	li t0, 211
	bne t1, t0, .bad
	li s0, 0
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail
.first:
	addi sp, sp, -2032
	li s0, 0
	fmv.d.x fs0, zero
	li s1, 0
	fmv.d.x fs1, zero
	li s2, 0
	fmv.d.x fs2, zero
	li s3, 0
	fmv.d.x fs3, zero
	li s4, 0
	fmv.d.x fs4, zero
	li s5, 0
	fmv.d.x fs5, zero
	li s6, 0
	fmv.d.x fs6, zero
	li s7, 0
	fmv.d.x fs7, zero
	li s8, 0
	fmv.d.x fs8, zero
	li s9, 0
	fmv.d.x fs9, zero
	li s10, 0
	fmv.d.x fs10, zero
	li s11, 0
	fmv.d.x fs11, zero
	la a0, one
	li a1, -7
	call vr_jump
	li a0, 54
	j fail

// testSyscall takes the stack of the thread from the system, with six arguments,
// and makes a call that fails.
testSyscall:
	addi sp, sp, -16
	sd ra, [sp]
	li a0, 222 // mmap(nil, 65536, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)
	li a1, 0
	li a2, 65536
	li a3, 3
	li a4, 0x22
	li a5, -1
	li a6, 0
	call vr_syscall
	mv t1, a0
	li a0, 60
	li t0, -4096
	bgtu t1, t0, .bad
	sd t1, [rel stack], t2
	li t0, 65536
	add t0, t1, t0
	sd t1, [t0 - 8] // the whole block is there
	li a0, 57 // close(1000)
	li a1, 1000
	call vr_syscall
	mv t1, a0
	li a0, 61
	li t0, -9 // EBADF
	bne t1, t0, .bad
	li a0, 222 // mmap(nil, 65536, PROT_READ, MAP_PRIVATE, 1000, 0): the fifth argument is seen
	li a1, 0
	li a2, 65536
	li a3, 1
	li a4, 2
	li a5, 1000
	li a6, 0
	call vr_syscall
	mv t1, a0
	li a0, 62
	li t0, -9
	bne t1, t0, .bad
	li a0, 222 // mmap(nil, 65536, PROT_READ, MAP_PRIVATE|MAP_ANONYMOUS, -1, 1): and the sixth
	li a1, 0
	li a2, 65536
	li a3, 1
	li a4, 0x22
	li a5, -1
	li a6, 1
	call vr_syscall
	mv t1, a0
	li a0, 63
	li t0, -22 // EINVAL
	bne t1, t0, .bad
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail

// testSpawn starts a process that closes what is not open and then ends with 5,
// and one that runs a program that is not there, which ends with 127.
testSpawn:
	addi sp, sp, -16
	sd ra, [sp]
	la s1, calls
	li s2, 0x0500
	call spawned
	addi s1, s1, 80
	li s2, 0x7f00
	call spawned
	ld ra, [sp]
	addi sp, sp, 16
	ret

// spawned starts a process with the two calls at s1, which ends with the status
// s2.
spawned:
	addi sp, sp, -16
	sd ra, [sp]
	mv a0, s1
	li a1, 2
	call vr_spawn
	mv a1, a0
	li a0, 70
	blez a1, .bad
	li a0, 260 // wait4(pid, &status, 0, nil)
	la a2, status
	li a3, 0
	li a4, 0
	call vr_syscall
	li a0, 71
	lw t1, [rel status]
	bne t1, s2, .bad
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail

// testThread starts a thread and waits for what it writes.
testThread:
	addi sp, sp, -16
	sd ra, [sp]
	ld a0, [rel stack]
	li a1, 65536
	li a2, 1234
	call vr_thread_start
	mv t1, a0
	li a0, 80
	blez t1, .bad
.wait:
	li a0, 124 // sched_yield
	call vr_syscall
	ld t1, [rel done]
	beqz t1, .wait
	fence r, rw
	li a0, 81
	li t0, 1234
	bne t1, t0, .bad
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail

.global runtime_threadMain
runtime_threadMain: // (ctx, arg)
	addi sp, sp, -16
	sd ra, [sp]
	sd a1, [sp + 8]
	addi t1, sp, 16
	mv t2, a0
	li a0, 82
	bne t1, t2, .bad
	andi t0, t1, 15
	bnez t0, .bad
	mv a0, t1
	li a1, 83
	call zeroContext
	ld a1, [sp + 8]
	fence rw, w
	sd a1, [rel done], t0
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail

// testCall calls a function through reflect with nine words and nine floats: seven
// words are in registers behind the context, and what is left of both is on the stack in
// the order of the words. The words of the stack are more than the registers of the
// call, and an odd number, so the function sees whether it is aligned.
testCall:
	addi sp, sp, -16
	sd ra, [sp]
	mv s4, s1
	la a0, one
	la a1, frame
	call vr_reflect_call
	li a0, 90
	bne s1, s4, .bad // which vr_reflect_call uses
	ld t1, [rel frame + 40]
	li t0, 77
	bne t1, t0, .bad
	li a0, 91
	fld fa1, [rel frame + 48], t0
	fcvt.l.d t1, fa1
	li t0, 9
	bne t1, t0, .bad
	ld ra, [sp]
	addi sp, sp, 16
	ret
.bad:
	j fail

// called checks what it gets, and gives 77 and the ninth float.
called:
	la t0, one
	mv t1, a0
	li a0, 92
	bne t0, t1, .bad
	andi t0, sp, 15
	li a0, 93
	bnez t0, .bad
	li a0, 94
	li t0, 1
	bne a1, t0, .bad
	li t0, 7
	bne a7, t0, .bad
	li a0, 95
	ld t1, [sp]
	li t0, 8
	bne t0, t1, .bad
	ld t1, [sp + 8]
	li t0, 9
	bne t0, t1, .bad
	li a0, 96
	fcvt.l.d t1, fa7
	li t0, 8
	bne t0, t1, .bad
	fld fa0, [sp + 16]
	li a0, 77
	ret
.bad:
	j fail

.data
	.align 8
frame:
	.quad called, 0, 18, words, classes, 0, 0
words:
	.quad 1, 2, 3, 4, 5, 6, 7, 8, 9
	.quad 0x3ff0000000000000, 0, 0, 0, 0, 0, 0, 0x4020000000000000, 0x4022000000000000
classes:
	.byte 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1
	.align 8
calls:
	.quad 57, 1000, 0, 0, 0 // close
	.quad 94, 5, 0, 0, 0 // exit_group
	.quad 57, 1000, 0, 0, 0
	.quad 221, nothing, nothing, nothing, 0 // execve
nothing: .quad 0
.bss
	.align 4096
one: .zero 520
	.align 8
two: .zero 520
	.align 8
three: .zero 512
stack: .zero 8
done: .zero 8
status: .zero 8
