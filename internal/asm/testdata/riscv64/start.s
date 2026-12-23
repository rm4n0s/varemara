// The entry of a program: the kernel leaves argc at sp and argv behind it.
// The program writes its first argument and a newline into memory that it
// gets with a system call of six arguments, writes them to the standard
// output, and ends with argc plus the last argument's length as exit code.

.global _start
_start:
	li s0, 0            // the outermost frame
	li ra, 0
	ld a0, [sp]         // argc
	addi a1, sp, 8      // argv
	call main
	li a7, 94 // exit_group
	ecall
	unimp

// main(argc int, argv **byte) int32
main:
	addi sp, sp, -48
	sd ra, [sp + 40]
	sd s0, [sp + 32]
	sd s1, [sp + 24]
	sd s2, [sp + 16]
	sd s3, [sp + 8]
	addi fp, sp, 48
	mv s1, a0
	slli t0, a0, 3
	add a1, a1, t0
	ld s2, [a1 - 8] // the last argument

	// mmap(nil, 4096, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)
	li a0, 222
	li a1, 0
	li a2, 4096
	li a3, 3
	li a4, 0x22
	li a5, -1
	ld a6, [rel lastArgument]
	call raw_syscall6
	li t0, -4096
	bgtu a0, t0, .failed
	mv s3, a0

	li t1, 0
.copy:
	add t2, s2, t1
	lbu t3, [t2]
	beqz t3, .copied
	add t2, s3, t1
	sb t3, [t2]
	addi t1, t1, 1
	j .copy
.copied:
	add t2, s3, t1
	li t3, 10
	sb t3, [t2]
	sd t1, [rel count], t4

	// write(1, the copy, its length and the newline)
	li a0, 64
	li a1, 1
	mv a2, s3
	la a3, count
	ld a3, [a3]
	addi a3, a3, 1
	call raw_syscall6
	ld a0, [rel count]
	add a0, a0, s1
	j .done
.failed:
	li a0, 255
.done:
	ld s3, [sp + 8]
	ld s2, [sp + 16]
	ld s1, [sp + 24]
	ld s0, [sp + 32]
	ld ra, [sp + 40]
	addi sp, sp, 48
	ret

.bss
.align 8
lastArgument: .zero 8
count:
	.zero 8
