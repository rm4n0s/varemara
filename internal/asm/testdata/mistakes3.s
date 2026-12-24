// Numbers at the limits, and strings where only zeros are.
	mov eax, 0x7fffffffffffffff
	mov eax, 0x8000000000000000
	mov eax, 0x8000000000000001
	mov eax, 0xffffffffffffffff
	mov dword [rax], 0x8000000000000000
	mov ax, -0x8000000000000000
	push 0x8000000000000000
	.bss
	.ascii "x"
	.asciz "x"
	.byte 1
