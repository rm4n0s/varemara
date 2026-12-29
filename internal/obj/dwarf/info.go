package dwarf

import "slices"

// writeInfo returns the section .debug_info: one unit for the program, and in
// it an entry for each function.
func writeInfo(p *Program, funcs []Func, files *fileTable) Section {
	low, high := funcs[0].Low, funcs[0].High // Write has at least one
	for _, f := range funcs {
		low, high = min(low, f.Low), max(high, f.High)
	}

	s := Section{Name: InfoSection}
	var b []byte
	b = appendRoom(b)   // the length of the unit
	b = appendU16(b, 5) // the version of the format
	b = append(b, dwUtCompile, 8)
	// The place in .debug_abbrev of the abbreviations: 0, but a linker that
	// joins several files moves it.
	s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 4, Target: ToSection, Section: AbbrevSection})
	b = appendU32(b, 0)

	b = appendULEB(b, abbrevUnit)
	if p.Darwin {
		b = appendString(b, ".") // module-relative names, independent of the build directory
	}
	b = appendString(b, p.Producer)
	b = append(b, languageC11)
	b = appendString(b, files.names[0])
	s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 4, Target: ToSection, Section: LineSection})
	b = appendU32(b, 0) // the table of lines
	s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
	b = appendU64(b, low)
	b = appendULEB(b, high-low)

	// The types come first. The length of an entry does not depend on where
	// the others are, so one pass finds the places and the second writes them.
	types := collectTypes(funcs)
	offs := map[*Type]uint32{}
	appendTypes(slices.Clone(b), types, offs)
	b = appendTypes(b, types, offs)

	for _, f := range funcs {
		switch {
		case f.File < 0:
			b = appendULEB(b, abbrevAnon)
			b = appendString(b, f.Name)
		case len(f.Vars) > 0:
			b = appendULEB(b, abbrevFuncVars)
			b = appendString(b, f.Name)
			b = appendULEB(b, uint64(files.index[f.File]))
			b = appendULEB(b, uint64(f.Line))
		default:
			b = appendULEB(b, abbrevFunc)
			b = appendString(b, f.Name)
			b = appendULEB(b, uint64(files.index[f.File]))
			b = appendULEB(b, uint64(f.Line))
		}
		s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
		b = appendU64(b, f.Low)
		b = appendULEB(b, f.High-f.Low)
		if len(f.Vars) > 0 && f.File >= 0 {
			// The frame base: the address of the frame (SPEC §16.4).
			b = append(b, 1, dwOpCallFrameCFA)
			b = appendVars(b, &s, f.Vars, frameBase{machineOf(p).fp, f.above(p)}, offs)
			b = append(b, 0)
		}
	}
	b = append(b, 0) // the end of the children of the unit

	fillRoom(b, 0)
	s.Data = b
	return s
}
