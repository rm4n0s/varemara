package check

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
	"github.com/rm4n0s/varemara/check/x86"
)

// TestEveryProgram builds every test program and every example natively in the
// checked mode, and reads what the compiler wrote.
func TestEveryProgram(t *testing.T) {
	testbuild.NeedNative(t)
	compiler := testbuild.Compiler(t)
	for _, dir := range testbuild.Programs(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			b := testbuild.Build(t, compiler, dir, testbuild.Flags(t, dir, true)...)
			p := readBack(t, b.Lowered)
			decodes(t, p, b.Native)
		})
	}
}

// readBack reads the lowered form from its file, and demands that it is the
// same, byte for byte, when it is written again.
func readBack(t *testing.T, name string) *lowered.Program {
	t.Helper()
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	p, err := lowered.Read(text)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if again := lowered.Write(p); !bytes.Equal(again, text) {
		a, b := bytes.Split(text, []byte("\n")), bytes.Split(again, []byte("\n"))
		for i := range min(len(a), len(b)) {
			if !bytes.Equal(a[i], b[i]) {
				t.Fatalf("line %d is\n%s\nand written again\n%s", i+1, a[i], b[i])
			}
		}
		t.Fatalf("the file has %d lines, and %d when it is written again", len(a), len(b))
	}
	return p
}

// decodes decodes the code of every function that the lowered form has with a
// body, from its first to its last byte, and compares each instruction with
// what objdump reads there.
func decodes(t *testing.T, p *lowered.Program, name string) {
	t.Helper()
	file, err := elf.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var want map[uint64]string
	switch _, err := exec.LookPath("objdump"); {
	case err != nil:
		t.Log("objdump is not installed: the instructions were decoded and not compared")
	case file.Object:
		for _, f := range p.Functions {
			if s := file.Symbol(f.Name); s != nil && s.Section != nil {
				want = testbuild.ObjdumpCode(t, s.Section.Bytes)
				break
			}
		}
	default:
		want = testbuild.Objdump(t, name)
	}
	count := 0
	for _, f := range p.Functions {
		if !f.HasBody {
			continue
		}
		s := file.Symbol(f.Name)
		if f.Export != "" {
			s = file.Symbol(f.Export)
		}
		if s == nil {
			t.Errorf("the program has no symbol %s", f.Name)
			continue
		}
		code, ok := s.Bytes()
		if !ok || len(code) == 0 {
			t.Errorf("the program has no code for %s", f.Name)
			continue
		}
		insts, err := x86.DecodeAll(code, s.Value)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", f.Name, err, appErr.Metadata)
			continue
		}
		count += len(insts)
		for _, inst := range insts {
			if got := inst.String(); want != nil && got != want[inst.Addr] {
				t.Fatalf("%s: %#x: decoded %q, objdump has %q", f.Name, inst.Addr, got, want[inst.Addr])
			}
		}
	}
	t.Logf("%d instructions", count)
}
