package arm64

// The instructions for vectors that the generator writes, each with a method of its
// own (tableNEON has them all). They work on all 128 bits of a register, but where
// it is said. The size of an element is its power of two in bytes: 0 for 8 bits, 3
// for 64.

// A VOp is an instruction for vectors, by its bits.
type VOp uint32

// The operations on two vectors.
const (
	VADD   VOp = 0x4e208400
	VSUB   VOp = 0x6e208400
	VMUL   VOp = 0x4e209c00 // not for 64 bits
	VADDP  VOp = 0x4e20bc00 // the sums of neighbours: those of the first vector, then of the second
	CMEQ   VOp = 0x6e208c00
	CMGT   VOp = 0x4e203400
	CMGE   VOp = 0x4e203c00
	CMHI   VOp = 0x6e203400 // the same for numbers without a sign
	CMHS   VOp = 0x6e203c00
	SQADD  VOp = 0x4e200c00
	UQADD  VOp = 0x6e200c00
	SQSUB  VOp = 0x4e202c00
	UQSUB  VOp = 0x6e202c00
	SSHL   VOp = 0x4e204400 // by the number in each element, and to the right by a negative one
	USHL   VOp = 0x6e204400
	VAND   VOp = 0x4e201c00 // the logic has the size 0
	VBIC   VOp = 0x4e601c00
	VORR   VOp = 0x4ea01c00
	VEOR   VOp = 0x6e201c00
	VBSL   VOp = 0x6e601c00 // the bits of the first operand where the result had ones, and else of the second
	ZIP1   VOp = 0x4e003800
	UZP1   VOp = 0x4e001800
	UMULL  VOp = 0x2e20c000 // the lower half of the elements of this size, to ones twice as large
	PMULL  VOp = 0x0ee0e000 // the product of the lower 64 bits
	PMULL2 VOp = 0x4ee0e000 // and of the upper ones
	FVADD  VOp = 0x4e20d400 // the size of a float is 2 or 3
	FVSUB  VOp = 0x4ea0d400
	FVMUL  VOp = 0x6e20dc00
	FVDIV  VOp = 0x6e20fc00
	FCMEQ  VOp = 0x4e20e400
	FCMGE  VOp = 0x6e20e400
	FCMGT  VOp = 0x6ea0e400
)

// The operations on one vector. XTN, SQXTN and FCVTN make elements of half the
// size, which is the one that they take: they write the lower half of the result
// and zeros above it, and with upper the other half alone.
const (
	VMVN   VOp = 0x6e205800 // size 0
	VNEG   VOp = 0x6e20b800
	REV64  VOp = 0x4e200800
	ADDV   VOp = 0x4e31b800 // the sum of all, not for 64 bits
	XTN    VOp = 0x0e212800
	SQXTN  VOp = 0x0e214800
	FVNEG  VOp = 0x6ea0f800
	FVSQRT VOp = 0x6ea1f800
	SCVTF  VOp = 0x4e21d800
	UCVTF  VOp = 0x6e21d800
	FCVTZS VOp = 0x4ea1b800
	FCVTL  VOp = 0x0e217800 // size 3: two float32 become two float64
	FCVTN  VOp = 0x0e216800 // size 3: and back
	AESE   VOp = 0x4e284800 // size 0
	AESD   VOp = 0x4e285800
	AESMC  VOp = 0x4e286800
	AESIMC VOp = 0x4e287800
)

// upper makes an operation on the lower half of a register one on the upper half.
const upper VOp = 1 << 30

// sizeBits returns the size of the elements as an operation has it. That of a float
// has one bit.
func (op VOp) sizeBits(size uint8) uint32 {
	switch op &^ upper {
	case VAND, VMVN, AESE, AESD, AESMC, AESIMC, FVADD &^ upper, FVMUL &^ upper, FVDIV &^ upper, FCMEQ &^ upper, FCMGE &^ upper, FVSUB &^ upper, FCMGT &^ upper,
		FVNEG &^ upper, FVSQRT &^ upper, SCVTF &^ upper, UCVTF &^ upper, FCVTZS &^ upper, FCVTL, FCVTN:
		return uint32(size) & 1 << 22
	}
	return uint32(size) << 22
}

// VRRR writes d = n op m for elements of the size given.
func (b *Buf) VRRR(op VOp, size uint8, d, n, m VReg) {
	b.word(uint32(op) | op.sizeBits(size) | uint32(m)<<16 | uint32(n)<<5 | uint32(d))
}

// VRR writes d = op n for elements of the size given.
func (b *Buf) VRR(op VOp, size uint8, d, n VReg) {
	b.word(uint32(op) | op.sizeBits(size) | uint32(n)<<5 | uint32(d))
}

// The shifts by a number.
const (
	VSHL  VOp = 0x4f005400
	SSHR  VOp = 0x4f000400
	USHR  VOp = 0x6f000400
	SSHLL VOp = 0x0f00a400 // of the lower half of the elements of this size, to ones twice as large
	USHLL VOp = 0x2f00a400
)

// VShiftI shifts every element by a number: to the left by 0 to one less than its
// bits, to the right by 1 to as many as they are.
func (b *Buf) VShiftI(op VOp, size uint8, d, n VReg, by uint8) {
	bits := uint32(8) << size
	field := bits + uint32(by)
	if op == SSHR || op == USHR {
		field = 2*bits - uint32(by)
	}
	b.word(uint32(op) | field<<16 | uint32(n)<<5 | uint32(d))
}

// VMov copies a register.
func (b *Buf) VMov(d, n VReg) { b.VRRR(VORR, 0, d, n, n) }

// VMovI makes every byte of d the byte v.
func (b *Buf) VMovI(d VReg, v uint8) {
	b.word(0x4f00e400 | uint32(v)>>5<<16 | uint32(v)&31<<5 | uint32(d))
}

// VDup makes every element of d the low bits of r.
func (b *Buf) VDup(size uint8, d VReg, r Reg) {
	b.word(0x4e000c00 | 1<<size<<16 | r.num()<<5 | uint32(d))
}

// VDupElem makes every element of d the element i of n.
func (b *Buf) VDupElem(size uint8, d, n VReg, i uint8) {
	b.word(0x4e000400 | (uint32(i)<<1|1)<<size<<16 | uint32(n)<<5 | uint32(d))
}

// VIns makes the element i of d the low bits of r.
func (b *Buf) VIns(size uint8, d VReg, i uint8, r Reg) {
	b.word(0x4e001c00 | (uint32(i)<<1|1)<<size<<16 | r.num()<<5 | uint32(d))
}

// VInsElem makes the element i of d the element j of n.
func (b *Buf) VInsElem(size uint8, d VReg, i uint8, n VReg, j uint8) {
	b.word(0x6e000400 | (uint32(i)<<1|1)<<size<<16 | uint32(j)<<size<<11 | uint32(n)<<5 | uint32(d))
}

// VUmov writes the element i of n to r, with zeros above it.
func (b *Buf) VUmov(size uint8, r Reg, n VReg, i uint8) {
	b.word(0x0e003c00 | uint32(size)/3<<30 | (uint32(i)<<1|1)<<size<<16 | uint32(n)<<5 | r.num())
}

// VExt makes d the 16 bytes from the byte by on of n and m, one behind the other.
func (b *Buf) VExt(d, n, m VReg, by uint8) {
	b.word(0x6e000000 | uint32(m)<<16 | uint32(by)<<11 | uint32(n)<<5 | uint32(d))
}

// VTbl makes each byte of d the byte of the table that the one of m names, and zero
// when the table has none with that number. The table is n, or n and the register
// behind it.
func (b *Buf) VTbl(d, n VReg, registers uint8, m VReg) {
	b.word(0x4e000000 | uint32(m)<<16 | uint32(registers-1)<<13 | uint32(n)<<5 | uint32(d))
}
