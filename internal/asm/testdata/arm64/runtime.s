// A program out of the assembly files of the runtime for arm64 (std/runtime): it
// takes the places of the functions of Varemara that they call, checks what each
// function of them does, and ends with 42, or with the number of the check that
// went wrong.

.text

// fail(number) ends the program.
fail:
	mov w8, 94
	svc 0

// zeroContext(ctx, number) checks that the ten words at ctx are zero.
zeroContext:
	mov x2, 10
.next:
	ldr x3, [x0], 8
	cbnz x3, .bad
	subs x2, x2, 1
	b.ne .next
	ret
.bad:
	mov x0, x1
	b fail

.global runtime_rt0
runtime_rt0: // (ctx, argc int32, argv)
	mov x19, x1
	mov x20, x2
	mov x21, sp
	mov x22, x0
	mov w0, 1
	tst x21, 15 // the stack is aligned
	b.ne fail
	cmp x21, x22 // the context lies at its top
	b.ne fail
	cbnz x29, fail
	mov x0, x22
	mov x1, 2
	bl zeroContext
	// Two arguments: the name of the program, and x.
	mov w0, 3
	cmp w19, 2
	b.ne fail
	ldr x1, [x20, 8]
	ldrb w2, [x1]
	cmp w2, 120
	b.ne fail
	ldr x1, [x20, 16]
	cbnz x1, fail

	bl testMove
	bl testZero
	bl testCompare
	bl testJump
	bl testSyscall
	bl testSpawn
	bl testThread
	mov w0, 42
	b fail

// fill(p) writes 512 bytes that all differ from their neighbours.
fill:
	mov x1, 0
.next:
	mul w2, w1, w1
	add w2, w2, w1, lsr 3
	add w2, w2, w1, lsl 2
	strb w2, [x0, x1]
	add x1, x1, 1
	cmp x1, 512
	b.lo .next
	ret

// same(a, b, number) compares 512 bytes one by one.
same:
	mov x3, 0
.next:
	ldrb w4, [x0, x3]
	ldrb w5, [x1, x3]
	cmp w4, w5
	b.ne .bad
	add x3, x3, 1
	cmp x3, 512
	b.lo .next
	ret
.bad:
	mov x0, x2
	b fail

// testMove copies x19 bytes over a distance of x20 bytes, forward and backward.
testMove:
	str x30, [sp, -16]!
	mov x19, 0
.size:
	mov x20, -70
.distance:
	adrp x21, one
	add x21, x21, :lo12:one
	adrp x22, two
	add x22, x22, :lo12:two
	mov x0, x21
	bl fill
	mov x0, x22
	bl fill
	// What is right: byte by byte, over a third place.
	adrp x3, three
	add x3, x3, :lo12:three
	add x4, x22, 100
	mov x5, 0
.read:
	cmp x5, x19
	b.hs .write
	ldrb w6, [x4, x5]
	strb w6, [x3, x5]
	add x5, x5, 1
	b .read
.write:
	add x4, x4, x20
.writing:
	cbz x5, .written
	sub x5, x5, 1
	ldrb w6, [x3, x5]
	strb w6, [x4, x5]
	b .writing
.written:
	add x1, x21, 100
	add x0, x1, x20
	mov x2, x19
	bl vr_memmove
	mov x0, x21
	mov x1, x22
	mov x2, 10
	bl same
	add x20, x20, 1
	cmp x20, 70
	b.le .distance
	add x19, x19, 1
	cmp x19, 210
	b.lo .size
	ldr x30, [sp], 16
	ret

// testZero makes x19 bytes zero, x20 bytes behind a multiple of 16.
testZero:
	str x30, [sp, -16]!
	mov x19, 0
.size:
	mov x20, 0
.offset:
	adrp x21, one
	add x21, x21, :lo12:one
	adrp x22, two
	add x22, x22, :lo12:two
	mov x0, x21
	bl fill
	mov x0, x22
	bl fill
	add x4, x22, x20
	mov x5, x19
.write:
	cbz x5, .written
	sub x5, x5, 1
	strb wzr, [x4, x5]
	b .write
.written:
	add x0, x21, x20
	mov x1, x19
	bl vr_memzero
	mov x0, x21
	mov x1, x22
	mov x2, 20
	bl same
	add x20, x20, 1
	cmp x20, 16
	b.ls .offset
	add x19, x19, 1
	cmp x19, 210
	b.lo .size
	ldr x30, [sp], 16
	ret

// testCompare compares x19 bytes that differ in the byte x20 and in all behind
// it, where the larger bytes are on the other side.
testCompare:
	str x30, [sp, -16]!
	mov x19, 0
.size:
	mov x20, 0
.place:
	adrp x21, one
	add x21, x21, :lo12:one
	adrp x22, two
	add x22, x22, :lo12:two
	mov x0, x21
	bl fill
	mov x0, x22
	bl fill
	mov w1, 0x7f // against 0x80: as numbers without a sign the second is larger
	strb w1, [x21, x20]
	mov w1, 0x80
	strb w1, [x22, x20]
	add x3, x20, 1
.behind:
	mov w1, 255
	strb w1, [x21, x3]
	strb wzr, [x22, x3]
	add x3, x3, 1
	cmp x3, 140
	b.lo .behind
	mov x0, x21
	mov x1, x22
	mov x2, x19
	bl vr_memcmp
	mov x23, x0
	mov x0, x22
	mov x1, x21
	mov x2, x19
	bl vr_memcmp
	cmp x20, x19
	b.lo .differ
	mov w1, w0
	mov w0, 30
	cbnz x23, fail
	cbnz w1, fail
	b .next
.differ:
	cmp x0, 0
	mov w0, 31
	b.le fail
	cmp x23, 0
	mov w0, 32
	b.ge fail
.next:
	add x20, x20, 1
	cmp x20, 130
	b.lo .place
	add x19, x19, 1
	cmp x19, 130
	b.lo .size
	ldr x30, [sp], 16
	ret

// testJump jumps out of a function that changed every register.
testJump:
	str x30, [sp, -16]!
	mov x19, 19
	mov x20, 20
	mov x21, 21
	mov x22, 22
	mov x23, 23
	mov x24, 24
	mov x25, 25
	mov x26, 26
	mov x27, 27
	mov x28, 28
	mov x29, 29
	fmov d8, 8.0
	fmov d9, 9.0
	fmov d10, 10.0
	fmov d11, 11.0
	fmov d12, 12.0
	fmov d13, 13.0
	fmov d14, 14.0
	fmov d15, 15.0
	adrp x0, one
	add x0, x0, :lo12:one
	bl vr_jump_save
	cbz w0, .first
	mov w1, w0
	mov w0, 40
	cmn w1, 7 // the value that the jump was given
	b.ne fail
	add x1, x19, x20, lsl 1
	add x1, x1, x21, lsl 2
	add x1, x1, x22, lsl 3
	add x1, x1, x23, lsl 4
	add x1, x1, x24, lsl 5
	add x1, x1, x25, lsl 6
	add x1, x1, x26, lsl 7
	add x1, x1, x27, lsl 8
	add x1, x1, x28, lsl 9
	add x1, x1, x29, lsl 10
	mov x2, 57327 // 19 + 2*20 + 4*21 + ... + 1024*29
	cmp x1, x2
	b.ne fail
	mov w0, 41
	fmov d0, 8.0
	fmov d1, 1.0
	fcmp d8, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d9, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d10, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d11, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d12, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d13, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d14, d0
	b.ne fail
	fadd d0, d0, d1
	fcmp d15, d0
	b.ne fail
	mov x29, 0
	ldr x30, [sp], 16
	ret
.first:
	sub sp, sp, 4080
	mov x19, 0
	mov x20, 0
	mov x21, 0
	mov x22, 0
	mov x23, 0
	mov x24, 0
	mov x25, 0
	mov x26, 0
	mov x27, 0
	mov x28, 0
	mov x29, 0
	fmov d8, xzr
	fmov d9, xzr
	fmov d10, xzr
	fmov d11, xzr
	fmov d12, xzr
	fmov d13, xzr
	fmov d14, xzr
	fmov d15, xzr
	adrp x0, one
	add x0, x0, :lo12:one
	mov w1, -7
	bl vr_jump
	mov w0, 43
	b fail

// testSyscall takes the stack of the thread from the system, with six arguments,
// and makes a call that fails.
testSyscall:
	str x30, [sp, -16]!
	mov x0, 222 // mmap(nil, 65536, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)
	mov x1, 0
	mov x2, 65536
	mov x3, 3
	mov x4, 0x22
	mov x5, -1
	mov x6, 0
	bl vr_syscall
	mov x1, x0
	mov w0, 50
	cmn x1, 4096
	b.hi fail
	adrp x2, stack
	str x1, [x2, :lo12:stack]
	mov x2, 65536
	add x2, x1, x2
	str x1, [x2, -8] // the whole block is there
	mov x0, 57 // close(1000)
	mov x1, 1000
	bl vr_syscall
	mov x1, x0
	mov w0, 51
	cmn x1, 9 // EBADF
	b.ne fail
	ldr x30, [sp], 16
	ret

// testSpawn starts a process that closes what is not open and then ends with 5,
// and one that runs a program that is not there, which ends with 127.
testSpawn:
	str x30, [sp, -16]!
	adrp x19, calls
	add x19, x19, :lo12:calls
	mov w20, 0x0500
	bl spawned
	add x19, x19, 120
	mov w20, 0x7f00
	bl spawned
	ldr x30, [sp], 16
	ret

// spawned starts a process with the two calls behind the first row at x19, which ends with the status
// w20.
spawned:
	str x30, [sp, -16]!
	mov x0, x19
	mov x1, 2
	bl vr_spawn
	mov x1, x0
	mov w0, 60
	cmp x1, 0
	b.le fail
	mov x0, 260 // wait4(pid, &status, 0, nil)
	adrp x2, status
	add x2, x2, :lo12:status
	mov x3, 0
	mov x4, 0
	bl vr_syscall
	mov w0, 61
	adrp x2, status
	ldr w1, [x2, :lo12:status]
	cmp w1, w20
	b.ne fail
	ldr x30, [sp], 16
	ret

// testThread starts a thread and waits for what it writes.
testThread:
	str x30, [sp, -16]!
	adrp x0, stack
	ldr x0, [x0, :lo12:stack]
	mov x1, 65536
	mov x2, 1234
	bl vr_thread_start
	mov x1, x0
	mov w0, 70
	cmp x1, 0
	b.le fail
	adrp x19, done
	add x19, x19, :lo12:done
.wait:
	mov x0, 124 // sched_yield
	bl vr_syscall
	ldar x1, [x19]
	cbz x1, .wait
	mov w0, 71
	cmp x1, 1234
	b.ne fail
	ldr x30, [sp], 16
	ret

.global runtime_threadMain
runtime_threadMain: // (ctx, arg)
	stp x29, x30, [sp, -32]!
	str x1, [sp, 16]
	mov w2, w0
	mov x3, sp
	add x3, x3, 32
	mov w0, 72
	cmp w2, w3
	b.ne fail
	tst x3, 15
	b.ne fail
	mov x0, x3
	mov x1, 73
	bl zeroContext
	ldr x1, [sp, 16]
	adrp x2, done
	add x2, x2, :lo12:done
	stlr x1, [x2]
	ldp x29, x30, [sp], 32
	ret

.data
	.align 8
calls:
	.quad 0, 0, 0, 0, 0 // room for vr_spawn
	.quad 57, 1000, 0, 0, 0 // close
	.quad 94, 5, 0, 0, 0 // exit_group
	.quad 0, 0, 0, 0, 0
	.quad 57, 1000, 0, 0, 0
	.quad 221, nothing, nothing, nothing, 0 // execve
nothing: .quad 0
.bss
	.align 4096
one: .zero 512
two: .zero 512
three: .zero 512
stack: .zero 8
done: .zero 8
status: .zero 8
