// Ten kinds of mistakes and more, one a line.

main:
	frob eax, 1
	mov eax, rbx
	mov [rax], 1
	mov ah, 1
	mov eax, 5000000000
	add rax, 0x8000000000000000000
	add eax, 0xffffffffffffffff
	mov eax, [rbx + rcx*3]
	mov eax, [ebx]
	mov eax, [rbx + rcx + rdx]
	mov eax, [rbx
	mov eax, [table]
	mov rax, table
	jmp .nowhere
	mov eax 1
	mov eax, 1,
	mov eax, $1
	mov eax, 1 ; a comment
	mov eax, 12ab
	lock mov [rax], eax
	rep
	5
main:
.loop:
.loop:
	rax: ret
	.frob 1
	.byte 256
	.byte main
	.word "ab"
	.ascii "ab
	.ascii "\q"
	.ascii 5
	.align 3
	.align 8192
	.zero
	.zero -1
	.global nobody
	.global .loop
	.global 5
	.global
	.section
	.text 5
	.quad .nobody
	ret 5
é
.rodata
	ret
.bss
	.byte 0
	.zero 0x40000001
	nop
.data
	.long
	.quad 1 2
	.quad [rax]
	.quad rax
