// What the controller does with the processor that has no words in Varemara. Each
// function has the calling convention of C and is declared in io.vare. None of them puts
// anything on the stack, so each has the line "//vare:stack 0" there.

// inb(port uint16) uint8
.global inb
inb:
	mov edx, edi
	xor eax, eax
	in al, dx
	ret

// outb(port uint16, value uint8)
.global outb
outb:
	mov edx, edi
	mov eax, esi
	out dx, al
	ret

// halt(): it does not return.
.global halt
halt:
	cli
.again:
	hlt
	jmp .again
