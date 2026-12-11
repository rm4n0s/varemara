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
