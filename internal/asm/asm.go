package asm

import (
	"bytes"
	"math/bits"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/source"
)

// Object is what the assembler makes of one .s file. The numbers of sections
// and symbols are their positions in the slices.
type Object struct {
	// Sections has the sections that hold something or have a label: .text,
	// and then the others in the order in which the file names them.
	Sections []Section
	// Symbols has the ordinary labels of the file in their order, and then
	// what else the Relocs need: the names that the file does not define, and
	// local labels, whose names have the ordinary label before them:
	// main.loop.
	Symbols []Symbol
	// Relocs are the places that wait for an address, by section and offset.
	Relocs []Reloc
}

// Section is a section of an Object.
type Section struct {
	Name string
	// Data holds the bytes. It is nil for .bss, which has only a Size.
	Data []byte
	// Size is the number of bytes.
	Size uint64
	// Align is the largest alignment that the file asks for, at least 1. The
	// address of the section must be a multiple of it.
	Align int
	// Code says that the section holds instructions.
	Code bool
}

// Undefined is the section of a symbol that the file uses and does not
// define.
const Undefined = -1

// Symbol is a name with a place in a section, or one that another file has
// to define.
type Symbol struct {
	Name    string
	Section int // Undefined for a name that the file does not define
	Offset  uint64
	// Size is the number of bytes up to the next ordinary label of the
	// section or to its end, without the padding of an .align. It is 0 for a
	// local label and for an undefined name.
	Size uint64
	// Global says that the file has a .global for the label, so that other
	// files can use it.
	Global bool
}

// Reloc is a place in a section that holds zeros until the address of a
// symbol is known. The meaning of its fields is that of amd64.Fixup.
type Reloc struct {
	Section int
	Offset  uint64
	Kind    amd64.FixKind
	Branch  bool
	Symbol  int
	Addend  int64
}

// directive is a directive of the assembler.
type directive uint8

const (
	dirText directive = iota
	dirROData
	dirData
	dirBSS
	dirSection
	dirGlobal
	dirByte
	dirWord
	dirLong
	dirQuad
	dirASCII
	dirASCIZ
	dirZero
	dirAlign
	dirCode32
	dirCode64
)

// directives holds every directive by its name.
var directives = map[string]directive{
	".text": dirText, ".rodata": dirROData, ".data": dirData, ".bss": dirBSS,
	".section": dirSection, ".global": dirGlobal,
	".byte": dirByte, ".word": dirWord, ".long": dirLong, ".quad": dirQuad,
	".ascii": dirASCII, ".asciz": dirASCIZ, ".zero": dirZero, ".align": dirAlign,
	".code32": dirCode32, ".code64": dirCode64,
}

const (
	maxSection = 1 << 30 // the bytes of a section: every distance in it has 32 bits
	maxAlign   = 4096    // a page: a file that is loaded keeps no larger alignment
)

// section is a section while it is filled.
type section struct {
	name  string
	buf   amd64.Buf // all but .bss
	size  int       // of .bss
	align int
	code  bool
	last  *symbol // the last ordinary label, whose size is not known yet
	// The padding of the last .align, or of several in a row, lies between
	// these two offsets.
	padStart, padEnd int
}

// isBSS reports whether the section holds zeros alone, which are not
// written to a file.
func (s *section) isBSS() bool { return s.name == ".bss" || strings.HasPrefix(s.name, ".bss.") }

// isText reports whether the section is for instructions by its name.
func (s *section) isText() bool { return s.name == ".text" || strings.HasPrefix(s.name, ".text.") }

// len returns the number of bytes in the section so far.
func (s *section) len() int {
	if s.isBSS() {
		return s.size
	}
	return s.buf.Len()
}

// symbol is a symbol while the file is assembled.
type symbol struct {
	name    string
	defined bool
	local   bool // a local label
	global  bool
	off     int // where it is defined in the file
	section int
	label   amd64.Label // in the buffer of its section
	at      int         // the offset in the section
	size    int
	number  int // the number in the Object, or -1
}

// assembler turns statements into an Object, in two passes: the first finds
// the labels, so that the second knows which names are in its own section.
type assembler struct {
	file     *source.File
	diags    *source.Diagnostics
	sections []*section
	symbols  []*symbol
	byName   map[string]int32 // the positions in symbols
	current  int              // the section that is filled
	code32   bool             // a .code32 is in force
	limit    int              // the most bytes of a section
}

// Assemble assembles the .s file, which is in a source.Set, and returns the
// result. Mistakes are added to diags; after one the result is nil.
func Assemble(file *source.File, diags *source.Diagnostics) *Object {
	return assembleWithin(file, diags, maxSection)
}

// assembleWithin is Assemble with another limit for the bytes of a section.
func assembleWithin(file *source.File, diags *source.Diagnostics, limit int) *Object {
	before := diags.Len()
	a := &assembler{file: file, diags: diags, byName: map[string]int32{}, limit: limit}
	stmts := parse(file, diags)
	a.current = a.section(".text")
	for _, s := range stmts {
		a.declare(s)
	}
	for _, s := range stmts {
		if s.kind == stmtDirective && directives[s.name] == dirGlobal {
			a.makeGlobal(s)
		}
	}
	a.current = a.section(".text")
	for _, s := range stmts {
		a.statement(s)
	}
	if diags.Len() > before {
		return nil
	}
	return a.object()
}

// fail adds a diagnostic at an offset of the file.
func (a *assembler) fail(off int, format string, args ...any) {
	a.diags.Add(a.file.Pos(off), format, args...)
}

// section returns the number of the section with that name, and makes it when
// it is new.
func (a *assembler) section(name string) int {
	for i, s := range a.sections {
		if s.name == name {
			return i
		}
	}
	a.sections = append(a.sections, &section{name: name, align: 1})
	return len(a.sections) - 1
}

// sectionOf returns the name of the section that a directive switches to, or
// "" for another directive or one with a mistake.
func sectionOf(s stmt) string {
	switch directives[s.name] {
	case dirText, dirROData, dirData, dirBSS:
		if len(s.args) == 0 {
			return s.name
		}
	case dirSection:
		if len(s.args) == 1 && s.args[0].kind == opName && s.args[0].num == 0 {
			return s.args[0].text
		}
	}
	return ""
}

// declare is the first pass over a statement: it gives the labels their
// sections.
func (a *assembler) declare(s stmt) {
	switch s.kind {
	case stmtDirective:
		if name := sectionOf(s); name != "" {
			a.current = a.section(name)
		}
	case stmtLabel, stmtLocalLabel:
		if n, ok := a.byName[s.name]; ok {
			a.fail(s.off, "the label %s is defined twice, first on line %d", s.name, a.file.Line(a.file.Pos(a.symbols[n].off)))
			return
		}
		a.byName[s.name] = int32(len(a.symbols))
		a.symbols = append(a.symbols, &symbol{
			name:    s.name,
			defined: true,
			local:   s.kind == stmtLocalLabel,
			off:     s.off,
			section: a.current,
			label:   a.sections[a.current].buf.NewLabel(),
			number:  -1,
		})
	}
}

// makeGlobal does a .global. It comes between the passes, since the
// directive may stand before the label.
func (a *assembler) makeGlobal(s stmt) {
	if len(s.args) == 0 {
		a.fail(s.off, ".global takes the names of labels")
	}
	for _, x := range s.args {
		if x.kind != opName || x.num != 0 {
			a.fail(x.off, ".global takes the names of labels, not %s", x)
			continue
		}
		n, ok := a.byName[x.name]
		switch {
		case strings.HasPrefix(x.text, "."):
			a.fail(x.off, "the local label %s cannot be global", x.text)
		case !ok:
			a.fail(x.off, "undefined: %s", x.text)
		default:
			a.symbols[n].global = true
		}
	}
}

// symbol returns the number of the symbol that the operand names. A name that
// the file does not define becomes an undefined symbol; a local label has to
// be defined.
func (a *assembler) symbol(x operand) (int32, bool) {
	if x.name == "" {
		a.fail(x.off, noScope, x.text)
		return 0, false
	}
	n, ok := a.byName[x.name]
	if !ok {
		if strings.HasPrefix(x.text, ".") {
			a.fail(x.off, "undefined: %s", x.text)
			return 0, false
		}
		n = int32(len(a.symbols))
		a.byName[x.name] = n
		a.symbols = append(a.symbols, &symbol{name: x.name, number: -1})
	}
	return n, true
}

// statement is the second pass over a statement: it writes the bytes.
func (a *assembler) statement(s stmt) {
	sec := a.sections[a.current]
	switch s.kind {
	case stmtLabel, stmtLocalLabel:
		sym := a.symbols[a.byName[s.name]]
		if sym.off != s.off {
			return // the second definition, which has its diagnostic
		}
		sym.at = sec.len()
		if !sec.isBSS() {
			sec.buf.Bind(sym.label)
		}
		if !sym.local {
			sec.endSymbol()
			sec.last = sym
			sec.padStart = sym.at // padding from here on is not of what was before
		}
	case stmtDirective:
		a.directive(sec, s)
	case stmtInstruction:
		a.instruction(sec, s)
	}
}

// endSymbol gives the last ordinary label of the section its size, before
// another one takes its place and at the end of the file.
func (s *section) endSymbol() {
	if s.last == nil {
		return
	}
	end := s.len()
	if end == s.padEnd && s.padStart >= s.last.at {
		end = s.padStart
	}
	s.last.size = end - s.last.at
}

// instruction writes an instruction.
func (a *assembler) instruction(sec *section, s stmt) {
	if sec.name == ".rodata" || sec.name == ".data" || sec.isBSS() {
		a.fail(s.off, "an instruction in %s: a .text is missing before it", sec.name)
		return
	}
	ops := make([]amd64.Operand, len(s.args))
	for i, x := range s.args {
		switch x.kind {
		case opReady:
			ops[i] = x.op
		case opInt:
			if x.num > 1<<63-1 && !x.neg && !is64(ops[:i]) {
				a.fail(x.off, "%s: the number %d does not fit", s.name, x.num)
				return
			}
			ops[i] = amd64.Imm(x.num)
		case opRel:
			n, ok := a.symbol(x)
			if !ok {
				return
			}
			p := x.op.(amd64.Ptr)
			p.Mem.Sym = n
			ops[i] = p
		case opFar:
			n, ok := a.symbol(x)
			if !ok {
				return
			}
			ops[i] = amd64.Far{Segment: uint16(x.num), Sym: n}
		case opName:
			n, ok := a.symbol(x)
			if !ok {
				return
			}
			ops[i] = amd64.Sym(n)
			if sym := a.symbols[n]; sym.defined && sym.section == a.current && amd64.IsBranch(s.name) {
				ops[i] = sym.label
			}
		}
	}
	sec.code = true
	if !a.room(sec, s.off, 0) {
		return
	}
	sec.buf.SetBits32(a.code32)
	err := sec.buf.Encode(s.name, ops...)
	if err == nil {
		return
	}
	// The instruction is known, so what is left is a wrong operand.
	off, msg := s.off, err.Error()
	if appErr, ok := errors.FromError(err); ok {
		for i, x := range s.args {
			if appErr.Metadata["operand"] == i {
				off = x.off
			}
		}
	}
	a.fail(off, "%s", msg)
}

// is64 reports whether the first operand has 64 bits, so that a number after
// it may be written as one of 64 bits without a sign.
func is64(ops []amd64.Operand) bool {
	if len(ops) == 0 {
		return false
	}
	switch o := ops[0].(type) {
	case amd64.GP:
		return o.Width == amd64.W64
	case amd64.Ptr:
		return o.Size == amd64.W64
	}
	return false
}

// room reports whether n more bytes fit in the section.
func (a *assembler) room(sec *section, off, n int) bool {
	if sec.len()+n > a.limit {
		a.fail(off, "the section %s has more than 1 GB", sec.name)
		return false
	}
	return true
}

// directive does a directive.
func (a *assembler) directive(sec *section, s stmt) {
	dir := directives[s.name]
	switch dir {
	case dirText, dirROData, dirData, dirBSS, dirSection:
		name := sectionOf(s)
		switch {
		case name != "":
			a.current = a.section(name)
		case dir == dirSection:
			a.fail(s.off, ".section takes the name of a section")
		default:
			a.fail(s.args[0].off, "%s takes no operands", s.name)
		}

	case dirByte:
		a.numbers(sec, s, amd64.W8)
	case dirWord:
		a.numbers(sec, s, amd64.W16)
	case dirLong:
		a.numbers(sec, s, amd64.W32)
	case dirQuad:
		a.numbers(sec, s, amd64.W64)

	case dirASCII, dirASCIZ:
		if !a.holdsData(sec, s) {
			return
		}
		if len(s.args) == 0 {
			a.fail(s.off, "%s takes strings", s.name)
		}
		for _, x := range s.args {
			if x.kind != opString {
				a.fail(x.off, "%s takes strings, not %s", s.name, x)
				continue
			}
			if !a.room(sec, x.off, len(x.text)+1) {
				return
			}
			sec.buf.Code = append(sec.buf.Code, x.text...)
			if dir == dirASCIZ {
				sec.buf.Code = append(sec.buf.Code, 0)
			}
		}

	case dirCode32, dirCode64:
		if len(s.args) > 0 {
			a.fail(s.args[0].off, "%s takes no operands", s.name)
			return
		}
		a.code32 = dir == dirCode32

	case dirZero:
		n, ok := a.one(s, "the number of bytes")
		if !ok {
			return
		}
		if few := int(min(n, uint64(a.limit)+1)); a.room(sec, s.off, few) {
			sec.pad(few, 0)
		}

	case dirAlign:
		n, ok := a.one(s, "a power of two")
		if !ok {
			return
		}
		if bits.OnesCount64(n) != 1 || n > maxAlign {
			a.fail(s.args[0].off, ".align takes a power of two from 1 to %d, not %s", maxAlign, s.args[0])
			return
		}
		sec.align = max(sec.align, int(n))
		start := sec.len()
		gap := -start & (int(n) - 1)
		if !a.room(sec, s.off, gap) {
			return
		}
		fill := byte(0)
		if sec.code || sec.isText() {
			fill = 0x90 // the processor may run through it
		}
		sec.pad(gap, fill)
		if start != sec.padEnd {
			sec.padStart = start // else the padding of the .align before goes on
		}
		sec.padEnd = start + gap
	}
}

// one returns the operand of a directive that takes one number.
func (a *assembler) one(s stmt, what string) (uint64, bool) {
	if len(s.args) != 1 {
		a.fail(s.off, "%s takes one number, %s", s.name, what)
		return 0, false
	}
	if x := s.args[0]; x.kind != opInt || x.neg {
		a.fail(x.off, "%s takes %s, not %s", s.name, what, x)
		return 0, false
	}
	return s.args[0].num, true
}

// pad adds n bytes with the value fill.
func (s *section) pad(n int, fill byte) {
	if s.isBSS() {
		s.size += n
		return
	}
	s.buf.Code = append(s.buf.Code, bytes.Repeat([]byte{fill}, n)...)
}

// holdsData reports whether the section can hold bytes.
func (a *assembler) holdsData(sec *section, s stmt) bool {
	if sec.isBSS() {
		a.fail(s.off, "%s in %s, which holds zeros alone: use .zero", s.name, sec.name)
		return false
	}
	return true
}

// numbers writes the numbers and addresses of .byte, .word, .long and .quad,
// each with w bytes.
func (a *assembler) numbers(sec *section, s stmt, w amd64.Width) {
	if !a.holdsData(sec, s) {
		return
	}
	if len(s.args) == 0 {
		a.fail(s.off, "%s takes numbers", s.name)
	}
	for _, x := range s.args {
		if !a.room(sec, x.off, int(w)) {
			return
		}
		at := sec.buf.Len()
		v := x.num
		switch x.kind {
		case opInt:
			if !fits(x, w) {
				a.fail(x.off, "the number %s does not fit in %d bits", x, 8*w)
				continue
			}
		case opName:
			if w < amd64.W32 {
				a.fail(x.off, "an address does not fit in %s: use .quad, or .long for one below 4 GB", s.name)
				continue
			}
			n, ok := a.symbol(x)
			if !ok {
				continue
			}
			kind := amd64.Abs64
			if w == amd64.W32 {
				kind = amd64.Abs32
			}
			sec.buf.Fixups = append(sec.buf.Fixups, amd64.Fixup{Offset: int32(at), Kind: kind, Sym: n, Addend: int64(v)})
			v = 0
		default:
			a.fail(x.off, "%s takes numbers, not %s: use .ascii", s.name, x)
			continue
		}
		for range w {
			sec.buf.Code = append(sec.buf.Code, byte(v))
			v >>= 8
		}
	}
}

// fits reports whether the number fits in w bytes, with or without a sign.
func fits(x operand, w amd64.Width) bool {
	if w == amd64.W64 {
		return true
	}
	if x.neg {
		return int64(x.num) >= -1<<(8*w-1)
	}
	return x.num < 1<<(8*w)
}

// object returns the result: what refers to the section it is in is filled
// in, and everything else becomes a Reloc.
func (a *assembler) object() *Object {
	obj := &Object{}
	numbers := make([]int, len(a.sections)) // the number of each section in obj
	for i, s := range a.sections {
		s.endSymbol()
		used := s.len() > 0
		for _, sym := range a.symbols {
			used = used || sym.defined && sym.section == i
		}
		if !used {
			continue
		}
		numbers[i] = len(obj.Sections)
		obj.Sections = append(obj.Sections, Section{
			Name: s.name, Data: s.buf.Code, Size: uint64(s.len()), Align: s.align, Code: s.code,
		})
	}
	add := func(sym *symbol) {
		sym.number = len(obj.Symbols)
		res := Symbol{Name: sym.name, Section: Undefined}
		if sym.defined {
			res.Section = numbers[sym.section]
			res.Offset, res.Size, res.Global = uint64(sym.at), uint64(sym.size), sym.global
		}
		obj.Symbols = append(obj.Symbols, res)
	}
	for _, sym := range a.symbols {
		if sym.defined && !sym.local {
			add(sym)
		}
	}
	for i, s := range a.sections {
		for _, f := range s.buf.Fixups {
			sym := a.symbols[f.Sym]
			// A distance too large for the instruction stays a Reloc, so that
			// whoever joins the objects reports it like any other.
			if f.Kind == amd64.Rel32 && sym.defined && sym.section == i && f.Apply(s.buf.Code, uint64(f.Offset), uint64(sym.at)) {
				continue
			}
			if sym.number < 0 {
				add(sym)
			}
			obj.Relocs = append(obj.Relocs, Reloc{
				Section: numbers[i], Offset: uint64(f.Offset), Kind: f.Kind, Branch: f.Branch, Symbol: sym.number, Addend: f.Addend,
			})
		}
	}
	return obj
}
