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
