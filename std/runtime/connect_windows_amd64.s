// The ConnectEx pointer is the eighth argument. The Windows ABI leaves the
// preceding seven arguments in place across this tail call.
.global vr_windows_call7
vr_windows_call7:
	mov rax, qword [rsp + 64]
	jmp rax
