package asm

import (
	"math"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/native/riscv64"
	"github.com/rm4n0s/varemara/internal/source"
)

// stmt is a label, a directive or an instruction. name is the full name of
// the label, the directive with its point, or the mnemonic with the "lock"
// or "rep" before it.
type stmt struct {
	kind stmtKind
	off  int
	name string
	args []operand
}

// stmtKind says what a statement is.
type stmtKind uint8

const (
	stmtLabel      stmtKind = iota
	stmtLocalLabel          // a label whose name starts with a point in the source
	stmtDirective
	stmtInstruction
)

// operand is an operand of an instruction or of a directive.
type operand struct {
	off  int
	kind operandKind
	op   amd64.Operand   // of an opReady and an opRel, whose symbol is not set
	arm  arm64.Operand   // the same in a file for arm64
	risc riscv64.Operand // and in one for RISC-V
	name string          // the full name of the symbol of an opName or an opRel; "" for a local name in data without a label before it
	text string          // the same name as the source has it, or the bytes of an opString
	num  uint64          // of an opInt, as 64 bits, the number added to an opName, and the segment of an opFar
	neg  bool            // the opInt has a minus
}

// operandKind says what an operand is.
type operandKind uint8

const (
	opReady  operandKind = iota // a register, or memory without a symbol
	opRel                       // [rel name + n], and in 32-bit code [name + ...]; for arm64 :lo12:name, also in an address
	opInt                       // a number
	opName                      // a name, with a number added to it in data
	opString                    // a string
	opFar                       // a number and a name with a colon between them, in 32-bit code
)

// sizes are the words for the size of a memory operand.
var sizes = map[string]amd64.Width{
	"byte": amd64.W8, "word": amd64.W16, "dword": amd64.W32, "qword": amd64.W64,
	"xmmword": amd64.W128, "ymmword": amd64.W256,
}

// parser turns the tokens of a file into statements. A line with a mistake
// gives one diagnostic, and its statement is left out.
type parser struct {
	file   *source.File
	diags  *source.Diagnostics
	toks   []token // the rest of the line
	scope  string  // the last ordinary label
	code32 bool    // a .code32 is in force
	arm64  bool    // the file is for arm64 (arm64.go)
	risc   bool    // the file is for RISC-V (riscv64.go)
	stmts  []stmt
}

// parse returns the statements of a file for the processor.
func parse(file *source.File, diags *source.Diagnostics, processor string) []stmt {
	l := lexer{file: file, src: file.Content, diags: diags, arm64: processor == ARM64}
	p := parser{file: file, diags: diags, arm64: processor == ARM64, risc: processor == RISCV64}
	for {
		toks, ok := l.line()
		if toks == nil {
			return p.stmts
		}
		if ok {
			p.toks = toks
			p.line()
		}
	}
}

// fail adds a diagnostic at an offset of the file and reports false.
func (p *parser) fail(off int, format string, args ...any) bool {
	p.diags.Add(p.file.Pos(off), format, args...)
	return false
}

// peek returns the next token, and next takes it. The end of the line stays.
func (p *parser) peek() token { return p.toks[0] }

func (p *parser) next() token {
	t := p.toks[0]
	if t.kind != tokEOL {
		p.toks = p.toks[1:]
	}
	return t
}

// accept takes the next token when it is the sign s.
func (p *parser) accept(s string) bool {
	if t := p.peek(); t.kind == tokPunct && t.text == s {
		p.next()
		return true
	}
	return false
}

// reserved says what a name means to the assembler, or "" for a name that is
// free for a label.
func (p *parser) reserved(name string) string {
	if p.arm64 {
		return reservedARM64(name)
	}
	if p.risc {
		return reservedRISCV64(name)
	}
	if _, ok := amd64.LookupReg(name); ok {
		return "a register"
	}
	if _, ok := sizes[name]; ok {
		return "a size"
	}
	if name == "rel" {
		return "a word of the assembler"
	}
	return ""
}

// line reads a line: any number of labels, and then a directive, an
// instruction or nothing.
func (p *parser) line() {
	for {
		t := p.next()
		if t.kind == tokEOL {
			return
		}
		if t.kind != tokName {
			p.fail(t.off, "unexpected %s, expected a label, a directive or an instruction", t)
			return
		}
		if p.accept(":") {
			if !p.label(t) {
				return
			}
			continue
		}
		s := stmt{kind: stmtInstruction, off: t.off, name: t.text}
		ok := false
		if strings.HasPrefix(t.text, ".") {
			s.kind = stmtDirective
			d, known := directives[t.text]
			mode := d == dirCode32 || d == dirCode64
			if !known || mode && (p.arm64 || p.risc) {
				p.fail(t.off, "unknown directive %s", t.text)
				return
			}
			if mode {
				p.code32 = d == dirCode32
			}
			s.args, ok = p.operands(p.dataOperand)
		} else if p.arm64 {
			if !arm64.IsInstruction(t.text) {
				p.fail(t.off, "unknown instruction %s", t.text)
				return
			}
			s.args, ok = p.operands(p.operandARM64)
		} else if p.risc {
			if !riscv64.IsInstruction(t.text) {
				p.fail(t.off, "unknown instruction %s", t.text)
				return
			}
			s.args, ok = p.operands(func() (operand, bool) { return p.operandRISCV64(t.text) })
		} else {
			if n := p.peek(); (t.text == "lock" || t.text == "rep") && n.kind == tokName {
				s.name += " " + p.next().text
			}
			if !amd64.IsInstruction(strings.TrimPrefix(s.name, "lock ")) {
				p.fail(t.off, "unknown instruction %s", s.name)
				return
			}
			s.args, ok = p.operands(p.operand)
		}
		if ok {
			p.stmts = append(p.stmts, s)
		}
		return
	}
}

// label adds the label t.
func (p *parser) label(t token) bool {
	if what := p.reserved(t.text); what != "" {
		return p.fail(t.off, "%s is %s and cannot be a label", t.text, what)
	}
	if !strings.HasPrefix(t.text, ".") {
		p.scope = t.text
		p.stmts = append(p.stmts, stmt{kind: stmtLabel, off: t.off, name: t.text})
		return true
	}
	name, ok := p.fullName(t)
	if ok {
		p.stmts = append(p.stmts, stmt{kind: stmtLocalLabel, off: t.off, name: name})
	}
	return ok
}

// noScope is the diagnostic for a local label that belongs to none.
const noScope = "the local label %s has no ordinary label before it"

// fullName returns the name of a symbol: a name that starts with a point
// belongs to the last ordinary label.
func (p *parser) fullName(t token) (string, bool) {
	if !strings.HasPrefix(t.text, ".") {
		return t.text, true
	}
	if p.scope == "" {
		return "", p.fail(t.off, noScope, t.text)
	}
	return p.scope + t.text, true
}

// operands reads operands with commas between them up to the end of the
// line.
func (p *parser) operands(read func() (operand, bool)) ([]operand, bool) {
	if p.peek().kind == tokEOL {
		return nil, true
	}
	var list []operand
	for {
		o, ok := read()
		if !ok {
			return nil, false
		}
		list = append(list, o)
		if t := p.peek(); t.kind == tokEOL {
			return list, true
		} else if !p.accept(",") {
			return nil, p.fail(t.off, "unexpected %s after an operand", t)
		}
	}
}

// dataOperand reads an operand of a directive: a number, a string, or a name
// with a number added to it.
func (p *parser) dataOperand() (operand, bool) {
	t := p.peek()
	switch t.kind {
	case tokString:
		p.next()
		return operand{off: t.off, kind: opString, text: t.text}, true
	case tokName:
		p.next()
		if what := p.reserved(t.text); what != "" {
			return operand{}, p.fail(t.off, "%s is %s and cannot be a name", t.text, what)
		}
		name := t.text
		if strings.HasPrefix(name, ".") {
			name = "" // the name of a section, or a mistake
			if p.scope != "" {
				name = p.scope + t.text
			}
		}
		add, ok := p.sum()
		return operand{off: t.off, kind: opName, name: name, text: t.text, num: uint64(add)}, ok
	}
	return p.number()
}

// number reads a number with an optional sign.
func (p *parser) number() (operand, bool) {
	start := p.peek()
	neg := p.accept("-")
	t := p.next()
	if t.kind != tokInt {
		return operand{}, p.fail(t.off, "unexpected %s, expected an operand", t)
	}
	if !neg {
		return operand{off: start.off, kind: opInt, num: t.num}, true
	}
	if t.num > 1<<63 {
		return operand{}, p.fail(start.off, "the number -%s does not fit in 64 bits", t.text)
	}
	return operand{off: start.off, kind: opInt, num: -t.num, neg: t.num != 0}, true
}

// numberOrFar reads a number, or in 32-bit code a segment and a name in it.
func (p *parser) numberOrFar() (operand, bool) {
	o, ok := p.number()
	if !ok || !p.code32 || !p.accept(":") {
		return o, ok
	}
	t := p.next()
	if t.kind != tokName || p.reserved(t.text) != "" {
		return operand{}, p.fail(t.off, "unexpected %s after the segment, expected a name", t)
	}
	if o.num > math.MaxUint16 {
		return operand{}, p.fail(o.off, "the number of a segment is from 0 to %d", math.MaxUint16)
	}
	name, ok := p.fullName(t)
	return operand{off: o.off, kind: opFar, name: name, text: t.text, num: o.num}, ok
}

// sum reads the numbers that are added to a name or a register, each with
// its sign, and returns what they are together: a number of 32 bits.
func (p *parser) sum() (int32, bool) {
	var sum int64
	for {
		sign := p.peek()
		if sign.text != "+" && sign.text != "-" || sign.kind != tokPunct {
			return int32(sum), true
		}
		p.next()
		t := p.next()
		if t.kind != tokInt {
			return 0, p.fail(t.off, "unexpected %s, expected a number", t)
		}
		if !addTo(&sum, t.num, sign.text == "-", false) {
			return 0, p.fail(t.off, "the distance does not fit in 32 bits with a sign")
		}
	}
}

// addTo adds n to sum, or takes it away, and reports whether the result fits
// in 32 bits with a sign. The sum before did, so nothing wraps around into them.
// The number may be an address in the upper half of the 64 bits, which stands for
// a negative one. With high, for 32-bit code, the result may also be an address in
// the upper half of the 32 bits.
func addTo(sum *int64, n uint64, minus, high bool) bool {
	v := int64(n)
	if minus {
		v = -v
	}
	limit := int64(math.MaxInt32)
	if high {
		limit = math.MaxUint32
	}
	*sum += v
	return math.MinInt32 <= *sum && *sum <= limit
}

// operand reads an operand of an instruction.
func (p *parser) operand() (operand, bool) {
	t := p.peek()
	if t.kind == tokPunct && t.text == "[" {
		return p.memory(t.off, 0)
	}
	if t.kind != tokName {
		if t.kind == tokString {
			return operand{}, p.fail(t.off, "an instruction takes no string")
		}
		return p.numberOrFar()
	}
	p.next()
	if r, ok := amd64.LookupReg(t.text); ok {
		return operand{off: t.off, op: r}, true
	}
	if w, ok := sizes[t.text]; ok {
		if n := p.peek(); n.kind != tokPunct || n.text != "[" {
			return operand{}, p.fail(n.off, "unexpected %s, expected [ after %s", n, t.text)
		}
		return p.memory(t.off, w)
	}
	if t.text == "rel" {
		return operand{}, p.fail(t.off, "rel stands in brackets: [rel name]")
	}
	name, ok := p.fullName(t)
	return operand{off: t.off, kind: opName, name: name, text: t.text}, ok
}

// memory reads an operand in memory from its bracket on. It starts at off,
// and size is what the word before it says.
func (p *parser) memory(off int, size amd64.Width) (operand, bool) {
	p.next()
	if t := p.peek(); t.kind == tokName && t.text == "rel" {
		p.next()
		if p.code32 {
			return operand{}, p.fail(t.off, "32-bit code has no addresses relative to an instruction: write [name]")
		}
		return p.relative(off, size)
	}
	m := amd64.MemB(amd64.NoReg, 0)
	scaled := false // the index has its scale written out
	var sym operand // the name in an address of 32-bit code
	width := amd64.W64
	if p.code32 {
		width = amd64.W32
	}
	var sum int64
	for first := true; ; first = false {
		sign := p.peek()
		minus := false
		switch {
		case p.accept("-"):
			minus = true
		case p.accept("+") || first:
		case p.accept("]"):
			m.Disp = int32(sum)
			if m.Index == amd64.RSP && !scaled {
				// rsp cannot be an index, and the order of two registers
				// makes no difference.
				m.Base, m.Index = m.Index, m.Base
			}
			sym.off, sym.op = off, amd64.Ptr{Size: size, Mem: m}
			return sym, true
		default:
			return operand{}, p.fail(sign.off, "unexpected %s in an address, expected +, - or ]", sign)
		}
		t := p.next()
		if t.kind == tokInt {
			if !addTo(&sum, t.num, minus, p.code32) {
				return operand{}, p.fail(t.off, "the displacement does not fit in 32 bits with a sign")
			}
			continue
		}
		if t.kind != tokName {
			return operand{}, p.fail(t.off, "unexpected %s in an address, expected a register or a number", t)
		}
		reg, ok := amd64.LookupReg(t.text)
		if !ok && p.code32 && sym.kind != opRel && !minus {
			if what := p.reserved(t.text); what != "" {
				return operand{}, p.fail(t.off, "%s is %s and cannot be a name", t.text, what)
			}
			sym.kind, sym.text = opRel, t.text
			if sym.name, ok = p.fullName(t); !ok {
				return operand{}, false
			}
			continue
		}
		if !ok && p.code32 {
			return operand{}, p.fail(t.off, "an address has at most one name, which is added")
		}
		if !ok {
			return operand{}, p.fail(t.off, "%s is no register: the memory at a name is [rel %s]", t.text, t.text)
		}
		gp, ok := reg.(amd64.GP)
		if !ok || gp.Width != width {
			return operand{}, p.fail(t.off, "an address is made of %d-bit registers, not of %s", 8*width, t.text)
		}
		if minus {
			return operand{}, p.fail(sign.off, "a register cannot be subtracted in an address")
		}
		if !p.accept("*") {
			switch {
			case m.Base == amd64.NoReg:
				m.Base = gp.Reg
			case m.Index == amd64.NoReg:
				m.Index = gp.Reg
			default:
				return operand{}, p.fail(t.off, "an address has at most two registers")
			}
			continue
		}
		n := p.next()
		if n.kind != tokInt {
			return operand{}, p.fail(n.off, "unexpected %s, expected the scale 1, 2, 4 or 8", n)
		}
		if n.num != 1 && n.num != 2 && n.num != 4 && n.num != 8 {
			return operand{}, p.fail(n.off, "the scale of an index is 1, 2, 4 or 8")
		}
		if scaled {
			return operand{}, p.fail(t.off, "only one register of an address has a scale")
		}
		if m.Index != amd64.NoReg {
			return operand{}, p.fail(t.off, "an address has at most two registers")
		}
		m.Index, m.Scale, scaled = gp.Reg, uint8(n.num), true
	}
}

// relative reads the rest of [rel name + n].
func (p *parser) relative(off int, size amd64.Width) (operand, bool) {
	t := p.next()
	if t.kind != tokName || p.reserved(t.text) != "" {
		return operand{}, p.fail(t.off, "unexpected %s after rel, expected a name", t)
	}
	name, ok := p.fullName(t)
	if !ok {
		return operand{}, false
	}
	disp, ok := p.sum()
	if !ok {
		return operand{}, false
	}
	if n := p.peek(); !p.accept("]") {
		return operand{}, p.fail(n.off, "unexpected %s in an address, expected +, - or ]", n)
	}
	m := amd64.MemB(amd64.NoReg, disp)
	return operand{off: off, kind: opRel, op: amd64.Ptr{Size: size, Mem: m}, name: name, text: t.text}, true
}

// String returns the operand of a directive as a diagnostic names it.
func (o operand) String() string {
	switch {
	case o.kind == opString:
		return "a string"
	case o.kind == opName:
		return "the name " + o.text
	case o.neg:
		return strconv.FormatInt(int64(o.num), 10)
	}
	return strconv.FormatUint(o.num, 10)
}
