package x86

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A toldWorld writes down what an instruction asks of the memory.
type toldWorld struct {
	t    *Terms
	said []string
}

func (w *toldWorld) say(format string, args ...any) {
	for i, a := range args {
		if x, ok := a.(*Term); ok {
			args[i] = w.t.Text(x)
		}
	}
	w.said = append(w.said, fmt.Sprintf(format, args...))
}

func (w *toldWorld) Load(addr *Term, size int) *Term {
	w.say("loads %d at %v", size, addr)
	return w.t.Load(0, addr, size)
}

func (w *toldWorld) Store(addr, value *Term, size int) {
	w.say("stores %d at %v: %v", size, addr, value)
}

func (w *toldWorld) Atomic(op AtomicOp, addr, value, expected *Term, size int) *Term {
	w.say("atomic %d of %d at %v: %v for %v", op, size, addr, value, expected)
	return w.t.Load(1, addr, size)
}

func (w *toldWorld) Copy(to, from, count *Term)  { w.say("copies %v from %v to %v", count, from, to) }
func (w *toldWorld) Fill(to, value, count *Term) { w.say("fills %v at %v with %v", count, to, value) }
func (w *toldWorld) Divide(op TermOp, x, by *Term) {
	w.say("divides %v by %v, signed %t", x, by, op == SignedQuotient)
}
func (w *toldWorld) Wrong(why string) { w.say("wrong: %v", why) }

// TestEachInstruction runs one instruction, and writes down every register and flag
// that it changes and what it asks of the memory. The list is in
// testdata/steps.txt, for a reader: whether an instruction does this is not asked
// here but by TestModel, which runs it.
//
// covers native: VR-1996
func TestEachInstruction(t *testing.T) {
	reg := func(r Reg, size int) Arg { return Arg{Kind: Register, Reg: r, Size: size} }
	float := func(r Reg, size int) Arg { return Arg{Kind: XMM, Reg: r, Size: size} }
	place := func(r Reg, size int, n int64) Arg { return Arg{Kind: Memory, Reg: r, Size: size, Imm: n} }
	number := func(size int, n int64) Arg { return Arg{Kind: Immediate, Size: size, Imm: n} }
	var list []Inst
	add := func(op Op, args ...Arg) { list = append(list, Inst{Op: op, Args: args}) }
	for _, size := range []int{1, 2, 4, 8} {
		add(Mov, reg(RBX, size), place(RSI, size, 8))
		add(Mov, place(RSI, size, -8), reg(RBX, size))
		add(Xchg, place(R8, size, 0), reg(RBX, size))
		add(LockXadd, place(R8, size, 4), reg(RBX, size))
		add(LockCmpxchg, place(R8, size, 4), reg(RBX, size))
	}
	add(Mov, reg(RBX, 4), number(4, 7))
	add(Mov, reg(RBX, 8), number(4, -7))
	add(Mov, reg(RBX, 8), Arg{Kind: Memory, Rel: true, Size: 8, Imm: 0x1234})
	for _, size := range []int{1, 2} {
		add(Movzx, reg(RBX, 4), reg(RCX, size))
		add(Movsx, reg(RBX, 8), reg(RCX, size))
	}
	add(Movsxd, reg(RBX, 8), place(RCX, 4, 0))
	add(Lea, reg(RBX, 8), place(RCX, 0, 24))
	add(Push, reg(RBX, 8))
	add(Push, reg(RSP, 8))
	add(Pop, reg(RBX, 8))
	add(Pop, reg(RSP, 8))
	add(Leave)
	for _, op := range []Op{Add, Sub, Sbb, Cmp, And, Or, Xor, Test, Imul} {
		add(op, reg(RBX, 8), reg(RCX, 8))
	}
	add(And, reg(RBP, 8), number(1, -32))
	for _, op := range []Op{Neg, Not, Mul, Div, Idiv} {
		add(op, reg(RBX, 8))
	}
	add(Cqo)
	for _, op := range []Op{Shl, Shr, Sar} {
		add(op, reg(RBX, 8), reg(RCX, 1))
		add(op, reg(RBX, 8), number(1, 1))
	}
	add(Bsf, reg(RBX, 8), reg(RCX, 8))
	add(Bsr, reg(RBX, 8), reg(RCX, 8))
	for _, c := range []Cond{B, AE, E, NE, BE, A, S, P, NP, L, GE, LE, G} {
		list = append(list, Inst{Op: Cmov, Cond: c, Args: []Arg{reg(RBX, 8), reg(RCX, 8)}}, Inst{Op: Set, Cond: c, Args: []Arg{reg(RBX, 1)}})
	}
	add(RepMovsb)
	add(RepStosb)
	add(Movq, float(1, 8), reg(RBX, 8))
	add(Movq, reg(RBX, 8), float(1, 8))
	add(Movd, reg(RBX, 4), float(1, 4))
	add(Movsd, float(1, 8), place(RBX, 8, 0))
	add(Movsd, place(RBX, 8, 0), float(1, 8))
	for _, op := range []Op{Addsd, Subsd, Mulsd, Divsd, Sqrtsd, Ucomisd} {
		add(op, float(1, 8), float(2, 8))
	}
	for _, op := range []Op{Addss, Subss, Mulss, Divss, Ucomiss} {
		add(op, float(1, 4), float(2, 4))
	}
	add(Cvtss2sd, float(1, 8), float(2, 4))
	add(Cvtsd2ss, float(1, 4), float(2, 8))
	add(Cvtsi2sd, float(1, 8), reg(RBX, 8))
	add(Cvtsi2ss, float(1, 4), reg(RBX, 8))
	add(Cvttsd2si, reg(RBX, 8), float(2, 8))
	for _, op := range []Op{Jcc, Jmp, Call, Ret, Ud2} {
		add(op, Arg{Kind: Code, Size: 8, Imm: 5})
	}

	var out strings.Builder
	for _, inst := range list {
		terms := NewTerms()
		before := State{T: terms}
		for i := range before.Regs {
			before.Regs[i] = terms.Start(Reg(i).Name(8), 64)
			before.Float[i] = terms.Start(fmt.Sprintf("xmm%d", i), 64)
		}
		names := [numFlags]string{"CF", "PF", "ZF", "SF", "OF"}
		for i := range before.Flags {
			before.Flags[i] = terms.Start(names[i], 1)
		}
		after, w := before, &toldWorld{t: terms}
		if !after.Step(&inst, w) {
			w.say("goes on somewhere else")
		}
		fmt.Fprintf(&out, "%s\n", inst.String())
		for _, s := range w.said {
			fmt.Fprintf(&out, "\t%s\n", s)
		}
		for i := range before.Regs {
			if after.Regs[i] != before.Regs[i] {
				fmt.Fprintf(&out, "\t%s = %s\n", Reg(i).Name(8), terms.Text(after.Regs[i]))
			}
		}
		for i := range before.Float {
			if after.Float[i] != before.Float[i] {
				fmt.Fprintf(&out, "\txmm%d = %s\n", i, terms.Text(after.Float[i]))
			}
		}
		for i := range before.Flags {
			if after.Flags[i] != before.Flags[i] {
				fmt.Fprintf(&out, "\t%s = %s\n", names[i], terms.Text(after.Flags[i]))
			}
		}
	}
	name := filepath.Join("testdata", "steps.txt")
	want, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	have, lines := strings.Split(out.String(), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(have), len(lines)) {
		if i >= len(have) || i >= len(lines) || have[i] != lines[i] {
			t.Fatalf("line %d of %s is another one: the model gives\n%s", i+1, name, strings.Join(have[min(i, len(have)):], "\n"))
		}
	}
}

// TestOperands decodes one instruction of each form, and compares how many bytes of
// each operand it uses: the name of a register does not say it.
//
// covers native: VR-1996
func TestOperands(t *testing.T) {
	for _, c := range []struct{ code, want string }{
		{"50", "push rax: 8"},
		{"4158", "pop r8: 8"},
		{"4801d8", "add rax, rbx: 8 8"},
		{"4883c1f0", "add rcx, -16: 8 1"},
		{"4881c100010000", "add rcx, 256: 8 4"},
		{"4885d8", "test rax, rbx: 8 8"},
		{"48f7db", "neg rbx: 8"},
		{"48d1e3", "shl rbx, 1: 8 1"},
		{"48d3fb", "sar rbx, cl: 8 1"},
		{"88c3", "mov bl, al: 1 1"},
		{"6689c3", "mov bx, ax: 2 2"},
		{"8903", "mov dword [rbx], eax: 4 4"},
		{"488b4308", "mov rax, qword [rbx + 8]: 8 8"},
		{"4863c3", "movsxd rax, ebx: 8 4"},
		{"488d4308", "lea rax, [rbx + 8]: 8 0"},
		{"b807000000", "mov eax, 7: 4 4"},
		{"48b80700000000000000", "mov rax, 7: 8 8"},
		{"c60307", "mov byte [rbx], 7: 1 1"},
		{"66c7030700", "mov word [rbx], 7: 2 2"},
		{"c70307000000", "mov dword [rbx], 7: 4 4"},
		{"48c70307000000", "mov qword [rbx], 7: 8 4"},
		{"8603", "xchg byte [rbx], al: 1 1"},
		{"4887c3", "refused"},
		{"488703", "xchg qword [rbx], rax: 8 8"},
		{"ffd0", "call rax: 8"},
		{"e800000000", "call 0x5: 8"},
		{"eb00", "jmp 0x2: 8"},
		{"0f8400000000", "je 0x6: 8"},
		{"7400", "je 0x2: 8"},
		{"480f44c3", "cmove rax, rbx: 8 8"},
		{"0f94c3", "sete bl: 1"},
		{"480fafc3", "imul rax, rbx: 8 8"},
		{"480fbcc3", "bsf rax, rbx: 8 8"},
		{"0fb6c3", "movzx eax, bl: 4 1"},
		{"0fb7c3", "movzx eax, bx: 4 2"},
		{"480fbec3", "movsx rax, bl: 8 1"},
		{"480fbfc3", "movsx rax, bx: 8 2"},
		{"f00fc103", "lock xadd dword [rbx], eax: 4 4"},
		{"f0480fb103", "lock cmpxchg qword [rbx], rax: 8 8"},
		{"66480f6ec3", "movq xmm0, rbx: 8 8"},
		{"66480f7ec3", "movq rbx, xmm0: 8 8"},
		{"660f7ec3", "movd ebx, xmm0: 4 4"},
		{"660f6ec3", "refused"},
		{"f20f1003", "movsd xmm0, qword [rbx]: 8 8"},
		{"f20f1103", "movsd qword [rbx], xmm0: 8 8"},
		{"0f2ec3", "ucomiss xmm0, xmm3: 4 4"},
		{"660f2ec3", "ucomisd xmm0, xmm3: 8 8"},
		{"f20f58c3", "addsd xmm0, xmm3: 8 8"},
		{"f30f58c3", "addss xmm0, xmm3: 4 4"},
		{"f20f51c3", "sqrtsd xmm0, xmm3: 8 8"},
		{"f20f5ac3", "cvtsd2ss xmm0, xmm3: 4 8"},
		{"f30f5ac3", "cvtss2sd xmm0, xmm3: 8 4"},
		{"f2480f2ac3", "cvtsi2sd xmm0, rbx: 8 8"},
		{"f3480f2ac3", "cvtsi2ss xmm0, rbx: 4 8"},
		{"f2480f2cc3", "cvttsd2si rax, xmm3: 8 8"},
	} {
		code, err := hex.DecodeString(c.code)
		if err != nil {
			t.Fatal(err)
		}
		got := "refused"
		if list, err := DecodeAll(code, 0); err == nil && len(list) == 1 {
			got = list[0].String() + ":"
			for _, a := range list[0].Args {
				got += fmt.Sprintf(" %d", a.Size)
			}
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.code, got, c.want)
		}
	}
}
