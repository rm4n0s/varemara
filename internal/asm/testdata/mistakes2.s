// The less common mistakes.
main:
	lea rax, [rel .nobody]
	mov qword [rax], 0xffffffffffffffff // right: 64 bits, so -1
	mov cr0, 0xffffffffffffffff
	int 0xffffffffffffffff
	.section .data 5
	.section
	.zero 1, 2
	.zero main
	.ascii
	.ascii main
	.global "x"
	.byte rel
	byte: .byte 1
	rel: ret
	.quad -0x8000000000000001
	.quad - x
	.quad main + x
	.quad main + 0x100000000
	.quad main + 0x200000000
	mov rax, [rbx + 0x7fffffff + 1]
	mov rax, "x"
	mov eax, dword 5
	mov eax, dword
	mov eax, rel
	mov eax, [rbx + "x"]
	mov eax, [rbx - rcx]
	mov eax, [rbx, 1]
	mov eax, [rbx 1]
	mov eax, [rbx + xmm1]
	mov eax, [rbx + rcx*rdx]
	mov eax, [rbx*2 + rcx*2]
	mov eax, [rbx + rcx + rdx*2]
	mov eax, []
	mov eax, [rsp*2]
	mov eax, [rsp + rsp]
	mov eax, [rel]
	mov eax, [rel rax]
	mov eax, [rel main + rax]
	mov eax, [rel main * 2]
	mov eax, [rel main + 0x80000000]
	lock
	lock frob
	rep ret
	: ret
	[rax]
	MOV eax, 1
	mov EAX, 1
	mov eax, 1 2
	jmp main + 1
	call eax
	jmp qword [rel main], 1
	.word -32769, 65536
	.long -2147483649, 4294967296
	.quad 18446744073709551616
	.asciz "a" "b"
	.asciz 'a'
	jmp 8:main
	jmp far
.code32 1
.code32
	mov rax, 1
	mov eax, [rbx]
	mov eax, [rel main]
	mov eax, [main + main]
	mov eax, [4 - main]
	mov eax, [dword]
	mov eax, [0x100000000]
	mov eax, [0xfee00000]
	mov eax, main + 4
	jmp 0x10000:main
	jmp 8:eax
	jmp 8:.nowhere
	jmp main:8
	syscall
	movss xmm0, xmm1
.code64
	mov eax, [ebx]
	mov eax, [main]
	frob [
	mov rax, [rel main +
