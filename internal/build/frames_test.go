package build

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// nativeFacts compiles the program of the directory and returns what the backend knows
// of its code for the processor, and the code as an object file.
func nativeFacts(t *testing.T, dir, arch string, checked bool) (native.Facts, *obj.Unit) {
	t.Helper()
	conf := Config{Target: "linux/" + arch, Layer: LayerSys}
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := conf.LoadProgram(dir, set, &diags)
	if err != nil || diags.Len() > 0 {
		t.Fatalf("%v, %v", err, diags.List())
	}
	list := make([]lower.Package, len(pkgs))
	for i, pkg := range pkgs {
		list[i] = lower.Package{Path: pkg.Path, Result: pkg.Result, Assembled: pkg.Assembled()}
	}
	prog, err := lower.Lower(list, set, &diags, lower.Options{Links: true, NilChecks: true, NoSIMD: checked || arch == asm.RISCV64, CPU: cpu.Features(0).All(), Arch: arch})
	if err != nil || diags.Len() > 0 {
		t.Fatalf("%v, %v", err, diags.List())
	}
	if checked {
		var through *handedOver
		if through, prog, _, err = throughFile(Options{Output: "program"}, prog, set); err != nil {
			t.Fatal(err)
		}
		defer through.close()
	}
	var facts native.Facts
	unit, err := native.CompileUnitWith(prog, native.Options{Checked: checked, ARM64: arch == asm.ARM64, RISCV64: arch == asm.RISCV64, Facts: &facts})
	if err != nil {
		t.Fatal(err)
	}
	return facts, unit
}

// asGNU takes the spaces away that the objdump of LLVM, which a Mac has, writes in an
// x86 operand and the one of GNU does not.
var asGNU = strings.NewReplacer(", ", ",", " - ", "-", " + ", "+", "\t", " ")

// disassembled returns the instructions of each function of the object, as objdump
// writes them.
func disassembled(t *testing.T, unit *obj.Unit) map[string][]string {
	t.Helper()
	return disassembledBy(t, unit, "objdump", "-M", "intel")
}

// disassembledBy is disassembled with another program, which has the flags of objdump.
func disassembledBy(t *testing.T, unit *obj.Unit, tool string, flags ...string) map[string][]string {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not on this machine", tool)
	}
	var b bytes.Buffer
	if err := obj.WriteObject(&b, unit); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "program.o")
	if err := os.WriteFile(file, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(tool, append(flags, "-d", "-r", "--no-show-raw-insn", file)...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Logf("%s", exit.Stderr)
		}
		t.Fatal(err)
	}
	code := map[string][]string{}
	head := regexp.MustCompile(`^[0-9a-f]+ <(.*)>:$`)
	name := ""
	lines := bufio.NewScanner(bytes.NewReader(out))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		if m := head.FindStringSubmatch(lines.Text()); m != nil {
			name = m[1]
			continue
		}
		if _, inst, ok := strings.Cut(lines.Text(), "\t"); ok {
			if unit.Machine == obj.AMD64 {
				inst = asGNU.Replace(inst)
			}
			code[name] = append(code[name], strings.TrimSpace(inst))
		}
	}
	return code
}

// TestFramesAreTheCode: for every function of two programs the frame that the native
// backend reports is what its instructions take of the stack.
//
// covers: VR-2035
func TestFramesAreTheCode(t *testing.T) {
	if !HasBackend(BackendNative) {
		t.Skip("the native backend writes no program for this machine")
	}
	const returnSize = 8 // of an address, and of a register
	moves := regexp.MustCompile(`^((?:sub|add) +rsp,0x|lea +rsp,\[rbp-0x|mov +r11d,0x)([0-9a-f]+)\]?$`)
	wide, pushes := 0, 0
	for _, dir := range []string{"../../testdata/run/31.5-stack", "../../testdata/run/24.7-frames"} {
		for _, checked := range []bool{false, true} {
			facts, unit := nativeFacts(t, dir, asm.AMD64, checked)
			code := disassembled(t, unit)
			frames := framesOf(&facts)
			for _, f := range facts.Funcs {
				symbol, frame := f.Symbol, frames[f.Func.Symbol]
				insts, ok := code[symbol]
				if !ok {
					t.Errorf("%s: no code", symbol)
					continue
				}
				now, most, body, aligned := returnSize, returnSize, 0, false
				loaded := 0 // what the checked mode has in r11, which it takes from rsp
				for _, inst := range insts {
					m := moves.FindStringSubmatch(inst)
					switch {
					case m != nil:
						n, err := strconv.ParseInt(m[2], 16, 32)
						if err != nil {
							t.Fatal(err)
						}
						switch {
						case strings.HasPrefix(m[1], "mov"):
							loaded = int(n)
							continue
						case strings.HasPrefix(m[1], "lea"):
							now = 2*returnSize + int(n)
						case strings.HasPrefix(m[1], "add"):
							now -= int(n)
						default:
							now += int(n)
						}
						if body == 0 {
							body = now // the prologue ends with it
						}
					case strings.HasPrefix(inst, "and ") && strings.Contains(inst, " rbp,"):
						aligned = true // a frame for vectors
						wide++
					case strings.HasPrefix(inst, "sub ") && strings.HasSuffix(inst, " rsp,r11"):
						now += loaded
						body = now
					case strings.HasPrefix(inst, "push"):
						now += returnSize
					case strings.HasPrefix(inst, "pop"):
						now -= returnSize
					case inst == "ret":
						now = body // what follows is code that was jumped to
					case strings.Contains(inst, "R_X86_64_") && strings.Contains(inst, amd64.FeaturesFunc):
						most = max(most, now+returnSize+returnSize) // it pushes one register
					}
					most = max(most, now)
				}
				if aligned {
					most += 16 // what rbp may lose
				}
				if said := frame.Size + frame.Pushed; said != most {
					t.Errorf("%s: the backend says %d bytes, and the code takes %d", symbol, said, most)
				}
				if frame.Pushed > 0 {
					pushes++
				}
			}
			t.Logf("%s, checked %v: %d functions", dir, checked, len(facts.Funcs))
		}
	}
	if wide == 0 || pushes == 0 {
		t.Errorf("%d functions with an aligned frame, %d that push: the test needs some of both", wide, pushes)
	}
}
