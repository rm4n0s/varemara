/* Puts the object file of the controller in its place, as the link step of a
   kernel does: the code of .boot first, at 1 MB, and the note that the
   emulator looks for in a segment of its own. */
ENTRY(start32)

PHDRS
{
	code PT_LOAD FLAGS(5);
	readonly PT_LOAD FLAGS(4);
	data PT_LOAD FLAGS(6);
	note PT_NOTE FLAGS(4);
	stack PT_GNU_STACK FLAGS(6);
}

SECTIONS
{
	. = 0x100000;
	.text : { *(.boot) *(.boot.*) *(.text .text.*) } :code
	. = ALIGN(4096);
	.note : { KEEP(*(.note.pvh)) } :readonly :note
	.rodata : { *(.rodata .rodata.*) } :readonly
	. = ALIGN(4096);
	.data : { *(.data .data.*) } :data
	.bss : { *(.bss .bss.*) *(COMMON) } :data
	/DISCARD/ : { *(.comment) *(.eh_frame) *(.note.GNU-stack) *(.note.gnu.*) }
}
