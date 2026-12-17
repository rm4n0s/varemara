package native

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// debugSource is a program whose functions have what each test looks for: a
// function with two returns, a loop, a check that stands behind the function
// and a function with no statement.
const debugSource = `package main

var table [4]int

func main() {
	table[1] = middle(2)
}

func middle(n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += table[i]
	}
	if total > 100 {
		return total
	}
	return total + n
}

func empty() {}
`

// debugged compiles the source with debug information, and returns the image
// and the lines of the source that the debug information stands for.
func debugged(t *testing.T, src string, workers int) *debugResult {
	t.Helper()
	set := source.NewSet()
	file := set.Add(&source.File{Name: "main.vare", Content: []byte(src)})
	var diags source.Diagnostics
	tree := parser.ParseFile(file, &diags)
	res := types.Check([]*ast.File{tree}, set, &diags)
	var prog *lower.Program
	if diags.Len() == 0 {
		var err error
		if prog, err = lower.Lower([]lower.Package{{Path: "main", Result: res}}, set, &diags, lower.Options{}); err != nil {
			t.Fatal(err)
		}
	}
	if diags.Len() > 0 {
		var b strings.Builder
		if err := diags.Print(&b, set); err != nil {
			t.Fatal(err)
		}
		t.Fatal(b.String())
	}
	debug := &Debug{Producer: "test", Name: "main.vare", Position: func(p source.Pos) (string, int) {
		at := set.Position(p)
		return at.File, at.Line
	}}
	with, err := compile(prog, Objects{}, Options{Entry: "main_main", Debug: debug}, workers, nil)
	if err != nil {
		t.Fatal(err)
	}
	without, err := compile(prog, Objects{}, Options{Entry: "main_main"}, workers, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &debugResult{with.Debug, bytes.Equal(with.Text, without.Text), without.Debug == nil, strings.Split(src, "\n")}
}

type debugResult struct {
	program  *dwarf.Program
	sameCode bool // the code is the one without debug information
	noneWhen bool // an image that was not asked has no debug information
	lines    []string
}

func (r *debugResult) fn(t *testing.T, name string) dwarf.Func {
	t.Helper()
	for _, f := range r.program.Funcs {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return dwarf.Func{}
}

// text returns the text of the line of the source.
func (r *debugResult) text(line int) string { return strings.TrimSpace(r.lines[line-1]) }

func TestDebugLines(t *testing.T) {
	r := debugged(t, debugSource, 2)
	if !r.sameCode || !r.noneWhen {
		t.Errorf("debug information changes the code: %v, and an image that did not ask has some: %v", !r.sameCode, !r.noneWhen)
	}
	if r.program.Producer != "test" || r.program.Name != "main.vare" || !reflect.DeepEqual(r.program.Files, []string{"main.vare"}) {
		t.Errorf("program %q %q %v", r.program.Producer, r.program.Name, r.program.Files)
	}

	middle := r.fn(t, "main.middle")
	if middle.File != 0 || r.text(middle.Line) != "func middle(n int) int {" {
		t.Errorf("middle is at line %d: %q", middle.Line, r.text(middle.Line))
	}
	var texts []string
	body := 0
	for i, l := range middle.Lines {
		texts = append(texts, r.text(l.Line))
		if l.BodyStart {
			body++
			if r.text(l.Line) != "total := 0" {
				t.Errorf("the body starts at %q", r.text(l.Line))
			}
		}
		if i > 0 && l.Off <= middle.Lines[i-1].Off {
			t.Errorf("line %d is at %#x, behind %#x", l.Line, l.Off, middle.Lines[i-1].Off)
		}
		if l.Off < middle.Low || l.Off >= middle.High {
			t.Errorf("line %d is at %#x, outside the function (%#x to %#x)", l.Line, l.Off, middle.Low, middle.High)
		}
	}
	if body != 1 || middle.Lines[0].Off != middle.Low || r.text(middle.Lines[0].Line) != "func middle(n int) int {" {
		t.Errorf("the lines do not start with the function: %v", texts)
	}
	for _, want := range []string{"total := 0", "for i := 0; i < n; i++ {", "total += table[i]", "if total > 100 {", "return total", "return total + n"} {
		if !slicesContains(texts, want) {
			t.Errorf("middle has no line for %q: %q", want, texts)
		}
	}

	// A function without a statement has the line of its name behind its
	// prologue.
	empty := r.fn(t, "main.empty")
	if len(empty.Lines) < 2 || !empty.Lines[len(empty.Lines)-1].BodyStart || r.text(empty.Lines[0].Line) != "func empty() {}" {
		t.Errorf("empty: %+v", empty.Lines)
	}
}

func slicesContains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestDebugFrames(t *testing.T) {
	r := debugged(t, debugSource, 2)
	middle := r.fn(t, "main.middle")
	var rules []dwarf.FrameRule
	for i, c := range middle.Frame {
		rules = append(rules, c.Rule)
		if c.Off < middle.Low || c.Off >= middle.High || i > 0 && c.Off <= middle.Frame[i-1].Off {
			t.Errorf("frame change %d at %#x", i, c.Off)
		}
	}
	// The prologue, then the body, and each return: the frame is gone for
	// the return instruction, and is there for the code behind it.
	want := []dwarf.FrameRule{
		dwarf.RuleEntry, dwarf.RulePushed, dwarf.RuleFramed,
		dwarf.RuleEntry, dwarf.RuleFramed, // the first return
		dwarf.RuleEntry, dwarf.RuleFramed, // the second one
	}
	if !reflect.DeepEqual(rules, want) {
		t.Errorf("the rules are %v, want %v", rules, want)
	}
}

// TestDebugWorkers says that the debug information is the same whatever the
// number of workers that wrote the code.
func TestDebugWorkers(t *testing.T) {
	want := debugged(t, debugSource, 1).program
	for _, workers := range []int{2, 5, 16} {
		if got := debugged(t, debugSource, workers).program; !reflect.DeepEqual(got, want) {
			t.Errorf("%d workers: the debug information is another one than that of 1 worker", workers)
		}
	}
	if sections := dwarf.Write(want); len(sections) != 4 {
		t.Errorf("%d sections", len(sections))
	}
}
