package types

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestMethodSets checks the method sets of S and *S when T or *T is
// embedded, for a method with a value receiver and for one with a pointer
// receiver (SPEC §24.3: Go's rules): the cause is what the checker says
// when the value does not implement the interface.
func TestMethodSets(t *testing.T) {
	const decls = `package p

type T struct{ n int }

func (T) Val() int  { return 0 }
func (*T) Ptr() int { return 0 }

type V interface{ Val() int }
type P interface{ Ptr() int }
type Both interface {
	V
	P
}

type S struct{ T }
type SP struct{ *T }
type Deep struct{ S }
type DeepP struct{ *S }
type DeepPP struct{ SP }
type Named struct{ I V }
type Box[X any] struct{ x X }

func (Box[X]) Val() int  { return 0 }
func (*Box[X]) Ptr() int { return 0 }

type G struct{ Box[int] }
type GP struct{ *Box[int] }

type Num int

func (Num) Val() int  { return 0 }
func (*Num) Ptr() int { return 0 }

type Names []string

func (Names) Val() int { return 0 }

type SN struct{ Num }
type SNP struct{ *Num }
type SS struct{ Names }
type SSN struct{ SN }

`
	const nope = "does not implement"
	tests := []struct {
		name  string
		typ   string
		iface string
		ok    bool
		cause string // part of the diagnostic when not
	}{
		{"S has the value method of T", "S{}", "V", true, ""},
		{"*S has the value method of T", "&S{}", "V", true, ""},
		{"S has no pointer method of T", "S{}", "P", false, "method Ptr has pointer receiver"},
		{"*S has the pointer method of T", "&S{}", "P", true, ""},
		{"*S has both", "&S{}", "Both", true, ""},
		{"S has not both", "S{}", "Both", false, "method Ptr has pointer receiver"},
		{"SP has the value method of *T", "SP{}", "V", true, ""},
		{"SP has the pointer method of *T", "SP{}", "P", true, ""},
		{"*SP has the pointer method of *T", "&SP{}", "P", true, ""},
		{"*SP has both", "&SP{}", "Both", true, ""},
		{"two levels of values", "Deep{}", "P", false, "method Ptr has pointer receiver"},
		{"two levels of values, a pointer", "&Deep{}", "P", true, ""},
		{"a pointer at the first level", "DeepP{}", "P", true, ""},
		{"a pointer at the second level", "DeepPP{}", "P", true, ""},
		{"a pointer at the second level, a value method", "DeepPP{}", "V", true, ""},
		{"an embedded interface", "Named{}", "V", false, "missing method Val"}, // the field has a name
		{"a generic instance, value", "G{}", "V", true, ""},
		{"a generic instance, value, pointer method", "G{}", "P", false, "method Ptr has pointer receiver"},
		{"a generic instance, pointer", "&G{}", "P", true, ""},
		{"a generic instance behind a pointer", "GP{}", "P", true, ""},
		{"a type that is a pointer has no methods", "Ptr(nil)", "V", false, "missing method Val"},
		{"a struct without a name", "struct{ T }{}", "V", true, ""},
		{"a struct without a name, pointer method", "struct{ T }{}", "P", false, "method Ptr has pointer receiver"},
		{"a pointer to a struct without a name", "&struct{ T }{}", "P", true, ""},
		{"an embedded number has its value method", "SN{}", "V", true, ""},
		{"an embedded number has no pointer method in a value", "SN{}", "P", false, "method Ptr has pointer receiver"},
		{"an embedded number has its pointer method behind a pointer", "&SN{}", "P", true, ""},
		{"an embedded pointer to a number has both", "SNP{}", "Both", true, ""},
		{"an embedded slice type has its method", "SS{}", "V", true, ""},
		{"an embedded number two levels down", "&SSN{}", "Both", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := decls + "type Ptr *S\nvar _ " + tt.iface + " = " + tt.typ + "\n"
			_, diags := checkSource(t, src)
			switch {
			case tt.ok && len(diags) != 0:
				t.Errorf("diagnostics: %v", diags)
			case !tt.ok && (len(diags) != 1 || !strings.Contains(diags[0], nope) || !strings.Contains(diags[0], tt.cause)):
				t.Errorf("diagnostics: %v, want one with %q", diags, tt.cause)
			}
		})
	}
}

// TestPromotedMethodDiagnostics checks the rules of the search for a method:
// the nearest depth wins, a field is no method, two of one depth make a name
// that cannot be used.
func TestPromotedMethodDiagnostics(t *testing.T) {
	const decls = `package p

type A struct{}

func (A) M() int { return 0 }
func (A) F() int { return 0 }

type B struct{}

func (B) M() int { return 0 }

type Fld struct{ M int }

type W struct{ A }

func (W) M() string { return "" }

type IM interface{ M() int }

`
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"a method of an embedded type", "type T struct{ A }\nfunc f(t T) int { return t.M() }", nil},
		{"the method of the outer type is nearer", "type T struct{ W }\nfunc g(t T) string { return t.M() }", nil},
		{"the method of the outer type, with its own", "type T struct{ A }\nfunc (T) M() bool { return true }\nfunc f(t T) bool { return t.M() }", nil},
		{"two of one depth", "type T struct{ A; B }\nfunc f(t T) int { return t.M() }", []string{"ambiguous selector t.M"}},
		{"two of one depth, a method value", "type T struct{ A; B }\nfunc f(t T) { _ = t.M }", []string{"ambiguous selector t.M"}},
		{"two of one depth, one of them named", "type T struct{ A; B }\nfunc f(t T) int { return t.A.M() + t.B.M() + t.F() }", nil},
		{"a method and a field of one depth", "type T struct{ A; Fld }\nfunc f(t T) int { return t.M() }", []string{"ambiguous selector t.M"}},
		{"a field nearer than a method", "type T struct {\n\tA\n\tM string\n}\nfunc f(t T) string { return t.M }", nil},
		{"a method nearer than a field", "type T struct{ W }\ntype U struct{ T }\nfunc f(u U) string { return u.M() }", nil},
		{"a field of depth 1 against a method of depth 2", "type T struct{ A; Fld }\ntype U struct{ T }\nfunc f(u U) int { return u.M() }", []string{"ambiguous selector u.M"}},
		{"a field at depth 1 hides a method at depth 2", "type X struct{ A }\ntype T struct {\n\tX\n\tFld\n}\nfunc f(t T) int { return t.M }", nil},
		{"ambiguous names do not implement", "type T struct{ A; B }\nvar _ IM = T{}", []string{"T does not implement IM (ambiguous selector T.M)"}},
		{"one type that is found twice", "type X struct{ A }\ntype Y struct{ A }\ntype T struct{ X; Y }\nfunc f(t T) int { return t.M() }", []string{"ambiguous selector t.M"}},
		{"a method through a pointer", "type T struct{ *A }\nfunc f(t T) int { return t.M() }", nil},
		{"a method of a type that embeds itself through a pointer", "type T struct{ *T }\nfunc (T) M() int { return 0 }\nfunc f(t T) int { return t.T.T.M() + t.M() }", nil},
		{"a method that is not there", "type T struct{ A }\nfunc f(t T) { t.Missing() }", []string{"t.Missing undefined (type T has no field or method Missing)"}},
		{"a method expression, promoted", "type T struct{ A }\nvar _ = T.M\nvar _ = (*T).M", nil},
		{"a method expression, ambiguous", "type T struct{ A; B }\nvar _ = T.M", []string{"ambiguous selector T.M"}},
		{"a method expression with a pointer receiver", "type C struct{}\nfunc (*C) P() {}\ntype T struct{ C }\ntype U struct{ *C }\nvar _ = T.P\nvar _ = U.P\nvar _ = (*T).P", []string{"invalid method expression T.P (the method P has a pointer receiver: write (*T).P)"}},
		{"a pointer method of a value", "type C struct{}\nfunc (*C) P() {}\ntype T struct{ C }\nfunc g() T { return T{} }\nfunc f() { g().P() }", []string{"cannot call pointer method P on T: the value has no address"}},
		{"a pointer method of an embedded pointer of a value", "type C struct{}\nfunc (*C) P() {}\ntype T struct{ *C }\nfunc g() T { return T{} }\nfunc f() { g().P() }", nil},
		{"a method of an embedded interface", "type T struct{ IM }\nfunc f(t T) int { return t.M() }", nil},
		{"a method of an embedded interface, nearer than another", "type T struct {\n\tIM\n\tW\n}\nfunc f(t T) int { return t.M() }", []string{"ambiguous selector t.M"}},
		{"a method value of an embedded interface", "type T struct{ IM }\nfunc f(t T) func() int { return t.M }", nil},
		{"a method expression of an embedded interface", "type T struct{ IM }\nvar _ = T.M", nil},
		{"a pointer to an embedded interface type has no methods", "type T struct{ IM }\nfunc f(t *T) int { return t.M() }", nil},
		{"a pointer to a pointer", "type T struct{ A }\nfunc f(t **T) { t.M() }", []string{"a pointer to a pointer is not followed"}},
		{"a method of a generic embedded type", "type Box[X any] struct{ x X }\nfunc (b Box[X]) Get() X { return b.x }\ntype T struct{ Box[int] }\nfunc f(t T) int { return t.Get() }", nil},
		{"a call of the field", "type T struct {\n\tA\n\tM int\n}\nfunc f(t T) int { return t.M() }", []string{"invalid operation: cannot call non-function t.M"}},
		{"a literal key is no method", "type T struct{ A }\nvar _ = T{M: 1}", []string{"unknown field M in struct literal of type T"}},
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

// TestPromotedSelections checks what the checker records for "x.m" with a
// method m that an embedded type has: the method, the fields that lead to it,
// the type that has it, and whether a pointer is followed on the way.
func TestPromotedSelections(t *testing.T) {
	const src = `package p

type Leaf struct{ v int }

func (l *Leaf) Set(v int) { l.v = v }
func (l Leaf) Get() int   { return l.v }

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

type I interface{ Get() int }

type Holder struct {
	pad int
	I
}

type Upper struct{ Holder }

func (t Top) Own() {}

func f(t Top, pt *Top, o Outer, h Holder, u Upper, l Leaf) {
	t.Set(1)
	t.Get()
	pt.Get()
	o.Get()
	o.Set(2)
	h.Get()
	u.Get()
	t.Own()
	l.Get()
	t.Mid.Leaf.Get()
	_ = t.Get
	_ = Top.Get
	_ = (*Top).Set
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	type want struct {
		method   string // as the checker names it, with its receiver
		path     []int
		holder   string
		indirect bool
	}
	tests := []struct {
		expr string
		want want
	}{
		{"t.Set", want{"Set", []int{0, 0}, "p.Leaf", false}},
		{"t.Get", want{"Get", []int{0, 0}, "p.Leaf", false}},
		{"pt.Get", want{"Get", []int{0, 0}, "p.Leaf", true}},
		{"o.Get", want{"Get", []int{0, 0, 0}, "p.Leaf", true}},
		{"o.Set", want{"Set", []int{0, 0, 0}, "p.Leaf", true}},
		{"h.Get", want{"Get", []int{1}, "p.I", false}},
		{"u.Get", want{"Get", []int{0, 1}, "p.I", false}},
		{"t.Own", want{"Own", nil, "p.Top", false}},
		{"l.Get", want{"Get", nil, "p.Leaf", false}},
		{"t.Mid.Leaf.Get", want{"Get", nil, "p.Leaf", false}},
		{"Top.Get", want{"Get", []int{0, 0}, "p.Leaf", false}},
		{"(*Top).Set", want{"Set", []int{0, 0}, "p.Leaf", true}},
	}
	byExpr := map[string]*Selection{}
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			if e, ok := n.(*ast.SelectorExpr); ok {
				if sel := res.Info.Selections[e]; sel != nil && sel.Method() != nil {
					byExpr[ExprString(e)] = sel
				}
			}
			return true
		})
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			sel := byExpr[tt.expr]
			if sel == nil {
				t.Fatalf("no selection of %s", tt.expr)
			}
			if sel.Method().Name() != tt.want.method {
				t.Errorf("method %s, want %s", sel.Method().Name(), tt.want.method)
			}
			if !slices.Equal(sel.Path(), tt.want.path) {
				t.Errorf("path %v, want %v", sel.Path(), tt.want.path)
			}
			if got := sel.Holder().String(); got != tt.want.holder {
				t.Errorf("holder %s, want %s", got, tt.want.holder)
			}
			if sel.Indirect() != tt.want.indirect {
				t.Errorf("indirect %v, want %v", sel.Indirect(), tt.want.indirect)
			}
		})
	}
}

// TestLookupPromoted checks the search that the lowering and the call graph
// make for the method of an interface in a type that may have it through an
// embedded field.
func TestLookupPromoted(t *testing.T) {
	const src = `package p

type Leaf struct{}

func (*Leaf) Set()    {}
func (Leaf) Get() int { return 0 }

type Mid struct{ Leaf }

type Top struct {
	pad int
	*Mid
}

type I interface {
	Get() int
	Set()
}

type Holder struct{ I }

type A struct{}

func (A) Get() int { return 1 }

type B struct{}

func (B) Get() int { return 2 }

type Both struct {
	A
	B
}

type Fld struct{ Get int }

type Mixed struct {
	A
	Fld
}
`
	res := mustCheck(t, src)
	typ := func(name string) Type { return res.Pkg.Scope().Lookup(name).Type() }
	iface := typ("I").Underlying().(*Interface)
	get, set := iface.Method(0), iface.Method(1)
	if get.Name() != "Get" || set.Name() != "Set" {
		t.Fatalf("the methods of I are %s and %s", get.Name(), set.Name())
	}
	tests := []struct {
		name     string
		typ      Type
		m        *Func
		found    bool
		path     []int
		holder   string
		indirect bool
	}{
		{"a method of the type", typ("Leaf"), get, true, nil, "p.Leaf", false},
		{"a method of a pointer to the type", NewPointer(typ("Leaf")), get, true, nil, "*p.Leaf", true},
		{"one level", typ("Mid"), get, true, []int{0}, "p.Leaf", false},
		{"through a pointer", typ("Top"), set, true, []int{1, 0}, "p.Leaf", true},
		{"through a pointer, a pointer to the type", NewPointer(typ("Top")), get, true, []int{1, 0}, "p.Leaf", true},
		{"an embedded interface", typ("Holder"), set, true, []int{0}, "p.I", false},
		{"an embedded interface, a pointer", NewPointer(typ("Holder")), get, true, []int{0}, "p.I", true},
		{"nothing", typ("A"), set, false, nil, "", false},
		{"two of one depth", typ("Both"), get, false, nil, "", false},
		{"a method and a field of one depth", typ("Mixed"), get, false, nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := LookupPromoted(tt.typ, tt.m)
			if (p != nil) != tt.found {
				t.Fatalf("found %v, want %v", p != nil, tt.found)
			}
			if got := LookupMethod(tt.typ, tt.m); (got != nil) != tt.found {
				t.Errorf("LookupMethod found %v, want %v", got != nil, tt.found)
			}
			if p == nil {
				return
			}
			if p.Method.Name() != tt.m.Name() {
				t.Errorf("method %s, want %s", p.Method.Name(), tt.m.Name())
			}
			if !slices.Equal(p.Path, tt.path) {
				t.Errorf("path %v, want %v", p.Path, tt.path)
			}
			if p.Holder.String() != tt.holder {
				t.Errorf("holder %s, want %s", p.Holder, tt.holder)
			}
			if p.Indirect != tt.indirect {
				t.Errorf("indirect %v, want %v", p.Indirect, tt.indirect)
			}
		})
	}
}

// TestInterfaceEmbedding checks the interface that embeds interfaces: the
// method set (each method once, in the order of an Itab), the interfaces
// that satisfy it, and the diagnostics (SPEC §24.3).
func TestInterfaceEmbedding(t *testing.T) {
	const decls = `package p

type Reader interface{ Read() int }
type Writer interface{ Write(s string) int }
type Closer interface{ Close() }

type ReadWriter interface {
	Reader
	Writer
}

type ReadWriteCloser interface {
	ReadWriter
	Closer
	Reader // the same method again is one
}

type Late interface {
	Close()
	ReadWriter
	Seek(n int) int
}

type File struct{}

func (File) Read() int            { return 0 }
func (File) Write(s string) int   { return 0 }
func (File) Close()               {}

type Part struct{}

func (Part) Read() int          { return 0 }
func (Part) Write(s string) int { return 0 }

`
	res := mustCheck(t, decls)
	names := func(name string) []string {
		it := res.Pkg.Scope().Lookup(name).Type().Underlying().(*Interface)
		var out []string
		for n := 0; n < it.NumMethods(); n++ {
			out = append(out, it.Method(n).Name())
		}
		return out
	}
	for name, want := range map[string][]string{
		"ReadWriter":      {"Read", "Write"},
		"ReadWriteCloser": {"Close", "Read", "Write"},
		"Late":            {"Close", "Read", "Seek", "Write"},
	} {
		if got := names(name); !slices.Equal(got, want) {
			t.Errorf("the methods of %s are %v, want %v", name, got, want)
		}
	}
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"a type with every method", "var _ ReadWriteCloser = File{}\nvar _ ReadWriter = File{}\nvar _ Late = nil", nil},
		{"to an interface with fewer", "func f(x ReadWriteCloser) (Reader, ReadWriter, Closer) { return x, x, x }", nil},
		{"to an interface with more", "func f(x ReadWriter) ReadWriteCloser { return x }", []string{"ReadWriter does not implement ReadWriteCloser (missing method Close)"}},
		{"a type with some", "var _ ReadWriteCloser = Part{}", []string{"Part does not implement ReadWriteCloser (missing method Close)"}},
		{"the same name twice with one type", "type X interface {\n\tReader\n\tRead() int\n}\nvar _ X = File{}", nil},
		{"two types for one name", "type X interface { // x\n\tReader\n\tRead() string\n}", []string{"duplicate method Read"}},
		{"through two paths", "type Y interface {\n\tReadWriter\n\tReadWriteCloser\n}\nvar _ Y = File{}", nil},
		{"an interface that embeds itself", "type Z interface { // z\n\tZ\n}", []string{"invalid recursive type"}},
		{"two that embed each other", "type U interface {\n\tV\n}\ntype V interface {\n\tU\n}", []string{"invalid recursive type", "invalid recursive type"}},
		{"a call of a method of an embedded interface", "func f(x ReadWriteCloser) int { x.Close(); return x.Read() + x.Write(\"\") }", nil},
		{"a method value", "func f(x ReadWriteCloser) func() int { return x.Read }", nil},
		{"a method expression", "var _ = ReadWriteCloser.Write\nvar _ = Late.Seek", nil},
		{"a method that it has not", "func f(x ReadWriter) { x.Close() }", []string{"x.Close undefined (type ReadWriter has no method Close)"}},
		{"an assertion from the smaller to the larger", "func f(x Reader) (ReadWriter, bool) { y, ok := x.(ReadWriter); return y, ok }", nil},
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

// TestPortedSearchHasNotice checks that NOTICE names the search for a name
// through embedded fields, which follows lookup.go of Go's go/types (CLAUDE.md:
// whatever is ported gets a notice, with its source and licence).
func TestPortedSearchHasNotice(t *testing.T) {
	notice, err := os.ReadFile("../../NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"internal/types/methodset.go",
		"src/go/types/lookup.go",
		"BSD 3-Clause",
		"third_party/go/LICENSE",
	} {
		if !strings.Contains(string(notice), want) {
			t.Errorf("NOTICE does not contain %q", want)
		}
	}
}
