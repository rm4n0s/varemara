package amd64

import (
	"slices"
	"strconv"
	"strings"
)

// This file is for the tests (SPEC §22.6): it lists every instruction that the
// encoder can write, for the comparison with the assemblers and disassemblers of
// GNU and LLVM, and for the test that leads the assembler of SPEC §14.3 through
// the same list. No table says which operands an instruction takes: Encode is
// asked about every combination of the kinds that there are, and what it does not
// refuse is a form. So a form cannot be forgotten.

// A Form is an instruction with the kinds of its operands: "add" with a register
// of 32 bits and a number.
type Form struct {
	Mnemonic string
	Kinds    string // "r32, imm"
	Bits32   bool   // an instruction of 32-bit code
	// Operands has the operands of each instruction that the form is written
	// as: every register in each place where it may stand, every kind of
	// address, and numbers at the limits of each size.
	Operands [][]Operand
}

// Text returns the instruction with these operands as the assembler of SPEC §14.3
// reads it.
func (f Form) Text(ops []Operand) string { return textOf(f.Mnemonic, ops, f.Bits32) }

// textOf is Form.Text for any instruction.
func textOf(mnemonic string, ops []Operand, bits32 bool) string {
	var parts []string
	for _, o := range ops {
		s := o.String()
		if p, ok := o.(Ptr); ok && bits32 {
			s = mem32(p.Mem)
			if p.Size != 0 {
				s = p.Size.word() + " " + s
			}
		}
		parts = append(parts, s)
	}
	return strings.TrimSpace(mnemonic + " " + strings.Join(parts, ", "))
}

// mem32 returns an operand in memory as 32-bit code has it.
func mem32(m Mem) string {
	var parts []string
	if m.Sym >= 0 {
		parts = append(parts, Sym(m.Sym).String())
	}
	if m.Base != NoReg {
		parts = append(parts, m.Base.Name(W32))
	}
	if m.Index != NoReg {
		parts = append(parts, m.Index.Name(W32)+"*"+strconv.Itoa(int(m.Scale)))
	}
	s := strings.Join(parts, " + ")
	switch d := int64(m.Disp); {
	case s == "":
		s = strconv.FormatInt(d&0xffffffff, 10)
	case d > 0:
		s += " + " + strconv.FormatInt(d, 10)
	case d < 0:
		s += " - " + strconv.FormatInt(-d, 10)
	}
	return "[" + s + "]"
}

// kind is a kind of operand: its name, and one that every instruction takes that
// takes the kind at all, or nearly every one.
type kind struct {
	name string
	one  Operand
}

// kindsOf returns the kinds that the operands of the instruction may have.
func kindsOf(in inst, bits32 bool) []kind {
	at := MemB(RCX, 0)
	list := []kind{
		{"r8", GP{RCX, W8}}, {"r16", GP{RCX, W16}}, {"r32", GP{RCX, W32}}, {"imm", Imm(1)},
		{"m", Ptr{0, at}}, {"m8", Ptr{W8, at}}, {"m16", Ptr{W16, at}}, {"m32", Ptr{W32, at}}, {"sym", Sym(1)},
		{"cr", CR0}, {"sreg", DS},
	}
	if !bits32 {
		list = append(list, kind{"r64", GP{RCX, W64}}, kind{"m64", Ptr{W64, at}})
	}
	switch in.form {
	case formVec:
		return append(list, kind{"m128", Ptr{W128, at}}, kind{"m256", Ptr{W256, at}}, kind{"xmm", X0}, kind{"ymm", YReg(0)})
	case formIn, formOut:
		return append(list, kind{"al", GP{RAX, W8}}, kind{"ax", GP{RAX, W16}}, kind{"eax", GP{RAX, W32}}, kind{"dx", GP{RDX, W16}})
	case formBranch:
		if bits32 {
			return append(list, kind{"far", Far{8, 1}})
		}
	}
	return list
}

// Forms returns every form of every instruction, in the order of their names, for
// the 64-bit mode of the processor or for its 32-bit one. A jump to a label is
// not among them: its form depends on where the label is.
func Forms(bits32 bool) []Form {
	var names []string
	for name, in := range instructions {
		names = append(names, name)
		if in.lock {
			names = append(names, "lock "+name)
		}
	}
	for i := range vecTable {
		for _, name := range []string{vecTable[i].name, "v" + vecTable[i].name} {
			if in, _, ok := findVec(name); ok && in == &vecTable[i] {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	e := &asker{bits32: bits32}
	var forms []Form
	for _, name := range slices.Compact(names) {
		e.of(name)
		e.forms(&forms, nil, nil)
	}
	return forms
}

// An asker asks the encoder what one instruction takes.
type asker struct {
	bits32 bool
	buf    Buf

	name   string // without "lock"
	full   string
	locked bool
	in     inst
	vec    *vecInst
	vex    bool
	kinds  []kind
}

// of makes name the instruction that is asked about.
func (e *asker) of(name string) {
	e.full = name
	e.name, e.locked = strings.CutPrefix(name, "lock ")
	in, ok := instructions[e.name]
	e.vec = nil
	if !ok {
		e.vec, e.vex, _ = findVec(e.name)
		in.form = formVec
	}
	e.in, e.kinds = in, kindsOf(in, e.bits32)
}

// takes reports whether Encode writes the instruction with these operands. (It
// does what Encode does, without the error, which costs more than all the rest.)
func (e *asker) takes(ops []Operand) bool {
	b := &e.buf
	b.Code, b.Fixups, b.bits32 = b.Code[:0], b.Fixups[:0], e.bits32
	if b.check(ops, e.vec != nil).msg != "" {
		return false
	}
	var args [4]arg
	a := args[:len(ops)]
	for i, o := range ops {
		a[i] = o.arg()
	}
	var bad problem
	switch {
	case e.locked && checkLock(e.in, a).msg != "":
		return false
	case b.bits32:
		bad = b.encode32(e.name, e.in, a)
	case e.vec != nil:
		bad = b.encodeVec(e.vec, e.vex, a)
	default:
		bad = b.encode(e.in, a)
	}
	return bad.msg == ""
}

// forms adds the forms whose first operands are of the kinds given.
func (e *asker) forms(forms *[]Form, names []string, ops []Operand) {
	if e.takes(ops) {
		*forms = append(*forms, Form{Mnemonic: e.full, Kinds: strings.Join(names, ", "), Bits32: e.bits32, Operands: e.every(ops)})
	}
	most := 3
	if e.vec != nil {
		most = 4
	}
	if len(ops) == most {
		return
	}
	for _, k := range e.kinds {
		if len(ops) == 3 && k.name != "imm" && k.name != "xmm" && k.name != "ymm" {
			continue // the fourth place of a VEX prefix has no other
		}
		e.forms(forms, append(names[:len(names):len(names)], k.name), append(ops[:len(ops):len(ops)], k.one))
	}
}

// every returns the operands of a form in every place, with the others as they
// are.
func (e *asker) every(ops []Operand) [][]Operand {
	// Registers that differ, where the instruction takes any.
	ops = slices.Clone(ops)
	for i, o := range ops {
		if other := another(o, i); other != nil {
			ops[i] = other
			if !e.takes(ops) {
				ops[i] = o
			}
		}
	}
	if len(ops) == 0 {
		return [][]Operand{{}}
	}
	var list [][]Operand
	for i, o := range ops {
		for _, x := range e.values(o) {
			if i > 0 && x == o {
				continue // the first place had it
			}
			with := slices.Clone(ops)
			with[i] = x
			if e.takes(with) {
				list = append(list, with)
			}
		}
	}
	return list
}

// another returns the register that stands in the place i when others are tried,
// or nil for what is no register.
func another(o Operand, i int) Operand {
	switch o := o.(type) {
	case GP:
		return GP{[...]Reg{RCX, RDX, RBX, RAX}[i], o.Width}
	case XReg:
		return XReg(i + 1)
	case YReg:
		return YReg(i + 1)
	}
	return nil
}

// limits are numbers at and beside the limits of each size.
var limits = []int64{
	0, 1, -1, 3, 127, 128, -128, -129, 255, 256, 1<<15 - 1, 1 << 15, -1 << 15, -1<<15 - 1, 1<<16 - 1, 1 << 16,
	1<<31 - 1, 1 << 31, -1 << 31, -1<<31 - 1, 1<<32 - 1, 1 << 32, 1<<63 - 1, -1 << 63,
}

// values returns every operand of the kind of o.
func (e *asker) values(o Operand) []Operand {
	var list []Operand
	for r := range uint8(16) {
		switch o := o.(type) {
		case GP:
			list = append(list, GP{Reg(r), o.Width})
		case XReg:
			list = append(list, XReg(r))
		case YReg:
			list = append(list, YReg(r))
		case CReg:
			list = append(list, CReg(r))
		case SReg:
			list = append(list, SReg(r))
		}
	}
	switch o := o.(type) {
	case Imm:
		for _, v := range limits {
			list = append(list, Imm(v))
		}
	case Sym:
		list = append(list, Sym(1), Sym(2))
	case Far:
		list = append(list, Far{8, 1}, Far{0xfff8, 2})
	case Ptr:
		mems := e.addresses()
		if o.Size == 0 && e.in.form != formLea && e.in.form != formTable {
			mems = mems[:8] // the form with the size has all of them
		}
		for _, m := range mems {
			list = append(list, Ptr{o.Size, m})
		}
	}
	return list
}

// addresses returns every kind of address: each register as a base with
// displacements of each length, each one as an index with each scale, with and
// without a base, a number alone, and a symbol.
func (e *asker) addresses() []Mem {
	list := []Mem{MemB(RCX, 0), MemB(NoReg, 4096), MemSym(1, 0), MemSym(2, -12), MemB(RSP, 8), MemB(RBP, 0), MemBI(RBX, RSI, 4, -8), MemBI(NoReg, RDI, 8, 64)}
	last := R15
	if e.bits32 {
		last = RDI
	}
	for base := RAX; base <= last; base++ {
		for _, d := range []int32{0, 127, -128, 128, -129, 1<<31 - 1, -1 << 31} {
			if base != RCX || d != 0 {
				list = append(list, MemB(base, d))
			}
		}
	}
	for index := RAX; index <= last; index++ {
		if index == RSP {
			continue
		}
		for i, scale := range []uint8{1, 2, 4, 8} {
			d := [...]int32{0, 127, -129, 0}[i]
			list = append(list, MemBI((index+Reg(5*i))&last, index, scale, d), MemBI(NoReg, index, scale, d))
		}
	}
	if e.bits32 {
		for base := RAX; base <= last; base++ {
			list = append(list, Mem{Base: base, Index: NoReg, Scale: 1, Disp: 4, Sym: 1}, Mem{Base: NoReg, Index: RCX, Scale: 4, Disp: 0, Sym: 2})
		}
	}
	return append(list, MemB(NoReg, -8))
}
