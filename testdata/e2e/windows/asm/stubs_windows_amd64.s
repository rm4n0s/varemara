.global answer
answer: // () int32
	mov eax, dword [rel table + 8]
	add eax, dword [rel own]
	call twice
	jmp .end
	nop
.end:
	ret
twice:
	add eax, eax
	ret

.global where
where: // () *[4]int32
	movabs rax, table
	ret

.global count
count: // () int32, in memory that starts as zero
	inc dword [rel counter]
	mov eax, dword [rel counter]
	ret

.global fifth
fifth: // (a, b, c, d, e int64) int64: the fifth lies above the room for the first four
	mov rax, qword [rsp + 40]
	imul rax, r9
	add rax, rcx
	ret

.global outside
outside: // (x int32) int32
	sub rsp, 40
	call from_vare
	add rsp, 40
	ret

.rodata
.byte 9
.align 16
.global table
table: .long 1, 2, 3, 0
.quad own + 4

.data
own: .long 4, 77

.section .extra
more: .asciz "bytes"

.bss
.zero 12
counter: .zero 4
