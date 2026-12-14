package types

import (
	"slices"
	"strings"
	"testing"
)

// TestExportedMethods checks the method set that a description tells
// reflect (SPEC §24.6): the exported methods of a type, with the ones that
// an embedded type gives it, sorted by name; the value receiver for a type
// and all for a pointer to it.
func TestExportedMethods(t *testing.T) {
	const src = `package p

type Leaf struct{}

func (Leaf) Get() int  { return 0 }
func (*Leaf) Set(int)  {}
func (Leaf) hidden()   {}

type Mid struct{ Leaf }
type Top struct {
	pad int
	*Mid
}

type I interface {
	Name() string
	hidden()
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

type Num int

func (Num) Abs() Num  { return 0 }
func (*Num) Inc()     {}

type Names []string

func (Names) Len() int { return 0 }

type Ptr *Leaf

type Own struct{ Leaf }

func (Own) Get() int { return 7 }

func (Own) Zed() {}
func (Own) Alpha() {}

type Ifc interface{ Name() string }
`
	res := mustCheck(t, src)
	typ := func(name string) Type { return res.Pkg.Scope().Lookup(name).Type() }
	tests := []struct {
		name string
		typ  Type
		want string // "Name:path:indirect" of each method, space separated
	}{
		{"a type with a value and a pointer method", typ("Leaf"), "Get"},
		{"a pointer to it has both", NewPointer(typ("Leaf")), "Get Set"},
		{"an embedded type's methods", typ("Mid"), "Get"},
		{"an embedded type, a pointer to the struct", NewPointer(typ("Mid")), "Get Set"},
		{"through an embedded pointer", typ("Top"), "Get Set"},
		{"an embedded interface", typ("Holder"), "Name"},
		{"two of one depth are none", typ("Both"), ""},
		{"a field hides the method", typ("Mixed"), ""},
		{"a number with methods", typ("Num"), "Abs"},
		{"a pointer to a number", NewPointer(typ("Num")), "Abs Inc"},
		{"a slice type with a method", typ("Names"), "Len"},
		{"a type that is a pointer has none", typ("Ptr"), ""},
		{"an interface has none", typ("Ifc"), ""},
		{"the nearest wins, sorted by name", typ("Own"), "Alpha Get Zed"},
		{"no name, no methods", NewSlice(typ("Leaf")), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, p := range ExportedMethods(tt.typ) {
				got = append(got, p.Method.Name())
			}
			if joined := strings.Join(got, " "); joined != tt.want {
				t.Errorf("methods of %s: %q, want %q", TypeString(tt.typ, nil), joined, tt.want)
			}
		})
	}
}

// TestExportedMethodsHow checks that each method says how the type has it,
// and TestWithReceiver the type that it has as a function.
func TestExportedMethodsHow(t *testing.T) {
	const src = `package p

type Leaf struct{}

func (Leaf) Get() int { return 0 }

type Mid struct{ Leaf }
type Top struct{ *Mid }
`
	res := mustCheck(t, src)
	list := ExportedMethods(res.Pkg.Scope().Lookup("Top").Type())
	if len(list) != 1 {
		t.Fatalf("%d methods, want 1", len(list))
	}
	p := list[0]
	if !slices.Equal(p.Path, []int{0, 0}) || !p.Indirect || TypeString(p.Holder, nil) != "p.Leaf" {
		t.Errorf("Get of Top: path %v, indirect %v, holder %s; want [0 0], true, p.Leaf", p.Path, p.Indirect, TypeString(p.Holder, nil))
	}
}

// TestWithReceiver checks the type of a method as a function with its
// receiver first.
func TestWithReceiver(t *testing.T) {
	const src = `package p

type T struct{}

func (T) Plain(a int, b string) bool { return false }
func (*T) Many(xs ...int)            {}
func (T) Fails(a int) string cant { return "" }
`
	res := mustCheck(t, src)
	named := res.Pkg.Scope().Lookup("T").Type().(*Named)
	tests := []struct {
		method string
		recv   Type
		want   string
	}{
		{"Plain", named, "func(p.T, int, string) bool"},
		{"Many", NewPointer(named), "func(*p.T, ...int)"},
		{"Fails", NewPointer(named), "func(*p.T, int) string cant"},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			var sig *Signature
			for i := 0; i < named.NumMethods(); i++ {
				if m := named.Method(i); m.Name() == tt.method {
					sig = m.Signature()
				}
			}
			if sig == nil {
				t.Fatalf("no method %s", tt.method)
			}
			got := sig.WithReceiver(tt.recv)
			if text := ReflectString(got, nil); text != tt.want {
				t.Errorf("type %q, want %q", text, tt.want)
			}
			if got.Recv() != nil || got.Variadic() != sig.Variadic() || got.Cant() != sig.Cant() {
				t.Errorf("recv %v, variadic %v, cant %v; want none, %v, %v", got.Recv(), got.Variadic(), got.Cant(), sig.Variadic(), sig.Cant())
			}
		})
	}
}

// TestMethodSet checks the method set with the methods that are not
// exported (step 40.2): Go's reflect keeps them for Implements, which asks
// an interface with such a method of a type of its own package. The
// exported ones come first, each part sorted by name, so that the
// exported ones are a prefix of the list.
func TestMethodSet(t *testing.T) {
	const src = `package p

type Leaf struct{}

func (Leaf) Get() int  { return 0 }
func (*Leaf) Set(int)  {}
func (Leaf) hidden()   {}
func (*Leaf) zap()     {}

type Mid struct{ Leaf }

func (Mid) alpha() {}

type I interface {
	Name() string
	hidden()
}

type Holder struct{ I }

type A struct{}

func (A) secret() {}

type B struct{}

func (B) secret() {}

type Both struct {
	A
	B
}

type Num int

func (Num) abs() Num { return 0 }
func (Num) Abs() Num { return 0 }

type Ifc interface{ hidden() }
`
	res := mustCheck(t, src)
	typ := func(name string) Type { return res.Pkg.Scope().Lookup(name).Type() }
	tests := []struct {
		name string
		typ  Type
		want string // the exported methods, a bar, the others
	}{
		{"a value has the value receivers", typ("Leaf"), "Get | hidden"},
		{"a pointer has all", NewPointer(typ("Leaf")), "Get Set | hidden zap"},
		{"an embedded type's, and its own", typ("Mid"), "Get | alpha hidden"},
		{"an embedded pointer receiver through a pointer", NewPointer(typ("Mid")), "Get Set | alpha hidden zap"},
		{"an embedded interface", typ("Holder"), "Name | hidden"},
		{"two of one depth are none", typ("Both"), ""},
		{"exported first, whatever the letters", typ("Num"), "Abs | abs"},
		{"an interface has none, its own list has them", typ("Ifc"), ""},
		{"no name, no methods", NewSlice(typ("Leaf")), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var exported, others []string
			for _, p := range MethodSet(tt.typ) {
				if p.Method.Exported() {
					if len(others) > 0 {
						t.Errorf("%s comes after a method that is not exported", p.Method.Name())
					}
					exported = append(exported, p.Method.Name())
				} else {
					others = append(others, p.Method.Name())
				}
			}
			got := strings.Join(exported, " ")
			if len(others) > 0 {
				got += " | " + strings.Join(others, " ")
			}
			if got != tt.want {
				t.Errorf("methods of %s: %q, want %q", TypeString(tt.typ, nil), got, tt.want)
			}
		})
	}
}

// TestReflectStringUnexported checks that the name of an interface type
// that has a method that is not exported has the package before it, as
// Go's reflect writes it (step 40.2: its all_test.go has a case).
func TestReflectStringUnexported(t *testing.T) {
	const src = `package p

type V struct {
	x interface {
		a(func(int) int) int
		B()
		c()
	}
}
`
	res := mustCheck(t, src)
	v := res.Pkg.Scope().Lookup("V").Type().Underlying().(*Struct)
	qf := func(p *Package) string { return p.Name() }
	got := ReflectString(v.Field(0).Type(), qf)
	const want = "interface { p.a(func(int) int) int; B(); p.c() }"
	if got != want {
		t.Errorf("ReflectString = %q, want %q", got, want)
	}
}
