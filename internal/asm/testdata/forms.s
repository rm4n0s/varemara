// Every form of an operand, and every way to write one.

first:
	ret
main:
	nop
	mov eax, 10
	mov eax, 0x10
	mov eax, 0b101
	mov eax, 0o17
	mov eax, 1_000_000
	mov eax, -1
	mov rax, 0xffffffffffffffff // as 64 bits, so -1
	mov rax, 0x8000000000000000
	mov al, r8b
	mov ax, r8w
	mov eax, r8d
	mov rax, r8
	mov spl, dil
	movaps xmm0, xmm15
	mov cr3, rax

	mov rax, [rbx]
	mov rax, [rbx + 8]
	mov rax, [rbx - 8]
	mov rax, [8 + rbx]
	mov rax, [rbx + 8 + 8 - 4]
	mov rax, [rbx + rcx]
	mov rax, [rbx + rcx*8]
	mov rax, [rcx*8 + rbx]
	mov rax, [rbx + rcx*8 - 0x100]
	mov rax, [rbx + rsp]      // rsp is the base
	mov rax, [rcx*4 + 16]
	mov rax, [rcx*1]
	mov eax, [0x1000]
	mov rax, [rbx + 0xffffffff80000000]
	mov byte [rbx], 1
	mov word [rbx], 1
	mov dword [rbx], 1
	mov qword [rbx], 1
	mov rax, qword [rbx]
	movzx eax, byte [rbx + r12*2]

	mov rax, [rel table]
	lea rax, [rel table + 8]
	mov eax, [rel table + 8 - 4]
	mov dword [rel table - 8], 70000
	lea rax, [rel other]
	movsd xmm1, [rel other + 16]
	lea rax, [rel .far]
	lea rax, [rel main.far]
	movabs rax, table
	movabs rax, other

	jmp first
	jmp .far
	jmp .near
	je .far
	call first
	call after
	call other
	call helper.part
	jmp other
	jne other
	call rax
	call [rbx]
	call qword [rbx + rcx*8]
	jmp [rel table]
.near:
	jmp .near
	js .near
	jmp first
	lock xadd [rbx], rax
	lock inc dword [rel table]
	rep movsb
	.zero 200
	jmp .near
	js first
.far:	ret

after: nop
.near: .far: // the same local names again, below another label
	loop: dec eax
	jnz loop
	jmp .end
.end:

.rodata
	table: .quad main, after + 1, loop.end, main.near, other
	.quad 1
