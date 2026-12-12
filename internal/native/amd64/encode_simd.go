package amd64

import (
	"math"
	"slices"
	"strings"
)

// vecForm is a group of vector instructions that take the same operands. V is
// an xmm register, or a ymm register in the form with 256 bits, X always an
// xmm register, R an integer register, M memory and I a number. What stands
// in brackets is there only with a VEX prefix.
type vecForm uint8

const (
	vecBin     vecForm = iota // V, (V,) V/M and I when the VecOp has vecImm
	vecUn                     // V, V/M and I when it has vecImm
	vecWiden                  // V, X/M: memory of half the size of V or less
	vecNarrow                 // X, V/M
	vecSplat                  // V, X/M: the size of the memory stays with 256 bits
	vecShift                  // V, (V,) X/M, or I in place of the last
	vecShiftB                 // V, (V,) I
	vecMove                   // V, V/M or M, V
	vecMove1                  // X, (X,) X or X, M or M, X: movss, movsd
	vecHalf                   // X, (X,) M or M, X
	vecMask                   // R, V
	vecExtract                // R/M, X, I
	vecInsert                 // X, (X,) R/M, I
	vecXMM0                   // X, X/M, and xmm0, which need not be written
	vecBlendv                 // V, V, V/M, V
	vecIns128                 // V, V, X/M, I
	vecExt128                 // X/M, V, I
	vecMasked                 // V, V, M or M, V, V
	vecMovd                   // X, R/M or R/M, X: movd, movq
	vecFromInt                // X, (X,) R/M
	vecToInt                  // R, X/M
)

// vecInst says what Encode has to know about an instruction on vectors
// besides its VecOp.
type vecInst struct {
	name string
	op   VecOp
	form vecForm
	size uint8 // of the memory in bytes, with 128 bits
}

// vecTable holds the instructions on vectors, in the order of their names. It
// is data of the compiler's executable, so nothing is built when it starts. An
// instruction that exists without and with a VEX prefix is here once, without
// the v that the second name begins with.
var vecTable = [...]vecInst{
	{"addpd", ADDPD, vecBin, 16},
	{"addps", ADDPS, vecBin, 16},
	{"addsd", ADDSD, vecBin, 8},
	{"addss", ADDSS, vecBin, 4},
	{"addsubpd", ADDSUBPD, vecBin, 16},
	{"addsubps", ADDSUBPS, vecBin, 16},
	{"aesdec", AESDEC, vecBin, 16},
	{"aesdeclast", AESDECLAST, vecBin, 16},
	{"aesenc", AESENC, vecBin, 16},
	{"aesenclast", AESENCLAST, vecBin, 16},
	{"aesimc", AESIMC, vecUn, 16},
	{"aeskeygenassist", AESKEYGENASSIST, vecUn, 16},
	{"andnpd", ANDNPD, vecBin, 16},
	{"andnps", ANDNPS, vecBin, 16},
	{"andpd", ANDPD, vecBin, 16},
	{"andps", ANDPS, vecBin, 16},
	{"blendpd", BLENDPD, vecBin, 16},
	{"blendps", BLENDPS, vecBin, 16},
	{"blendvpd", BLENDVPD, vecXMM0, 16},
	{"blendvps", BLENDVPS, vecXMM0, 16},
	{"cmppd", CMPPD, vecBin, 16},
	{"cmpps", CMPPS, vecBin, 16},
	{"cmpsd", CMPSD, vecBin, 8},
	{"cmpss", CMPSS, vecBin, 4},
	{"cvtdq2pd", CVTDQ2PD, vecWiden, 8},
	{"cvtdq2ps", CVTDQ2PS, vecUn, 16},
	{"cvtpd2dq", CVTPD2DQ, vecNarrow, 16},
	{"cvtpd2ps", CVTPD2PS, vecNarrow, 16},
	{"cvtps2dq", CVTPS2DQ, vecUn, 16},
	{"cvtps2pd", CVTPS2PD, vecWiden, 8},
	{"cvtsd2si", opCvtsd2si, vecToInt, 8},
	{"cvtsd2ss", CVTSD2SS, vecBin, 8},
	{"cvtsi2sd", opCvtsi2sd, vecFromInt, 0},
	{"cvtsi2ss", opCvtsi2ss, vecFromInt, 0},
	{"cvtss2sd", CVTSS2SD, vecBin, 4},
	{"cvtss2si", opCvtss2si, vecToInt, 4},
	{"cvttpd2dq", CVTTPD2DQ, vecNarrow, 16},
	{"cvttps2dq", CVTTPS2DQ, vecUn, 16},
	{"cvttsd2si", opCvttsd2si, vecToInt, 8},
	{"cvttss2si", opCvttss2si, vecToInt, 4},
	{"divpd", DIVPD, vecBin, 16},
	{"divps", DIVPS, vecBin, 16},
	{"divsd", DIVSD, vecBin, 8},
	{"divss", DIVSS, vecBin, 4},
	{"extractps", opExtractps, vecExtract, 4},
	{"haddpd", HADDPD, vecBin, 16},
	{"haddps", HADDPS, vecBin, 16},
	{"insertps", INSERTPS, vecBin, 4},
	{"maxpd", MAXPD, vecBin, 16},
	{"maxps", MAXPS, vecBin, 16},
	{"maxsd", MAXSD, vecBin, 8},
	{"maxss", MAXSS, vecBin, 4},
	{"minpd", MINPD, vecBin, 16},
	{"minps", MINPS, vecBin, 16},
	{"minsd", MINSD, vecBin, 8},
	{"minss", MINSS, vecBin, 4},
	{"movapd", MOVAPD, vecMove, 16},
	{"movaps", MOVAPS, vecMove, 16},
	{"movd", opMovd, vecMovd, 4},
	{"movddup", MOVDDUP, vecUn, 8},
	{"movdqa", MOVDQA, vecMove, 16},
	{"movdqu", MOVDQU, vecMove, 16},
	{"movhlps", MOVHLPS, vecBin, 16},
	{"movhpd", MOVHPD, vecHalf, 8},
	{"movhps", MOVHPS, vecHalf, 8},
	{"movlhps", MOVLHPS, vecBin, 16},
	{"movlpd", MOVLPD, vecHalf, 8},
	{"movlps", MOVLPS, vecHalf, 8},
	{"movmskpd", opMovmskpd, vecMask, 0},
	{"movmskps", opMovmskps, vecMask, 0},
	{"movq", opMovd, vecMovd, 8},
	{"movsd", MOVSD, vecMove1, 8},
	{"movshdup", MOVSHDUP, vecUn, 16},
	{"movsldup", MOVSLDUP, vecUn, 16},
	{"movss", MOVSS, vecMove1, 4},
	{"movupd", MOVUPD, vecMove, 16},
	{"movups", MOVUPS, vecMove, 16},
	{"mulpd", MULPD, vecBin, 16},
	{"mulps", MULPS, vecBin, 16},
	{"mulsd", MULSD, vecBin, 8},
	{"mulss", MULSS, vecBin, 4},
	{"orpd", ORPD, vecBin, 16},
	{"orps", ORPS, vecBin, 16},
	{"pabsb", PABSB, vecUn, 16},
	{"pabsd", PABSD, vecUn, 16},
	{"pabsw", PABSW, vecUn, 16},
	{"packssdw", PACKSSDW, vecBin, 16},
	{"packsswb", PACKSSWB, vecBin, 16},
	{"packusdw", PACKUSDW, vecBin, 16},
	{"packuswb", PACKUSWB, vecBin, 16},
	{"paddb", PADDB, vecBin, 16},
	{"paddd", PADDD, vecBin, 16},
	{"paddq", PADDQ, vecBin, 16},
	{"paddsb", PADDSB, vecBin, 16},
	{"paddsw", PADDSW, vecBin, 16},
	{"paddusb", PADDUSB, vecBin, 16},
	{"paddusw", PADDUSW, vecBin, 16},
	{"paddw", PADDW, vecBin, 16},
	{"palignr", PALIGNR, vecBin, 16},
	{"pand", PAND, vecBin, 16},
	{"pandn", PANDN, vecBin, 16},
	{"pavgb", PAVGB, vecBin, 16},
	{"pavgw", PAVGW, vecBin, 16},
	{"pblendvb", PBLENDVB, vecXMM0, 16},
	{"pblendw", PBLENDW, vecBin, 16},
	{"pclmulqdq", PCLMULQDQ, vecBin, 16},
	{"pcmpeqb", PCMPEQB, vecBin, 16},
	{"pcmpeqd", PCMPEQD, vecBin, 16},
	{"pcmpeqq", PCMPEQQ, vecBin, 16},
	{"pcmpeqw", PCMPEQW, vecBin, 16},
	{"pcmpgtb", PCMPGTB, vecBin, 16},
	{"pcmpgtd", PCMPGTD, vecBin, 16},
	{"pcmpgtq", PCMPGTQ, vecBin, 16},
	{"pcmpgtw", PCMPGTW, vecBin, 16},
	{"pextrb", opPextrb, vecExtract, 1},
	{"pextrd", opPextrd, vecExtract, 4},
	{"pextrq", opPextrq, vecExtract, 8},
	{"pextrw", opPextrw, vecExtract, 2},
	{"phaddd", PHADDD, vecBin, 16},
	{"phaddw", PHADDW, vecBin, 16},
	{"pinsrb", opPinsrb, vecInsert, 1},
	{"pinsrd", opPinsrd, vecInsert, 4},
	{"pinsrq", opPinsrq, vecInsert, 8},
	{"pinsrw", opPinsrw, vecInsert, 2},
	{"pmaddubsw", PMADDUBSW, vecBin, 16},
	{"pmaddwd", PMADDWD, vecBin, 16},
	{"pmaxsb", PMAXSB, vecBin, 16},
	{"pmaxsd", PMAXSD, vecBin, 16},
	{"pmaxsw", PMAXSW, vecBin, 16},
	{"pmaxub", PMAXUB, vecBin, 16},
	{"pmaxud", PMAXUD, vecBin, 16},
	{"pmaxuw", PMAXUW, vecBin, 16},
	{"pminsb", PMINSB, vecBin, 16},
	{"pminsd", PMINSD, vecBin, 16},
	{"pminsw", PMINSW, vecBin, 16},
	{"pminub", PMINUB, vecBin, 16},
	{"pminud", PMINUD, vecBin, 16},
	{"pminuw", PMINUW, vecBin, 16},
	{"pmovmskb", opPmovmskb, vecMask, 0},
	{"pmovsxbd", PMOVSXBD, vecWiden, 4},
	{"pmovsxbq", PMOVSXBQ, vecWiden, 2},
	{"pmovsxbw", PMOVSXBW, vecWiden, 8},
	{"pmovsxdq", PMOVSXDQ, vecWiden, 8},
	{"pmovsxwd", PMOVSXWD, vecWiden, 8},
	{"pmovsxwq", PMOVSXWQ, vecWiden, 4},
	{"pmovzxbd", PMOVZXBD, vecWiden, 4},
	{"pmovzxbq", PMOVZXBQ, vecWiden, 2},
	{"pmovzxbw", PMOVZXBW, vecWiden, 8},
	{"pmovzxdq", PMOVZXDQ, vecWiden, 8},
	{"pmovzxwd", PMOVZXWD, vecWiden, 8},
	{"pmovzxwq", PMOVZXWQ, vecWiden, 4},
	{"pmuldq", PMULDQ, vecBin, 16},
	{"pmulhrsw", PMULHRSW, vecBin, 16},
	{"pmulhuw", PMULHUW, vecBin, 16},
	{"pmulhw", PMULHW, vecBin, 16},
	{"pmulld", PMULLD, vecBin, 16},
	{"pmullw", PMULLW, vecBin, 16},
	{"pmuludq", PMULUDQ, vecBin, 16},
	{"por", POR, vecBin, 16},
	{"psadbw", PSADBW, vecBin, 16},
	{"pshufb", PSHUFB, vecBin, 16},
	{"pshufd", PSHUFD, vecUn, 16},
	{"pshufhw", PSHUFHW, vecUn, 16},
	{"pshuflw", PSHUFLW, vecUn, 16},
	{"pslld", PSLLD, vecShift, 16},
	{"pslldq", PSLLDQ, vecShiftB, 16},
	{"psllq", PSLLQ, vecShift, 16},
	{"psllw", PSLLW, vecShift, 16},
	{"psrad", PSRAD, vecShift, 16},
	{"psraw", PSRAW, vecShift, 16},
	{"psrld", PSRLD, vecShift, 16},
	{"psrldq", PSRLDQ, vecShiftB, 16},
	{"psrlq", PSRLQ, vecShift, 16},
	{"psrlw", PSRLW, vecShift, 16},
	{"psubb", PSUBB, vecBin, 16},
	{"psubd", PSUBD, vecBin, 16},
	{"psubq", PSUBQ, vecBin, 16},
	{"psubsb", PSUBSB, vecBin, 16},
	{"psubsw", PSUBSW, vecBin, 16},
	{"psubusb", PSUBUSB, vecBin, 16},
	{"psubusw", PSUBUSW, vecBin, 16},
	{"psubw", PSUBW, vecBin, 16},
	{"ptest", PTEST, vecUn, 16},
	{"punpckhbw", PUNPCKHBW, vecBin, 16},
	{"punpckhdq", PUNPCKHDQ, vecBin, 16},
	{"punpckhqdq", PUNPCKHQDQ, vecBin, 16},
	{"punpckhwd", PUNPCKHWD, vecBin, 16},
	{"punpcklbw", PUNPCKLBW, vecBin, 16},
	{"punpckldq", PUNPCKLDQ, vecBin, 16},
	{"punpcklqdq", PUNPCKLQDQ, vecBin, 16},
	{"punpcklwd", PUNPCKLWD, vecBin, 16},
	{"pxor", PXOR, vecBin, 16},
	{"sha1msg1", SHA1MSG1, vecBin, 16},
	{"sha1msg2", SHA1MSG2, vecBin, 16},
	{"sha1nexte", SHA1NEXTE, vecBin, 16},
	{"sha1rnds4", SHA1RNDS4, vecBin, 16},
	{"sha256msg1", SHA256MSG1, vecBin, 16},
	{"sha256msg2", SHA256MSG2, vecBin, 16},
	{"sha256rnds2", SHA256RNDS2, vecXMM0, 16},
	{"shufpd", SHUFPD, vecBin, 16},
	{"shufps", SHUFPS, vecBin, 16},
	{"sqrtpd", SQRTPD, vecUn, 16},
	{"sqrtps", SQRTPS, vecUn, 16},
	{"sqrtsd", SQRTSD, vecBin, 8},
	{"sqrtss", SQRTSS, vecBin, 4},
	{"subpd", SUBPD, vecBin, 16},
	{"subps", SUBPS, vecBin, 16},
	{"subsd", SUBSD, vecBin, 8},
	{"subss", SUBSS, vecBin, 4},
	{"ucomisd", UCOMISD, vecUn, 8},
	{"ucomiss", UCOMISS, vecUn, 4},
	{"unpckhpd", UNPCKHPD, vecBin, 16},
	{"unpckhps", UNPCKHPS, vecBin, 16},
	{"unpcklpd", UNPCKLPD, vecBin, 16},
	{"unpcklps", UNPCKLPS, vecBin, 16},
	{"vblendvpd", VBLENDVPD, vecBlendv, 16},
	{"vblendvps", VBLENDVPS, vecBlendv, 16},
	{"vbroadcastf128", VBROADCASTF128, vecSplat, 16},
	{"vbroadcasti128", VBROADCASTI128, vecSplat, 16},
	{"vbroadcastsd", VBROADCASTSD, vecSplat, 8},
	{"vbroadcastss", VBROADCASTSS, vecSplat, 4},
	{"vextractf128", VEXTRACTF128, vecExt128, 16},
	{"vextracti128", VEXTRACTI128, vecExt128, 16},
	{"vinsertf128", VINSERTF128, vecIns128, 16},
	{"vinserti128", VINSERTI128, vecIns128, 16},
	{"vmaskmovpd", VMASKMOVPD, vecMasked, 16},
	{"vmaskmovps", VMASKMOVPS, vecMasked, 16},
	{"vpblendd", VPBLENDD, vecBin, 16},
	{"vpblendvb", VPBLENDVB, vecBlendv, 16},
	{"vpbroadcastb", VPBROADCASTB, vecSplat, 1},
	{"vpbroadcastd", VPBROADCASTD, vecSplat, 4},
	{"vpbroadcastq", VPBROADCASTQ, vecSplat, 8},
	{"vpbroadcastw", VPBROADCASTW, vecSplat, 2},
	{"vperm2f128", VPERM2F128, vecBin, 16},
	{"vperm2i128", VPERM2I128, vecBin, 16},
	{"vpermd", VPERMD, vecBin, 16},
	{"vpermpd", VPERMPD, vecUn, 16},
	{"vpermps", VPERMPS, vecBin, 16},
	{"vpermq", VPERMQ, vecUn, 16},
	{"vpmaskmovd", VPMASKMOVD, vecMasked, 16},
	{"vpmaskmovq", VPMASKMOVQ, vecMasked, 16},
	{"vpsllvd", VPSLLVD, vecBin, 16},
	{"vpsllvq", VPSLLVQ, vecBin, 16},
	{"vpsravd", VPSRAVD, vecBin, 16},
	{"vpsrlvd", VPSRLVD, vecBin, 16},
	{"vpsrlvq", VPSRLVQ, vecBin, 16},
	{"xorpd", XORPD, vecBin, 16},
	{"xorps", XORPS, vecBin, 16},
}

// findVec returns the instruction with that name, and whether the name is
// that of the form with a VEX prefix.
func findVec(name string) (in *vecInst, vex, ok bool) {
	find := func(name string) *vecInst {
		i, ok := slices.BinarySearchFunc(vecTable[:], name, func(in vecInst, name string) int {
			return strings.Compare(in.name, name)
		})
		if !ok {
			return nil
		}
		return &vecTable[i]
	}
	if in = find(name); in != nil {
		return in, in.op&vecSSE == 0, true
	}
	if rest, cut := strings.CutPrefix(name, "v"); cut {
		in = find(rest)
		if in != nil && in.op&vecSSE != 0 && in.op&vecAVX != 0 {
			return in, true, true
		}
	}
	return nil, false, false
}

// The shapes of the operands of encodeVec, in which a ymm register counts as
// an xmm register. R is an integer register, X an xmm register, M memory and I
// a number.
const (
	shapeX    = uint16(argX)
	shapeXX   = shapeX | uint16(argX)<<4
	shapeXM   = shapeX | uint16(argM)<<4
	shapeXR   = shapeX | uint16(argR)<<4
	shapeXI   = shapeX | uint16(argI)<<4
	shapeMX   = shapeM | uint16(argX)<<4
	shapeRX   = shapeR | uint16(argX)<<4
	shapeXXX  = shapeXX | uint16(argX)<<8
	shapeXXM  = shapeXX | uint16(argM)<<8
	shapeXXR  = shapeXX | uint16(argR)<<8
	shapeXXI  = shapeXX | uint16(argI)<<8
	shapeXMX  = shapeXM | uint16(argX)<<8
	shapeMXX  = shapeMX | uint16(argX)<<8
	shapeXXXX = shapeXXX | uint16(argX)<<12
	shapeXXMX = shapeXXM | uint16(argX)<<12
)

// alwaysX returns the position of the operand that is an xmm register in the
// form with 256 bits too, or -1.
func (f vecForm) alwaysX(a []arg) int {
	switch f {
	case vecWiden, vecSplat:
		return 1
	case vecNarrow, vecExt128:
		return 0
	case vecShift, vecIns128:
		return len(a) - 1
	}
	return -1
}

// vecLen returns the length of the vectors of an instruction, which its
// registers give.
func (in *vecInst) vecLen(vex bool, a []arg) (VecLen, problem) {
	l, known := L128, false
	for i, x := range a {
		always := i == in.form.alwaysX(a)
		switch {
		case x.kind == argX && always, x.kind != argX && x.kind != argY:
		case x.kind == argY && !vex && in.op&vec256 != 0:
			return 0, problem{i, "a ymm register needs the instruction v" + in.name}
		case x.kind == argY && in.op&vec256 == 0:
			return 0, problem{i, "the instruction takes no ymm registers"}
		case x.kind == argY && always:
			return 0, problem{i, "the operand is an xmm register or memory"}
		case known && (x.kind == argY) != (l == L256):
			return 0, problem{i, "the registers have different sizes"}
		default:
			known = true
			if x.kind == argY {
				l = L256
			}
		}
	}
	if i := len(a) - 1; in.form == vecNarrow && vex && a[i].kind == argM {
		switch a[i].w {
		case W128:
		case W256:
			l = L256
		case 0:
			return 0, problem{i, "the size of the memory is not known: write xmmword or ymmword before it"}
		default:
			return 0, problem{i, "the memory of this instruction is an xmmword or a ymmword"}
		}
	}
	if vex && l == L128 && in.op&vec128 == 0 {
		return 0, problem{-1, "the instruction has only a form with ymm registers"}
	}
	return l, problem{}
}

// memSize returns the size of the memory of an instruction on vectors of the
// length l.
func (in *vecInst) memSize(l VecLen) Width {
	w := Width(in.size)
	if l == L256 {
		switch {
		case in.form == vecSplat || in.form == vecShift || in.form == vecIns128 || in.form == vecExt128:
		case in.op == MOVDDUP:
			return W256 // and half of it with 128 bits
		default:
			return 2 * w
		}
	}
	return w
}

// vecRM writes an instruction on vectors with the r/m operand x, and tail
// more bytes after it. v is the register in the VEX prefix.
func (b *Buf) vecRM(op opcode, vex bool, l VecLen, reg, v uint8, x arg, tail int) {
	switch {
	case !vex:
		b.opRM(op, reg, x, tail)
	case x.kind == argM:
		b.vexM(op, l, reg, v, x.m, tail)
	default:
		b.vexRR(op, l, reg, v, x.n)
	}
}

// mostNumber returns the largest number that may stand last.
func (in *vecInst) mostNumber(vex bool) int64 {
	if in.op.code()&^(0xff<<16) != 0xc2|op0F {
		return math.MaxUint8
	}
	if vex { // a comparison of floats
		return 31
	}
	return 7
}

// byteAt looks at whether operand i is a number from 0 to most.
func byteAt(i int, x arg, most int64) problem {
	if x.v < 0 || x.v > most {
		return problem{i, "the number is from 0 to " + Imm(most).String()}
	}
	return problem{}
}

// encodeVec writes an instruction on vectors, with a VEX prefix when vex is
// set, or says what is wrong with its operands.
func (b *Buf) encodeVec(in *vecInst, vex bool, a []arg) problem {
	var number uint8
	tail := 0
	if in.op&vecImm != 0 {
		i := len(a) - 1
		if i < 0 || a[i].kind != argI {
			return problem{-1, "the instruction has a number as its last operand"}
		}
		if bad := byteAt(i, a[i], in.mostNumber(vex)); bad.msg != "" {
			return bad
		}
		number, tail, a = uint8(a[i].v), 1, a[:i]
	}
	if len(a) == 0 {
		return wrongForm
	}
	l, bad := in.vecLen(vex, a)
	if bad.msg != "" {
		return bad
	}
	var shape uint16
	for i, x := range a {
		if x.kind == argY {
			x.kind = argX
		}
		shape |= uint16(x.kind) << (4 * i)
		if in.form != vecFromInt {
			if bad := sized(i, x, in.memSize(l)); bad.msg != "" {
				return bad
			}
		}
	}

	if in.form >= vecMask {
		bad = b.encodeVecOther(in, vex, l, shape, a, tail)
	} else {
		bad = b.encodeVecSame(in, vex, l, shape, a, tail)
	}
	if tail != 0 {
		b.Code = append(b.Code, number)
	}
	return bad
}

// encodeVecSame writes the instructions whose operands are vectors, up to
// the number that stands last.
func (b *Buf) encodeVecSame(in *vecInst, vex bool, l VecLen, shape uint16, a []arg, tail int) problem {
	last := a[len(a)-1]
	if in.op&vecReg != 0 && last.kind == argM {
		return problem{len(a) - 1, "the instruction takes no memory"}
	}
	if in.op&(vecMem|vecMov) == vecMem && last.kind == argX {
		return problem{len(a) - 1, "the operand is memory"}
	}
	// With a VEX prefix the second operand is in it, if the instruction has
	// one more than without.
	var v uint8
	three := vex
	store := shape == shapeMX
	switch in.form {
	case vecUn, vecWiden, vecNarrow, vecSplat, vecMove:
		three = false
	case vecMove1:
		three = vex && len(a) == 3
	case vecHalf:
		three = vex && !store
	}
	if three {
		if shape&0xff != shapeXX || len(a) != 3 {
			return wrongForm
		}
		v = a[1].n
		shape = shapeX | shape>>8<<4
	}

	op := in.op.code()
	switch in.form {
	case vecShift, vecShiftB:
		if shape == shapeXI {
			if bad := byteAt(len(a)-1, last, math.MaxUint8); bad.msg != "" {
				return bad
			}
			code, digit := in.op.byNumber(vecSSE)
			x := a[0]
			if vex {
				x, v = a[1], a[0].n
			}
			b.vecRM(code, vex, l, digit, v, x, 1)
			b.Code = append(b.Code, uint8(last.v))
			return problem{}
		}
		if in.form == vecShiftB {
			return wrongForm
		}
	case vecMove, vecMove1, vecHalf:
		switch {
		case store:
			b.vecRM(in.op.store(), vex, l, a[1].n, 0, a[0], 0)
			return problem{}
		case shape == shapeXX && in.form == vecHalf:
			return problem{len(a) - 1, "the operand is memory"}
		case shape == shapeXX && vex && in.form == vecMove1 && len(a) == 2:
			return problem{-1, "between registers the instruction has three operands"}
		case shape == shapeXM && len(a) == 3 && in.form == vecMove1:
			return problem{-1, "with memory the instruction has two operands"}
		case shape == shapeXX && vex:
			b.vexMove(in.op, l, a[0].n, v, last.n)
			return problem{}
		}
	}
	if shape != shapeXX && shape != shapeXM {
		return wrongForm
	}
	b.vecRM(op, vex, l, a[0].n, v, last, tail)
	return problem{}
}

// encodeVecOther writes the instructions with operands of several kinds, up
// to the number that stands last.
func (b *Buf) encodeVecOther(in *vecInst, vex bool, l VecLen, shape uint16, a []arg, tail int) problem {
	op := in.op.code()
	switch in.form {
	case vecMask:
		if shape != shapeRX {
			return wrongForm
		}
		if a[0].w != W32 {
			return problem{0, "the register has 32 bits"}
		}
		b.vecRM(op, vex, l, a[0].n, 0, a[1], 0)

	case vecExtract, vecInsert:
		return b.encodeLane(in, vex, shape, a)

	case vecXMM0:
		if len(a) == 3 && a[2].kind == argX {
			if a[2].n != 0 {
				return problem{2, "the third operand is always xmm0"}
			}
			shape &= 0xff
		}
		if shape != shapeXX && shape != shapeXM {
			return wrongForm
		}
		b.opRM(op, a[0].n, a[1], 0)

	case vecBlendv:
		if shape != shapeXXXX && shape != shapeXXMX {
			return wrongForm
		}
		b.vecRM(op, vex, l, a[0].n, a[1].n, a[2], 1)
		b.Code = append(b.Code, a[3].n<<4)

	case vecIns128:
		if shape != shapeXXX && shape != shapeXXM {
			return wrongForm
		}
		b.vecRM(op, vex, l, a[0].n, a[1].n, a[2], tail)

	case vecExt128:
		if shape != shapeXX && shape != shapeMX {
			return wrongForm
		}
		b.vecRM(op, vex, l, a[1].n, 0, a[0], tail)

	case vecMasked:
		switch shape {
		case shapeXXM:
			b.vecRM(op, vex, l, a[0].n, a[1].n, a[2], 0)
		case shapeMXX:
			b.vecRM(maskStore(in.op), vex, l, a[2].n, a[1].n, a[0], 0)
		default:
			return wrongForm
		}

	case vecMovd:
		return b.encodeMovd(in, vex, shape, a)

	case vecFromInt, vecToInt:
		return b.encodeConvert(in, vex, shape, a)
	}
	return problem{}
}

// encodeLane writes the instructions that take one element out of an xmm
// register or put one in, up to the number of the element.
func (b *Buf) encodeLane(in *vecInst, vex bool, shape uint16, a []arg) problem {
	w := W32
	if in.op&vecW != 0 {
		w = W64
	}
	for i, x := range a {
		if x.kind == argR && x.w != w {
			return problem{i, "the register has " + Imm(8*w).String() + " bits"}
		}
	}
	op := in.op
	if in.form == vecExtract {
		switch {
		case shape != shapeRX && shape != shapeMX:
			return wrongForm
		case shape == shapeRX && op == opPextrw:
			b.vecRM(opPextrwR.code(), vex, L128, a[0].n, 0, a[1], 1)
		default:
			b.vecRM(op.code(), vex, L128, a[1].n, 0, a[0], 1)
		}
		return problem{}
	}
	x, v, ok := source(vex, shape, a)
	if !ok {
		return wrongForm
	}
	b.vecRM(op.code(), vex, L128, a[0].n, v, x, 1)
	return problem{}
}

// source returns the last operand, an integer register or memory, of an
// instruction that has an xmm register before it, and with a VEX prefix a
// second one, v.
func source(vex bool, shape uint16, a []arg) (x arg, v uint8, ok bool) {
	if vex {
		if shape != shapeXXR && shape != shapeXXM {
			return arg{}, 0, false
		}
		return a[2], a[1].n, true
	}
	if shape != shapeXR && shape != shapeXM {
		return arg{}, 0, false
	}
	return a[1], 0, true
}

// encodeMovd writes movd and movq.
func (b *Buf) encodeMovd(in *vecInst, vex bool, shape uint16, a []arg) problem {
	w := Width(in.size)
	for i, x := range a {
		if x.kind == argR && x.w != w {
			if w == W32 {
				return problem{i, "the register has 32 bits: movq is for 64"}
			}
			return problem{i, "the register has 64 bits: movd is for 32"}
		}
	}
	in7e := opMovd.code() | 0x10 // from the xmm register
	switch {
	case shape == shapeXR || shape == shapeXM && w == W32:
		b.vecRM(opMovd.code()|wide[w], vex, L128, a[0].n, 0, a[1], 0)
	case shape == shapeRX || shape == shapeMX && w == W32:
		b.vecRM(in7e|wide[w], vex, L128, a[1].n, 0, a[0], 0)
	case shape == shapeMX, shape == shapeXX && w == W64 && vex && a[0].n < 8 && a[1].n >= 8:
		b.vecRM(0xd6|op0F|pfx66, vex, L128, a[1].n, 0, a[0], 0)
	case shape == shapeXX && w == W64, shape == shapeXM:
		b.vecRM(0x7e|op0F|pfxF3, vex, L128, a[0].n, 0, a[1], 0)
	default:
		return wrongForm
	}
	return problem{}
}

// encodeConvert writes the conversions between an integer register and a
// float.
func (b *Buf) encodeConvert(in *vecInst, vex bool, shape uint16, a []arg) problem {
	if in.form == vecToInt {
		if shape != shapeRX && shape != shapeRM {
			return wrongForm
		}
		if a[0].w < W32 {
			return problem{0, "the integer has 32 or 64 bits"}
		}
		b.vecRM(in.op.code()|wide[a[0].w], vex, L128, a[0].n, 0, a[1], 0)
		return problem{}
	}
	x, v, ok := source(vex, shape, a)
	if !ok {
		return wrongForm
	}
	switch i := len(a) - 1; x.w {
	case W32, W64:
		b.vecRM(in.op.code()|wide[x.w], vex, L128, a[0].n, v, x, 0)
	case 0:
		return problem{i, "the size of the memory is not known: write dword or qword before it"}
	default:
		return problem{i, "the integer has 32 or 64 bits"}
	}
	return problem{}
}
