package types

import (
	"go/constant"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestEmbeddedFieldDiagnostics checks what may stand in a field without a
// name, the name that two fields of one depth have, and a literal that names
// a promoted field (SPEC §24.3).
func TestEmbeddedFieldDiagnostics(t *testing.T) {
	const decls = `package p

type A struct{ x, a int }
type B struct{ x, b int }
type I interface{ M() }
type Ptr *A
type Box[T any] struct{ v T }
type Wrap[T any] struct{ w T }

`
	tests := []struct {
		name string
		src  string
		want []string // a part of each diagnostic, in the order of the lines; nil for none
	}{
		{"a type", "type T struct{ A }", nil},
		{"a pointer to a type", "type T struct{ *A }", nil},
		{"an interface", "type T struct{ I }", nil},
		{"a type of the language", "type T struct{ int; *string }", nil},
		{"a generic type", "type T struct{ Box[int]; *Wrap[string] }", nil},
		{"a pointer type", "type T struct{ Ptr }", []string{"embedded field type cannot be a pointer"}},
		{"a pointer to a pointer type", "type T struct{ *Ptr }", []string{"embedded field type cannot be a pointer"}},
		{"a pointer to an interface", "type T struct{ *I }", []string{"embedded field type cannot be a pointer to an interface"}},
		{"a type parameter", "type T[P any] struct{ P }\nvar _ T[int]", []string{"embedded field type cannot be a (pointer to a) type parameter"}},
		{"a pointer to a type parameter", "type T[P any] struct{ *P }\nvar _ T[int]", []string{"embedded field type cannot be a (pointer to a) type parameter"}},
		{"a type that an alias names is no type parameter", "type Alias = int\ntype T[P any] struct{ Alias; v P }\nvar _ T[int]", nil},
		{"the same name twice", "type T struct{ A; A }", []string{"A redeclared"}},
		{"a field with the name of the type", "type T struct{ A; A int }", []string{"A redeclared"}},
		{"the name of a pointer to the type", "type T struct{ A; *A }", []string{"A redeclared"}},
		{"the name of an instance", "type T struct{ Box[int]; Box[string] }", []string{"Box redeclared"}},
		{"a type that holds itself", "type T struct{ T }", []string{"invalid recursive type: T refers to itself"}},
		{"a pointer to itself", "type T struct{ *T }", nil},
		{"two that hold each other", "type T struct{ U }\ntype U struct{ T }", []string{"invalid recursive type"}},
		{"two that point to each other", "type T struct{ *U }\ntype U struct{ *T }", nil},

		{"the field of an embedded struct", "type T struct{ A }\nfunc f(t T) int { return t.a }", nil},
		{"through a pointer", "type T struct{ *A }\nfunc f(t T) int { return t.a }", nil},
		{"of two of one depth", "type T struct{ A; B }\nfunc f(t T) int { return t.x }", []string{"ambiguous selector t.x"}},
		{"of two of one depth, assigned", "type T struct{ A; B }\nfunc f(t *T) { t.x = 1 }", []string{"ambiguous selector t.x"}},
		{"of two of one depth, by the type", "type T struct{ A; B }\nfunc f(t T) int { return t.A.x + t.B.x }", nil},
		{"of two of one depth, one of them is not named", "type T struct{ A; B }\nfunc f(t T) int { return t.a + t.b }", nil},
		{"the outer field wins", "type T struct{ A; x string }\nfunc f(t T) string { return t.x }", nil},
		{"the outer field is the one that is assigned", "type T struct{ A; x string }\nfunc f(t *T) { t.x = 1 }", []string{"cannot use 1 (untyped int constant) as string value in assignment"}},
		{"the nearer wins over two", "type T struct{ A; B; C }\ntype C struct{ x bool }\nfunc f(t T) bool { return t.x }", []string{"ambiguous selector t.x"}},
		{"one of depth 1 and two of depth 2", "type T struct{ U; C }\ntype U struct{ A; B }\ntype C struct{ x bool }\nfunc f(t T) bool { return t.x }", nil},
		{"two of depth 2 through one name", "type T struct{ U; V }\ntype U struct{ A }\ntype V struct{ B }\nfunc f(t T) int { return t.x }", []string{"ambiguous selector t.x"}},
		{"one type found twice", "type T struct{ U; V }\ntype U struct{ A }\ntype V struct{ A }\nfunc f(t T) int { return t.x }", []string{"ambiguous selector t.x"}},
		{"through a cycle of pointers", "type T struct{ *T; x int }\nfunc f(t T) int { return t.T.T.x }", nil},
		{"a name that a cycle does not have", "type T struct{ *T }\nfunc f(t T) int { return t.x }", []string{"t.x undefined (type T has no field or method x)"}},
		{"a pointer to a pointer is not followed", "type T struct{ A }\nfunc f(t **T) int { return t.a }", []string{"a pointer to a pointer is not followed"}},
		{"a method of the type is nearer than a field of an embedded one", "type T struct{ A }\nfunc (T) a() int { return 1 }\nfunc f(t T) int { return t.a() }", nil},

		{"a literal names the field", "type T struct{ A; n int }\nvar _ = T{A: A{x: 1}, n: 2}", nil},
		{"a literal with the values in order", "type T struct{ A; n int }\nvar _ = T{A{x: 1}, 2}", nil},
		{"a literal with a promoted field", "type T struct{ A; n int }\nvar _ = T{x: 1}", []string{"cannot use promoted field A.x in struct literal of type T"}},
		{"a literal with a field that is three deep", "type T struct{ U }\ntype U struct{ A }\nvar _ = T{x: 1}", []string{"cannot use promoted field U.A.x in struct literal of type T"}},
		{"a literal with an unknown field", "type T struct{ A }\nvar _ = T{y: 1}", []string{"unknown field y in struct literal of type T"}},
		{"a literal with the wrong type", "type T struct{ A }\nvar _ = T{A: 1}", []string{"cannot use 1 (untyped int constant) as A value in struct literal"}},
		{"a literal of a pointer field", "type T struct{ *A }\nvar _ = T{A: &A{}}\nvar _ = T{A: A{}}", []string{"cannot use A{…} (value of type A) as *A value in struct literal"}},
		{"a literal that names a field twice", "type T struct{ A }\nvar _ = T{A: A{}, A: A{}}", []string{"duplicate field name A in struct literal"}},

		{"the address of a promoted field", "type T struct{ A }\nfunc f(t *T) *int { return &t.a }", nil},
		{"a promoted field of a value that has no address", "type T struct{ A }\nfunc g() T { return T{} }\nfunc f() { g().a = 1 }", []string{"cannot assign to g().a"}},
		{"a promoted field behind an embedded pointer of a value that has no address", "type T struct{ *A }\nfunc g() T { return T{} }\nfunc f() { g().a = 1 }", nil},
		{"the address of a promoted field of a packed struct", "//vare:packed\ntype T struct {\n\ttag uint8\n\tA\n}\nfunc f(t *T) *int { return &t.a }", []string{"cannot take the address of t.a: it lies in the packed struct T"}},
		{"the address of a field behind an embedded pointer of a packed struct", "//vare:packed\ntype T struct {\n\ttag uint8\n\t*A\n}\nfunc f(t *T) *int { return &t.a }", nil},
		{"the address of a field of a packed struct that is embedded", "//vare:packed\ntype P struct {\n\ttag uint8\n\ta int\n}\ntype T struct{ P }\nfunc f(t *T) *int { return &t.a }", []string{"cannot take the address of t.a: it lies in the packed struct P"}},
		{"a promoted field of a map element", "type T struct{ A }\nfunc f(m map[string]T) { m[\"k\"].a = 1 }", []string{"cannot assign to m[\"k\"].a"}},
		{"a promoted field behind a pointer of a map element", "type T struct{ *A }\nfunc f(m map[string]T) { m[\"k\"].a = 1 }", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, decls+tt.src+"\n")
			if len(diags) != len(tt.want) {
				t.Fatalf("diagnostics:\n%s\nwant %d, with %q", strings.Join(diags, "\n"), len(tt.want), tt.want)
			}
			for i, want := range tt.want {
				if !strings.Contains(diags[i], want) {
					t.Errorf("diagnostic %d is %q, want it to contain %q", i, diags[i], want)
				}
			}
		})
	}
}

// TestEmbeddedSelections checks what the checker records for "x.f" with a
// field f that an embedded struct has: the path of fields that it goes
// through, whether a pointer is followed on the way, and the field itself.
func TestEmbeddedSelections(t *testing.T) {
	const src = `package p

type Leaf struct{ v int }
type Mid struct {
	Leaf
	m int
}
type Top struct {
	Mid
	t int
}
type PtrMid struct{ *Mid }
type Outer struct {
	PtrMid
	o int
}
type Shadow struct {
	Leaf
	v string
}

func f(t Top, pt *Top, o Outer, s Shadow) {
	_ = t.t
	_ = t.m
	_ = t.v
	_ = t.Mid.Leaf.v
	_ = pt.v
	_ = o.m
	_ = o.v
	_ = s.v
	_ = s.Leaf.v
	_ = o.PtrMid
	_ = o.PtrMid.Mid
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	type want struct {
		path     []int
		indirect bool
		typ      string
	}
	tests := map[string]want{
		"t.t":           {[]int{1}, false, "int"},
		"t.m":           {[]int{0, 1}, false, "int"},
		"t.v":           {[]int{0, 0, 0}, false, "int"},
		"t.Mid.Leaf.v":  {[]int{0}, false, "int"},
		"pt.v":          {[]int{0, 0, 0}, true, "int"},
		"o.m":           {[]int{0, 0, 1}, true, "int"},
		"o.v":           {[]int{0, 0, 0, 0}, true, "int"},
		"s.v":           {[]int{1}, false, "string"},
		"s.Leaf.v":      {[]int{0}, false, "int"},
		"t.Mid.Leaf":    {[]int{0}, false, "p.Leaf"},
		"o.PtrMid.Mid":  {[]int{0}, false, "*p.Mid"},
		"t.Mid":         {[]int{0}, false, "p.Mid"},
		"o.PtrMid":      {[]int{0}, false, "p.PtrMid"},
		"s.Leaf":        {[]int{0}, false, "p.Leaf"},
		"t.Mid.Leaf.v ": {nil, false, ""},
	}
	delete(tests, "t.Mid.Leaf.v ")
	seen := map[string]bool{}
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			e, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			sel := res.Info.Selections[e]
			name := ExprString(e)
			w, ok := tests[name]
			if !ok || sel == nil {
				return true
			}
			// "t.Mid.Leaf.v" has the selectors t.Mid and t.Mid.Leaf inside:
			// each is looked at where it is written.
			if got := sel.Path(); !slices.Equal(got, w.path) {
				t.Errorf("%s: path %v, want %v", name, got, w.path)
			}
			if sel.Indirect() != w.indirect {
				t.Errorf("%s: indirect %v, want %v", name, sel.Indirect(), w.indirect)
			}
			if got := sel.Obj().Type().String(); got != w.typ {
				t.Errorf("%s: type %s, want %s", name, got, w.typ)
			}
			if got := sel.Index(); got != w.path[len(w.path)-1] {
				t.Errorf("%s: index %d, want %d", name, got, w.path[len(w.path)-1])
			}
			seen[name] = true
			return true
		})
	}
	for name := range tests {
		if !seen[name] {
			t.Errorf("no selection of %s", name)
		}
	}
}

// TestEmbeddedFieldNames checks the fields that embedded ones make: the name
// of the type, Embedded, and how the struct type is written and compared: an embedded field and a field with the name of its type are two fields.
// covers: VR-0194 VR-0195 VR-2116 VR-2119 VR-2128
func TestEmbeddedFieldNames(t *testing.T) {
	const src = `package p

type Base struct{ n int }

type Box[T any] struct{ v T }

type Embedded struct {
	Base
	Box[int]
	x int
}

type Named struct {
	Base Base
	x    int
}

type Embedded2 struct {
	Base
	x int
}

type Pointer struct{ *Base }
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	under := func(name string) *Struct {
		return res.Pkg.Scope().Lookup(name).Type().Underlying().(*Struct)
	}
	e := under("Embedded")
	var names []string
	var embedded []bool
	for i := 0; i < e.NumFields(); i++ {
		names = append(names, e.Field(i).Name())
		embedded = append(embedded, e.Field(i).Embedded())
	}
	if want := []string{"Base", "Box", "x"}; !slices.Equal(names, want) {
		t.Errorf("the fields are %v, want %v", names, want)
	}
	if want := []bool{true, true, false}; !slices.Equal(embedded, want) {
		t.Errorf("the fields are embedded: %v, want %v", embedded, want)
	}
	if got, want := under("Embedded2").String(), "struct{p.Base; x int}"; got != want {
		t.Errorf("the type is written %q, want %q", got, want)
	}
	if got, want := under("Named").String(), "struct{Base p.Base; x int}"; got != want {
		t.Errorf("the type is written %q, want %q", got, want)
	}
	if got, want := under("Pointer").String(), "struct{*p.Base}"; got != want {
		t.Errorf("the type is written %q, want %q", got, want)
	}
	if Identical(under("Embedded2"), under("Named")) {
		t.Errorf("a struct with an embedded field is the type of one with a field of that name")
	}
	if !Identical(under("Embedded2"), under("Embedded2")) {
		t.Errorf("a struct is not the type that it is")
	}
}

// TestEmbeddedSizes checks that a struct with an embedded field has the size,
// the alignment and the offsets of the same struct with a field that has a
// name (SPEC §5, §21), and that unsafe.Offsetof of a promoted field is the
// offset of the embedded field and the one of the field in it.
func TestEmbeddedSizes(t *testing.T) {
	const src = `package p

import "unsafe"

type Base struct {
	id   int32
	name string
	ok   bool
}

type Wide struct {
	Base
	extra int8
	more  int64
}

type WideNamed struct {
	Base  Base
	extra int8
	more  int64
}

type Tiny struct {
	flag bool
	Base
}

type TinyNamed struct {
	flag bool
	Base Base
}

type Ptrs struct {
	flag bool
	*Base
	n int16
}

type PtrsNamed struct {
	flag bool
	Base *Base
	n    int16
}

//vare:packed
type Packed struct {
	tag uint8
	Base
	z uint8
}

//vare:packed
type PackedNamed struct {
	tag  uint8
	Base Base
	z    uint8
}

type Deep struct {
	flag bool
	Wide
}

var w Wide
var d Deep
var p Ptrs
var pk Packed

const (
	offBase = unsafe.Offsetof(w.Base)
	offID   = unsafe.Offsetof(w.id)
	offName = unsafe.Offsetof(w.name)
	offOK   = unsafe.Offsetof(w.ok)
	offMore = unsafe.Offsetof(w.more)
	offDeep = unsafe.Offsetof(d.name)
	offPtr  = unsafe.Offsetof(p.Base)
	offPack = unsafe.Offsetof(pk.name)
)
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	typ := func(name string) Type { return res.Pkg.Scope().Lookup(name).Type() }
	for _, pair := range [][2]string{{"Wide", "WideNamed"}, {"Tiny", "TinyNamed"}, {"Ptrs", "PtrsNamed"}, {"Packed", "PackedNamed"}} {
		a, b := typ(pair[0]), typ(pair[1])
		if Sizes64.Sizeof(a) != Sizes64.Sizeof(b) || Sizes64.Alignof(a) != Sizes64.Alignof(b) {
			t.Errorf("%s has size %d and alignment %d, %s has %d and %d", pair[0], Sizes64.Sizeof(a), Sizes64.Alignof(a), pair[1], Sizes64.Sizeof(b), Sizes64.Alignof(b))
		}
		if got, want := Sizes64.Offsetsof(a.Underlying().(*Struct)), Sizes64.Offsetsof(b.Underlying().(*Struct)); !slices.Equal(got, want) {
			t.Errorf("the offsets of %s are %v, those of %s %v", pair[0], got, pair[1], want)
		}
	}
	consts := map[string]int64{
		"offBase": 0, "offID": 0, "offName": 8, "offOK": 24, "offMore": 40,
		"offDeep": 8 + 8, // flag, then Wide at 8, whose Base is at 0 and whose name is at 8 in it
		"offPtr":  8,
		"offPack": 1 + 8, // tag, then Base without padding (it is not packed itself: its name is at 8 in it)
	}
	for name, want := range consts {
		obj, ok := res.Pkg.Scope().Lookup(name).(*Const)
		if !ok {
			t.Fatalf("no constant %s", name)
		}
		got, _ := constant.Int64Val(obj.Val())
		if got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
}
