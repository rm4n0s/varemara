package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// checkSource parses and checks the files of one package, each given as
// its source text, and returns the result with the diagnostics as the
// lines that Print writes, sorted. The files are named a.vare, b.vare...
func checkSource(t testing.TB, srcs ...string) (*Result, []string) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	var files []*ast.File
	for i, src := range srcs {
		name := string(rune('a'+i)) + ".vare"
		file := set.Add(&source.File{Name: name, Content: []byte(src)})
		files = append(files, parser.ParseFile(file, &diags))
	}
	if diags.Len() != 0 {
		var out strings.Builder
		if err := diags.Print(&out, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("the test source does not parse:\n%s", out.String())
	}
	res := Check(files, set, &diags)
	diags.Sort(set)
	var out strings.Builder
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	var lines []string
	if out.Len() > 0 {
		lines = strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	}
	return res, lines
}

// mustCheck is checkSource for a source without mistakes.
func mustCheck(t testing.TB, srcs ...string) *Result {
	t.Helper()
	res, diags := checkSource(t, srcs...)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	return res
}

// lookup returns the package-level object name of res.
func lookup(t testing.TB, res *Result, name string) Object {
	t.Helper()
	obj := res.Pkg.Scope().Lookup(name)
	if obj == nil {
		t.Fatalf("no object %s in the package", name)
	}
	return obj
}

func sameLines(got, want []string) bool {
	return strings.Join(got, "\n") == strings.Join(want, "\n")
}

func TestTypeString(t *testing.T) {
	tests := []struct {
		src  string // a type expression
		want string
	}{
		{"int", "int"},
		{"uint8", "uint8"},
		{"byte", "byte"},
		{"rune", "rune"},
		{"float64", "float64"},
		{"string", "string"},
		{"bool", "bool"},
		{"uintptr", "uintptr"},
		{"error", "error"},
		{"tag", "tag"},
		{"route", "route"},
		{"place", "place"},
		{"any", "any"},
		{"*int", "*int"},
		{"**string", "**string"},
		{"[4]byte", "[4]byte"},
		{"[2 * N]int", "[6]int"},
		{"[N][2]bool", "[3][2]bool"},
		{"[]string", "[]string"},
		{"[dynamic]*int", "[dynamic]*int"},
		{"map[string][]int", "map[string][]int"},
		{"(int)", "int"},
		{"struct{}", "struct{}"},
		{"struct{ x, y int }", "struct{x int; y int}"},
		{"struct{ Name string `json:\"name\"`; n int }", "struct{Name string `json:\"name\"`; n int}"},
		{"func()", "func()"},
		{"func(int, string) bool", "func(int, string) bool"},
		{"func(a int, b ...string) (n int, ok bool)", "func(a int, b ...string) (n int, ok bool)"},
		{"func(p []byte) int cant", "func(p []byte) int cant"},
		{"func(p []byte) int cant EOF, ReadFailed", "func(p []byte) int cant EOF, ReadFailed"},
		{"func() grows Moved, Stopped", "func() grows Moved, Stopped"},
		{"func() (int, bool) cant Bad grows Counted", "func() (int, bool) cant Bad grows Counted"},
		{"interface{ Split(s string, sep string = \",\") []string }", "interface{Split(s string, sep string) []string}"},
		{"interface{}", "any"},
		{"interface{ Close() }", "interface{Close()}"},
		{"interface{ Read(p []byte) int cant EOF; Close() }", "interface{Read(p []byte) int cant EOF; Close()}"},
		{"interface{ Closer; Flush() cant }", "interface{p.Closer; Flush() cant}"},
		{"Celsius", "p.Celsius"},
		{"*Node", "*p.Node"},
		{"[]Closer", "[]p.Closer"},
		{"Alias", "p.Celsius"},
		{"map[Celsius]func(Node) *Node", "map[p.Celsius]func(p.Node) *p.Node"},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			res := mustCheck(t, `package p
const N = 3
type Celsius float64
type Alias = Celsius
type Node struct { next *Node; value int }
type Closer interface { Close() }
type T = `+tt.src+"\n")
			typ := lookup(t, res, "T").Type()
			if got := typ.String(); got != tt.want {
				t.Errorf("String() = %s, want %s", got, tt.want)
			}
			// Without the name of the package, as a message of the package
			// itself writes it.
			unqualified := TypeString(typ, func(*Package) string { return "" })
			if want := strings.ReplaceAll(tt.want, "p.", ""); unqualified != want {
				t.Errorf("TypeString without a package = %s, want %s", unqualified, want)
			}
		})
	}
}

func TestNamedTypes(t *testing.T) {
	res := mustCheck(t, `package p
type A B
type B C
type C struct { x int }
type D = A
type E *E
type List struct { next *List; items []List; byName map[string]List; f func(List) List }
`)
	for _, tt := range []struct{ name, typ, underlying string }{
		{"A", "p.A", "struct{x int}"},
		{"B", "p.B", "struct{x int}"},
		{"C", "p.C", "struct{x int}"},
		{"D", "p.A", "struct{x int}"},
		{"E", "p.E", "*p.E"},
		{"List", "p.List", "struct{next *p.List; items []p.List; byName map[string]p.List; f func(p.List) p.List}"},
	} {
		obj := lookup(t, res, tt.name).(*TypeName)
		if got := obj.Type().String(); got != tt.typ {
			t.Errorf("%s: type %s, want %s", tt.name, got, tt.typ)
		}
		if got := obj.Type().Underlying().String(); got != tt.underlying {
			t.Errorf("%s: underlying type %s, want %s", tt.name, got, tt.underlying)
		}
		if _, isNamed := obj.Type().Underlying().(*Named); isNamed {
			t.Errorf("%s: the underlying type is a named type", tt.name)
		}
	}
	if d := lookup(t, res, "D").(*TypeName); !d.IsAlias() {
		t.Error("D is not an alias")
	}
	if a := lookup(t, res, "A").(*TypeName); a.IsAlias() {
		t.Error("A is an alias")
	}
}

func TestIdentical(t *testing.T) {
	tests := []struct {
		a, b string // type expressions
		want bool
	}{
		{"int", "int", true},
		{"int", "int64", false},
		{"int", "uint", false},
		{"byte", "uint8", true},
		{"rune", "int32", true},
		{"byte", "int8", false},
		{"float32", "float64", false},
		{"string", "string", true},
		{"error", "error", true},
		{"error", "tag", false},
		{"route", "string", false},
		{"*int", "*int", true},
		{"*int", "*uint", false},
		{"[4]int", "[4]int", true},
		{"[4]int", "[2 + 2]int", true},
		{"[4]int", "[5]int", false},
		{"[4]int", "[4]uint", false},
		{"[]int", "[]int", true},
		{"[]int", "[4]int", false},
		{"[]byte", "[]uint8", true},
		{"[dynamic]int", "[dynamic]int", true},
		{"[dynamic]int", "[]int", false},
		{"map[string]int", "map[string]int", true},
		{"map[string]int", "map[string]uint", false},
		{"map[string]int", "map[int]int", false},
		{"struct{ x int }", "struct{ x int }", true},
		{"struct{ x, y int }", "struct{ x int; y int }", true},
		{"struct{ x int }", "struct{ y int }", false},
		{"struct{ x int }", "struct{ x uint }", false},
		{"struct{ x int; y int }", "struct{ y int; x int }", false},
		{"struct{ x int `a` }", "struct{ x int `a` }", true},
		{"struct{ x int `a` }", "struct{ x int `b` }", false},
		{"struct{ x int `a` }", "struct{ x int }", false},
		{"func()", "func()", true},
		{"func(int) bool", "func(int) bool", true},
		{"func(a int) (ok bool)", "func(b int) bool", true},
		{"func(int)", "func(uint)", false},
		{"func(int)", "func(int, int)", false},
		{"func() int", "func()", false},
		{"func(...int)", "func(...int)", true},
		{"func(...int)", "func([]int)", false},
		{"func() cant", "func() cant", true},
		{"func() cant", "func()", false},
		{"func() cant A", "func() cant B", true},
		{"func() cant A", "func() cant", true},
		{"func() grows A", "func()", true},
		{"interface{ Split(s string, sep string = \",\") }", "interface{ Split(string, string) }", true},
		{"interface{}", "any", true},
		{"interface{ Close() }", "interface{ Close() }", true},
		{"interface{ Close(); Flush() }", "interface{ Flush(); Close() }", true},
		{"interface{ Close() }", "interface{ Close() cant }", false},
		{"interface{ Close() }", "interface{ Close(); Flush() }", false},
		{"interface{ Close() }", "Closer", false},
		{"interface{ Close() }", "CloserAlias", true},
		{"interface{ Closer; Flush() }", "interface{ Flush(); Close() }", true},
		{"Celsius", "Celsius", true},
		{"Celsius", "float64", false},
		{"Celsius", "Kelvin", false},
		{"Alias", "Celsius", true},
		{"*Celsius", "*Alias", true},
		{"[]Celsius", "[]Kelvin", false},
		{"Pair", "struct{ a, b int }", false},
	}
	for _, tt := range tests {
		t.Run(tt.a+" and "+tt.b, func(t *testing.T) {
			res := mustCheck(t, `package p
type Celsius float64
type Kelvin float64
type Alias = Celsius
type Pair struct { a, b int }
type Closer interface { Close() }
type CloserAlias = interface { Close() }
type A = `+tt.a+`
type B = `+tt.b+"\n")
			a, b := lookup(t, res, "A").Type(), lookup(t, res, "B").Type()
			if got := Identical(a, b); got != tt.want {
				t.Errorf("Identical(%s, %s) = %v, want %v", a, b, got, tt.want)
			}
			if got := Identical(b, a); got != tt.want {
				t.Errorf("Identical(%s, %s) = %v, want %v", b, a, got, tt.want)
			}
			// A table indexed by IdentityKey finds a type by the types that are
			// identical to it, so identical types share a key.
			if tt.want && IdentityKey(a) != IdentityKey(b) {
				t.Errorf("IdentityKey(%s) = %q, IdentityKey(%s) = %q, but they are identical", a, IdentityKey(a), b, IdentityKey(b))
			}
		})
	}
}

// TestIdentityKey checks that types that have little in common do not share
// a key, which is what makes the lookup of a description a lookup.
func TestIdentityKey(t *testing.T) {
	keys := map[string]string{}
	for _, name := range []string{"int", "string", "*int", "[]int", "[4]int", "[dynamic]int", "map[string]int", "func(int) bool", "func(int) bool cant", "func(...int)", "struct{ x int }", "Celsius", "Kelvin"} {
		res := mustCheck(t, "package p\ntype Celsius float64\ntype Kelvin float64\ntype A = "+name+"\n")
		key := IdentityKey(lookup(t, res, "A").Type())
		if other, dup := keys[key]; dup {
			t.Errorf("%s and %s have the key %q", name, other, key)
		}
		keys[key] = name
	}
}

// covers: VR-0033
func TestUniverse(t *testing.T) {
	// SPEC §4.4.
	types := strings.Fields("bool byte rune int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr float32 float64 complex64 complex128 string any comparable error tag route place")
	consts := strings.Fields("true false iota")
	funcs := strings.Fields("new make free freeAll clone append len cap copy delete min max clear complex real imag panic print println here branch")
	for _, name := range types {
		if _, ok := Universe.Lookup(name).(*TypeName); !ok {
			t.Errorf("%s is not a predeclared type", name)
		}
	}
	for _, name := range consts {
		if _, ok := Universe.Lookup(name).(*Const); !ok {
			t.Errorf("%s is not a predeclared constant", name)
		}
	}
	if _, ok := Universe.Lookup("nil").(*Nil); !ok {
		t.Error("nil is not predeclared")
	}
	for _, name := range funcs {
		if _, ok := Universe.Lookup(name).(*Builtin); !ok {
			t.Errorf("%s is not a predeclared function", name)
		}
	}
	if got, want := Universe.Len(), len(types)+len(consts)+1+len(funcs); got != want {
		t.Errorf("the universe has %d names, want %d: %v", got, want, Universe.Names())
	}
	if Universe.Parent() != nil {
		t.Error("the universe has a parent")
	}
}

func TestScope(t *testing.T) {
	pkg := NewPackage("p", "p")
	if pkg.Scope().Parent() != Universe {
		t.Error("the scope of a package is not inside the universe")
	}
	file := NewScope(pkg.Scope(), 10, 100, "file")
	block := NewScope(file, 20, 50, "block")
	x := NewVar(30, pkg, "x", Typ[Int])
	if alt := block.Insert(x); alt != nil {
		t.Fatalf("Insert returned %v", alt)
	}
	x.setScopePos(32)
	if alt := block.Insert(NewVar(40, pkg, "x", Typ[String])); alt != x {
		t.Errorf("a second Insert returned %v, want the first x", alt)
	}
	if x.Parent() != block {
		t.Error("Insert did not set the parent")
	}
	y := NewVar(5, pkg, "y", Typ[Int])
	pkg.Scope().Insert(y)

	tests := []struct {
		name      string
		pos       source.Pos
		wantScope *Scope
		wantObj   Object
	}{
		{"x", source.NoPos, block, x},
		{"x", 45, block, x},
		{"x", 32, block, x},
		{"x", 31, nil, nil}, // before its declaration
		{"y", 31, pkg.Scope(), y},
		{"int", 31, Universe, Universe.Lookup("int")},
		{"z", 31, nil, nil},
	}
	for _, tt := range tests {
		s, obj := block.LookupParent(tt.name, tt.pos)
		if s != tt.wantScope || obj != tt.wantObj {
			t.Errorf("LookupParent(%s, %d) = %v, %v", tt.name, tt.pos, s, obj)
		}
	}
	if file.NumChildren() != 1 || file.Child(0) != block || pkg.Scope().NumChildren() != 1 {
		t.Error("the scopes are not linked to their children")
	}
	if got := strings.Join(block.Names(), " "); got != "x" {
		t.Errorf("Names() = %q", got)
	}
	if block.Pos() != 20 || block.End() != 50 {
		t.Errorf("extent = [%d, %d)", block.Pos(), block.End())
	}
}
