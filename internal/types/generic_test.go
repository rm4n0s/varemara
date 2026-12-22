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

// TestTypeInstances checks that a generic type has one instance for each
// set of type arguments, however written, that an instance has the
// methods of the generic type with the type arguments in place, and that
// the body of a method is checked only for the instances that use it (SPEC §5.3).
// covers: VR-0618 VR-0626
func TestTypeInstances(t *testing.T) {
	const src = `package a

type Word = string

type Any interface{}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T)  { s.items[0] = v }
func (s Stack[E]) Top() E     { return s.items[0] }
func (s Stack[T]) Sum() T     { return s.items[0] + s.items[1] }
func (s Stack[T]) Half() T    { return s.items[0] / 2 }

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) Swap() Pair[V, K] { return Pair[V, K]{p.Value, p.Key} }

type Never[T any] struct{ v T }

func (n Never[T]) Wrong() int { return nothing }

var (
	a Stack[int]
	b Stack[int]
	c Stack[Word]
	d Stack[string]
	e Stack[Stack[int]]
	f Pair[string, int]
	g Pair[int, string]
	h Stack[bool]
)

func use() {
	a.Push(1)
	_ = b.Sum()
	_ = c.Top()
	_ = f.Swap()
	var held Any = h
	_ = held
}
`
	res, diags := checkSource(t, src)
	// A stack of booleans goes into an interface: all of its methods are
	// checked, and two of them do not fit.
	if len(diags) != 2 || !strings.Contains(diags[0], "(in Stack[bool].Sum, used at") || !strings.Contains(diags[1], "(in Stack[bool].Half, used at") {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	qf := func(*Package) string { return "" }
	typeOf := func(name string) *Named {
		v, ok := res.Pkg.Scope().Lookup(name).(*Var)
		if !ok {
			t.Fatalf("no variable %s", name)
		}
		named, ok := v.Type().(*Named)
		if !ok {
			t.Fatalf("%s has the type %s, which has no name", name, v.Type())
		}
		return named
	}

	for _, name := range []string{"Stack", "Pair", "Never"} {
		tn, ok := res.Pkg.Scope().Lookup(name).(*TypeName)
		if !ok || !tn.IsGeneric() {
			t.Fatalf("%s is no generic type", name)
		}
		if _, placeholder := tn.Type().(*GenericType); !placeholder {
			t.Errorf("the type of %s is %T, want *GenericType", name, tn.Type())
		}
	}

	// One instance for the same type arguments, another for others.
	same := [][2]string{{"a", "b"}, {"c", "d"}}
	for _, pair := range same {
		if typeOf(pair[0]) != typeOf(pair[1]) {
			t.Errorf("%s and %s have two types", pair[0], pair[1])
		}
	}
	other := [][2]string{{"a", "c"}, {"a", "e"}, {"f", "g"}, {"a", "h"}}
	for _, pair := range other {
		if Identical(typeOf(pair[0]), typeOf(pair[1])) {
			t.Errorf("%s and %s have one type", pair[0], pair[1])
		}
	}
	if inner := typeOf("e").Instance().TypeArgs[0]; inner != Type(typeOf("a")) {
		t.Errorf("the type argument of e is %s, want the type of a", inner)
	}
	// The result of a method is an instance like the ones a program writes.
	swap := typeOf("f").Method(0)
	if got := swap.Signature().Results().At(0).Type(); got != Type(typeOf("g")) {
		t.Errorf("Swap of f returns %s, want the type of g", got)
	}

	tests := []struct {
		name    string
		typ     string
		origin  string
		targs   string
		under   string
		methods []string // name, signature and whether the body was checked
	}{
		{"a", "Stack[int]", "Stack", "int", "struct{items []int}", []string{
			"Stack[int].Push func(v int) true",
			"Stack[int].Top func() int false",
			"Stack[int].Sum func() int true",
			"Stack[int].Half func() int false",
		}},
		{"c", "Stack[string]", "Stack", "string", "struct{items []string}", []string{
			"Stack[string].Push func(v string) false",
			"Stack[string].Top func() string true",
			"Stack[string].Sum func() string false",
			"Stack[string].Half func() string false",
		}},
		{"e", "Stack[Stack[int]]", "Stack", "Stack[int]", "struct{items []Stack[int]}", []string{
			"Stack[Stack[int]].Push func(v Stack[int]) false",
			"Stack[Stack[int]].Top func() Stack[int] false",
			"Stack[Stack[int]].Sum func() Stack[int] false",
			"Stack[Stack[int]].Half func() Stack[int] false",
		}},
		{"h", "Stack[bool]", "Stack", "bool", "struct{items []bool}", []string{
			"Stack[bool].Push func(v bool) true",
			"Stack[bool].Top func() bool true",
			"Stack[bool].Sum func() bool true",
			"Stack[bool].Half func() bool true",
		}},
		{"f", "Pair[string, int]", "Pair", "string, int", "struct{Key string; Value int}", []string{
			"Pair[string, int].Swap func() Pair[int, string] true",
		}},
		{"g", "Pair[int, string]", "Pair", "int, string", "struct{Key int; Value string}", []string{
			"Pair[int, string].Swap func() Pair[string, int] false",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			named := typeOf(tt.name)
			inst := named.Instance()
			if inst == nil {
				t.Fatalf("%s is no instance", named)
			}
			if got := TypeString(named, qf); got != tt.typ {
				t.Errorf("type %s, want %s", got, tt.typ)
			}
			if inst.Origin != res.Pkg.Scope().Lookup(tt.origin) {
				t.Errorf("the origin is %s, want %s", inst.Origin.Name(), tt.origin)
			}
			var targs []string
			for _, targ := range inst.TypeArgs {
				targs = append(targs, TypeString(targ, qf))
			}
			if got := strings.Join(targs, ", "); got != tt.targs {
				t.Errorf("type arguments %s, want %s", got, tt.targs)
			}
			if got := TypeString(named.Underlying(), qf); got != tt.under {
				t.Errorf("underlying type %s, want %s", got, tt.under)
			}
			var methods []string
			for i := 0; i < named.NumMethods(); i++ {
				m := named.Method(i)
				info := m.Instance()
				if info == nil || info.Origin != nil || info.Recv != named || info.Decl == nil {
					t.Errorf("the method %s does not know where it comes from", m.Name())
					continue
				}
				checked := "false"
				if info.queued {
					checked = "true"
				}
				methods = append(methods, instanceName(m, qf)+" "+TypeString(m.Signature(), qf)+" "+checked)
			}
			if strings.Join(methods, "\n") != strings.Join(tt.methods, "\n") {
				t.Errorf("methods:\n%s\nwant:\n%s", strings.Join(methods, "\n"), strings.Join(tt.methods, "\n"))
			}
		})
	}
}
