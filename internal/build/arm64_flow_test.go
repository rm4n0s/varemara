package build

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// TestFramesAreTheCodeARM64: for every function of the programs the frame that the native
// backend reports for arm64 is what its instructions take of the stack.
// covers native-arm64: VR-2035 VR-3359
func TestFramesAreTheCodeARM64(t *testing.T) {
	number := func(s string) int {
		n, err := strconv.ParseUint(s, 0, 64) // a number of the program can be in x16 too
		if err != nil {
			t.Fatal(err)
		}
		return int(n)
	}
	small := regexp.MustCompile(`^sub\s+sp, sp, #(0x[0-9a-f]+)$`)
	low := regexp.MustCompile(`^movz?\s+x16, #(0x[0-9a-f]+)(?:\s|$)`)
	high := regexp.MustCompile(`^movk\s+x16, #(0x[0-9a-f]+), lsl #16$`)
	leaves := regexp.MustCompile(`^add\s+sp, (sp, #0x[0-9a-f]+|x17, #0x0)$`)
	large := 0
	for _, dir := range []string{"../../testdata/run/31.5-stack", "../../testdata/run/24.7-frames"} {
		facts, unit := nativeFacts(t, dir, asm.ARM64, false)
		code := disassembledBy(t, unit, "llvm-objdump", "-M", "no-aliases")
		frames := framesOf(&facts)
		for _, f := range facts.Funcs {
			insts, ok := code[f.Symbol]
			if !ok {
				t.Errorf("%s: no code", f.Symbol)
				continue
			}
			var takes, loaded int
			for _, inst := range insts {
				if m := low.FindStringSubmatch(inst); m != nil {
					loaded = number(m[1])
				}
				if m := high.FindStringSubmatch(inst); m != nil {
					loaded += number(m[1]) << 16
				}
				if strings.Contains(inst, "R_AARCH64_CALL26") && strings.Contains(inst, walk.FeaturesFunc) {
					takes += 16 + 512 // its own frame, and what is counted for a function of the C library
				}
				fields := strings.Fields(inst)
				if len(fields) < 2 || fields[1] != "sp," {
					continue
				}
				if m := small.FindStringSubmatch(inst); m != nil {
					takes += number(m[1])
				} else if inst == "add\tsp, x16, #0x0" { // a multiple of 32, below one of 16
					takes += (loaded + 31) / 16 * 16
					large++
				} else if !leaves.MatchString(inst) {
					t.Errorf("%s: %q changes the stack", f.Symbol, inst)
				}
			}
			frame := frames[f.Func.Symbol]
			if said := frame.Size + frame.Pushed; said != takes || takes == 0 {
				t.Errorf("%s: the backend says %d bytes, and the code takes %d", f.Symbol, said, takes)
			}
		}
		t.Logf("%s: %d functions", dir, len(facts.Funcs))
	}
	if large == 0 {
		t.Error("no function has the large frame: the test needs some")
	}
}

// TestFlowARM64: every address of the file of -flow for arm64 is, in the machine code, the
// instruction that the file says, and no call and no jump back of a function is missing.
// covers native-arm64: VR-3250
func TestFlowARM64(t *testing.T) {
	for _, dir := range []string{testdata + "flow", "../../testdata/run/36.5-atomic-threads"} {
		t.Run(dir, func(t *testing.T) {
			_, file, output := flowOf(t, Options{Dir: dir, Backend: BackendNative, Target: crossTarget, Loader: Config{Layer: LayerSys}})
			if file.Version != 1 || file.Backend != BackendNative || file.Checked || file.Addresses != "executable" {
				t.Errorf("the head is %d %s %v %s", file.Version, file.Backend, file.Checked, file.Addresses)
			}
			code := machineCodeBy(t, output, false, "llvm-objdump", "-M", "no-aliases")
			calls, loops := 0, 0
			for _, f := range file.Functions {
				if !f.External {
					checkFlowARM64(t, f, code)
					calls += len(f.Calls)
					loops += len(f.Loops)
				}
			}
			if calls < 20 || loops < 3 {
				t.Errorf("%d calls and %d loops in %d functions", calls, loops, len(file.Functions))
			}
			t.Logf("%d functions, %d calls, %d loops", len(file.Functions), calls, loops)
		})
	}
}

// checkFlowARM64 compares what the file says of one function with its instructions.
func checkFlowARM64(t *testing.T, f flowFunc, code []instruction) {
	t.Helper()
	number := func(s string) uint64 {
		n, err := strconv.ParseUint(s, 0, 64)
		if err != nil {
			t.Errorf("%s: %q is no address", f.Name, s)
		}
		return n
	}
	start := number(f.Address)
	from := slices.IndexFunc(code, func(i instruction) bool { return i.at == start })
	if from < 0 || f.Size == 0 {
		t.Errorf("%s: no instruction at its start %s, or no size", f.Name, f.Address)
		return
	}
	at := map[uint64]string{}
	calls, backs := map[uint64]string{}, map[uint64]uint64{} // of the machine code: what is called, and where each jump goes
	call := regexp.MustCompile(`^bl\s+(0x[0-9a-f]+)`)
	register := regexp.MustCompile(`^blr\s+x[0-9]+`)
	jump := regexp.MustCompile(`^(?:b|b\.[a-z]+|cbn?z\s+\w+,|tbn?z\s+\w+, #\w+,)\s+(0x[0-9a-f]+)`)
	for _, i := range code[from:] {
		if i.at >= start+uint64(f.Size) {
			break
		}
		at[i.at] = i.text
		if m := call.FindStringSubmatch(i.text); m != nil {
			calls[i.at] = m[1]
		} else if register.MatchString(i.text) {
			calls[i.at] = "a register"
		} else if m := jump.FindStringSubmatch(i.text); m != nil && number(m[1]) <= i.at {
			backs[i.at] = number(m[1])
		}
	}
	addresses := map[string]string{}
	for _, c := range f.Calls {
		text, ok := calls[number(c.Address)]
		delete(calls, number(c.Address))
		if !ok {
			t.Errorf("%s: at %s, for a call in line %d, stands %q", f.Name, c.Address, c.Line, at[number(c.Address)])
			continue
		}
		direct := c.Kind != flowByValue && c.Kind != flowByInterface
		if direct == (text == "a register") || direct && len(c.To) != 1 {
			t.Errorf("%s: at %s, for a call of %v, stands a call of %s", f.Name, c.Address, c.To, text)
		}
		if len(c.To) > 0 && c.To[0] == "" || c.Line == 0 && f.Line != 0 && c.Kind != flowByBackend { // a function of the compiler has no lines
			t.Errorf("%s: at %s stands a call of no name, or of no line: %+v", f.Name, c.Address, c)
		}
		if direct { // a function has one address
			if old, ok := addresses[c.To[0]]; ok && old != text {
				t.Errorf("%s: %s is called at %s and at %s", f.Name, c.To[0], old, text)
			}
			addresses[c.To[0]] = text
		}
	}
	for _, l := range f.Loops {
		if at[number(l.Start)] == "" || len(l.Back) == 0 {
			t.Errorf("%s: the loop in line %d starts at %s, where no instruction starts, or has no jump back", f.Name, l.Line, l.Start)
		}
		for _, back := range l.Back {
			if to, ok := backs[number(back)]; !ok || to != number(l.Start) {
				t.Errorf("%s: at %s, for a jump back to %s, stands %q", f.Name, back, l.Start, at[number(back)])
			}
			delete(backs, number(back))
		}
	}
	for n := range calls {
		t.Errorf("%s: the file does not have the call %q at %#x", f.Name, at[n], n)
	}
	for n := range backs {
		t.Errorf("%s: the file does not have the jump back %q at %#x", f.Name, at[n], n)
	}
}
