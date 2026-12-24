package native

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// A codeCase is a function of the shapes document whose instructions, or whose
// lowered form, are changed at one place; or, without the name of one, a function
// of its own.
type codeCase struct {
	name     string
	function string // of the document
	low      [2]string
	code     [2]string // the instructions stand on one line, with "; " between them
	want     string    // "shown", or the number of the block, the instruction, and the reason
}

// inOneLine writes instructions behind each other, and inLines takes them apart.
func inOneLine(asm string) string {
	return strings.Join(strings.FieldsFunc(asm, func(c rune) bool { return c == '\n' || c == '\t' }), "; ") + ";"
}

func inLines(code string) string {
	var b strings.Builder
	for _, x := range strings.Split(code, ";") {
		if x = strings.TrimSpace(x); x == "" {
			continue
		}
		if !strings.HasSuffix(x, ":") {
			b.WriteByte('\t')
		}
		b.WriteString(x + "\n")
	}
	return b.String()
}

// verdicts makes one program of all cases, so that as runs once, and compares the
// verdict on each function.
func verdicts(t *testing.T, declared string, list []codeCase) {
	t.Helper()
	around, blocks := shapeBlocks(t)
	for line := range strings.Lines(declared) {
		before := "check @runtime_check"
		if strings.HasPrefix(line, "global ") {
			before = "func @runtime_check" // the functions stand behind the variables
		}
		if strings.HasPrefix(declared, "type ") {
			before = "data @text" // all of its lines, in front of the constant bytes
		}
		around = strings.Replace(around, before, line+before, 1)
	}
	change := func(name, text string, by [2]string) string {
		if by[0] == "" {
			return text
		}
		if n := strings.Count(text, by[0]); n != 1 {
			t.Fatalf("%s: the function has %q %d times:\n%s", name, by[0], n, text)
		}
		return strings.Replace(text, by[0], by[1], 1)
	}
	var changed [][2]string
	for n, c := range list {
		low, asm := c.low[1], c.code[1]
		if c.function != "" {
			i := slices.IndexFunc(blocks, func(b [2]string) bool { return strings.HasPrefix(b[0], "func @"+c.function+" ") })
			if i < 0 {
				t.Fatalf("the document has no function %s", c.function)
			}
			low = change(c.name, blocks[i][0], c.low)
			asm = change(c.name, inOneLine(blocks[i][1]), c.code)
		}
		_, rest, _ := strings.Cut(strings.TrimPrefix(low, "func @"), " ")
		changed = append(changed, [2]string{fmt.Sprintf("func @case%d %s", n, rest), inLines(asm)})
	}
	p, img := assembleBlocks(t, around, changed)
	for n, c := range list {
		f := p.Function(fmt.Sprintf("case%d", n))
		v := Function(p, img, f)
		if got := verdictText(t, img, f, &v); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

func verdictText(t *testing.T, img *Image, f *lowered.Function, v *Verdict) string {
	t.Helper()
	if v.Shown {
		if v.Why != "" || v.Block != 0 || v.Addr != 0 {
			t.Errorf("a function that is shown has the verdict %+v", v)
		}
		return "shown"
	}
	name := meaning.Symbol(f)
	code, _ := img.Bytes(name)
	addr, _ := img.Address(name)
	at := "?"
	insts, _ := x86.DecodeAll(code, addr)
	for i := range insts {
		if insts[i].Addr == v.Addr {
			at = insts[i].String()
		}
	}
	if v.Addr == 0 {
		at = "-"
	}
	// The addresses are other ones with every case: a name, or a place in the code.
	return regexp.MustCompile(`0x4[0-9a-f]{5}\b`).ReplaceAllStringFunc(fmt.Sprintf("%d: %s: %s", v.Block, at, v.Why), func(s string) string {
		x, err := strconv.ParseUint(s, 0, 64)
		if err != nil {
			t.Fatal(err)
		}
		if x >= addr && x <= addr+uint64(len(code)) {
			return fmt.Sprintf("+%d", x-addr)
		}
		for _, other := range []string{"number", "pair", "text", "callee", "runtime_check", "vr_cpu_features", "bytes", "lanes", "pairs"} {
			if a, ok := img.Address(other); ok && x >= a && x < a+16 {
				return fmt.Sprintf("%s+%d", other, x-a)
			}
		}
		return "elsewhere"
	})
}

// TestVerdict compares everything that a verdict has, with a program whose function
// for a panic takes one value less.
// covers native: VR-1996
func TestVerdict(t *testing.T) {
	const begin = "push rbp; mov rbp, rsp; mov r11d, 32; sub rsp, r11; mov qword [rbp - 8], rdi; "
	around, _ := shapeBlocks(t)
	around = strings.Replace(around, ", %c int64) void\n", ") void\nfunc @gone \"gone\" () void { !1:20:5\n}\n", 1)
	list := []struct{ name, low, code, want string }{
		{"right", "(%a int64) void { !1:1:5\n\treturn !1:2:2\n}\n", begin + "leave; ret; leave; ret;", "shown; {File:0 Line:0 Column:0}, none, true, false"},
		{"start", "(%a int64) void { !1:3:5\n\treturn !1:4:2\n}\n", strings.Replace(begin, "rdi", "rsi", 1) + "leave; ret; leave; ret;", "not shown: block 1, instruction at ADDR: writes rsi of the caller, and the lowered form rdi of the caller; {File:1 Line:3 Column:5}, +13, false, false"},
		{"statement", "(%a int64) int64 { !1:5:5\n\treturn %a !1:6:2\n}\n", begin + "mov eax, 0; leave; ret;", "not shown: block 1, instruction at ADDR: returns 0, and the lowered form mem64[(rbp + -8)]: in `return %a`; {File:1 Line:6 Column:2}, +23, false, false"},
		{"end", "(%a int64) void { !1:7:5\n}\n", begin + "ud2;", "not shown: block 1, instruction at ADDR: stops the program where the lowered form goes on; {File:1 Line:7 Column:5}, +17, false, false"},
		{"misfit", "(%a int64) void { !1:8:5\n\treturn %a !1:9:2\n}\n", begin + "leave; ret;", "not shown: the lowered form does not fit its types: return %a: the result is of the type int64, and not void; {File:1 Line:9 Column:2}, none, false, false"},
		{"empty", "() void { !1:10:5\n}\n", "", "not shown: the program has no code of the name empty; {File:0 Line:0 Column:0}, none, false, false"},
		{"one", "() void { !1:11:5\n}\n", "ret;", "not shown: the function has no start; {File:1 Line:11 Column:5}, none, false, false"},
		{"undecoded", "() void { !1:12:5\n}\n", "push rbp; cpuid; ret;", "not shown: block 1, instruction at ADDR: the instruction is not in the model; {File:0 Line:0 Column:0}, +1, false, false"},
		{"panics", "(%a int64) void { !1:13:5\n\tpanic Unreachable() !1:14:2\n}\n", begin + "ud2;", "shown; {File:0 Line:0 Column:0}, none, true, false"},
		{"panicsHere", "(%ctx *Context) void { !1:15:5\n\tpanic IndexOutOfRange(1, 2) !1:16:2\n}\n", begin + "ud2;", "not shown: block 1, instruction at ADDR: the function that a panic calls takes 4 values, and not 5: in `panic IndexOutOfRange(1, 2)`; {File:1 Line:16 Column:2}, +17, false, false"},
		{"gone", "", "", "not shown: the program has no code of the name gone; {File:0 Line:0 Column:0}, none, false, false"},
		{"callee", "", "", "taken as written; {File:0 Line:0 Column:0}, none, false, true"},
	}
	var blocks [][2]string
	for _, c := range list {
		if c.low != "" {
			blocks = append(blocks, [2]string{fmt.Sprintf("func @%s %q %s", c.name, c.name, c.low), inLines(c.code)})
		}
	}
	p, img := assembleBlocks(t, around, blocks)
	for _, c := range list {
		v := Function(p, img, p.Function(c.name))
		from, _ := img.Address(c.name)
		text := strings.ReplaceAll(v.String(), fmt.Sprintf("%#x", v.Addr), "ADDR")
		at := fmt.Sprintf("%+d", v.Addr-from)
		if v.Addr == 0 {
			at = "none"
		}
		if got := fmt.Sprintf("%s; %+v, %s, %t, %t", text, v.Pos, at, v.Shown, v.Taken); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if v.Function != p.Function(c.name) {
			t.Errorf("%s: the verdict is of another function", c.name)
		}
	}
}
