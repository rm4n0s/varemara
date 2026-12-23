// How the controller starts, the same way as examples/kernel. The emulator finds the note below in the file (the
// PVH way of starting a kernel: the note has the type 18 and the owner Xen)
// and jumps to the address in it, in the 32-bit mode of the processor without
// paging. The code here prepares the 64-bit mode, in which everything else
// runs, and calls kmain.

.section .note.pvh
.align 4
	.long 4, 4, 18 // the bytes of the owner, those of the value, the type
	.asciz "Xen"
	.long start32

.section .boot
.global start32
.code32
start32:
	cli
	cld
	mov esp, stackEnd

	// The table of pages maps the first gigabyte one to one, in pages of 2
	// MB: one entry of the first level, one of the second, 512 of the third.
	// The memory of .bss is zero already.
	lea eax, [level3 + 3] // present, writable
	mov [level4], eax
	lea eax, [level2 + 3]
	mov [level3], eax
	mov eax, 0x83 // present, writable, a page of 2 MB
	xor ecx, ecx
.page:
	mov [level2 + ecx*8], eax
	add eax, 0x200000
	inc ecx
	cmp ecx, 512
	jne .page
	mov eax, level4
	mov cr3, eax

	// The addresses of 64 bits (PAE), and the instructions of SSE, which
	// code with floats and large copies uses.
	mov eax, cr4
	or eax, 0x620
	mov cr4, eax
	// The 64-bit mode, in the register EFER.
	mov ecx, 0xc0000080
	rdmsr
	or eax, 0x100
	wrmsr
	// Paging, which turns it on. SSE is not emulated.
	mov eax, cr0
	and eax, 0xfffffffb
	or eax, 0x80000002
	mov cr0, eax

	lgdt [gdtPointer]
	jmp 8:start64

.code64
start64:
	mov eax, 16 // the segment of data
	mov ds, ax
	mov es, ax
	mov ss, ax
	lea rsp, [rel stackEnd]
	xor ebp, ebp
	call vr_init // the values of the variables that are worked out
	call kmain
.stop:
	hlt
	jmp .stop

.rodata
.align 8
gdt:
	.quad 0
	.quad 0x00af9a000000ffff // 8: code of 64 bits
	.quad 0x00cf92000000ffff // 16: data
gdtPointer:
	.word 23
	.quad gdt

.bss
.align 4096
level4: .zero 4096
level3: .zero 4096
level2: .zero 4096
stack: .zero 16384 // more than both limits of README.md
stackEnd:
