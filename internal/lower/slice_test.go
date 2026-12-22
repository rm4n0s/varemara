package lower_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// lowerText lowers one file given as text, and returns the program.
func lowerText(t *testing.T, src string, opts lower.Options) *lower.Program {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	prog, _ := lowerProgram(t, path, opts)
	return prog
}

// TestTypedSlices: with Options.TypedSlices a slice and a dynamic array have a
// type for each type of element, with the layout that SPEC §21 gives every
// slice and every dynamic array, and without it there is one for all.
func TestTypedSlices(t *testing.T) {
	const src = `package main

type Point struct{ X, Y int32 }
type Tree []Tree
type Bytes []byte

func f(a []int32, b []int32, c Bytes, d []byte, e []Point, g [][]byte, h [dynamic]Point, i Tree, j []Tree, k []*Point, l []func(int), m []string) {}
`
	fn := func(prog *lower.Program) *lower.Func {
		for _, f := range prog.Funcs {
			if f.Symbol == "main_f" {
				return f
			}
		}
		t.Fatal("no function f")
		return nil
	}
	for _, p := range fn(lowerText(t, src, lower.Options{})).Params[1:] {
		if p.Type != lower.Type(lower.SliceType) && p.Type != lower.Type(lower.DynamicType) {
			t.Errorf("without the option %s has the type %s", p.Name, p.Type)
		}
	}
	prog := lowerText(t, src, lower.Options{TypedSlices: true})
	types := map[string]lower.Type{}
	for _, p := range fn(prog).Params[1:] {
		types[p.Name] = p.Type
		st, ok := p.Type.(*lower.Struct)
		if !ok || st.Elem == nil {
			t.Fatalf("%s has the type %s, which names no element", p.Name, p.Type)
		}
		base := lower.SliceType
		if st.Dynamic {
			base = lower.DynamicType
		}
		if lower.Sizeof(st) != lower.Sizeof(base) || lower.Alignof(st) != lower.Alignof(base) || len(st.Fields) != len(base.Fields) {
			t.Errorf("%s has %d bytes and %d fields, a slice or dynamic array has %d and %d", st, lower.Sizeof(st), len(st.Fields), lower.Sizeof(base), len(base.Fields))
		}
		for i, f := range base.Fields {
			if st.Fields[i].Name != f.Name || lower.Offsetof(st, i) != lower.Offsetof(base, i) {
				t.Errorf("%s: the field %d is %s at %d, want %s at %d", st, i, st.Fields[i].Name, lower.Offsetof(st, i), f.Name, lower.Offsetof(base, i))
			}
		}
		if data, ok := st.Fields[0].Type.(*lower.Ptr); !ok || !lower.Same(data.Elem, st.Elem) {
			t.Errorf("the data of %s is a %s", st, st.Fields[0].Type)
		}
	}
	for _, tt := range []struct {
		a, b string
		same bool
	}{{"a", "b", true}, {"c", "d", true}, {"i", "j", true}, {"a", "d", false}, {"e", "h", false}, {"e", "k", false}, {"g", "d", false}, {"i", "g", false}, {"l", "m", false}} {
		if got := lower.Same(types[tt.a], types[tt.b]); got != tt.same {
			t.Errorf("Same(%s, %s) = %v, want %v", types[tt.a], types[tt.b], got, tt.same)
		}
	}
}

// TestSameCircle: two types that are made of themselves are the same when their
// parts are, and the comparison comes to an end.
func TestSameCircle(t *testing.T) {
	circle := func(dynamic bool) *lower.Struct {
		st := &lower.Struct{Name: "T", Dynamic: dynamic}
		st.Elem = st
		return st
	}
	a, b, c := circle(false), circle(false), circle(true)
	if !lower.Same(a, b) {
		t.Error("two slices of themselves differ")
	}
	if lower.Same(a, c) {
		t.Error("a slice and a dynamic array of themselves are the same")
	}
}

// TestShortNames: with Options.ShortNames a symbol of more than 31 characters
// has its place among them in front, and Program.Renamed has what it was.
func TestShortNames(t *testing.T) {
	const src = `package main

var aVeryLongVariableThatSaysMuch int

func zeroVeryLongNameThatSaysMuchOne() int { return aVeryLongVariableThatSaysMuch }
func zeroVeryLongNameThatSaysMuchTwo() int { return 2 }
func exactly_31_characters_hhhh() int       { return 3 }
`
	names := func(opts lower.Options) (string, *lower.Program) {
		prog := lowerText(t, src, opts)
		var list []string
		for _, g := range prog.Globals {
			list = append(list, g.Symbol)
		}
		for _, f := range prog.Funcs {
			if strings.Contains(f.Symbol, "main_") && !strings.HasSuffix(f.Symbol, "_init") {
				list = append(list, f.Symbol)
			}
		}
		return strings.Join(list, " "), prog
	}
	const short = "main_exactly_31_characters_hhhh"
	if len(short) != 31 {
		t.Fatalf("%s has %d characters", short, len(short))
	}
	got, prog := names(lower.Options{})
	if want := "main_aVeryLongVariableThatSaysMuch main_zeroVeryLongNameThatSaysMuchOne main_zeroVeryLongNameThatSaysMuchTwo " + short; got != want || prog.Renamed != nil {
		t.Errorf("without the option: %s, and %v renamed", got, prog.Renamed)
	}
	got, prog = names(lower.Options{ShortNames: true})
	if want := "v1_main_aVeryLongVariableThatSaysMuch v2_main_zeroVeryLongNameThatSaysMuchOne v3_main_zeroVeryLongNameThatSaysMuchTwo " + short; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if len(prog.Renamed) != 3 || prog.Renamed[1] != (lower.Renamed{Symbol: "v2_main_zeroVeryLongNameThatSaysMuchOne", Was: "main_zeroVeryLongNameThatSaysMuchOne"}) {
		t.Errorf("renamed: %v", prog.Renamed)
	}
}
