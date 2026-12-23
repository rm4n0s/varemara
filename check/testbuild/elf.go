package testbuild

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"testing"
)

// The sizes of the parts of a file of the format ELF.
const (
	elfHead    = 64
	elfSegment = 56
)

// ELF is a file of that format that a test writes field by field, without an
// assembler and a linker, so that it can have any mistake in it.
type ELF struct {
	Head     elf.Header64 // Bytes fills in the places and the numbers of the tables
	Names    []string     // of the sections
	Sections []elf.Section64
	Contents [][]byte // of the sections; Bytes writes those of the symbols
	Symbols  []elf.Sym64
	Strings  []byte // the names of the symbols, for a section of the type SHT_STRTAB
	Segments []elf.Prog64
}

// NewELF is an empty file for x86-64.
func NewELF(kind elf.Type) *ELF {
	m := &ELF{Head: elf.Header64{Type: uint16(kind), Machine: uint16(elf.EM_X86_64), Version: 1, Ehsize: elfHead, Phentsize: elfSegment, Shentsize: 64},
		Symbols: []elf.Sym64{{}}, Strings: []byte{0}}
	copy(m.Head.Ident[:], []byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), 1})
	return m
}

// Section adds a section, whose number is the one behind the last. Its place in
// the file, Off, stays 0 for the next free one.
func (m *ELF) Section(name string, s elf.Section64, content []byte) {
	s.Size = max(s.Size, uint64(len(content)))
	m.Names, m.Contents, m.Sections = append(m.Names, name), append(m.Contents, content), append(m.Sections, s)
}

// Symbol adds a symbol, whose number is the one behind the last.
func (m *ELF) Symbol(name string, bind elf.SymBind, kind elf.SymType, section elf.SectionIndex, value, size uint64) {
	m.Symbols = append(m.Symbols, elf.Sym64{Name: uint32(len(m.Strings)), Info: elf.ST_INFO(bind, kind), Shndx: uint16(section), Value: value, Size: size})
	m.Strings = append(append(m.Strings, name...), 0)
}

// Reloc puts a relocation behind the content of the last section.
func (m *ELF) Reloc(at uint64, symbol uint32, kind elf.R_X86_64, addend int64) {
	last := len(m.Contents) - 1
	b := binary.LittleEndian.AppendUint64(m.Contents[last], at)
	b = binary.LittleEndian.AppendUint64(b, elf.R_INFO(symbol, uint32(kind)))
	m.Contents[last] = binary.LittleEndian.AppendUint64(b, uint64(addend))
	m.Sections[last].Size = uint64(len(m.Contents[last]))
}

// Bytes is the file: the head, the segments, the sections in their order and one
// with their names, and the table of the sections.
func (m *ELF) Bytes(t testing.TB) []byte {
	t.Helper()
	var out bytes.Buffer
	put := func(x any) {
		if err := binary.Write(&out, binary.LittleEndian, x); err != nil {
			t.Fatal(err)
		}
	}
	head := m.Head
	head.Phoff, head.Phnum = elfHead, uint16(len(m.Segments))
	put(head)
	put(m.Segments)
	all, text := []elf.Section64{{}}, []byte{0}
	add := func(name string, s elf.Section64, content []byte) {
		s.Name = uint32(len(text))
		text = append(append(text, name...), 0)
		if name == ".shstrtab" {
			content, s.Size = text, uint64(len(text))
		}
		if gap := int(s.Off) - out.Len(); gap > 0 {
			put(make([]byte, gap))
		}
		s.Off = uint64(out.Len())
		if s.Type != uint32(elf.SHT_NOBITS) {
			put(content)
		}
		all = append(all, s)
	}
	for i, s := range m.Sections {
		content := m.Contents[i]
		switch elf.SectionType(s.Type) {
		case elf.SHT_SYMTAB:
			var b bytes.Buffer
			if err := binary.Write(&b, binary.LittleEndian, m.Symbols); err != nil {
				t.Fatal(err)
			}
			content, s.Size = b.Bytes(), uint64(b.Len())
		case elf.SHT_STRTAB:
			content, s.Size = m.Strings, uint64(len(m.Strings))
		}
		add(m.Names[i], s, content)
	}
	add(".shstrtab", elf.Section64{Type: uint32(elf.SHT_STRTAB), Addralign: 1}, nil)
	head.Shoff, head.Shnum, head.Shstrndx = uint64(out.Len()), uint16(len(all)), uint16(len(all)-1)
	put(all)
	raw := out.Bytes()
	var first bytes.Buffer
	if err := binary.Write(&first, binary.LittleEndian, head); err != nil {
		t.Fatal(err)
	}
	copy(raw, first.Bytes())
	return raw
}
