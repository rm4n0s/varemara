package riscv64

import (
	"slices"
	"strings"
)

// This file is for the tests (SPEC §22.6), as forms.go of the package arm64 is: it
// lists every instruction that the encoder can write. Encode is asked about every
// combination of the kinds of operands that there are, and what it does not refuse
// is a form. So a form cannot be forgotten.

// A Form is an instruction with the kinds of its operands: "addi" with two
// registers and a number.
type Form struct {
	Mnemonic string
	Kinds    string // "x, x, imm"
	// Operands has the operands of each instruction that the form is written as:
	// every register in each place where it may stand, every kind of address,
	// and numbers at the limits of each field.
	Operands [][]Operand
}

// Text returns an instruction as the assembler of SPEC §14.3 reads it.
func Text(mnemonic string, ops []Operand) string {
	parts := make([]string, len(ops))
	for i, o := range ops {
		parts[i] = o.String()
	}
	return strings.TrimSpace(mnemonic + " " + strings.Join(parts, ", "))
}

// A kind is a kind of operand: its name, and an operand of it that every
// instruction takes that takes the kind.
type kind struct {
	name string
	some Operand
}

// kinds are the kinds of operands. Two operands are of one kind when no
// instruction takes the one and has no use for the other, but for the values of
// numbers and which register it is.
var kinds = []kind{
	{"x", A1}, {"f", FA1}, {"imm", Imm(1)}, {"rm", RNE}, {"access", Reads}, {"sym", Sym{1, 0}},
	{"[x]", MemB(S3, 0)}, {"[rel sym]", MemSym(1, 0)},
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
		a.ask(list, append(slices.Clip(names), k.name), append(slices.Clip(ops), inPlace(k.some, len(ops))))
	}
}

// inPlace returns the operand as the one with the number i: with a register of its
// own, so that no two places can be exchanged unseen.
func inPlace(o Operand, i int) Operand {
	switch o.(type) {
	case Reg:
		return A1 + Reg(i)
	case FReg:
		return FA1 + FReg(i)
	case Access:
		return Reads >> i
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

// limits are numbers at and beside the limits of each field, and numbers that take
// a li of each length.
var limits = func() []int64 {
	list := []int64{0, -1, 1<<63 - 1, -1 << 63}
	for i := range 63 {
		n := int64(1) << i
		list = append(list, n-1, n, n+1, -n-1, -n, -n+1, n|0x800, n<<1-n>>1)
	}
	list = append(list, 0xffffffff, 0xfffff000, 0xfffff800, 0x12345, 0x12345678, 0x12345fff, 0x7ffff7ff, 0x7ffff800, -0x7ffff801,
		0x123456789ab, 0x123456789abcdef0, -0x123456789abcdef0, 0x7ffffffffffff7ff, 0x7ffffffffffff800, 0x5555555555555555, 0xff00ff00ff00ff, 0xffffffff0000)
	slices.Sort(list)
	return slices.Compact(list)
}()

// values returns every operand of the kind of o.
func values(o Operand) []Operand {
	var list []Operand
	switch o := o.(type) {
	case Reg:
		for r := Zero; r <= T6; r++ {
			list = append(list, r)
		}
	case FReg:
		for r := FT0; r <= FT11; r++ {
			list = append(list, r)
		}
	case Imm:
		for _, v := range limits {
			list = append(list, Imm(v))
		}
	case Rounding:
		for r := range DYN + 1 {
			list = append(list, r)
		}
	case Access:
		for a := range Access(17) {
			list = append(list, a)
		}
	case Sym:
		list = append(list, Sym{2, 0}, Sym{1, 8}, Sym{1, -4})
	case Mem:
		if o.Sym >= 0 {
			return append(list, MemSym(2, 0), MemSym(1, 8), MemSym(1, -4))
		}
		for r := Zero; r <= T6; r++ {
			list = append(list, MemB(r, o.Disp))
		}
		for _, v := range limits {
			list = append(list, MemB(o.Base, v))
		}
	}
	return list
}
