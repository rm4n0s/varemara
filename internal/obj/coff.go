package obj

import (
	"io"
	"math/bits"
	"slices"
	"strconv"

	"github.com/rm4n0s/errors"
)

// Object files of Windows, in the format COFF as Microsoft describes it (SPEC §16.4):
// the sections with their places to fill in behind each, the symbols, and the names that
// are longer than 8 bytes.

// The numbers of the format, with the names that winnt.h gives them.
const (
	coffHeaderSize  = 20
	coffSectionSize = 40
	coffSymbolSize  = 18
	coffNameSize    = 8 // of a name in the file header's tables; a longer one is in the table of strings

	imageFileMachineAMD64 = 0x8664

	imageScnCode        = 0x00000020 // CNT_CODE
	imageScnData        = 0x00000040 // CNT_INITIALIZED_DATA
	imageScnZeros       = 0x00000080 // CNT_UNINITIALIZED_DATA
	imageScnManyRelocs  = 0x01000000 // LNK_NRELOC_OVFL
	imageScnDiscardable = 0x02000000 // MEM_DISCARDABLE
	imageScnExecute     = 0x20000000 // MEM_EXECUTE
	imageScnRead        = 0x40000000 // MEM_READ
	imageScnWrite       = 0x80000000 // MEM_WRITE
	coffAlignShift      = 20         // where the alignment stands: 1 for 1 byte, 2 for 2, up to 14 for 8192

	coffExternal = 2 // the class of a symbol that other files see, or define
	coffStatic   = 3 // of one of the file alone
	coffFunction = 0x20
)

// coffNames has the names that a section has in the files of Windows, where it is
// another one than in ELF.
var coffNames = map[string]string{ROData.String(): ".rdata"}

// A coffStrings is the table of the names that are longer than 8 bytes. It starts with
// its own size.
type coffStrings struct{ strtab }

func newCoffStrings() *coffStrings { return &coffStrings{strtab{data: make([]byte, 4)}} }

// write ends the file with the table.
func (s *coffStrings) write(f *fileWriter) {
	f.u32(uint32(len(s.data)))
	f.bytes(s.data[4:])
}

// sectionName returns the 8 bytes for the name of a section: the name, or a slash and the
// place of a longer one in the table.
func (s *coffStrings) sectionName(name string) []byte {
	if len(name) > coffNameSize {
		name = "/" + strconv.Itoa(int(s.add(name)))
	}
	return append([]byte(name), make([]byte, coffNameSize-len(name))...)
}

// symbol writes an entry of the table of symbols. The section is its number in the file,
// from 1 on, or 0 for a symbol that another file defines.
func (s *coffStrings) symbol(f *fileWriter, name string, value uint32, section int, function, external bool) {
	if len(name) > coffNameSize {
		f.u32(0)
		f.u32(s.add(name))
	} else {
		f.bytes(append([]byte(name), make([]byte, coffNameSize-len(name))...))
	}
	f.u32(value)
	f.u16(uint16(section))
	kind, class := uint16(0), byte(coffStatic)
	if function {
		kind = coffFunction
	}
	if external {
		class = coffExternal
	}
	f.u16(kind)
	f.bytes([]byte{class, 0}) // no entry behind this one belongs to it
}

// coffFlags returns what the format says of a section.
func coffFlags(s UnitSection) uint32 {
	flags := uint32(imageScnRead)
	switch {
	case s.Code:
		flags |= imageScnCode | imageScnExecute
	case s.Data == nil:
		flags |= imageScnZeros
	default:
		flags |= imageScnData
	}
	if s.Writes {
		flags |= imageScnWrite
	}
	if s.Debug {
		flags |= imageScnDiscardable
	}
	// The assembler takes no larger alignment than a page, and no type has one.
	return flags | uint32(bits.Len64(max(s.Align, 1)))<<coffAlignShift
}

// WriteCOFF writes the unit as an object file of Windows on x86-64, which the linker of
// MinGW reads (SPEC §16.4). It has no time in it: the same unit gives the same bytes.
//
// It fails with the tag ObjectWriteFailed when w does.
func WriteCOFF(w io.Writer, u *Unit) error {
	var f fileWriter
	names := newCoffStrings()
	bySection := make([][]Reloc, len(u.Sections))
	for _, r := range u.Relocs {
		bySection[r.Section] = append(bySection[r.Section], r)
	}

	// Where everything will be: behind the headers each section, with its places to
	// fill in behind it, and then the symbols.
	at := uint64(coffHeaderSize + coffSectionSize*len(u.Sections))
	type head struct{ data, relocs uint64 }
	heads := make([]head, len(u.Sections))
	for i, s := range u.Sections {
		if len(s.Data) > 0 {
			at = roundUp(at, 4)
			heads[i].data = at
			at += uint64(len(s.Data))
		}
		if n := coffRelocs(bySection[i]); n > 0 {
			heads[i].relocs = at
			at += uint64(n) * coffRelocSize
		}
	}

	f.u16(imageFileMachineAMD64)
	f.u16(uint16(len(u.Sections)))
	f.u32(0) // the time of the build, which is not written (SPEC §22.12)
	f.u32(uint32(at))
	f.u32(uint32(len(u.Symbols)))
	f.u16(0) // the size of the header that only a program has
	f.u16(0) // flags
	for i, s := range u.Sections {
		name := s.Name
		if other, ok := coffNames[name]; ok {
			name = other
		}
		flags, size, count := coffFlags(s), uint64(len(s.Data)), len(bySection[i])
		if s.Data == nil {
			size = s.Zeros
		}
		if count >= coffMostRelocs {
			flags, count = flags|imageScnManyRelocs, coffMostRelocs
		}
		f.bytes(names.sectionName(name))
		f.u32(0) // the size in memory and the address, which only a program has
		f.u32(0)
		f.u32(uint32(size))
		f.u32(uint32(heads[i].data))
		f.u32(uint32(heads[i].relocs))
		f.u32(0) // the numbers of lines of an older format
		f.u16(uint16(count))
		f.u16(0)
		f.u32(flags)
	}

	for i, s := range u.Sections {
		if len(s.Data) > 0 {
			f.align(4)
			data := s.Data
			if len(bySection[i]) > 0 {
				data = slices.Clone(data)
			}
			for _, r := range bySection[i] {
				r.putAddend(data)
			}
			f.bytes(data)
		}
		f.coffRelocs(bySection[i], s.Debug)
	}

	for _, s := range u.Symbols {
		name, value, section, function := s.Name, uint32(s.Offset), 0, false
		if s.Section != UndefinedSection {
			section, function = s.Section+1, u.Sections[s.Section].Code && !s.OfSection
		}
		if s.OfSection {
			name = u.Sections[s.Section].Name
		}
		names.symbol(&f, name, value, section, function, s.Global || s.Section == UndefinedSection)
	}
	names.write(&f)
	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagObjectWriteFailed, err)
	}
	return nil
}
