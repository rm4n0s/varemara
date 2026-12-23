package elf

import (
	"cmp"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/testbuild"
)

// file is an object file, or an executable, with two sections, their
// relocations and symbols of every kind.
func file(kind elf.Type) *testbuild.ELF {
	m := testbuild.NewELF(kind)
	m.Head.Entry = 0x401000
	base := uint64(0)
	if kind == elf.ET_EXEC {
		base = 0x1000
	}
	m.Section(".text", elf.Section64{Type: uint32(elf.SHT_PROGBITS), Flags: uint64(elf.SHF_ALLOC | elf.SHF_EXECINSTR), Addr: base, Addralign: 16}, []byte("0123456789"))
	m.Section(".bss", elf.Section64{Type: uint32(elf.SHT_NOBITS), Flags: uint64(elf.SHF_ALLOC | elf.SHF_WRITE), Addr: 4 * base, Addralign: 32, Size: 7}, nil)
	m.Section(".symtab", elf.Section64{Type: uint32(elf.SHT_SYMTAB), Addralign: 8, Link: 4, Info: 3}, nil)
	m.Section(".strtab", elf.Section64{Type: uint32(elf.SHT_STRTAB), Addralign: 1}, nil)
	m.Symbol("a", elf.STB_LOCAL, elf.STT_FUNC, 1, base+2, 3)
	m.Symbol("b", elf.STB_GLOBAL, elf.STT_FUNC, 1, base+5, 5)
	m.Symbol("c", elf.STB_GLOBAL, elf.STT_NOTYPE, elf.SHN_UNDEF, 0, 0)
	m.Symbol("d", elf.STB_GLOBAL, elf.STT_NOTYPE, elf.SHN_ABS, 77, 0)
	m.Symbol("e", elf.STB_WEAK, elf.STT_OBJECT, 2, 4*base, 7)
	m.Symbol("a", elf.STB_GLOBAL, elf.STT_FUNC, 1, base+1, 1)
	m.Symbol("b", elf.STB_LOCAL, elf.STT_FUNC, 1, base+2, 1)
	if kind == elf.ET_REL {
		m.Section(".rela.text", elf.Section64{Type: uint32(elf.SHT_RELA), Addralign: 8, Link: 3, Info: 1}, nil)
		m.Reloc(0, 3, elf.R_X86_64_PLT32, -4)
		m.Reloc(9, 7, elf.R_X86_64_64, 1<<40)
	}
	m.Segments = []elf.Prog64{{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_X), Off: 1, Vaddr: 2, Paddr: 3, Filesz: 4, Memsz: 5, Align: 6}}
	return m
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
		change func(m *testbuild.ELF)
		want   string
	}{
		{"an object file", object, func(m *testbuild.ELF) {}, `object true, entry 0x401000, 882 bytes
0 "" SHT_NULL 0x0 at 0x0 offset 0 size 0 align 0: nothing
1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 10 align 16: "0123456789"
	.text 0 R_X86_64_PLT32 3 c-4
	.text 9 R_X86_64_64 7 b+1099511627776
2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 7 align 32: nothing
3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 15 align 1: "\x00a\x00b\x00c\x00d\x00e\x00a\x00b\x00"
5 ".rela.text" SHT_RELA 0x0 at 0x0 offset 337 size 48 align 8: 48 bytes
6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 385 size 49 align 1: 49 bytes
1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
5 e .bss STT_OBJECT global true defined true 0x0 size 7: "" false, found true
6 a .text STT_FUNC global true defined true 0x1 size 1: "1" true, found true
7 b .text STT_FUNC global false defined true 0x2 size 1: "2" true, found false
segment {Type:PT_LOAD Flags:PF_X+PF_R Offset:1 Addr:2 FileSize:4 Size:5 Align:6}
`},
		{"an executable", executable, func(m *testbuild.ELF) {}, `object false, entry 0x401000, 759 bytes
0 "" SHT_NULL 0x0 at 0x0 offset 0 size 0 align 0: nothing
1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x1000 offset 120 size 10 align 16: "0123456789"
2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x4000 offset 130 size 7 align 32: nothing
3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 15 align 1: "\x00a\x00b\x00c\x00d\x00e\x00a\x00b\x00"
5 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 337 size 38 align 1: 38 bytes
1 a .text STT_FUNC global false defined true 0x1002 size 3: "234" true, found false
2 b .text STT_FUNC global true defined true 0x1005 size 5: "56789" true, found true
3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
5 e .bss STT_OBJECT global true defined true 0x4000 size 7: "" false, found true
6 a .text STT_FUNC global true defined true 0x1001 size 1: "1" true, found true
7 b .text STT_FUNC global false defined true 0x1002 size 1: "2" true, found false
segment {Type:PT_LOAD Flags:PF_X+PF_R Offset:1 Addr:2 FileSize:4 Size:5 Align:6}
`},
		{"no symbols", object, func(m *testbuild.ELF) {
			m.Sections[symtab].Type, m.Sections[rela].Type = uint32(elf.SHT_PROGBITS), uint32(elf.SHT_PROGBITS)
		}, `-object true, entry 0x401000, 882 bytes
-	.text 0 R_X86_64_PLT32 3 c-4
-	.text 9 R_X86_64_64 7 b+1099511627776
-3 ".symtab" SHT_SYMTAB 0x0 at 0x0 offset 130 size 192 align 8: 192 bytes
-4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 322 size 15 align 1: "\x00a\x00b\x00c\x00d\x00e\x00a\x00b\x00"
-5 ".rela.text" SHT_RELA 0x0 at 0x0 offset 337 size 48 align 8: 48 bytes
-6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 385 size 49 align 1: 49 bytes
-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
-3 c - STT_NOTYPE global true defined false 0x0 size 0: "" false, found true
-4 d - STT_NOTYPE global true defined true 0x4d size 0: "" false, found true
-5 e .bss STT_OBJECT global true defined true 0x0 size 7: "" false, found true
-6 a .text STT_FUNC global true defined true 0x1 size 1: "1" true, found true
-7 b .text STT_FUNC global false defined true 0x2 size 1: "2" true, found false
+object true, entry 0x401000, 690 bytes
+3 ".symtab" SHT_PROGBITS 0x0 at 0x0 offset 130 size 0 align 8: ""
+4 ".strtab" SHT_STRTAB 0x0 at 0x0 offset 130 size 15 align 1: "\x00a\x00b\x00c\x00d\x00e\x00a\x00b\x00"
+5 ".rela.text" SHT_PROGBITS 0x0 at 0x0 offset 145 size 48 align 8: 48 bytes
+6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 193 size 49 align 1: 49 bytes
`},
		{"relocations of an executable", executable, func(m *testbuild.ELF) {
			m.Section(".rela", elf.Section64{Type: uint32(elf.SHT_REL), Addralign: 8, Info: 99}, nil)
		}, `-object false, entry 0x401000, 759 bytes
-5 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 337 size 38 align 1: 38 bytes
+object false, entry 0x401000, 829 bytes
+5 ".rela" SHT_REL 0x0 at 0x0 offset 337 size 0 align 8: ""
+6 ".shstrtab" SHT_STRTAB 0x0 at 0x0 offset 337 size 44 align 1: 44 bytes
`},
		{"a library", elf.ET_DYN, func(m *testbuild.ELF) {}, `WrongMachine: the file is no executable and no object file for x86-64 map[machine:EM_X86_64 type:ET_DYN]
`},
		{"another processor", object, func(m *testbuild.ELF) { m.Head.Machine = uint16(elf.EM_AARCH64) }, `WrongMachine: the file is no executable and no object file for x86-64 map[machine:EM_AARCH64 type:ET_REL]
`},
		{"a section that ends with the file", object, func(m *testbuild.ELF) { m.Sections[text].Size = 762 }, `-1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 10 align 16: "0123456789"
+1 ".text" SHT_PROGBITS SHF_ALLOC+SHF_EXECINSTR at 0x0 offset 120 size 762 align 16: 762 bytes
`},
		{"a section that ends behind the file", object, func(m *testbuild.ELF) { m.Sections[text].Size = 763 }, `SectionUnreadable: a section lies behind the end of the file map[section:.text]
`},
		{"two symbols of the file with one name", object, func(m *testbuild.ELF) { m.Symbols[2].Info = m.Symbols[1].Info }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global false defined true 0x5 size 5: "56789" true, found true
`},
		{"zeros that are larger than the file", object, func(m *testbuild.ELF) { m.Sections[bss].Size = 1 << 20 }, `-2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 7 align 32: nothing
+2 ".bss" SHT_NOBITS SHF_WRITE+SHF_ALLOC at 0x0 offset 130 size 1048576 align 32: nothing
`},
		{"a symbol behind its section", object, func(m *testbuild.ELF) { m.Symbols[2].Value = 11 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xb size 5: "" false, found true
`},
		{"a symbol without bytes at the end of its section", object, func(m *testbuild.ELF) { m.Symbols[2].Value, m.Symbols[2].Size = 10, 0 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xa size 0: "" true, found true
`},
		{"a symbol that is a byte too long", object, func(m *testbuild.ELF) { m.Symbols[2].Size = 6 }, `-2 b .text STT_FUNC global true defined true 0x5 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0x5 size 6: "" false, found true
`},
		{"a symbol in front of its section", executable, func(m *testbuild.ELF) { m.Symbols[2].Value = 0xfff }, `-2 b .text STT_FUNC global true defined true 0x1005 size 5: "56789" true, found true
+2 b .text STT_FUNC global true defined true 0xfff size 5: "" false, found true
`},
		{"a symbol in the last section", object, func(m *testbuild.ELF) { m.Symbols[1].Shndx = 6 }, `-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
+1 a .shstrtab STT_FUNC global false defined true 0x2 size 3: "tex" true, found false
`},
		{"a symbol in no section", object, func(m *testbuild.ELF) { m.Symbols[1].Shndx = 7 }, `NotELF: a symbol lies in a section that is not there map[symbol:a]
`},
		{"a symbol behind the numbers of sections", object, func(m *testbuild.ELF) { m.Symbols[1].Shndx = uint16(elf.SHN_LORESERVE) }, `-1 a .text STT_FUNC global false defined true 0x2 size 3: "234" true, found false
+1 a - STT_FUNC global false defined true 0x2 size 3: "" false, found false
`},
		{"a symbol with a number just in front of those", object, func(m *testbuild.ELF) { m.Symbols[1].Shndx = uint16(elf.SHN_LORESERVE) - 1 }, `NotELF: a symbol lies in a section that is not there map[symbol:a]
`},
		{"a list of symbols that is cut off", object, func(m *testbuild.ELF) { m.Sections[symtab].Link = 99 }, `NotELF: cannot load string table section: section has invalid string table link map[]
`},
		{"a relocation of symbol 0", object, func(m *testbuild.ELF) { m.Reloc(0, 0, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:0 section:.rela.text symbol:0]
`},
		{"a relocation of a symbol that is not there", object, func(m *testbuild.ELF) { m.Reloc(0, 8, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:0 section:.rela.text symbol:8]
`},
		{"a relocation at the end of its section", object, func(m *testbuild.ELF) { m.Reloc(10, 1, elf.R_X86_64_64, 0) }, `WrongRelocation: a relocation names a place or a symbol that is not there map[offset:10 section:.rela.text symbol:1]
`},
		{"relocations with a byte too many", object, func(m *testbuild.ELF) { m.Sections[rela].Size++ }, `WrongRelocation: a list of relocations is damaged map[section:.rela.text]
`},
		{"relocations of the last section", object, func(m *testbuild.ELF) { m.Sections[rela].Info = 6 }, `-	.text 0 R_X86_64_PLT32 3 c-4
-	.text 9 R_X86_64_64 7 b+1099511627776
+	.shstrtab 0 R_X86_64_PLT32 3 c-4
+	.shstrtab 9 R_X86_64_64 7 b+1099511627776
`},
		{"relocations of no section", object, func(m *testbuild.ELF) { m.Sections[rela].Info = 7 }, `WrongRelocation: a list of relocations is damaged map[section:.rela.text]
`},
		{"relocations without addends", object, func(m *testbuild.ELF) { m.Sections[rela].Type = uint32(elf.SHT_REL) }, `WrongRelocation: relocations without addends are not those of x86-64 map[section:.rela.text]
`},
	} {
		m := file(c.kind)
		c.change(m)
		f, err := Read(m.Bytes(t))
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

// TestPlaceOfSection moves the first section of an executable, which has no bytes any
// more: it may start where the file ends, and not behind it.
// covers: VR-1983
func TestPlaceOfSection(t *testing.T) {
	raw := file(elf.ET_EXEC).Bytes(t)
	section := raw[binary.LittleEndian.Uint64(raw[0x28:])+64:]
	size := uint64(len(raw))
	for _, c := range []struct {
		at, size uint64
		ok       bool
	}{{0, 0, true}, {0, size, true}, {0, size + 1, false}, {size - 1, 1, true}, {size - 1, 2, false}, {size, 0, true}, {size, 1, false}, {size + 1, 0, false}} {
		binary.LittleEndian.PutUint64(section[24:], c.at)
		binary.LittleEndian.PutUint64(section[32:], c.size)
		f, err := Read(raw)
		if !c.ok {
			if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("Read.SectionUnreadable") {
				t.Errorf("%d bytes at %d of %d: %v", c.size, c.at, size, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%d bytes at %d of %d: %v", c.size, c.at, size, err)
		} else if s := f.Sections[1]; s.Offset != c.at || uint64(len(s.Bytes)) != c.size {
			t.Errorf("%d bytes at %d of %d: %d bytes at %d", c.size, c.at, size, len(s.Bytes), s.Offset)
		}
	}
}
