package build

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
)

// TestFramesAreTheCodeRISCV64: for every function of the programs the frame that the
// native backend reports for RISC-V is what its instructions take of the stack.
//
// covers native-riscv64: VR-2035 VR-3418
func TestFramesAreTheCodeRISCV64(t *testing.T) {
	number := func(s string) int {
		n, err := strconv.ParseInt(s, 0, 32)
		if err != nil {
			t.Fatal(err)
		}
		return int(n)
	}
	moves := regexp.MustCompile(`^addi\s+sp, sp, (-0x[0-9a-f]+)$`)
	upper := regexp.MustCompile(`^lui\s+t2, (0x[0-9a-f]+)$`)
	lower := regexp.MustCompile(`^addiw?\s+t2, t2, (-?0x[0-9a-f]+)$`)
	large := 0
	for _, dir := range []string{"../../testdata/run/31.5-stack", "../../testdata/run/24.7-frames", "../../testdata/run/47.3-copies"} {
		facts, unit := nativeFacts(t, dir, asm.RISCV64, false)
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
				if m := moves.FindStringSubmatch(inst); m != nil {
					takes -= number(m[1])
					continue
				}
				if m := upper.FindStringSubmatch(inst); m != nil {
					loaded = number(m[1]) << 12
				}
				if m := lower.FindStringSubmatch(inst); m != nil {
					loaded += number(m[1])
				}
				switch fields := strings.Fields(inst); {
				case len(fields) < 2 || fields[1] != "sp,":
				case strings.HasPrefix(inst, "andi"): // sp becomes a multiple of 32, and is one of 16
					takes += 16
					large++
				case strings.HasPrefix(inst, "sub"):
					takes += loaded
				case strings.HasPrefix(inst, "addi") && strings.HasSuffix(inst, "sp, t3, 0x0"): // it leaves
				default:
					t.Errorf("%s: %q changes the stack", f.Symbol, inst)
				}
			}
			frame := frames[f.Func.Symbol]
			if said := frame.Size + frame.Pushed; said != takes {
				t.Errorf("%s: the backend says %d bytes, and the code takes %d", f.Symbol, said, takes)
			}
		}
		t.Logf("%s: %d functions", dir, len(facts.Funcs))
	}
	if large == 0 {
		t.Error("no function has the large frame: the test needs some")
	}
}

// TestFlowRISCV64: every address of the file of -flow for RISC-V is, in the machine code,
// the instruction that the file says, or the first of the two that it is made of, and no
// call and no jump back of a function is missing.
//
// covers native-riscv64: VR-3250 VR-3419
func TestFlowRISCV64(t *testing.T) {
	for _, dir := range []string{testdata + "flow", "../../testdata/run/36.5-atomic-threads"} {
		t.Run(dir, func(t *testing.T) {
			_, file, output := flowOf(t, Options{Dir: dir, Backend: BackendNative, Target: riscvTarget, Loader: Config{Layer: LayerSys}})
			if file.Version != 1 || file.Backend != BackendNative || file.Checked || file.Addresses != "executable" {
				t.Errorf("the head is %d %s %v %s", file.Version, file.Backend, file.Checked, file.Addresses)
			}
			code := machineCodeBy(t, output, false, "llvm-objdump", "-M", "no-aliases")
			var calls, loops, far int
			for _, f := range file.Functions {
				if !f.External {
					far += checkFlowRISCV64(t, f, code)
					calls += len(f.Calls)
					loops += len(f.Loops)
				}
			}
			if calls < 20 || loops < 3 || strings.HasSuffix(dir, "far") && far == 0 {
				t.Errorf("%d calls, %d loops and %d far jumps back in %d functions", calls, loops, far, len(file.Functions))
			}
			t.Logf("%d functions, %d calls, %d loops, %d far jumps back", len(file.Functions), calls, loops, far)
		})
	}
}

// checkFlowRISCV64 compares what the file says of one function with its instructions, and
// returns how many jumps back are made of two.
func checkFlowRISCV64(t *testing.T, f flowFunc, code []instruction) (far int) {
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
		return 0
	}
	at := map[uint64]string{}
	calls, backs := map[uint64]string{}, map[uint64]uint64{} // of the machine code: what is called, and where each jump goes
	auipc := regexp.MustCompile(`^auipc\s+(ra|t6), 0x([0-9a-f]+)`)
	pair := regexp.MustCompile(`^jalr\s+(ra|zero), (-?0x[0-9a-f]+)\((ra|t6)\)`)
	register := regexp.MustCompile(`^jalr\s+ra, `)
	jump := regexp.MustCompile(`^(?:jal\s+zero, |b[a-z]+\s+\w+, \w+, )0x([0-9a-f]+)`)
	for n, i := range code[from:] {
		if i.at >= start+uint64(f.Size) {
			break
		}
		at[i.at] = i.text
		if m := jump.FindStringSubmatch(i.text); m != nil && number("0x"+m[1]) <= i.at {
			backs[i.at] = number("0x" + m[1])
		}
		m := pair.FindStringSubmatch(i.text)
		switch {
		case m != nil && n > 0 && auipc.MatchString(code[from+n-1].text):
			first := code[from+n-1]
			pages := number("0x" + auipc.FindStringSubmatch(first.text)[2])
			low, err := strconv.ParseInt(m[2], 0, 32)
			if err != nil {
				t.Fatal(err)
			}
			to := first.at + uint64(int64(int32(uint32(pages)<<12))+low)
			if m[1] == "ra" {
				calls[first.at] = fmt.Sprintf("%#x", to)
			} else if to <= first.at {
				backs[first.at] = to
				far++
			}
		case register.MatchString(i.text):
			calls[i.at] = "a register"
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
		if len(c.To) > 0 && c.To[0] == "" || c.Line == 0 && f.Line != 0 { // this backend calls nothing for an operation, and a function of the compiler has no lines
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
	return far
}
