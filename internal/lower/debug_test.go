package lower_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// debugLower lowers the program in dir with Options.Debug, and returns it with
// the set of its files, for the lines of the positions.
func debugLower(t *testing.T, dir string) (*lower.Program, *source.Set) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&build.Config{}).LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	lowered := make([]lower.Package, len(pkgs))
	for i, p := range pkgs {
		lowered[i] = lower.Package{Path: p.Path, Result: p.Result}
	}
	prog, err := lower.Lower(lowered, set, &diags, lower.Options{Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("%s has diagnostics", dir)
	}
	return prog, set
}

// debugVarsOf lists what a debugger is told of the function with the symbol:
// for each local that has it, the name, the type, and the lines between which
// it is visible, or "param" and "result" for what is visible everywhere.
func debugVarsOf(t *testing.T, prog *lower.Program, set *source.Set, symbol string) []string {
	t.Helper()
	fn := funcByName(prog, symbol)
	if fn == nil {
		t.Fatalf("no function %s", symbol)
	}
	var out []string
	for _, l := range append(append([]*lower.Local{}, fn.Params...), fn.Locals...) {
		d := l.Debug
		if d == nil {
			continue
		}
		where := "result"
		switch {
		case d.Param:
			where = "param"
		case d.From.IsValid():
			where = fmt.Sprintf("%d-%d", set.Position(d.From).Line, set.Position(d.To).Line)
		}
		out = append(out, fmt.Sprintf("%s %s %s", d.Name, d.Type.Name, where))
	}
	return out
}

// TestDebugVars checks what the lowering keeps of the variables of the
// function work of testdata/debug/vars: the names of the source and no other,
// their types as the source writes them, and the lines of the source where
// each is visible: from the end of its declaration to the end of its block,
// and in the whole body for a name of the function itself.
func TestDebugVars(t *testing.T) {
	prog, set := debugLower(t, "../../testdata/debug/vars")
	got := debugVarsOf(t, prog, set, "main_work")
	want := []string{
		"n int param", "label string param", "p main.Point param", "q *main.Point param",
		"small int8 38-74", "big uint64 39-74", "ok bool 40-74", "ratio float64 41-74", "text string 42-74",
		"list []int 43-74", "dyn [dynamic]int 44-74", "ages map[string]int 46-74",
		"shape main.Shape 49-74", "failed error 50-74", "names [3]string 52-74", "temp main.Celsius 53-74",
		"named main.Named 54-74", "add func(a int) int 55-74", "none []int 56-74", "noneMap map[string]int 57-74",
		"noShape main.Shape 58-74", "z complex128 59-74", "total int 60-74",
		"inner int 62-64", "i int 65-68", "step int 66-68",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the variables of work are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// A method has its receiver, and a function value its parameters.
	if got := strings.Join(debugVarsOf(t, prog, set, "main_Rect_Area"), ","); got != "r main.Rect param" {
		t.Errorf("Rect.Area has %s", got)
	}
	if got := strings.Join(debugVarsOf(t, prog, set, "main_check"), ","); got != "n int param" {
		t.Errorf("check has %s", got)
	}
}

// TestDebugTypes looks at the structs that a debugger is given for the types
// that the lowered form has no names for (SPEC §21): their members and
// offsets, the entries of a map, a type that points to itself.
func TestDebugTypes(t *testing.T) {
	prog, _ := debugLower(t, "../../testdata/debug/vars")
	fn := funcByName(prog, "main_work")
	types := map[string]*lower.DebugType{}
	for _, l := range fn.Locals {
		if l.Debug != nil {
			types[l.Debug.Name] = l.Debug.Type
		}
	}
	describe := func(t *lower.DebugType) string {
		var parts []string
		for _, f := range t.Fields {
			parts = append(parts, fmt.Sprintf("%s@%d:%s", f.Name, f.Off, f.Type.Name))
		}
		return fmt.Sprintf("%s size %d [%s]", t.Name, t.Size, strings.Join(parts, " "))
	}
	for name, want := range map[string]string{
		"text":   "string size 16 [data@0: len@8:int]",
		"list":   "[]int size 24 [data@0: len@8:int cap@16:int]",
		"dyn":    "[dynamic]int size 40 [data@0: len@8:int cap@16:int alloc@24:mem.Allocator]",
		"failed": "error size 8 [rec@0:]",
		"z":      "complex128 size 16 [re@0:float64 im@8:float64]",
		"named":  "main.Named size 56 [name@0:string where@16:main.Point tags@32:[]string]",
		"ages":   "map[string]int size 8 [m@0:]",
	} {
		got := describe(types[name])
		if got != want {
			t.Errorf("%s is %s, want %s", name, got, want)
		}
	}
	// The map: a pointer to a header that has the fields of runtime.Map, and
	// whose entries are the sequence number, the key and the value.
	header := types["ages"].Fields[0].Type.Elem
	if got := describe(header); !strings.HasPrefix(got, "map[string]int.header size 80 [alloc@0:mem.Allocator index@16: entries@24: slots@32:int cap@40:int used@48:int live@56:int seq@64:uint64 rebuilds@72:int]") {
		t.Errorf("the header of a map is %s", got)
	}
	entry := header.Fields[2].Type.Elem
	if got := describe(entry); got != "map[string]int.entry size 32 [seq@0:uint64 key@8:string value@24:int]" {
		t.Errorf("an entry of a map is %s", got)
	}
	// The same type is the same value: the two variables of the type Shape
	// share it, and a type with a name that holds itself ends.
	if types["shape"] != types["noShape"] {
		t.Error("two variables of the type Shape have two descriptions of it")
	}
	if types["shape"].Kind != lower.DebugTypedef || types["shape"].Elem.Fields[0].Name != "tab" {
		t.Errorf("Shape is %+v", types["shape"])
	}
}

// TestDebugChangesNothing says that the option adds no statement and no local
// to a program: the dump of every program of testdata/lower is the same with
// it and without it, and without it no local has anything.
func TestDebugChangesNothing(t *testing.T) {
	entries, err := os.ReadDir("../../testdata/lower")
	if err != nil {
		t.Fatal(err)
	}
	described := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join("../../testdata/lower", entry.Name())
			var dumps [2]string
			for i, opts := range []lower.Options{{}, {Debug: true}} {
				prog, _ := loadProgramWith(t, dir, opts)
				var out bytes.Buffer
				if err := lower.Dump(&out, prog); err != nil {
					t.Fatal(err)
				}
				dumps[i] = out.String()
				for _, fn := range prog.Funcs {
					for _, l := range append(append([]*lower.Local{}, fn.Params...), fn.Locals...) {
						switch {
						case l.Debug != nil && !opts.Debug:
							t.Fatalf("%s has debug information without the option", fn.Name)
						case l.Debug != nil:
							described++
						}
					}
				}
			}
			if dumps[0] != dumps[1] {
				t.Errorf("the dump is another with the option:\n%s", firstDifference(dumps[1], dumps[0]))
			}
		})
	}
	if described < 100 {
		t.Errorf("only %d variables were described: the test does not look at enough", described)
	}
}
