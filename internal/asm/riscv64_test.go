package asm

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/native/riscv64"
)

// TestAllFormsRISCV64 is TestAllForms for RISC-V: every instruction that its encoder
// can write (riscv64.Forms) is assembled, and the bytes and the places that the
// linker fills in are those of the encoder, which are the ones of LLVM
// (internal/native/riscv64, all_test.go).
// covers: VR-3399 VR-3404
func TestAllFormsRISCV64(t *testing.T) {
	var buf riscv64.Buf
	var lines []string
	starts := []int{0}
	for _, f := range riscv64.Forms() {
		for _, ops := range f.Operands {
			lines = append(lines, riscv64.Text(f.Mnemonic, ops))
			if err := buf.Encode(f.Mnemonic, ops...); err != nil {
				t.Fatal(err)
			}
			starts = append(starts, buf.Len())
		}
	}
	o, msgs := assemble(t, "riscv64/all.s", strings.Join(lines, "\n")+"\n")
	if o == nil {
		t.Fatalf("diagnostics:\n%.4000s", msgs)
	}
	got := o.Sections[0].Data
	if len(got) != len(buf.Code) {
		t.Fatalf("%d bytes, want %d", len(got), len(buf.Code))
	}
	for i, line := range lines {
		if a, b := got[starts[i]:starts[i+1]], buf.Code[starts[i]:starts[i+1]]; !bytes.Equal(a, b) {
			t.Fatalf("%s: got %x, want %x", line, a, b)
		}
	}
	if len(o.Relocs) != len(buf.Fixups) {
		t.Fatalf("%d places for the linker, want %d", len(o.Relocs), len(buf.Fixups))
	}
	for i, r := range o.Relocs {
		f := buf.Fixups[i]
		if name := o.Symbols[r.Symbol].Name; int32(r.Offset) != f.Offset || r.Kind != f.Kind || name != fmt.Sprintf("sym%d", f.Sym) || r.Addend != f.Addend {
			t.Fatalf("the linker fills in %s%+d at %d, want sym%d%+d at %d", name, r.Addend, r.Offset, f.Sym, f.Addend, f.Offset)
		}
	}
	t.Logf("%d instructions", len(lines))
}

// toLLVM translates a .s file of testdata/riscv64 into what llvm-mc reads. An address
// is 8(a0) there and the memory at a name the name alone; la, which may go through a
// table of addresses there, is lla.
func toLLVM(src string) string {
	src = toARM(src) // numbers, local labels and directives
	src = regexp.MustCompile(`\[rel ([^\]]*)\]`).ReplaceAllString(src, "$1")
	src = regexp.MustCompile(`\[(\w+)\]`).ReplaceAllString(src, "($1)")
	src = regexp.MustCompile(`\[(\w+) ([^\]]*)\]`).ReplaceAllString(src, "($2)($1)")
	return strings.ReplaceAll("\n"+src, "\nla ", "\nlla ")
}

// TestAgainstLLVMRISCV64 compares the sections, the labels and the relocations of the
// files for RISC-V with those of llvm-mc.
// covers: VR-3399
func TestAgainstLLVMRISCV64(t *testing.T) {
	if testing.Short() {
		t.Skip("the comparisons with other tools are left out with -short")
	}
	tool, err := exec.LookPath("llvm-mc")
	if err != nil {
		t.Skip("llvm-mc is not installed")
	}
	for _, name := range goodRISCV64 {
		t.Run(filepath.Base(name), func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
			theirs := toLLVM(string(src))
			if err := os.WriteFile(in, []byte(theirs), 0o600); err != nil {
				t.Fatal(err)
			}
			if msg, err := exec.Command(tool, "--triple=riscv64", "-mattr=+m,+a,+f,+d", "-filetype=obj", "-o", out, in).CombinedOutput(); err != nil || len(msg) > 0 {
				t.Fatalf("%s: %v\n%s\n%s", tool, err, msg, theirs)
			}
			compareELF(t, mustAssemble(t, name), out, false)
		})
	}
}

// emulatedRISCV64 returns the command that runs a program for RISC-V, with nothing in
// it on such a machine.
func emulatedRISCV64(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "linux" && runtime.GOARCH == "riscv64" {
		return nil
	}
	qemu, err := exec.LookPath("qemu-riscv64-static")
	if err != nil {
		t.Skip("qemu-riscv64-static is not installed")
	}
	return []string{qemu}
}

// TestRunRISCV64 is TestRun for RISC-V.
func TestRunRISCV64(t *testing.T) {
	runProgram(t, emulatedRISCV64(t), link(t, elf.EM_RISCV, mustAssemble(t, "riscv64/start.s"), mustAssemble(t, "riscv64/syscall.s")))
}

// TestRuntimeRISCV64 runs every function of the assembly files of the runtime for
// RISC-V, as TestRuntimeARM64 does: testdata/riscv64/runtime.s checks them.
// covers native: VR-1653
func TestRuntimeRISCV64(t *testing.T) {
	command := emulatedRISCV64(t)
	var objs []*Object
	for _, name := range []string{"start_sys_linux", "sys_sys_linux", "thread_sys_linux", "call"} {
		src, err := os.ReadFile(filepath.Join("..", "..", "std", "runtime", name+"_riscv64.s"))
		if err != nil {
			t.Fatal(err)
		}
		o, msgs := assemble(t, "riscv64/"+name+".s", string(src))
		if o == nil {
			t.Fatalf("diagnostics:\n%s", msgs)
		}
		objs = append(objs, o)
	}
	objs = append(objs, mustAssemble(t, "riscv64/runtime.s"))
	file := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(file, link(t, elf.EM_RISCV, objs...), 0o700); err != nil {
		t.Fatal(err)
	}
	words := append(append([]string{"-k", "5", "60"}, command...), file, "x")
	cmd := exec.Command("timeout", words...)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if code := cmd.ProcessState.ExitCode(); code != 42 || len(out) > 0 {
		t.Errorf("the program ends with %d, want 42: %s", code, out)
	}
}
