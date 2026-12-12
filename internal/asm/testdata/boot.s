// The way from the 32-bit mode, in which a boot loader starts a kernel, to
// 64 bits: the kernel example of the repository does the same.

.global start
.code32
start:
	cli
	mov esp, stackEnd
	mov edi, tables
	xor eax, eax
	mov ecx, 3072
	cld
	rep stosd

	// The first gigabyte, one to one, in pages of 2 MB.
	lea eax, [tables + 0x1003]
	mov [tables], eax
	mov eax, tables
	add eax, 0x2003
	mov [tables + 0x1000], eax
	xor ecx, ecx
	mov eax, 0x83
.page:
	mov [tables + ecx*8 + 0x2000], eax
	add eax, 0x200000
	inc ecx
	cmp ecx, 512
	jne .page

	mov eax, cr4
	or eax, 0x20 // PAE
	mov cr4, eax
	mov eax, tables
	mov cr3, eax
	mov ecx, 0xc0000080 // EFER
	rdmsr
	or eax, 0x100
	wrmsr
	mov eax, cr0
	or eax, 0x80000000
	mov cr0, eax
	lgdt [pointer]
	test byte [flags], 1
	jz later
	push dword [flags]
	pop ebx
	call count
	jmp 0x08:long

count:
	lea ebx, [flags - 4]
	inc dword [ebx + 4]
	dec word [esp + 8]
	ret

later:
	hlt
	jmp later

.code64
long:
	mov ax, 0
	lea rsp, [rel stackEnd]
	call count64
	hlt
	jmp long

count64:
	inc rax
	jmp count64.out
.out:
	ret

.rodata
.align 8
table:
	.quad 0
	.quad 0x00af9a000000ffff
pointer:
	.word 15
	.long table

.data
flags: .long 1

.bss
.align 4096
tables: .zero 12288
stack: .zero 4096
stackEnd:
