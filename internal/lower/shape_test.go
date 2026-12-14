package lower_test

import (
	"os"
	"path/filepath"
	"strconv"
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
			// A complex number is made of nothing: its Kind says everything.
			"a program with a struct that has complex numbers",
			"../../testdata/run/39.2-complex-json",
			[]string{"main.Wave", "main.Spectrum", "[2]complex128", "[]main.Wave"},
			[]string{"complex64", "complex128", "string", "int"},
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

// A text of a static string, or "" when it is not one.
func staticString(s lower.Static) string {
	if list, ok := s.(*lower.StaticList); ok && len(list.Elems) == 2 {
		if data, ok := list.Elems[0].(*lower.DataAddr); ok {
			return string(data.Data.Bytes)
		}
	}
	return ""
}

// TestEmbeddedShapes checks what the description of a struct says about its
// embedded fields (SPEC §21): the table of its fields has the flag of an
// embedded field and the name of the type; for the fields that
// encoding/json writes there is a second table, which has the fields of the
// embedded structs, each with the embedded fields that lead to it, in the
// order of Go's typeFields. A struct without an embedded field has no second
// table.
func TestEmbeddedShapes(t *testing.T) {
	prog, _ := loadProgram(t, "../../testdata/run/38.3-embedded-json")
	bySymbol := map[string]*lower.Global{}
	names := map[string]string{} // the symbol of a description by the name of the type
	for _, g := range prog.Globals {
		bySymbol[g.Symbol] = g
		if list, ok := g.Init.(*lower.StaticList); ok && len(list.Elems) > 0 {
			if name := staticString(list.Elems[0]); name != "" {
				names[name] = g.Symbol
			}
		}
	}
	const (
		shapeFields = 4 // the fields Fields and JSON of a runtime.Shape
		shapeJSON   = 6
		name        = 0 // the fields of a runtime.ShapeField
		key         = 1
		flags       = 4
		via         = 5
	)
	// table returns the entries of the table that the slice at index
	// field of the shape of the type typ points to.
	table := func(typ string, field int) []*lower.StaticList {
		t.Helper()
		shape := bySymbol[names[typ]+"_shape"]
		if shape == nil {
			t.Fatalf("the type %s has no shape", typ)
		}
		slice, ok := shape.Init.(*lower.StaticList).Elems[field].(*lower.StaticList)
		if !ok {
			return nil
		}
		list := slice.Elems[0].(*lower.GlobalAddr).Global.Init.(*lower.StaticList)
		var entries []*lower.StaticList
		for _, e := range list.Elems {
			entries = append(entries, e.(*lower.StaticList))
		}
		return entries
	}
	flagsOf := func(e *lower.StaticList) int { return int(e.Elems[flags].(*lower.Const).Bits) }
	viaOf := func(e *lower.StaticList) []string {
		slice, ok := e.Elems[via].(*lower.StaticList)
		if !ok {
			return nil
		}
		var steps []string
		for _, s := range slice.Elems[0].(*lower.GlobalAddr).Global.Init.(*lower.StaticList).Elems {
			steps = append(steps, staticString(s.(*lower.StaticList).Elems[0]))
		}
		return steps
	}
	const (
		exported = lower.FieldExported
		skip     = lower.FieldSkip
		embedded = lower.FieldEmbedded
		quoted   = lower.FieldQuoted
	)
	type entry struct {
		name  string
		key   string
		flags int
		via   string // the names of the embedded fields to go through, joined with a dot
	}
	tests := []struct {
		typ    string
		fields []entry // the table of the fields
		json   []entry // the table for JSON; nil for a struct without embedded fields
	}{
		{
			"main.Item",
			[]entry{
				{"Base", "Base", exported | embedded, ""},
				{"Extra", "Extra", exported | embedded, ""},
				{"hidden", "hidden", embedded, ""},
				{"Level", "Level", exported | embedded, ""},
				{"Tagged", "tag", exported | embedded, ""},
				{"Unit", "Unit", exported, ""},
			},
			[]entry{
				{"ID", "ID", exported, "Base"},
				{"Name", "name", exported, "Base"},
				{"Note", "Note", exported, "Extra"},
				{"Shown", "Shown", exported, "hidden"},
				{"Level", "Level", exported, ""},
				{"Tagged", "tag", exported, ""},
				{"Unit", "Unit", exported, ""},
			},
		},
		{
			// X is a name of two embedded structs: neither stays.
			"main.Both",
			[]entry{{"A", "A", exported | embedded, ""}, {"B", "B", exported | embedded, ""}, {"Y", "Y", exported, ""}},
			[]entry{{"W", "W", exported, "A"}, {"V", "V", exported, "B"}, {"Y", "Y", exported, ""}},
		},
		{
			// The field of the struct itself is nearer than X of A, and
			// the one from a tag wins over the one without a tag.
			"main.Nearer",
			[]entry{{"A", "A", exported | embedded, ""}, {"X", "X", exported, ""}},
			[]entry{{"W", "W", exported, "A"}, {"X", "X", exported, ""}},
		},
		{
			"main.Tagwins",
			[]entry{{"A", "A", exported | embedded, ""}, {"Q", "Q", exported | embedded, ""}},
			[]entry{{"W", "W", exported, "A"}, {"T", "X", exported, "Q"}},
		},
		{
			// The pointer to a struct that is not exported is on the way.
			"main.Outer",
			[]entry{{"inner", "inner", embedded, ""}, {"Plain", "Plain", exported, ""}},
			[]entry{{"Value", "Value", exported, "inner"}, {"Plain", "Plain", exported, ""}},
		},
		{"main.Base", []entry{{"ID", "ID", exported, ""}, {"Name", "name", exported, ""}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.typ, func(t *testing.T) {
			read := func(entries []*lower.StaticList) []entry {
				var got []entry
				for _, e := range entries {
					got = append(got, entry{staticString(e.Elems[name]), staticString(e.Elems[key]), flagsOf(e), strings.Join(viaOf(e), ".")})
				}
				return got
			}
			got := read(table(tt.typ, shapeFields))
			// The flag of a field that JSON leaves out is not asked.
			for i := range got {
				got[i].flags &^= skip | quoted
			}
			if len(got) != len(tt.fields) {
				t.Fatalf("the table of fields has %d entries, want %d: %v", len(got), len(tt.fields), got)
			}
			for i, want := range tt.fields {
				if got[i] != want {
					t.Errorf("field %d: got %+v, want %+v", i, got[i], want)
				}
			}
			gotJSON := read(table(tt.typ, shapeJSON))
			if len(gotJSON) != len(tt.json) {
				t.Fatalf("the table for JSON has %d entries, want %d: %v", len(gotJSON), len(tt.json), gotJSON)
			}
			for i, want := range tt.json {
				gotJSON[i].flags &^= quoted
				if gotJSON[i] != want {
					t.Errorf("JSON field %d: got %+v, want %+v", i, gotJSON[i], want)
				}
			}
		})
	}
}

// TestJSONFlat checks the fields that encoding/json writes for a struct with
// embedded fields, which are Go's typeFields: their names and the path to
// each (the numbers of the fields to go through), in the order of the paths.
func TestJSONFlat(t *testing.T) {
	const decls = `
type A struct{ X, W int }
type B struct{ X, V int }
type C struct{ X int }
type T1 struct{ X int ` + "`json:\"X\"`" + ` }
type T2 struct{ Z int ` + "`json:\"X\"`" + ` }
type Pair struct{ Z, V int }
type a struct{ Low, High int }
type myInt int
type MyInt int
type Link struct {
	Next *Link
	N    int
	*Link2
}
type Link2 struct{ M int }
`
	type field struct {
		key   string
		index string
		flags int
	}
	const exported = lower.FieldExported
	tests := []struct {
		name string
		decl string // the struct S
		want []field
	}{
		{"two of one name: neither", "struct{ A; B }", []field{{"W", "0.1", exported}, {"V", "1.1", exported}}},
		{"the struct itself is nearer", "struct{ A; B; X int }", []field{{"W", "0.1", exported}, {"V", "1.1", exported}, {"X", "2", exported}}},
		{"the tag wins at one depth", "struct{ A; T1 }", []field{{"W", "0.1", exported}, {"X", "1.0", exported}}},
		{"two tags of one name: neither", "struct{ T1; T2 }", nil},
		{"a tag and a field one depth up", "struct{ T1; C; Pair }", []field{{"X", "0.0", exported}, {"Z", "2.0", exported}, {"V", "2.1", exported}}},
		{"an embedded struct that is no struct has its name", "struct{ MyInt; myInt; N int }", []field{{"MyInt", "0", exported}, {"N", "2", exported}}},
		{"a pointer is followed", "struct{ *A; N int }", []field{{"X", "0.0", exported}, {"W", "0.1", exported}, {"N", "1", exported}}},
		{"the name of a tag makes it a field", "struct{ A `json:\"a\"`; N int }", []field{{"a", "0", exported}, {"N", "1", exported}}},
		{"a tag of - leaves it out", "struct{ A `json:\"-\"`; N int }", []field{{"N", "1", exported}}},
		{"an embedded struct that is not exported has its exported fields", "struct{ a; N int }", []field{{"Low", "0.0", exported}, {"High", "0.1", exported}, {"N", "1", exported}}},
		{"a field of a deeper level than another with its name", "struct{ A; Pair; Y struct{ A } }", []field{{"X", "0.0", exported}, {"W", "0.1", exported}, {"Z", "1.0", exported}, {"V", "1.1", exported}, {"Y", "2", exported}}},
		// A struct that is reached by two paths has its fields twice, so that
		// they hide each other; what is behind a struct that has no field of
		// its own is found once, in Go as here.
		{"a struct that is reached by two paths is found twice", "struct{ E1; E2 }", nil},
		{"a field behind two paths of embedded structs, as Go finds it", "struct{ D1; D2 }", []field{{"X", "0.0.0.0", exported}}},
		{"a type is visited once", "Link", []field{{"Next", "0", exported}, {"N", "1", exported}, {"M", "2.0", exported}}},
		{"options of the tags", "struct{ Opt }", []field{{"E", "0.0", exported | lower.FieldOmitEmpty}, {"S", "0.1", exported | lower.FieldQuoted}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package p\n" + decls + `
type E struct{ X, Y int }
type E1 struct{ E }
type E2 struct{ E }
type D struct{ C }
type D1 struct{ D }
type D2 struct{ D }
type Opt struct {
	E int ` + "`json:\",omitempty\"`" + `
	S int ` + "`json:\",string\"`" + `
}
type S ` + tt.decl + "\n"
			set := source.NewSet()
			res := checkPackage(t, set, "p.vare", src)
			obj, ok := res.Pkg.Scope().Lookup("S").(*types.TypeName)
			if !ok {
				t.Fatal("the package has no type S")
			}
			got := lower.JSONFlat(obj.Type())
			if len(got) != len(tt.want) {
				t.Fatalf("got %d fields, want %d: %+v", len(got), len(tt.want), got)
			}
			for i, want := range tt.want {
				index := make([]string, len(got[i].Index))
				for j, n := range got[i].Index {
					index[j] = strconv.Itoa(n)
				}
				if got[i].Key != want.key || strings.Join(index, ".") != want.index || got[i].Flags != want.flags {
					t.Errorf("field %d: got %s at %s with the flags %05b, want %s at %s with %05b",
						i, got[i].Key, strings.Join(index, "."), got[i].Flags, want.key, want.index, want.flags)
				}
			}
		})
	}
}
