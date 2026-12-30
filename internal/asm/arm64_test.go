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

	"github.com/rm4n0s/varemara/internal/native/arm64"
)

// TestAllFormsARM64 is TestAllForms for arm64: every instruction that its encoder
// can write (arm64.Forms) is assembled, and the bytes and the places that the
// linker fills in are those of the encoder, which are the ones of GNU as and of
// LLVM (internal/native/arm64, all_test.go).
// covers: VR-3320 VR-3329
func TestAllFormsARM64(t *testing.T) {
	var buf arm64.Buf
	var lines []string
	for _, f := range arm64.Forms() {
		for _, ops := range f.Operands {
			lines = append(lines, arm64.Text(f.Mnemonic, ops))
			if err := buf.Encode(f.Mnemonic, ops...); err != nil {
				t.Fatal(err)
			}
		}
	}
	o, msgs := assemble(t, "arm64/all.s", strings.Join(lines, "\n")+"\n")
	if o == nil {
		t.Fatalf("diagnostics:\n%.4000s", msgs)
	}
	got := o.Sections[0].Data
	if len(got) != len(buf.Code) {
		t.Fatalf("%d bytes, want %d", len(got), len(buf.Code))
	}
	for i, line := range lines {
		if a, b := got[4*i:4*i+4], buf.Code[4*i:4*i+4]; !bytes.Equal(a, b) {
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

// toARM translates a .s file of testdata/arm64 into what the assemblers of GNU and
// LLVM read. The instructions stay as they are: only numbers in the form of
// Varemara, local labels, which these assemblers do not have, and a few directives
// have another form there.
func toARM(src string) string {
	var out strings.Builder
	src = strings.NewReplacer("0o17", "017", "65_536", "65536", "#:lo12:", ":lo12:").Replace(src)
	label := regexp.MustCompile(`^\s*([\w.]+):`)
	local := regexp.MustCompile(`(^|[\s:,])(\.[a-z]\w*)`)
	scope := ""
	for line := range strings.Lines(src) {
		line, _, _ = strings.Cut(line, "//")
		for {
			m := label.FindStringSubmatch(line)
			if m == nil {
				break
			}
			name := m[1]
			if strings.HasPrefix(name, ".") {
				name = scope + name
			} else {
				scope = name
			}
			fmt.Fprintf(&out, "%s:\n", name)
			line = line[len(m[0]):]
		}
		line = strings.TrimSpace(line)
		word, rest, _ := strings.Cut(line, " ")
		switch {
		case word == ".align":
			line = ".balign " + rest
		case word == ".word":
			line = ".hword " + rest
		case word == ".rodata":
			line = ".section .rodata"
		case word == ".section" && strings.HasPrefix(rest, ".text."):
			line += `,"ax"`
		case word == ".global":
			line = "" // a reference to a global label is left to the linker there
		case word == ".quad" || word == ".long" || !strings.HasPrefix(word, "."):
			line = word + " " + local.ReplaceAllString(rest, "${1}"+scope+"${2}")
		}
		out.WriteString(line + "\n")
	}
	return out.String()
}

// TestAgainstGNUARM64 compares the sections, the labels and the relocations of the
// files for arm64 with those of GNU as and of llvm-mc.
// covers: VR-3320
func TestAgainstGNUARM64(t *testing.T) {
	if testing.Short() {
		t.Skip("the comparisons with other tools are left out with -short")
	}
	for _, command := range [][]string{
		{"aarch64-linux-gnu-as", "-march=armv8-a+aes+sha2"},
		{"llvm-mc", "--triple=aarch64", "-mattr=+aes,+sha2", "-filetype=obj"},
	} {
		t.Run(command[0], func(t *testing.T) {
			tool, err := exec.LookPath(command[0])
			if err != nil {
				t.Skipf("%s is not installed", command[0])
			}
			for _, name := range goodARM64 {
				t.Run(filepath.Base(name), func(t *testing.T) {
					src, err := os.ReadFile(filepath.Join("testdata", name))
					if err != nil {
						t.Fatal(err)
					}
					dir := t.TempDir()
					in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
					arm := toARM(string(src))
					if err := os.WriteFile(in, []byte(arm), 0o600); err != nil {
						t.Fatal(err)
					}
					if msg, err := exec.Command(tool, append(command[1:], "-o", out, in)...).CombinedOutput(); err != nil || len(msg) > 0 {
						t.Fatalf("%s: %v\n%s\n%s", tool, err, msg, arm)
					}
					compareELF(t, mustAssemble(t, name), out, false)
				})
			}
		})
	}
}

// emulated returns the command that runs a program for arm64, with nothing in it
// on such a machine.
func emulated(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		return nil
	}
	qemu, err := exec.LookPath("qemu-aarch64-static")
	if err != nil {
		t.Skip("qemu-aarch64-static is not installed")
	}
	return []string{qemu}
}

// TestRunARM64 is TestRun for arm64.
func TestRunARM64(t *testing.T) {
	runProgram(t, emulated(t), link(t, elf.EM_AARCH64, mustAssemble(t, "arm64/start.s"), mustAssemble(t, "arm64/syscall.s")))
}

// TestRuntimeARM64 runs every function of the assembly files of the runtime for
// arm64, in a program that is assembly alone: testdata/arm64/runtime.s checks them
// and ends with 42, or with the number of the check that failed.
// covers native: VR-1653
func TestRuntimeARM64(t *testing.T) {
	command := emulated(t)
	var objs []*Object
	for _, name := range []string{"start", "sys", "thread"} {
		src, err := os.ReadFile(filepath.Join("..", "..", "std", "runtime", name+"_sys_linux_arm64.s"))
		if err != nil {
			t.Fatal(err)
		}
		o, msgs := assemble(t, "arm64/"+name+".s", string(src))
		if o == nil {
			t.Fatalf("diagnostics:\n%s", msgs)
		}
		objs = append(objs, o)
	}
	// The last one, since it ends with memory that is written often: the emulator
	// takes long for that beside instructions.
	objs = append(objs, mustAssemble(t, "arm64/runtime.s"))
	file := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(file, link(t, elf.EM_AARCH64, objs...), 0o700); err != nil {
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

// TestAssembleFor checks that each processor has its own names.
// covers: VR-1182 VR-3324
func TestAssembleFor(t *testing.T) {
	for _, tt := range []struct{ name, src, want string }{
		{"a.s", "x0: ret\n", ""},
		{"arm64/a.s", "rax: ret\n", ""},
		{"a.s", "rax: ret\n", "a.s:1:1: rax is a register and cannot be a label\n"},
		{"riscv64/a.s", "x0: ret\n", ""},
		{"riscv64/a.s", "a0: ret\n", "riscv64/a.s:1:1: a0 is a register and cannot be a label\n"},
		{"riscv64/a.s", "svc 0\n", "riscv64/a.s:1:1: unknown instruction svc\n"},
		{"arm64/a.s", "ecall\n", "arm64/a.s:1:1: unknown instruction ecall\n"},
		{"arm64/a.s", "x0: ret\n", "arm64/a.s:1:1: x0 is a register and cannot be a label\n"},
		{"arm64/a.s", "syscall\n", "arm64/a.s:1:1: unknown instruction syscall\n"},
		{"a.s", "svc 0\n", "a.s:1:1: unknown instruction svc\n"},
	} {
		o, msgs := assemble(t, tt.name, tt.src)
		if msgs != tt.want {
			t.Errorf("%s: %q gives %q, want %q", tt.name, tt.src, msgs, tt.want)
		}
		if want := map[string]int{AMD64: 1, ARM64: 4, RISCV64: 4}[processorOf(tt.name)]; o != nil && (o.Processor != processorOf(tt.name) || len(o.Sections[0].Data) != want) {
			t.Errorf("%s: a ret of %d bytes for %s, want %d", tt.name, len(o.Sections[0].Data), o.Processor, want)
		}
	}
}
