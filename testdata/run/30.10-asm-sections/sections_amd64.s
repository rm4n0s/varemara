// secret returns the value of a section with a name of its own.
.text
.global secret
secret:
	mov rax, qword [rel value]
	ret

// fill writes to the first and the last word of the zeros, and returns their sum
// from before.
.global fill
fill:
	mov rax, qword [rel zeros]
	add rax, qword [rel zeros+56]
	mov qword [rel zeros], rdi
	mov qword [rel zeros+56], rdi
	ret

// behind returns the value of the section behind the zeros.
.global behind
behind:
	mov rax, qword [rel after]
	ret

// The name starts as .bss does, and the section has bytes all the same.
.section .bssdata
.align 8
value:
	.quad 42

// A part of .bss has none.
.section .bss.stack
.align 64
zeros:
	.zero 64

.section .state
.align 8
after:
	.quad 5
