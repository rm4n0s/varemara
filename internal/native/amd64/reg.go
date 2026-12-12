package amd64

import (
	"strconv"
	"strings"
)

// Width is the size of an operand in bytes.
type Width uint8

// The widths of the integer registers. The scalar float instructions take
// W32 for a float32 (ss) and W64 for a float64 (sd).
const (
	W8  Width = 1
	W16 Width = 2
	W32 Width = 4
	W64 Width = 8
)

// The widths of a vector in memory. Only a Ptr has them.
const (
	W128 Width = 16
	W256 Width = 32
)

// valid reports whether w is the width of an integer register.
func (w Width) valid() bool { return w == W8 || w == W16 || w == W32 || w == W64 }

// word returns the word that stands before a memory operand of this width.
func (w Width) word() string {
	switch w {
	case W8:
		return "byte"
	case W16:
		return "word"
	case W32:
		return "dword"
	case W64:
		return "qword"
	case W128:
		return "xmmword"
	case W256:
		return "ymmword"
	}
	return "Width(" + strconv.Itoa(int(w)) + ")"
}

// Reg is one of the sixteen integer registers. Its value is the number that
// the processor gives it. How much of the register an instruction uses is
// an argument of the instruction and not part of the register.
type Reg uint8

// The integer registers.
const (
	RAX Reg = iota
	RCX
	RDX
	RBX
	RSP
	RBP
	RSI
	RDI
	R8
	R9
	R10
	R11
	R12
	R13
	R14
	R15

	// NoReg stands for no register in a Mem.
	NoReg Reg = 0xff
)

// XReg is one of the sixteen registers xmm0 to xmm15.
type XReg uint8

// The registers for floats and for vectors of 128 bits.
const (
	X0 XReg = iota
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
)

// YReg is one of the sixteen registers ymm0 to ymm15 as an operand of Encode.
// The xmm register with the same number is its lower half, and the methods
// that write one instruction take an XReg and a VecLen instead.
type YReg uint8

// CReg is a control register: cr0, cr2, cr3 or cr4.
type CReg uint8

// The control registers.
const (
	CR0 CReg = 0
	CR2 CReg = 2
	CR3 CReg = 3
	CR4 CReg = 4
)

// SReg is a register for a segment: es, cs, ss, ds, fs or gs. Its value is the
// number that the processor gives it.
type SReg uint8

// The segment registers.
const (
	ES SReg = iota
	CS
	SS
	DS
	FS
	GS
)

// HighReg is one of the registers ah, ch, dh and bh. No instruction of this
// package takes one; the type exists so that Encode can say so.
type HighReg uint8

// The names of the integer registers, by number, for each width.
var (
	names64 = [16]string{"rax", "rcx", "rdx", "rbx", "rsp", "rbp", "rsi", "rdi", "r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15"}
	names32 = [16]string{"eax", "ecx", "edx", "ebx", "esp", "ebp", "esi", "edi", "r8d", "r9d", "r10d", "r11d", "r12d", "r13d", "r14d", "r15d"}
	names16 = [16]string{"ax", "cx", "dx", "bx", "sp", "bp", "si", "di", "r8w", "r9w", "r10w", "r11w", "r12w", "r13w", "r14w", "r15w"}
	names8  = [16]string{"al", "cl", "dl", "bl", "spl", "bpl", "sil", "dil", "r8b", "r9b", "r10b", "r11b", "r12b", "r13b", "r14b", "r15b"}
	segs    = [6]string{"es", "cs", "ss", "ds", "fs", "gs"}
	high8   = [4]string{"ah", "ch", "dh", "bh"}
)

// Name returns the name of the part of the register that has the width w:
// rax, eax, ax and al.
func (r Reg) Name(w Width) string {
	if r < 16 {
		switch w {
		case W8:
			return names8[r]
		case W16:
			return names16[r]
		case W32:
			return names32[r]
		case W64:
			return names64[r]
		}
	}
	return "Reg(" + strconv.Itoa(int(r)) + ")"
}

// String returns the name of the 64-bit register.
func (r Reg) String() string { return r.Name(W64) }

// String returns the name of the register.
func (x XReg) String() string { return "xmm" + strconv.Itoa(int(x)) }

// String returns the name of the register.
func (y YReg) String() string { return "ymm" + strconv.Itoa(int(y)) }

// String returns the name of the register.
func (c CReg) String() string { return "cr" + strconv.Itoa(int(c)) }

// String returns the name of the register.
func (s SReg) String() string {
	if int(s) < len(segs) {
		return segs[s]
	}
	return "SReg(" + strconv.Itoa(int(s)) + ")"
}

// String returns the name of the register.
func (h HighReg) String() string { return high8[h&3] }

// registers holds every register but those of 256 bits by its name, as an
// operand of Encode.
var registers = registerTable()

// registerTable builds registers.
func registerTable() map[string]Operand {
	m := map[string]Operand{"cr0": CR0, "cr2": CR2, "cr3": CR3, "cr4": CR4}
	for r := RAX; r <= R15; r++ {
		for _, w := range [4]Width{W8, W16, W32, W64} {
			m[r.Name(w)] = GP{r, w}
		}
		x := XReg(r)
		m[x.String()] = x
	}
	for s := range segs {
		m[segs[s]] = SReg(s)
	}
	for h := range high8 {
		m[high8[h]] = HighReg(h)
	}
	return m
}

// LookupReg returns the register with the given name as an operand of
// Encode: a GP, an XReg, a YReg, a CReg, an SReg or a HighReg. It reports false
// for a name that is no register.
func LookupReg(name string) (Operand, bool) {
	if n, ok := strings.CutPrefix(name, "ymm"); ok {
		switch {
		case len(n) == 1 && '0' <= n[0] && n[0] <= '9':
			return YReg(n[0] - '0'), true
		case len(n) == 2 && n[0] == '1' && '0' <= n[1] && n[1] <= '5':
			return YReg(10 + n[1] - '0'), true
		}
		return nil, false
	}
	r, ok := registers[name]
	return r, ok
}
