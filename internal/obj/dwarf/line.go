package dwarf

// The numbers of the table of lines (DWARF 5, section 6.2).
const (
	lnsCopy           = 1
	lnsAdvancePC      = 2
	lnsAdvanceLine    = 3
	lnsSetFile        = 4
	lnsNegateStmt     = 6
	lnsSetPrologueEnd = 10

	lneEndSequence = 1
	lneSetAddress  = 2

	lnctPath           = 1
	lnctDirectoryIndex = 2

	// The special opcodes: an opcode from lineOpcodeBase on moves the address
	// and the line together.
	lineBase       = -5
	lineRange      = 14
	lineOpcodeBase = 13
)

// standardLengths is the number of arguments of the standard opcodes 1 to 12.
var standardLengths = [lineOpcodeBase - 1]byte{0, 1, 1, 1, 1, 0, 0, 0, 1, 0, 0, 1}

// writeLines returns the section .debug_line: the header, and a sequence for
// each function that has lines. A debugger finds the function of an address by
// its sequence, so the bytes between two functions have no line.
func writeLines(funcs []Func, files *fileTable) Section {
	s := Section{Name: LineSection}
	var b []byte
	b = appendU32(b, 0) // the length of the table, filled in below
	b = appendU16(b, 5)
	b = append(b, 8, 0) // the size of an address, of a segment selector
	headerLength := len(b)
	b = appendU32(b, 0)
	start := len(b)
	b = append(b, 1, 1, 1) // the shortest instruction, the operations in one, is_stmt
	b = append(b, byte(lineBase&0xff), lineRange, lineOpcodeBase)
	b = append(b, standardLengths[:]...)

	// The directories: one, the directory that the names are relative to,
	// which is not known and not written (SPEC §22.12). A file has its whole
	// name.
	b = append(b, 1)
	b = appendULEB(b, lnctPath)
	b = appendULEB(b, dwFormString)
	b = appendULEB(b, 1)
	b = appendString(b, "")
	b = append(b, 2)
	b = appendULEB(b, lnctPath)
	b = appendULEB(b, dwFormString)
	b = appendULEB(b, lnctDirectoryIndex)
	b = appendULEB(b, dwFormUdata)
	b = appendULEB(b, uint64(len(files.names)))
	for _, name := range files.names {
		b = appendString(b, name)
		b = appendULEB(b, 0)
	}
	putU32(b, headerLength, uint32(len(b)-start))

	for _, f := range funcs {
		if len(f.Lines) == 0 {
			continue
		}
		b = appendSequence(b, &s, f, files)
	}
	putU32(b, 0, uint32(len(b)-4))
	s.Data = b
	return s
}

// appendSequence appends the program of the table of lines for the function.
func appendSequence(b []byte, s *Section, f Func, files *fileTable) []byte {
	// The registers of the machine of the table, as a sequence starts.
	addr, file, line := f.Low, 1, 1
	stmt := true

	b = append(b, 0, 9, lneSetAddress)
	s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
	b = appendU64(b, f.Low)

	for _, l := range f.Lines {
		if place := files.index[l.File]; place != file {
			b = append(b, lnsSetFile)
			b = appendULEB(b, uint64(place))
			file = place
		}
		if l.Cold == stmt {
			b = append(b, lnsNegateStmt)
			stmt = !stmt
		}
		if l.BodyStart {
			b = append(b, lnsSetPrologueEnd)
		}
		b = appendRow(b, l.Off-addr, l.Line-line)
		addr, line = l.Off, l.Line
	}
	b = append(b, lnsAdvancePC)
	b = appendULEB(b, f.High-addr)
	return append(b, 0, 1, lneEndSequence)
}

// appendRow appends the instruction that adds the distances to the address and
// the line and makes a row of the table: a special opcode when one has the
// numbers, else the standard ones.
func appendRow(b []byte, dAddr uint64, dLine int) []byte {
	if dLine >= lineBase && dLine < lineBase+lineRange {
		if op := uint64(dLine-lineBase) + lineRange*dAddr + lineOpcodeBase; op <= 255 {
			return append(b, byte(op))
		}
	}
	if dAddr > 0 {
		b = append(b, lnsAdvancePC)
		b = appendULEB(b, dAddr)
	}
	if dLine != 0 {
		b = append(b, lnsAdvanceLine)
		b = appendSLEB(b, int64(dLine))
	}
	return append(b, lnsCopy)
}
