package amd64

// VecOp is an instruction on vectors: in its low 32 bits its opcode, which is
// the same without and with a VEX prefix, and above them which forms it has.
// The methods below panic when the instruction lacks the form that they
// write.
//
// Every VecOp is named like its instruction. One that begins with V exists
// only with a VEX prefix; each of the others has one with it unless its group
// says otherwise, and that is the one whose name has a v more.
type VecOp uint64

// What a VecOp says above its opcode.
const (
	// The forms that exist.
	vecSSE VecOp = 1 << (32 + iota) // without a VEX prefix
	vec128                          // with the prefix and xmm registers
	vec256                          // with the prefix and ymm registers

	// What the operands are. An instruction with a VEX prefix has three of
	// them, the destination first; without one the second is the destination
	// too.
	vecTwo // only two with a VEX prefix too: the result has one source
	vecImm // a number of 8 bits stands last
	vecMem // the last operand but the number is always memory
	vecReg // it is never memory
	vecMov // a move that has the other direction too
	vecOwn // operands of another kind, so the general methods do not write it

	// What stands in the reg field of a shift by a number in the instruction,
	// in three bits.
	vecDigit

	vecAll    = vecSSE | vec128 | vec256
	vecScalar = vecSSE | vec128
	vecAVX    = vec128 | vec256

	// The place of the opcode.
	in0F  = VecOp(op0F)
	in66  = VecOp(op0F | pfx66)
	inF3  = VecOp(op0F | pfxF3)
	inF2  = VecOp(op0F | pfxF2)
	in38  = VecOp(op0F | op38 | pfx66)
	in3A  = VecOp(op0F | op3A | pfx66)
	vecW  = VecOp(rexW)
	in3AI = in3A | vecImm
	inSHA = VecOp(op0F|op38) | vecSSE
)

// Moves. VecMX and VexMX store with them. MOVLPS to MOVHPD move 64 bits
// between memory and the lower (L) or upper (H) half of an xmm register and
// keep the other half, which with a VEX prefix comes from the second operand.
// MOVHLPS gives the lower half of dst the upper one of src, MOVLHPS the upper
// one the lower one. MOVSS and MOVSD load and store one float and make the
// rest of the register zero when they load; between two registers, which only
// VecXX writes, they keep the rest of dst.
const (
	MOVAPS   = vecAll | vecTwo | vecMov | in0F | 0x28
	MOVAPD   = vecAll | vecTwo | vecMov | in66 | 0x28
	MOVUPS   = vecAll | vecTwo | vecMov | in0F | 0x10
	MOVUPD   = vecAll | vecTwo | vecMov | in66 | 0x10
	MOVDQA   = vecAll | vecTwo | vecMov | in66 | 0x6f
	MOVDQU   = vecAll | vecTwo | vecMov | inF3 | 0x6f
	MOVSS    = vecScalar | vecTwo | vecMov | inF3 | 0x10
	MOVSD    = vecScalar | vecTwo | vecMov | inF2 | 0x10
	MOVLPS   = vecScalar | vecMem | vecMov | in0F | 0x12
	MOVLPD   = vecScalar | vecMem | vecMov | in66 | 0x12
	MOVHPS   = vecScalar | vecMem | vecMov | in0F | 0x16
	MOVHPD   = vecScalar | vecMem | vecMov | in66 | 0x16
	MOVHLPS  = vecScalar | vecReg | in0F | 0x12
	MOVLHPS  = vecScalar | vecReg | in0F | 0x16
	MOVDDUP  = vecAll | vecTwo | inF2 | 0x12 // SSE3: every float64 with an even number twice
	MOVSLDUP = vecAll | vecTwo | inF3 | 0x12 // SSE3: every float32 with an even number twice
	MOVSHDUP = vecAll | vecTwo | inF3 | 0x16 // SSE3: with an odd number
)

// Arithmetic on integers. PADDS and PSUBS saturate with a sign, PADDUS and
// PSUBUS without. PMULH, PMULHU and PMULHRS keep the upper halves of the
// products; PMULUDQ and PMULDQ multiply the elements of 32 bits with an even
// number to 64 bits. PMADDWD and PMADDUBSW add neighbouring products, PHADD
// neighbouring elements, PSADBW the distances of 8 bytes.
const (
	PADDB   = vecAll | in66 | 0xfc
	PADDW   = vecAll | in66 | 0xfd
	PADDD   = vecAll | in66 | 0xfe
	PADDQ   = vecAll | in66 | 0xd4
	PSUBB   = vecAll | in66 | 0xf8
	PSUBW   = vecAll | in66 | 0xf9
	PSUBD   = vecAll | in66 | 0xfa
	PSUBQ   = vecAll | in66 | 0xfb
	PADDSB  = vecAll | in66 | 0xec
	PADDSW  = vecAll | in66 | 0xed
	PADDUSB = vecAll | in66 | 0xdc
	PADDUSW = vecAll | in66 | 0xdd
	PSUBSB  = vecAll | in66 | 0xe8
	PSUBSW  = vecAll | in66 | 0xe9
	PSUBUSB = vecAll | in66 | 0xd8
	PSUBUSW = vecAll | in66 | 0xd9
	PMULLW  = vecAll | in66 | 0xd5
	PMULHW  = vecAll | in66 | 0xe5
	PMULHUW = vecAll | in66 | 0xe4
	PMULUDQ = vecAll | in66 | 0xf4
	PMADDWD = vecAll | in66 | 0xf5
	PSADBW  = vecAll | in66 | 0xf6
	PAVGB   = vecAll | in66 | 0xe0
	PAVGW   = vecAll | in66 | 0xe3
	PMINUB  = vecAll | in66 | 0xda
	PMAXUB  = vecAll | in66 | 0xde
	PMINSW  = vecAll | in66 | 0xea
	PMAXSW  = vecAll | in66 | 0xee

	// SSSE3.
	PABSB     = vecAll | vecTwo | in38 | 0x1c
	PABSW     = vecAll | vecTwo | in38 | 0x1d
	PABSD     = vecAll | vecTwo | in38 | 0x1e
	PHADDW    = vecAll | in38 | 0x01
	PHADDD    = vecAll | in38 | 0x02
	PMADDUBSW = vecAll | in38 | 0x04
	PMULHRSW  = vecAll | in38 | 0x0b

	// SSE4.1.
	PMULLD = vecAll | in38 | 0x40
	PMULDQ = vecAll | in38 | 0x28
	PMINSB = vecAll | in38 | 0x38
	PMINSD = vecAll | in38 | 0x39
	PMINUW = vecAll | in38 | 0x3a
	PMINUD = vecAll | in38 | 0x3b
	PMAXSB = vecAll | in38 | 0x3c
	PMAXSD = vecAll | in38 | 0x3d
	PMAXUW = vecAll | in38 | 0x3e
	PMAXUD = vecAll | in38 | 0x3f
)

// Logic. PANDN and its relatives do ^dst & src, or ^x & y with a VEX prefix.
const (
	PAND   = vecAll | in66 | 0xdb
	PANDN  = vecAll | in66 | 0xdf
	POR    = vecAll | in66 | 0xeb
	PXOR   = vecAll | in66 | 0xef
	ANDPS  = vecAll | in0F | 0x54
	ANDPD  = vecAll | in66 | 0x54
	ANDNPS = vecAll | in0F | 0x55
	ANDNPD = vecAll | in66 | 0x55
	ORPS   = vecAll | in0F | 0x56
	ORPD   = vecAll | in66 | 0x56
	XORPS  = vecAll | in0F | 0x57
	XORPD  = vecAll | in66 | 0x57

	// PTEST sets the zero flag when x & y is zero and the carry flag when
	// ^x & y is. SSE4.1.
	PTEST = vecAll | vecTwo | in38 | 0x17
)

// Shifts of every element. The number of bits is in the instruction (VecShiftI
// and VexShiftI) or in the low 64 bits of the last operand, an xmm register or
// 16 bytes of memory. A number as large as the element or larger gives what
// shifting bit by bit does. The VPS instructions, of AVX2, have a number for
// each element.
const (
	PSLLW = vecAll | in66 | 0xf1 | 6*vecDigit
	PSLLD = vecAll | in66 | 0xf2 | 6*vecDigit
	PSLLQ = vecAll | in66 | 0xf3 | 6*vecDigit
	PSRLW = vecAll | in66 | 0xd1 | 2*vecDigit
	PSRLD = vecAll | in66 | 0xd2 | 2*vecDigit
	PSRLQ = vecAll | in66 | 0xd3 | 2*vecDigit
	PSRAW = vecAll | in66 | 0xe1 | 4*vecDigit
	PSRAD = vecAll | in66 | 0xe2 | 4*vecDigit

	// PSLLDQ and PSRLDQ shift each 128 bits by bytes. They have only the form
	// of VecShiftI and VexShiftI.
	PSLLDQ = vecAll | vecOwn | in66 | 0x73 | 7*vecDigit
	PSRLDQ = vecAll | vecOwn | in66 | 0x73 | 3*vecDigit

	VPSLLVD = vecAVX | in38 | 0x47
	VPSLLVQ = vecAVX | in38 | vecW | 0x47
	VPSRLVD = vecAVX | in38 | 0x45
	VPSRLVQ = vecAVX | in38 | vecW | 0x45
	VPSRAVD = vecAVX | in38 | 0x46
)

// Comparisons, which give an element of ones where they hold. Those of
// integers are for equality and for greater with a sign. CMPPS and its
// relatives take a CmpOp as their number.
const (
	PCMPEQB = vecAll | in66 | 0x74
	PCMPEQW = vecAll | in66 | 0x75
	PCMPEQD = vecAll | in66 | 0x76
	PCMPEQQ = vecAll | in38 | 0x29 // SSE4.1
	PCMPGTB = vecAll | in66 | 0x64
	PCMPGTW = vecAll | in66 | 0x65
	PCMPGTD = vecAll | in66 | 0x66
	PCMPGTQ = vecAll | in38 | 0x37 // SSE4.2
	CMPPS   = vecAll | vecImm | in0F | 0xc2
	CMPPD   = vecAll | vecImm | in66 | 0xc2
	CMPSS   = vecScalar | vecImm | inF3 | 0xc2
	CMPSD   = vecScalar | vecImm | inF2 | 0xc2

	// The comparisons of one float, which set the flags (see Ucomi).
	UCOMISS = vecScalar | vecTwo | in0F | 0x2e
	UCOMISD = vecScalar | vecTwo | in66 | 0x2e
)

// CmpOp is a comparison of floats, the number in CMPPS and its relatives.
type CmpOp = uint8

// The comparisons that every form has. With a NaN the first four and CmpOrd
// do not hold, and their opposites and CmpUnord do. For greater, exchange the
// operands.
const (
	CmpEQ CmpOp = iota
	CmpLT
	CmpLE
	CmpUnord
	CmpNEQ
	CmpNLT
	CmpNLE
	CmpOrd
)

// Rearranging. With ymm registers each half is done for itself, but for the
// VPERM instructions and VPBLENDD.
const (
	PSHUFB     = vecAll | in38 // the opcode 00, SSSE3
	PSHUFD     = vecAll | vecTwo | vecImm | in66 | 0x70
	PSHUFHW    = vecAll | vecTwo | vecImm | inF3 | 0x70
	PSHUFLW    = vecAll | vecTwo | vecImm | inF2 | 0x70
	SHUFPS     = vecAll | vecImm | in0F | 0xc6
	SHUFPD     = vecAll | vecImm | in66 | 0xc6
	PUNPCKLBW  = vecAll | in66 | 0x60
	PUNPCKLWD  = vecAll | in66 | 0x61
	PUNPCKLDQ  = vecAll | in66 | 0x62
	PUNPCKLQDQ = vecAll | in66 | 0x6c
	PUNPCKHBW  = vecAll | in66 | 0x68
	PUNPCKHWD  = vecAll | in66 | 0x69
	PUNPCKHDQ  = vecAll | in66 | 0x6a
	PUNPCKHQDQ = vecAll | in66 | 0x6d
	UNPCKLPS   = vecAll | in0F | 0x14
	UNPCKLPD   = vecAll | in66 | 0x14
	UNPCKHPS   = vecAll | in0F | 0x15
	UNPCKHPD   = vecAll | in66 | 0x15
	PACKSSWB   = vecAll | in66 | 0x63
	PACKSSDW   = vecAll | in66 | 0x6b
	PACKUSWB   = vecAll | in66 | 0x67
	PACKUSDW   = vecAll | in38 | 0x2b  // SSE4.1
	PALIGNR    = vecAll | in3AI | 0x0f // SSSE3
	PBLENDW    = vecAll | in3AI | 0x0e // SSE4.1
	BLENDPS    = vecAll | in3AI | 0x0c // SSE4.1
	BLENDPD    = vecAll | in3AI | 0x0d // SSE4.1
	INSERTPS   = vecScalar | in3AI | 0x21

	// Select by the top bit of every element of the mask, of SSE4.1: without
	// a VEX prefix the mask is xmm0, which is no operand, and VecXX and VecXM
	// write it. With one VexBlendv does.
	PBLENDVB   = vecSSE | in38 | 0x10
	BLENDVPS   = vecSSE | in38 | 0x14
	BLENDVPD   = vecSSE | in38 | 0x15
	VPBLENDVB  = vecAVX | vecOwn | in3A | 0x4c
	VBLENDVPS  = vecAVX | vecOwn | in3A | 0x4a
	VBLENDVPD  = vecAVX | vecOwn | in3A | 0x4b
	VPBLENDD   = vecAVX | in3AI | 0x02
	VPERMD     = vec256 | in38 | 0x36
	VPERMPS    = vec256 | in38 | 0x16
	VPERMQ     = vec256 | vecTwo | in3AI | vecW // the opcode 00
	VPERMPD    = vec256 | vecTwo | in3AI | vecW | 0x01
	VPERM2I128 = vec256 | in3AI | 0x46
	VPERM2F128 = vec256 | in3AI | 0x06

	// One half of 128 bits: the last operand of the insertions is an xmm
	// register or 16 bytes of memory, and the number says which half it
	// becomes. The extractions are for VexExtract128. The F ones are of AVX.
	VINSERTI128  = vec256 | in3AI | 0x38
	VINSERTF128  = vec256 | in3AI | 0x18
	VEXTRACTI128 = vec256 | vecOwn | in3AI | 0x39
	VEXTRACTF128 = vec256 | vecOwn | in3AI | 0x19

	// One element, or 128 bits, to every place. The source is an xmm register
	// or memory; from memory VBROADCASTSS, SD and F128 are of AVX.
	VPBROADCASTB   = vecAVX | vecTwo | in38 | 0x78
	VPBROADCASTW   = vecAVX | vecTwo | in38 | 0x79
	VPBROADCASTD   = vecAVX | vecTwo | in38 | 0x58
	VPBROADCASTQ   = vecAVX | vecTwo | in38 | 0x59
	VBROADCASTSS   = vecAVX | vecTwo | in38 | 0x18
	VBROADCASTSD   = vec256 | vecTwo | in38 | 0x19
	VBROADCASTI128 = vec256 | vecTwo | vecMem | in38 | 0x5a
	VBROADCASTF128 = vec256 | vecTwo | vecMem | in38 | 0x1a

	// Load only the elements whose mask, the second operand, has its top bit
	// set, and make the others zero. VexMaskStore stores so.
	VPMASKMOVD = vecAVX | vecMem | in38 | 0x8c
	VPMASKMOVQ = vecAVX | vecMem | in38 | vecW | 0x8c
	VMASKMOVPS = vecAVX | vecMem | in38 | 0x2c
	VMASKMOVPD = vecAVX | vecMem | in38 | 0x2d
)

// Conversions. The PMOV instructions, of SSE4.1, widen the lower elements of
// an xmm register, or as many bytes of memory as they need, with a sign (SX)
// or without (ZX). Those between float64 and 32 bits have an xmm register on
// the side of the 32 bits. CVTT cuts off what is behind the point.
const (
	PMOVSXBW  = vecAll | vecTwo | in38 | 0x20
	PMOVSXBD  = vecAll | vecTwo | in38 | 0x21
	PMOVSXBQ  = vecAll | vecTwo | in38 | 0x22
	PMOVSXWD  = vecAll | vecTwo | in38 | 0x23
	PMOVSXWQ  = vecAll | vecTwo | in38 | 0x24
	PMOVSXDQ  = vecAll | vecTwo | in38 | 0x25
	PMOVZXBW  = vecAll | vecTwo | in38 | 0x30
	PMOVZXBD  = vecAll | vecTwo | in38 | 0x31
	PMOVZXBQ  = vecAll | vecTwo | in38 | 0x32
	PMOVZXWD  = vecAll | vecTwo | in38 | 0x33
	PMOVZXWQ  = vecAll | vecTwo | in38 | 0x34
	PMOVZXDQ  = vecAll | vecTwo | in38 | 0x35
	CVTDQ2PS  = vecAll | vecTwo | in0F | 0x5b
	CVTPS2DQ  = vecAll | vecTwo | in66 | 0x5b
	CVTTPS2DQ = vecAll | vecTwo | inF3 | 0x5b
	CVTDQ2PD  = vecAll | vecTwo | inF3 | 0xe6
	CVTPD2DQ  = vecAll | vecTwo | inF2 | 0xe6
	CVTTPD2DQ = vecAll | vecTwo | in66 | 0xe6
	CVTPS2PD  = vecAll | vecTwo | in0F | 0x5a
	CVTPD2PS  = vecAll | vecTwo | in66 | 0x5a
	CVTSS2SD  = vecScalar | inF3 | 0x5a
	CVTSD2SS  = vecScalar | inF2 | 0x5a
)

// Arithmetic on floats: PS and PD work on every element, SS and SD on the
// first, and keep the others of the second operand with a VEX prefix. MINPS
// and MAXPS give the last operand when one is a NaN or both are zeros.
const (
	ADDPS    = vecAll | in0F | 0x58
	ADDPD    = vecAll | in66 | 0x58
	ADDSS    = vecScalar | inF3 | 0x58
	ADDSD    = vecScalar | inF2 | 0x58
	MULPS    = vecAll | in0F | 0x59
	MULPD    = vecAll | in66 | 0x59
	MULSS    = vecScalar | inF3 | 0x59
	MULSD    = vecScalar | inF2 | 0x59
	SUBPS    = vecAll | in0F | 0x5c
	SUBPD    = vecAll | in66 | 0x5c
	SUBSS    = vecScalar | inF3 | 0x5c
	SUBSD    = vecScalar | inF2 | 0x5c
	MINPS    = vecAll | in0F | 0x5d
	MINPD    = vecAll | in66 | 0x5d
	MINSS    = vecScalar | inF3 | 0x5d
	MINSD    = vecScalar | inF2 | 0x5d
	DIVPS    = vecAll | in0F | 0x5e
	DIVPD    = vecAll | in66 | 0x5e
	DIVSS    = vecScalar | inF3 | 0x5e
	DIVSD    = vecScalar | inF2 | 0x5e
	MAXPS    = vecAll | in0F | 0x5f
	MAXPD    = vecAll | in66 | 0x5f
	MAXSS    = vecScalar | inF3 | 0x5f
	MAXSD    = vecScalar | inF2 | 0x5f
	SQRTPS   = vecAll | vecTwo | in0F | 0x51
	SQRTPD   = vecAll | vecTwo | in66 | 0x51
	SQRTSS   = vecScalar | inF3 | 0x51
	SQRTSD   = vecScalar | inF2 | 0x51
	HADDPS   = vecAll | inF2 | 0x7c // SSE3
	HADDPD   = vecAll | in66 | 0x7c // SSE3
	ADDSUBPS = vecAll | inF2 | 0xd0 // SSE3
	ADDSUBPD = vecAll | in66 | 0xd0 // SSE3
)

// Cryptography. The AES instructions and PCLMULQDQ have VEX forms with xmm
// registers alone, the SHA instructions have none. SHA256RNDS2 has a third
// operand that is always xmm0.
const (
	AESENC          = vecScalar | in38 | 0xdc
	AESENCLAST      = vecScalar | in38 | 0xdd
	AESDEC          = vecScalar | in38 | 0xde
	AESDECLAST      = vecScalar | in38 | 0xdf
	AESIMC          = vecScalar | vecTwo | in38 | 0xdb
	AESKEYGENASSIST = vecScalar | vecTwo | in3AI | 0xdf
	PCLMULQDQ       = vecScalar | in3AI | 0x44
	SHA1RNDS4       = vecSSE | vecImm | VecOp(op0F|op3A) | 0xcc
	SHA1NEXTE       = inSHA | 0xc8
	SHA1MSG1        = inSHA | 0xc9
	SHA1MSG2        = inSHA | 0xca
	SHA256RNDS2     = inSHA | 0xcb
	SHA256MSG1      = inSHA | 0xcc
	SHA256MSG2      = inSHA | 0xcd
)

// The instructions between vectors and integer registers. The methods that
// write them take a width instead.
const (
	opMovd      = vecScalar | vecOwn | in66 | 0x6e // and 7e for the other direction
	opPmovmskb  = vecAll | vecOwn | vecReg | in66 | 0xd7
	opMovmskps  = vecAll | vecOwn | vecReg | in0F | 0x50
	opMovmskpd  = vecAll | vecOwn | vecReg | in66 | 0x50
	opPextrb    = vecScalar | vecOwn | in3AI | 0x14
	opPextrw    = vecScalar | vecOwn | in3AI | 0x15 // to memory
	opPextrwR   = vecScalar | vecOwn | vecImm | vecReg | in66 | 0xc5
	opPextrd    = vecScalar | vecOwn | in3AI | 0x16
	opPextrq    = opPextrd | vecW
	opExtractps = vecScalar | vecOwn | in3AI | 0x17
	opPinsrb    = vecScalar | vecOwn | in3AI | 0x20
	opPinsrw    = vecScalar | vecOwn | vecImm | in66 | 0xc4
	opPinsrd    = vecScalar | vecOwn | in3AI | 0x22
	opPinsrq    = opPinsrd | vecW
	opCvtsi2ss  = vecScalar | vecOwn | inF3 | 0x2a
	opCvtsi2sd  = vecScalar | vecOwn | inF2 | 0x2a
	opCvttss2si = vecScalar | vecOwn | inF3 | 0x2c
	opCvttsd2si = vecScalar | vecOwn | inF2 | 0x2c
	opCvtss2si  = vecScalar | vecOwn | inF3 | 0x2d
	opCvtsd2si  = vecScalar | vecOwn | inF2 | 0x2d
)

// code returns the opcode alone.
func (op VecOp) code() opcode { return opcode(op & 0xffffffff) }

// has panics when the bits of op under mask are not want: the caller asks for
// a form that the instruction does not have.
func (op VecOp) has(mask, want VecOp) opcode {
	if op&mask != want {
		panic("amd64: the vector instruction has no such form")
	}
	return op.code()
}

// store returns the opcode of a move in the other direction, from the
// register to the r/m operand.
func (op VecOp) store() opcode {
	if byte(op) == 0x6f { // movdqa, movdqu
		return op.code() | 0x10
	}
	return op.code() | 1
}

// byNumber returns the opcode of a shift by a number in the instruction, and
// what stands in its reg field.
func (op VecOp) byNumber(form VecOp) (opcode, uint8) {
	digit := uint8(op / vecDigit)
	if digit == 0 || op&form == 0 {
		panic("amd64: the vector instruction has no such form")
	}
	return op.code()&^0xf0 | 0x70, digit
}

// --- vectors, without a VEX prefix ---

// source returns the register that the VEX prefix of an instruction holds
// whose destination is one of its operands too: that one, or none for an
// instruction that has one source anyway.
func (op VecOp) source(dst XReg) uint8 {
	if op&vecTwo != 0 {
		return 0
	}
	return uint8(dst)
}

// VecXX does dst = dst op src, or dst = op src for an instruction with one
// source.
func (b *Buf) VecXX(op VecOp, dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.vecAVX(op, dst, src)
		return
	}
	b.opRR(op.has(vecSSE|vecImm|vecMem|vecOwn, vecSSE), uint8(dst), uint8(src))
}

// vecAVX is VecXX with a VEX prefix.
func (b *Buf) vecAVX(op VecOp, dst, src XReg) {
	b.written |= 1 << dst
	form := vec128 << b.vecLen
	if op&(vecTwo|vecMov) == vecTwo|vecMov {
		// Between registers MOVSS and MOVSD have three operands.
		op.has(vec256, vec256)
		b.vexMove(op, b.vecLen, uint8(dst), 0, uint8(src))
		return
	}
	b.vexRR(op.has(form|vecImm|vecMem|vecOwn, form), b.vecLen, uint8(dst), op.source(dst), uint8(src))
}

// VecXM is VecXX with the source in memory. Where it has 16 bytes its address
// must be a multiple of 16, but for MOVUPS, MOVUPD and MOVDQU.
func (b *Buf) VecXM(op VecOp, dst XReg, m Mem) {
	b.written |= 1 << dst
	if b.avx {
		form := vec128 << b.vecLen
		code := op.has(form|vecImm|vecReg|vecOwn, form)
		b.vexM(code, b.vecLen, uint8(dst), op.source(dst), m, 0)
		return
	}
	b.opM(op.has(vecSSE|vecImm|vecReg|vecOwn, vecSSE), uint8(dst), m, 0)
}

// VecXXI is VecXX for an instruction with a number.
func (b *Buf) VecXXI(op VecOp, dst, src XReg, n uint8) {
	b.written |= 1 << dst
	if b.avx {
		form := vec128 << b.vecLen
		code := op.has(form|vecImm|vecMem|vecOwn, form|vecImm)
		b.vexRR(code, b.vecLen, uint8(dst), op.source(dst), uint8(src))
		b.Code = append(b.Code, n)
		return
	}
	b.opRR(op.has(vecSSE|vecImm|vecMem|vecOwn, vecSSE|vecImm), uint8(dst), uint8(src))
	b.Code = append(b.Code, n)
}

// VecXMI is VecXM for an instruction with a number.
func (b *Buf) VecXMI(op VecOp, dst XReg, m Mem, n uint8) {
	b.written |= 1 << dst
	if b.avx {
		form := vec128 << b.vecLen
		code := op.has(form|vecImm|vecReg|vecOwn, form|vecImm)
		b.vexM(code, b.vecLen, uint8(dst), op.source(dst), m, 1)
		b.Code = append(b.Code, n)
		return
	}
	b.opM(op.has(vecSSE|vecImm|vecReg|vecOwn, vecSSE|vecImm), uint8(dst), m, 1)
	b.Code = append(b.Code, n)
}

// VecMX stores src in memory with one of the moves MOVAPS to MOVHPD.
func (b *Buf) VecMX(op VecOp, m Mem, src XReg) {
	if b.avx {
		b.VexMX(op, b.vecLen, m, src)
		return
	}
	op.has(vecSSE|vecMov, vecSSE|vecMov)
	b.opM(op.store(), uint8(src), m, 0)
}

// VecShiftI shifts every element of x by n bits, or with PSLLDQ and PSRLDQ the
// whole of it by n bytes.
func (b *Buf) VecShiftI(op VecOp, x XReg, n uint8) {
	b.written |= 1 << x
	if b.avx {
		b.VexShiftI(op, b.vecLen, x, x, n)
		return
	}
	code, digit := op.byNumber(vecSSE)
	b.opRR(code, digit, uint8(x))
	b.Code = append(b.Code, n)
}

// movmsk has the instruction of Movmsk for each width.
func movmsk(w Width) VecOp {
	switch w {
	case W8:
		return opPmovmskb
	case W32:
		return opMovmskps
	case W64:
		return opMovmskpd
	}
	panic("amd64: no instruction takes the top bits of elements of this width")
}

// Movmsk gives dst the top bits of the elements of src, which have the width
// w (W8, W32 or W64), that of the first element as the lowest bit.
func (b *Buf) Movmsk(w Width, dst Reg, src XReg) {
	if b.avx {
		b.VexMovmsk(w, b.vecLen, dst, src)
		return
	}
	b.opRR(movmsk(w).code(), uint8(dst), uint8(src))
}

// pextr has the instruction of Pextr for each width, where W16 is the one to
// memory.
var pextr = [9]VecOp{W8: opPextrb, W16: opPextrw, W32: opPextrd, W64: opPextrq}

// pinsr has the instruction of Pinsr for each width.
var pinsr = [9]VecOp{W8: opPinsrb, W16: opPinsrw, W32: opPinsrd, W64: opPinsrq}

// Pextr gives dst the element n of src, which has the width w, without a
// sign. All but W16 is of SSE4.1.
func (b *Buf) Pextr(w Width, dst Reg, src XReg, n uint8) {
	if w == W16 {
		b.opRR(opPextrwR.code(), uint8(dst), uint8(src))
	} else {
		b.opRR(pextr[w].has(vecOwn, vecOwn), uint8(src), uint8(dst))
	}
	b.Code = append(b.Code, n)
}

// PextrM stores the element n of src. Every width is of SSE4.1.
func (b *Buf) PextrM(w Width, m Mem, src XReg, n uint8) {
	b.opM(pextr[w].has(vecOwn, vecOwn), uint8(src), m, 1)
	b.Code = append(b.Code, n)
}

// Pinsr gives the element n of dst, which has the width w, the low part of
// src. All but W16 is of SSE4.1.
func (b *Buf) Pinsr(w Width, dst XReg, src Reg, n uint8) {
	b.written |= 1 << dst
	b.opRR(pinsr[w].has(vecOwn, vecOwn), uint8(dst), uint8(src))
	b.Code = append(b.Code, n)
}

// PinsrM is Pinsr with the element in memory.
func (b *Buf) PinsrM(w Width, dst XReg, m Mem, n uint8) {
	b.written |= 1 << dst
	b.opM(pinsr[w].has(vecOwn, vecOwn), uint8(dst), m, 1)
	b.Code = append(b.Code, n)
}

// --- vectors, with a VEX prefix ---

// VexXXX does dst = x op y.
func (b *Buf) VexXXX(op VecOp, l VecLen, dst, x, y XReg) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexRR(op.has(form|vecTwo|vecImm|vecMem|vecOwn, form), l, uint8(dst), uint8(x), uint8(y))
}

// VexXXM is VexXXX with y in memory. Its address needs no alignment, as that
// of every operand of an instruction with the prefix but MOVAPS, MOVAPD and
// MOVDQA.
func (b *Buf) VexXXM(op VecOp, l VecLen, dst, x XReg, m Mem) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexM(op.has(form|vecTwo|vecImm|vecReg|vecOwn, form), l, uint8(dst), uint8(x), m, 0)
}

// VexXXXI is VexXXX for an instruction with a number.
func (b *Buf) VexXXXI(op VecOp, l VecLen, dst, x, y XReg, n uint8) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexRR(op.has(form|vecTwo|vecImm|vecMem|vecOwn, form|vecImm), l, uint8(dst), uint8(x), uint8(y))
	b.Code = append(b.Code, n)
}

// VexXXMI is VexXXM for an instruction with a number.
func (b *Buf) VexXXMI(op VecOp, l VecLen, dst, x XReg, m Mem, n uint8) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexM(op.has(form|vecTwo|vecImm|vecReg|vecOwn, form|vecImm), l, uint8(dst), uint8(x), m, 1)
	b.Code = append(b.Code, n)
}

// VexXX does dst = op src, for an instruction with one source. When the two
// have different lengths, l is that of the longer one. The moves between
// registers are for VexMov.
func (b *Buf) VexXX(op VecOp, l VecLen, dst, src XReg) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexRR(op.has(form|vecTwo|vecImm|vecMem|vecMov|vecOwn, form|vecTwo), l, uint8(dst), 0, uint8(src))
}

// VexXM is VexXX with the source in memory, and loads with the moves MOVAPS
// to MOVSD.
func (b *Buf) VexXM(op VecOp, l VecLen, dst XReg, m Mem) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexM(op.has(form|vecTwo|vecImm|vecReg|vecOwn, form|vecTwo), l, uint8(dst), 0, m, 0)
}

// VexXXI is VexXX for an instruction with a number.
func (b *Buf) VexXXI(op VecOp, l VecLen, dst, src XReg, n uint8) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexRR(op.has(form|vecTwo|vecImm|vecMem|vecOwn, form|vecTwo|vecImm), l, uint8(dst), 0, uint8(src))
	b.Code = append(b.Code, n)
}

// VexXMI is VexXM for an instruction with a number.
func (b *Buf) VexXMI(op VecOp, l VecLen, dst XReg, m Mem, n uint8) {
	b.written |= 1 << dst
	form := vec128 << l
	b.vexM(op.has(form|vecTwo|vecImm|vecReg|vecOwn, form|vecTwo|vecImm), l, uint8(dst), 0, m, 1)
	b.Code = append(b.Code, n)
}

// VexMX stores src in memory with one of the moves MOVAPS to MOVHPD.
func (b *Buf) VexMX(op VecOp, l VecLen, m Mem, src XReg) {
	form := vec128 << l
	op.has(form|vecMov, form|vecMov)
	b.vexM(op.store(), l, uint8(src), 0, m, 0)
}

// VexMov copies src to dst (vmovaps). With L128 the upper half of the ymm
// register becomes zero.
func (b *Buf) VexMov(l VecLen, dst, src XReg) {
	b.written |= 1 << dst
	b.vexMove(MOVAPS, l, uint8(dst), 0, uint8(src))
}

// vexMove writes a move between registers. A store to a register does the
// same, and is shorter when only src is above 7.
func (b *Buf) vexMove(op VecOp, l VecLen, dst, v, src uint8) {
	if dst < 8 && src >= 8 {
		b.vexRR(op.store(), l, src, v, dst)
		return
	}
	b.vexRR(op.code(), l, dst, v, src)
}

// VexShiftI gives dst the elements of src shifted by n bits, or with PSLLDQ
// and PSRLDQ each 128 bits of it shifted by n bytes.
func (b *Buf) VexShiftI(op VecOp, l VecLen, dst, src XReg, n uint8) {
	b.written |= 1 << dst
	code, digit := op.byNumber(vec128 << l)
	b.vexRR(code, l, digit, uint8(dst), uint8(src))
	b.Code = append(b.Code, n)
}

// blend checks that op is for VexBlendv.
func blend(op VecOp) opcode {
	if op != VPBLENDVB && op != VBLENDVPS && op != VBLENDVPD {
		panic("amd64: VexBlendv takes VPBLENDVB, VBLENDVPS or VBLENDVPD")
	}
	return op.code()
}

// VexBlendv gives dst the elements of y where the top bit of the element of
// mask is set, and those of x elsewhere. The op is VPBLENDVB (of AVX2 with
// L256), VBLENDVPS or VBLENDVPD.
func (b *Buf) VexBlendv(op VecOp, l VecLen, dst, x, y, mask XReg) {
	b.written |= 1 << dst
	b.vexRR(blend(op), l, uint8(dst), uint8(x), uint8(y))
	b.Code = append(b.Code, byte(mask)<<4)
}

// VexBlendvM is VexBlendv with y in memory.
func (b *Buf) VexBlendvM(op VecOp, l VecLen, dst, x XReg, m Mem, mask XReg) {
	b.written |= 1 << dst
	b.vexM(blend(op), l, uint8(dst), uint8(x), m, 1)
	b.Code = append(b.Code, byte(mask)<<4)
}

// extract128 checks that op is for VexExtract128.
func extract128(op VecOp) opcode {
	if op != VEXTRACTI128 && op != VEXTRACTF128 {
		panic("amd64: VexExtract128 takes VEXTRACTI128 or VEXTRACTF128")
	}
	return op.code()
}

// VexExtract128 gives dst the lower (n = 0) or upper (n = 1) half of the 256
// bits of src. The op is VEXTRACTI128, of AVX2, or VEXTRACTF128, of AVX.
func (b *Buf) VexExtract128(op VecOp, dst, src XReg, n uint8) {
	b.written |= 1 << dst
	b.vexRR(extract128(op), L256, uint8(src), 0, uint8(dst))
	b.Code = append(b.Code, n)
}

// VexExtract128M stores the half in memory.
func (b *Buf) VexExtract128M(op VecOp, m Mem, src XReg, n uint8) {
	b.vexM(extract128(op), L256, uint8(src), 0, m, 1)
	b.Code = append(b.Code, n)
}

// maskStore returns the opcode that stores for one of the masked loads.
func maskStore(op VecOp) opcode { return op.code() + 2 }

// VexMaskStore stores only the elements of src whose element of mask has its
// top bit set, and writes nothing else. The op is VPMASKMOVD or VPMASKMOVQ, of
// AVX2, or VMASKMOVPS or VMASKMOVPD, of AVX.
func (b *Buf) VexMaskStore(op VecOp, l VecLen, m Mem, mask, src XReg) {
	if op != VPMASKMOVD && op != VPMASKMOVQ && op != VMASKMOVPS && op != VMASKMOVPD {
		panic("amd64: VexMaskStore takes one of the VPMASKMOV and VMASKMOV instructions")
	}
	b.vexM(maskStore(op), l, uint8(src), uint8(mask), m, 0)
}

// VexMovmsk is Movmsk for a vector of the length l.
func (b *Buf) VexMovmsk(w Width, l VecLen, dst Reg, src XReg) {
	b.vexRR(movmsk(w).code(), l, uint8(dst), 0, uint8(src))
}

// VexPextr is Pextr with the prefix.
func (b *Buf) VexPextr(w Width, dst Reg, src XReg, n uint8) {
	if w == W16 {
		b.vexRR(opPextrwR.code(), L128, uint8(dst), 0, uint8(src))
	} else {
		b.vexRR(pextr[w].has(vecOwn, vecOwn), L128, uint8(src), 0, uint8(dst))
	}
	b.Code = append(b.Code, n)
}

// VexPextrM is PextrM with the prefix.
func (b *Buf) VexPextrM(w Width, m Mem, src XReg, n uint8) {
	b.vexM(pextr[w].has(vecOwn, vecOwn), L128, uint8(src), 0, m, 1)
	b.Code = append(b.Code, n)
}

// VexPinsr gives dst the elements of x, with the low part of src as the
// element n.
func (b *Buf) VexPinsr(w Width, dst, x XReg, src Reg, n uint8) {
	b.written |= 1 << dst
	b.vexRR(pinsr[w].has(vecOwn, vecOwn), L128, uint8(dst), uint8(x), uint8(src))
	b.Code = append(b.Code, n)
}

// VexPinsrM is VexPinsr with the element in memory.
func (b *Buf) VexPinsrM(w Width, dst, x XReg, m Mem, n uint8) {
	b.written |= 1 << dst
	b.vexM(pinsr[w].has(vecOwn, vecOwn), L128, uint8(dst), uint8(x), m, 1)
	b.Code = append(b.Code, n)
}

// VexMovdXR is MovdXR with the prefix: the rest of the 256 bits of dst
// becomes zero.
func (b *Buf) VexMovdXR(w Width, dst XReg, src Reg) {
	b.written |= 1 << dst
	b.vexRR(opMovd.code()|wide[w], L128, uint8(dst), 0, uint8(src))
}

// VexMovdRX is MovdRX with the prefix.
func (b *Buf) VexMovdRX(w Width, dst Reg, src XReg) {
	b.vexRR(opMovd.code()|0x10|wide[w], L128, uint8(src), 0, uint8(dst))
}

// VexCvtIntFloat is CvtIntFloat with the prefix: the elements of dst behind
// the first are those of x.
func (b *Buf) VexCvtIntFloat(w Width, dst, x XReg, iw Width, src Reg) {
	b.written |= 1 << dst
	b.vexRR(0x2a|scalar[w]|wide[iw], L128, uint8(dst), uint8(x), uint8(src))
}

// VexCvtFloatInt is CvtFloatInt with the prefix.
func (b *Buf) VexCvtFloatInt(w, iw Width, dst Reg, src XReg) {
	b.vexRR(0x2c|scalar[w]|wide[iw], L128, uint8(dst), 0, uint8(src))
}

// Vzeroupper makes the upper halves of all ymm registers zero. Without it the
// instructions without a VEX prefix that follow may be slow.
func (b *Buf) Vzeroupper() { b.Code = append(b.Code, 0xc5, 0xf8, 0x77) }
