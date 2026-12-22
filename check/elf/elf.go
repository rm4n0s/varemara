// Package elf reads the executables and the object files that the native backend
// writes, for the validator (SPEC §22.5): the sections, the symbols with their
// sizes, the relocations, and what is loaded where. It stands on debug/elf of
// the standard library and shares nothing with the compiler.
package elf

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"

	"github.com/rm4n0s/errors"
)

// The tags of the errors of this package.
const (
	// TagFileUnreadable is the tag of the error for a file that cannot be read
	// from the disk.
	TagFileUnreadable = "FileUnreadable"
	// TagNotELF is the tag of the error for a file that is no file of the format
	// ELF, or a damaged one.
	TagNotELF = "NotELF"
	// TagWrongMachine is the tag of the error for a file for another processor, or
	// one that is no executable and no object file.
	TagWrongMachine = "WrongMachine"
	// TagSectionUnreadable is the tag of the error for a section whose bytes are
	// not in the file.
	TagSectionUnreadable = "SectionUnreadable"
	// TagWrongRelocation is the tag of the error for a list of relocations that
	// is damaged, or that names a symbol or a section that is not there.
	TagWrongRelocation = "WrongRelocation"
)

// File is an executable or an object file.
type File struct {
	Object   bool // an object file, which a linker reads, and no executable
	Entry    uint64
	Sections []*Section
	Symbols  []*Symbol
	Segments []Segment
	Raw      []byte // all bytes of the file
	symbols  map[string]*Symbol
}

// Section is a section of the file.
type Section struct {
	Name   string
	Type   elf.SectionType
	Flags  elf.SectionFlag
	Addr   uint64
	Offset uint64 // where it starts in the file
	Size   uint64
	Align  uint64
	Bytes  []byte // nil for one of zeros, which has none in the file
	Relocs []Reloc
}

// Symbol is a name with an address.
type Symbol struct {
	Name    string
	Section *Section // nil for one that is defined elsewhere, and for a number
	Kind    elf.SymType
	Global  bool
	Value   uint64 // the address; in an object file the place in the section
	Size    uint64
	Index   int // its number in the table of the file, from 1
	Defined bool
}

// Reloc is a place that the linker fills in.
type Reloc struct {
	Offset uint64 // the place in the section
	Type   elf.R_X86_64
	Symbol *Symbol
	Addend int64
}

// Segment is a part of the file that is loaded.
type Segment struct {
	Type                                elf.ProgType
	Flags                               elf.ProgFlag
	Offset, Addr, FileSize, Size, Align uint64
}

// ReadFile reads the file with the name.
func ReadFile(name string) (*File, error) {
	raw, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err).SetMetadata("file", name)
	}
	return Read(raw)
}

// Read reads a file from its bytes.
func Read(raw []byte) (*File, error) {
	in, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.NewErr(TagNotELF, err)
	}
	if in.Machine != elf.EM_X86_64 || in.Class != elf.ELFCLASS64 || in.Type != elf.ET_EXEC && in.Type != elf.ET_REL {
		return nil, errors.New(TagWrongMachine, "the file is no executable and no object file for x86-64",
			"machine", in.Machine.String(), "type", in.Type.String())
	}
	f := &File{Object: in.Type == elf.ET_REL, Entry: in.Entry, Raw: raw, symbols: map[string]*Symbol{}}
	for _, s := range in.Sections {
		sec := &Section{Name: s.Name, Type: s.Type, Flags: s.Flags, Addr: s.Addr, Offset: s.Offset, Size: s.Size, Align: s.Addralign}
		if s.Type != elf.SHT_NOBITS && s.Type != elf.SHT_NULL {
			if s.Offset > uint64(len(raw)) || s.Size > uint64(len(raw))-s.Offset {
				return nil, errors.New(TagSectionUnreadable, "a section lies behind the end of the file", "section", s.Name)
			}
			sec.Bytes = raw[s.Offset : s.Offset+s.Size]
		}
		f.Sections = append(f.Sections, sec)
	}
	for _, p := range in.Progs {
		f.Segments = append(f.Segments, Segment{Type: p.Type, Flags: p.Flags, Offset: p.Off, Addr: p.Vaddr,
			FileSize: p.Filesz, Size: p.Memsz, Align: p.Align})
	}
	if err := f.readSymbols(in); err != nil {
		return nil, err
	}
	if err := f.readRelocs(in); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *File) readSymbols(in *elf.File) error {
	list, err := in.Symbols()
	if err != nil {
		if errors.Is(err, elf.ErrNoSymbols) {
			return nil
		}
		return errors.NewErr(TagNotELF, err)
	}
	for i, s := range list {
		sym := &Symbol{Name: s.Name, Kind: elf.ST_TYPE(s.Info), Global: elf.ST_BIND(s.Info) != elf.STB_LOCAL,
			Value: s.Value, Size: s.Size, Index: i + 1, Defined: s.Section != elf.SHN_UNDEF}
		if s.Section != elf.SHN_UNDEF && s.Section < elf.SHN_LORESERVE {
			if int(s.Section) >= len(f.Sections) {
				return errors.New(TagNotELF, "a symbol lies in a section that is not there", "symbol", s.Name)
			}
			sym.Section = f.Sections[s.Section]
		}
		f.Symbols = append(f.Symbols, sym)
		if have := f.symbols[s.Name]; have == nil || !have.Global && sym.Global {
			f.symbols[s.Name] = sym
		}
	}
	return nil
}

func (f *File) readRelocs(in *elf.File) error {
	const entry = 24
	if !f.Object {
		return nil // those of an executable are for the system's loader, and of another table of symbols
	}
	for i, s := range in.Sections {
		if s.Type == elf.SHT_REL {
			return errors.New(TagWrongRelocation, "relocations without addends are not those of x86-64", "section", s.Name)
		}
		if s.Type != elf.SHT_RELA {
			continue
		}
		if int(s.Info) >= len(f.Sections) || s.Size%entry != 0 {
			return errors.New(TagWrongRelocation, "a list of relocations is damaged", "section", s.Name)
		}
		of := f.Sections[s.Info]
		for b := f.Sections[i].Bytes; len(b) >= entry; b = b[entry:] {
			info := binary.LittleEndian.Uint64(b[8:])
			r := Reloc{Offset: binary.LittleEndian.Uint64(b), Type: elf.R_X86_64(uint32(info)), Addend: int64(binary.LittleEndian.Uint64(b[16:]))}
			n := int(info >> 32)
			if n == 0 || n > len(f.Symbols) || r.Offset >= of.Size {
				return errors.New(TagWrongRelocation, "a relocation names a place or a symbol that is not there",
					"section", s.Name, "offset", r.Offset, "symbol", n)
			}
			r.Symbol = f.Symbols[n-1]
			of.Relocs = append(of.Relocs, r)
		}
	}
	return nil
}

// Symbol returns the symbol with the name, or nil.
func (f *File) Symbol(name string) *Symbol { return f.symbols[name] }

// Bytes returns the bytes of what the symbol names, and whether the file has
// them.
func (s *Symbol) Bytes() ([]byte, bool) {
	if s.Section == nil || s.Section.Bytes == nil {
		return nil, false
	}
	at := s.Value - s.Section.Addr
	if s.Value < s.Section.Addr || at > uint64(len(s.Section.Bytes)) || s.Size > uint64(len(s.Section.Bytes))-at {
		return nil, false
	}
	return s.Section.Bytes[at : at+s.Size], true
}
