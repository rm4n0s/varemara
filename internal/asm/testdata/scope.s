// Local labels before an ordinary one, which is not what .text is.
.text
.lost:
	jmp .lost
	lea rax, [rel .lost]
	.quad .lost
.gone:
