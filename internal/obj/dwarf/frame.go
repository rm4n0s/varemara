package dwarf

// The numbers of the table of frames (DWARF 5, section 6.4) and the registers
// of x86-64 that its rules name.
const (
	cfaAdvanceLoc          = 0x40 // with the distance in its low 6 bits
	cfaOffset              = 0x80 // with the register in its low 6 bits
	cfaRestore             = 0xc0 // with the register in its low 6 bits
	cfaNop                 = 0x00
	cfaAdvanceLoc1         = 0x02
	cfaAdvanceLoc2         = 0x03
	cfaAdvanceLoc4         = 0x04
	cfaDefCFA              = 0x0c
	cfaDefCFARegister      = 0x0d
	cfaDefCFAOffset        = 0x0e
	cfaDefCFAExpression    = 0x0f
	opBreg6                = 0x76 // DW_OP_breg0 + 6: rbp plus a number
	opDeref                = 0x06
	opPlusUconst           = 0x23
	regRBP, regRSP, regR11 = 6, 7, 11
	regReturn              = 16 // the column of the return address
)

// A cfa is the way that the address of the frame is found: a register and a
// distance from it, or, when expr is set, the word below rbp and a distance
// from that.
type cfa struct {
	reg  uint64
	off  uint64
	expr bool
}

// rule returns how a frame rule finds the address of the frame, and whether
// the caller's rbp is in memory below it (it is, but while the function has
// not pushed it).
func (r FrameRule) rule() (c cfa, saved bool) {
	switch r {
	case RulePushed:
		return cfa{reg: regRSP, off: 16}, true
	case RuleFramed:
		return cfa{reg: regRBP, off: 16}, true
	case RuleSaved:
		return cfa{reg: regR11, off: 16}, true
	case RuleWide:
		return cfa{reg: regRBP, off: 16, expr: true}, true
	}
	return cfa{reg: regRSP, off: 8}, false
}

// writeFrames returns the section .debug_frame: the entry that every function
// shares, and the entry of each function that has rules.
func writeFrames(funcs []Func) Section {
	s := Section{Name: FrameSection}
	var b []byte

	// The common entry. Its identifier is all ones; the return address is at
	// the address of the frame minus 8; rbp is the one of the caller.
	b = appendRoom(b)
	b = appendU32(b, 0xffffffff)
	b = append(b, 4, 0, 8, 0) // the version, no augmentation, the size of an address, of a segment selector
	b = appendULEB(b, 1)      // the unit of the distances of the code
	b = appendSLEB(b, -8)     // the unit of the distances of the data
	b = appendULEB(b, regReturn)
	b = append(b, cfaDefCFA)
	b = appendULEB(b, regRSP)
	b = appendULEB(b, 8)
	b = append(b, cfaOffset|regReturn)
	b = appendULEB(b, 1)
	b = padFrame(b)
	fillRoom(b, 0)

	for _, f := range funcs {
		if len(f.Frame) == 0 {
			continue
		}
		at := len(b)
		b = appendRoom(b)
		s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 4, Target: ToSection, Section: FrameSection})
		b = appendU32(b, 0) // the common entry, at the start of the section
		s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
		b = appendU64(b, f.Low)
		b = appendU64(b, f.High-f.Low)
		b = appendInstructions(b, f)
		b = padFrame(b)
		fillRoom(b, at)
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
func appendInstructions(b []byte, f Func) []byte {
	cur, saved := RuleEntry.rule()
	at := f.Low
	for _, c := range f.Frame {
		next, nextSaved := c.Rule.rule()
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
			// The word below rbp, which is what rsp was behind the push of
			// rbp, and the 16 bytes up to the address of the frame.
			expr := []byte{opBreg6}
			expr = appendSLEB(expr, -8)
			expr = append(expr, opDeref, opPlusUconst)
			expr = appendULEB(expr, next.off)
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
		switch {
		case nextSaved && !saved:
			b = append(b, cfaOffset|regRBP)
			b = appendULEB(b, 2) // at the address of the frame minus 16
		case !nextSaved && saved:
			b = append(b, cfaRestore|regRBP)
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
