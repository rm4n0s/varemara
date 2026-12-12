package amd64

import (
	"strconv"
	"strings"
)

// NoSym is the value of Mem.Sym for an operand that names no symbol.
const NoSym int32 = -1

// Mem is an operand in memory. It has one of two forms: the sum of Base,
// Index times Scale and Disp, where Base and Index may each be NoReg, or,
// when Sym is not negative, the address of that symbol plus Disp, which is
// encoded relative to the instruction and has no Base and no Index. In 32-bit
// code that address is added to the sum instead. MemB,
// MemBI and MemSym make the forms; a literal must set NoReg and NoSym itself.
type Mem struct {
	Base, Index Reg
	Scale       uint8 // 1, 2, 4 or 8, when there is an Index
	Disp        int32
	Sym         int32
}

// MemB is the memory at base + disp.
func MemB(base Reg, disp int32) Mem {
	return Mem{Base: base, Index: NoReg, Scale: 1, Disp: disp, Sym: NoSym}
}

// MemBI is the memory at base + index*scale + disp. The scale is 1, 2, 4 or
// 8, and RSP cannot be the index.
func MemBI(base, index Reg, scale uint8, disp int32) Mem {
	return Mem{Base: base, Index: index, Scale: scale, Disp: disp, Sym: NoSym}
}

// MemSym is the memory disp bytes after the symbol sym, addressed relative
// to the instruction.
func MemSym(sym, disp int32) Mem {
	return Mem{Base: NoReg, Index: NoReg, Scale: 1, Disp: disp, Sym: sym}
}

// String returns the operand as the assembler reads it, with sym<n> for the
// symbol n.
func (m Mem) String() string {
	var parts []string
	if m.Sym >= 0 {
		parts = append(parts, "rel sym"+strconv.Itoa(int(m.Sym)))
	}
	if m.Base != NoReg {
		parts = append(parts, m.Base.String())
	}
	if m.Index != NoReg {
		parts = append(parts, m.Index.String()+"*"+strconv.Itoa(int(m.Scale)))
	}
	s := strings.Join(parts, " + ")
	switch d := int64(m.Disp); {
	case s == "":
		s = strconv.FormatInt(d, 10)
	case d > 0:
		s += " + " + strconv.FormatInt(d, 10)
	case d < 0:
		s += " - " + strconv.FormatInt(-d, 10)
	}
	return "[" + s + "]"
}

// Operand is an operand of Encode: a GP, an XReg, a YReg, a CReg, an SReg, a
// HighReg, an Imm, a Ptr, a Label, a Sym or a Far.
type Operand interface {
	// String returns the operand as the assembler reads it.
	String() string
	arg() arg
}

// GP is an integer register with the width in which it is used: eax is
// GP{RAX, W32}.
type GP struct {
	Reg   Reg
	Width Width
}

// Imm is a number in an instruction.
type Imm int64

// Ptr is an operand in memory with its size, which is 0 where the source
// does not say it.
type Ptr struct {
	Size Width
	Mem  Mem
}

// Sym is the symbol with that number, as the target of a call or a jump and
// as the address in a movabs, or in a mov of 32-bit code.
type Sym int32

// String returns the name of the register.
func (g GP) String() string { return g.Reg.Name(g.Width) }

// String returns the number in base 10.
func (i Imm) String() string { return strconv.FormatInt(int64(i), 10) }

// String returns the operand with the word for its size.
func (p Ptr) String() string {
	if p.Size == 0 {
		return p.Mem.String()
	}
	return p.Size.word() + " " + p.Mem.String()
}

// String returns sym<n>.
func (s Sym) String() string { return "sym" + strconv.Itoa(int(s)) }

// String returns label<n>.
func (l Label) String() string { return "label" + strconv.Itoa(int(l)) }

// argKind says what an operand is.
type argKind uint8

const (
	argNone argKind = iota
	argR            // an integer register
	argX            // an xmm register
	argC            // a control register
	argG            // a segment register
	argH            // ah, ch, dh or bh
	argI            // a number
	argM            // memory
	argL            // a label
	argS            // a symbol
	argF            // a symbol in another segment
	argY            // a ymm register
)

// arg is an operand taken apart.
type arg struct {
	kind argKind
	w    Width // of a register, or the size of memory, 0 when not known
	n    uint8 // the number of a register
	m    Mem
	v    int64 // the number, the label, the symbol or the segment
}

func (g GP) arg() arg      { return arg{kind: argR, w: g.Width, n: uint8(g.Reg)} }
func (x XReg) arg() arg    { return arg{kind: argX, n: uint8(x)} }
func (y YReg) arg() arg    { return arg{kind: argY, n: uint8(y)} }
func (c CReg) arg() arg    { return arg{kind: argC, n: uint8(c)} }
func (s SReg) arg() arg    { return arg{kind: argG, n: uint8(s)} }
func (h HighReg) arg() arg { return arg{kind: argH, n: uint8(h)} }
func (i Imm) arg() arg     { return arg{kind: argI, v: int64(i)} }
func (p Ptr) arg() arg     { return arg{kind: argM, w: p.Size, m: p.Mem} }
func (l Label) arg() arg   { return arg{kind: argL, v: int64(l)} }
func (s Sym) arg() arg     { return arg{kind: argS, v: int64(s)} }
