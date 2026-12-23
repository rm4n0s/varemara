package arm64

import (
	"math"
	"slices"
	"strings"
)

// This file is for the tests (SPEC §22.6), as forms.go of the package amd64 is: it
// lists every instruction that the encoder can write. Encode is asked about every
// combination of the kinds of operands that there are, and what it does not refuse
// is a form. So a form cannot be forgotten.

// A Form is an instruction with the kinds of its operands: "add" with two
// registers of 64 bits and a number.
type Form struct {
	Mnemonic string
	Kinds    string // "x, x, imm"
	// Operands has the operands of each instruction that the form is written as:
	// every register in each place where it may stand, every kind of address,
	// and numbers at the limits of each field.
	Operands [][]Operand
}

// Text returns an instruction as the assembler of SPEC §14.3 reads it, which is
// also how the assemblers of GNU and LLVM do.
func Text(mnemonic string, ops []Operand) string {
	parts := make([]string, len(ops))
	for i, o := range ops {
		parts[i] = o.String()
	}
	return strings.TrimSpace(mnemonic + " " + strings.Join(parts, ", "))
}

// A kind is a kind of operand: its name, and operands of it such that every
// instruction that takes the kind takes one of them.
type kind struct {
	name string
	some []Operand
}

// kinds are the kinds of operands. Two operands are of one kind when no
// instruction takes the one and has no use for the other, but for the values of
// numbers and which register it is.
var kinds = []kind{
	{"w", []Operand{GP{X1, W32}}}, {"x", []Operand{GP{X1, W64}}},
	{"wsp", []Operand{GP{SP, W32}}}, {"sp", []Operand{GP{SP, W64}}},
	{"b", []Operand{FReg{V1, W8}}}, {"h", []Operand{FReg{V1, W16}}}, {"s", []Operand{FReg{V1, W32}}},
	{"d", []Operand{FReg{V1, W64}}}, {"q", []Operand{FReg{V1, W128}}},
	{"v.16b", []Operand{VecReg{V1, B16}}}, {"v.8h", []Operand{VecReg{V1, H8}}}, {"v.4s", []Operand{VecReg{V1, S4}}}, {"v.2d", []Operand{VecReg{V1, D2}}},
	{"v.8b", []Operand{VecReg{V1, B8}}}, {"v.4h", []Operand{VecReg{V1, H4}}}, {"v.2s", []Operand{VecReg{V1, S2}}}, {"v.1d", []Operand{VecReg{V1, D1}}},
	{"v.1q", []Operand{VecReg{V1, Q1}}},
	{"v.b[i]", []Operand{Elem{V1, W8, 1}}}, {"v.h[i]", []Operand{Elem{V1, W16, 1}}}, {"v.s[i]", []Operand{Elem{V1, W32, 1}}}, {"v.d[i]", []Operand{Elem{V1, W64, 1}}},
	{"{v.16b}", []Operand{VecList{V1, 1}}}, {"{v.16b, v.16b}", []Operand{VecList{V1, 2}}},
	{"imm", []Operand{Imm(1)}}, {"float", []Operand{Float(1), Float(0)}},
	{"lsl", []Operand{Mod{LSL, 0}}}, {"lsr", []Operand{Mod{LSR, 1}}}, {"asr", []Operand{Mod{ASR, 1}}}, {"ror", []Operand{Mod{ROR, 1}}},
	{"uxtb", []Operand{Mod{UXTB, 1}}}, {"uxth", []Operand{Mod{UXTH, 1}}}, {"uxtw", []Operand{Mod{UXTW, 1}}}, {"uxtx", []Operand{Mod{UXTX, 1}}},
	{"sxtb", []Operand{Mod{SXTB, 1}}}, {"sxth", []Operand{Mod{SXTH, 1}}}, {"sxtw", []Operand{Mod{SXTW, 1}}}, {"sxtx", []Operand{Mod{SXTX, 1}}},
	{"cond", []Operand{EQ}}, {"barrier", []Operand{ISH}},
	{"sym", []Operand{Sym{1, 0}}}, {"lo12", []Operand{Lo12{1, 0}}},
	{"[x, imm]", []Operand{MemB(X1, 0)}},
	{"[x, imm]!", []Operand{Mem{Base: X1, Index: NoReg, Mode: Pre, Disp: 16, Sym: NoSym}}},
	{"[x], imm", []Operand{Mem{Base: X1, Index: NoReg, Mode: Post, Disp: 16, Sym: NoSym}}},
	{"[x, x]", []Operand{MemX(X1, X2, 0)}},
	{"[x, w, uxtw]", []Operand{Mem{Base: X1, Index: X2, Ext: UXTW, Sym: NoSym}}},
	{"[x, w, sxtw]", []Operand{Mem{Base: X1, Index: X2, Ext: SXTW, Sym: NoSym}}},
	{"[x, x, sxtx]", []Operand{Mem{Base: X1, Index: X2, Ext: SXTX, Sym: NoSym}}},
	{"[x, lo12]", []Operand{MemSym(X1, 1, 0)}},
}

// Forms returns every form of every instruction, in the order of their names. An
// instruction with the distance to a label is not among them: its bits depend on
// where the label is.
func Forms() []Form {
	var names []string
	for name := range instructions {
		names = append(names, name)
	}
	slices.Sort(names)
	var forms []Form
	for _, name := range names {
		a := asker{name: name, forms: instructions[name]}
		a.ask(&forms, nil, nil)
	}
	return forms
}

// An asker asks the encoder what one instruction takes.
type asker struct {
	name  string
	forms []form
	buf   Buf
}

// takes reports whether Encode writes the instruction with these operands, and
// otherwise how many of them, from the first on, a form of it takes.
func (a *asker) takes(ops []Operand) (bool, int) {
	a.buf.Reset()
	at, msg := a.buf.encode(a.forms, ops)
	if at < 0 {
		at = len(ops)
	}
	return msg == "", at
}

// ask adds the forms whose first operands are of the kinds given.
func (a *asker) ask(list *[]Form, names []string, ops []Operand) {
	ok, at := a.takes(ops)
	if ok {
		*list = append(*list, Form{Mnemonic: a.name, Kinds: strings.Join(names, ", "), Operands: a.every(ops)})
	} else if at < len(ops) {
		return // no form takes these, whatever stands behind them
	}
	for _, k := range kinds {
		for _, o := range k.some {
			before := len(*list)
			a.ask(list, append(slices.Clip(names), k.name), append(slices.Clip(ops), inPlace(o, len(ops))))
			if len(*list) > before {
				break
			}
		}
	}
}

// inPlace returns the operand as the one with the number i: with a register of its
// own, so that no two places can be exchanged unseen.
func inPlace(o Operand, i int) Operand {
	switch o := o.(type) {
	case GP:
		if o.Reg != SP {
			return GP{Reg(i + 1), o.Width}
		}
	case FReg:
		return FReg{VReg(i + 1), o.Width}
	case VecReg:
		return VecReg{VReg(i + 1), o.Arr}
	case Elem:
		return Elem{VReg(i + 1), o.Width, o.Index}
	case VecList:
		return VecList{VReg(i + 1), o.N}
	case Mem:
		if o.Index != NoReg {
			o.Index = X6
		}
		o.Base = X5
		return o
	}
	return o
}

// every returns the operands of a form in every place, with the others as they
// are.
func (a *asker) every(ops []Operand) [][]Operand {
	if len(ops) == 0 {
		return [][]Operand{{}}
	}
	list := [][]Operand{ops}
	for i, o := range ops {
		for _, x := range values(o) {
			if x == o {
				continue
			}
			with := slices.Clone(ops)
			with[i] = x
			if ok, _ := a.takes(with); ok {
				list = append(list, with)
			}
		}
	}
	return list
}

// limits are numbers at and beside the limits of each field, and numbers of the
// operations on bits.
var limits = func() []int64 {
	list := []int64{0, -1, 1<<63 - 1, -1 << 63}
	for i := range 63 {
		n := int64(1) << i
		list = append(list, n-1, n, n+1, -n-1, -n, -n+1)
	}
	list = append(list, 0xfff000, 0x1000000, 0xffff0000, 0xffffffff, 0xabcd, 0xabcd0000, 0xabcd<<32, -0x2bcd<<48)
	for size := 2; size <= 64; size *= 2 {
		for ones := 1; ones < size; ones += 1 + size/8 {
			for start := 0; start < size; start += 1 + size/8 {
				piece := uint64(1)<<ones - 1
				piece = piece<<start | piece>>(size-start)
				v := uint64(0)
				for at := 0; at < 64; at += size {
					v |= piece << (64 - size) >> (64 - size) << at
				}
				list = append(list, int64(v), int64(v&math.MaxUint32), int64(v^1))
			}
		}
	}
	slices.Sort(list)
	return slices.Compact(list)
}()

// values returns every operand of the kind of o.
func values(o Operand) []Operand {
	var list []Operand
	switch o := o.(type) {
	case GP:
		if o.Reg == SP {
			return nil
		}
		for r := X0; r <= XZR; r++ {
			list = append(list, GP{r, o.Width})
		}
	case FReg:
		for r := range VReg(32) {
			list = append(list, FReg{r, o.Width})
		}
	case VecReg:
		for r := range VReg(32) {
			list = append(list, VecReg{r, o.Arr})
		}
	case Elem:
		for r := range VReg(32) {
			list = append(list, Elem{r, o.Width, o.Index})
		}
		for i := range 16 / uint8(o.Width) {
			list = append(list, Elem{o.Reg, o.Width, i})
		}
	case VecList:
		for r := range VReg(32) {
			list = append(list, VecList{r, o.N})
		}
	case Imm:
		for _, v := range limits {
			list = append(list, Imm(v))
		}
	case Float:
		for exp := -4; exp <= 5; exp++ {
			for n := 16; n < 33; n++ {
				f := math.Ldexp(float64(n)/16, exp)
				list = append(list, Float(f), Float(-f))
			}
		}
	case Mod:
		for by := range uint8(65) {
			list = append(list, Mod{o.Kind, by})
		}
	case Cond:
		for c := EQ; c <= AL; c++ {
			list = append(list, c)
		}
	case Barrier:
		for b := range Barrier(16) {
			if !strings.Contains(b.String(), "(") {
				list = append(list, b)
			}
		}
	case Sym:
		list = append(list, Sym{2, 0}, Sym{1, 8}, Sym{1, -4})
	case Lo12:
		list = append(list, Lo12{2, 0}, Lo12{1, 8}, Lo12{1, -4})
	case Mem:
		for r := X0; r <= SP; r++ {
			m := o
			m.Base = r
			list = append(list, m)
			if m = o; o.Index != NoReg && r <= XZR {
				m.Index = r
				for shift := range uint8(5) {
					m.Shift = shift
					list = append(list, m)
				}
			}
		}
		if o.Index == NoReg && o.Sym < 0 {
			for _, d := range limits {
				for scale := range 5 {
					for _, x := range []int64{d, d << scale, (d - 1) << scale} {
						m := o
						m.Disp = x
						list = append(list, m)
					}
				}
			}
			slices.SortFunc(list, func(a, b Operand) int {
				x, y := a.(Mem), b.(Mem)
				if x.Base != y.Base {
					return int(x.Base) - int(y.Base)
				}
				return int(max(min(x.Disp-y.Disp, 1), -1))
			})
			list = slices.Compact(list)
		}
		if o.Sym >= 0 {
			list = append(list, MemSym(o.Base, 2, 0), MemSym(o.Base, 1, 16))
		}
	}
	return list
}
