package obj

import "encoding/binary"

// The places that a linker of Windows fills in (coff.go).

const (
	coffRelocSize = 10
	// coffMostRelocs is what the count of a section holds. With more, or as many, the
	// first entry has the count, itself included.
	coffMostRelocs = 0xffff

	imageRelAMD64Addr64 = 1
	imageRelAMD64Addr32 = 2
	imageRelAMD64Rel32  = 4
	imageRelAMD64Secrel = 11
)

// coffRelocTypes has the number of each kind of a Reloc on x86-64.
var coffRelocTypes = [...]uint16{
	RelocPC32: imageRelAMD64Rel32, RelocPLT32: imageRelAMD64Rel32, RelocAbs64: imageRelAMD64Addr64, RelocAbs32: imageRelAMD64Addr32,
}

// coffRelocs returns how many entries the places of a section take.
func coffRelocs(list []Reloc) int {
	if len(list) >= coffMostRelocs {
		return len(list) + 1
	}
	return len(list)
}

// coffRelocs writes the entries for the places of a section. In what a debugger reads a
// number of 32 bits is not an address: it is the place in another of those sections.
func (f *fileWriter) coffRelocs(list []Reloc, debug bool) {
	entry := func(at uint64, symbol int, kind uint16) {
		f.u32(uint32(at))
		f.u32(uint32(symbol))
		f.u16(kind)
	}
	if n := coffRelocs(list); n > len(list) {
		entry(uint64(n), 0, 0)
	}
	for _, r := range list {
		kind := coffRelocTypes[r.Kind]
		if debug && r.Kind == RelocAbs32 {
			kind = imageRelAMD64Secrel
		}
		entry(r.Offset, r.Symbol, kind)
	}
}

// putAddend writes the addend of the place into it, where this format has it. A distance
// counts from the end of the four bytes here, and in a Reloc from their start.
func (r Reloc) putAddend(data []byte) {
	at := data[r.Offset:]
	switch r.Kind {
	case RelocAbs64:
		binary.LittleEndian.PutUint64(at, uint64(r.Addend))
	case RelocAbs32:
		binary.LittleEndian.PutUint32(at, uint32(r.Addend))
	default:
		binary.LittleEndian.PutUint32(at, uint32(r.Addend+4))
	}
}
