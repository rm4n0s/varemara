package lower_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/std"
)

// withProbes is the loader of a program that may import the packages of
// testutil.ReflectProbes: the library of the compiler and those two.
func withProbes() *build.Config {
	return &build.Config{Std: testutil.WithFiles(std.FS, testutil.ReflectProbes)}
}

// A describer reads the descriptions of types out of a lowered program and
// writes them as text, with the names of the fields of the runtime's
// structs that the compiler writes (SPEC §21).
type describer struct {
	out    strings.Builder
	byName map[string]*lower.Global // the descriptions, by the name of the type
}

// isDescription reports whether g is the description of a type.
func isDescription(g *lower.Global) bool {
	st, ok := g.Type.(*lower.Struct)
	return ok && strings.HasPrefix(st.Name, "runtime_Type")
}

// newDescriber collects the descriptions of the types of prog.
func newDescriber(t *testing.T, prog *lower.Program) *describer {
	t.Helper()
	d := &describer{byName: map[string]*lower.Global{}}
	for _, g := range prog.Globals {
		if !isDescription(g) {
			continue
		}
		list, ok := g.Init.(*lower.StaticList)
		if !ok {
			continue
		}
		d.byName[d.text(list.Elems[0])] = g
	}
	return d
}

// text returns the string that s, a static string, holds.
func (d *describer) text(s lower.Static) string {
	list, ok := s.(*lower.StaticList)
	if !ok || len(list.Elems) != 2 {
		return ""
	}
	data, ok := list.Elems[0].(*lower.DataAddr)
	if !ok {
		return ""
	}
	return string(data.Data.Bytes)
}

// skipped names the fields of a description that the dump leaves out: they
// are not what the step is about, and each has a test of its own.
var skipped = map[string]bool{"Hash": true, "Equal": true, "Itabs": true, "Methods": true, "JSON": true, "Map": true}

// describe writes the description of the type with the name, and what it
// points to, one field a line, indented by what it is a part of.
func (d *describer) describe(name string) bool {
	g := d.byName[name]
	if g == nil {
		return false
	}
	fmt.Fprintf(&d.out, "type %s\n", strconv.Quote(name))
	d.value(g.Init, g.Type, 1, true)
	d.out.WriteByte('\n')
	return true
}

// value writes the fields of the struct that s is, or the elements of the
// array. top says that s is a description: its field Methods is a flag
// and is not written.
func (d *describer) value(s lower.Static, ty lower.Type, depth int, top bool) {
	indent := strings.Repeat("  ", depth)
	switch ty := ty.(type) {
	case *lower.Struct:
		list, ok := s.(*lower.StaticList)
		if !ok {
			return
		}
		for i, f := range ty.Fields {
			if i >= len(list.Elems) || list.Elems[i] == nil {
				continue
			}
			if skipped[f.Name] && (top || f.Name != "Methods") {
				continue
			}
			if f.Name == "Shape" && strings.HasPrefix(ty.Name, "runtime_shapeRefl") {
				// A shape that has a Refl behind its fields.
				d.value(list.Elems[i], f.Type, depth, false)
				continue
			}
			d.field(indent, f.Name, list.Elems[i], f.Type, depth)
		}
	case *lower.Array:
		list, ok := s.(*lower.StaticList)
		if !ok {
			return
		}
		for i, e := range list.Elems {
			d.field(indent, "["+strconv.Itoa(i)+"]", e, ty.Elem, depth)
		}
	}
}

// field writes one field or element.
func (d *describer) field(indent, name string, s lower.Static, ty lower.Type, depth int) {
	switch s := s.(type) {
	case nil:
	case *lower.Const:
		if ty == lower.BoolType {
			fmt.Fprintf(&d.out, "%s%s: %v\n", indent, name, s.Bits != 0)
		} else {
			fmt.Fprintf(&d.out, "%s%s: %d\n", indent, name, int64(s.Bits))
		}
	case *lower.FuncAddr:
		fmt.Fprintf(&d.out, "%s%s: func %s\n", indent, name, s.Fn.Symbol)
	case *lower.GlobalAddr:
		if isDescription(s.Global) {
			list := s.Global.Init.(*lower.StaticList)
			fmt.Fprintf(&d.out, "%s%s: &type %s\n", indent, name, strconv.Quote(d.text(list.Elems[0])))
			return
		}
		fmt.Fprintf(&d.out, "%s%s:\n", indent, name)
		d.value(s.Global.Init, s.Global.Type, depth+1, false)
	case *lower.StaticList:
		switch ty {
		case lower.StringType:
			fmt.Fprintf(&d.out, "%s%s: %s\n", indent, name, strconv.Quote(d.text(s)))
		case lower.SliceType:
			table, ok := s.Elems[0].(*lower.GlobalAddr)
			if !ok {
				return
			}
			fmt.Fprintf(&d.out, "%s%s: %d\n", indent, name, int64(s.Elems[1].(*lower.Const).Bits))
			d.value(table.Global.Init, table.Global.Type, depth+1, false)
		default:
			fmt.Fprintf(&d.out, "%s%s:\n", indent, name)
			d.value(s, ty, depth+1, false)
		}
	}
}

// compareText compares got with the golden file, or writes it with -update.
func compareText(t *testing.T, golden, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("the dump differs from %s:\n%s", golden, got)
	}
}

// TestDescriptions dumps the descriptions of a list of types of a program
// that asks for a method by its name (SPEC §21, §24.6): the package and the
// name of a type, its methods with their types and their functions, the
// tags of fields and the packages of those that are not exported, the
// parameters and the results of function types, flags. The golden file
// has been read.
func TestDescriptions(t *testing.T) {
	prog, _ := loadProgramIn(t, "../../testdata/descriptions/types", withProbes(), lower.Options{})
	d := newDescriber(t, prog)
	names := []string{
		"main.Point", "*main.Point", "main.Named", "main.Number", "*main.Number",
		"main.Top", "*main.Top", "main.Repo", "main.Pair[int,string]", "main.Table", "main.Vec",
		"[dynamic]main.Point", "complex128", "error",
		"main.Speaker", "main.Hidden", "*main.Speaker",
		"main.Handler", "main.Opener", "func(int, ...string) bool",
		"struct { A int \"k:\\\"v\\\"\"; main.Base }",
		"func(main.Point, main.Point) float64", "func(*main.Point, int, int)",
		"func(main.Top, string, ...int) (string, int)",
	}
	for _, name := range names {
		if !d.describe(name) {
			var have []string
			for n := range d.byName {
				if strings.Contains(n, "main.") || strings.HasPrefix(n, "func") || strings.HasPrefix(n, "struct") {
					have = append(have, n)
				}
			}
			t.Errorf("the program has no description of %q; it has %q", name, have)
		}
	}
	compareText(t, "../../testdata/descriptions/types/want.txt", d.out.String())
}

// TestOneNumber dumps the descriptions of a program that prints one number
// and has no package reflect: they have no method, no tag and nothing of
// what reflect reads (SPEC §24.6).
func TestOneNumber(t *testing.T) {
	prog, _ := loadProgramIn(t, "../../testdata/descriptions/one-number", withProbes(), lower.Options{})
	d := newDescriber(t, prog)
	var names []string
	for _, g := range prog.Globals {
		if isDescription(g) {
			names = append(names, d.text(g.Init.(*lower.StaticList).Elems[0]))
		}
	}
	for _, name := range names {
		d.describe(name)
	}
	got := d.out.String()
	for _, g := range prog.Globals {
		if strings.HasSuffix(g.Symbol, "_refl") || strings.HasSuffix(g.Symbol, "_methods") || strings.HasSuffix(g.Symbol, "_rfields") {
			t.Errorf("the program has the table %s, which only a program that reaches runtime.ReflOf has", g.Symbol)
		}
	}
	if strings.Contains(got, "Refl") {
		t.Errorf("a description has a Refl:\n%s", got)
	}
	compareText(t, filepath.Join("../../testdata/descriptions/one-number", "want.txt"), got)
}

// TestReflectSizes builds four programs that differ only by what they
// import, with the native backend, and compares their sizes (SPEC §24.6): one
// that has no package that reaches the functions which read what reflect
// needs of a description, one that reaches them, one that imports the
// package reflect, and one that asks for a method by a name, which keeps
// every exported method of the types that the program puts into an
// interface. Each prints the same.
func TestReflectSizes(t *testing.T) {
	names := []string{"plain", "read", "reflect", "call"}
	sizes := map[string]int64{}
	var want string
	for _, name := range names {
		out := filepath.Join(t.TempDir(), name)
		res, err := build.Build(build.Options{
			Dir:     filepath.Join("../../testdata/descriptions", "size-"+name),
			Output:  out,
			Backend: build.BackendNative,
			Loader:  *withProbes(),
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() != 0 {
			t.Fatalf("size-%s has diagnostics", name)
		}
		info, err := os.Stat(out)
		if err != nil {
			t.Fatal(err)
		}
		sizes[name] = info.Size()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		got, err := exec.CommandContext(ctx, out).Output()
		cancel()
		if err != nil {
			t.Fatalf("size-%s: %v", name, err)
		}
		if name == "plain" {
			want = string(got)
		} else if string(got) != want {
			t.Errorf("size-%s prints %q, size-plain %q", name, got, want)
		}
	}
	t.Logf("sizes of the executables: plain %d, read %d, reflect %d, call %d", sizes["plain"], sizes["read"], sizes["reflect"], sizes["call"])
	if sizes["reflect"] <= sizes["plain"] {
		t.Errorf("the program that imports reflect is %d bytes, not more than the one that does not (%d)", sizes["reflect"], sizes["plain"])
	}
	if sizes["read"] <= sizes["plain"] {
		t.Errorf("the program that reads what reflect needs is %d bytes, not more than the one that does not (%d)", sizes["read"], sizes["plain"])
	}
	if sizes["call"] <= sizes["read"] {
		t.Errorf("the program that asks for a method by its name is %d bytes, not more than the one that does not (%d)", sizes["call"], sizes["read"])
	}
}

// TestDescriptionsWithoutFunctions loads the program of TestDescriptions
// with a library whose probe/call only reads descriptions, as probe/read
// does: the methods have their names and their types, and no function, and
// the exported methods that nothing else uses are not in the program (SPEC
// §24.6).
func TestDescriptionsWithoutFunctions(t *testing.T) {
	files := map[string]string{"probe/call/call.vare": testutil.ReflectProbes["probe/read/read.vare"]}
	files["probe/call/call.vare"] = strings.Replace(files["probe/call/call.vare"], "package read", "package call", 1)
	conf := &build.Config{Std: testutil.WithFiles(std.FS, files)}
	prog, _ := loadProgramIn(t, "../../testdata/descriptions/types", conf, lower.Options{})
	d := newDescriber(t, prog)
	for _, name := range []string{"main.Point", "*main.Point", "main.Top", "main.Pair[int,string]"} {
		if !d.describe(name) {
			t.Fatalf("the program has no description of %q", name)
		}
	}
	got := d.out.String()
	if !strings.Contains(got, "Name: \"Dist\"") || !strings.Contains(got, "Typ: &type \"func(main.Point, main.Point) float64\"") {
		t.Errorf("the methods of main.Point are not there:\n%s", got)
	}
	if strings.Contains(got, "Func: func ") {
		t.Errorf("a method has its function, and nothing asked for one:\n%s", got)
	}
	for _, f := range prog.Funcs {
		for _, method := range []string{"main_Point_Dist", "main_Point_Move", "main_Top_Describe", "main_Pair__int__string_Swap"} {
			if strings.HasPrefix(f.Symbol, method) {
				t.Errorf("the program has the function %s, which nothing calls", f.Symbol)
			}
		}
	}
}
