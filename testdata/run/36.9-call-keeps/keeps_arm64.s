.text
.global count_lost
count_lost: // () int
	stp x29, x30, [sp, -96]!
	mov x29, sp
	stp x19, x20, [sp, 16]
	stp x21, x22, [sp, 32]
	stp x23, x24, [sp, 48]
	stp x25, x26, [sp, 64]
	stp x27, x28, [sp, 80]
	mov x19, 119
	mov x20, 120
	mov x21, 121
	mov x22, 122
	mov x23, 123
	mov x24, 124
	mov x25, 125
	mov x26, 126
	mov x27, 127
	mov x28, 128
	bl call_through_reflect
	mov x0, 0
	cmp x19, 119
	cinc x0, x0, ne
	cmp x20, 120
	cinc x0, x0, ne
	cmp x21, 121
	cinc x0, x0, ne
	cmp x22, 122
	cinc x0, x0, ne
	cmp x23, 123
	cinc x0, x0, ne
	cmp x24, 124
	cinc x0, x0, ne
	cmp x25, 125
	cinc x0, x0, ne
	cmp x26, 126
	cinc x0, x0, ne
	cmp x27, 127
	cinc x0, x0, ne
	cmp x28, 128
	cinc x0, x0, ne
	ldp x19, x20, [sp, 16]
	ldp x21, x22, [sp, 32]
	ldp x23, x24, [sp, 48]
	ldp x25, x26, [sp, 64]
	ldp x27, x28, [sp, 80]
	ldp x29, x30, [sp], 96
	ret
