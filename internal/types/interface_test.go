package types

import (
	"strings"
	"testing"
)

// TestImplements checks the method set of an interface and which types
// implement it, with the reason when one does not.
func TestImplements(t *testing.T) {
	const src = `package p

type Shape interface {
	Name() string
	Area() int
}

type Namer interface {
	Name() string
}

type Sizer interface {
	Size() int
	Shape
	Namer
	extra()
}

type Empty interface{}

type AlsoEmpty interface {
	Empty
}

type Failing interface {
	Area() int cant
}

type Rect struct{}

func (Rect) Area() int    { return 0 }
func (Rect) Name() string { return "" }

type Square struct{}

func (*Square) Area() int    { return 0 }
func (*Square) Name() string { return "" }

type Line struct{}

func (Line) Name() string { return "" }

type Odd int

func (Odd) Area() string { return "" }
func (Odd) Name() string { return "" }

type Loud struct{}

func (Loud) Area() int cant { return 0 }

type Full struct{}

func (Full) Area() int    { return 0 }
func (Full) Name() string { return "" }
func (Full) Size() int    { return 0 }
func (Full) extra()       {}

var (
	rect   Rect
	rectP  *Rect
	square Square
	sqP    *Square
	line   Line
	odd    Odd
	loud   Loud
	full   Full
	number int
	shape  Shape
	namer  Namer
	sizer  Sizer
	list   []Rect
)
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	iface := func(name string) *Interface {
		return res.Pkg.Scope().Lookup(name).Type().Underlying().(*Interface)
	}

	// The methods of an interface, its own and those it embeds, each
	// once, sorted by name: the order of an Itab.
	sizer := iface("Sizer")
	var names []string
	for i := 0; i < sizer.NumMethods(); i++ {
		m := sizer.Method(i)
		names = append(names, m.Name())
		if sizer.MethodIndex(m) != i {
			t.Errorf("MethodIndex(%s) = %d, want %d", m.Name(), sizer.MethodIndex(m), i)
		}
	}
	if got := strings.Join(names, " "); got != "Area Name Size extra" {
		t.Errorf("the methods of Sizer are %q", got)
	}
	if sizer.MethodIndex(iface("Failing").Method(0)) != 0 || iface("Namer").MethodIndex(sizer.Method(0)) != -1 {
		t.Errorf("MethodIndex does not go by the name of the method")
	}
	if !iface("Empty").Empty() || !iface("AlsoEmpty").Empty() || iface("Namer").Empty() {
		t.Errorf("Empty is wrong for an interface that embeds one without methods")
	}

	tests := []struct {
		value, iface string
		cause        string // "" when the type implements the interface
	}{
		{"rect", "Shape", ""},
		{"rectP", "Shape", ""},
		{"sqP", "Shape", ""},
		{"square", "Shape", "method Area has pointer receiver"},
		{"line", "Shape", "missing method Area"},
		{"line", "Namer", ""},
		{"odd", "Shape", "wrong type for method Area: have func() string, want func() int"},
		{"odd", "Namer", ""},
		{"number", "Namer", "missing method Name"},
		{"number", "Empty", ""},
		{"list", "AlsoEmpty", ""},
		{"list", "Namer", "missing method Name"},
		{"rect", "Sizer", "missing method Size"},
		{"full", "Sizer", ""},
		{"full", "Shape", ""},
		{"shape", "Namer", ""},
		{"namer", "Shape", "missing method Area"},
		{"sizer", "Shape", ""},
		{"shape", "Sizer", "missing method Size"},
		{"shape", "Shape", ""},
		{"rect", "Failing", "method Area cannot fail and the method of the interface can: it needs cant too (SPEC §6)"},
		{"loud", "Failing", ""},
		{"loud", "Shape", "method Area can fail (cant) and the method of the interface cannot"},
		{"shape", "Failing", "method Area cannot fail and the method of the interface can: it needs cant too (SPEC §6)"},
	}
	for _, tt := range tests {
		t.Run(tt.value+" as "+tt.iface, func(t *testing.T) {
			typ := res.Pkg.Scope().Lookup(tt.value).Type()
			if got := missingMethod(typ, iface(tt.iface)); got != tt.cause {
				t.Errorf("the cause is %q, want %q", got, tt.cause)
			}
			if got := Implements(typ, iface(tt.iface)); got != (tt.cause == "") {
				t.Errorf("Implements = %v", got)
			}
		})
	}

	// The method of a type that stands for a method of an interface.
	area := iface("Shape").Method(0)
	if m := LookupMethod(res.Pkg.Scope().Lookup("sqP").Type(), area); m == nil || m.Name() != "Area" {
		t.Errorf("LookupMethod(*Square, Area) = %v", m)
	}
	if m := LookupMethod(res.Pkg.Scope().Lookup("list").Type(), area); m != nil {
		t.Errorf("LookupMethod([]Rect, Area) = %v", m)
	}
	if m := LookupMethod(res.Pkg.Scope().Lookup("line").Type(), area); m != nil {
		t.Errorf("LookupMethod(Line, Area) = %v", m)
	}
}
