// The entry of a program: the kernel leaves argc at sp and argv behind it.
// The program writes its first argument and a newline into memory that it
// gets with a system call of six arguments, writes them to the standard
// output, and ends with argc plus the last argument's length as exit code.

.global _start
_start:
	mov x29, 0          // the outermost frame
	mov x30, 0
	ldr x0, [sp]        // argc
	add x1, sp, 8       // argv
	bl main
	mov w8, 94 // exit_group
	svc 0
	udf 0

// main(argc int, argv **byte) int32
main:
	stp x29, x30, [sp, -48]!
	mov x29, sp
	stp x19, x20, [sp, 16]
	str x21, [sp, 32]
	mov x19, x0
	add x1, x1, x0, lsl 3
	ldr x20, [x1, -8] // the last argument

	// mmap(nil, 4096, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)
	mov w0, 222
	mov x1, 0
	mov w2, 4096
	mov w3, 3
	mov w4, 0x22
	mov x5, -1
	adrp x6, lastArgument
	ldr x6, [x6, :lo12:lastArgument]
	bl raw_syscall6
	cmn x0, 4096
	b.hi .failed
	mov x21, x0

	mov x1, 0
.copy:
	ldrb w2, [x20, x1]
	cbz w2, .copied
	strb w2, [x21, x1]
	add x1, x1, 1
	b .copy
.copied:
	mov w2, 10
	strb w2, [x21, x1]
	adrp x3, count
	add x3, x3, :lo12:count
	str x1, [x3]

	// write(1, the copy, its length and the newline)
	mov w0, 64
	mov w1, 1
	mov x2, x21
	ldr x3, [x3]
	add x3, x3, 1
	bl raw_syscall6
	adrp x0, count
	ldr x0, [x0, :lo12:count]
	add x0, x0, x19
	b .done
.failed:
	mov w0, 255
.done:
	ldr x21, [sp, 32]
	ldp x19, x20, [sp, 16]
	ldp x29, x30, [sp], 48
	ret

.bss
.align 8
lastArgument: .zero 8
count:
	.zero 8
