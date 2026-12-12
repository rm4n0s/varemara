// The entry of a program: the kernel leaves argc at rsp and argv behind it.
// The program writes its first argument and a newline into memory that it
// gets with a system call of six arguments, writes them to the standard
// output, and ends with argc plus the last argument's length as exit code.

.global _start
_start:
	xor ebp, ebp        // the outermost frame
	mov rdi, [rsp]      // argc
	lea rsi, [rsp + 8]  // argv
	and rsp, -16
	call main
	mov edi, eax
	mov eax, 231 // exit_group
	syscall
	ud2

// main(argc int, argv **byte) int32
main:
	push rbx
	push r12
	push r13
	mov rbx, rdi
	mov r12, [rsi + rdi*8 - 8] // the last argument

	// mmap(nil, 4096, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)
	mov qword [rel lastArgument], 0
	push qword [rel lastArgument]
	sub rsp, 8
	mov rax, [rsp + 8]
	mov [rsp], rax
	mov edi, 9
	xor esi, esi
	mov edx, 4096
	mov ecx, 3
	mov r8d, 0x22
	mov r9, -1
	call raw_syscall6
	add rsp, 16
	cmp rax, -4096
	ja .failed
	mov r13, rax

	xor ecx, ecx
.copy:
	mov al, [r12 + rcx]
	test al, al
	jz .copied
	mov [r13 + rcx], al
	inc rcx
	jmp .copy
.copied:
	mov byte [r13 + rcx], 10
	mov [rel count], rcx

	// write(1, the copy, its length and the newline)
	push 0
	push 0
	mov edi, 1
	mov esi, 1
	mov rdx, r13
	add rcx, 1
	call raw_syscall6
	add rsp, 16
	mov rax, [rel count]
	add rax, rbx
	jmp .done
.failed:
	mov eax, 255
.done:
	pop r13
	pop r12
	pop rbx
	ret

.bss
.align 8
lastArgument: .zero 8
count:
	.zero 8
