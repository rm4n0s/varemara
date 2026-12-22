package types

import (
	"strings"
	"testing"
)

// TestDefaultValues checks what the checker keeps of the default values
// of parameters (SPEC §6): the expression of every parameter that has
// one, with the type of the parameter recorded for a constant, for functions, methods and the methods of an interface.
// covers: VR-0437
func TestDefaultValues(t *testing.T) {
	const src = `package p

var limit = 10

func plain(a int, b string) {}

func last(a int, b int8 = 3, c string = "c") {}

func shared(a, b float64 = 1) {}

func calls(n int = twice(2), m int = limit, x any = 5, s []int = nil) {}

type T struct{}

func (T) method(by int = 2) {}

type Stepper interface {
	Step(by uint8 = 7)
	Plain(by int)
}

var value = last

func twice(n int) int { return 2 * n }
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	scope := res.Pkg.Scope()
	named := scope.Lookup("T").Type().(*Named)
	stepper := scope.Lookup("Stepper").Type().Underlying().(*Interface)
	var method *Func
	for _, m := range named.methods {
		method = m
	}
	sigOf := func(name string) *Signature { return scope.Lookup(name).Type().(*Signature) }

	tests := []struct {
		name     string
		sig      *Signature
		defaults int
		want     []string // for every parameter: the default value and its type, or "-"
	}{
		{"plain", sigOf("plain"), 0, []string{"-", "-"}},
		{"last", sigOf("last"), 2, []string{"-", "3: int8", `"c": string`}},
		{"shared", sigOf("shared"), 2, []string{"1: float64", "1: float64"}},
		{"calls", sigOf("calls"), 4, []string{"twice(2): int", "limit: int", "5: int", "nil: untyped nil"}},
		{"T.method", method.Signature(), 1, []string{"2: int"}},
		{"Stepper.Plain", stepper.Method(0).Signature(), 0, []string{"-"}},
		{"Stepper.Step", stepper.Method(1).Signature(), 1, []string{"7: uint8"}},
		// A function value has the type of the function, which names
		// the same parameters; a call of the value gives every argument.
		{"value", scope.Lookup("value").Type().(*Signature), 2, []string{"-", "3: int8", `"c": string`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sig.Defaults(); got != tt.defaults {
				t.Errorf("Defaults() = %d, want %d", got, tt.defaults)
			}
			var got []string
			for i := 0; i < tt.sig.Params().Len(); i++ {
				d := tt.sig.Params().At(i).Default()
				if d == nil {
					got = append(got, "-")
					continue
				}
				got = append(got, ExprString(d)+": "+res.Info.TypeOf(d).String())
			}
			if !sameLines(got, tt.want) {
				t.Errorf("the default values:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}

	// A variable of the package that a default value reads is something
	// that the function needs: a variable whose value calls the function
	// comes after it.
	const order = `package p

var first = scaled(1)

var base = start()

func start() int { return 100 }

func scaled(n int, plus int = base) int { return n + plus }
`
	res, diags = checkSource(t, order)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	var names []string
	for _, init := range res.Info.InitOrder {
		names = append(names, init.Lhs[0].Name())
	}
	if got := strings.Join(names, " "); got != "base first" {
		t.Errorf("the order of initialization is %q, want %q", got, "base first")
	}
}

// TestVariadicCalls checks the types that the arguments of a "...T"
// parameter get: the type of one element, and the slice type for the
// argument with "...".
func TestVariadicCalls(t *testing.T) {
	const src = `package p

func sum(scale float64, nums ...int8) {}

func show(values ...any) {}

func f(s []int8) {
	sum(1, 2, 3)
	sum(1, s...)
	sum(1, nil...)
	show(4, "five", 6.5, nil)
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	want := map[string]string{
		"1":      "float64",
		"2":      "int8",
		"3":      "int8",
		"s":      "[]int8",
		"4":      "int",
		`"five"`: "string",
		"6.5":    "float64",
		"nil":    "untyped nil",
	}
	seen := map[string]bool{}
	for e, tv := range res.Info.Types {
		text := ExprString(e)
		if typ, ok := want[text]; ok && tv.IsValue() || ok && tv.IsNil() {
			seen[text] = true
			if tv.Type.String() != typ {
				t.Errorf("%s has the type %s, want %s", text, tv.Type, typ)
			}
		}
	}
	for text := range want {
		if !seen[text] {
			t.Errorf("no type recorded for %s", text)
		}
	}
	if sig := res.Pkg.Scope().Lookup("sum").Type().(*Signature); !sig.Variadic() || sig.Params().At(1).Type().String() != "[]int8" {
		t.Errorf("sum: Variadic() = %v, the last parameter is %s; want true and []int8", sig.Variadic(), sig.Params().At(1).Type())
	}
}
