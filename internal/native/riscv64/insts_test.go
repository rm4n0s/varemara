package riscv64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// A typedCall is a call of a method that writes one instruction, or two with a
// symbol, with the instruction as Encode takes it.
type typedCall struct {
	method string
	call   func(b *Buf)
	want   ins
}

// typedCalls has every method of insts.go, with each width and each choice in it.
func typedCalls() []typedCall {
	var list []typedCall
	add := func(method string, call func(b *Buf), name string, ops ...Operand) {
		list = append(list, typedCall{method, call, in(name, ops...)})
	}
	for name, op := range map[string]Op3{
		"add": ADD, "sub": SUB, "sll": SLL, "slt": SLT, "sltu": SLTU, "xor": XOR, "srl": SRL, "sra": SRA, "or": OR, "and": AND,
		"mul": MUL, "mulhu": MULHU, "div": DIV, "divu": DIVU, "rem": REM, "remu": REMU,
		"addw": ADDW, "subw": SUBW, "mulw": MULW, "divw": DIVW, "divuw": DIVUW, "remw": REMW, "remuw": REMUW,
	} {
		add("RRR", func(b *Buf) { b.RRR(op, A1, T6, S5) }, name, A1, T6, S5)
	}
	for name, op := range map[string]OpI{"addi": ADDI, "slti": SLTI, "sltiu": SLTIU, "xori": XORI, "ori": ORI, "andi": ANDI, "addiw": ADDIW} {
		for _, v := range []int64{0, 2047, -2048, -1} {
			add("RRI", func(b *Buf) { b.RRI(op, A1, T6, v) }, name, A1, T6, Imm(v))
		}
	}
	for name, op := range map[string]OpI{"slli": SLLI, "srli": SRLI, "srai": SRAI, "slliw": SLLIW, "srliw": SRLIW, "sraiw": SRAIW} {
		for _, v := range []int64{0, 1, 31} {
			add("RRI", func(b *Buf) { b.RRI(op, A1, T6, v) }, name, A1, T6, Imm(v))
		}
	}
	add("RRI", func(b *Buf) { b.RRI(SRAI, A1, T6, 63) }, "srai", A1, T6, Imm(63))
	add("MovR", func(b *Buf) { b.MovR(A1, T6) }, "mv", A1, T6)
	add("Lui", func(b *Buf) { b.Lui(A1, 0xfffff) }, "lui", A1, Imm(0xfffff))
	add("CallSym", func(b *Buf) { b.CallSym(7) }, "call", Sym{7, 0})
	add("JumpSym", func(b *Buf) { b.JumpSym(7) }, "tail", Sym{7, 0})
	add("CallR", func(b *Buf) { b.CallR(T3) }, "jalr", T3)
	add("Ret", func(b *Buf) { b.Ret() }, "ret")
	add("Unimp", func(b *Buf) { b.Unimp() }, "unimp")
	add("Nop", func(b *Buf) { b.Nop() }, "nop")
	add("AddrSym", func(b *Buf) { b.AddrSym(T6, 7, -8) }, "la", T6, Sym{7, -8})

	for _, d := range []int64{0, 5, 2047, -2048, -1} {
		for name, w := range map[string]Width{"b": W8, "h": W16, "w": W32, "d": W64} {
			for _, signed := range []bool{true, false} {
				load := "l" + name
				if !signed && w != W64 {
					load += "u"
				}
				add("Load", func(b *Buf) { b.Load(w, signed, A1, T6, d) }, load, A1, MemB(T6, d))
				add("LoadSym", func(b *Buf) { b.LoadSym(w, signed, T6, 7, d) }, load, T6, MemSym(7, d))
			}
			add("Store", func(b *Buf) { b.Store(w, A1, T6, d) }, "s"+name, A1, MemB(T6, d))
			add("StoreSym", func(b *Buf) { b.StoreSym(w, A1, 7, d, T6) }, "s"+name, A1, MemSym(7, d), T6)
			if w < W32 {
				continue
			}
			add("FLoad", func(b *Buf) { b.FLoad(w, FA1, T6, d) }, "fl"+name, FA1, MemB(T6, d))
			add("FLoadSym", func(b *Buf) { b.FLoadSym(w, FA1, 7, d, T6) }, "fl"+name, FA1, MemSym(7, d), T6)
			add("FStore", func(b *Buf) { b.FStore(w, FA1, T6, d) }, "fs"+name, FA1, MemB(T6, d))
			add("FStoreSym", func(b *Buf) { b.FStoreSym(w, FA1, 7, d, T6) }, "fs"+name, FA1, MemSym(7, d), T6)
		}
	}
	for suffix, w := range map[string]Width{".w": W32, ".d": W64} {
		for name, op := range map[string]AtomicOp{"amoswap": SWAP, "amoadd": AADD, "amoand": AAND, "amoor": AOR} {
			add("Amo", func(b *Buf) { b.Amo(op, w, A1, T6, S5) }, name+suffix+".aqrl", A1, T6, MemB(S5, 0))
		}
		add("Lr", func(b *Buf) { b.Lr(w, A1, S5) }, "lr"+suffix+".aqrl", A1, MemB(S5, 0))
		add("Sc", func(b *Buf) { b.Sc(w, A1, T6, S5) }, "sc"+suffix+".rl", A1, T6, MemB(S5, 0))
	}
	add("Fence", func(b *Buf) { b.Fence(Reads, Reads|Writes) }, "fence", Reads, Reads|Writes)

	for suffix, w := range map[string]Width{".s": W32, ".d": W64} {
		for name, op := range map[string]FOp{"fadd": FADD, "fsub": FSUB, "fmul": FMUL, "fdiv": FDIV} {
			add("FRRR", func(b *Buf) { b.FRRR(op, w, FA1, FT11, FS5) }, name+suffix, FA1, FT11, FS5)
		}
		for name, op := range map[string]FOp{"fsqrt": FSQRT, "fmv": FMV, "fneg": FNEG} {
			add("FRR", func(b *Buf) { b.FRR(op, w, FA1, FT11) }, name+suffix, FA1, FT11)
		}
		for name, op := range map[string]FOp{"feq": FEQ, "flt": FLT, "fle": FLE} {
			add("FCompare", func(b *Buf) { b.FCompare(op, w, T6, FA1, FS5) }, name+suffix, T6, FA1, FS5)
		}
		for name, from := range map[string]struct {
			w      Width
			signed bool
		}{"w": {W32, true}, "wu": {W32, false}, "l": {W64, true}, "lu": {W64, false}} {
			add("FToInt", func(b *Buf) { b.FToInt(from.w, from.signed, w, T6, FA1) }, "fcvt."+name+suffix, T6, FA1, RTZ)
			add("IntToF", func(b *Buf) { b.IntToF(w, FA1, from.w, from.signed, T6) }, "fcvt"+suffix+"."+name, FA1, T6)
		}
	}
	add("FMovFrom", func(b *Buf) { b.FMovFrom(W32, FA1, T6) }, "fmv.w.x", FA1, T6)
	add("FMovFrom", func(b *Buf) { b.FMovFrom(W64, FA1, T6) }, "fmv.d.x", FA1, T6)
	add("FMovTo", func(b *Buf) { b.FMovTo(W32, T6, FA1) }, "fmv.x.w", T6, FA1)
	add("FMovTo", func(b *Buf) { b.FMovTo(W64, T6, FA1) }, "fmv.x.d", T6, FA1)
	add("FCvt", func(b *Buf) { b.FCvt(W32, FA1, FT11) }, "fcvt.s.d", FA1, FT11)
	add("FCvt", func(b *Buf) { b.FCvt(W64, FA1, FT11) }, "fcvt.d.s", FA1, FT11)
	return list
}

// TestTypedMethods compares every method with Encode, whose bits are those of
// llvm-mc.
func TestTypedMethods(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range typedCalls() {
		covered[c.method] = true
		// The bytes before the instruction show that it changes no others.
		b := Buf{Code: []byte{1, 2, 3, 4}}
		c.call(&b)
		code, fixups := c.want.encode(t)
		for i := range fixups {
			fixups[i].Offset += 4
		}
		if got := words(b.Code[4:]); !slices.Equal(got, code) || !slices.Equal(b.Fixups, fixups) {
			t.Errorf("%s: got %08x %v, want %s: %08x %v", c.method, got, b.Fixups, c.want, code, fixups)
		}
	}
	src, err := os.ReadFile("insts.go")
	if err != nil {
		t.Fatal(err)
	}
	others := []string{"Branch", "J", "JFar", "MovI", "Mov32", "Patch32"} // TestLabels, TestMovI and TestMov32 have them
	for _, m := range regexp.MustCompile(`(?m)^func \(b \*Buf\) ([A-Z]\w*)\(`).FindAllSubmatch(src, -1) {
		if name := string(m[1]); !covered[name] && !slices.Contains(others, name) {
			t.Errorf("no test calls %s", name)
		}
	}
}

// TestMovI checks what each sequence leaves in the register and how many
// instructions it has.
func TestMovI(t *testing.T) {
	tests := map[int64]int{
		0: 1, 1: 1, -1: 1, 2047: 1, 2048: 2, -2048: 1, -2049: 2, 0x1000: 1, 0x1001: 2, 0x12345000: 1, 0x12345678: 2,
		math.MaxInt32: 2, math.MinInt32: 1, 0x7ffff800: 2, 0x80000000: 2, 0xffffffff: 2, 0xfffff000: 3, 0x1_0000_0000: 2,
		math.MaxInt64: 2, math.MinInt64: 2, 0x7fff_ffff_ffff_f7ff: 3, 0xffff_ffff_ffff: 2, 0x1234_5000_0000: 2, 0x1234_5000_0001: 3,
		0x1234_5678_9abc: 6, 0x1234_5678_9abc_def0: 8, -0x1234_5678_9abc_def0: 8, 0x5555_5555_5555_5555: 8,
		0x5_5555_0000_0000: 2,
	}
	check := func(v int64, want int) {
		t.Helper()
		var b Buf
		b.MovI(S3, v)
		if got := number64(t, words(b.Code), S3); got != v || want != 0 && b.Len() != 4*want || b.Len() > 32 {
			t.Errorf("%#x: %08x makes %#x in %d instructions, want %d", v, words(b.Code), got, b.Len()/4, want)
		}
	}
	for v, want := range tests {
		check(v, want)
	}
	for _, v := range limits {
		check(v, 0)
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		check(int64(r.Uint64()>>r.IntN(64)), 0)
		check(int64(r.Uint64()<<r.IntN(64)), 0)
	}
}

// TestMov32 checks the move whose number is known later.
func TestMov32(t *testing.T) {
	for _, v := range []uint32{0, 1, 2047, 2048, 4095, 4096, 0x12345678, 0x12345fff, 1<<31 - 1<<11 - 1} {
		var b Buf
		b.Nop()
		at := b.Mov32(S3, 0x7ffff7ff)
		if got := number64(t, words(b.Code[4:]), S3); got != 0x7ffff7ff {
			t.Errorf("%x makes %#x before the change, want 0x7ffff7ff", b.Code, got)
		}
		b.Patch32(at, v)
		if got := number64(t, words(b.Code[4:]), S3); at != 4 || b.Len() != 12 || got != int64(v) {
			t.Errorf("%x at %d makes %#x, want %#x", b.Code, at, got, v)
		}
	}
}

// TestSmall checks the limits of the numbers in an instruction.
func TestSmall(t *testing.T) {
	for v, want := range map[int64]bool{0: true, 2047: true, 2048: false, -2048: true, -2049: false, math.MinInt64: false, 1 << 32: false} {
		if Small(v) != want {
			t.Errorf("%d is small: %v", v, !want)
		}
	}
}

// distanceOf reads the distance of a jump back from its bits, as the processor puts
// them together.
func distanceOf(op uint32) int64 {
	bit := func(from, n, to uint) int64 { return int64(op>>from&(1<<n-1)) << to }
	if op&opcodeMask == opcodeBranch {
		return (bit(8, 4, 1) | bit(25, 6, 5) | bit(7, 1, 11) | bit(31, 1, 12)) << 51 >> 51
	}
	return (bit(21, 10, 1) | bit(20, 1, 11) | bit(12, 8, 12) | bit(31, 1, 20)) << 43 >> 43
}

// TestLabels checks the distances at the limits of each kind of jump, forwards and
// backwards, and that one more is too far.
func TestLabels(t *testing.T) {
	kinds := []struct {
		name string
		bits uint
		call func(b *Buf, l Label)
		op   uint32
	}{
		{"Branch", 13, func(b *Buf, l Label) { b.Branch(LTU, A1, A2, l) }, 0x00c5e063},
		{"J", 21, func(b *Buf, l Label) { b.J(l) }, 0x6f},
		{"JFar", 0, func(b *Buf, l Label) { b.JFar(T1, l) }, 0x317},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			check := func(b *Buf, at int, d int64, ok bool) {
				t.Helper()
				err := b.FinishLabels()
				if !ok {
					appErr, is := errors.FromError(err)
					if !is || !appErr.HasRoute("Buf.FinishLabels.LabelTooFar") {
						t.Errorf("a distance of %d: %v", d, err)
					}
					if err := b.FinishLabels(); err != nil {
						t.Errorf("the mistake stays: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				op := binary.LittleEndian.Uint32(b.Code[at:])
				if k.bits == 0 {
					next := binary.LittleEndian.Uint32(b.Code[at+4:])
					if got := int64(int32(op&^0xfff)) + int64(int32(next))>>20; got != d || op&0xfff != k.op || next&(1<<20-1) != 0x30067 {
						t.Errorf("a distance of %d: got %08x %08x, which is %d", d, op, next, got)
					}
					return
				}
				var none uint32 = 0xfe000f80 // the bits of the distance
				if k.name == "J" {
					none = 0xfffff000
				}
				if got := distanceOf(op); got != d || op&^none != k.op {
					t.Errorf("a distance of %d: got %08x, which is %d", d, op, got)
				}
			}
			most := 1 << 18 // for JFar any distance that is quick to write
			if k.bits > 0 {
				most = 1<<(k.bits-1)/4 - 1
			}
			size := 1
			if k.bits == 0 {
				size = 2
			}
			for _, n := range []int{0, 1, 2, 511, 512, most, most + 1} {
				if n >= size {
					var b Buf
					l := b.NewLabel()
					k.call(&b, l)
					b.Code = append(b.Code, make([]byte, 4*(n-size))...)
					b.Bind(l)
					check(&b, 0, int64(4*n), n <= most || k.bits == 0)
				}
				var b Buf
				l := b.NewLabel()
				b.Bind(l)
				b.Code = append(b.Code, make([]byte, 4*(n+1))...)
				at := b.Len()
				k.call(&b, l)
				check(&b, at, int64(-4*n-4), n <= most || k.bits == 0)
			}
		})
	}

	// Several jumps wait for several labels.
	var b Buf
	one, two := b.NewLabel(), b.NewLabel()
	b.J(one)
	b.J(two)
	b.Branch(EQ, A1, Zero, one)
	b.Bind(two)
	b.J(two)
	b.Bind(one)
	b.J(one)
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int64{16, 8, 8, 0, 0} {
		if got := distanceOf(binary.LittleEndian.Uint32(b.Code[4*i:])); got != want {
			t.Errorf("jump %d: got %d, want %d", i, got, want)
		}
	}

	// A jump does not reach data between the instructions.
	for n := 1; n < 4; n++ {
		l := b.NewLabel()
		b.J(l)
		b.Code = append(b.Code, make([]byte, n)...)
		b.Bind(l)
		if err := b.FinishLabels(); err == nil {
			t.Errorf("a jump goes %d bytes behind an instruction", n)
		}
	}
}

// TestCond checks that the opposite of each condition is the instruction of that
// name.
func TestCond(t *testing.T) {
	for c, want := range map[Cond]string{EQ: "bne", NE: "beq", LT: "bge", GE: "blt", LTU: "bgeu", GEU: "bltu"} {
		if got := uint32(c.Not()); got != instructions[want][0].op {
			t.Errorf("the opposite of %#x is %#x, want %s", uint32(c), got, want)
		}
	}
}

// TestOperandNames: how operands are written, and that a register, a way to round and a set of
// accesses that the processor does not have are written with their numbers.
func TestOperandNames(t *testing.T) {
	for o, want := range map[fmt.Stringer]string{
		RTZ: "rtz", DYN: "dyn", Rounding(5): "Rounding(5)",
		Reads | Writes: "rw", Inputs | Outputs | Reads | Writes: "iorw", Access(0): "Access(0)", Access(16): "Access(16)",
		T6: "t6", Reg(32): "Reg(32)", Reg(33): "Reg(33)", FT11: "ft11", FReg(32): "FReg(32)", FReg(33): "FReg(33)", Label(3): "label3",
		MemSym(0, 8): "[rel sym0 + 8]", MemSym(2, 0): "[rel sym2]", MemB(A1, -8): "[a1 - 8]", MemB(A1, 0): "[a1]",
	} {
		if got := o.String(); got != want {
			t.Errorf("%#v is called %s, want %s", o, got, want)
		}
	}
}

// TestKindNames: what a message calls an operand that has no place in an instruction.
func TestKindNames(t *testing.T) {
	for _, tt := range []struct {
		o    Operand
		want string
	}{
		{A1, "register a1"}, {FA1, "register for floats"}, {Imm(4), "number 4"}, {MemB(A1, 8), "memory"},
		{MemSym(0, 8), "memory at a name"}, {MemSym(3, 0), "memory at a name"}, {RTZ, "way to round"},
		{Reads, "set of accesses"}, {Sym{1, 0}, "name"}, {Label(1), "name"},
	} {
		if got := kindName(tt.o); got != tt.want {
			t.Errorf("%v is called %q, want %q", tt.o, got, tt.want)
		}
	}
}

// TestErrors checks what Encode says of operands that an instruction does not
// take, and which of them it blames.
// covers front: VR-3397
func TestErrors(t *testing.T) {
	var b Buf
	tests := []struct {
		in      ins
		operand int
		text    string
	}{
		{in("add", A1, A2), -1, "an operand is missing"},
		{in("add", A1), -1, "missing"},
		{in("add", A1, A2, A3, Imm(1)), 3, "one operand more"},
		{in("ret", A1), 0, "one operand more"},
		{in("add", A1, A2, Imm(1)), 2, "an integer register is expected"},
		{in("add", A1, FA2, A3), 1, "an integer register is expected"},
		{in("add", Reg(32), A2, A3), 0, "no such register"},
		{in("addi", A1, A2, Imm(2048)), 2, "from -2048 to 2047"},
		{in("addi", A1, A2, Imm(-2049)), 2, "from -2048 to 2047"},
		{in("addi", A1, A2, A3), 2, "a number is expected"},
		{in("slli", A1, A2, Imm(64)), 2, "by 0 to 63 bits"},
		{in("slli", A1, A2, Imm(-1)), 2, "by 0 to 63 bits"},
		{in("srliw", A1, A2, Imm(32)), 2, "by 0 to 31 bits"},
		{in("lui", A1, Imm(1<<20)), 1, "from 0 to 1048575"},
		{in("lui", A1, Imm(-1)), 1, "from 0 to 1048575"},
		{in("li", A1, A2), 1, "a number is expected"},
		{in("la", A1, Imm(1)), 1, "a name is expected"},
		{in("la", Zero, Sym{1, 0}), 1, "zero holds none"},
		{in("ld", Zero, MemSym(1, 0)), 1, "zero holds none"},
		{in("ld", A1, MemB(A2, 2048)), 1, "the distance is from -2048 to 2047"},
		{in("ld", A1, MemB(Reg(33), 0)), 1, "no such register"},
		{in("ld", A1, A2), 1, "takes no register a2 here"},
		{in("ld", FA1, MemB(A2, 0)), 0, "takes no register for floats here"},
		{in("ld", A1, MemSym(0, 4), A2), 2, "one operand more"},
		{in("jal", Reg(40), Sym{0, 0}), 0, "no such register"},
		{in("jalr", A1, FA1), 1, "takes no register for floats here"},
		{in("amoadd.w", A1, A2, MemSym(0, 0)), 2, "a register with an address is expected"},
		{in("sd", A1, MemB(A2, -2049)), 1, "the distance is from -2048 to 2047"},
		{in("sd", A1, MemSym(1, 0)), -1, "an operand is missing"},
		{in("sd", A1, MemSym(1, 0), A1), 2, "name another one"},
		{in("sd", A1, MemSym(1, 0), Zero), 2, "zero holds none"},
		{in("sd", A1, MemB(A2, 0), A3), 2, "one operand more"},
		{in("fld", FA1, MemSym(1, 0)), -1, "an operand is missing"},
		{in("fld", FReg(32), MemB(A1, 0)), 0, "no such register"},
		{in("lr.d", A1, MemB(A2, 8)), 1, "a register alone"},
		{in("lr.d", A1, MemSym(1, 0)), 1, "a register with an address is expected"},
		{in("amoadd.w", A1, A2, A3), 2, "memory is expected"},
		{in("beq", A1, A2, Sym{1, 0}), 2, "a label of the same section is expected"},
		{in("j", Imm(8)), 0, "a label of the same section is expected"},
		{in("call", Sym{1, 8}), 0, "without a distance"},
		{in("call", Label(1)), 0, "a name is expected"},
		{in("fence", Reads), -1, "an operand is missing"},
		{in("fence", Access(0), Reads), 0, "takes no set of accesses here"},
		{in("fence", Access(16), Reads), 0, "takes no set of accesses here"},
		{in("fadd.d", FA1, FA2, A3), 2, "a register for floats is expected"},
		{in("fadd.d", FA1, FA2, FA3, Rounding(5)), 3, "a way to round is expected"},
		{in("fcvt.d.w", FA1, A2, RTZ), 2, "one operand more"},
		{in("fmv.d", FA1, A2), 1, "a register for floats is expected"},
	}
	b.NewLabel()
	for _, tt := range tests {
		err := b.Encode(tt.in.name, tt.in.ops...)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Errorf("%s: expected *errors.Error, got %T", tt.in, err)
			continue
		}
		if !appErr.HasRoute("Buf.Encode.BadOperand") {
			t.Errorf("%s: unexpected failure path: %s", tt.in, appErr.Route())
		}
		if appErr.Metadata["operand"] != tt.operand || !strings.Contains(appErr.Message, tt.text) {
			t.Errorf("%s: operand %v: %s; want operand %d: %s", tt.in, appErr.Metadata["operand"], appErr.Message, tt.operand, tt.text)
		}
		if b.Len() != 0 || len(b.Fixups) != 0 {
			t.Fatalf("%s: the buffer is not as it was: %x", tt.in, b.Code)
		}
	}
	appErr, ok := errors.FromError(b.Encode("movabs", A1))
	if !ok || !appErr.HasRoute("Buf.Encode.UnknownInstruction") {
		t.Errorf("movabs: got %v", appErr)
	}

	// Labels that have their places, one of them without a jump, are none that is missing.
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	near := b.NewLabel()
	b.Branch(EQ, A0, Zero, near)
	b.Bind(near)
	b.Bind(b.NewLabel())
	b.J(b.NewLabel())
	appErr, ok = errors.FromError(b.FinishLabels())
	if !ok || !appErr.HasRoute("Buf.FinishLabels.UnboundLabel") {
		t.Fatalf("FinishLabels: %v", appErr)
	}
	if appErr.Metadata["label"] != 3 || appErr.Metadata["offset"] != 4 {
		t.Errorf("metadata = %v", appErr.Metadata)
	}
	b.CallSym(1)
	b.Reset()
	if err := b.FinishLabels(); err != nil || b.Len() != 0 || len(b.Fixups) != 0 {
		t.Errorf("after Reset: %v, %d bytes, %d fixups", err, b.Len(), len(b.Fixups))
	}
	if first := b.NewLabel(); first != 1 {
		t.Errorf("the first label after Reset is %d", first)
	}
}

// TestEncodeName: the memory at the first symbol, whose number is 0, is memory at a name.
func TestEncodeName(t *testing.T) {
	var b Buf
	if err := b.Encode("ld", A1, MemSym(0, 8)); err != nil {
		t.Fatal(err)
	}
	if want := []Fixup{{Offset: 0, Kind: PairI, Sym: 0, Addend: 8}}; !slices.Equal(b.Fixups, want) || !slices.Equal(words(b.Code), []uint32{0x597, 0x5b583}) {
		t.Errorf("%08x, %v", words(b.Code), b.Fixups)
	}
}

// TestTakesLabel: the instructions that Encode takes a label for are those that TakesLabel
// names, and the label gets into them.
func TestTakesLabel(t *testing.T) {
	for name := range instructions {
		var taken []uint32
		for _, ops := range [][]Operand{{}, {A1}, {A1, A2}} {
			var b Buf
			b.Nop()
			l := b.NewLabel()
			if b.Encode(name, append(ops, l)...) != nil {
				continue
			}
			b.Bind(l)
			if err := b.FinishLabels(); err != nil {
				t.Fatal(err)
			}
			taken = words(b.Code)[1:]
		}
		if TakesLabel(name) != (taken != nil) {
			t.Errorf("%s: it takes a label: %v, and TakesLabel says %v", name, taken != nil, TakesLabel(name))
		}
		if taken == nil {
			continue
		}
		dist := distanceOf(taken[0])
		if len(taken) != 1 || dist != 4 {
			t.Errorf("%s: %08x, whose distance is %d, want 4", name, taken, dist)
		}
	}
}

// TestBindTwice checks that a label that gets two places is a panic: a mistake of
// the code generator that would give a wrong program.
func TestBindTwice(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	var b Buf
	l := b.NewLabel()
	b.Bind(l)
	b.Bind(l)
}

// TestApply checks the values and the limits of the kinds of fixups.
func TestApply(t *testing.T) {
	const here = 0x400000
	type pair [2]uint32
	tests := []struct {
		kind          FixKind
		addend        int64
		place, target uint64
		want          pair // the bits, when it fits
		ok            bool
	}{
		{PairCall, 0, here, here + 8, pair{0, 8 << 20}, true},
		{PairCall, 0, here, here - 8, pair{0, 0xff8 << 20}, true},
		{PairCall, 0, here, here + 0x7ff, pair{0, 0x7ff << 20}, true},
		{PairCall, 0, here, here + 0x800, pair{0x1000, 0x800 << 20}, true},
		{PairCall, 0, here, here - 0x801, pair{0xfffff000, 0x7ff << 20}, true},
		{PairI, 0x10, here, here + 0x12345668, pair{0x12345000, 0x678 << 20}, true},
		{PairI, 0, 0, 1<<31 - 1<<11 - 1, pair{0x7ffff000, 0x7ff << 20}, true},
		{PairI, 0, 0, 1<<31 - 1<<11, pair{}, false},
		{PairI, 0, 1 << 32, 1<<31 - 1<<11, pair{0x80000000, 0x800 << 20}, true},
		{PairI, 0, 1 << 32, 1<<31 - 1<<11 - 1, pair{}, false},
		{PairI, 0, 0, 1 << 40, pair{}, false},
		{PairS, 0, here, here + 0x1fed, pair{0x2000, 0x7f<<25 | 0xd<<7}, true},
		{PairS, 4, here, here + 0x123, pair{0, 9<<25 | 7<<7}, true},
	}
	for _, tt := range tests {
		code := make([]byte, 16)
		f := Fixup{Offset: 4, Kind: tt.kind, Addend: tt.addend}
		ok := f.Apply(code, tt.place, tt.target)
		want := make([]byte, 16)
		binary.LittleEndian.PutUint32(want[4:], tt.want[0])
		binary.LittleEndian.PutUint32(want[8:], tt.want[1])
		if ok != tt.ok || !bytes.Equal(code, want) {
			t.Errorf("kind %d, %#x to %#x%+d: %v, %x, want %x", tt.kind, tt.place, tt.target, tt.addend, ok, code, want)
		}
		if tt.kind.Size() != 8 {
			t.Errorf("kind %d has %d bytes", tt.kind, tt.kind.Size())
		}
	}
	// The other bits of the instructions stay.
	var b Buf
	b.StoreSym(W32, T6, 1, 0, T5)
	was := words(b.Code)
	b.Fixups[0].Apply(b.Code, 0, 0x5432)
	if got := words(b.Code); got[0] != was[0]|0x5000 || got[1] != was[1]|0x432>>5<<25|0x12<<7 {
		t.Errorf("got %08x, was %08x", got, was)
	}
}

// TestLookup checks that every register and word is found by the name it prints,
// and that a word means something behind its instruction alone.
func TestLookup(t *testing.T) {
	for name, r := range registers {
		if got, ok := LookupReg(name); !ok || got != r || got.String() != name && name != "fp" {
			t.Errorf("%s: got %v, %v", name, got, ok)
		}
	}
	if len(registers) != 65 {
		t.Errorf("%d registers, want 65", len(registers))
	}
	for i, name := range []string{"zero", "ra", "sp", "gp", "tp", "t0"} {
		if r, _ := LookupReg(name); r != Reg(i) {
			t.Errorf("%s is the register %d", name, r)
		}
	}
	for name, want := range map[string]Operand{"s0": S0, "fp": S0, "a0": Reg(10), "s2": Reg(18), "t3": Reg(28), "t6": T6, "fs0": FReg(8), "fa7": FA7, "fs11": FReg(27), "ft11": FT11} {
		if r, _ := LookupReg(name); r != want {
			t.Errorf("%s is %v", name, r)
		}
	}
	for _, name := range []string{"", "A0", "x5", "f5", "a8", "s12", "t7", "ft12", "pc"} {
		if r, ok := LookupReg(name); ok {
			t.Errorf("%q is the register %v", name, r)
		}
	}
	for _, tt := range []struct {
		mnemonic, word string
		want           Operand
	}{
		{"fence", "rw", Reads | Writes}, {"fence", "iorw", Access(15)}, {"fence", "i", Inputs}, {"fence", "o", Outputs}, {"fence", "r", Reads}, {"fence", "w", Writes},
		{"fence", "wr", nil}, {"fence", "rne", nil}, {"fcvt.w.d", "rtz", RTZ}, {"fadd.s", "rdn", RDN}, {"fadd.s", "rup", RUP}, {"fadd.s", "rmm", RMM},
		{"fadd.s", "dyn", DYN}, {"fadd.s", "rne", RNE}, {"fadd.s", "rw", nil}, {"call", "rw", nil}, {"call", "rne", nil},
	} {
		got, ok := LookupWord(tt.mnemonic, tt.word)
		if ok != (tt.want != nil) || ok && (got != tt.want || got.String() != tt.word) {
			t.Errorf("%s %s: got %v, %v", tt.mnemonic, tt.word, got, ok)
		}
	}
	if !IsInstruction("fence.tso") || !IsInstruction("lr.w.aq") || IsInstruction("lr.w.rl") || IsInstruction("a0") {
		t.Error("IsInstruction is wrong")
	}
}

// function writes about 100 instructions like those of a compiled function.
func function(b *Buf) error {
	end := b.NewLabel()
	b.RRI(ADDI, SP, SP, -96)
	b.Store(W64, RA, SP, 8)
	for i := range int64(10) {
		l := b.NewLabel()
		b.Load(W64, false, A0, S0, 16+8*i)
		b.MovI(A1, i*100000)
		b.RRR(ADD, A0, A0, A1)
		b.Branch(LT, A0, A1, l)
		b.CallSym(int32(i))
		b.Bind(l)
		b.Store(W64, A0, S0, 16+8*i)
	}
	b.J(end)
	b.Bind(end)
	b.JFar(T1, end)
	b.Ret()
	return b.FinishLabels()
}

// TestNoAllocation checks that writing instructions into a buffer that has grown
// takes no memory.
func TestNoAllocation(t *testing.T) {
	var b Buf
	n := testing.AllocsPerRun(100, func() {
		b.Reset()
		if err := function(&b); err != nil {
			t.Fatal(err)
		}
	})
	if n != 0 {
		t.Errorf("%v allocations", n)
	}
}

// BenchmarkProgram writes 1000 functions, about 80,000 instructions.
func BenchmarkProgram(b *testing.B) {
	var buf Buf
	for b.Loop() {
		buf.Reset()
		for range 1000 {
			if err := function(&buf); err != nil {
				b.Fatal(err)
			}
		}
	}
}
