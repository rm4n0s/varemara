// What the layer for Linux (os_sys_linux.vare) cannot say in Varemara: system
// calls, a jump back to a function that still runs, and the copying of
// memory with the registers of 128 bits that every arm64 processor has. The
// functions follow the C calling convention of the system (SPEC §14.3).

.text

// vr_syscall(n, a, b, c, d, e, f uintptr) int makes the system call n, whose
// number the kernel takes in x8. It keeps every register but x0.
.global vr_syscall
vr_syscall:
	mov x8, x0
	mov x0, x1
	mov x1, x2
	mov x2, x3
	mov x3, x4
	mov x4, x5
	mov x5, x6
	svc 0
	ret

// vr_spawn(calls *SpawnCall, n uintptr) int starts a process that makes the n
// system calls one after the other, the last of which is execve, and returns
// its number, or an error number with its sign changed. Each is five words:
// the number of the call and four arguments. The row at calls is no call but
// room for the new process; the n calls stand behind it.
//
// The process shares the memory of the caller, whose thread waits until the
// other program runs or the process has ended (CLONE_VM and CLONE_VFORK, with
// SIGCHLD at its end). So it touches nothing but its registers and the list,
// and it needs no stack. A call that fails, other than a close, ends the
// process: the number of the call in the list becomes what the kernel
// returned, which is how the caller knows.
//
// The caller has blocked every signal. The process first gives each signal
// that has a handler its default action, since the handlers are the caller's
// code, with the caller's memory, and leaves the ones that are ignored: what
// clearSignalHandlers of Go's runtime does (runtime/signal_unix.go), with the
// question to the system for each signal that posix_spawn of the C libraries
// asks. A call of the list then gives it the mask that the caller had.
.global vr_spawn
vr_spawn:
	mov x9, x0                  // registers that the kernel keeps
	mov x10, x1
	mov w0, 0x4111
	mov x1, 0
	mov x2, 0
	mov x3, 0
	mov x4, 0
	mov w8, 220                 // clone
	svc 0
	cbz x0, .child
	ret
.child:
	mov w12, 1                  // the signals 1 to 64
.signal:
	mov w0, w12
	mov x1, 0
	mov x2, x9
	mov x3, 8
	mov w8, 134                 // rt_sigaction: what is its action?
	svc 0
	cbnz x0, .other
	ldr x11, [x9]
	cmp x11, 1                  // 0 is the default action, 1 ignoring
	b.ls .other
	stp xzr, xzr, [x9]
	mov w0, w12
	mov x1, x9
	mov x2, 0
	mov x3, 8
	mov w8, 134                 // rt_sigaction: the default one
	svc 0
.other:
	add w12, w12, 1
	cmp w12, 64
	b.ls .signal
	add x9, x9, 40
.call:
	ldp x8, x0, [x9]
	ldp x1, x2, [x9, 16]
	ldr x3, [x9, 32]
	svc 0
	cmn x0, 4096
	b.ls .next
	ldr x11, [x9]
	cmp x11, 57                 // close: nothing was there
	b.eq .next
	str x0, [x9]
	mov w0, 127
	mov w8, 94                  // exit_group
	svc 0
	udf 0
.next:
	add x9, x9, 40
	subs x10, x10, 1
	b.ne .call
	udf 0

// vr_jump_save(buf *JumpBuf) int32 stores the registers that a function
// keeps for its caller, the address that it returns to (x30) and the stack, and
// returns 0.
.global vr_jump_save
vr_jump_save:
	stp x19, x20, [x0]
	stp x21, x22, [x0, 16]
	stp x23, x24, [x0, 32]
	stp x25, x26, [x0, 48]
	stp x27, x28, [x0, 64]
	stp x29, x30, [x0, 80]
	stp d8, d9, [x0, 96]
	stp d10, d11, [x0, 112]
	stp d12, d13, [x0, 128]
	stp d14, d15, [x0, 144]
	mov x9, sp
	str x9, [x0, 160]
	mov w0, 0
	ret

// vr_jump(buf *JumpBuf, value int32) returns value from the vr_jump_save
// that filled buf.
.global vr_jump
vr_jump:
	ldp x19, x20, [x0]
	ldp x21, x22, [x0, 16]
	ldp x23, x24, [x0, 32]
	ldp x25, x26, [x0, 48]
	ldp x27, x28, [x0, 64]
	ldp x29, x30, [x0, 80]
	ldp d8, d9, [x0, 96]
	ldp d10, d11, [x0, 112]
	ldp d12, d13, [x0, 128]
	ldp d14, d15, [x0, 144]
	ldr x9, [x0, 160]
	mov sp, x9
	mov w0, w1
	ret

// vr_memmove(dst, src unsafe.Pointer, n uintptr) copies n bytes, which may
// lie over each other. Up to 64 bytes are read before any is written, as two
// parts that may overlap. More are copied 64 at a time, from the end when dst
// lies behind the start of src, and the part that is left over was read
// before the rest could be written over it.
.global vr_memmove
vr_memmove:
	add x4, x1, x2              // the ends
	add x5, x0, x2
	cmp x2, 16
	b.lo .small
	cmp x2, 32
	b.hi .middle
	ldr q0, [x1]
	ldr q1, [x4, -16]
	str q0, [x0]
	str q1, [x5, -16]
	ret
.small:
	cmp x2, 8
	b.hs .eight
	cmp x2, 4
	b.hs .four
	cmp x2, 2
	b.hs .two
	cbz x2, .done
	ldrb w6, [x1]
	strb w6, [x0]
.done:
	ret
.two:
	ldrh w6, [x1]
	ldrh w7, [x4, -2]
	strh w6, [x0]
	strh w7, [x5, -2]
	ret
.four:
	ldr w6, [x1]
	ldr w7, [x4, -4]
	str w6, [x0]
	str w7, [x5, -4]
	ret
.eight:
	ldr x6, [x1]
	ldr x7, [x4, -8]
	str x6, [x0]
	str x7, [x5, -8]
	ret
.middle:
	cmp x2, 64
	b.hi .large
	ldp q0, q1, [x1]
	ldp q2, q3, [x4, -32]
	stp q0, q1, [x0]
	stp q2, q3, [x5, -32]
	ret

.large:
	sub x3, x0, x1
	cbz x3, .done
	cmp x3, x2
	b.lo .backward              // 0 < dst - src < n: from the end
	ldp q4, q5, [x4, -64]       // the last 64 bytes
	ldp q6, q7, [x4, -32]
.forward:
	ldp q0, q1, [x1]
	ldp q2, q3, [x1, 32]
	add x1, x1, 64
	stp q0, q1, [x0]
	stp q2, q3, [x0, 32]
	add x0, x0, 64
	sub x2, x2, 64
	cmp x2, 64
	b.hi .forward
	stp q4, q5, [x5, -64]
	stp q6, q7, [x5, -32]
	ret
.backward:
	ldp q4, q5, [x1]            // the first 64 bytes
	ldp q6, q7, [x1, 32]
.back:
	ldp q0, q1, [x4, -32]
	ldp q2, q3, [x4, -64]!
	stp q0, q1, [x5, -32]
	stp q2, q3, [x5, -64]!
	sub x2, x2, 64
	cmp x2, 64
	b.hi .back
	stp q4, q5, [x0]
	stp q6, q7, [x0, 32]
	ret

// vr_memzero(p unsafe.Pointer, n uintptr) makes n bytes zero.
.global vr_memzero
vr_memzero:
	add x2, x0, x1              // the end
	cmp x1, 16
	b.lo .small
	fmov d0, xzr                // all 128 bits of q0
	cmp x1, 64
	b.lo .sixteen
.next:
	stp q0, q0, [x0]
	stp q0, q0, [x0, 32]
	add x0, x0, 64
	sub x1, x1, 64
	cmp x1, 64
	b.hs .next
	stp q0, q0, [x2, -64]       // the rest, with some of the bytes before it
	stp q0, q0, [x2, -32]
	ret
.sixteen:
	str q0, [x0], 16
	sub x1, x1, 16
	cmp x1, 16
	b.hs .sixteen
	str q0, [x2, -16]
	ret
.small:
	cmp x1, 8
	b.lo .bytes
	str xzr, [x0]
	str xzr, [x2, -8]
	ret
.bytes:
	cbz x1, .done
	strb wzr, [x0], 1
	sub x1, x1, 1
	b .bytes
.done:
	ret

// vr_memcmp(a, b unsafe.Pointer, n uintptr) int compares bytes: a number
// below, equal to or above zero. From 8 bytes on they are compared as words,
// 16 bytes in a turn while there are so many. The first two words that differ
// have their bytes turned around, so that the first byte counts the most, and
// are compared as numbers.
.global vr_memcmp
vr_memcmp:
	cmp x2, 16
	b.lo .short
	add x7, x0, x2              // the ends
	add x8, x1, x2
.sixteen:
	ldp x3, x5, [x0], 16
	ldp x4, x6, [x1], 16
	cmp x3, x4
	b.ne .differ
	cmp x5, x6
	b.ne .second
	sub x2, x2, 16
	cmp x2, 16
	b.hs .sixteen
	cbz x2, .same
	ldp x3, x5, [x7, -16]       // the rest, with some of the bytes before it
	ldp x4, x6, [x8, -16]
	cmp x3, x4
	b.ne .differ
.second:
	mov x3, x5
	mov x4, x6
.differ:
	rev x3, x3
	rev x4, x4
	cmp x3, x4
	cset x0, hi
	csinv x0, x0, xzr, hs       // 1, 0 or -1
	ret
.short:
	cmp x2, 8
	b.lo .bytes
	ldr x3, [x0], 8
	ldr x4, [x1], 8
	cmp x3, x4
	b.ne .differ
	sub x2, x2, 8
.bytes:
	cbz x2, .same
	ldrb w3, [x0], 1
	ldrb w4, [x1], 1
	sub x2, x2, 1
	cmp w3, w4
	b.eq .bytes
	sub x0, x3, x4
	ret
.same:
	mov x0, 0
	ret
