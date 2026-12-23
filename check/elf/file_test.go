package elf

import (
	"bytes"
	"cmp"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// A made file is written field by field, without an assembler, so that a test can
// have any mistake in it.
type made struct {
	head     elf.Header64
	sections []elf.Section64
	names    []string // of the sections
	bytes    [][]byte // of the sections
	symbols  []elf.Sym64
	segments []elf.Prog64
}

const headSize, segmentSize, sectionSize = 64, 56, 64

// file is an object file, or an executable, with two sections, their
// relocations and symbols of every kind.
func file(kind elf.Type) *made {
	m := &made{head: elf.Header64{Type: uint16(kind), Machine: uint16(elf.EM_X86_64), Version: 1, Entry: 0x401000, Ehsize: headSize, Phentsize: segmentSize, Shentsize: sectionSize}}
	copy(m.head.Ident[:], []byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), 1})
	base := uint64(0)
	if kind == elf.ET_EXEC {
		base = 0x1000
	}
	m.section(".text", elf.SHT_PROGBITS, elf.SHF_ALLOC|elf.SHF_EXECINSTR, base, 16, 0, 0, []byte("0123456789"))
	m.section(".bss", elf.SHT_NOBITS, elf.SHF_ALLOC|elf.SHF_WRITE, 4*base, 32, 0, 0, make([]byte, 7))
	m.symbols = []elf.Sym64{
		{},
		{Name: 1, Info: elf.ST_INFO(elf.STB_LOCAL, elf.STT_FUNC), Shndx: 1, Value: base + 2, Size: 3},
		{Name: 3, Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC), Shndx: 1, Value: base + 5, Size: 5},
		{Name: 5, Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_NOTYPE), Shndx: uint16(elf.SHN_UNDEF)},
		{Name: 7, Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_NOTYPE), Shndx: uint16(elf.SHN_ABS), Value: 77},
		{Name: 9, Info: elf.ST_INFO(elf.STB_WEAK, elf.STT_OBJECT), Shndx: 2, Value: 4 * base, Size: 7},
		{Name: 1, Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC), Shndx: 1, Value: base + 1, Size: 1},
		{Name: 3, Info: elf.ST_INFO(elf.STB_LOCAL, elf.STT_FUNC), Shndx: 1, Value: base + 2, Size: 1},
	}
	m.section(".symtab", elf.SHT_SYMTAB, 0, 0, 8, 4, 3, nil)
	m.section(".strtab", elf.SHT_STRTAB, 0, 0, 1, 0, 0, []byte("\x00a\x00b\x00c\x00d\x00e\x00"))
	if kind == elf.ET_REL {
		m.section(".rela.text", elf.SHT_RELA, 0, 0, 8, 3, 1, nil)
		m.reloc(0, 3, elf.R_X86_64_PLT32, -4)
		m.reloc(9, 7, elf.R_X86_64_64, 1<<40)
	}
	m.segments = []elf.Prog64{{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_X), Off: 1, Vaddr: 2, Paddr: 3, Filesz: 4, Memsz: 5, Align: 6}}
	return m
}

func (m *made) section(name string, kind elf.SectionType, flags elf.SectionFlag, addr, align uint64, link, info uint32, raw []byte) {
	m.names, m.bytes = append(m.names, name), append(m.bytes, raw)
	m.sections = append(m.sections, elf.Section64{Type: uint32(kind), Flags: uint64(flags), Addr: addr, Addralign: align, Link: link, Info: info, Size: uint64(len(raw))})
}

// reloc puts one behind the relocations of the last section.
func (m *made) reloc(at uint64, symbol uint32, kind elf.R_X86_64, addend int64) {
	last := len(m.bytes) - 1
	b := binary.LittleEndian.AppendUint64(m.bytes[last], at)
	b = binary.LittleEndian.AppendUint64(b, elf.R_INFO(symbol, uint32(kind)))
	m.bytes[last] = binary.LittleEndian.AppendUint64(b, uint64(addend))
	m.sections[last].Size = uint64(len(m.bytes[last]))
}

// raw is the bytes of the file: the head, the segments, the bytes of the sections,
// and the sections.
func (m *made) raw(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	put := func(x any) {
		if err := binary.Write(&out, binary.LittleEndian, x); err != nil {
			t.Fatal(err)
		}
	}
	text, names := []byte{0}, make([]uint32, len(m.names)+1)
	for i, name := range append(m.names[:len(m.names):len(m.names)], ".shstrtab") {
		names[i] = uint32(len(text))
		text = append(append(text, name...), 0)
	}
	list, contents := m.sections[:len(m.sections):len(m.sections)], m.bytes[:len(m.bytes):len(m.bytes)]
	list = append(list, elf.Section64{Type: uint32(elf.SHT_STRTAB), Addralign: 1, Size: uint64(len(text))})
	contents = append(contents, text)
	at := uint64(headSize + segmentSize*len(m.segments))
	all := []elf.Section64{{}}
	for i, s := range list {
		if s.Type == uint32(elf.SHT_SYMTAB) {
			var b bytes.Buffer
			for _, x := range m.symbols {
				if err := binary.Write(&b, binary.LittleEndian, x); err != nil {
					t.Fatal(err)
				}
			}
			contents[i], s.Size = b.Bytes(), uint64(b.Len())
		}
		s.Name, s.Off = names[i], at
		if s.Type != uint32(elf.SHT_NOBITS) {
			at += uint64(len(contents[i]))
		}
		all = append(all, s)
	}
	h := m.head
	h.Phoff, h.Phnum, h.Shoff, h.Shnum, h.Shstrndx = headSize, uint16(len(m.segments)), at, uint16(len(all)), uint16(len(all)-1)
	put(h)
	put(m.segments)
	for i, b := range contents {
		if list[i].Type != uint32(elf.SHT_NOBITS) {
			put(b)
		}
	}
	put(all)
	return out.Bytes()
}

// dump is everything that the reader knows of a file.
func dump(f *File) string {
	var b strings.Builder
	fmt.Fprintf(&b, "object %t, entry %#x, %d bytes\n", f.Object, f.Entry, len(f.Raw))
	for i, s := range f.Sections {
		text := fmt.Sprintf("%d bytes", len(s.Bytes))
		if s.Bytes == nil {
			text = "nothing"
		} else if len(s.Bytes) < 16 {
			text = fmt.Sprintf("%q", s.Bytes)
		}
		fmt.Fprintf(&b, "%d %q %v %v at %#x offset %d size %d align %d: %s\n", i, s.Name, s.Type, s.Flags, s.Addr, s.Offset, s.Size, s.Align, text)
		for _, r := range s.Relocs {
			fmt.Fprintf(&b, "\t%s %d %v %d %s%+d\n", s.Name, r.Offset, r.Type, r.Symbol.Index, r.Symbol.Name, r.Addend)
		}
	}
	for _, s := range f.Symbols {
		in := "-"
		if s.Section != nil {
			in = s.Section.Name
		}
		text, ok := s.Bytes()
		fmt.Fprintf(&b, "%d %s %s %v global %t defined %t %#x size %d: %q %t, found %t\n", s.Index, s.Name, in, s.Kind, s.Global, s.Defined, s.Value, s.Size, text, ok, f.Symbol(s.Name) == s)
	}
	for _, s := range f.Segments {
		fmt.Fprintf(&b, "segment %+v\n", s)
	}
	return b.String()
}

// other is what a text has instead of another one: the lines that it does not have
// with a - in front, and those that only it has with a +.
func other(text, than string) string {
	a, b := strings.SplitAfter(than, "\n"), strings.SplitAfter(text, "\n")
	out := ""
	for _, x := range a {
		if !slices.Contains(b, x) {
			out += "-" + x
		}
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			out += "+" + x
		}
	}
	return out
}

// TestFile reads files that the test writes, and compares all that the reader finds.
// The first two are compared as a whole, and the others with the one of their kind.
func TestFile(t *testing.T) {
	const object, executable = elf.ET_REL, elf.ET_EXEC
	const text, bss, symtab, strtab, rela = 0, 1, 2, 3, 4
	all := map[elf.Type]string{}
	for _, c := range []struct {
		name   string
		kind   elf.Type
		change func(m *made)
		want   string
	}{
		{"an object file", object, func(m *made) {}, `object true, entry 0x401000, 878 bytes
0 "" SHT_NULL 0x0 at 0x0 offset 0 size 0 align 0: nothing
1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 10 align 16: "0123456789"
	.text 0 R_X86_64_PLT32 3 c-4
	.text 9 R_X86_64_64 7 b+1099511627776
2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 7 align 32: nothing
3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 11 align 1: "\x00a\x00b\x00c\x00d\x00e\x00"
5 ".rela.text" SHT_RELA 0x0 at 0x0 offset 333 size 48 align 8: 48 bytes
6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 381 size 49 align 1: 49 bytes
1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
5 e .bss STT_OBJECT global true defined true 0x0 size 7: "" false, found true
6 a .text STT_FUNC global true defined true 0x1 size 1: "1" true, found true
7 b .text STT_FUNC global false defined true 0x2 size 1: "2" true, found false
segment {Type:PT_LOAD Flags:PF_X+PF_R Offset:1 Addr:2 FileSize:4 Size:5 Align:6}
`},
		{"an executable", executable, func(m *made) {}, `object false, entry 0x401000, 755 bytes
0 "" SHT_NULL 0x0 at 0x0 offset 0 size 0 align 0: nothing
1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x1000 offset 120 size 10 align 16: "0123456789"
2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x4000 offset 130 size 7 align 32: nothing
3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 11 align 1: "\x00a\x00b\x00c\x00d\x00e\x00"
5 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 333 size 38 align 1: 38 bytes
1 a .text STT_FUNC global false defined true 0x1002 size 3: "234" true, found false
2 b .text STT_FUNC global true defined true 0x1005 size 5: "56789" true, found true
3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
5 e .bss STT_OBJECT global true defined true 0x4000 size 7: "" false, found true
6 a .text STT_FUNC global true defined true 0x1001 size 1: "1" true, found true
7 b .text STT_FUNC global false defined true 0x1002 size 1: "2" true, found false
segment {Type:PT_LOAD Flags:PF_X+PF_R Offset:1 Addr:2 FileSize:4 Size:5 Align:6}
`},
		{"no symbols", object, func(m *made) {
			m.sections[symtab].Type, m.sections[rela].Type = uint32(elf.SHT_PROGBITS), uint32(elf.SHT_PROGBITS)
		}, `-object true, entry 0x401000, 878 bytes
-	.text 0 R_X86_64_PLT32 3 c-4
-	.text 9 R_X86_64_64 7 b+1099511627776
-3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
-4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 11 align 1: "\x00a\x00b\x00c\x00d\x00e\x00"
-5 ".rela.text" SHT_RELA 0x0 at 0x0 offset 333 size 48 align 8: 48 bytes
-6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 381 size 49 align 1: 49 bytes
-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
-3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
-4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
-5 e .bss STT_OBJECT global true defined true 0x0 size 7: "" false, found true
-6 a .text STT_FUNC global true defined true 0x1 size 1: "1" true, found true
-7 b .text STT_FUNC global false defined true 0x2 size 1: "2" true, found false
+object true, entry 0x401000, 686 bytes
+3 ".symtab" SHT_PROGBITS 0x0 at 0x0 offset 130 size 0 align 8: ""
+4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 130 size 11 align 1: "\x00a\x00b\x00c\x00d\x00e\x00"
+5 ".rela.text" SHT_PROGBITS 0x0 at 0x0 offset 141 size 48 align 8: 48 bytes
+6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 189 size 49 align 1: 49 bytes
`},
		{"relocations of an executable", executable, func(m *made) { m.section(".rela", elf.SHT_REL, 0, 0, 8, 0, 99, nil) }, `-object false, entry 0x401000, 755 bytes
-5 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 333 size 38 align 1: 38 bytes
+object false, entry 0x401000, 825 bytes
+5 ".rela" SHT_REL 0x0 at 0x0 offset 333 size 0 align 8: ""
+6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 333 size 44 align 1: 44 bytes
`},
		{"a library", elf.ET_DYN, func(m *made) {}, `WrongMachine: the file is no executable and no object file for x86-64 map[machine:EM_X86_64 type:ET_DYN]
`},
		{"another processor", object, func(m *made) { m.head.Machine = uint16(elf.EM_AARCH64) }, `WrongMachine: the file is no executable and no object file for x86-64 map[machine:EM_AARCH64 type:ET_REL]
`},
		{"a section that ends with the file", object, func(m *made) { m.sections[text].Size = 758 }, `-1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 10 align 16: "0123456789"
+1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 758 align 16: 758 bytes
`},
		{"a section that ends behind the file", object, func(m *made) { m.sections[text].Size = 759 }, `SectionUnreadable: a section lies behind the end of the file map[section:.text]
`},
		{"zeros that are larger than the file", object, func(m *made) { m.sections[bss].Size = 1 << 20 }, `-2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 7 align 32: nothing
+2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 1048576 align 32: nothing
`},
		{"a symbol behind its section", object, func(m *made) { m.symbols[2].Value = 11 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xb size 5: "" false, found true
`},
		{"a symbol without bytes at the end of its section", object, func(m *made) { m.symbols[2].Value, m.symbols[2].Size = 10, 0 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xa size 0: "" true, found true
`},
		{"a symbol that is a byte too long", object, func(m *made) { m.symbols[2].Size = 6 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0x5 size 6: "" false, found true
`},
		{"a symbol in front of its section", executable, func(m *made) { m.symbols[2].Value = 0xfff }, `-2 b .text STT_FUNC global true defined true 0x1005 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xfff size 5: "" false, found true
`},
		{"a symbol in the last section", object, func(m *made) { m.symbols[1].Shndx = 6 }, `-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
+1 a .shstrtab STT_FUNC global false defined true 0x2 size 3: "tex" true, found false
`},
		{"a symbol in no section", object, func(m *made) { m.symbols[1].Shndx = 7 }, `NotELF: a symbol lies in a section that is not there map[symbol:a]
`},
		{"a symbol behind the numbers of sections", object, func(m *made) { m.symbols[1].Shndx = uint16(elf.SHN_LORESERVE) }, `-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
+1 a - STT_FUNC global false defined true 0x2 size 3: "" false, found false
`},
		{"a symbol with a number just in front of those", object, func(m *made) { m.symbols[1].Shndx = uint16(elf.SHN_LORESERVE) - 1 }, `NotELF: a symbol lies in a section that is not there map[symbol:a]
`},
		{"a list of symbols that is cut off", object, func(m *made) { m.sections[symtab].Link = 99 }, `NotELF: cannot load string table section: section has invalid string table link map[]
`},
		{"a relocation of symbol 0", object, func(m *made) { m.reloc(0, 0, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:0 section:.rela.text symbol:0]
`},
		{"a relocation of a symbol that is not there", object, func(m *made) { m.reloc(0, 8, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:0 section:.rela.text symbol:8]
`},
		{"a relocation at the end of its section", object, func(m *made) { m.reloc(10, 1, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:10 section:.rela.text symbol:1]
`},
		{"relocations with a byte too many", object, func(m *made) { m.sections[rela].Size++ }, `WrongRelocation: a list of relocations is damaged map[section:.rela.text]
`},
		{"relocations of the last section", object, func(m *made) { m.sections[rela].Info = 6 }, `-	.text 0 R_X86_64_PLT32 3 c-4
-	.text 9 R_X86_64_64 7 b+1099511627776
+	.shstrtab 0 R_X86_64_PLT32 3 c-4
+	.shstrtab 9 R_X86_64_64 7 b+1099511627776
`},
		{"relocations of no section", object, func(m *made) { m.sections[rela].Info = 7 }, `WrongRelocation: a list of relocations is damaged map[section:.rela.text]
`},
		{"relocations without addends", object, func(m *made) { m.sections[rela].Type = uint32(elf.SHT_REL) }, `WrongRelocation: relocations without addends are not those of x86-64 map[section:.rela.text]
`},
	} {
		m := file(c.kind)
		c.change(m)
		f, err := Read(m.raw(t))
		got := ""
		if err == nil {
			got = dump(f)
			if whole := all[c.kind]; whole != "" {
				got = other(got, whole)
			}
			all[c.kind] = cmp.Or(all[c.kind], got)
		} else if appErr, ok := errors.FromError(err); ok {
			got = fmt.Sprintf("%s: %v %v\n", appErr.Tag, err, appErr.Metadata)
		}
		if got != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
}
