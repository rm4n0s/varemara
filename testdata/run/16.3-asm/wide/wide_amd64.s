.text

// wide_add(ah, al, bh, bl uint64, high *uint64) uint64
.global wide_add
wide_add:
	add rsi, rcx
	adc rdi, rdx
	mov qword [r8], rdi
	mov rax, rsi
	ret

// wide_mul(a, b uint64, high *uint64) uint64
.global wide_mul
wide_mul:
	mov rcx, rdx                // mul writes rdx
	mov rax, rdi
	mul rsi
	mov qword [rcx], rdx
	ret

// wide_hypot(x, y float64) float64
.global wide_hypot
wide_hypot:
	mulsd xmm0, xmm0
	mulsd xmm1, xmm1
	addsd xmm0, xmm1
	sqrtsd xmm0, xmm0
	ret

// wide_sum(p *int32, n int64) int64: a loop, with a call of a function that
// only this file knows.
.global wide_sum
wide_sum:
	xor eax, eax
.next:
	call load
	add rax, rdx
	dec rsi
	jne .next
	ret

// load reads the number at rdi into rdx, and moves rdi to the next.
load:
	movsxd rdx, dword [rdi]
	add rdi, 4
	ret
