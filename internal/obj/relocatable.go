package obj

import (
	"io"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// The numbers of the format that only an object file uses.
const (
	etRel     = 1
	shtRela   = 4
	shfInfo   = 0x40 // SHF_INFO_LINK: the field info is the number of a section
	relaSize  = 24
	stbLocal  = 0
	sttNoType = 0
	shnUndef  = 0
)

// A Unit is a part of a program that a linker joins to others: an object file
// before it is written. Sections and symbols are named by their positions in
// the slices.
type Unit struct {
	Machine  Machine
	Sections []UnitSection
	Symbols  []UnitSymbol
	Relocs   []Reloc
}

// A UnitSection is a section of an object file.
type UnitSection struct {
	Name   string
	Data   []byte
	Zeros  uint64 // the size of a section that starts as zero and has no Data
	Align  uint64 // its address will be a multiple of it; 0 is 1
	Code   bool   // the processor runs it
	Writes bool   // the program writes to it, or the system when it loads it
	Debug  bool   // a debugger reads it: it is not a part of the program in memory
}

// UndefinedSection is the Section of a symbol that another file defines.
const UndefinedSection = -1

// A UnitSymbol is a name in an object file.
type UnitSymbol struct {
	Name    string
	Section int // or UndefinedSection
	Offset  uint64
	Size    uint64
	Global  bool // other files see it; a symbol of UndefinedSection is always one
	// OfSection says that the symbol is the start of its section, as the
	// format has it, and not a name: a place that refers to a section of
	// its own file does it through one.
	OfSection bool

	place bool // an instruction that a relocation of the file names, and nobody else
}

// A RelocKind says how a linker fills in a Reloc.
type RelocKind uint8

// The kinds, with the number that each has in the format.
const (
	RelocPC32  RelocKind = iota // 32 bits: the distance from the place to the symbol
	RelocPLT32                  // the same for a call or a jump, which may go to a function of a shared library
	RelocAbs64                  // 64 bits: the address
	RelocAbs32                  // 32 bits: the address, which must fit without a sign

	// Those of the instructions of arm64 (relocarm64.go).
	RelocCall26
	RelocJump26
	RelocPage21
	RelocAdd12
	RelocMem8
	RelocMem16
	RelocMem32
	RelocMem64
	RelocMem128

	// Those of the instructions of RISC-V (relocriscv64.go): the distance of an
	// auipc and the instruction behind it, from the first one.
	RelocPairCall  // a call or a jump
	RelocPairLoad  // an addi, or a load
	RelocPairStore // a store

	// The two parts of a RelocPairLoad and of a RelocPairStore in a file.
	relocPairUpper
	relocPairLoad
	relocPairStore

	relocKindsEnd
)

// relocTypes has the number of each kind for each processor, 0 for one that it
// has not.
var relocTypes = [...][relocKindsEnd]uint64{
	AMD64: {RelocPC32: 2, RelocPLT32: 4, RelocAbs64: 1, RelocAbs32: 10},
	ARM64: relocsARM64, RISCV64: relocsRISCV64,
}

// A Reloc is a place in a section that the linker fills in, with the address
// of a symbol and Addend.
type Reloc struct {
	Section int
	Offset  uint64
	Kind    RelocKind
	Symbol  int
	Addend  int64
}

// WriteObject writes the unit as a relocatable ELF file for its processor, which the
// linker of any C compiler reads (SPEC §16.4). It has a section that says that
// the stack need not be code (.note.GNU-stack).
//
// It fails with the tag ObjectWriteFailed when w does.
func WriteObject(w io.Writer, u *Unit) error {
	u = splitPairs(u)
	var f fileWriter
	var heads, names strtab
	heads.add("")
	names.add("")
	f.ehdr(header{kind: etRel, machine: u.Machine})

	// Section i of the unit is section i+1 of the file.
	list := []section{{}}
	for _, s := range u.Sections {
		flags := uint64(shfAlloc)
		if s.Debug {
			flags = 0
		}
		if s.Code {
			flags |= shfExecInstr
		}
		if s.Writes {
			flags |= shfWrite
		}
		align := max(s.Align, 1)
		head := section{name: heads.add(s.Name), kind: shtProgBits, flags: flags, align: align, size: uint64(len(s.Data))}
		if s.Data == nil && s.Zeros > 0 || IsBSS(s.Name) {
			head.kind, head.size = shtNoBits, s.Zeros
		} else if IsNote(s.Name) {
			head.kind = shtNote
		}
		f.align(align)
		head.offset = f.len()
		f.bytes(s.Data)
		list = append(list, head)
	}
	list = append(list, section{name: heads.add(".note.GNU-stack"), kind: shtProgBits, offset: f.len(), align: 1})

	// The symbols: the local ones come first, and the section header has the
	// number of the first that is not.
	number := make([]uint64, len(u.Symbols))
	f.align(8)
	symtab := f.len()
	f.sym(symbol{})
	placeName := uint32(0) // all of them have one name
	count := uint64(1)
	var firstGlobal uint64
	for _, global := range []bool{false, true} {
		firstGlobal = count // the second time round, which is the one that stays
		for i, s := range u.Symbols {
			if (s.Global || s.Section == UndefinedSection) != global {
				continue
			}
			out := symbol{value: s.Offset, size: s.Size, section: shnUndef}
			switch {
			case s.place:
				if placeName == 0 {
					placeName = names.add(s.Name)
				}
				out.name = placeName
			case !s.OfSection:
				out.name = names.add(s.Name)
			}
			kind := uint8(sttNoType)
			if s.Section != UndefinedSection {
				out.section = uint16(s.Section + 1)
				kind = sttObject
				if u.Sections[s.Section].Code {
					kind = sttFunc
				}
				if s.OfSection {
					kind = sttSection
				} else if s.place {
					kind = sttNoType
				}
			}
			bind := uint8(stbLocal)
			if global {
				bind = stbGlobal
			}
			out.info = bind<<4 | kind
			f.sym(out)
			number[i] = count
			count++
		}
	}
	symtabIndex := uint32(len(list))
	list = append(list, section{name: heads.add(".symtab"), kind: shtSymtab, offset: symtab, size: f.len() - symtab, link: symtabIndex + 1, info: uint32(firstGlobal), align: 8, entry: symSize})
	list = append(list, section{name: heads.add(".strtab"), kind: shtStrtab, offset: f.len(), size: uint64(len(names.data)), align: 1})
	f.bytes(names.data)

	// The places to fill in, a section of them for each section that has some.
	bySection := make([][]Reloc, len(u.Sections))
	for _, r := range u.Relocs {
		bySection[r.Section] = append(bySection[r.Section], r)
	}
	for i, relocs := range bySection {
		if len(relocs) == 0 {
			continue
		}
		f.align(8)
		head := section{name: heads.add(".rela" + u.Sections[i].Name), kind: shtRela, flags: shfInfo, offset: f.len(), size: uint64(len(relocs)) * relaSize, link: symtabIndex, info: uint32(i + 1), align: 8, entry: relaSize}
		for _, r := range relocs {
			f.u64(r.Offset)
			f.u64(number[r.Symbol]<<32 | relocTypes[u.Machine][r.Kind])
			f.u64(uint64(r.Addend))
		}
		list = append(list, head)
	}

	shstrtab := section{name: heads.add(".shstrtab"), kind: shtStrtab, offset: f.len(), align: 1}
	shstrtab.size = uint64(len(heads.data))
	f.bytes(heads.data)
	list = append(list, shstrtab)
	f.align(8)
	f.setSections(f.len(), uint16(len(list)))
	for _, s := range list {
		f.shdr(s)
	}
	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagObjectWriteFailed, err)
	}
	return nil
}

// TagObjectWriteFailed is the tag of the error of an object file that cannot
// be written.
const TagObjectWriteFailed = "ObjectWriteFailed"

// AddDebug adds what a debugger reads (SPEC §25.5) to the unit, which has the
// code of the program in its section number text: the sections of the
// program, and the places that the linker fills in with the address of the
// code or with the place of another of these sections.
func (u *Unit) AddDebug(p *dwarf.Program, text int) {
	sections := dwarf.Write(p)
	first := len(u.Sections)
	// A symbol for the start of each section that a place refers to.
	symbol := map[string]int{}
	section := func(name string, index int) int {
		if at, ok := symbol[name]; ok {
			return at
		}
		symbol[name] = len(u.Symbols)
		u.Symbols = append(u.Symbols, UnitSymbol{Section: index, OfSection: true})
		return symbol[name]
	}
	for i, s := range sections {
		u.Sections = append(u.Sections, UnitSection{Name: s.Name, Data: s.Data, Debug: true})
		for _, r := range s.Relocs {
			rel := Reloc{Section: first + i, Offset: r.Offset, Kind: RelocAbs64}
			if r.Size == 4 {
				rel.Kind = RelocAbs32
			}
			var value uint64
			for j := range r.Size {
				value |= uint64(s.Data[r.Offset+uint64(j)]) << (8 * j)
			}
			rel.Addend = int64(value)
			if r.Target == dwarf.ToText {
				rel.Symbol = section(".text", text)
			} else {
				at := slices.IndexFunc(sections, func(o dwarf.Section) bool { return o.Name == r.Section })
				rel.Symbol = section(r.Section, first+at)
			}
			u.Relocs = append(u.Relocs, rel)
		}
	}
}
