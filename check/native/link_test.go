package native

import (
	"bytes"
	stdelf "debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/testbuild"
)

func object(t *testing.T, text string) *elf.File {
	t.Helper()
	testbuild.NeedTools(t, "as")
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.s"), filepath.Join(dir, "out.o")
	if err := os.WriteFile(in, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("as", "--64", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, msg)
	}
	f, err := elf.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestImage links an object file: every place that a linker fills in has the
// address of its name, and no two names lie at one address.
func TestImage(t *testing.T) {
	img, err := NewImage(object(t, `
	.globl f, other, x, z
f:	call g
	leaq x(%rip), %rax
	.size f, .-f
other:	ret
	.size other, .-other
	.data
x:	.quad f+4, z
	.size x, .-x
	.bss
z:	.zero 8
	.size z, .-z
`))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uint64]string{}
	at := map[string]uint64{}
	for _, name := range []string{"f", "g", "x", "z", "other"} {
		a, ok := img.Address(name)
		if !ok || seen[a] != "" {
			t.Errorf("%s lies at %#x, %v, as does %q", name, a, ok, seen[a])
		}
		seen[a], at[name] = name, a
	}
	le := func(b []byte, size int) (n uint64) {
		for i := range size {
			n |= uint64(b[i]) << (8 * i)
		}
		return n
	}
	code, ok := img.Bytes("f")
	if !ok || len(code) != 12 {
		t.Fatalf("the code of f is % x", code)
	}
	if to := at["f"] + 5 + uint64(int32(le(code[1:], 4))); to != at["g"] {
		t.Errorf("the call goes to %#x, and g lies at %#x", to, at["g"])
	}
	if to := at["f"] + 12 + uint64(int32(le(code[8:], 4))); to != at["x"] {
		t.Errorf("the address is %#x, and x lies at %#x", to, at["x"])
	}
	if data, _ := img.Bytes("x"); le(data, 8) != at["f"]+4 || le(data[8:], 8) != at["z"] {
		t.Errorf("the data is % x", data)
	}
	if _, ok := img.Bytes("z"); ok {
		t.Error("a variable of zeros has bytes")
	}
	if other := img.With("f", []byte{0xc3}); len(must(other.Bytes("f"))) != 1 || len(must(img.Bytes("f"))) != 12 {
		t.Error("other code for a function changes the program itself, or nothing")
	}
}

func must(b []byte, _ bool) []byte { return b }

// TestLinkedAlready gives an executable that kept its list of what the linker
// filled in, as ld -q leaves it: its bytes are taken as they are.
func TestLinkedAlready(t *testing.T) {
	code := []byte{0xe8, 1, 2, 3, 4, 0xc3}
	text := &elf.Section{Name: ".text", Flags: stdelf.SHF_ALLOC | stdelf.SHF_EXECINSTR, Addr: 0x401000, Size: 6, Align: 16, Bytes: code}
	g := &elf.Symbol{Name: "g", Section: text, Value: 0x401005, Size: 1, Index: 1, Defined: true}
	for _, r := range []elf.Reloc{
		{Offset: 1, Type: stdelf.R_X86_64_PLT32, Symbol: g, Addend: -4},
		{Offset: 1, Type: stdelf.R_X86_64_GOTPCREL, Symbol: g, Addend: -4},
	} {
		text.Relocs = []elf.Reloc{r}
		img, err := NewImage(&elf.File{Sections: []*elf.Section{text}, Symbols: []*elf.Symbol{g}})
		if err != nil {
			t.Fatalf("%s: %v", r.Type, err)
		}
		if !bytes.Equal(img.bytes[text], []byte{0xe8, 1, 2, 3, 4, 0xc3}) || img.base[text] != 0x401000 {
			t.Errorf("%s: the code is % x at %#x", r.Type, img.bytes[text], img.base[text])
		}
	}
}

// TestNotLinked gives an object file that no shape makes.
func TestNotLinked(t *testing.T) {
	_, err := NewImage(object(t, "f:\tmovq x@GOTPCREL(%rip), %rax\n"))
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("NewImage->Image.fill.NotLinked") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
