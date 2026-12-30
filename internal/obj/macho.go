package obj

import (
	"encoding/binary"
	"io"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// The numbers of the format of macOS (Mach-O), with the names that the headers
// mach-o/loader.h, mach-o/nlist.h, mach-o/x86_64/reloc.h and mach-o/arm64/reloc.h
// of Apple's SDK give them. The kinds of relocations of arm64 have arm in front.
const (
	mhMagic64           = 0xfeedfacf
	cpuTypeX86_64       = 0x01000007
	cpuTypeARM64        = 0x0100000c
	cpuSubtypeAll       = 3 // of x86-64; the one of arm64 is 0
	mhObject            = 1
	lcSegment64         = 0x19
	lcSymtab            = 2
	lcDysymtab          = 0xb
	lcBuildVersion      = 0x32
	platformMacOS       = 1
	platformIOS         = 2
	platformSimulator   = 7
	vmProtAll           = 7
	sZeroFill           = 1
	sModInitFuncs       = 9
	sAttrDebug          = 0x02000000         // S_ATTR_DEBUG
	sAttrCode           = 0x80000000 | 0x400 // S_ATTR_PURE_INSTRUCTIONS, S_ATTR_SOME_INSTRUCTIONS
	nExt                = 1
	nSect               = 0xe
	relocUnsigned       = 0
	relocSigned         = 1
	relocBranch         = 2
	armBranch26         = 2
	armPage21           = 3
	armPageOff12        = 4
	armGOTLoadPage21    = 5
	armGOTLoadPageOff12 = 6
	armAddend           = 10
	machHeaderSize      = 32
	segmentSize         = 72
	machSectionSize     = 80
	buildSize           = 24
	symtabSize          = 24
	dysymtabSize        = 80
	nlistSize           = 16
	machNameSize        = 16 // the bytes that the format has for the name of a section
	maxMachSections     = 255
)

// machMinOS is the oldest macOS that an object file is for, 12.0 (SPEC P52), as
// the format writes it. The linker takes one for an older macOS than that of the
// program, and warns of a newer one.
const machMinOS = 12 << 16

// A machSection is a section of a Unit as the format of macOS has it.
type machSection struct {
	segment, name string
	flags         uint32
	data          []byte // with the places of the relocations filled in
	size          uint64
	addr          uint64 // in the one segment of an object file
	offset        uint64 // in the file
	relocs        []Reloc
	entries       uint64 // the entries of the relocations, of which one can have two
	relocsAt      uint64
}

// machPlace returns the segment, the name and the flags of a section for macOS.
// One with an address that the linker fills in, relocated, cannot stand in the
// segment __TEXT, which nothing writes to.
func machPlace(s UnitSection, zeros, relocated bool) (segment, name string, flags uint32) {
	name = "__" + strings.TrimPrefix(s.Name, ".")
	switch {
	case s.Debug && strings.HasPrefix(s.Name, ".debug_"):
		return "__DWARF", name, sAttrDebug
	case s.Code:
		return "__TEXT", name, sAttrCode
	case zeros:
		return "__DATA", name, sZeroFill
	case s.Name == ".init_array":
		return "__DATA", "__mod_init_func", sModInitFuncs
	case s.Name == ".data.rel.ro" || s.Name == ROData.String() && relocated:
		return "__DATA", "__const", 0
	case s.Name == ROData.String():
		return "__TEXT", "__const", 0
	case s.Writes || relocated:
		return "__DATA", name, 0
	}
	return "__TEXT", name, 0
}

// machAddend returns the number of an Addend that an entry of its own says, in front
// of the one of the relocation, and 0 when there is none. Only a reference from an
// instruction of arm64 has such an entry; any other has the number in its place.
func machAddend(m Machine, r Reloc) int64 {
	if m == ARM64 && r.Kind != RelocAbs64 {
		return r.Addend
	}
	return 0
}

// machFill writes what is added to an address into the place of the relocation, when
// the format has it there, and reports whether a program for macOS can have the
// reference.
func machFill(m Machine, r Reloc, data []byte) bool {
	if r.Kind == RelocAbs64 {
		binary.LittleEndian.PutUint64(data[r.Offset:], uint64(r.Addend))
		return true
	}
	if m == ARM64 {
		// The entry of the number has 24 bits for it, one of them for the sign.
		return r.Kind >= RelocCall26 && r.Addend >= -1<<23 && r.Addend < 1<<23
	}
	value := r.Addend + 4 // a distance is counted from behind its 4 bytes
	if r.Kind != RelocPC32 && r.Kind != RelocPLT32 || value != int64(int32(value)) {
		return false
	}
	binary.LittleEndian.PutUint32(data[r.Offset:], uint32(int32(value)))
	return true
}

// machInfo returns the second word of the entry of a relocation: the number of the
// symbol, a distance or not, the size as a power of 2, that the number is one of a
// symbol, and the kind.
func machInfo(m Machine, kind RelocKind, symbol uint32) uint32 {
	const distance, word, long, external = 1 << 24, 2 << 25, 3 << 25, 1 << 27
	info := symbol | external
	switch {
	case kind == RelocAbs64:
		return info | long | relocUnsigned<<28
	case kind == RelocPLT32:
		return info | distance | word | relocBranch<<28
	case m == AMD64:
		return info | distance | word | relocSigned<<28
	case kind == RelocCall26 || kind == RelocJump26:
		return info | distance | word | armBranch26<<28
	case kind == machGOTPage:
		return info | distance | word | armGOTLoadPage21<<28
	case kind == machGOTOffset:
		return info | word | armGOTLoadPageOff12<<28
	case kind == RelocPage21:
		return info | distance | word | armPage21<<28
	}
	// The low 12 bits of an address. The linker reads from the instruction by how
	// much it divides them.
	return info | word | armPageOff12<<28
}

// WriteMachO writes the unit as an object file for macOS, which Apple's linker
// reads: the native backend and the assembly of a program built through C (SPEC
// §14.3, §23.1). The names get the _ that C has in front of its names on macOS.
//
// It fails with the tag NotInMachO for what the format or the linker does not
// have: an address of 32 bits, since a program for macOS is loaded above the first
// 4 GB; a place more than 8 MB from the symbol that an instruction of arm64 names; a
// distance in the data of arm64; an unknown debug section; a name of a section
// that is longer than 16 bytes; and more than 255 sections. It fails with the tag
// ObjectWriteFailed when w does.
func WriteMachO(w io.Writer, u *Unit) error {
	return writeMachOWithin(w, u, math.MaxUint32, platformMacOS, machMinOS)
}

// WriteIOSObject writes an arm64 Mach-O object marked for an iOS device
// or simulator with the packed minimum version in LC_BUILD_VERSION.
func WriteIOSObject(w io.Writer, u *Unit, simulator bool, minimum uint32) error {
	if u.Machine != ARM64 {
		return errors.New(TagNotInMachO, "iOS requires arm64", "machine", u.Machine)
	}
	platform := uint32(platformIOS)
	if simulator {
		platform = platformSimulator
	}
	return writeMachOWithin(w, u, math.MaxUint32, platform, minimum)
}

// writeMachOWithin is WriteMachO with another limit for the bytes of the file, whose
// places are numbers of 32 bits.
func writeMachOWithin(w io.Writer, u *Unit, limit uint64, platform, minimum uint32) error {
	var cpu, subtype uint32
	switch u.Machine {
	case AMD64:
		cpu, subtype = cpuTypeX86_64, cpuSubtypeAll
	case ARM64:
		cpu = cpuTypeARM64
	default:
		return errors.New(TagNotInMachO, "macOS does not run on this processor", "machine", u.Machine)
	}
	if len(u.Sections) > maxMachSections {
		return errors.New(TagNotInMachO, "an object file for macOS has 255 sections at most", "sections", len(u.Sections))
	}
	sections := make([]machSection, len(u.Sections))
	for _, r := range u.Relocs {
		// Offsets in DWARF refer to this object's own debug sections.
		// AddDebug has already written them. Only code addresses move.
		if u.Sections[r.Section].Debug && r.Kind == RelocAbs32 && u.Symbols[r.Symbol].OfSection && u.Sections[u.Symbols[r.Symbol].Section].Debug {
			continue
		}
		sections[r.Section].relocs = append(sections[r.Section].relocs, r)
	}
	for i, s := range u.Sections {
		out := &sections[i]
		zeros := s.Data == nil && s.Zeros > 0 || IsBSS(s.Name)
		out.segment, out.name, out.flags = machPlace(s, zeros, len(out.relocs) > 0)
		if s.Debug && out.flags != sAttrDebug || len(out.name) > machNameSize {
			return errors.New(TagNotInMachO, "an object file for macOS cannot have this section", "section", s.Name)
		}
		out.data, out.size = append([]byte(nil), s.Data...), uint64(len(s.Data))
		if zeros {
			out.data, out.size = nil, s.Zeros
		}
		if u.Machine == ARM64 && s.Code {
			machImports(out, u.Symbols)
		}
		for _, r := range out.relocs {
			if !machFill(u.Machine, r, out.data) {
				return errors.New(TagNotInMachO, "a program for macOS cannot have this reference", "symbol", u.Symbols[r.Symbol].Name, "section", s.Name, "offset", r.Offset)
			}
			out.entries++
			if machAddend(u.Machine, r) != 0 {
				out.entries++
			}
		}
	}

	// The places of the sections: those that are zero have none in the file, and
	// stand behind the others in memory.
	commands := uint64(segmentSize + machSectionSize*len(sections) + buildSize + symtabSize + dysymtabSize)
	start := roundUp(machHeaderSize+commands, 16)
	var size, fileSize uint64
	for _, zeros := range []bool{false, true} {
		for i := range sections {
			s := &sections[i]
			if (s.flags == sZeroFill) != zeros {
				continue
			}
			s.addr = roundUp(size, max(u.Sections[i].Align, 1))
			size = s.addr + s.size
			if !zeros {
				s.offset, fileSize = start+s.addr, size
			}
		}
	}
	// Local relocations carry the address in this object, relative to
	// the beginning of its segment, including the code section's offset.
	for _, s := range sections {
		if s.flags != sAttrDebug {
			continue
		}
		for _, r := range s.relocs {
			if sym := u.Symbols[r.Symbol]; sym.OfSection && r.Kind == RelocAbs64 {
				binary.LittleEndian.PutUint64(s.data[r.Offset:], sections[sym.Section].addr+uint64(r.Addend))
			}
		}
	}
	end := roundUp(start+fileSize, 8)
	for i := range sections {
		if n := sections[i].entries; n > 0 {
			sections[i].relocsAt = end
			end += 8 * n
		}
	}

	// The symbols: the local ones, those that other files see, and those that
	// other files define.
	group := func(s UnitSymbol) int {
		switch {
		case s.Section == UndefinedSection:
			return 2
		case s.Global:
			return 1
		}
		return 0
	}
	var names strtab
	names.add("")
	var symbols fileWriter
	var count [3]uint32
	number := make([]uint32, len(u.Symbols))
	next := uint32(0)
	for g := range count {
		for i, s := range u.Symbols {
			if group(s) != g {
				continue
			}
			number[i] = next
			next++
			count[g]++
			name, kind, section, value := "_"+s.Name, uint32(nExt), uint32(0), uint64(0)
			if s.OfSection {
				name = "ltmp" + strconv.Itoa(s.Section) // as clang names it
			}
			if g != 2 {
				kind, section, value = nSect, uint32(s.Section+1), sections[s.Section].addr+s.Offset
			}
			if g == 1 {
				kind |= nExt
			}
			symbols.u32(names.add(name))
			symbols.u32(kind | section<<8) // two fields of a byte, and one of two bytes that is 0
			symbols.u64(value)
		}
	}

	var f fileWriter
	for _, v := range []uint32{mhMagic64, cpu, subtype, mhObject, 4, uint32(commands), 0, 0} {
		f.u32(v)
	}
	f.u32(lcSegment64)
	f.u32(uint32(segmentSize + machSectionSize*len(sections)))
	f.machName("") // an object file has one segment without a name
	for _, v := range []uint64{0, size, start, fileSize} {
		f.u64(v)
	}
	for _, v := range []uint32{vmProtAll, vmProtAll, uint32(len(sections)), 0} {
		f.u32(v)
	}
	for i, s := range sections {
		f.machName(s.name)
		f.machName(s.segment)
		f.u64(s.addr)
		f.u64(s.size)
		align := uint32(bits.Len64(max(u.Sections[i].Align, 1)) - 1)
		for _, v := range []uint32{uint32(s.offset), align, uint32(s.relocsAt), uint32(s.entries), s.flags, 0, 0, 0} {
			f.u32(v)
		}
	}
	for _, v := range []uint32{lcBuildVersion, buildSize, platform, minimum, 0, 0} {
		f.u32(v)
	}
	for _, v := range []uint32{lcSymtab, symtabSize, uint32(end), next, uint32(end) + next*nlistSize, uint32(len(names.data))} {
		f.u32(v)
	}
	for _, v := range []uint32{lcDysymtab, dysymtabSize, 0, count[0], count[0], count[1], count[0] + count[1], count[2]} {
		f.u32(v)
	}
	// What is left of the last command is of tables that an object file does not
	// have. The symbols stand behind start also when no section has bytes.
	f.padTo(start)
	for _, s := range sections {
		f.padTo(s.offset) // 0, which the file is past, for one of zeros
		f.bytes(s.data)
	}
	f.align(8)
	for _, s := range sections {
		for _, r := range s.relocs {
			if n := machAddend(u.Machine, r); n != 0 {
				f.u32(uint32(r.Offset))
				f.u32(uint32(n)&(1<<24-1) | 2<<25 | armAddend<<28)
			}
			f.u32(uint32(r.Offset))
			if sym := u.Symbols[r.Symbol]; s.flags == sAttrDebug && sym.OfSection && r.Kind == RelocAbs64 {
				// A section-relative relocation, as emitted by Apple clang.
				f.u32(uint32(sym.Section+1) | 3<<25)
			} else {
				f.u32(machInfo(u.Machine, r.Kind, number[r.Symbol]))
			}
		}
	}
	f.bytes(symbols.buf)
	f.bytes(names.data)
	if f.len() > limit {
		return errors.New(TagNotInMachO, "an object file for macOS has 4 GB at most", "size", f.len())
	}
	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagObjectWriteFailed, err)
	}
	return nil
}

// machName writes the name of a segment or of a section.
func (f *fileWriter) machName(name string) {
	var b [machNameSize]byte
	copy(b[:], name)
	f.bytes(b[:])
}

// TagNotInMachO is the tag of the error of WriteMachO for a unit that cannot be an
// object file for macOS.
const TagNotInMachO = "NotInMachO"
