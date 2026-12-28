// What the layer for Linux (os_sys_linux.vare) cannot say in Varemara: system
// calls, a jump back to a function that still runs, and the copying of
// memory. The functions follow the C calling convention of the system (SPEC
// §14.3).
//
// A processor for RISC-V may be slow at an address that is no multiple of the
// size of what is read or written there: some leave it to the system, which does
// it byte by byte. So nothing here has such an address. Where the bytes that are
// read lie at another place in their words than those that are written, two words
// that follow each other are read as they lie, and the one between them is put
// together. A word that is read so has at least one byte that belongs to the
// memory, and lies in one page with it.

.text

// vr_syscall(n, a, b, c, d, e, f uintptr) int makes the system call n, whose
// number the kernel takes in a7. It changes a0 to a5 and a7 alone.
.global vr_syscall
vr_syscall:
	mv a7, a0
	mv a0, a1
	mv a1, a2
	mv a2, a3
	mv a3, a4
	mv a4, a5
	mv a5, a6
	ecall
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
	mv t0, a0                   // registers that the kernel keeps
	mv t1, a1
	li t2, -4096                // above it, without a sign, are the errors
	li a0, 0x4111
	li a1, 0
	li a2, 0
	li a3, 0
	li a4, 0
	li a7, 220                  // clone
	ecall
	beqz a0, .child
	ret
.child:
	li t5, 1                    // the signals 1 to 64
	li t6, 65
.signal:
	mv a0, t5
	li a1, 0
	mv a2, t0
	li a3, 8
	li a7, 134                  // rt_sigaction: what is its action?
	ecall
	bnez a0, .other
	ld t3, [t0]
	li t4, 1                    // 0 is the default action, 1 ignoring
	bleu t3, t4, .other
	sd zero, [t0]
	sd zero, [t0 + 8]
	mv a0, t5
	mv a1, t0
	li a2, 0
	li a3, 8
	li a7, 134                  // rt_sigaction: the default one
	ecall
.other:
	addi t5, t5, 1
	bltu t5, t6, .signal
	addi t0, t0, 40
.call:
	ld a7, [t0]
	ld a0, [t0 + 8]
	ld a1, [t0 + 16]
	ld a2, [t0 + 24]
	ld a3, [t0 + 32]
	ecall
	bleu a0, t2, .next
	ld t3, [t0]
	li t4, 57                   // close: nothing was there
	beq t3, t4, .next
	sd a0, [t0]
	li a0, 127
	li a7, 94                   // exit_group
	ecall
	unimp
.next:
	addi t0, t0, 40
	addi t1, t1, -1
	bnez t1, .call
	unimp

// vr_jump_save(buf *JumpBuf) int32 stores the registers that a function
// keeps for its caller, the address that it returns to (ra) and the stack, and
// returns 0.
.global vr_jump_save
vr_jump_save:
	sd ra, [a0]
	sd sp, [a0 + 8]
	sd s0, [a0 + 16]
	sd s1, [a0 + 24]
	sd s2, [a0 + 32]
	sd s3, [a0 + 40]
	sd s4, [a0 + 48]
	sd s5, [a0 + 56]
	sd s6, [a0 + 64]
	sd s7, [a0 + 72]
	sd s8, [a0 + 80]
	sd s9, [a0 + 88]
	sd s10, [a0 + 96]
	sd s11, [a0 + 104]
	fsd fs0, [a0 + 112]
	fsd fs1, [a0 + 120]
	fsd fs2, [a0 + 128]
	fsd fs3, [a0 + 136]
	fsd fs4, [a0 + 144]
	fsd fs5, [a0 + 152]
	fsd fs6, [a0 + 160]
	fsd fs7, [a0 + 168]
	fsd fs8, [a0 + 176]
	fsd fs9, [a0 + 184]
	fsd fs10, [a0 + 192]
	fsd fs11, [a0 + 200]
	li a0, 0
	ret

// vr_jump(buf *JumpBuf, value int32) returns value from the vr_jump_save
// that filled buf.
.global vr_jump
vr_jump:
	ld ra, [a0]
	ld sp, [a0 + 8]
	ld s0, [a0 + 16]
	ld s1, [a0 + 24]
	ld s2, [a0 + 32]
	ld s3, [a0 + 40]
	ld s4, [a0 + 48]
	ld s5, [a0 + 56]
	ld s6, [a0 + 64]
	ld s7, [a0 + 72]
	ld s8, [a0 + 80]
	ld s9, [a0 + 88]
	ld s10, [a0 + 96]
	ld s11, [a0 + 104]
	fld fs0, [a0 + 112]
	fld fs1, [a0 + 120]
	fld fs2, [a0 + 128]
	fld fs3, [a0 + 136]
	fld fs4, [a0 + 144]
	fld fs5, [a0 + 152]
	fld fs6, [a0 + 160]
	fld fs7, [a0 + 168]
	fld fs8, [a0 + 176]
	fld fs9, [a0 + 184]
	fld fs10, [a0 + 192]
	fld fs11, [a0 + 200]
	mv a0, a1
	ret

// vr_memmove(dst, src unsafe.Pointer, n uintptr) copies n bytes, which may
// lie over each other: from the end when dst lies behind the start of src and in
// front of its end, and from the start otherwise. First come single bytes until
// what is written is a multiple of 8, then words, and then the bytes that are left.
.global vr_memmove
vr_memmove:
	li t6, 16                   // fewer are copied one by one
	sub t0, a0, a1
	beqz t0, .done
	bltu t0, a2, .backward      // 0 < dst - src < n
	bltu a2, t6, .bytes
.align:
	andi t0, a0, 7
	beqz t0, .aligned
	lbu t1, [a1]
	sb t1, [a0]
	addi a0, a0, 1
	addi a1, a1, 1
	addi a2, a2, -1
	j .align
.aligned:
	li t6, 8
	andi t0, a1, 7
	bnez t0, .merge
	li t5, 32
	bltu a2, t5, .words
.four:
	ld t1, [a1]
	ld t2, [a1 + 8]
	ld t3, [a1 + 16]
	ld t4, [a1 + 24]
	sd t1, [a0]
	sd t2, [a0 + 8]
	sd t3, [a0 + 16]
	sd t4, [a0 + 24]
	addi a0, a0, 32
	addi a1, a1, 32
	addi a2, a2, -32
	bgeu a2, t5, .four
.words:
	bltu a2, t6, .bytes
	ld t1, [a1]
	sd t1, [a0]
	addi a0, a0, 8
	addi a1, a1, 8
	addi a2, a2, -8
	j .words
.bytes:
	beqz a2, .done
	lbu t1, [a1]
	sb t1, [a0]
	addi a0, a0, 1
	addi a1, a1, 1
	addi a2, a2, -1
	j .bytes
.done:
	ret

	// The source begins t0 bytes behind a multiple of 8.
.merge:
	slli t2, t0, 3              // so many bits of the first word are not wanted
	neg t3, t2                  // a shift takes the low 6 bits: 64 less so many
	sub t4, a1, t0
	ld t5, [t4]
.merging:
	srl t1, t5, t2
	ld t5, [t4 + 8]
	sll a3, t5, t3
	or t1, t1, a3
	sd t1, [a0]
	addi t4, t4, 8
	addi a0, a0, 8
	addi a1, a1, 8
	addi a2, a2, -8
	bgeu a2, t6, .merging
	j .bytes

.backward:
	add a0, a0, a2              // the ends
	add a1, a1, a2
	bltu a2, t6, .bytesBack
.alignBack:
	andi t0, a0, 7
	beqz t0, .alignedBack
	addi a0, a0, -1
	addi a1, a1, -1
	addi a2, a2, -1
	lbu t1, [a1]
	sb t1, [a0]
	j .alignBack
.alignedBack:
	li t6, 8
	andi t0, a1, 7
	bnez t0, .mergeBack
	li t5, 32
	bltu a2, t5, .wordsBack
.fourBack:
	ld t1, [a1 - 8]
	ld t2, [a1 - 16]
	ld t3, [a1 - 24]
	ld t4, [a1 - 32]
	sd t1, [a0 - 8]
	sd t2, [a0 - 16]
	sd t3, [a0 - 24]
	sd t4, [a0 - 32]
	addi a0, a0, -32
	addi a1, a1, -32
	addi a2, a2, -32
	bgeu a2, t5, .fourBack
.wordsBack:
	bltu a2, t6, .bytesBack
	addi a0, a0, -8
	addi a1, a1, -8
	addi a2, a2, -8
	ld t1, [a1]
	sd t1, [a0]
	j .wordsBack
.bytesBack:
	beqz a2, .done
	addi a0, a0, -1
	addi a1, a1, -1
	addi a2, a2, -1
	lbu t1, [a1]
	sb t1, [a0]
	j .bytesBack

	// The source ends t0 bytes behind a multiple of 8.
.mergeBack:
	slli t2, t0, 3
	neg t3, t2
	sub t4, a1, t0
	ld t5, [t4]
.mergingBack:
	sll t1, t5, t3
	ld t5, [t4 - 8]
	srl a3, t5, t2
	or t1, t1, a3
	sd t1, [a0 - 8]
	addi t4, t4, -8
	addi a0, a0, -8
	addi a1, a1, -8
	addi a2, a2, -8
	bgeu a2, t6, .mergingBack
	j .bytesBack

// vr_memzero(p unsafe.Pointer, n uintptr) makes n bytes zero.
.global vr_memzero
vr_memzero:
	li t6, 16
	bltu a1, t6, .bytes
.align:
	andi t0, a0, 7
	beqz t0, .aligned
	sb zero, [a0]
	addi a0, a0, 1
	addi a1, a1, -1
	j .align
.aligned:
	li t6, 64
	bltu a1, t6, .words
.eight:
	sd zero, [a0]
	sd zero, [a0 + 8]
	sd zero, [a0 + 16]
	sd zero, [a0 + 24]
	sd zero, [a0 + 32]
	sd zero, [a0 + 40]
	sd zero, [a0 + 48]
	sd zero, [a0 + 56]
	addi a0, a0, 64
	addi a1, a1, -64
	bgeu a1, t6, .eight
.words:
	li t6, 8
.word:
	bltu a1, t6, .bytes
	sd zero, [a0]
	addi a0, a0, 8
	addi a1, a1, -8
	j .word
.bytes:
	beqz a1, .done
	sb zero, [a0]
	addi a0, a0, 1
	addi a1, a1, -1
	j .bytes
.done:
	ret

// vr_memcmp(a, b unsafe.Pointer, n uintptr) int compares bytes: a number
// below, equal to or above zero. From 16 bytes on they are compared as words,
// and the first two that differ byte by byte.
.global vr_memcmp
vr_memcmp:
	li t6, 16
	bltu a2, t6, .bytes
.align:
	andi t0, a0, 7
	beqz t0, .aligned
	lbu t1, [a0]
	lbu t2, [a1]
	bne t1, t2, .differ
	addi a0, a0, 1
	addi a1, a1, 1
	addi a2, a2, -1
	j .align
.aligned:
	li t6, 8
	andi t0, a1, 7
	bnez t0, .merge
.word:
	ld t1, [a0]
	ld t2, [a1]
	bne t1, t2, .differ
	addi a0, a0, 8
	addi a1, a1, 8
	addi a2, a2, -8
	bgeu a2, t6, .word
.bytes:
	beqz a2, .same
	lbu t1, [a0]
	lbu t2, [a1]
	bne t1, t2, .differ
	addi a0, a0, 1
	addi a1, a1, 1
	addi a2, a2, -1
	j .bytes
.same:
	li a0, 0
	ret

	// The second memory begins t0 bytes behind a multiple of 8.
.merge:
	slli t3, t0, 3
	neg t4, t3
	sub a3, a1, t0
	ld t5, [a3]
.merging:
	srl t2, t5, t3
	ld t5, [a3 + 8]
	sll a4, t5, t4
	or t2, t2, a4
	ld t1, [a0]
	bne t1, t2, .differ
	addi a3, a3, 8
	addi a0, a0, 8
	addi a1, a1, 8
	addi a2, a2, -8
	bgeu a2, t6, .merging
	j .bytes

	// The first byte in memory is the lowest one of a word.
.differ:
	andi t3, t1, 255
	andi t4, t2, 255
	bne t3, t4, .found
	srli t1, t1, 8
	srli t2, t2, 8
	j .differ
.found:
	sub a0, t3, t4
	ret
