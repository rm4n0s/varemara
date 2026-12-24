package obj

// relocsARM64 has the numbers of the relocations of the ELF supplement for arm64.
// A distance in 32 bits is there for data; no instruction has one.
var relocsARM64 = [RelocMem128 + 1]uint64{
	RelocAbs64:  257, // R_AARCH64_ABS64
	RelocAbs32:  258, // R_AARCH64_ABS32
	RelocPC32:   261, // R_AARCH64_PREL32
	RelocPage21: 275, // R_AARCH64_ADR_PREL_PG_HI21
	RelocAdd12:  277, // R_AARCH64_ADD_ABS_LO12_NC
	RelocMem8:   278, // R_AARCH64_LDST8_ABS_LO12_NC
	RelocMem16:  284, // R_AARCH64_LDST16_ABS_LO12_NC
	RelocMem32:  285, // R_AARCH64_LDST32_ABS_LO12_NC
	RelocMem64:  286, // R_AARCH64_LDST64_ABS_LO12_NC
	RelocMem128: 299, // R_AARCH64_LDST128_ABS_LO12_NC
	RelocJump26: 282, // R_AARCH64_JUMP26
	RelocCall26: 283, // R_AARCH64_CALL26
}
