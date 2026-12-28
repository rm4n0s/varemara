package dwarf

// The numbers of the table of frames (DWARF 5, section 6.4).
const (
	cfaAdvanceLoc       = 0x40 // with the distance in its low 6 bits
	cfaOffset           = 0x80 // with the register in its low 6 bits
	cfaRestore          = 0xc0 // with the register in its low 6 bits
	cfaNop              = 0x00
	cfaAdvanceLoc1      = 0x02
	cfaAdvanceLoc2      = 0x03
	cfaAdvanceLoc4      = 0x04
	cfaUndefined        = 0x07
	cfaDefCFA           = 0x0c
	cfaDefCFARegister   = 0x0d
	cfaDefCFAOffset     = 0x0e
	cfaDefCFAExpression = 0x0f
	cfaExpression       = 0x10 // the register is stored where an expression says
	opPlusUconst        = 0x23
)

// A machine has the numbers that the format gives the registers of a processor, and
// what the frames of its functions have in common.
type machine struct {
	fp, sp uint64
	aside  uint64   // what has the old stack pointer in the prologue of a wide frame
	ret    uint64   // the column of the return address
	saved  []uint64 // the registers of the caller that a function stores at fp, one behind the other
	entry  uint64   // how far the address of the frame is above sp when a function starts
	low    int64    // where the first of saved is, from fp
	kept   int64    // where a wide frame keeps the old stack pointer, from fp
	behind uint64   // how far the address of the frame is above that one
	pushed bool     // the first instruction pushes fp: it is in memory at the old stack pointer of a wide frame, always
}

var (
	amd64   = machine{fp: 6, sp: 7, aside: 11, ret: 16, saved: []uint64{6}, entry: 8, kept: -8, behind: 16, pushed: true}
	arm64   = machine{fp: 29, sp: 31, aside: 17, ret: 30, saved: []uint64{29, 30}, kept: 16}
	riscv64 = machine{fp: 8, sp: 2, aside: 28, ret: 1, saved: []uint64{8, 1}, low: -16, kept: -24}
)

func machineOf(p *Program) *machine {
	switch {
	case p.ARM64:
		return &arm64
	case p.RISCV64:
		return &riscv64
	}
	return &amd64
}

// above returns how far the address of the frame of the function is above the register
// of the frame.
func (f *Func) above(p *Program) int64 {
	if p.ARM64 || p.RISCV64 {
		return f.Above
	}
	return 16
}

// A cfa is the way that the address of the frame is found: a register and a
// distance from it, or, when expr is set, the word that a wide frame keeps and a
// distance from that.
type cfa struct {
	reg  uint64
	off  uint64
	expr bool
}

// rule returns how a frame rule finds the address of the frame of the function, and
// whether the registers of the caller are in memory at the register of the frame.
func (m *machine) rule(r FrameRule, f *Func, above int64) (c cfa, saved bool) {
	switch r {
	case RuleMoved:
		return cfa{reg: m.sp, off: uint64(f.Size)}, false
	case RulePushed:
		if m.pushed {
			return cfa{reg: m.sp, off: uint64(above)}, true
		}
		return cfa{reg: m.sp, off: uint64(f.Size)}, true
	case RuleFramed:
		return cfa{reg: m.fp, off: uint64(above)}, true
	case RuleSaved:
		return cfa{reg: m.aside, off: m.behind}, m.pushed // or stored behind it
	case RuleWide:
		return cfa{reg: m.fp, off: m.behind, expr: true}, true
	}
	return cfa{reg: m.sp, off: m.entry}, false
}

// writeFrames returns the section .debug_frame: the entry that every function
// shares, the entry of each function that has rules, and that of each piece of code
// where a stack begins.
func writeFrames(p *Program, funcs []Func) Section {
	m := machineOf(p)
	s := Section{Name: FrameSection}
	var b []byte

	// The common entry. Its identifier is all ones; the registers are those of the
	// caller, and the return address is at the address of the frame minus 8, or in
	// its register on arm64 and RISC-V.
	b = appendRoom(b)
	b = appendU32(b, 0xffffffff)
	b = append(b, 4, 0, 8, 0) // the version, no augmentation, the size of an address, of a segment selector
	b = appendULEB(b, 1)      // the unit of the distances of the code
	b = appendSLEB(b, -8)     // the unit of the distances of the data
	b = appendULEB(b, m.ret)
	b = append(b, cfaDefCFA)
	b = appendULEB(b, m.sp)
	b = appendULEB(b, m.entry)
	if m.entry > 0 {
		b = append(b, cfaOffset|byte(m.ret))
		b = appendULEB(b, 1)
	}
	b = padFrame(b)
	fillRoom(b, 0)

	entry := func(low, high uint64, instructions func(b []byte) []byte) {
		at := len(b)
		b = appendRoom(b)
		s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 4, Target: ToSection, Section: FrameSection})
		b = appendU32(b, 0) // the common entry, at the start of the section
		s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
		b = appendU64(b, low)
		b = appendU64(b, high-low)
		b = instructions(b)
		b = padFrame(b)
		fillRoom(b, at)
	}
	for _, f := range funcs {
		if len(f.Frame) > 0 {
			entry(f.Low, f.High, func(b []byte) []byte { return m.appendInstructions(b, &f, f.above(p)) })
		}
	}
	for _, at := range p.Starts {
		entry(at[0], at[1], func(b []byte) []byte { return appendULEB(append(b, cfaUndefined), m.ret) })
	}
	s.Data = b
	return s
}

// padFrame pads the last entry to a multiple of 8 bytes. The entries before it are
// padded, so it is the length of the section that counts.
func padFrame(b []byte) []byte {
	for len(b)%8 != 0 {
		b = append(b, cfaNop)
	}
	return b
}

// appendInstructions appends what moves the rules of the function along its
// code: from the rules of its first byte, which the common entry has, to those
// that each change names.
func (m *machine) appendInstructions(b []byte, f *Func, above int64) []byte {
	cur, saved := m.rule(RuleEntry, f, above)
	at := f.Low
	for _, c := range f.Frame {
		next, nextSaved := m.rule(c.Rule, f, above)
		if next == cur && nextSaved == saved {
			continue
		}
		if d := c.Off - at; d > 0 {
			b = appendAdvance(b, d)
			at = c.Off
		}
		switch {
		case next.expr:
			b = append(b, cfaDefCFAExpression)
			// The word that the frame keeps, and what is between it and the
			// address of the frame.
			expr := []byte{dwOpBreg0 + byte(m.fp)}
			expr = appendSLEB(expr, m.kept)
			expr = append(expr, dwOpDeref)
			if next.off > 0 {
				expr = append(expr, opPlusUconst)
				expr = appendULEB(expr, next.off)
			}
			b = appendULEB(b, uint64(len(expr)))
			b = append(b, expr...)
		case cur.expr || next.reg != cur.reg && next.off != cur.off:
			b = append(b, cfaDefCFA)
			b = appendULEB(b, next.reg)
			b = appendULEB(b, next.off)
		case next.reg != cur.reg:
			b = append(b, cfaDefCFARegister)
			b = appendULEB(b, next.reg)
		case next.off != cur.off:
			b = append(b, cfaDefCFAOffset)
			b = appendULEB(b, next.off)
		}
		for i, reg := range m.saved {
			at := above - m.low - 8*int64(i) // below the address of the frame
			switch {
			case !nextSaved && saved:
				b = append(b, cfaRestore|byte(reg))
			case !nextSaved || saved:
			case next.expr && !m.pushed: // which is no fixed distance from there
				expr := appendSLEB([]byte{dwOpBreg0 + byte(m.fp)}, m.low+8*int64(i))
				b = append(b, cfaExpression)
				b = appendULEB(b, reg)
				b = appendULEB(b, uint64(len(expr)))
				b = append(b, expr...)
			default:
				b = append(b, cfaOffset|byte(reg))
				b = appendULEB(b, uint64(at/8))
			}
		}
		cur, saved = next, nextSaved
	}
	return b
}

// appendAdvance appends the instruction that moves the address of the rules
// by d bytes.
func appendAdvance(b []byte, d uint64) []byte {
	switch {
	case d < 1<<6:
		return append(b, cfaAdvanceLoc|byte(d))
	case d < 1<<8:
		return append(b, cfaAdvanceLoc1, byte(d))
	case d < 1<<16:
		return appendU16(append(b, cfaAdvanceLoc2), uint16(d))
	}
	return appendU32(append(b, cfaAdvanceLoc4), uint32(d))
}
