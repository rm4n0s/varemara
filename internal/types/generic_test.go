package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestInstances checks that a generic function has one instance for each
// set of type arguments, however often and however written, and that an
// instance has the signature of the declaration with the type arguments
// in place (SPEC §5.3).
func TestInstances(t *testing.T) {
	const src = `package a

type Celsius float64
type Word = string

func Map[T, U any](s []T, f func(T) U) []U { return nil }

func Pair[K comparable, V any](k K, v V) (K, V) { return k, v }

func Unused[T any](v T) T { return v + nothing }

func use() {
	a := Map[int, string]
	b := Map[int, string]
	c := (Map)[int, Word]
	d := Map[string, int]
	e := Map[Celsius, float64]
	f := Map[float64, float64]
	g, h := Pair[string, []int]("k", nil)
	i, j := Pair[Word, []int]("k", nil)
	_, _, _, _, _, _, _, _, _, _ = a, b, c, d, e, f, g, h, i, j
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	tests := []struct {
		fn    string
		want  []string // the signature of each instance, in the order of their first use
		names []string // the type parameters
	}{
		{"Map", []string{
			"Map[int, string] func(s []int, f func(int) string) []string",
			"Map[string, int] func(s []string, f func(string) int) []int",
			"Map[Celsius, float64] func(s []Celsius, f func(Celsius) float64) []float64",
			"Map[float64, float64] func(s []float64, f func(float64) float64) []float64",
		}, []string{"T", "U"}},
		{"Pair", []string{"Pair[string, []int] func(k string, v []int) (string, []int)"}, []string{"K", "V"}},
		{"Unused", nil, []string{"T"}},
	}
	qf := func(*Package) string { return "" }
	for _, tt := range tests {
		t.Run(tt.fn, func(t *testing.T) {
			fn, ok := res.Pkg.Scope().Lookup(tt.fn).(*Func)
			if !ok {
				t.Fatalf("no function %s", tt.fn)
			}
			if !fn.IsGeneric() || fn.Signature() != nil || fn.Instance() != nil {
				t.Errorf("%s: IsGeneric %v, Signature %v, Instance %v", tt.fn, fn.IsGeneric(), fn.Signature(), fn.Instance())
			}
			if got := strings.Join(fn.TypeParams(), " "); got != strings.Join(tt.names, " ") {
				t.Errorf("type parameters %q, want %q", got, strings.Join(tt.names, " "))
			}
			var got []string
			for _, inst := range fn.Instances() {
				info := inst.Instance()
				if info == nil || info.Origin != fn || info.Decl == nil || info.Info != res.Info {
					t.Errorf("an instance of %s does not know where it comes from", tt.fn)
					continue
				}
				if inst.IsGeneric() || len(info.Decl.Body.List) == 0 {
					t.Errorf("the instance %s is generic, or has no body", instanceName(inst, qf))
				}
				got = append(got, instanceName(inst, qf)+" "+TypeString(inst.Signature(), qf))
			}
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("instances:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}

	// Every use is tied to its instance, and equal uses to the same one.
	byText := map[string]*Func{}
	uses := 0
	for id, inst := range res.Info.Instances {
		uses++
		text := instanceName(inst, qf)
		if other, seen := byText[text]; seen && other != inst {
			t.Errorf("%s has two instances", text)
		}
		byText[text] = inst
		if res.Info.Uses[id] != inst.Instance().Origin {
			t.Errorf("the name %s is not a use of the generic function", id.Name)
		}
	}
	if uses != 8 || len(byText) != 5 {
		t.Errorf("%d uses of %d instances, want 8 of 5", uses, len(byText))
	}

	// The copy of the declaration shares nothing with the declaration.
	mapFn := res.Pkg.Scope().Lookup("Map").(*Func)
	orig := map[ast.Node]bool{}
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			if n != nil {
				orig[n] = true
			}
			return true
		})
	}
	for _, inst := range mapFn.Instances() {
		ast.Inspect(inst.Instance().Decl, func(n ast.Node) bool {
			if n != nil && orig[n] {
				t.Fatalf("the copy for %s has a node of the file, a %T", instanceName(inst, qf), n)
			}
			return true
		})
	}
}

// TestInfer checks which type arguments a call without them gets (SPEC
// §5.3): from typed arguments, from untyped constants, from the type
// arguments that the call writes, and from a constraint that says what a
// type parameter is made of.
func TestInfer(t *testing.T) {
	const decls = `package a

type Names []string
type Celsius float64
type Scores map[string]int

func Two[T any](a, b T) T { return a }
func Map[T, U any](s []T, f func(T) U) []U { return nil }
func Index[S ~[]E, E comparable](s S, x E) int { return 0 }
func Keys[M ~map[K]V, K comparable, V any](m M) []K { return nil }
func Rest[T any](first T, rest ...T) T { return first }
func Ptr[T any](p *T, f func(T) bool) {}
func Arr[T any](a [3]T, d [dynamic]T) {}
func Make[To, From any](v From) To { var z To; return z }
func length(s string) int { return 0 }

var names Names
var scores Scores
var n int
`
	tests := []struct {
		call string
		want string // the instance, or "" for a call that has a diagnostic
	}{
		{"Two(1, 2)", "Two[int]"},
		{"Two(1, 2.5)", "Two[float64]"},
		{"Two('a', 1)", "Two[rune]"},
		{"Two(1.5, 'a')", "Two[float64]"},
		{"Two(\"a\", \"b\")", "Two[string]"},
		{"Two(true, false)", "Two[bool]"},
		{"Two(int8(1), 2)", "Two[int8]"},
		{"Two(2, Celsius(1))", "Two[Celsius]"},
		{"Two(nil, &n)", "Two[*int]"},
		{"Two(names, nil)", "Two[Names]"},
		{"Two(1, \"a\")", ""},
		{"Two(nil, nil)", ""},
		{"Two(int8(1), int16(2))", ""},
		{"Map(names, length)", "Map[string, int]"},
		{"Map([]int{1}, func(n int) bool { return true })", "Map[int, bool]"},
		{"Map[string](names, length)", "Map[string, int]"},
		{"Map[string, int](names, length)", "Map[string, int]"},
		{"Map(names, nil)", ""},
		{"Index(names, \"a\")", "Index[Names, string]"},
		{"Index([]float64{1}, 2)", "Index[[]float64, float64]"},
		{"Index[[]int8](nil, 1)", "Index[[]int8, int8]"},
		{"Index(nil, 1)", ""},
		{"Keys(scores)", "Keys[Scores, string, int]"},
		{"Keys(map[int]bool{})", "Keys[map[int]bool, int, bool]"},
		{"Rest(1)", "Rest[int]"},
		{"Rest(1, 2.5, 3)", "Rest[float64]"},
		{"Rest(\"a\", names...)", "Rest[string]"},
		{"Rest(0.5, []float64{1}...)", "Rest[float64]"},
		{"Ptr(&n, nil)", "Ptr[int]"},
		{"Ptr(nil, func(c Celsius) bool { return true })", "Ptr[Celsius]"},
		{"Arr([3]int8{}, nil)", "Arr[int8]"},
		{"Arr([3]string{}, [dynamic]string{})", "Arr[string]"},
		{"Make[string](1)", "Make[string, int]"},
		{"Make[Celsius](names)", "Make[Celsius, Names]"},
		{"Make(1)", ""},
	}
	qf := func(*Package) string { return "" }
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			res, diags := checkSource(t, decls+"\nfunc use() {\n\t"+tt.call+"\n}\n")
			var got []string
			for _, inst := range res.Info.Instances {
				got = append(got, instanceName(inst, qf))
			}
			switch {
			case tt.want == "":
				if len(diags) == 0 {
					t.Errorf("no diagnostic; the call became %v", got)
				}
			case len(diags) != 0:
				t.Errorf("diagnostics:\n%s", strings.Join(diags, "\n"))
			case len(got) != 1 || got[0] != tt.want:
				t.Errorf("the call became %v, want %s", got, tt.want)
			}
		})
	}
}
