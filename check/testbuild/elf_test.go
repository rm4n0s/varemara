package testbuild

import (
	"bytes"
	"debug/elf"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestELF reads a small file with the standard library: what was put in comes out,
// at the places that were asked for.
func TestELF(t *testing.T) {
	m := NewELF(elf.ET_REL)
	m.Section(".text", elf.Section64{Type: uint32(elf.SHT_PROGBITS), Flags: uint64(elf.SHF_ALLOC), Addr: 7, Addralign: 16, Off: 256}, []byte("code"))
	m.Section(".bss", elf.Section64{Type: uint32(elf.SHT_NOBITS), Size: 9}, []byte("xy"))
	m.Section(".long", elf.Section64{Type: uint32(elf.SHT_PROGBITS), Size: 2, Off: 261}, []byte("abc"))
	m.Section(".symtab", elf.Section64{Type: uint32(elf.SHT_SYMTAB), Link: 5}, nil)
	m.Section(".strtab", elf.Section64{Type: uint32(elf.SHT_STRTAB)}, nil)
	m.Section(".rela", elf.Section64{Type: uint32(elf.SHT_RELA), Link: 4, Info: 1}, nil)
	m.Symbol("f", elf.STB_GLOBAL, elf.STT_FUNC, 1, 2, 3)
	m.Symbol("gg", elf.STB_LOCAL, elf.STT_OBJECT, elf.SHN_ABS, 4, 5)
	m.Reloc(1, 2, elf.R_X86_64_PC32, -4)
	m.Reloc(3, 1, elf.R_X86_64_64, 5)
	m.Segments = []elf.Prog64{{Type: uint32(elf.PT_LOAD), Flags: 5, Off: 1, Vaddr: 2, Filesz: 3, Memsz: 4, Align: 5}}
	raw := m.Bytes(t)
	f, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%+v, %d bytes\n", f.FileHeader, len(raw))
	for _, s := range f.Sections {
		content := "nothing"
		if s.Type != elf.SHT_NOBITS && s.Type != elf.SHT_NULL {
			b, err := s.Data()
			if err != nil {
				t.Fatal(err)
			}
			content = fmt.Sprintf("%q", b)
			if s.Type == elf.SHT_RELA || s.Type == elf.SHT_SYMTAB {
				content = hex.EncodeToString(b)
			}
		}
		fmt.Fprintf(&out, "%q %v at %d, file %d, size %d, align %d, link %d, info %d: %s\n", s.Name, s.Type, s.Addr, s.Offset, s.Size, s.Addralign, s.Link, s.Info, content)
	}
	for _, p := range f.Progs {
		fmt.Fprintf(&out, "%+v\n", p.ProgHeader)
	}
	list, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		fmt.Fprintf(&out, "%s %d %d %d %d\n", s.Name, s.Info, s.Section, s.Value, s.Size)
	}
	const want = `{Class:ELFCLASS64 Data:ELFDATA2LSB Version:EV_CURRENT OSABI:ELFOSABI_NONE ABIVersion:0 ByteOrder:LittleEndian Type:ET_REL Machine:EM_X86_64 Entry:0}, 952 bytes
"" SHT_NULL at 0, file 0, size 0, align 0, link 0, info 0: nothing
".text" SHT_PROGBITS at 7, file 256, size 4, align 16, link 0, info 0: "code"
".bss" SHT_NOBITS at 0, file 260, size 9, align 0, link 0, info 0: nothing
".long" SHT_PROGBITS at 0, file 261, size 3, align 0, link 0, info 0: "abc"
".symtab" SHT_SYMTAB at 0, file 264, size 72, align 0, link 5, info 0: 000000000000000000000000000000000000000000000000010000001200010002000000000000000300000000000000030000000100f1ff04000000000000000500000000000000
".strtab" SHT_STRTAB at 0, file 336, size 6, align 0, link 0, info 0: "\x00f\x00gg\x00"
".rela" SHT_RELA at 0, file 342, size 48, align 0, link 4, info 1: 01000000000000000200000002000000fcffffffffffffff030000000000000001000000010000000500000000000000
".shstrtab" SHT_STRTAB at 0, file 390, size 50, align 1, link 0, info 0: "\x00.text\x00.bss\x00.long\x00.symtab\x00.strtab\x00.rela\x00.shstrtab\x00"
{Type:PT_LOAD Flags:PF_X+PF_R Off:1 Vaddr:2 Paddr:0 Filesz:3 Memsz:4 Align:5}
f 18 1 2 3
gg 1 65521 4 5
`
	if out.String() != want {
		t.Errorf("got\n%s", out.String())
	}
	// The sizes and the numbers in the head, from the size of the head on.
	if got := hex.EncodeToString(raw[52:64]); got != "400038000100400008000700" {
		t.Errorf("the end of the head is %s", got)
	}
	if again := m.Bytes(t); !slices.Equal(again, raw) {
		t.Error("the file is another one the second time")
	}
}

// TestLittle writes a value that has no bytes of its own.
func TestLittle(t *testing.T) {
	if said := record(t, func(t testing.TB) { little(t, "text") }); said != "fatal: binary.Append: some values are not fixed-sized in type string" {
		t.Errorf("%q", said)
	}
}
