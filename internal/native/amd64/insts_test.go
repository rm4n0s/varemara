package amd64

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// typedCall is a call of a method of Buf and the instruction it must write.
type typedCall struct {
	method string
	call   func(b *Buf)
	want   ins
}

// typedCalls has every method of Buf that writes an instruction without a
// label. TestEncodeGolden has shown that the instructions themselves are
// right. Each one that takes memory stands there with registers and with a symbol,
// whose place depends on the bytes behind it.
func typedCalls() []typedCall {
	return append(typedCallsWith(MemBI(R13, RCX, 4, -8)), typedCallsWith(MemSym(1, -16))...)
}

func typedCallsWith(m Mem) []typedCall {
	sym := MemSym(2, 8)
	mem := func(w Width) Operand { return Ptr{w, m} }
	var list []typedCall
	add := func(method string, call func(b *Buf), name string, ops ...Operand) {
		list = append(list, typedCall{method, call, in(name, ops...)})
	}

	for _, w := range widths {
		rsi, r9, rax := GP{RSI, w}, GP{R9, w}, GP{RAX, w}
		add("MovRR", func(b *Buf) { b.MovRR(w, RSI, R9) }, "mov", rsi, r9)
		add("MovRM", func(b *Buf) { b.MovRM(w, RSI, m) }, "mov", rsi, mem(w))
		add("MovMR", func(b *Buf) { b.MovMR(w, m, RSI) }, "mov", mem(w), rsi)
		add("MovMI", func(b *Buf) { b.MovMI(w, sym, -7) }, "mov", Ptr{w, sym}, Imm(-7))
		for op, name := range []string{"add", "or", "adc", "sbb", "and", "sub", "xor", "cmp"} {
			op := ALU(op)
			add("AluRR", func(b *Buf) { b.AluRR(op, w, RSI, R9) }, name, rsi, r9)
			add("AluRM", func(b *Buf) { b.AluRM(op, w, RSI, m) }, name, rsi, mem(w))
			add("AluMR", func(b *Buf) { b.AluMR(op, w, m, RSI) }, name, mem(w), rsi)
			add("AluRI", func(b *Buf) { b.AluRI(op, w, R9, 100) }, name, r9, Imm(100))
			add("AluMI", func(b *Buf) { b.AluMI(op, w, sym, 100) }, name, Ptr{w, sym}, Imm(100))
			if w != W8 {
				add("AluRI", func(b *Buf) { b.AluRI(op, w, RAX, -1000) }, name, rax, Imm(-1000))
				add("AluMI", func(b *Buf) { b.AluMI(op, w, sym, 1000) }, name, Ptr{w, sym}, Imm(1000))
			}
			if op != CMP {
				add("LockAlu", func(b *Buf) { b.LockAlu(op, w, m, RSI) }, "lock "+name, mem(w), rsi)
			}
		}
		add("TestRR", func(b *Buf) { b.TestRR(w, RSI, R9) }, "test", rsi, r9)
		add("TestRI", func(b *Buf) { b.TestRI(w, RSI, 1) }, "test", rsi, Imm(1))
		add("TestRI", func(b *Buf) { b.TestRI(w, RAX, 1) }, "test", rax, Imm(1))
		add("Neg", func(b *Buf) { b.Neg(w, RSI) }, "neg", rsi)
		add("Not", func(b *Buf) { b.Not(w, RSI) }, "not", rsi)
		add("Inc", func(b *Buf) { b.Inc(w, RSI) }, "inc", rsi)
		add("Dec", func(b *Buf) { b.Dec(w, RSI) }, "dec", rsi)
		add("Mul", func(b *Buf) { b.Mul(w, RSI) }, "mul", rsi)
		add("Imul1", func(b *Buf) { b.Imul1(w, RSI) }, "imul", rsi)
		add("Div", func(b *Buf) { b.Div(w, RSI) }, "div", rsi)
		add("Idiv", func(b *Buf) { b.Idiv(w, RSI) }, "idiv", rsi)
		for name, op := range map[string]Shift{"rol": ROL, "ror": ROR, "shl": SHL, "shr": SHR, "sar": SAR} {
			add("ShiftI", func(b *Buf) { b.ShiftI(op, w, RSI, 1) }, name, rsi, Imm(1))
			add("ShiftI", func(b *Buf) { b.ShiftI(op, w, RSI, 5) }, name, rsi, Imm(5))
			add("ShiftCL", func(b *Buf) { b.ShiftCL(op, w, RSI) }, name, rsi, GP{RCX, W8})
		}
		add("Xchg", func(b *Buf) { b.Xchg(w, m, RSI) }, "xchg", mem(w), rsi)
		add("LockXadd", func(b *Buf) { b.LockXadd(w, sym, RSI) }, "lock xadd", Ptr{w, sym}, rsi)
		add("LockCmpxchg", func(b *Buf) { b.LockCmpxchg(w, sym, RSI) }, "lock cmpxchg", Ptr{w, sym}, rsi)
		if w == W8 {
			continue
		}
		add("Cmov", func(b *Buf) { b.Cmov(CondL, w, RSI, R9) }, "cmovl", rsi, r9)
		add("ImulRR", func(b *Buf) { b.ImulRR(w, RSI, R9) }, "imul", rsi, r9)
		add("ImulRM", func(b *Buf) { b.ImulRM(w, RSI, m) }, "imul", rsi, mem(w))
		add("ImulRRI", func(b *Buf) { b.ImulRRI(w, RSI, R9, 24) }, "imul", rsi, r9, Imm(24))
		add("ImulRRI", func(b *Buf) { b.ImulRRI(w, RSI, R9, 2400) }, "imul", rsi, r9, Imm(2400))
		add("Bsf", func(b *Buf) { b.Bsf(w, RSI, R9) }, "bsf", rsi, r9)
		add("Bsr", func(b *Buf) { b.Bsr(w, RSI, R9) }, "bsr", rsi, r9)
		add("Popcnt", func(b *Buf) { b.Popcnt(w, RSI, R9) }, "popcnt", rsi, r9)
		add("Tzcnt", func(b *Buf) { b.Tzcnt(w, RSI, R9) }, "tzcnt", rsi, r9)
		add("Lzcnt", func(b *Buf) { b.Lzcnt(w, RSI, R9) }, "lzcnt", rsi, r9)
	}

	// MovRI takes the shortest form for the 64 bits of the register.
	for _, v := range []int64{0, 1, math.MaxInt32, math.MaxInt32 + 1, math.MaxUint32} {
		add("MovRI", func(b *Buf) { b.MovRI(R9, v) }, "mov", GP{R9, W32}, Imm(v))
	}
	for _, v := range []int64{-1, math.MinInt32, math.MinInt32 - 1, math.MaxUint32 + 1, math.MaxInt64, math.MinInt64} {
		add("MovRI", func(b *Buf) { b.MovRI(R9, v) }, "mov", GP{R9, W64}, Imm(v))
	}
	add("MovSym", func(b *Buf) { b.MovSym(R9, 4, 0) }, "movabs", GP{R9, W64}, Sym(4))

	for _, w := range []Width{W8, W16} {
		add("MovZX", func(b *Buf) { b.MovZX(w, R9, RSI) }, "movzx", GP{R9, W32}, GP{RSI, w})
		add("MovZXM", func(b *Buf) { b.MovZXM(w, RSI, m) }, "movzx", GP{RSI, W32}, mem(w))
		add("MovSX", func(b *Buf) { b.MovSX(w, R9, RSI) }, "movsx", GP{R9, W64}, GP{RSI, w})
		add("MovSXM", func(b *Buf) { b.MovSXM(w, R9, m) }, "movsx", GP{R9, W64}, mem(w))
	}
	for _, w := range []Width{W32, W64} {
		name := map[Width]string{W32: "movsxd", W64: "mov"}[w]
		add("MovZX", func(b *Buf) { b.MovZX(w, R9, RSI) }, "mov", GP{R9, w}, GP{RSI, w})
		add("MovZXM", func(b *Buf) { b.MovZXM(w, RSI, m) }, "mov", GP{RSI, w}, mem(w))
		add("MovSX", func(b *Buf) { b.MovSX(w, R9, RSI) }, name, GP{R9, W64}, GP{RSI, w})
		add("MovSXM", func(b *Buf) { b.MovSXM(w, R9, m) }, name, GP{R9, W64}, mem(w))
	}

	r9 := GP{R9, W64}
	add("Lea", func(b *Buf) { b.Lea(R9, sym) }, "lea", r9, Ptr{0, sym})
	add("SetCC", func(b *Buf) { b.SetCC(CondBE, RDI) }, "setbe", GP{RDI, W8})
	add("SetCCM", func(b *Buf) { b.SetCCM(CondBE, m) }, "setbe", mem(W8))
	add("Push", func(b *Buf) { b.Push(R9) }, "push", r9)
	add("Pop", func(b *Buf) { b.Pop(R9) }, "pop", r9)
	add("PushM", func(b *Buf) { b.PushM(m) }, "push", mem(W64))
	add("PushI", func(b *Buf) { b.PushI(-1) }, "push", Imm(-1))
	add("PushI", func(b *Buf) { b.PushI(1000) }, "push", Imm(1000))
	add("CallSym", func(b *Buf) { b.CallSym(3) }, "call", Sym(3))
	add("CallR", func(b *Buf) { b.CallR(R9) }, "call", r9)
	add("CallM", func(b *Buf) { b.CallM(m) }, "call", mem(W64))
	add("JmpSym", func(b *Buf) { b.JmpSym(3) }, "jmp", Sym(3))
	add("JmpR", func(b *Buf) { b.JmpR(R9) }, "jmp", r9)
	for name, f := range map[string]struct {
		method string
		call   func(b *Buf)
	}{
		"cdq": {"Cdq", (*Buf).Cdq}, "cqo": {"Cqo", (*Buf).Cqo}, "ret": {"Ret", (*Buf).Ret},
		"leave": {"Leave", (*Buf).Leave}, "syscall": {"Syscall", (*Buf).Syscall},
		"int3": {"Int3", (*Buf).Int3}, "ud2": {"Ud2", (*Buf).Ud2}, "mfence": {"Mfence", (*Buf).Mfence},
		"pause": {"Pause", (*Buf).Pause}, "rep movsb": {"RepMovsb", (*Buf).RepMovsb},
		"rep movsq": {"RepMovsq", (*Buf).RepMovsq}, "rep stosb": {"RepStosb", (*Buf).RepStosb},
		"rep stosq": {"RepStosq", (*Buf).RepStosq}, "nop": {"Nop", func(b *Buf) { b.Nop(1) }},
	} {
		add(f.method, f.call, name)
	}

	for _, w := range []Width{W32, W64} {
		s := map[Width]string{W32: "ss", W64: "sd"}[w]
		mov := map[Width]string{W32: "movd", W64: "movq"}[w]
		add("MovXM", func(b *Buf) { b.MovXM(w, X9, m) }, "mov"+s, X9, mem(w))
		add("MovMX", func(b *Buf) { b.MovMX(w, m, X9) }, "mov"+s, mem(w), X9)
		add("MovdXR", func(b *Buf) { b.MovdXR(w, X9, RSI) }, mov, X9, GP{RSI, w})
		add("MovdRX", func(b *Buf) { b.MovdRX(w, RSI, X9) }, mov, GP{RSI, w}, X9)
		for name, op := range map[string]SSEOp{"add": SSEAdd, "sub": SSESub, "mul": SSEMul, "div": SSEDiv, "sqrt": SSESqrt} {
			add("SSE", func(b *Buf) { b.SSE(op, w, X9, X1) }, name+s, X9, X1)
			add("SSEM", func(b *Buf) { b.SSEM(op, w, X9, m) }, name+s, X9, mem(w))
		}
		add("Ucomi", func(b *Buf) { b.Ucomi(w, X9, X1) }, "ucomi"+s, X9, X1)
		for _, iw := range []Width{W32, W64} {
			add("CvtIntFloat", func(b *Buf) { b.CvtIntFloat(w, X9, iw, RSI) }, "cvtsi2"+s, X9, GP{RSI, iw})
			add("CvtFloatInt", func(b *Buf) { b.CvtFloatInt(w, iw, RSI, X9) }, "cvtt"+s+"2si", GP{RSI, iw}, X9)
		}
	}
	add("CvtFloat", func(b *Buf) { b.CvtFloat(W32, X9, X1) }, "cvtsd2ss", X9, X1)
	add("CvtFloat", func(b *Buf) { b.CvtFloat(W64, X9, X1) }, "cvtss2sd", X9, X1)
	add("MovXX", func(b *Buf) { b.MovXX(X9, X1) }, "movaps", X9, X1)
	add("MovupsXM", func(b *Buf) { b.MovupsXM(X9, m) }, "movups", X9, Ptr{0, m})
	add("MovupsMX", func(b *Buf) { b.MovupsMX(m, X9) }, "movups", Ptr{0, m}, X9)
	add("XorX", func(b *Buf) { b.XorX(X9, X1) }, "xorps", X9, X1)
	add("XorpsM", func(b *Buf) { b.XorpsM(X9, sym) }, "xorps", X9, Ptr{0, sym})
	add("AndX", func(b *Buf) { b.AndX(X9, X1) }, "andps", X9, X1)
	return list
}

// TestTypedMethods compares the methods that the code generator calls with
// Encode, and looks for a method that the list lacks.
func TestTypedMethods(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range typedCalls() {
		covered[c.method] = true
		// The bytes before the instruction show that it changes no others.
		b := Buf{Code: []byte{0x90}}
		c.call(&b)
		code, fixups := c.want.encode(t)
		for i := range fixups {
			fixups[i].Offset++
		}
		if !bytes.Equal(b.Code[1:], code) || !slices.Equal(b.Fixups, fixups) {
			t.Errorf("%s: got %x %v, want %s: %x %v", c.method, b.Code[1:], b.Fixups, c.want, code, fixups)
		}
	}
	src, err := os.ReadFile("insts.go")
	if err != nil {
		t.Fatal(err)
	}
	labels := []string{"Jmp", "Jcc", "CallLabel"} // TestLabels has them
	for _, m := range regexp.MustCompile(`(?m)^func \(b \*Buf\) ([A-Z]\w*)\(`).FindAllSubmatch(src, -1) {
		if name := string(m[1]); !covered[name] && !slices.Contains(labels, name) {
			t.Errorf("no test calls %s", name)
		}
	}
}

// TestMovSymAddend checks the part of MovSym that Encode has no operand for.
func TestMovSymAddend(t *testing.T) {
	var b Buf
	b.MovSym(RAX, 7, 24)
	want := []Fixup{{Offset: 2, Kind: Abs64, Sym: 7, Addend: 24}}
	if !slices.Equal(b.Fixups, want) {
		t.Errorf("fixups = %v, want %v", b.Fixups, want)
	}
}

// TestNop checks the length of the padding.
func TestNop(t *testing.T) {
	var b Buf
	b.Nop(0)
	b.Nop(5)
	if !bytes.Equal(b.Code, bytes.Repeat([]byte{0x90}, 5)) {
		t.Errorf("got %x", b.Code)
	}
}

// labelProgram writes a piece of code with jumps forwards and backwards, and
// the same for GNU as, which is told to use the long form where Buf does.
func labelProgram(b *Buf, gap int) string {
	var src strings.Builder
	top, middle, end := b.NewLabel(), b.NewLabel(), b.NewLabel()
	write := func(format string, args ...any) { fmt.Fprintf(&src, format+"\n", args...) }
	nops := func() {
		b.Nop(gap)
		write(".fill %d, 1, 0x90", gap)
	}
	b.Bind(top)
	write("1:")
	b.Jmp(end)
	write("{disp32} jmp 3f")
	b.Jcc(CondL, middle)
	write("{disp32} jl 2f")
	nops()
	b.Jcc(CondNE, end)
	write("{disp32} jne 3f")
	b.CallLabel(end)
	write("call 3f")
	b.Bind(middle)
	write("2:")
	nops()
	b.Jmp(middle)
	write("jmp 2b")
	b.Jcc(CondA, middle)
	write("ja 2b")
	b.CallLabel(middle)
	write("call 2b")
	b.Jmp(top)
	write("jmp 1b")
	b.Bind(end)
	write("3:")
	b.Jcc(CondG.Not(), end)
	write("jle 3b")
	return src.String()
}

// TestLabels compares jumps to labels with GNU as, at distances around the
// one where the short form ends.
func TestLabels(t *testing.T) {
	var lines []string
	var want [][]byte
	for _, gap := range []int{0, 1, 50, 100, 122, 123, 124, 125, 126, 127, 128, 129, 1000} {
		b := Buf{Code: []byte{0x90}} // the labels do not depend on the start
		lines = append(lines, labelProgram(&b, gap))
		if err := b.FinishLabels(); err != nil {
			t.Fatal(err)
		}
		if l := b.NewLabel(); l != 1 {
			t.Errorf("the first label after FinishLabels is %d", l)
		}
		want = append(want, b.Code[1:])
	}
	for i, a := range gnuAssemble(t, ".code64", lines) {
		if !bytes.Equal(a.code, want[i]) {
			t.Errorf("%s\n got %x\nwant %x", lines[i], want[i], a.code)
		}
	}
}

// TestEncodeLabels checks that Encode writes the same jumps to labels as the
// methods do.
func TestEncodeLabels(t *testing.T) {
	var a, b Buf
	back, forth := a.NewLabel(), a.NewLabel()
	a.Bind(back)
	a.Jmp(back)
	a.Jcc(CondE, forth)
	a.CallLabel(forth)
	a.Bind(forth)

	if b.NewLabel() != back || b.NewLabel() != forth {
		t.Fatal("two buffers number their labels differently")
	}
	b.Bind(back)
	for _, i := range []ins{in("jmp", back), in("je", forth), in("call", forth)} {
		if err := b.Encode(i.name, i.ops...); err != nil {
			t.Fatal(err)
		}
	}
	b.Bind(forth)
	if !bytes.Equal(a.Code, b.Code) {
		t.Errorf("Encode: %x, methods: %x", b.Code, a.Code)
	}
}

// TestCond checks the opposites of the conditions.
func TestCond(t *testing.T) {
	for _, p := range [][2]Cond{{CondO, CondNO}, {CondB, CondAE}, {CondE, CondNE}, {CondBE, CondA},
		{CondS, CondNS}, {CondP, CondNP}, {CondL, CondGE}, {CondLE, CondG}} {
		if p[0].Not() != p[1] || p[1].Not() != p[0] {
			t.Errorf("%d and %d are not opposites", p[0], p[1])
		}
	}
}

// TestErrors checks the errors of the package by their routes.
func TestErrors(t *testing.T) {
	var b Buf
	mem := func(w Width) Operand { return Ptr{w, MemB(RAX, 0)} }
	eax, rax, al, rcx := GP{RAX, W32}, GP{RAX, W64}, GP{RAX, W8}, GP{RCX, W64}
	tests := []struct {
		in      ins
		operand int
		text    string
	}{
		{in("mulx", rax, eax, rcx), 1, "different sizes"},
		{in("mulx", rax, mem(W64), rcx), -1, "no form"},
		{in("adcx", eax, eax), 0, "64 bits"},
		{in("adox", rax, mem(W32)), 1, "different sizes"},
		{in("bt", rcx, Imm(-1)), 1, "0 to 255"},
		{in("btr", rcx, Imm(256)), 1, "0 to 255"},
		{in("bts", rcx, eax), -1, "no form"},
		{in("shrd", rax, rcx, al), 2, "in cl"},
		{in("shld", rax, rcx, Imm(256)), 2, "0 to 255"},
		{in("shrd", rax, eax, Imm(7)), 1, "different sizes"},
		{in("endbr64", rax), -1, "no operands"},
		{in("mov", HighReg(0), Imm(1)), 0, "ah, bh, ch and dh are not supported"},
		{in("add", al, HighReg(3)), 1, "ah, bh, ch and dh are not supported"},
		{in("mov", eax, rcx), 1, "different sizes"},
		{in("mov", eax, mem(W64)), 1, "different sizes"},
		{in("mov", mem(0), Imm(1)), 0, "write byte, word, dword or qword"},
		{in("mov", eax, Ptr{0, Mem{Base: RBX, Index: NoReg, Scale: 1, Sym: 0}}), 1, "the address of a symbol takes no register"},
		{in("mov", mem(0), mem(0)), -1, "no form"},
		{in("mov", eax), -1, "no form"},
		{in("mov", eax, Sym(1)), 1, "target of a jump"},
		{in("mov", eax, CR0), 0, "64 bits"},
		{in("mov", CR0, eax), 1, "64 bits"},
		{in("mov", CReg(1), rax), 0, "no such register"},
		{in("mov", SReg(6), eax), 0, "no such register"},
		{in("mov", CS, eax), 0, "cs changes with a jump"},
		{in("mov", DS, rax), 1, "16 or 32 bits"},
		{in("mov", rax, DS), 0, "16 or 32 bits"},
		{in("mov", DS, ES), -1, "no form"},
		{in("mov", rax, XReg(16)), 1, "no such register"},
		{in("mov", rax, GP{16, W64}), 1, "no such register"},
		{in("mov", rax, GP{RAX, 3}), 1, "no such register"},
		{in("mov", al, Imm(256)), 1, "does not fit in 8 bits"},
		{in("mov", GP{RAX, W16}, Imm(-32769)), 1, "does not fit in 16 bits"},
		{in("mov", eax, Imm(1<<32)), 1, "does not fit in 32 bits"},
		{in("mov", mem(W64), Imm(1<<31)), 1, "with a sign"},
		{in("add", rax, Imm(1<<31)), 1, "with a sign"},
		{in("add", mem(W8), Imm(-129)), 1, "does not fit in 8 bits"},
		{in("add", Imm(1), eax), -1, "no form"},
		{in("add", eax, eax, eax), -1, "no form"},
		{in("add", eax, eax, eax, eax), 3, "more than three"},
		{in("mov", eax, Ptr{3, MemB(RAX, 0)}), 1, "1, 2, 4 or 8"},
		{in("mov", eax, Ptr{0, MemB(40, 0)}), 1, "no such register"},
		{in("mov", eax, Ptr{0, MemBI(RAX, RSP, 1, 0)}), 1, "rsp cannot be an index"},
		{in("mov", eax, Ptr{0, MemBI(RAX, RCX, 3, 0)}), 1, "scale"},
		{in("mov", eax, Ptr{0, Mem{Base: RAX, Index: NoReg, Sym: 1}}), 1, "takes no register"},
		{in("movabs", eax, Imm(1)), 0, "64 bits"},
		{in("movabs", rax, rcx), -1, "no form"},
		{in("movzx", eax, mem(0)), 1, "write byte or word"},
		{in("movzx", rax, eax), 1, "8 or 16 bits"},
		{in("movzx", al, al), 0, "wider"},
		{in("movzx", mem(0), al), -1, "no form"},
		{in("movsxd", eax, eax), 0, "64 bits"},
		{in("movsxd", rax, al), 1, "32 bits"},
		{in("movsxd", rax, mem(W8)), 1, "is a dword"},
		{in("movsxd", rax), -1, "no form"},
		{in("lea", al, mem(0)), 0, "no form with 8 bits"},
		{in("lea", rax, mem(W64)), 1, "has no size"},
		{in("lea", rax, rcx), -1, "no form"},
		{in("sete", eax), 0, "8 bits"},
		{in("sete", mem(W32)), 0, "is a byte"},
		{in("sete"), -1, "no form"},
		{in("cmove", al, al), 0, "no form with 8 bits"},
		{in("cmove", eax, rax), 1, "different sizes"},
		{in("cmove", mem(0), eax), -1, "no form"},
		{in("push", eax), 0, "64 or 16 bits"},
		{in("push", Imm(1<<31)), 0, "with a sign"},
		{in("pop", Imm(1)), -1, "no form"},
		{in("test", eax, al), 1, "different sizes"},
		{in("test", Imm(1), eax), -1, "no form"},
		{in("neg", mem(0)), 0, "write byte, word"},
		{in("neg", eax, eax), -1, "no form"},
		{in("neg", mem(W32), eax), -1, "no form"},
		{in("neg", eax, mem(0)), -1, "no form"},
		{in("neg", eax, Imm(1)), -1, "no form"},
		{in("imul", al, al), 0, "no form with 8 bits"},
		{in("imul", mem(0), eax), -1, "no form"},
		{in("imul", mem(W32), Imm(1)), -1, "no form"},
		{in("add", eax, eax, Imm(1)), -1, "no form"},
		{in("add", eax), -1, "no form"},
		{in("shl", eax, rcx), 1, "in cl"},
		{in("shl", eax, GP{RDX, W8}), 1, "in cl"},
		{in("shl", eax, Imm(256)), 1, "from 0 to 255"},
		{in("shl", mem(0), Imm(1)), 0, "write byte, word"},
		{in("shl", eax), -1, "no form"},
		{in("xadd", eax, mem(0)), -1, "no form"},
		{in("xchg", eax, Imm(1)), -1, "no form"},
		{in("jmp", eax), 0, "64 bits"},
		{in("jmp", mem(W32)), 0, "is a qword"},
		{in("jmp", Imm(1)), -1, "no form"},
		{in("jmp", Label(1)), 0, "not made by this buffer"},
		{in("jmp", Label(0)), 0, "not made by this buffer"},
		{in("jmp", Sym(-1)), 0, "no such symbol"},
		{in("je", rax), -1, "goes to a name"},
		{in("addsd", X1, mem(W32)), 1, "is a qword"},
		{in("addsd", X1, rax), -1, "no form"},
		{in("andpd", X1, mem(W64)), 1, "has 16 bytes"},
		{in("movss", X1, mem(W64)), 1, "is a dword"},
		{in("movaps", mem(W64), X1), 0, "has 16 bytes"},
		{in("movsd", X1, rax), -1, "no form"},
		{in("movd", X1, rax), 1, "movq is for 64"},
		{in("movd", mem(W64), X1), 0, "is a dword"},
		{in("movd", X1, X1), -1, "no form"},
		{in("movq", eax, X1), 0, "movd is for 32"},
		{in("movq", mem(W32), X1), 0, "is a qword"},
		{in("movq", rax, rax), -1, "no form"},
		{in("cvtsi2sd", X1, mem(0)), 1, "write dword or qword"},
		{in("cvtsi2sd", X1, al), 1, "32 or 64 bits"},
		{in("cvtsi2sd", rax, X1), -1, "no form"},
		{in("cvttsd2si", al, X1), 0, "32 or 64 bits"},
		{in("cvttsd2si", eax, mem(W32)), 1, "is a qword"},
		{in("cvttsd2si", X1, eax), -1, "no form"},
		{in("ret", rax), -1, "no operands"},
		{in("lgdt", rax), -1, "no form"},
		{in("lgdt", mem(W64)), 0, "has no size"},
		{in("ltr", eax), 0, "16 bits"},
		{in("ltr", mem(W32)), 0, "is a word"},
		{in("ltr", Imm(1)), -1, "no form"},
		{in("int", Imm(256)), 0, "from 0 to 255"},
		{in("int", eax), -1, "no form"},
		{in("in", rax, GP{RDX, W16}), 0, "al, ax or eax"},
		{in("in", eax, GP{RDX, W32}), 1, "the port is dx"},
		{in("out", Imm(256), eax), 0, "the port is dx"},
		{in("out", Imm(1), rcx), 1, "al, ax or eax"},
		{in("in", eax), -1, "no form"},
		{in("lock mov", mem(0), eax), -1, "cannot be locked"},
		{in("lock cmp", mem(0), eax), -1, "cannot be locked"},
		{in("lock add", eax, mem(0)), 0, "writes to memory"},
		{in("lock add", eax, eax), 0, "writes to memory"},
		{in("lock add", mem(0), Imm(1)), 0, "write byte, word"},
	}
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

	for _, name := range []string{"frob", "rep", "lock", "lock frob", "rep ret", ""} {
		appErr, ok := errors.FromError(b.Encode(name))
		if !ok || !appErr.HasRoute("Buf.Encode.UnknownInstruction") {
			t.Errorf("%q: got %v", name, appErr)
		}
	}

	b.Nop(3)
	b.NewLabel()
	b.Jmp(b.NewLabel())
	appErr, ok := errors.FromError(b.FinishLabels())
	if !ok {
		t.Fatal("FinishLabels did not fail")
	}
	if !appErr.HasRoute("Buf.FinishLabels.UnboundLabel") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if appErr.Metadata["label"] != 2 || appErr.Metadata["offset"] != 4 {
		t.Errorf("metadata = %v", appErr.Metadata)
	}
	b.CallSym(1)
	b.Reset()
	if err := b.FinishLabels(); err != nil || b.Len() != 0 || len(b.Fixups) != 0 {
		t.Errorf("after Reset: %v, %d bytes, %d places", err, b.Len(), len(b.Fixups))
	}
}

// TestLabelsLeft: a jump to a label without a place is found whatever the labels
// before it were, one that nothing jumps to and one that has its jumps filled in,
// and a buffer that was emptied, or whose labels were dropped, starts again with
// the first number.
func TestLabelsLeft(t *testing.T) {
	var b Buf
	b.Nop(1)
	b.Bind(b.NewLabel())
	filled := b.NewLabel()
	b.Jmp(filled)
	b.Bind(filled)
	b.Jmp(b.NewLabel())
	appErr, ok := errors.FromError(b.FinishLabels())
	if !ok || appErr.Tag != TagUnboundLabel || appErr.Metadata["label"] != 3 {
		t.Fatalf("FinishLabels gives %v", appErr)
	}
	b.Reset()
	if l := b.NewLabel(); l != 1 {
		t.Errorf("the first label after Reset is %d", l)
	}
	b.DropLabels()
	if l := b.NewLabel(); l != 1 {
		t.Errorf("the first label after DropLabels is %d", l)
	}
}

// TestMisuse checks that a mistake of the code generator that would give a
// wrong instruction is a panic.
func TestMisuse(t *testing.T) {
	tests := []struct {
		name string
		call func(b *Buf)
	}{
		{"rsp as an index", func(b *Buf) { b.Lea(RAX, MemBI(RAX, RSP, 1, 0)) }},
		{"scale 3", func(b *Buf) { b.Lea(RAX, MemBI(RAX, RCX, 3, 0)) }},
		{"zero Mem", func(b *Buf) { b.Lea(RAX, Mem{}) }},
		{"a symbol and a base", func(b *Buf) { b.Lea(RAX, Mem{Base: RBX, Index: NoReg, Scale: 1, Sym: 0}) }},
		{"a symbol and an index", func(b *Buf) { b.Lea(RAX, Mem{Base: NoReg, Index: RBX, Scale: 1, Sym: 0}) }},
		{"label bound twice", func(b *Buf) { l := b.NewLabel(); b.Bind(l); b.Bind(l) }},
		{"zero Label", func(b *Buf) { b.Jmp(0) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			tt.call(&Buf{})
		})
	}
}

// TestApply checks the values and the limits of the three kinds of fixups.
func TestApply(t *testing.T) {
	tests := []struct {
		kind          FixKind
		addend        int64
		place, target uint64
		want          []byte // after the first byte, which stays; nil when it does not fit
	}{
		{Rel32, -4, 0x401001, 0x401005, []byte{0, 0, 0, 0, 0, 0, 0, 0}},
		{Rel32, -4, 0x401001, 0x401000, []byte{0xfb, 0xff, 0xff, 0xff, 0, 0, 0, 0}},
		{Rel32, 0, 0x1000, 0x1000 + math.MaxInt32, []byte{0xff, 0xff, 0xff, 0x7f, 0, 0, 0, 0}},
		{Rel32, 1, 0x1000, 0x1000 + math.MaxInt32, nil},
		{Rel32, 0, 1 << 31, 0, []byte{0, 0, 0, 0x80, 0, 0, 0, 0}},
		{Rel32, -1, 1 << 31, 0, nil},
		{Abs64, 8, 0, 0x1122334455667700, []byte{0x08, 0x77, 0x66, 0x55, 0x44, 0x33, 0x22, 0x11}},
		{Abs32, 1, 0, 0x401000, []byte{0x01, 0x10, 0x40, 0, 0, 0, 0, 0}},
		{Abs32, 0, 0, math.MaxUint32, []byte{0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0}},
		{Abs32, 1, 0, math.MaxUint32, nil},
		{Abs32, -1, 0, 0, nil},
	}
	for _, tt := range tests {
		code := make([]byte, 9)
		f := Fixup{Offset: 1, Kind: tt.kind, Addend: tt.addend}
		ok := f.Apply(code, tt.place, tt.target)
		want := tt.want
		if want == nil {
			want = make([]byte, 8)
		}
		if ok != (tt.want != nil) || !bytes.Equal(code[1:], want) || code[0] != 0 {
			t.Errorf("kind %d, %#x to %#x%+d: %v, %x", tt.kind, tt.place, tt.target, tt.addend, ok, code)
		}
	}
	if Abs64.Size() != 8 || Rel32.Size() != 4 || Abs32.Size() != 4 {
		t.Error("wrong sizes")
	}
}

// TestLookupReg checks that every register is found by the name it prints.
func TestLookupReg(t *testing.T) {
	for name, r := range registers {
		if got, ok := LookupReg(name); !ok || got != r || got.String() != name {
			t.Errorf("%s: got %v, %v", name, got, ok)
		}
	}
	if len(registers) != 4*16+16+4+6+4 {
		t.Errorf("%d registers", len(registers))
	}
	for y := range YReg(16) {
		if got, ok := LookupReg(y.String()); !ok || got != y {
			t.Errorf("%s: got %v, %v", y, got, ok)
		}
	}
	for _, name := range []string{"", "RAX", "r16", "xmm16", "ymm", "ymm16", "ymm01", "ymm1a", "ymm100", "cr1", "Reg(3)"} {
		if r, ok := LookupReg(name); ok {
			t.Errorf("%q is the register %v", name, r)
		}
	}
	if !IsInstruction("mov") || !IsInstruction("rep movsb") || IsInstruction("rax") {
		t.Error("IsInstruction is wrong")
	}
	for name, want := range map[string]bool{"jmp": true, "call": true, "jnle": true, "mov": false, "ret": false, "": false} {
		if IsBranch(name) != want {
			t.Errorf("IsBranch(%q) = %v", name, !want)
		}
	}
}

// function writes about 100 instructions like those of a compiled function.
func function(b *Buf) error {
	end := b.NewLabel()
	b.Push(RBP)
	b.MovRR(W64, RBP, RSP)
	b.AluRI(SUB, W64, RSP, 64)
	for i := range int32(10) {
		l := b.NewLabel()
		b.MovRM(W64, RAX, MemB(RBP, -8*i-8))
		b.Push(RAX)
		b.MovRI(RAX, int64(i)*1000)
		b.Pop(RCX)
		b.AluRR(ADD, W64, RAX, RCX)
		b.AluRI(CMP, W64, RAX, 1000)
		b.Jcc(CondL, l)
		b.CallSym(i)
		b.Bind(l)
		b.MovMR(W64, MemB(RBP, -8*i-8), RAX)
	}
	b.Jmp(end)
	b.Bind(end)
	b.Leave()
	b.Ret()
	return b.FinishLabels()
}

// TestNoAllocation checks that writing instructions into a buffer that has
// grown takes no memory.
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

// BenchmarkProgram writes 1000 functions, about 100,000 instructions.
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
	b.SetBytes(int64(buf.Len()))
}
