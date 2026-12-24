package elf

import (
	"debug/elf"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/testbuild"
)

// object is the bytes of an object file that as wrote: a function that calls
// another one and reads a variable.
func object(t *testing.T) []byte {
	t.Helper()
	testbuild.NeedTools(t, "as")
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.s"), filepath.Join(dir, "out.o")
	const text = `
	.text
	.globl f
	.type f, @function
f:	call g
	leaq x+4(%rip), %rax
	ret
	.size f, .-f
	.data
	.globl x
	.type x, @object
x:	.quad f+2
	.long 7
	.size x, .-x
	.bss
	.type z, @object
z:	.zero 24
	.size z, .-z
`
	if err := os.WriteFile(in, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("as", "--64", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, msg)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestObject(t *testing.T) {
	f, err := Read(object(t))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Symbol("f")
	if !f.Object || s == nil || !s.Defined || !s.Global || s.Kind != elf.STT_FUNC || s.Section.Name != ".text" {
		t.Fatalf("the symbol f is %+v", s)
	}
	code, ok := s.Bytes()
	if !ok || len(code) != 13 || code[0] != 0xe8 || code[12] != 0xc3 {
		t.Errorf("the code of f is % x", code)
	}
	if n := len(s.Section.Relocs); n != 2 {
		t.Fatalf("the code has %d relocations", n)
	}
	if r := s.Section.Relocs[0]; r.Offset != 1 || r.Symbol.Name != "g" || r.Symbol.Defined || r.Addend != -4 {
		t.Errorf("the relocation of the call is %+v of %s", r, r.Symbol.Name)
	}
	if r := s.Section.Relocs[1]; r.Offset != 8 || r.Symbol.Name != "x" || r.Addend != 0 || r.Type != elf.R_X86_64_PC32 {
		t.Errorf("the relocation of the address is %+v of %s", r, r.Symbol.Name)
	}
	if r := f.Symbol("x").Section.Relocs; len(r) != 1 || r[0].Symbol != s || r[0].Addend != 2 || r[0].Type != elf.R_X86_64_64 {
		t.Errorf("the relocations of the data are %+v", r)
	}
	if _, ok := f.Symbol("z").Bytes(); ok {
		t.Error("a variable that starts as zeros has bytes in the file")
	}
	if f.Symbol("h") != nil {
		t.Error("the file has a symbol that nothing defines")
	}
}

func TestDamage(t *testing.T) {
	raw := object(t)
	good, err := Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	section := func(name string) *Section {
		for _, s := range good.Sections {
			if s.Name == name {
				return s
			}
		}
		t.Fatalf("the file has no section %s", name)
		return nil
	}
	table := binary.LittleEndian.Uint64(raw[0x28:])
	head := func(name string) uint64 {
		for i, s := range good.Sections {
			if s.Name == name {
				return table + uint64(i)*64
			}
		}
		return 0
	}
	put := func(at uint64, b ...byte) func([]byte) []byte {
		return func(raw []byte) []byte {
			copy(raw[at:], b)
			return raw
		}
	}
	for _, c := range []struct {
		name   string
		change func([]byte) []byte
		route  string
	}{
		{"no ELF", put(0, 'X'), "Read.NotELF"},
		{"cut off", func(raw []byte) []byte { return raw[:40] }, "Read.NotELF"},
		{"another processor", put(0x12, 183), "Read.WrongMachine"},
		{"a library", put(0x10, 3), "Read.WrongMachine"},
		{"a section behind the end", put(head(".data")+0x20, 0, 0, 0, 1), "Read.SectionUnreadable"},
		{"a relocation without a symbol", put(section(".rela.text").Offset+12, 0, 0, 0, 0), "Read->File.readRelocs.WrongRelocation"},
		{"a relocation of an unknown symbol", put(section(".rela.text").Offset+12, 99, 0, 0, 0), "Read->File.readRelocs.WrongRelocation"},
		{"a relocation behind its section", put(section(".rela.text").Offset, 99, 0, 0, 0), "Read->File.readRelocs.WrongRelocation"},
		{"a list that is cut off", put(head(".rela.text")+0x20, 25), "Read->File.readRelocs.WrongRelocation"},
		{"relocations without addends", put(head(".rela.text")+4, 9), "Read->File.readRelocs.WrongRelocation"},
		{"a symbol in no section", put(section(".symtab").Offset+24*4+6, 99), "Read->File.readSymbols.NotELF"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(c.change(append([]byte{}, raw...)))
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(c.route) {
				t.Errorf("unexpected failure path: %s: %v", appErr.Route(), err)
			}
		})
	}
	_, err = ReadFile(filepath.Join(t.TempDir(), "nothing"))
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("ReadFile.FileUnreadable") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
