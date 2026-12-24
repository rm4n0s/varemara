// What the panics of a program without an operating system need of the processor.

.text

// vr_halt() stops the processor until the next interrupt.
.global vr_halt
vr_halt:
	hlt
	ret
