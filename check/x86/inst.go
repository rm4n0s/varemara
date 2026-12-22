// Package x86 decodes the instructions that the native backend writes in the
// checked mode, and says what each of them does (SPEC §22.5). It has those of
// docs/qualification/SHAPES-native.md and no others, and was written without
// the compiler's own assembler.
package x86

import (
	"strconv"
	"strings"
)

// Reg is a register for integers, by its number in an instruction.
type Reg uint8

// The registers.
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
)

// Name is the name of the lowest bytes of the register, 1, 2, 4 or 8 of them.
func (r Reg) Name(size int) string {
	if r >= R8 {
		return "r" + strconv.Itoa(int(r)) + map[int]string{1: "b", 2: "w", 4: "d", 8: ""}[size]
	}
	if size == 1 && r >= RSP {
		return []string{"spl", "bpl", "sil", "dil"}[r-RSP]
	}
	name := []string{"ax", "cx", "dx", "bx", "sp", "bp", "si", "di"}[r]
	switch size {
	case 1:
		return name[:1] + "l"
	case 2:
		return name
	case 4:
		return "e" + name
	default:
		return "r" + name
	}
}

// Cond is a condition, by its number in an instruction.
type Cond uint8

// The conditions that the shapes have; the numbers between them are others.
const (
	B  Cond = 2
	AE Cond = 3
	E  Cond = 4
	NE Cond = 5
	BE Cond = 6
	A  Cond = 7
	S  Cond = 8
	P  Cond = 10
	NP Cond = 11
	L  Cond = 12
	GE Cond = 13
	LE Cond = 14
	G  Cond = 15
)

// String is the condition as an instruction writes it.
func (c Cond) String() string {
	return []string{"o", "no", "b", "ae", "e", "ne", "be", "a", "s", "ns", "p", "np", "l", "ge", "le", "g"}[c&15]
}

// Op is what an instruction does.
type Op uint8

// The instructions.
const (
	Mov Op = iota
	Movzx
	Movsx
	Movsxd
	Lea
	Push
	Pop
	Add
	Or
	Sbb
	And
	Sub
	Xor
	Cmp
	Test
	Neg
	Not
	Mul
	Imul
	Div
	Idiv
	Cqo
	Shl
	Shr
	Sar
	Bsf
	Bsr
	Cmov
	Set
	Jcc
	Jmp
	Call
	Leave
	Ret
	Ud2
	RepMovsb
	RepStosb
	Xchg
	LockXadd
	LockCmpxchg
	Movq
	Movd
	Movsd
	Addsd
	Subsd
	Mulsd
	Divsd
	Sqrtsd
	Addss
	Subss
	Mulss
	Divss
	Ucomisd
	Ucomiss
	Cvtss2sd
	Cvtsd2ss
	Cvtsi2sd
	Cvtsi2ss
	Cvttsd2si
	numOps
)

// mnemonics are the names of the instructions, in their order.
func mnemonics() []string {
	return []string{"mov", "movzx", "movsx", "movsxd", "lea", "push", "pop", "add", "or", "sbb", "and", "sub", "xor", "cmp", "test",
		"neg", "not", "mul", "imul", "div", "idiv", "cqo", "shl", "shr", "sar", "bsf", "bsr", "cmov", "set", "j", "jmp", "call",
		"leave", "ret", "ud2", "rep movsb", "rep stosb", "xchg", "lock xadd", "lock cmpxchg", "movq", "movd", "movsd",
		"addsd", "subsd", "mulsd", "divsd", "sqrtsd", "addss", "subss", "mulss", "divss", "ucomisd", "ucomiss",
		"cvtss2sd", "cvtsd2ss", "cvtsi2sd", "cvtsi2ss", "cvttsd2si"}
}

// String is the name of the instruction, without a condition.
func (o Op) String() string { return mnemonics()[o] }

// ArgKind says what an operand is.
type ArgKind uint8

// The kinds of operands.
const (
	None ArgKind = iota
	Register
	XMM
	Memory
	Immediate
	Code // an address in the code, of a jump or a call
)

// Arg is an operand.
type Arg struct {
	Kind ArgKind
	Size int   // how many bytes of it are used
	Reg  Reg   // the number of the register, also of one for floats
	Rel  bool  // of Memory: at an address that the instruction has, and not at a register
	Imm  int64 // the number; the distance from the register; with Rel and of Code the address itself
}

// String is the operand in the syntax of the shapes document.
func (a Arg) String() string {
	switch a.Kind {
	case Register:
		return a.Reg.Name(a.Size)
	case XMM:
		return "xmm" + strconv.Itoa(int(a.Reg))
	case Immediate:
		return strconv.FormatInt(a.Imm, 10)
	case Code:
		return "0x" + strconv.FormatUint(uint64(a.Imm), 16)
	case Memory:
		size := map[int]string{0: "", 1: "byte ", 2: "word ", 4: "dword ", 8: "qword "}[a.Size]
		switch {
		case a.Rel:
			return size + "[rel 0x" + strconv.FormatUint(uint64(a.Imm), 16) + "]"
		case a.Imm < 0:
			return size + "[" + a.Reg.Name(8) + " - " + strconv.FormatUint(uint64(-a.Imm), 10) + "]"
		case a.Imm > 0:
			return size + "[" + a.Reg.Name(8) + " + " + strconv.FormatInt(a.Imm, 10) + "]"
		default:
			return size + "[" + a.Reg.Name(8) + "]"
		}
	}
	return ""
}

// Inst is an instruction.
type Inst struct {
	Op   Op
	Cond Cond // of Cmov, Set and Jcc
	Addr uint64
	Len  int
	Args []Arg

	// ImmAt and ImmLen are where the number or the distance that a linker may
	// fill in stands in the bytes of the instruction; ImmLen is 0 when it has
	// none.
	ImmAt, ImmLen int
	// RegsAt is where the byte stands that names two operands, or 0.
	RegsAt int
}

// Next is the address behind the instruction.
func (i *Inst) Next() uint64 { return i.Addr + uint64(i.Len) }

// String is the instruction in the syntax of the shapes document.
func (i *Inst) String() string {
	name := i.Op.String()
	if i.Op == Cmov || i.Op == Set || i.Op == Jcc {
		name += i.Cond.String()
	}
	args := make([]string, len(i.Args))
	for n, a := range i.Args {
		args[n] = a.String()
	}
	if len(args) == 0 {
		return name
	}
	return name + " " + strings.Join(args, ", ")
}
