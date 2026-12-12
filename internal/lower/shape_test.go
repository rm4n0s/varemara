package lower_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestShapes checks which programs get the shapes of their types (SPEC
// P17): one that has a package that walks values, for the types that it
// puts into an interface and for what those are made of, and no other.
// The program is lowered with the runtime of the compiler, so the test
// also says that runtime.Shape and runtime.ShapeField have the fields
// that the lowering writes.
func TestShapes(t *testing.T) {
	tests := []struct {
		name  string
		dir   string
		want  []string // types that have a shape
		plain []string // types that have a description and no shape: they are made of nothing
		none  bool     // the program has no shape at all
	}{
		{
			"a program with encoding/json",
			"../../testdata/run/10.4-json",
			// Server goes into an interface as a pointer; the others
			// are what it is made of.
			[]string{"*main.Server", "main.Server", "map[string]int", "[3]float64", "[]string", "json.RawMessage", "[dynamic]int64", "map[int]string"},
			[]string{"string", "uint16", "float64", "int64"},
			false,
		},
		{"a program that puts values into interfaces and has no such package", "../../testdata/run/4.2-interfaces", nil, nil, true},
		// The package destiny imports encoding/json for its tape. A
		// program that grows, dumps and never keeps a tape reaches no
		// function of encoding/json, and pays for no shape.
		{"a program that imports such a package and reaches none of its functions", "../../testdata/run/10.7-recording", nil, nil, true},
		{
			"a program that reaches encoding/json through the tape of destiny",
			"../../testdata/run/10.8-tape",
			[]string{"main.Round", "main.Pad", "[]int"},
			[]string{"string", "uint64", "float64", "bool", "int"},
			false,
		},
		{
			"a program with encoding/binary",
			"../../testdata/run/11.25-panic-unexported",
			[]string{"*main.unexported", "main.unexported"},
			[]string{"int32"},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, _ := loadProgram(t, tt.dir)
			// The names of the types that have a shape: the field Name
			// of the description that a shape belongs to.
			shaped := map[string]bool{}
			names := map[string]string{}
			shapes, fields := 0, 0
			for _, g := range prog.Globals {
				switch {
				case strings.HasSuffix(g.Symbol, "_shape"):
					shapes++
					shaped[strings.TrimSuffix(g.Symbol, "_shape")] = true
				case strings.HasSuffix(g.Symbol, "_fields"):
					fields++
				}
				if list, ok := g.Init.(*lower.StaticList); ok && len(list.Elems) > 0 {
					if name, ok := list.Elems[0].(*lower.StaticList); ok && len(name.Elems) == 2 {
						if data, ok := name.Elems[0].(*lower.DataAddr); ok {
							names[string(data.Data.Bytes)] = g.Symbol
						}
					}
				}
			}
			if tt.none {
				if shapes != 0 || fields != 0 {
					t.Errorf("the program has %d shapes and %d tables of fields, want none", shapes, fields)
				}
				return
			}
			if shapes == 0 || fields == 0 {
				t.Fatalf("the program has %d shapes and %d tables of fields", shapes, fields)
			}
			for _, want := range tt.want {
				symbol, ok := names[want]
				if !ok {
					t.Errorf("the program has no description of the type %s", want)
				} else if !shaped[symbol] {
					t.Errorf("the type %s has no shape", want)
				}
			}
			for _, plain := range tt.plain {
				if symbol, ok := names[plain]; !ok {
					t.Errorf("the program has no description of the type %s", plain)
				} else if shaped[symbol] {
					t.Errorf("the type %s has a shape, and is made of nothing", plain)
				}
			}
		})
	}
}

// TestPointerShapes checks which types have the description of the pointer
// to them in their shape (SPEC §21): the ones whose pointer satisfies an
// interface that encoding/json asserts to and that do not satisfy it
// themselves, in a program that reaches encoding/json. The description of
// such a pointer has its Itabs, also when the program puts no such pointer
// into an interface. The field Methods of every description says whether
// it has one or the other.
func TestPointerShapes(t *testing.T) {
	fmtOnly := t.TempDir()
	const text = `package main

import "fmt"

type Name struct{ text string }

func (n *Name) String() string { return n.text }

func main() { fmt.Println(Name{"a"}) }
`
	if err := os.WriteFile(filepath.Join(fmtOnly, "main.vare"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	const ptr = 5     // the field Ptr of a runtime.Shape
	const methods = 4 // the fields Methods and Itabs of a runtime.Type
	const itabs = 8
	tests := []struct {
		name string
		dir  string
		want []string // the types with a pointer in their shape
		none []string // types of the program without one; nil: no type has one
	}{
		{
			"methods with a pointer receiver",
			"../../testdata/run/19.1-marshaler",
			// A number, a number with a MarshalText of its own, and a
			// struct.
			[]string{"main.Celsius", "main.Level", "main.Names"},
			// Types without such a method. *main.Names has its methods
			// by itself.
			[]string{"main.Room", "[]main.Celsius", "*main.Names"},
		},
		{
			// A String with a pointer receiver is nothing that fmt
			// finds from a value: a program without encoding/json
			// has no such pointer.
			"a program with fmt and without encoding/json",
			fmtOnly,
			nil,
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, _ := loadProgram(t, tt.dir)
			bySymbol := map[string]*lower.Global{}
			names := map[string]string{} // the symbol of a description by the name of the type
			nameOf := map[*lower.Global]string{}
			for _, g := range prog.Globals {
				bySymbol[g.Symbol] = g
				if list, ok := g.Init.(*lower.StaticList); ok && len(list.Elems) > itabs {
					if name, ok := list.Elems[0].(*lower.StaticList); ok && len(name.Elems) == 2 {
						if data, ok := name.Elems[0].(*lower.DataAddr); ok {
							names[string(data.Data.Bytes)] = g.Symbol
							nameOf[g] = string(data.Data.Bytes)
						}
					}
				}
			}
			// pointerOf returns the description in the field Ptr of the
			// shape of the type name.
			pointerOf := func(name string) *lower.Global {
				shape := bySymbol[names[name]+"_shape"]
				if shape == nil {
					return nil
				}
				if a, ok := shape.Init.(*lower.StaticList).Elems[ptr].(*lower.GlobalAddr); ok {
					return a.Global
				}
				return nil
			}
			// Methods says in one bit whether one of the two is there.
			for g, name := range nameOf {
				elems := g.Init.(*lower.StaticList).Elems
				list, ok := elems[itabs].(*lower.StaticList)
				want := ok && len(list.Elems) > 0 || pointerOf(name) != nil
				c, ok := elems[methods].(*lower.Const)
				if got := ok && c.Bits == 1; got != want {
					t.Errorf("the type %s: Methods is %t, want %t", name, got, want)
				}
			}
			for _, want := range tt.want {
				p := pointerOf(want)
				if p == nil {
					t.Errorf("the shape of the type %s has no pointer", want)
					continue
				}
				if nameOf[p] != "*"+want {
					t.Errorf("the shape of the type %s has the description of %s", want, nameOf[p])
				}
				if list, ok := p.Init.(*lower.StaticList).Elems[itabs].(*lower.StaticList); !ok || len(list.Elems) == 0 {
					t.Errorf("the type *%s has no Itabs", want)
				}
			}
			for _, none := range tt.none {
				if names[none] == "" {
					t.Errorf("the program has no description of the type %s", none)
				} else if p := pointerOf(none); p != nil {
					t.Errorf("the shape of the type %s has the description of %s", none, nameOf[p])
				}
			}
			if tt.none == nil {
				for name := range names {
					if p := pointerOf(name); p != nil {
						t.Errorf("the shape of the type %s has the description of %s", name, nameOf[p])
					}
				}
			}
		})
	}
}

// TestJSONFields checks the names and the flags that encoding/json gets
// for the fields of a struct: Go's rules for a struct without embedded
// fields.
func TestJSONFields(t *testing.T) {
	const (
		exported = lower.FieldExported
		skip     = lower.FieldSkip
		empty    = lower.FieldOmitEmpty
		zero     = lower.FieldOmitZero
		quoted   = lower.FieldQuoted
	)
	type field struct {
		key   string
		flags int
	}
	tests := []struct {
		name   string
		fields string
		want   []field
	}{
		{
			"names",
			"A int\n\tB int `json:\"b\"`\n\tC int `json:\"-\"`\n\tD int `json:\"-,\"`\n\te int\n\tF int `json:\",omitempty\"`\n\tG int `xml:\"g\"`",
			[]field{{"A", exported}, {"b", exported}, {"C", exported | skip}, {"-", exported}, {"e", skip}, {"F", exported | empty}, {"G", exported}},
		},
		{
			"options",
			"A string `json:\"a,omitempty,omitzero\"`\n\tB int `json:\"b,string\"`\n\tC []int `json:\"c,string\"`\n\tD *bool `json:\",string\"`\n\tE int `json:\"e,unknown,omitzero\"`\n\tF float64 `json:\"omitempty\"`",
			[]field{{"a", exported | empty | zero}, {"b", exported | quoted}, {"c", exported}, {"D", exported | quoted}, {"e", exported | zero}, {"omitempty", exported}},
		},
		{
			"a name that is not valid is the name of the field",
			"A int `json:\"a\\\"b\"`\n\tB int `json:\"with space\"`\n\tC int `json:\"Ελλάδα\"`\n\tD int `json:\"a\\\\b,omitempty\"`\n\tE int `json:\"!#$%&()*+-./:;<=>?@[]^_{|}~ \"`",
			[]field{{"A", exported}, {"with space", exported}, {"Ελλάδα", exported}, {"D", exported | empty}, {"!#$%&()*+-./:;<=>?@[]^_{|}~ ", exported}},
		},
		{
			"of two fields with one name the one with the tag stays",
			"S string\n\tX string `json:\"S\"`\n\tT int",
			[]field{{"S", exported | skip}, {"S", exported}, {"T", exported}},
		},
		{
			"two tags with one name: neither",
			"A string `json:\"S\"`\n\tB string `json:\"S\"`\n\tS int\n\tT int",
			[]field{{"S", exported | skip}, {"S", exported | skip}, {"S", exported | skip}, {"T", exported}},
		},
		{
			"a field that is left out does not take a name away",
			"A string `json:\"-\"`\n\ta int\n\tB int `json:\"A\"`\n\tC int `json:\"a\"`",
			[]field{{"A", exported | skip}, {"a", skip}, {"A", exported}, {"a", exported}},
		},
		{"no fields", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			res := checkPackage(t, set, "p.vare", "package p\n\ntype T struct {\n\t"+tt.fields+"\n}\n")
			obj, ok := res.Pkg.Scope().Lookup("T").(*types.TypeName)
			if !ok {
				t.Fatal("the package has no type T")
			}
			got := lower.JSONFields(obj.Type().Underlying().(*types.Struct))
			if len(got) != len(tt.want) {
				t.Fatalf("got %d fields, want %d", len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if got[i].Key != want.key || got[i].Flags != want.flags {
					t.Errorf("field %d: got the name %q and the flags %05b, want %q and %05b", i, got[i].Key, got[i].Flags, want.key, want.flags)
				}
			}
		})
	}
}
