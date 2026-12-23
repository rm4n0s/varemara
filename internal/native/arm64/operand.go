package arm64

import (
	"math"
	"strconv"
	"strings"
)

// Width is the size of an operand in bytes: of a register, or of what a load or
// a store moves.
type Width uint8

// The widths. A register for integers has 32 or 64 bits, one for floats and
// vectors any of them.
const (
	W8   Width = 1
	W16  Width = 2
	W32  Width = 4
	W64  Width = 8
	W128 Width = 16
)

// log returns the power of two that the width is.
func (w Width) log() uint32 {
	switch w {
	case W8:
		return 0
	case W16:
		return 1
	case W32:
		return 2
	case W64:
		return 3
	}
	return 4
}

// Reg is one of the 31 integer registers, the zero register, which reads as 0
// and forgets what is written to it, or the stack pointer. The last two have one
// number for the processor: which of them it means depends on the instruction.
type Reg uint8

// The integer registers.
const (
	X0 Reg = iota
	X1
	X2
	X3
	X4
	X5
	X6
	X7
	X8
	X9
	X10
	X11
	X12
	X13
	X14
	X15
	X16
	X17
	X18
	X19
	X20
	X21
	X22
	X23
	X24
	X25
	X26
	X27
	X28
	X29
	X30
	XZR
	SP

	// NoReg stands for no register in a Mem.
	NoReg Reg = 0xff
)

// The registers that have a task in the calling convention.
const (
	FP = X29 // the frame of the function
	LR = X30 // the address that the function returns to
)

// num returns the number of the register in an instruction.
func (r Reg) num() uint32 { return uint32(r) - uint32(r)>>5 }

// Name returns the name of the register with the width W32 or W64.
func (r Reg) Name(w Width) string {
	letter := "x"
	if w == W32 {
		letter = "w"
	}
	switch {
	case r < XZR:
		return letter + strconv.Itoa(int(r))
	case r == XZR:
		return letter + "zr"
	case r == SP && w == W32:
		return "wsp"
	case r == SP:
		return "sp"
	}
	return "Reg(" + strconv.Itoa(int(r)) + ")"
}

// String returns the name of all 64 bits of the register.
func (r Reg) String() string { return r.Name(W64) }

// VReg is one of the 32 registers for floats and vectors.
type VReg uint8

// The registers of the floats that a function takes and works with first, and
// two that the calling convention leaves free.
const (
	V0  VReg = 0
	V1  VReg = 1
	V16 VReg = 16
	V17 VReg = 17
)

// Cond is a condition of the flags.
type Cond uint8

// The conditions. For numbers with a sign there are LT, LE, GT and GE, for
// those without one LO, LS, HI and HS. After a comparison of floats EQ, MI (below),
// LS (below or equal), GT and GE are false when one of them is NaN, and their
// opposites are true.
const (
	EQ Cond = iota
	NE
	HS
	LO
	MI
	PL
	VS
	VC
	HI
	LS
	GE
	LT
	GT
	LE
	AL // always
)

// Not returns the opposite condition. AL has none.
func (c Cond) Not() Cond { return c ^ 1 }

// conditions has the names of the conditions. The other two names for HS and
// LO are cs and cc.
var conditions = map[string]Cond{
	"eq": EQ, "ne": NE, "hs": HS, "cs": HS, "lo": LO, "cc": LO, "mi": MI, "pl": PL,
	"vs": VS, "vc": VC, "hi": HI, "ls": LS, "ge": GE, "lt": LT, "gt": GT, "le": LE, "al": AL,
}

// String returns the name of the condition.
func (c Cond) String() string {
	const names = "eqnehslomiplvsvchilsgeltgtleal"
	if c > AL {
		return "Cond(" + strconv.Itoa(int(c)) + ")"
	}
	return names[2*c : 2*c+2]
}

// ModKind says what happens to the operand before a Mod: a shift of a number of
// bits, or the extension of the low bits of a register to 64, and a shift to the
// left then.
type ModKind uint8

// The kinds, the shifts and then the extensions, each in the order of their
// numbers in an instruction.
const (
	LSL ModKind = iota
	LSR
	ASR
	ROR
	UXTB
	UXTH
	UXTW
	UXTX
	SXTB
	SXTH
	SXTW
	SXTX
)

// modNames has the names of the kinds, by kind.
var modNames = [...]string{"lsl", "lsr", "asr", "ror", "uxtb", "uxth", "uxtw", "uxtx", "sxtb", "sxth", "sxtw", "sxtx"}

// String returns the name of the kind.
func (k ModKind) String() string {
	if int(k) < len(modNames) {
		return modNames[k]
	}
	return "ModKind(" + strconv.Itoa(int(k)) + ")"
}

// extension returns the number of the extension in an instruction.
func (k ModKind) extension() uint32 { return uint32(k - UXTB) }

// Mode says what a load or a store does with the base of its address.
type Mode uint8

// The modes.
const (
	Offset Mode = iota // [x1, #8]: the base stays
	Pre                // [x1, #8]!: the distance is added to it before
	Post               // [x1], #8: and after
)

// NoSym is the value of Mem.Sym for an address that names no symbol.
const NoSym int32 = -1

// Mem is an address in memory: Base and Disp; or Base and the register Index,
// which Ext extends and shifts; or, when Sym is not negative, Base and the low
// 12 bits of the address of that symbol plus Disp, for a base that holds the
// rest (Adrp). MemB, MemX and MemSym make the forms; a literal must set NoReg
// and NoSym itself.
type Mem struct {
	Base, Index Reg
	Ext         ModKind // of the index: LSL, UXTW, SXTW or SXTX
	Shift       uint8   // how far the index is shifted: 0, or as many bits as the size of what is moved has as a power of two
	Mode        Mode
	Disp        int64
	Sym         int32
}

// MemB is the memory at base + disp.
func MemB(base Reg, disp int64) Mem { return Mem{Base: base, Index: NoReg, Disp: disp, Sym: NoSym} }

// MemX is the memory at base + index<<shift.
func MemX(base, index Reg, shift uint8) Mem {
	return Mem{Base: base, Index: index, Shift: shift, Sym: NoSym}
}

// MemSym is the memory disp bytes behind the symbol sym, whose page base holds.
func MemSym(base Reg, sym int32, disp int64) Mem {
	return Mem{Base: base, Index: NoReg, Disp: disp, Sym: sym}
}

// String returns the operand as the assembler reads it, with sym<n> for the
// symbol n.
func (m Mem) String() string {
	var b strings.Builder
	b.WriteString("[" + m.Base.String())
	if m.Mode == Post {
		return b.String() + "], #" + strconv.FormatInt(m.Disp, 10)
	}
	switch {
	case m.Index != NoReg:
		w := W64
		if m.Ext == UXTW || m.Ext == SXTW {
			w = W32
		}
		b.WriteString(", " + m.Index.Name(w))
		if m.Shift != 0 || m.Ext != LSL {
			b.WriteString(", " + Mod{m.Ext, m.Shift}.String())
		}
	case m.Sym >= 0:
		b.WriteString(", " + Lo12{m.Sym, m.Disp}.String())
	case m.Disp != 0 || m.Mode == Pre:
		b.WriteString(", #" + strconv.FormatInt(m.Disp, 10))
	}
	b.WriteString("]")
	if m.Mode == Pre {
		b.WriteString("!")
	}
	return b.String()
}

// Operand is an operand of Encode: a GP, an FReg, a VecReg, an Elem, a VecList, an
// Imm, a Float, a Mod, a Cond, a Barrier, a Mem, a Label, a Sym or a Lo12.
type Operand interface {
	// String returns the operand as the assembler reads it.
	String() string
}

// GP is an integer register with the width in which it is used: w0 is
// GP{X0, W32}.
type GP struct {
	Reg   Reg
	Width Width
}

// FReg is a register for floats and vectors with the width in which it is used:
// d0 is FReg{V0, W64}, and q0 all 128 bits of it.
type FReg struct {
	Reg   VReg
	Width Width
}

// Imm is a number in an instruction.
type Imm int64

// Float is a float in an instruction: fmov d0, #1.5.
type Float float64

// Mod is what happens to the operand before it: lsl #3, or sxtw #2. An
// extension without a shift has the number 0.
type Mod struct {
	Kind ModKind
	By   uint8
}

// Barrier says what a dmb waits for. ISH is every read and write, for all
// threads of the program.
type Barrier uint8

// The barriers for the threads of a program.
const (
	ISHLD Barrier = 9  // reads before it, and what comes after
	ISHST Barrier = 10 // writes
	ISH   Barrier = 11
	SY    Barrier = 15 // for devices too
)

// barriers has the names of the barriers.
var barriers = map[string]Barrier{"ishld": ISHLD, "ishst": ISHST, "ish": ISH, "sy": SY}

// Sym is the address Disp bytes behind the symbol with that number: the target of
// a call or a jump, and the place whose page adrp gives.
type Sym struct {
	Num  int32
	Disp int64
}

// Lo12 is the low 12 bits of the same address, :lo12:name in the source.
type Lo12 struct {
	Num  int32
	Disp int64
}

// String returns the name of the register.
func (g GP) String() string { return g.Reg.Name(g.Width) }

// String returns the name of the register.
func (f FReg) String() string {
	letter := map[Width]string{W8: "b", W16: "h", W32: "s", W64: "d", W128: "q"}[f.Width]
	if letter == "" || f.Reg > 31 {
		return "VReg(" + strconv.Itoa(int(f.Reg)) + ")"
	}
	return letter + strconv.Itoa(int(f.Reg))
}

// String returns the number in base 10.
func (i Imm) String() string { return "#" + strconv.FormatInt(int64(i), 10) }

// String returns the float with a point or an exponent.
func (f Float) String() string {
	s := strconv.FormatFloat(float64(f), 'g', -1, 64)
	if !strings.ContainsAny(s, ".e") && !math.IsInf(float64(f), 0) && f == f {
		s += ".0"
	}
	return "#" + s
}

// String returns the name of the shift or the extension with its number.
func (m Mod) String() string {
	if m.Kind > ROR && m.By == 0 {
		return m.Kind.String()
	}
	return m.Kind.String() + " #" + strconv.Itoa(int(m.By))
}

// String returns the name of the barrier.
func (b Barrier) String() string {
	for name, x := range barriers {
		if x == b {
			return name
		}
	}
	return "Barrier(" + strconv.Itoa(int(b)) + ")"
}

// String returns sym<n> with the distance.
func (s Sym) String() string {
	t := "sym" + strconv.Itoa(int(s.Num))
	if s.Disp != 0 {
		t += strings.Replace("+"+strconv.FormatInt(s.Disp, 10), "+-", "-", 1)
	}
	return t
}

// String returns :lo12:sym<n> with the distance.
func (s Lo12) String() string { return ":lo12:" + Sym(s).String() }

// String returns label<n>.
func (l Label) String() string { return "label" + strconv.Itoa(int(l)) }

// registers has every register by its name.
var registers = func() map[string]Operand {
	m := map[string]Operand{}
	for r := X0; r <= SP; r++ {
		for _, w := range []Width{W32, W64} {
			m[r.Name(w)] = GP{r, w}
		}
	}
	m["lr"], m["fp"] = GP{LR, W64}, GP{FP, W64}
	for r := range VReg(32) {
		for _, w := range []Width{W8, W16, W32, W64, W128} {
			m[FReg{r, w}.String()] = FReg{r, w}
		}
		for a := B16; a <= Q1; a++ {
			m[VecReg{r, a}.String()] = VecReg{r, a}
		}
	}
	return m
}()

// LookupReg returns the register with the name, as an operand.
func LookupReg(name string) (Operand, bool) {
	r, ok := registers[name]
	return r, ok
}

// LookupWord returns what a word that is no register stands for as an operand: a
// condition or a barrier.
func LookupWord(name string) (Operand, bool) {
	if c, ok := conditions[name]; ok {
		return c, true
	}
	b, ok := barriers[name]
	return b, ok
}

// LookupMod returns the shift or the extension with the name.
func LookupMod(name string) (ModKind, bool) {
	for i, n := range modNames {
		if n == name {
			return ModKind(i), true
		}
	}
	return 0, false
}
