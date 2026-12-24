package asm

import (
	"math"

	"github.com/rm4n0s/varemara/internal/native/arm64"
)

// What a file for arm64 has differently (SPEC §14.3): the operands, which are
// written as Arm writes them.

// reservedARM64 is parser.reserved for arm64.
func reservedARM64(name string) string {
	if _, ok := arm64.LookupReg(name); ok {
		return "a register"
	}
	if _, ok := arm64.LookupElem(name); ok {
		return "a register"
	}
	if x, ok := arm64.LookupWord(name); ok {
		if _, ok := x.(arm64.Barrier); ok {
			return "a barrier"
		}
		return "a condition"
	}
	if _, ok := arm64.LookupMod(name); ok {
		return "a shift or an extension"
	}
	return ""
}

// operandARM64 reads an operand of an instruction.
func (p *parser) operandARM64() (operand, bool) {
	t := p.peek()
	switch {
	case p.atLowBits():
		return p.lowBits()
	case t.kind == tokPunct && t.text == "[":
		return p.addressARM64()
	case t.kind == tokPunct && t.text == "{":
		return p.registerList()
	case t.kind == tokString:
		return operand{}, p.fail(t.off, "an instruction takes no string")
	case t.kind != tokName:
		return p.numberARM64()
	}
	p.next()
	if r, ok := arm64.LookupReg(t.text); ok {
		return operand{off: t.off, arm: r}, true
	}
	if e, ok := arm64.LookupElem(t.text); ok {
		return p.element(t, e)
	}
	if w, ok := arm64.LookupWord(t.text); ok {
		return operand{off: t.off, arm: w}, true
	}
	if kind, ok := arm64.LookupMod(t.text); ok {
		m, ok := p.mod(kind)
		return operand{off: t.off, arm: m}, ok
	}
	return p.nameARM64(t)
}

// element reads the index of the element of a vector register behind its name:
// v1.s[2].
func (p *parser) element(t token, e arm64.Elem) (operand, bool) {
	if at := p.peek(); !p.accept("[") {
		return operand{}, p.fail(at.off, "unexpected %s after %s, expected [ and the number of an element", at, t.text)
	}
	at := p.peek()
	n, ok := p.number()
	if !ok {
		return operand{}, false
	}
	if last := uint64(16/e.Width - 1); n.kind != opInt || n.num > last {
		return operand{}, p.fail(at.off, "the elements of %s have the numbers from 0 to %d", t.text, last)
	}
	if at := p.peek(); !p.accept("]") {
		return operand{}, p.fail(at.off, "unexpected %s after the number of an element, expected ]", at)
	}
	e.Index = uint8(n.num)
	return operand{off: t.off, arm: e}, true
}

// registerList reads the table of a tbl: one or two vector registers in braces.
func (p *parser) registerList() (operand, bool) {
	start := p.next()
	var list arm64.VecList
	for {
		t := p.next()
		r, _ := arm64.LookupReg(t.text)
		v, ok := r.(arm64.VecReg)
		switch {
		case t.kind != tokName || !ok || v.Arr != arm64.B16:
			return operand{}, p.fail(t.off, "unexpected %s in braces, expected a vector register with the arrangement 16b", t)
		case list.N == 0:
			list.Reg = v.Reg
		case v.Reg != (list.Reg+arm64.VReg(list.N))%32:
			return operand{}, p.fail(t.off, "the registers in braces follow each other: %s does not follow the one before it", t.text)
		}
		list.N++
		if !p.accept(",") {
			break
		}
	}
	if t := p.peek(); !p.accept("}") {
		return operand{}, p.fail(t.off, "unexpected %s in braces, expected }", t)
	}
	return operand{off: start.off, arm: list}, true
}

// nameARM64 reads the rest of a name with a number added to it.
func (p *parser) nameARM64(t token) (operand, bool) {
	name, ok := p.fullName(t)
	if !ok {
		return operand{}, false
	}
	add, ok := p.sum()
	return operand{off: t.off, kind: opName, name: name, text: t.text, num: uint64(add)}, ok
}

// numberARM64 reads a number, with a # in front or without: an integer or a float.
func (p *parser) numberARM64() (operand, bool) {
	start := p.peek()
	p.accept("#")
	if t := p.peek(); t.kind == tokPunct && t.text == "-" && p.toks[1].kind == tokFloat {
		p.next()
		return operand{off: start.off, arm: arm64.Float(-p.next().real)}, true
	}
	if t := p.peek(); t.kind == tokFloat {
		p.next()
		return operand{off: start.off, arm: arm64.Float(t.real)}, true
	}
	x, ok := p.number()
	x.off = start.off
	return x, ok
}

// mod reads the number behind the name of a shift or an extension. That of an
// extension may be left out.
func (p *parser) mod(kind arm64.ModKind) (arm64.Mod, bool) {
	t := p.peek()
	if kind >= arm64.UXTB && (t.kind == tokEOL || t.text == "]" || t.text == ",") {
		return arm64.Mod{Kind: kind}, true
	}
	x, ok := p.numberARM64()
	if !ok {
		return arm64.Mod{}, false
	}
	if x.kind != opInt || x.num > 63 {
		return arm64.Mod{}, p.fail(t.off, "the number behind %s is from 0 to 63", kind)
	}
	return arm64.Mod{Kind: kind, By: uint8(x.num)}, true
}

// atLowBits reports whether the operand is :lo12:name, with a # in front or without.
func (p *parser) atLowBits() bool {
	at := 0
	if p.peek().text == "#" {
		at = 1
	}
	return at < len(p.toks) && p.toks[at].kind == tokPunct && p.toks[at].text == ":"
}

// lowBits reads :lo12:name.
func (p *parser) lowBits() (operand, bool) {
	start := p.peek()
	p.accept("#")
	p.next()
	if t := p.next(); t.text != "lo12" || t.kind != tokName || !p.accept(":") {
		return operand{}, p.fail(start.off, "unexpected :, the low bits of an address are :lo12:name")
	}
	t := p.next()
	if t.kind != tokName || p.reserved(t.text) != "" {
		return operand{}, p.fail(t.off, "unexpected %s after :lo12:, expected a name", t)
	}
	x, ok := p.nameARM64(t)
	x.off, x.kind = start.off, opRel
	return x, ok
}

// addressARM64 reads an address: [x1], [x1, #8], [x1, #8]!, [x1], #8,
// [x1, x2, lsl #3], [x1, w2, sxtw #3] or [x1, :lo12:name].
func (p *parser) addressARM64() (operand, bool) {
	start := p.next()
	fail := func(t token, want string) (operand, bool) {
		return operand{}, p.fail(t.off, "unexpected %s in an address, expected %s", t, want)
	}
	base := p.next()
	r, isReg := arm64.LookupReg(base.text)
	g, ok := r.(arm64.GP)
	if base.kind != tokName || !isReg {
		return fail(base, "a register")
	}
	if !ok || g.Width != arm64.W64 {
		return operand{}, p.fail(base.off, "the base of an address is a register of 64 bits or sp, not %s", base.text)
	}
	x := operand{off: start.off, kind: opReady}
	m := arm64.MemB(g.Reg, 0)
	if p.accept(",") {
		t := p.peek()
		index, isReg := arm64.LookupReg(t.text)
		switch {
		case t.kind == tokName && isReg:
			p.next()
			if !p.index(&m, t, index) {
				return operand{}, false
			}
		case p.atLowBits():
			low, ok := p.lowBits()
			if !ok {
				return operand{}, false
			}
			x.kind, x.name, x.text = opRel, low.name, low.text
			m.Disp = int64(low.num)
		case t.kind == tokName:
			return fail(t, "a register, a number or :lo12:")
		default:
			n, ok := p.numberARM64()
			if !ok {
				return operand{}, false
			}
			if n.kind != opInt {
				return operand{}, p.fail(t.off, "the distance of an address is an integer")
			}
			m.Disp = int64(n.num)
		}
	}
	if t := p.peek(); !p.accept("]") {
		return fail(t, "]")
	}
	switch {
	case p.accept("!"):
		m.Mode = arm64.Pre
	case len(p.toks) > 1 && p.toks[0].text == "," && p.toks[0].kind == tokPunct && p.toks[1].kind != tokName:
		comma := p.next()
		n, ok := p.numberARM64()
		if !ok {
			return operand{}, false
		}
		if n.kind != opInt || m.Disp != 0 || m.Index != arm64.NoReg || x.kind == opRel {
			return operand{}, p.fail(comma.off, "a distance behind an address stands behind a register alone: [x1], #8")
		}
		m.Mode, m.Disp = arm64.Post, int64(n.num)
	}
	x.arm = m
	return x, true
}

// index reads the rest of the index of an address, whose register is t.
func (p *parser) index(m *arm64.Mem, t token, r arm64.Operand) bool {
	g, ok := r.(arm64.GP)
	if !ok {
		return p.fail(t.off, "the index of an address is an integer register, not %s", t.text)
	}
	m.Index = g.Reg
	if p.accept(",") {
		n := p.next()
		kind, ok := arm64.LookupMod(n.text)
		if n.kind != tokName || !ok {
			return p.fail(n.off, "unexpected %s in an address, expected lsl, uxtw, sxtw or sxtx", n)
		}
		mod, ok := p.mod(kind)
		if !ok {
			return false
		}
		m.Ext, m.Shift = mod.Kind, mod.By
	}
	if small := m.Ext == arm64.UXTW || m.Ext == arm64.SXTW; small != (g.Width == arm64.W32) {
		return p.fail(t.off, "the index is a register of 64 bits, or of 32 with uxtw or sxtw")
	}
	return true
}

// instructionARM64 writes an instruction.
func (a *assembler) instructionARM64(sec *section, s stmt) {
	buf := sec.buf.(*bufARM64)
	ops := make([]arm64.Operand, len(s.args))
	for i, x := range s.args {
		if x.kind == opInt {
			if x.num > math.MaxInt64 && !x.neg && !is64ARM64(ops[:i]) {
				a.fail(x.off, "%s: the number %d does not fit", s.name, x.num)
				return
			}
			ops[i] = arm64.Imm(x.num)
			continue
		}
		if x.kind == opReady {
			ops[i] = x.arm
			continue
		}
		n, ok := a.symbol(x)
		if !ok {
			return
		}
		disp := int64(int32(x.num))
		if m, ok := x.arm.(arm64.Mem); ok {
			m.Sym = n
			ops[i] = m
			continue
		}
		if x.kind == opRel {
			ops[i] = arm64.Lo12{Num: n, Disp: disp}
			continue
		}
		ops[i] = arm64.Sym{Num: n, Disp: disp}
		if sym := a.symbols[n]; sym.defined && sym.section == a.current && s.name != "adrp" {
			if disp != 0 {
				a.fail(x.off, "%s: a distance cannot be added to the label %s of the same section", s.name, x.text)
				return
			}
			ops[i] = arm64.Label(sym.label)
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

// is64ARM64 is is64 for arm64.
func is64ARM64(ops []arm64.Operand) bool {
	if len(ops) == 0 {
		return false
	}
	g, ok := ops[0].(arm64.GP)
	return ok && g.Width == arm64.W64
}
