// Every directive.

.data
numbers:
	.byte 0, 1, 255, -1, -128, 0x7f
	.word 1, 65535, -32768
	.long 1, 4294967295, -2147483648
	.quad 1, 18446744073709551615, -9223372036854775808
addresses:
	.quad numbers, numbers + 8, numbers - 8, elsewhere, code
	.long numbers, elsewhere + 4
.align 16
	.byte 1
	.align 1
	.align 8
end_of_data:

.rodata
text: .ascii "abc", "def\n"
	.asciz "with a zero", ""
	.ascii "quote \" backslash \\ tab \t"
	.align 4096
page:
	.zero 3

.bss
	.zero 1
	.align 64
room:
	.zero 100
	.align 32
more: .zero 0x1000

.text
.global code, text
code:
	.byte 0x90, 0xc3
	.align 8
	.quad 5
	.align 32
second:
	lea rdi, [rel room]
	ret
	.align 16

.section .boot
header:
	.byte 1
	.align 4
	.long header, code
entry:
	jmp second
	.align 16
	hlt

.section .note.pvh
	.long 4

.section .text
third: ret
