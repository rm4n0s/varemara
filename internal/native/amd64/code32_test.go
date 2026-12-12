package amd64

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// mem32 returns an operand in memory as 32-bit code has it.
func mem32(m Mem) string {
	var parts []string
	if m.Sym >= 0 {
		parts = append(parts, Sym(m.Sym).String())
	}
	if m.Base != NoReg {
		parts = append(parts, m.Base.Name(W32))
	}
	if m.Index != NoReg {
		parts = append(parts, m.Index.Name(W32)+"*"+strconv.Itoa(int(m.Scale)))
	}
	s := strings.Join(parts, " + ")
	switch d := int64(m.Disp); {
	case s == "":
		s = strconv.FormatInt(d&0xffffffff, 10)
	case d > 0:
		s += " + " + strconv.FormatInt(d, 10)
	case d < 0:
		s += " - " + strconv.FormatInt(-d, 10)
	}
	return "[" + s + "]"
}

// in32 makes an ins of 32-bit code.
func in32(name string, ops ...Operand) ins { return ins{name: name, ops: ops, bits32: true} }

// table32 returns the instructions of enc32.golden: every mnemonic that
// 32-bit code can have, and every form of an address.
func table32() []ins {
	eax, ecx, edx, ebp := GP{RAX, W32}, GP{RCX, W32}, GP{RDX, W32}, GP{RBP, W32}
	al, bl, ax, dx, cl := GP{RAX, W8}, GP{RBX, W8}, GP{RAX, W16}, GP{RDX, W16}, GP{RCX, W8}
	at := func(w Width, m Mem) Ptr { return Ptr{w, m} }
	sym := func(base, index Reg, disp int32) Mem {
		return Mem{Base: base, Index: index, Scale: 4, Disp: disp, Sym: 1}
	}
	low := MemB(RBX, 8)
	list := []ins{
		in32("mov", eax, Sym(1)), in32("mov", ebp, Sym(2)),
		in32("mov", eax, at(0, sym(NoReg, NoReg, 0))), in32("mov", at(0, sym(NoReg, NoReg, 8)), eax),
		in32("mov", al, at(0, sym(NoReg, NoReg, 0))), in32("mov", at(0, sym(NoReg, NoReg, 0)), al),
		in32("mov", ax, at(0, sym(NoReg, NoReg, 0))), in32("mov", at(0, sym(NoReg, NoReg, 0)), ax),
		in32("mov", eax, at(0, MemB(NoReg, 0x1000))), in32("mov", at(0, MemB(NoReg, 0x1000)), eax),
		in32("mov", ecx, at(0, MemB(NoReg, 0x1000))), in32("mov", at(0, MemB(NoReg, -4096)), ecx),
		in32("mov", ecx, at(0, sym(NoReg, NoReg, -4))), in32("mov", at(W32, sym(NoReg, NoReg, 4)), Imm(3)),
		in32("mov", at(W32, sym(RCX, NoReg, 0)), eax), in32("mov", at(W32, sym(NoReg, RCX, 0)), eax),
		in32("mov", at(W32, sym(RDI, RCX, 4)), eax), in32("mov", at(W32, sym(RSP, NoReg, 4)), eax),
		in32("mov", CR0, eax), in32("mov", eax, CR0), in32("mov", CR3, ecx), in32("mov", CR4, edx), in32("mov", ecx, CR2),
		in32("mov", eax, Imm(1<<32-1)), in32("mov", eax, Imm(-1)), in32("mov", bl, Imm(7)), in32("mov", dx, Imm(0x3f8)),
		in32("mov", DS, eax), in32("mov", SS, ax), in32("mov", GS, dx), in32("mov", eax, CS), in32("mov", dx, FS),
		in32("lea", edx, at(0, sym(NoReg, NoReg, 0))), in32("lea", eax, at(0, MemBI(RAX, RAX, 8, 0))),
		in32("movzx", eax, cl), in32("movzx", eax, at(W16, low)), in32("movsx", ecx, dx), in32("movsx", ecx, at(W8, sym(NoReg, NoReg, 0))),
		in32("inc", ecx), in32("inc", dx), in32("inc", bl), in32("inc", at(W32, low)), in32("dec", ebp), in32("dec", ax), in32("dec", at(W8, low)),
		in32("not", eax), in32("neg", at(W32, low)), in32("mul", ecx), in32("div", at(W32, low)), in32("idiv", bl),
		in32("imul", ecx), in32("imul", ecx, edx), in32("imul", ecx, at(0, low)), in32("imul", ecx, edx, Imm(12)), in32("imul", ecx, at(0, low), Imm(4096)),
		in32("rol", eax, Imm(1)), in32("ror", ax, Imm(3)), in32("shl", eax, Imm(12)), in32("shr", at(W32, low), cl), in32("sar", bl, cl),
		in32("bsf", eax, ecx), in32("bsr", eax, at(0, low)), in32("popcnt", eax, ecx), in32("tzcnt", ax, at(0, low)), in32("lzcnt", ecx, at(0, sym(NoReg, NoReg, 0))),
		in32("push", eax), in32("push", dx), in32("push", at(W32, low)), in32("push", at(W16, low)), in32("push", Imm(8)), in32("push", Imm(4096)), in32("push", Imm(1<<32-1)),
		in32("pop", ebp), in32("pop", ax), in32("pop", at(W32, sym(NoReg, NoReg, 0))),
		in32("call", Sym(1)), in32("jmp", Sym(1)), in32("call", eax), in32("jmp", ecx), in32("call", at(W32, low)), in32("jmp", at(W32, sym(NoReg, RAX, 0))),
		in32("jmp", Far{8, 1}), in32("jmp", Far{0x18, 2}),
		in32("lgdt", at(0, sym(NoReg, NoReg, 0))), in32("lgdt", at(0, low)), in32("lidt", at(0, MemB(RSP, 0))), in32("invlpg", at(0, MemB(RAX, 0))), in32("ltr", ax), in32("ltr", at(W16, low)),
		in32("in", al, dx), in32("in", eax, Imm(0x71)), in32("in", ax, dx), in32("out", dx, al), in32("out", Imm(0xf4), eax), in32("out", dx, ax),
		in32("int", Imm(0x10)), in32("int", Imm(3)),
		in32("cmovne", eax, ecx), in32("cmova", eax, at(0, low)), in32("setb", cl), in32("setg", at(W8, low)),
	}
	for name := range instructions {
		if instructions[name].form == formFixed && !only64[name] {
			list = append(list, in32(name))
		}
	}
	for _, op := range []string{"add", "or", "adc", "sbb", "and", "sub", "xor", "cmp", "test"} {
		list = append(list, in32(op, ecx, edx), in32(op, bl, al), in32(op, ax, dx), in32(op, at(0, low), ecx),
			in32(op, eax, Imm(1<<31)), in32(op, ecx, Imm(0x100)), in32(op, al, Imm(1)), in32(op, at(W32, low), Imm(1)),
			in32(op, at(W32, sym(NoReg, NoReg, 4)), Imm(0x20000000)), in32(op, at(W8, sym(NoReg, RDX, 0)), Imm(-1)))
		if op != "test" { // which has one form for both orders
			list = append(list, in32(op, ecx, at(0, low)))
		}
	}
	for c := CondO; c <= CondG; c++ {
		for name, in := range instructions {
			if in.form == formJcc && in.n == uint8(c) {
				list = append(list, in32(name, Sym(1)))
			}
		}
	}
	for base := RAX; base <= RDI; base++ {
		for _, d := range []int32{0, 127, -129} {
			list = append(list, in32("mov", GP{base, W32}, at(0, MemB(base, d))), in32("or", at(W8, MemB(base, d)), Imm(1)))
		}
		for index := RAX; index <= RDI; index++ {
			if index != RSP {
				list = append(list, in32("add", ecx, at(0, MemBI(base, index, 1<<(index%4), int32(index)*40))))
			}
		}
		if base != RSP {
			list = append(list, in32("mov", ecx, at(0, MemBI(NoReg, base, 2, 5))), in32("mov", ecx, at(0, MemBI(NoReg, base, 8, 0))))
		}
	}
	// The maps above have no order.
	slices.SortStableFunc(list, func(a, b ins) int { return strings.Compare(a.name, b.name) })
	return list
}

// TestEncode32Golden compares the instructions of 32-bit code with the golden
// file.
func TestEncode32Golden(t *testing.T) { golden(t, "enc32.golden", table32()) }

// TestAgainstGNU32 compares them with GNU as.
func TestAgainstGNU32(t *testing.T) { against(t, table32()) }

// TestEncode32Errors has operands that 32-bit code cannot have, and one that
// only it can.
func TestEncode32Errors(t *testing.T) {
	eax, rax := GP{RAX, W32}, GP{RAX, W64}
	tests := []struct {
		ins ins
		op  int
		msg string
	}{
		{in32("mov", rax, Imm(1)), 0, "mov: 32-bit code has no registers of 64 bits"},
		{in32("mov", eax, GP{R8, W32}), 1, "mov: 32-bit code has no such register"},
		{in32("mov", GP{RSI, W8}, Imm(1)), 0, "mov: 32-bit code has no such register"},
		{in32("mov", eax, Ptr{0, MemB(R9, 0)}), 1, "mov: 32-bit code has no such register"},
		{in32("push", Ptr{W64, MemB(RAX, 0)}), 0, "push: 32-bit code has no operands of 64 bits"},
		{in32("push", GP{RAX, W8}), 0, "push: the stack takes 32 or 16 bits"},
		{in32("mov", GP{RAX, W16}, Sym(1)), 0, "mov: an address has 32 bits"},
		{in32("mov", CR0, GP{RAX, W16}), 1, "mov: a control register has 32 bits"},
		{in32("call", GP{RAX, W16}), 0, "call: an address has 32 bits"},
		{in32("call", Far{8, 1}), -1, "call: there is no form of the instruction with these operands"},
		{in32("jmp", Far{8, -1}), 0, "jmp: there is no such symbol"},
		{in32("syscall"), -1, "syscall: 32-bit code has no such instruction"},
		{in32("rep stosq"), -1, "rep stosq: 32-bit code has no such instruction"},
		{in32("addss", X0, X1), -1, "addss: the assembler has no form of the instruction for 32-bit code"},
		{in32("lock add", Ptr{W32, MemB(RAX, 0)}, GP{R8, W32}), 1, "lock add: 32-bit code has no such register"},
		{in("jmp", Far{8, 1}), 0, "jmp: only 32-bit code jumps to another segment by its name: push the segment and the address, and use retfq"},
		{in("mov", CR0, eax), 1, "mov: a control register has 64 bits"},
	}
	for _, tt := range tests {
		t.Run(tt.ins.String(), func(t *testing.T) {
			var b Buf
			b.SetBits32(tt.ins.bits32)
			err := b.Encode(tt.ins.name, tt.ins.ops...)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if appErr.Message != tt.msg || appErr.Metadata["operand"] != tt.op || !appErr.HasRoute("Buf.Encode.BadOperand") {
				t.Errorf("got %q at %v (%s), want %q at %d", appErr.Message, appErr.Metadata["operand"], appErr.Route(), tt.msg, tt.op)
			}
			if b.Len() != 0 || len(b.Fixups) != 0 {
				t.Errorf("the buffer has %d bytes after the error", b.Len())
			}
		})
	}
}
