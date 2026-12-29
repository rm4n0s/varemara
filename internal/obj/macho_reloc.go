package obj

import "encoding/binary"

// The two kinds that a Mach-O object alone uses. They replace the
// relocations of an ordinary address pair in the copy being written.
const (
	machGOTPage RelocKind = relocKindsEnd + iota
	machGOTOffset
)

// machImports converts ADRP + ADD of an imported address to ADRP + LDR
// through the global offset table. Direct calls still use branch stubs.
// The generator writes the two instructions and relocations consecutively.
func machImports(s *machSection, symbols []UnitSymbol) {
	for i := 1; i < len(s.relocs); i++ {
		page, low := &s.relocs[i-1], &s.relocs[i]
		if page.Kind != RelocPage21 || low.Kind != RelocAdd12 ||
			page.Symbol != low.Symbol || symbols[page.Symbol].Section != UndefinedSection ||
			page.Offset+4 != low.Offset || page.Addend != 0 || low.Addend != 0 {
			continue
		}
		adrp := binary.LittleEndian.Uint32(s.data[page.Offset:])
		add := binary.LittleEndian.Uint32(s.data[low.Offset:])
		if adrp&31 != (add>>5)&31 {
			continue
		}
		// Both forms have Rn and Rd/Rt in the bottom ten bits.
		binary.LittleEndian.PutUint32(s.data[low.Offset:], 0xf9400000|add&0x3ff)
		page.Kind, low.Kind = machGOTPage, machGOTOffset
	}
}
