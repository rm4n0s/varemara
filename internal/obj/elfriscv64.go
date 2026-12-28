package obj

// What a file for RISC-V says of itself (SPEC §23.1). Its kernel has pages of 4 KB
// alone, so the segments of an executable lie as on x86-64.

const (
	// emRISCV is the number of the processor in the format.
	emRISCV = 243
	// efFloatDouble says that floats of 32 and 64 bits are passed in the registers
	// for floats. A linker joins no two files that differ in it. Another flag would
	// say that the file has instructions of 16 bits, which none of ours has.
	efFloatDouble = 4
)

// flags returns what the ELF header says of the machine beside its number.
func (m Machine) flags() uint32 {
	if m == RISCV64 {
		return efFloatDouble
	}
	return 0
}
