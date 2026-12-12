package amd64

import (
	"math"
	"strings"

	"github.com/rm4n0s/errors"
)

// form is a group of instructions that take the same operands and are
// encoded by the same rule.
type form uint8

const (
	formFixed  form = iota // no operands: the bytes are in text
	formMov                // mov
	formMovabs             // movabs
	formExtend             // movzx, movsx; op is the opcode from 8 bits
	formMovsxd             // movsxd
	formLea                // lea
	formAlu                // add and its relatives; n is the operation
	formTest               // test
	formUnary              // one operand; n stands in the reg field
	formImul               // imul, with one, two or three operands
	formShift              // shifts; n is the operation
	formPush               // push
	formPop                // pop
	formBranch             // call, jmp; op with a distance, n in the reg field
	formJcc                // jumps with a condition; n is the condition
	formSet                // SETcc; n is the condition
	formLoad               // a register from a register or memory, 16 bits or wider
	formXchg               // xchg
	formStore              // xadd, cmpxchg: memory or a register first
	formSSE                // an xmm register from another or memory of n bytes
	formMovx               // movaps, movups, movss, movsd: op loads, op+1 or op|1 stores
	formMovd               // movd
	formMovq               // movq
	formCvtIn              // cvtsi2ss, cvtsi2sd
	formCvtOut             // cvttss2si, cvttsd2si; n is the size of the float
	formTable              // lgdt, lidt, invlpg; n stands in the reg field
	formLtr                // ltr
	formIn                 // in
	formOut                // out
	formInt                // int
)

// inst says how a mnemonic is encoded.
type inst struct {
	form form
	n    uint8
	lock bool // "lock" may stand before it
	op   opcode
	text string
}

// conditions holds the endings of the jumps, the SETcc and the CMOVcc.
var conditions = map[string]Cond{
	"o": CondO, "no": CondNO,
	"b": CondB, "c": CondB, "nae": CondB,
	"ae": CondAE, "nb": CondAE, "nc": CondAE,
	"e": CondE, "z": CondE,
	"ne": CondNE, "nz": CondNE,
	"be": CondBE, "na": CondBE,
	"a": CondA, "nbe": CondA,
	"s": CondS, "ns": CondNS,
	"p": CondP, "pe": CondP,
	"np": CondNP, "po": CondNP,
	"l": CondL, "nge": CondL,
	"ge": CondGE, "nl": CondGE,
	"le": CondLE, "ng": CondLE,
	"g": CondG, "nle": CondG,
}

// instructions holds every mnemonic that Encode knows.
var instructions = instructionTable()

// instructionTable builds instructions.
func instructionTable() map[string]inst {
	m := map[string]inst{
		"mov":     {form: formMov},
		"movabs":  {form: formMovabs},
		"movzx":   {form: formExtend, op: 0xb6},
		"movsx":   {form: formExtend, op: 0xbe},
		"movsxd":  {form: formMovsxd},
		"lea":     {form: formLea},
		"add":     {form: formAlu, n: uint8(ADD), lock: true},
		"or":      {form: formAlu, n: uint8(OR), lock: true},
		"adc":     {form: formAlu, n: uint8(ADC), lock: true},
		"sbb":     {form: formAlu, n: uint8(SBB), lock: true},
		"and":     {form: formAlu, n: uint8(AND), lock: true},
		"sub":     {form: formAlu, n: uint8(SUB), lock: true},
		"xor":     {form: formAlu, n: uint8(XOR), lock: true},
		"cmp":     {form: formAlu, n: uint8(CMP)},
		"test":    {form: formTest},
		"not":     {form: formUnary, op: 0xf6, n: 2, lock: true},
		"neg":     {form: formUnary, op: 0xf6, n: 3, lock: true},
		"mul":     {form: formUnary, op: 0xf6, n: 4},
		"div":     {form: formUnary, op: 0xf6, n: 6},
		"idiv":    {form: formUnary, op: 0xf6, n: 7},
		"inc":     {form: formUnary, op: 0xfe, n: 0, lock: true},
		"dec":     {form: formUnary, op: 0xfe, n: 1, lock: true},
		"imul":    {form: formImul},
		"rol":     {form: formShift, n: uint8(ROL)},
		"ror":     {form: formShift, n: uint8(ROR)},
		"shl":     {form: formShift, n: uint8(SHL)},
		"shr":     {form: formShift, n: uint8(SHR)},
		"sar":     {form: formShift, n: uint8(SAR)},
		"bsf":     {form: formLoad, op: 0xbc | op0F},
		"bsr":     {form: formLoad, op: 0xbd | op0F},
		"push":    {form: formPush},
		"pop":     {form: formPop},
		"call":    {form: formBranch, op: 0xe8, n: 2},
		"jmp":     {form: formBranch, op: 0xe9, n: 4},
		"xchg":    {form: formXchg, lock: true},
		"xadd":    {form: formStore, op: 0xc0 | op0F, lock: true},
		"cmpxchg": {form: formStore, op: 0xb0 | op0F, lock: true},

		"movaps":    {form: formMovx, op: 0x28 | op0F, n: 16},
		"movups":    {form: formMovx, op: 0x10 | op0F, n: 16},
		"movss":     {form: formMovx, op: 0x10 | scalar[W32], n: 4},
		"movsd":     {form: formMovx, op: 0x10 | scalar[W64], n: 8},
		"movd":      {form: formMovd},
		"movq":      {form: formMovq},
		"ucomiss":   {form: formSSE, op: 0x2e | packed[W32], n: 4},
		"ucomisd":   {form: formSSE, op: 0x2e | packed[W64], n: 8},
		"cvtss2sd":  {form: formSSE, op: 0x5a | scalar[W32], n: 4},
		"cvtsd2ss":  {form: formSSE, op: 0x5a | scalar[W64], n: 8},
		"andps":     {form: formSSE, op: 0x54 | packed[W32], n: 16},
		"andpd":     {form: formSSE, op: 0x54 | packed[W64], n: 16},
		"xorps":     {form: formSSE, op: 0x57 | packed[W32], n: 16},
		"xorpd":     {form: formSSE, op: 0x57 | packed[W64], n: 16},
		"cvtsi2ss":  {form: formCvtIn, op: 0x2a | scalar[W32]},
		"cvtsi2sd":  {form: formCvtIn, op: 0x2a | scalar[W64]},
		"cvttss2si": {form: formCvtOut, op: 0x2c | scalar[W32], n: 4},
		"cvttsd2si": {form: formCvtOut, op: 0x2c | scalar[W64], n: 8},

		"lgdt":   {form: formTable, n: 2},
		"lidt":   {form: formTable, n: 3},
		"invlpg": {form: formTable, n: 7},
		"ltr":    {form: formLtr},
		"in":     {form: formIn},
		"out":    {form: formOut},
		"int":    {form: formInt},
	}
	for name, op := range map[string]SSEOp{"add": SSEAdd, "sub": SSESub, "mul": SSEMul, "div": SSEDiv, "sqrt": SSESqrt} {
		m[name+"ss"] = inst{form: formSSE, op: opcode(op) | scalar[W32], n: 4}
		m[name+"sd"] = inst{form: formSSE, op: opcode(op) | scalar[W64], n: 8}
	}
	for name, c := range conditions {
		m["j"+name] = inst{form: formJcc, n: uint8(c)}
		m["set"+name] = inst{form: formSet, n: uint8(c)}
		m["cmov"+name] = inst{form: formLoad, op: 0x40 | op0F | opcode(c)}
	}
	for name, text := range map[string]string{
		"cdq": "\x99", "cqo": "\x48\x99",
		"ret": "\xc3", "leave": "\xc9", "nop": "\x90",
		"int3": "\xcc", "ud2": "\x0f\x0b", "syscall": "\x0f\x05",
		"mfence": "\x0f\xae\xf0", "pause": "\xf3\x90", "cld": "\xfc",
		"rep movsb": "\xf3\xa4", "rep movsq": "\xf3\x48\xa5",
		"rep stosb": "\xf3\xaa", "rep stosq": "\xf3\x48\xab",
		"rep movsd": "\xf3\xa5", "rep stosd": "\xf3\xab",
		"hlt": "\xf4", "cli": "\xfa", "sti": "\xfb",
		"rdmsr": "\x0f\x32", "wrmsr": "\x0f\x30",
		"swapgs": "\x0f\x01\xf8", "iretq": "\x48\xcf", "retfq": "\x48\xcb",
		"cpuid": "\x0f\xa2", "rdtsc": "\x0f\x31",
		"pushfq": "\x9c", "popfq": "\x9d",
	} {
		m[name] = inst{form: formFixed, text: text}
	}
	return m
}

// IsInstruction reports whether Encode knows the mnemonic.
func IsInstruction(mnemonic string) bool {
	_, ok := instructions[mnemonic]
	return ok
}

// IsBranch reports whether the mnemonic is a call or a jump, whose operand
// may be a Label.
func IsBranch(mnemonic string) bool {
	in, ok := instructions[mnemonic]
	return ok && (in.form == formBranch || in.form == formJcc)
}

// Encode writes the instruction that the assembler reads as the mnemonic and
// its operands, the destination first. "lock" and "rep" are a part of the
// mnemonic: "lock xadd", "rep movsb". Where the processor has several
// encodings of one instruction, Encode chooses the one that GNU as chooses.
//
// It fails with the tag UnknownInstruction for a mnemonic that it does not
// know, and with BadOperand when the instruction does not take these
// operands; the metadata "operand" is the position of the wrong one, from 0,
// or -1 when they are wrong together. After an error the buffer is as it was.
func (b *Buf) Encode(mnemonic string, ops ...Operand) error {
	name, locked := strings.CutPrefix(mnemonic, "lock ")
	in, ok := instructions[name]
	if !ok {
		return errors.New(TagUnknownInstruction, "unknown instruction "+mnemonic, "mnemonic", mnemonic)
	}
	var args [3]arg
	bad := b.check(ops)
	if bad.msg == "" {
		a := args[:len(ops)]
		for i, o := range ops {
			a[i] = o.arg()
		}
		code, fixups := len(b.Code), len(b.Fixups)
		if locked {
			bad = checkLock(in, a)
		}
		if bad.msg == "" {
			if b.bits32 {
				bad = b.encode32(name, in, a)
			} else {
				bad = b.encode(in, a)
			}
		}
		if bad.msg != "" {
			b.Code, b.Fixups = b.Code[:code], b.Fixups[:fixups]
		} else if locked {
			b.lock(code)
		}
	}
	if bad.msg != "" {
		return errors.New(TagBadOperand, mnemonic+": "+bad.msg, "mnemonic", mnemonic, "operand", bad.op)
	}
	return nil
}

// problem says what is wrong with the operands of an instruction: op is the
// position of the operand, or -1 for all of them together. Without a message
// there is none.
type problem struct {
	op  int
	msg string
}

// wrongForm is the problem of an instruction that has no form for the kinds
// of its operands.
var wrongForm = problem{-1, "there is no form of the instruction with these operands"}

// check looks at what is wrong with an operand whatever the instruction is.
func (b *Buf) check(ops []Operand) problem {
	if len(ops) > 3 {
		return problem{3, "no instruction has more than three operands"}
	}
	for i, o := range ops {
		switch o := o.(type) {
		case HighReg:
			return problem{i, "the registers ah, bh, ch and dh are not supported"}
		case GP:
			if o.Reg > R15 || !o.Width.valid() {
				return problem{i, "there is no such register"}
			}
		case XReg:
			if o > X15 {
				return problem{i, "there is no such register"}
			}
		case CReg:
			if o != CR0 && o != CR2 && o != CR3 && o != CR4 {
				return problem{i, "there is no such register"}
			}
		case SReg:
			if o > GS {
				return problem{i, "there is no such register"}
			}
		case Sym:
			if o < 0 {
				return problem{i, "there is no such symbol"}
			}
		case Far:
			if o.Sym < 0 {
				return problem{i, "there is no such symbol"}
			}
			if !b.bits32 {
				return problem{i, "only 32-bit code jumps to another segment by its name: push the segment and the address, and use retfq"}
			}
		case Ptr:
			if o.Size != 0 && !o.Size.valid() {
				return problem{i, "the size of the memory is 1, 2, 4 or 8"}
			}
			m := o.Mem
			if m.Base > R15 && m.Base != NoReg || m.Index > R15 && m.Index != NoReg {
				return problem{i, "there is no such register"}
			}
			if m.Sym >= 0 && !b.bits32 {
				if m.Base != NoReg || m.Index != NoReg {
					return problem{i, "the address of a symbol takes no register"}
				}
				continue
			}
			if m.Index == NoReg {
				continue
			}
			if m.Index == RSP {
				return problem{i, "rsp cannot be an index"}
			}
			if s := m.Scale; s != 1 && s != 2 && s != 4 && s != 8 {
				return problem{i, "the scale of an index is 1, 2, 4 or 8"}
			}
		}
	}
	return problem{}
}

// checkLock looks at whether an instruction may have "lock" before it.
func checkLock(in inst, a []arg) problem {
	if !in.lock {
		return problem{-1, "the instruction cannot be locked"}
	}
	for _, x := range a {
		if x.kind == argM && (a[0].kind == argM || in.form == formXchg) {
			return problem{}
		}
	}
	return problem{0, "a locked instruction writes to memory"}
}

// shapeOf returns the kinds of the operands as one number.
func shapeOf(a []arg) uint16 {
	var s uint16
	for i, x := range a {
		s |= uint16(x.kind) << (4 * i)
	}
	return s
}

// The shapes: R is an integer register, X an xmm register, M memory and I a
// number.
const (
	shapeR   = uint16(argR)
	shapeM   = uint16(argM)
	shapeI   = uint16(argI)
	shapeRR  = uint16(argR) | uint16(argR)<<4
	shapeRM  = uint16(argR) | uint16(argM)<<4
	shapeMR  = uint16(argM) | uint16(argR)<<4
	shapeRI  = uint16(argR) | uint16(argI)<<4
	shapeMI  = uint16(argM) | uint16(argI)<<4
	shapeXX  = uint16(argX) | uint16(argX)<<4
	shapeXM  = uint16(argX) | uint16(argM)<<4
	shapeMX  = uint16(argM) | uint16(argX)<<4
	shapeXR  = uint16(argX) | uint16(argR)<<4
	shapeRX  = uint16(argR) | uint16(argX)<<4
	shapeRRI = shapeRR | uint16(argI)<<8
	shapeRMI = shapeRM | uint16(argI)<<8
	shapeRC  = uint16(argR) | uint16(argC)<<4
	shapeCR  = uint16(argC) | uint16(argR)<<4
	shapeRG  = uint16(argR) | uint16(argG)<<4
	shapeGR  = uint16(argG) | uint16(argR)<<4
	shapeRS  = uint16(argR) | uint16(argS)<<4
	shapeL   = uint16(argL)
	shapeS   = uint16(argS)
	shapeF   = uint16(argF)
)

// sameWidth returns the one width that the integer registers and the memory
// of an instruction have.
func sameWidth(a []arg) (Width, problem) {
	var w Width
	memory := -1
	for i, x := range a {
		switch {
		case x.kind == argM && x.w == 0:
			memory = i
		case x.kind != argR && x.kind != argM:
		case w == 0:
			w = x.w
		case w != x.w:
			return 0, problem{i, "the operands have different sizes"}
		}
	}
	if w == 0 {
		return 0, problem{memory, "the size of the memory is not known: write byte, word, dword or qword before it"}
	}
	return w, problem{}
}

// sized looks at whether the memory operand i has the size w, or does not
// say its size.
func sized(i int, x arg, w Width) problem {
	if x.kind != argM || x.w == 0 || x.w == w {
		return problem{}
	}
	switch w {
	case 0:
		return problem{i, "the memory of this instruction has no size"}
	case 16:
		return problem{i, "the memory of this instruction has 16 bytes, and no word for its size"}
	}
	return problem{i, "the memory of this instruction is a " + w.word()}
}

// number looks at whether the number in operand i fits an instruction of the
// width w, read with or without a sign.
func number(i int, x arg, w Width) problem {
	switch {
	case w == W8 && (x.v < math.MinInt8 || x.v > math.MaxUint8):
		return problem{i, "the number does not fit in 8 bits"}
	case w == W16 && (x.v < math.MinInt16 || x.v > math.MaxUint16):
		return problem{i, "the number does not fit in 16 bits"}
	case w == W32 && (x.v < math.MinInt32 || x.v > math.MaxUint32):
		return problem{i, "the number does not fit in 32 bits"}
	case w == W64 && (x.v < math.MinInt32 || x.v > math.MaxInt32):
		return problem{i, "the number does not fit in 32 bits with a sign, which is all that an instruction of 64 bits takes"}
	}
	return problem{}
}

// opRM writes an instruction with the r/m operand x, a register or memory,
// and tail more bytes after it.
func (b *Buf) opRM(op opcode, reg uint8, x arg, tail int) {
	if x.kind == argM {
		b.opM(op, reg, x.m, tail)
	} else {
		b.opRR(op, reg, x.n)
	}
}

// encode writes the instruction, or says what is wrong with its operands. It
// may have written a part of it then.
func (b *Buf) encode(in inst, a []arg) problem {
	shape := shapeOf(a)
	switch in.form {
	case formFixed:
		if len(a) != 0 {
			return problem{-1, "the instruction takes no operands"}
		}
		b.Code = append(b.Code, in.text...)
		return problem{}
	case formMov:
		return b.encodeMov(shape, a)
	case formAlu, formTest, formUnary, formImul, formShift, formXchg, formStore:
		return b.encodeInt(in, shape, a)
	case formMovabs, formExtend, formMovsxd, formLea, formPush, formPop, formSet, formLoad:
		return b.encodeMove(in, shape, a)
	case formBranch, formJcc:
		return b.encodeBranch(in, shape, a)
	case formSSE, formMovx, formMovd, formMovq, formCvtIn, formCvtOut:
		return b.encodeFloat(in, shape, a)
	}
	return b.encodeSystem(in, shape, a)
}

// encodeMov writes a mov.
func (b *Buf) encodeMov(shape uint16, a []arg) problem {
	switch shape {
	case shapeCR, shapeRC:
		op, c, r := 0x22|op0F, a[0], a[1]
		i := 1
		if shape == shapeRC {
			op, c, r = 0x20|op0F, a[1], a[0]
			i = 0
		}
		if b.bits32 != (r.w == W32) || r.w < W32 {
			return problem{i, "a control register has " + b.word() + " bits"}
		}
		b.opRR(op, c.n, r.n)
		return problem{}
	case shapeGR:
		switch {
		case SReg(a[0].n) == CS:
			return problem{0, "cs changes with a jump to another segment, or with retfq or iretq"}
		case a[1].w != W16 && a[1].w != W32:
			return problem{1, "a segment register takes a register of 16 or 32 bits"}
		}
		b.opRR(0x8e, a[0].n, a[1].n) // the processor reads 16 bits of either
		return problem{}
	case shapeRG:
		if a[0].w != W16 && a[0].w != W32 {
			return problem{0, "a segment register goes to a register of 16 or 32 bits"}
		}
		b.opRR(0x8c|wide[a[0].w], a[1].n, a[0].n)
		return problem{}
	case shapeRS:
		return problem{1, "a name alone is the target of a jump: write [rel name] for the memory there, with lea for its address"}
	case shapeRR, shapeRM, shapeMR, shapeRI, shapeMI:
	default:
		return wrongForm
	}
	w, bad := sameWidth(a)
	if bad.msg != "" {
		return bad
	}
	switch shape {
	case shapeRR:
		b.MovRR(w, Reg(a[0].n), Reg(a[1].n))
	case shapeRM:
		b.MovRM(w, Reg(a[0].n), a[1].m)
	case shapeMR:
		b.MovMR(w, a[0].m, Reg(a[1].n))
	case shapeRI:
		if w != W64 {
			if bad := number(1, a[1], w); bad.msg != "" {
				return bad
			}
		}
		b.movRI(w, a[0].n, a[1].v)
	case shapeMI:
		if bad := number(1, a[1], w); bad.msg != "" {
			return bad
		}
		b.MovMI(w, a[0].m, int32(a[1].v))
	}
	return problem{}
}

// word returns the number of bits of an address.
func (b *Buf) word() string {
	if b.bits32 {
		return "32"
	}
	return "64"
}

// encodeMove writes the other instructions that move a value.
func (b *Buf) encodeMove(in inst, shape uint16, a []arg) problem {
	switch in.form {
	case formMovabs:
		switch {
		case shape != shapeRI && shape != shapeRS:
			return wrongForm
		case a[0].w != W64:
			return problem{0, "the register has 64 bits"}
		case shape == shapeRS:
			b.MovSym(Reg(a[0].n), int32(a[1].v), 0)
		default:
			b.movAbs(a[0].n, a[1].v)
		}
		return problem{}

	case formExtend:
		if shape != shapeRR && shape != shapeRM {
			return wrongForm
		}
		to, from := a[0].w, a[1].w
		switch {
		case from == 0:
			return problem{1, "the size of the memory is not known: write byte or word before it"}
		case from > W16:
			return problem{1, "the second operand has 8 or 16 bits"}
		case to <= from:
			return problem{0, "the first operand is wider than the second"}
		}
		b.opRM(extend(in.op, to, from), a[0].n, a[1], 0)
		return problem{}

	case formMovsxd:
		switch {
		case shape != shapeRR && shape != shapeRM:
			return wrongForm
		case a[0].w != W64:
			return problem{0, "the register has 64 bits"}
		case a[1].kind == argR && a[1].w != W32:
			return problem{1, "the second operand has 32 bits"}
		}
		if bad := sized(1, a[1], W32); bad.msg != "" {
			return bad
		}
		b.opRM(0x63|rexW, a[0].n, a[1], 0)
		return problem{}

	case formLea:
		if shape != shapeRM {
			return wrongForm
		}
		if a[0].w == W8 {
			return problem{0, "there is no form with 8 bits"}
		}
		if bad := sized(1, a[1], 0); bad.msg != "" {
			return bad
		}
		b.opM(0x8d|wide[a[0].w], a[0].n, a[1].m, 0)
		return problem{}

	case formSet:
		if shape != shapeR && shape != shapeM {
			return wrongForm
		}
		if a[0].kind == argR && a[0].w != W8 {
			return problem{0, "the register has 8 bits"}
		}
		if bad := sized(0, a[0], W8); bad.msg != "" {
			return bad
		}
		b.opRM(0x90|op0F|rm8|opcode(in.n), 0, a[0], 0)
		return problem{}

	case formLoad:
		if shape != shapeRR && shape != shapeRM {
			return wrongForm
		}
		w, bad := sameWidth(a)
		if bad.msg != "" {
			return bad
		}
		if w == W8 {
			return problem{0, "there is no form with 8 bits"}
		}
		b.opRM(in.op|wide[w], a[0].n, a[1], 0)
		return problem{}
	}

	// push and pop.
	if shape == shapeI && in.form == formPush {
		if bad := number(0, a[0], W64); bad.msg != "" {
			return bad
		}
		b.PushI(int32(a[0].v))
		return problem{}
	}
	if shape != shapeR && shape != shapeM {
		return wrongForm
	}
	w := a[0].w
	if w == 0 {
		w = W64
	}
	if w != W64 && w != W16 {
		return problem{0, "the stack takes 64 or 16 bits"}
	}
	var pfx opcode // 64 bits need no prefix here
	if w == W16 {
		pfx = pfx66
	}
	switch {
	case shape == shapeR && in.form == formPush:
		b.opO(0x50|pfx, a[0].n)
	case shape == shapeR:
		b.opO(0x58|pfx, a[0].n)
	case in.form == formPush:
		b.opM(0xff|pfx, 6, a[0].m, 0)
	default:
		b.opM(0x8f|pfx, 0, a[0].m, 0)
	}
	return problem{}
}

// encodeInt writes the instructions that compute with integers.
func (b *Buf) encodeInt(in inst, shape uint16, a []arg) problem {
	if in.form == formShift {
		return b.encodeShift(in, shape, a)
	}
	switch shape {
	case shapeRR:
		if in.form == formUnary {
			return wrongForm
		}
	case shapeMR:
		if in.form == formImul || in.form == formUnary {
			return wrongForm
		}
	case shapeRM:
		if in.form == formUnary || in.form == formStore {
			return wrongForm
		}
	case shapeRI, shapeMI:
		if in.form != formAlu && in.form != formTest && (in.form != formImul || shape == shapeMI) {
			return wrongForm
		}
	case shapeR, shapeM:
		if in.form != formUnary && in.form != formImul {
			return wrongForm
		}
	case shapeRRI, shapeRMI:
		if in.form != formImul {
			return wrongForm
		}
	default:
		return wrongForm
	}
	w, bad := sameWidth(a)
	if bad.msg != "" {
		return bad
	}
	var v int32
	if i := len(a) - 1; a[i].kind == argI {
		if bad := number(i, a[i], w); bad.msg != "" {
			return bad
		}
		v = int32(a[i].v)
	}
	r := Reg(a[0].n)
	switch in.form {
	case formAlu:
		op := ALU(in.n)
		switch shape {
		case shapeRR:
			b.AluRR(op, w, r, Reg(a[1].n))
		case shapeRM:
			b.AluRM(op, w, r, a[1].m)
		case shapeMR:
			b.AluMR(op, w, a[0].m, Reg(a[1].n))
		case shapeRI:
			b.AluRI(op, w, r, v)
		case shapeMI:
			b.AluMI(op, w, a[0].m, v)
		}

	case formTest:
		switch shape {
		case shapeRR:
			b.TestRR(w, r, Reg(a[1].n))
		case shapeRM: // the order does not matter, and memory has one place
			b.opM(0x84+byWidth[w], a[0].n, a[1].m, 0)
		case shapeMR:
			b.opM(0x84+byWidth[w], a[1].n, a[0].m, 0)
		case shapeRI:
			b.TestRI(w, r, v)
		case shapeMI:
			b.opM(0xf6+byWidth[w]&^reg8, 0, a[0].m, immSize(w))
			b.imm(w, v)
		}

	case formUnary:
		b.opRM(in.op+byWidth[w]&^reg8, in.n, a[0], 0)

	case formImul:
		if len(a) > 1 && w == W8 {
			return problem{0, "there is no form with 8 bits but the one with one operand"}
		}
		switch shape {
		case shapeR, shapeM:
			b.opRM(0xf6+byWidth[w]&^reg8, 5, a[0], 0)
		case shapeRR, shapeRM:
			b.opRM(0xaf|op0F|wide[w], a[0].n, a[1], 0)
		case shapeRI:
			b.ImulRRI(w, r, r, v)
		case shapeRRI:
			b.ImulRRI(w, r, Reg(a[1].n), v)
		case shapeRMI:
			b.imulRMI(w, r, a[1].m, v)
		}

	case formXchg:
		switch shape {
		case shapeMR:
			b.Xchg(w, a[0].m, Reg(a[1].n))
		case shapeRM:
			b.Xchg(w, a[1].m, r)
		default:
			b.xchgRR(w, a[0].n, a[1].n)
		}

	case formStore:
		b.opRM(in.op+byWidth[w], a[1].n, a[0], 0)
	}
	return problem{}
}

// xchgRR writes the xchg of two registers: one that has rax has a shorter
// form, where exchanging it with itself is the instruction nop. With 32 bits
// it is not used for that, because xchg eax, eax makes the upper half zero
// and nop does not.
func (b *Buf) xchgRR(w Width, x, y uint8) {
	if w != W8 && (x == 0 || y == 0) && (w != W32 || x != y) {
		if x == y && w == W64 {
			w = W32 // it changes nothing, and needs no prefix to do so
		}
		b.opO(0x90|wide[w], x|y)
		return
	}
	b.opRR(0x86+byWidth[w], y, x)
}

// encodeShift writes a shift or a rotation.
func (b *Buf) encodeShift(in inst, shape uint16, a []arg) problem {
	if len(a) != 2 || a[0].kind != argR && a[0].kind != argM || a[1].kind != argR && a[1].kind != argI {
		return wrongForm
	}
	w, bad := sameWidth(a[:1])
	if bad.msg != "" {
		return bad
	}
	op := byWidth[w] &^ reg8
	switch {
	case a[1].kind == argR && (a[1].n != uint8(RCX) || a[1].w != W8):
		return problem{1, "the number of bits is in cl or in the instruction"}
	case a[1].kind == argR:
		b.opRM(0xd2+op, in.n, a[0], 0)
	case a[1].v < 0 || a[1].v > math.MaxUint8:
		return problem{1, "the number of bits is from 0 to 255"}
	case a[1].v == 1:
		b.opRM(0xd0+op, in.n, a[0], 0)
	default:
		b.opRM(0xc0+op, in.n, a[0], 1)
		b.Code = append(b.Code, byte(a[1].v))
	}
	return problem{}
}

// encodeBranch writes a call or a jump.
func (b *Buf) encodeBranch(in inst, shape uint16, a []arg) problem {
	if shape == shapeL && (a[0].v < 1 || a[0].v > int64(len(b.labels))) {
		return problem{0, "the label was not made by this buffer"}
	}
	if in.form == formJcc {
		switch shape {
		case shapeL:
			b.Jcc(Cond(in.n), Label(a[0].v))
		case shapeS:
			b.branchSym(0x80|op0F|opcode(in.n), int32(a[0].v))
		default:
			return problem{-1, "a jump with a condition goes to a name"}
		}
		return problem{}
	}
	switch shape {
	case shapeL:
		if in.op == 0xe9 {
			b.Jmp(Label(a[0].v))
		} else {
			b.CallLabel(Label(a[0].v))
		}
	case shapeS:
		b.branchSym(in.op, int32(a[0].v))
	case shapeR, shapeM:
		if a[0].kind == argR && a[0].w != W64 {
			return problem{0, "an address has 64 bits"}
		}
		if bad := sized(0, a[0], W64); bad.msg != "" {
			return bad
		}
		b.opRM(0xff, in.n, a[0], 0)
	default:
		return wrongForm
	}
	return problem{}
}

// encodeFloat writes the instructions on xmm registers.
func (b *Buf) encodeFloat(in inst, shape uint16, a []arg) problem {
	switch in.form {
	case formSSE:
		if shape != shapeXX && shape != shapeXM {
			return wrongForm
		}
		if bad := sized(1, a[1], Width(in.n)); bad.msg != "" {
			return bad
		}
		b.opRM(in.op, a[0].n, a[1], 0)

	case formMovx:
		switch shape {
		case shapeXX, shapeXM:
			if bad := sized(1, a[1], Width(in.n)); bad.msg != "" {
				return bad
			}
			b.opRM(in.op, a[0].n, a[1], 0)
		case shapeMX:
			if bad := sized(0, a[0], Width(in.n)); bad.msg != "" {
				return bad
			}
			b.opM(in.op|1, a[1].n, a[0].m, 0)
		default:
			return wrongForm
		}

	case formMovd:
		for i, x := range a {
			if x.kind == argR && x.w != W32 {
				return problem{i, "the register has 32 bits: movq is for 64"}
			}
			if bad := sized(i, x, W32); bad.msg != "" {
				return bad
			}
		}
		switch shape {
		case shapeXR, shapeXM:
			b.opRM(0x6e|op0F|pfx66, a[0].n, a[1], 0)
		case shapeRX, shapeMX:
			b.opRM(0x7e|op0F|pfx66, a[1].n, a[0], 0)
		default:
			return wrongForm
		}

	case formMovq:
		for i, x := range a {
			if x.kind == argR && x.w != W64 {
				return problem{i, "the register has 64 bits: movd is for 32"}
			}
			if bad := sized(i, x, W64); bad.msg != "" {
				return bad
			}
		}
		switch shape {
		case shapeXR:
			b.MovdXR(W64, XReg(a[0].n), Reg(a[1].n))
		case shapeRX:
			b.MovdRX(W64, Reg(a[0].n), XReg(a[1].n))
		case shapeXX, shapeXM:
			b.opRM(0x7e|op0F|pfxF3, a[0].n, a[1], 0)
		case shapeMX:
			b.opM(0xd6|op0F|pfx66, a[1].n, a[0].m, 0)
		default:
			return wrongForm
		}

	case formCvtIn:
		if shape != shapeXR && shape != shapeXM {
			return wrongForm
		}
		if a[1].w == 0 {
			return problem{1, "the size of the memory is not known: write dword or qword before it"}
		}
		if a[1].w < W32 {
			return problem{1, "the integer has 32 or 64 bits"}
		}
		b.opRM(in.op|wide[a[1].w], a[0].n, a[1], 0)

	case formCvtOut:
		if shape != shapeRX && shape != shapeRM {
			return wrongForm
		}
		if a[0].w < W32 {
			return problem{0, "the integer has 32 or 64 bits"}
		}
		if bad := sized(1, a[1], Width(in.n)); bad.msg != "" {
			return bad
		}
		b.opRM(in.op|wide[a[0].w], a[0].n, a[1], 0)
	}
	return problem{}
}

// encodeSystem writes the instructions for the parts of the processor that
// an operating system works with.
func (b *Buf) encodeSystem(in inst, shape uint16, a []arg) problem {
	switch in.form {
	case formTable:
		if shape != shapeM {
			return wrongForm
		}
		if bad := sized(0, a[0], 0); bad.msg != "" {
			return bad
		}
		b.opM(0x01|op0F, in.n, a[0].m, 0)

	case formLtr:
		if shape != shapeR && shape != shapeM {
			return wrongForm
		}
		if a[0].kind == argR && a[0].w != W16 {
			return problem{0, "the register has 16 bits"}
		}
		if bad := sized(0, a[0], W16); bad.msg != "" {
			return bad
		}
		b.opRM(op0F, 3, a[0], 0)

	case formInt:
		if shape != shapeI {
			return wrongForm
		}
		if a[0].v < 0 || a[0].v > math.MaxUint8 {
			return problem{0, "the number of an interrupt is from 0 to 255"}
		}
		if a[0].v == 3 {
			b.Int3()
			return problem{}
		}
		b.Code = append(b.Code, 0xcd, byte(a[0].v))

	default: // in and out
		if len(a) != 2 {
			return wrongForm
		}
		op, data, port, i := opcode(0xe4), a[0], a[1], 0
		if in.form == formOut {
			op, data, port, i = 0xe6, a[1], a[0], 1
		}
		if data.kind != argR || data.n != uint8(RAX) || data.w == W64 {
			return problem{i, "the value is in al, ax or eax"}
		}
		// The prefix and the last bit for the width are those of an
		// instruction on rax.
		op += byWidth[data.w] &^ (reg8 | rm8)
		switch {
		case port.kind == argR && port.n == uint8(RDX) && port.w == W16:
			b.opA(op | 8)
		case port.kind == argI && port.v >= 0 && port.v <= math.MaxUint8:
			b.opA(op)
			b.Code = append(b.Code, byte(port.v))
		default:
			return problem{1 - i, "the port is dx or a number from 0 to 255"}
		}
	}
	return problem{}
}

const (
	// TagUnknownInstruction is the tag of the error that Encode returns for
	// a mnemonic that it does not know.
	TagUnknownInstruction = "UnknownInstruction"
	// TagBadOperand is the tag of the error that Encode returns when an
	// instruction does not take the operands it was given.
	TagBadOperand = "BadOperand"
)
