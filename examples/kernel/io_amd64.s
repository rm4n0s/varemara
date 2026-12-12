// What the kernel does with the processor that has no words in Varemara. Each
// function has the calling convention of C and is declared in io.vare.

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

// loadInterrupts(table *tablePointer)
.global loadInterrupts
loadInterrupts:
	lidt [rdi]
	ret

// breakpoint() raises the interrupt 3.
.global breakpoint
breakpoint:
	int3
	ret

// onInterrupt3 is what the processor calls for that interrupt: its address is
// in the table. The code that was interrupted knows nothing of a call, so the
// registers that a function may change are saved here. The processor has put
// 40 bytes on the stack at a multiple of 16, and 9 registers are 72, so the
// stack is right for a call.
.global onInterrupt3
onInterrupt3:
	push rax
	push rcx
	push rdx
	push rsi
	push rdi
	push r8
	push r9
	push r10
	push r11
	sub rsp, 256
	movups [rsp], xmm0
	movups [rsp + 16], xmm1
	movups [rsp + 32], xmm2
	movups [rsp + 48], xmm3
	movups [rsp + 64], xmm4
	movups [rsp + 80], xmm5
	movups [rsp + 96], xmm6
	movups [rsp + 112], xmm7
	movups [rsp + 128], xmm8
	movups [rsp + 144], xmm9
	movups [rsp + 160], xmm10
	movups [rsp + 176], xmm11
	movups [rsp + 192], xmm12
	movups [rsp + 208], xmm13
	movups [rsp + 224], xmm14
	movups [rsp + 240], xmm15
	lea rdi, [rsp + 328] // what the processor saved: *frame
	cld
	call handleBreakpoint
	movups xmm0, [rsp]
	movups xmm1, [rsp + 16]
	movups xmm2, [rsp + 32]
	movups xmm3, [rsp + 48]
	movups xmm4, [rsp + 64]
	movups xmm5, [rsp + 80]
	movups xmm6, [rsp + 96]
	movups xmm7, [rsp + 112]
	movups xmm8, [rsp + 128]
	movups xmm9, [rsp + 144]
	movups xmm10, [rsp + 160]
	movups xmm11, [rsp + 176]
	movups xmm12, [rsp + 192]
	movups xmm13, [rsp + 208]
	movups xmm14, [rsp + 224]
	movups xmm15, [rsp + 240]
	add rsp, 256
	pop r11
	pop r10
	pop r9
	pop r8
	pop rdi
	pop rsi
	pop rdx
	pop rcx
	pop rax
	iretq
