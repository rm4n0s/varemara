package lower_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
)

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
	prog, _ := loadProgramIn(t, "../../testdata/descriptions/types", &build.Config{}, lower.Options{})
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
// what reflect reads (SPEC §24.6), on the system of the test too. The dump is
// that of Linux: an os.File of macOS has one field more (dirrest_darwin.vare).
func TestOneNumber(t *testing.T) {
	for _, target := range []string{"linux/amd64", ""} {
		t.Run("target="+target, func(t *testing.T) {
			prog, _ := loadProgramIn(t, "../../testdata/descriptions/one-number", &build.Config{Target: target}, lower.Options{})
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
			if target != "" {
				compareText(t, filepath.Join("../../testdata/descriptions/one-number", "want.txt"), got)
			}
		})
	}
}

// TestReflectSizes builds three programs that differ only by what they
// import, with the native backend, and compares their sizes (SPEC §24.6): one
// that has no package that reads what reflect needs of a description, one
// that imports the package reflect, and one that calls a method by a name,
// which keeps every exported method of the types that the program puts into
// an interface. Each prints the same.
//
// On another machine than Linux on x86-64 the native backend writes the same
// programs as object files for Linux, whose sizes are compared, and nothing is
// run.
func TestReflectSizes(t *testing.T) {
	names := []string{"plain", "reflect", "call"}
	sizes := map[string]int64{}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Logf("the programs are for linux/amd64, and this machine is %s/%s: they are not run", runtime.GOOS, runtime.GOARCH)
		for _, name := range names {
			prog, _ := loadProgramIn(t, filepath.Join("../../testdata/descriptions", "size-"+name), &build.Config{Layer: build.LayerSys, Target: "linux/amd64"}, lower.Options{})
			unit, err := native.CompileUnit(prog, 0, nil)
			if err != nil {
				t.Fatal(err)
			}
			var object bytes.Buffer
			if err := obj.WriteObject(&object, unit); err != nil {
				t.Fatal(err)
			}
			sizes[name] = int64(object.Len())
		}
		compareSizes(t, sizes)
		return
	}
	var want string
	for _, name := range names {
		out := filepath.Join(t.TempDir(), name)
		res, err := build.Build(build.Options{
			Dir:     filepath.Join("../../testdata/descriptions", "size-"+name),
			Output:  out,
			Backend: build.BackendNative,
			Loader:  build.Config{},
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
	compareSizes(t, sizes)
}

// compareSizes checks that each program of TestReflectSizes is larger than the
// one before.
func compareSizes(t *testing.T, sizes map[string]int64) {
	t.Helper()
	t.Logf("sizes of the programs: plain %d, reflect %d, call %d", sizes["plain"], sizes["reflect"], sizes["call"])
	if sizes["reflect"] <= sizes["plain"] {
		t.Errorf("the program that imports reflect is %d bytes, not more than the one that does not (%d)", sizes["reflect"], sizes["plain"])
	}
	if sizes["call"] <= sizes["reflect"] {
		t.Errorf("the program that calls a method by its name is %d bytes, not more than the one that does not (%d)", sizes["call"], sizes["reflect"])
	}
}

// TestDescriptionsWithoutFunctions loads the program of TestDescriptions
// with a function ask that only reads the descriptions (types/ask-read.txt):
// the methods have their names and their types with a receiver, and no
// function, no type without it and no number of a signature, and the exported methods
// that nothing else uses are not in the program (SPEC §24.6).
func TestDescriptionsWithoutFunctions(t *testing.T) {
	dir := t.TempDir()
	for from, to := range map[string]string{"main.vare": "main.vare", "ask-read.txt": "ask.vare"} {
		text, err := os.ReadFile(filepath.Join("../../testdata/descriptions/types", from))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, to), text, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prog, _ := loadProgramIn(t, dir, &build.Config{}, lower.Options{})
	d := newDescriber(t, prog)
	for _, name := range []string{"main.Point", "*main.Point", "main.Top", "main.Pair[int,string]"} {
		if !d.describe(name) {
			t.Fatalf("the program has no description of %q", name)
		}
	}
	got := d.out.String()
	if !strings.Contains(got, "Name: \"Dist\"") || !strings.Contains(got, "Full: &type \"func(main.Point, main.Point) float64\"") {
		t.Errorf("the methods of main.Point are not there:\n%s", got)
	}
	// reflect.Type has Method, so the type with the receiver is there; the one
	// without it is for a program that calls a method of a value, and none
	// asks for a function or a number.
	if strings.Contains(got, "Func: func ") || strings.Contains(got, "Typ: &type \"func(main.Point) float64\"") || strings.Contains(got, "Shape: ") {
		t.Errorf("a method has its function, its type without the receiver or a number, and nothing asked for one:\n%s", got)
	}
	if strings.Contains(got, "PtrTo: ") {
		t.Errorf("a description has the pointer to the type, and nothing asked for one:\n%s", got)
	}
	if len(prog.CallShapes) != 0 {
		t.Errorf("the program has %d signatures to call", len(prog.CallShapes))
	}
	for _, f := range prog.Funcs {
		for _, method := range []string{"main_Point_Dist", "main_Point_Move", "main_Top_Describe", "main_Pair__int__string_Swap"} {
			if strings.HasPrefix(f.Symbol, method) {
				t.Errorf("the program has the function %s, which nothing calls", f.Symbol)
			}
		}
	}
}

// manyTypes writes a program with n struct types of 8 methods with a value
// receiver and one with a pointer receiver each, a pointer to each of which is
// put into an interface, and which reaches reflect.TypeOf and nothing else of
// reflect (finding 6 of the review of M40).
func manyTypes(n int) string {
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n\t\"fmt\"\n\t\"reflect\"\n)\n\n")
	for i := range n {
		fmt.Fprintf(&b, "type T%d struct {\n\tA int\n\tB string\n\tC *T%d\n}\n", i, (i+1)%n)
		for j := range 8 {
			fmt.Fprintf(&b, "func (t T%d) M%d(a int, b T%d) (int, string) { return a + %d, t.B }\n", i, j, (i+j)%n, j)
		}
		fmt.Fprintf(&b, "func (t *T%d) P(a *T%d) { t.A++ }\n", i, (i+2)%n)
	}
	b.WriteString("\nfunc main() {\n\tsum := 0\n")
	for i := range n {
		fmt.Fprintf(&b, "\t{\n\t\tx := &T%d{A: %d}\n\t\tvar a any = x\n\t\t_ = a\n\t\tsum += x.A\n\t}\n", i, i)
	}
	b.WriteString("\tvar z any = &T0{}\n\tt := reflect.TypeOf(z)\n\tfmt.Println(sum, t.NumMethod(), t.Elem().Name())\n}\n")
	return b.String()
}

// descriptionCount returns the number of descriptions of types in the
// program that manyTypes(n) writes, the number of its globals, and the
// names of the descriptions of pointers to the types of methods.
func descriptionCount(t *testing.T, n int, extra string) (descs, globals int, pointers []string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(manyTypes(n)), 0o644); err != nil {
		t.Fatal(err)
	}
	if extra != "" {
		if err := os.WriteFile(filepath.Join(dir, "extra.vare"), []byte(extra), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prog, _ := loadProgramIn(t, dir, &build.Config{}, lower.Options{})
	d := newDescriber(t, prog)
	for name := range d.byName {
		if strings.HasPrefix(name, "*func(") && strings.Contains(name, "main.T") {
			pointers = append(pointers, name)
		}
	}
	for _, g := range prog.Globals {
		if isDescription(g) {
			descs++
		}
	}
	return descs, len(prog.Globals), pointers
}

// TestDescriptionsGrowLinearly counts what a program of many types and
// methods that reaches reflect.TypeOf writes: the number of descriptions
// and of globals grows by the same amount for each type, so the build of it
// grows with the number of types and not with its square, and no pointer
// is written to the type of a method, nor to any type, when the program
// never asks for one (reflect.PointerTo, Addr, New). It counts and does not
// measure a time.
func TestDescriptionsGrowLinearly(t *testing.T) {
	d0, g0, _ := descriptionCount(t, 20, "")
	d1, g1, p1 := descriptionCount(t, 100, "")
	d2, g2, p2 := descriptionCount(t, 300, "")
	if len(p1)+len(p2) != 0 {
		t.Errorf("the program has %d and %d descriptions of pointers to the types of methods, like %q", len(p1), len(p2), append(p1, p2...)[0])
	}
	perDesc, perGlobal := (d1-d0)/80, (g1-g0)/80
	if d2 != d1+200*perDesc || g2 != g1+200*perGlobal {
		t.Errorf("300 types have %d descriptions and %d globals; the line of 20 and 100 types (%d, %d and %d, %d) gives %d and %d", d2, g2, d0, g0, d1, g1, d1+200*perDesc, g1+200*perGlobal)
	}
	// What a type costs: its description, the pointer to it that the program
	// puts into an interface, the types of its fields, and the type of each
	// of its 9 methods with the receiver, and no more.
	if perDesc > 24 || perGlobal > 120 {
		t.Errorf("a type has %d descriptions and %d globals, want at most 24 and 120", perDesc, perGlobal)
	}
	// With the pointer to a type asked for, a type has the pointer to it and to
	// each type it is made of (but none to the type of a method).
	d3, _, p3 := descriptionCount(t, 100, "package main\n\nimport \"reflect\"\n\nfunc init() { _ = reflect.PointerTo(reflect.TypeOf(0)) }\n")
	if len(p3) != 0 {
		t.Errorf("the program that asks for a pointer has %d descriptions of pointers to the types of methods, like %q", len(p3), p3[0])
	}
	if d3 <= d1 || d3 > d1+d1*8 {
		t.Errorf("100 types with pointers have %d descriptions, without %d", d3, d1)
	}
}
