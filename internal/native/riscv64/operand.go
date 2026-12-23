package riscv64

import (
	"strconv"
	"strings"
)

// Width is the size in bytes of what a load or a store moves, or of a float.
type Width uint8

// The widths.
const (
	W8  Width = 1
	W16 Width = 2
	W32 Width = 4
	W64 Width = 8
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
	}
	return 3
}

// Reg is one of the 32 integer registers, by its number.
type Reg uint8

// The integer registers, with the names of the calling convention.
const (
	Zero Reg = iota // reads as 0, and forgets what is written to it
	RA              // the address that the function returns to
	SP              // the stack pointer
	GP              // belongs to the linker
	TP              // belongs to the threads of the system
	T0
	T1
	T2
	S0 // the frame of the function
	S1
	A0
	A1
	A2
	A3
	A4
	A5
	A6
	A7
	S2
	S3
	S4
	S5
	S6
	S7
	S8
	S9
	S10
	S11
	T3
	T4
	T5
	T6
)

// regNames has the names of the registers, by number. fp is a second name of s0.
var regNames = strings.Fields("zero ra sp gp tp t0 t1 t2 s0 s1 a0 a1 a2 a3 a4 a5 a6 a7 s2 s3 s4 s5 s6 s7 s8 s9 s10 s11 t3 t4 t5 t6")

// String returns the name of the register.
func (r Reg) String() string {
	if int(r) < len(regNames) {
		return regNames[r]
	}
	return "Reg(" + strconv.Itoa(int(r)) + ")"
}

// FReg is one of the 32 registers for floats, by its number.
type FReg uint8

// The registers for floats, with the names of the calling convention.
const (
	FT0 FReg = iota
	FT1
	FT2
	FT3
	FT4
	FT5
	FT6
	FT7
	FS0
	FS1
	FA0
	FA1
	FA2
	FA3
	FA4
	FA5
	FA6
	FA7
	FS2
	FS3
	FS4
	FS5
	FS6
	FS7
	FS8
	FS9
	FS10
	FS11
	FT8
	FT9
	FT10
	FT11
)

// fregNames has the names of the registers for floats, by number.
var fregNames = strings.Fields("ft0 ft1 ft2 ft3 ft4 ft5 ft6 ft7 fs0 fs1 fa0 fa1 fa2 fa3 fa4 fa5 fa6 fa7 fs2 fs3 fs4 fs5 fs6 fs7 fs8 fs9 fs10 fs11 ft8 ft9 ft10 ft11")

// String returns the name of the register.
func (r FReg) String() string {
	if int(r) < len(fregNames) {
		return fregNames[r]
	}
	return "FReg(" + strconv.Itoa(int(r)) + ")"
}

// Rounding says how an operation on floats rounds a result that it cannot give
// exactly.
type Rounding uint8

// The ways to round. DYN takes the one that the processor is set to, which is RNE
// in every program of Varemara.
const (
	RNE Rounding = 0 // to the nearest, and to the even one of two
	RTZ Rounding = 1 // towards zero
	RDN Rounding = 2 // down
	RUP Rounding = 3 // up
	RMM Rounding = 4 // to the nearest, and away from zero of two
	DYN Rounding = 7
)

// roundings has the ways to round by their names.
var roundings = map[string]Rounding{"rne": RNE, "rtz": RTZ, "rdn": RDN, "rup": RUP, "rmm": RMM, "dyn": DYN}

// String returns the name of the way to round.
func (r Rounding) String() string {
	for name, x := range roundings {
		if x == r {
			return name
		}
	}
	return "Rounding(" + strconv.Itoa(int(r)) + ")"
}

// Access is a set of what a fence orders: reads and writes of memory, and of
// devices.
type Access uint8

// The kinds of access.
const (
	Writes  Access = 1 << iota // of memory
	Reads                      // of memory
	Outputs                    // to devices
	Inputs                     // from devices
)

// String returns the letters of the set, in the order in which they are written.
func (a Access) String() string {
	if a == 0 || a > 15 {
		return "Access(" + strconv.Itoa(int(a)) + ")"
	}
	var s []byte
	for i, letter := range []byte("iorw") {
		if a&(Inputs>>i) != 0 {
			s = append(s, letter)
		}
	}
	return string(s)
}

// NoSym is the value of Mem.Sym for an address that names no symbol.
const NoSym int32 = -1

// Mem is an address in memory: Base and Disp, a number of 12 bits with a sign. When
// Sym is not negative it is the memory Disp bytes behind that symbol, and Base is
// not used. MemB and MemSym make the forms; a literal must set NoSym itself.
type Mem struct {
	Base Reg
	Disp int64
	Sym  int32
}

// MemB is the memory at base + disp.
func MemB(base Reg, disp int64) Mem { return Mem{Base: base, Disp: disp, Sym: NoSym} }

// MemSym is the memory disp bytes behind the symbol sym.
func MemSym(sym int32, disp int64) Mem { return Mem{Disp: disp, Sym: sym} }

// String returns the operand as the assembler of SPEC §14.3 reads it, with sym<n>
// for the symbol n.
func (m Mem) String() string {
	if m.Sym >= 0 {
		return "[rel " + Sym{m.Sym, m.Disp}.String() + "]"
	}
	return "[" + m.Base.String() + added(m.Disp) + "]"
}

// added returns a number that is added to what stands before it, or nothing for 0.
func added(n int64) string {
	switch {
	case n == 0:
		return ""
	case n < 0:
		return " - " + strings.TrimPrefix(strconv.FormatInt(n, 10), "-")
	}
	return " + " + strconv.FormatInt(n, 10)
}

// Operand is an operand of Encode: a Reg, an FReg, an Imm, a Rounding, an Access, a
// Mem, a Label or a Sym.
type Operand interface {
	// String returns the operand as the assembler reads it.
	String() string
}

// Imm is a number in an instruction.
type Imm int64

// Sym is the address Disp bytes behind the symbol with that number: the target of a
// call, and what la gives.
type Sym struct {
	Num  int32
	Disp int64
}

// String returns the number in base 10.
func (i Imm) String() string { return strconv.FormatInt(int64(i), 10) }

// String returns sym<n> with the distance.
func (s Sym) String() string { return "sym" + strconv.Itoa(int(s.Num)) + added(s.Disp) }

// String returns label<n>.
func (l Label) String() string { return "label" + strconv.Itoa(int(l)) }

// registers has every register by its name.
var registers = func() map[string]Operand {
	m := map[string]Operand{"fp": S0}
	for i, name := range regNames {
		m[name] = Reg(i)
	}
	for i, name := range fregNames {
		m[name] = FReg(i)
	}
	return m
}()

// LookupReg returns the register with the name, as an operand.
func LookupReg(name string) (Operand, bool) {
	r, ok := registers[name]
	return r, ok
}

// LookupWord returns what a word that is no register stands for as an operand of
// the instruction: behind a fence the letters of an Access, and in an operation on
// floats a Rounding. Elsewhere the word is a name like any other.
func LookupWord(mnemonic, word string) (Operand, bool) {
	switch {
	case mnemonic == "fence":
		for a := Access(1); a <= 15; a++ {
			if a.String() == word {
				return a, true
			}
		}
	case strings.HasPrefix(mnemonic, "f"):
		r, ok := roundings[word]
		return r, ok
	}
	return nil, false
}
