package asm

import (
	"math"

	"github.com/rm4n0s/varemara/internal/native/riscv64"
)

// What a file for RISC-V has differently (SPEC §14.3): the operands. An address is
// written as for x86-64, and the short forms of instructions are there.

// reservedRISCV64 is parser.reserved for RISC-V.
func reservedRISCV64(name string) string {
	if _, ok := riscv64.LookupReg(name); ok {
		return "a register"
	}
	if name == "rel" {
		return "a word of the assembler"
	}
	return ""
}

// operandRISCV64 reads an operand of the instruction.
func (p *parser) operandRISCV64(mnemonic string) (operand, bool) {
	t := p.peek()
	switch {
	case t.kind == tokPunct && t.text == "[":
		return p.addressRISCV64()
	case t.kind == tokString:
		return operand{}, p.fail(t.off, "an instruction takes no string")
	case t.kind != tokName:
		return p.number()
	}
	p.next()
	if r, ok := riscv64.LookupReg(t.text); ok {
		return operand{off: t.off, risc: r}, true
	}
	if w, ok := riscv64.LookupWord(mnemonic, t.text); ok {
		return operand{off: t.off, risc: w}, true
	}
	if t.text == "rel" {
		return operand{}, p.fail(t.off, "rel stands in brackets: [rel name]")
	}
	return p.nameSum(t)
}

// addressRISCV64 reads an address: [a0], [a0 + 8] or [rel name + 8].
func (p *parser) addressRISCV64() (operand, bool) {
	start := p.next()
	t := p.next()
	x := operand{off: start.off}
	if t.kind == tokName && t.text == "rel" {
		n := p.next()
		if n.kind != tokName || p.reserved(n.text) != "" {
			return operand{}, p.fail(n.off, "unexpected %s after rel, expected a name", n)
		}
		name, ok := p.nameSum(n)
		if !ok {
			return operand{}, false
		}
		x.kind, x.name, x.text, x.num = opRel, name.name, name.text, name.num
	} else {
		r, isReg := riscv64.LookupReg(t.text)
		base, ok := r.(riscv64.Reg)
		switch {
		case t.kind != tokName:
			return operand{}, p.fail(t.off, "unexpected %s in an address, expected a register", t)
		case !isReg:
			return operand{}, p.fail(t.off, "%s is no register: the memory at a name is [rel %s]", t.text, t.text)
		case !ok:
			return operand{}, p.fail(t.off, "the base of an address is an integer register, not %s", t.text)
		}
		disp, ok := p.sum()
		if !ok {
			return operand{}, false
		}
		x.risc = riscv64.MemB(base, int64(disp))
	}
	if n := p.peek(); !p.accept("]") {
		return operand{}, p.fail(n.off, "unexpected %s in an address, expected +, - or ]", n)
	}
	return x, true
}

// instructionRISCV64 writes an instruction.
func (a *assembler) instructionRISCV64(sec *section, s stmt) {
	buf := sec.buf.(*bufRISCV64)
	ops := make([]riscv64.Operand, len(s.args))
	for i, x := range s.args {
		if x.kind == opInt {
			if x.num > math.MaxInt64 && !x.neg && s.name != "li" {
				a.fail(x.off, "%s: the number %d does not fit", s.name, x.num)
				return
			}
			ops[i] = riscv64.Imm(x.num)
			continue
		}
		if x.kind == opReady {
			ops[i] = x.risc
			continue
		}
		n, ok := a.symbol(x)
		if !ok {
			return
		}
		disp := int64(int32(x.num))
		if x.kind == opRel {
			ops[i] = riscv64.MemSym(n, disp)
			continue
		}
		ops[i] = riscv64.Sym{Num: n, Disp: disp}
		if sym := a.symbols[n]; sym.defined && sym.section == a.current && riscv64.TakesLabel(s.name) {
			if disp != 0 {
				a.fail(x.off, "%s: a distance cannot be added to the label %s of the same section", s.name, x.text)
				return
			}
			ops[i] = riscv64.Label(sym.label)
		}
	}
	sec.code = true
	sec.align = max(sec.align, 4)
	if !a.room(sec, s.off, 0) {
		return
	}
	if len(buf.Code)%4 != 0 {
		a.fail(s.off, "an instruction stands at a multiple of 4 bytes: an .align 4 is missing before it")
		return
	}
	if err := buf.Encode(s.name, ops...); err != nil {
		a.badOperand(s, err)
		return
	}
	if buf.TooFar {
		buf.TooFar = false
		a.fail(s.off, "%s: the instruction does not reach the label: it is too far away, or stands at no multiple of 4", s.name)
	}
}
