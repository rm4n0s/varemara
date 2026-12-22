package types

import (
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestDeclarationOrder checks that the order of the declarations in the
// source, and the file they stand in, do not matter.
func TestDeclarationOrder(t *testing.T) {
	res := mustCheck(t, `package p

var a = b + 1
var b = c * 2
const c = d + size
const d = 1

var grid [size][size * 2]Cell
type Cell struct { owner *Player; kind Kind }
var first Kind = last - 1
`, `package p

const size = 4

type Player struct { name string; at *Cell; score Points }
type Points = int32
type Kind uint8
const last Kind = 7

func area(g *[size]Cell, scale float64 = ratio) Points { return 0 }
const ratio = 0.5
`)
	tests := []struct{ name, typ string }{
		{"a", "int"},
		{"b", "int"},
		{"c", "untyped int"},
		{"d", "untyped int"},
		{"grid", "[4][8]p.Cell"},
		{"Cell", "p.Cell"},
		{"first", "p.Kind"},
		{"size", "untyped int"},
		{"Player", "p.Player"},
		{"Points", "int32"},
		{"last", "p.Kind"},
		{"ratio", "untyped float"},
	}
	for _, tt := range tests {
		if got := lookup(t, res, tt.name).Type().String(); got != tt.typ {
			t.Errorf("%s: type %s, want %s", tt.name, got, tt.typ)
		}
	}
	if got := lookup(t, res, "c").(*Const).Val().String(); got != "5" {
		t.Errorf("c = %s, want 5", got)
	}
	if got := lookup(t, res, "Cell").Type().Underlying().String(); got != "struct{owner *p.Player; kind p.Kind}" {
		t.Errorf("Cell is %s", got)
	}
	if got := lookup(t, res, "Player").Type().Underlying().String(); got != "struct{name string; at *p.Cell; score int32}" {
		t.Errorf("Player is %s", got)
	}

	// The variables are initialized after what they use.
	var order []string
	for _, init := range res.Info.InitOrder {
		for _, v := range init.Lhs {
			order = append(order, v.Name())
		}
	}
	if got := strings.Join(order, " "); got != "b a first" {
		t.Errorf("initialization order: %s, want b a first", got)
	}
}

// The function area of TestDeclarationOrder has no body and no
// //vare:extern: that one mistake is checked here, with the signature.
func TestFuncSignatures(t *testing.T) {
	res, diags := checkSource(t, `package p

type Reader interface { Read(p []byte) int cant EOF }

func plain() {}
func add(a, b int) int { return a + b }
func divmod(a, b int) (q, r int) { return }
func variadic(format string, args ...any) {}
func defaults(s string, sep string = ",", n int = 10) []string { return nil }
func fails(path string) Reader cant OpenFailed, ParseFailed { if path == "" { fail OpenFailed("o") }; fail ParseFailed("p") }
func passes() cant {}
func growing(n int) grows Moved, Stopped { grow Moved(); grow Stopped() }
func both(p []byte) (int, bool) cant Bad grows Counted { grow Counted(); fail Bad("b") }
func takes(f func(int) bool, r Reader, m map[string][]*Reader) {}

//vare:extern sqlite3_step
func step(stmt uintptr) int32

func missing(x int) int
`)
	want := []string{"a.vare:19:6: missing function body (a function without a body needs //vare:extern)"}
	if !sameLines(diags, want) {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(want, "\n"))
	}
	tests := []struct {
		name     string
		typ      string
		variadic bool
		defaults int
		cant     bool
		tags     string
		grows    string
	}{
		{"plain", "func()", false, 0, false, "", ""},
		{"add", "func(a int, b int) int", false, 0, false, "", ""},
		{"divmod", "func(a int, b int) (q int, r int)", false, 0, false, "", ""},
		{"variadic", "func(format string, args ...any)", true, 0, false, "", ""},
		{"defaults", "func(s string, sep string, n int) []string", false, 2, false, "", ""},
		{"fails", "func(path string) p.Reader cant OpenFailed, ParseFailed", false, 0, true, "OpenFailed ParseFailed", ""},
		{"passes", "func() cant", false, 0, true, "", ""},
		{"growing", "func(n int) grows Moved, Stopped", false, 0, false, "", "Moved Stopped"},
		{"both", "func(p []byte) (int, bool) cant Bad grows Counted", false, 0, true, "Bad", "Counted"},
		{"takes", "func(f func(int) bool, r p.Reader, m map[string][]*p.Reader)", false, 0, false, "", ""},
		{"step", "func(stmt uintptr) int32", false, 0, false, "", ""},
		{"missing", "func(x int) int", false, 0, false, "", ""},
	}
	for _, tt := range tests {
		f, ok := lookup(t, res, tt.name).(*Func)
		if !ok {
			t.Errorf("%s is not a function", tt.name)
			continue
		}
		sig := f.Signature()
		if sig == nil {
			t.Errorf("%s has no signature", tt.name)
			continue
		}
		if got := sig.String(); got != tt.typ {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.typ)
		}
		if sig.Variadic() != tt.variadic || sig.Defaults() != tt.defaults || sig.Cant() != tt.cant {
			t.Errorf("%s: variadic %v, defaults %d, cant %v", tt.name, sig.Variadic(), sig.Defaults(), sig.Cant())
		}
		if got := strings.Join(sig.Tags(), " "); got != tt.tags {
			t.Errorf("%s: tags %q, want %q", tt.name, got, tt.tags)
		}
		if got := strings.Join(sig.Grows(), " "); got != tt.grows {
			t.Errorf("%s: grows %q, want %q", tt.name, got, tt.grows)
		}
		if sig.Recv() != nil {
			t.Errorf("%s has a receiver", tt.name)
		}
	}
	// The last parameter of a variadic function is a slice.
	v := lookup(t, res, "variadic").(*Func).Signature()
	if got := v.Params().At(1).Type().String(); got != "[]any" {
		t.Errorf("the type of args is %s, want []any", got)
	}
	if !v.Params().At(1).IsParam() || v.Params().Len() != 2 || v.Results().Len() != 0 {
		t.Error("the parameters of variadic are wrong")
	}
}

func TestVariables(t *testing.T) {
	res := mustCheck(t, `package p

type Celsius float64

var i = 1
var f = 2.5
var r = 'a'
var s = "s"
var b = 1 < 2
var u8 uint8 = 200
var c Celsius = 36.6
var c2 = Celsius(1)
var sum = i + 1
var shifted int64 = 1 << 40
var arr [3]int
var ptr *Celsius
var fn func(int) bool
var anything any = 1
var x, y = 1, "two"
var z, w float32 = 1, 2
var _ = 3
var copied = u8
var named = c
var cmp = c > 30
`)
	tests := []struct{ name, typ string }{
		{"i", "int"}, {"f", "float64"}, {"r", "rune"}, {"s", "string"}, {"b", "bool"},
		{"u8", "uint8"}, {"c", "p.Celsius"}, {"c2", "p.Celsius"}, {"sum", "int"},
		{"shifted", "int64"}, {"arr", "[3]int"}, {"ptr", "*p.Celsius"}, {"fn", "func(int) bool"},
		{"anything", "any"}, {"x", "int"}, {"y", "string"}, {"z", "float32"}, {"w", "float32"},
		{"copied", "uint8"}, {"named", "p.Celsius"}, {"cmp", "bool"},
	}
	for _, tt := range tests {
		v, ok := lookup(t, res, tt.name).(*Var)
		if !ok {
			t.Errorf("%s is not a variable", tt.name)
			continue
		}
		if got := v.Type().String(); got != tt.typ {
			t.Errorf("%s: type %s, want %s", tt.name, got, tt.typ)
		}
		if v.IsField() || v.IsParam() || v.Pkg() != res.Pkg || v.Parent() != res.Pkg.Scope() {
			t.Errorf("%s is not a variable of the package", tt.name)
		}
	}
}

func TestDeclarationMistakes(t *testing.T) {
	// Each test is what follows "package p" and an empty line: its first
	// line is line 3.
	tests := []struct {
		name string
		src  string
		want []string
	}{
		// Cycles.
		{"constant that uses itself", "const c = c + 1", []string{"a.vare:3:7: initialization cycle: c refers to itself"}},
		{"two constants", "const a = b\nconst b = a", []string{"a.vare:3:7: initialization cycle for a: a refers to b, b refers to a"}},
		{"three constants", "const a = b + 1\nconst b = c * 2\nconst c = a", []string{"a.vare:3:7: initialization cycle for a: a refers to b, b refers to c, c refers to a"}},
		{"variable that uses itself", "var v = v", []string{"a.vare:3:5: initialization cycle: v refers to itself"}},
		{"variable with a type that uses itself", "var v int = v + 1", []string{"a.vare:3:5: initialization cycle: v refers to itself"}},
		{"two variables", "var a = b\nvar b = a", []string{"a.vare:3:5: initialization cycle for a: a refers to b, b refers to a"}},
		{"a cycle that starts later in the source", "var x = 1\nvar b = a\nvar y = x\nvar a = b", []string{"a.vare:4:5: initialization cycle for b: b refers to a, a refers to b"}},
		{"array length that uses the variable", "var v [len]int\nconst len = size\nconst size = len", []string{"a.vare:4:7: initialization cycle for len: len refers to size, size refers to len"}},
		{"type that contains itself", "type T struct { t T }", []string{"a.vare:3:6: invalid recursive type: T refers to itself"}},
		{"array of itself", "type T [2]T", []string{"a.vare:3:6: invalid recursive type: T refers to itself"}},
		{"type that is itself", "type T T", []string{"a.vare:3:6: invalid recursive type: T refers to itself"}},
		{"two types that are each other", "type A B\ntype B A", []string{"a.vare:3:6: invalid recursive type A: A refers to B, B refers to A"}},
		{"two structs that contain each other", "type A struct { b B }\ntype B struct { a [2]A }", []string{"a.vare:3:6: invalid recursive type A: A refers to B, B refers to A"}},
		{"three types", "type A struct { b B }\ntype B struct { c C }\ntype C struct { a A; n int }", []string{"a.vare:3:6: invalid recursive type A: A refers to B, B refers to C, C refers to A"}},
		{"alias of itself", "type A = A", []string{"a.vare:3:6: invalid recursive type: A refers to itself"}},
		{"two aliases", "type A = B\ntype B = A", []string{"a.vare:3:6: invalid recursive type A: A refers to B, B refers to A"}},
		{"alias through a pointer", "type A = *A", []string{"a.vare:3:6: invalid recursive type: A refers to itself"}},
		{"type and constant", "type T [n]int\nconst n = cap\nconst cap T = 1", []string{
			"a.vare:3:6: invalid cycle in declaration of T: T refers to n, n refers to cap, cap refers to T",
		}},
		{"a recursive type through a pointer, a slice, a map and a function is fine", "type T struct { p *T; s []T; d [dynamic]T; m map[string]T; f func(T) T; i interface{ M(T) T } }", nil},

		// Names.
		{"undefined type", "var v T", []string{"a.vare:3:7: undefined: T"}},
		{"undefined name in a value", "var v = w", []string{"a.vare:3:9: undefined: w"}},
		{"a variable is not a type", "var v int\nvar w v", []string{"a.vare:4:7: v is not a type"}},
		{"a function is not a type", "func f() {}\nvar w f", []string{"a.vare:4:7: f is not a type"}},
		{"nil is not a type", "var v nil", []string{"a.vare:3:7: nil is not a type"}},
		{"a builtin is not a type", "var v len", []string{"a.vare:3:7: len is not a type"}},
		{"blank as a type", "var v _", []string{"a.vare:3:7: cannot use _ as type"}},
		{"redeclared variable", "var v int\nvar v string", []string{"a.vare:4:5: v redeclared in this block (the other declaration is at a.vare:3:5)"}},
		{"type and function with one name", "type f int\nfunc f() {}", []string{"a.vare:4:6: f redeclared in this block (the other declaration is at a.vare:3:6)"}},
		{"several blanks are fine", "var _ = 1\nvar _ = 2\nconst _ = 3\ntype _ int\nfunc _() {}", nil},
		{"a predeclared name may be declared again", "type int float64\nvar x int = 1.5\nconst true = 0\nvar len = true", nil},

		// Variables.
		{"value of another type", `var v int = "s"`, []string{`a.vare:3:13: cannot use "s" (untyped string constant) as int value in variable declaration`}},
		{"constant too large", "var v int8 = 300", []string{"a.vare:3:14: cannot use 300 (untyped int constant) as int8 value in variable declaration (overflows)"}},
		{"fraction for an integer variable", "var v int = 2.5", []string{"a.vare:3:13: cannot use 2.5 (untyped float constant) as int value in variable declaration (truncated)"}},
		{"variable of another type", "var a int\nvar b int64 = a", []string{"a.vare:4:15: cannot use a (variable of type int) as int64 value in variable declaration"}},
		{"named type from its underlying type", "type T int\nvar a int\nvar b T = a", []string{"a.vare:5:11: cannot use a (variable of type int) as T value in variable declaration"}},
		{"nil without a type", "var v = nil", []string{"a.vare:3:9: use of untyped nil in variable declaration"}},
		{"nil for an integer", "var v int = nil", []string{"a.vare:3:13: cannot use nil as int value in variable declaration"}},
		{"nil for a pointer, a slice, a function and an interface is fine", "var a *int = nil\nvar b []int = nil\nvar c func() = nil\nvar d any = nil\nvar e error = nil\nvar f place = nil", nil},
		{"a type as a value", "var v = int", []string{"a.vare:3:9: int (type) is not an expression"}},
		{"too many values", "var a, b = 1, 2, 3", []string{"a.vare:3:18: extra init expr 3"}},
		{"too few values", "var a, b, c = 1, 2", []string{"a.vare:3:11: missing init expr for c"}},
		{"a comparison for a number", "var v int = 1 < 2", []string{"a.vare:3:13: cannot use 1 < 2 (untyped bool constant true) as int value in variable declaration"}},
		{"strings added at run time", "var a = \"a\"\nvar b = a + \"b\"", []string{"a.vare:4:11: cannot add strings at run time (use strings.Concat)"}},
		{"division of a variable by zero", "var a = 1\nvar b = a / 0", []string{"a.vare:4:13: invalid operation: division by zero"}},
		{"division of a float variable by zero is fine", "var a = 1.5\nvar b = a / 0", nil},
		{"a constant shifted by a variable takes the type of the place", "var n uint = 3\nvar a int64 = 1 << n\nvar b = 1 << n\nvar c uint8 = 1 << n", nil},
		{"a constant shifted by a variable into a float", "var n uint = 3\nvar a float64 = 1 << n", []string{"a.vare:4:17: invalid operation: shifted operand 1 (type float64) must be integer"}},
		{"a shift by a float variable", "var n = 1.5\nvar a = 1 << n", []string{"a.vare:4:14: invalid operation: shift count n (variable of type float64) must be integer"}},

		// Types.
		{"array length that is not a constant", "var n = 3\nvar a [n]int", []string{"a.vare:4:8: invalid array length n"}},
		{"array length that is undefined", "var a [n]int", []string{"a.vare:3:8: undefined array length n or missing type constraint"}},
		{"negative array length", "var a [-1]int", []string{"a.vare:3:8: invalid array length -1 (untyped int constant)"}},
		{"array length with a fraction", "var a [1.5]int", []string{"a.vare:3:8: array length 1.5 (untyped float constant) must be integer"}},
		{"array length that is a string", `var a ["n"]int`, []string{`a.vare:3:8: array length "n" (untyped string constant) must be integer`}},
		{"array length that is a float without a fraction is fine", "var a [2.0]int\nvar b [1e3]int", nil},
		{"array length too large", "var a [1 << 70]int", []string{"a.vare:3:8: invalid array length 1 << 70 (untyped int constant 1180591620717411303424)"}},
		{"array without a length outside a literal", "var a [...]int", []string{"a.vare:3:8: invalid use of [...] array (outside a composite literal)"}},
		{"map key that cannot be compared", "var m map[[]int]string", []string{"a.vare:3:11: invalid map key type []int"}},
		{"map key struct with a slice", "type K struct { s []int }\nvar m map[K]string", []string{"a.vare:4:11: invalid map key type K"}},
		{"map key that is a function", "var m map[func()]int", []string{"a.vare:3:11: invalid map key type func()"}},
		{"map keys that can be compared are fine", "type K struct { a int; b string; p *K }\nvar m map[K]map[[2]K]any\nvar o map[any]int", nil},
		{"map key that is an error", "var n map[error]int", []string{"a.vare:3:11: invalid map key type error"}},
		{"field declared twice", "type T struct { a int; b string; a bool }", []string{"a.vare:3:34: a redeclared (the other declaration is at a.vare:3:17)"}},
		{"method declared twice", "type I interface { M(); N(); M() int }", []string{"a.vare:3:30: duplicate method M"}},
		{"a constraint as the type of a variable", "type I interface { int }\nvar v I", []string{"a.vare:4:7: cannot use type I outside a type constraint: the interface has a list of types"}},
		{"embedding an interface is fine", "type A interface { M() }\ntype B interface { A; N() }", nil},
		{"packed on something that is no struct", "//vare:packed\ntype T int", []string{"a.vare:4:6: //vare:packed is for a struct type"}},
		{"constant of a struct type", "type T struct{}\nconst c T = 0", []string{"a.vare:4:9: invalid constant type T"}},

		// Functions.
		{"parameter declared twice", "func f(a int, a string) {}", []string{"a.vare:3:15: a redeclared in the parameters of this function"}},
		{"result with the name of a parameter", "func f(a int) (a string) { return \"\" }", []string{"a.vare:3:16: a redeclared in the results of this function"}},
		{"variadic parameter that is not the last", "func f(a ...int, b string) {}", []string{"a.vare:3:10: can only use ... with the last parameter of a function"}},
		{"variadic result", "func f() (a ...int) { return }", []string{"a.vare:3:13: can only use ... with the last parameter of a function"}},
		{"default value before a parameter without one", "func f(a int = 1, b string) {}", []string{"a.vare:3:19: a parameter without a default value follows one with a default value"}},
		{"default value with a variadic parameter", "func f(a int = 1, b ...string) {}", []string{"a.vare:3:7: a function with a ... parameter has no default values"}},
		{"tag listed twice", "func f(n int) cant A, B, A { if n > 0 { fail A(\"a\") }; fail B(\"b\") }", []string{"a.vare:3:26: A is listed twice after cant"}},
		{"tag never used", "func f(n int) cant A, B { fail B(\"b\") }", []string{"a.vare:3:20: tag A is declared and never used"}},
		{"outcome listed twice", "func f() grows A, A { grow A() }", []string{"a.vare:3:19: A is listed twice after grows"}},
		{"undefined parameter type", "func f(a T) {}", []string{"a.vare:3:10: undefined: T"}},

		{"init functions", "func init() {}\nfunc init() {}", nil},
		{"init with a parameter", "func init(n int) {}", []string{"a.vare:3:6: func init must have no arguments and no return values"}},
		{"init is called", "func init() {}\nfunc f() { init() }", []string{"a.vare:4:12: undefined: init"}},
		{"init variable", "var init int", []string{"a.vare:3:5: cannot declare init - must be func"}},

		// What comes in later steps.
		{"import", "import \"fmt\"", []string{"a.vare:3:8: package fmt not found"}},
		{"generic type", "type S[T any] struct{}\nvar v S", []string{"a.vare:4:7: cannot use the generic type S without its type arguments: S[...]"}},
		{"generic function", "func f[T any](x T) T { return x }\nvar v = f(nil)", []string{"a.vare:4:14: in call to f, cannot infer T (write the type arguments: f[...](...))"}},
		{"type list", "type C float64\ntype N interface { ~int | ~C }", []string{"a.vare:4:28: invalid use of ~ (the underlying type of C is float64)"}},
		{"branch", "func f(name string) { branch(\"a\"); branch(name) }", nil},
		{"branch in a loop", "func f(names []string) { for _, n := range names { branch(n) } }", []string{"a.vare:3:52: branch in a loop: move the loop body into a function"}},
		{"branch as a value", "func f() { x := branch(\"a\"); _ = x }", []string{"a.vare:3:17: branch is a statement of its own: it names the step of its function from there on (SPEC §8.3)"}},
		{"here", "func f() { p := here(); free(p) }", nil},
		{"here with a second value", "func f() bool { p, ok := here(); free(p); return ok }", nil},
		{"here with a second value that is no bool", "func f() { var p place; var n int; p, n = here(); free(p); _ = n }", []string{"a.vare:3:43: cannot use here() (untyped bool value) as int value in assignment"}},
		{"fail", "func g() cant Bad { fail Bad(\"bad\") }", nil},
		{"fail of an error", "func g() cant Bad { fail Bad(\"bad\") }\nfunc h() cant { e := g(); fail e }", nil},
		{"an assertion to error looks at the error", "func g(v any) string { err, ok := v.(error); var e = v.(error); if ok { return err.Message }; return e.Message }", nil},
		{"the error of an assertion is kept", "func g(v any) cant { err, _ := v.(error); fail err }", []string{"a.vare:3:48: cannot pass on err: the variable of a type assertion is lent: the interface still holds the error (use err.Clone())"}},
		{"fail of an assertion", "func g(v any) cant { fail v.(error) }", []string{"a.vare:3:27: cannot pass on v.(error): the interface still holds the error (use v.(error).Clone())"}},
		{"return of an assertion", "func g(v any) error { return v.(error) }", []string{"a.vare:3:30: cannot return v.(error): the interface still holds the error (use v.(error).Clone())"}},
		{"an assertion is stored", "var last error\nfunc g(v any) { last = v.(error); var e error; e, _ = v.(error); _ = e }", []string{"a.vare:4:24: cannot store v.(error): the interface still holds the error (use v.(error).Clone())", "a.vare:4:55: cannot store v.(error): the interface still holds the error (use v.(error).Clone())"}},
		{"a variable of the package with an assertion", "var v any\nvar e = v.(error)", []string{"a.vare:4:9: cannot store v.(error): the interface still holds the error (use v.(error).Clone())"}},
		{"free of the error of an assertion", "func g(v any) { free(v.(error)); err := v.(error); free(err) }", []string{"a.vare:3:57: cannot free err: the variable of a type assertion is lent: the interface still holds the error (SPEC §9.6)"}},
		{"fail of an error that is lent", "func g(e error) cant { fail e }", []string{"a.vare:3:29: cannot pass on e: a parameter is lent: the caller still holds the error (use e.Clone())"}},
		{"grow", "func g() grows Done { grow Done() }", nil},
		{"grow of a tag of another list", "func g() cant Bad grows Done { grow Bad(); grow Done(); fail Bad(\"bad\") }", []string{"a.vare:3:37: grow: Bad is in the cant list of g: grow adds an outcome, a tag of the grows list"}},
		{"grow without a grows list", "func g() { grow Done() }", []string{"a.vare:3:17: grow: Done is not in a grows list: the function that grows an outcome declares it, func f() grows Done (SPEC §10.1)"}},
		{"an outcome that never grows", "func g() grows Done {}", []string{"a.vare:3:16: tag Done is declared and never used"}},
		{"resume", "func g(p place) { resume p {} }", nil},
		{"resume of what is no place", "func g(p int) { resume p {} }", []string{"a.vare:3:24: resume needs a place, what here() returns; found p (variable of type int)"}},
		{"the token without the package cancel", "func f() { _ = context.cancel }", []string{"a.vare:3:16: context.cancel needs the package cancel of the standard library, which this package is checked without"}},
		{"the fate without the package destiny", "func f() { _ = context.fate }", []string{"a.vare:3:16: context.fate needs the package destiny of the standard library, which this package is checked without"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, "package p\n\n"+tt.src+"\n")
			if !sameLines(diags, tt.want) {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

// covers: VR-2130
func TestPackageClause(t *testing.T) {
	_, diags := checkSource(t, "package p\nvar a = 1\n", "package q\nvar b = a\n")
	want := []string{"b.vare:1:9: package q; expected package p"}
	if !sameLines(diags, want) {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(want, "\n"))
	}
	res := mustCheck(t, "package main\n")
	if res.Pkg.Name() != "main" || res.Pkg.Path() != "main" || res.Pkg.Scope().Len() != 0 {
		t.Errorf("package %s (%s) with %d names", res.Pkg.Name(), res.Pkg.Path(), res.Pkg.Scope().Len())
	}
}

// TestInfo checks what the checker records about a tree.
func TestInfo(t *testing.T) {
	const src = `package p

type Celsius float64

const limit = 10
const typed int8 = limit + 1

var boiling Celsius = 100
var grid [limit]int
var n uint = 3
var shifted int64 = 1 << n
var cmp = boiling > 99.5
var sum = typed + 2
var any2 any = 'x'
`
	res := mustCheck(t, src)
	info := res.Info

	// Every identifier that declares something is in Defs; every one that
	// uses something is in Uses.
	var defs, uses []string
	for id, obj := range info.Defs {
		if obj == nil {
			defs = append(defs, id.Name+":package")
			continue
		}
		defs = append(defs, id.Name+":"+obj.String())
	}
	for id, obj := range info.Uses {
		uses = append(uses, id.Name+":"+obj.String())
	}
	sort.Strings(defs)
	sort.Strings(uses)
	wantDefs := "Celsius:type Celsius any2:variable any2 boiling:variable boiling cmp:variable cmp grid:variable grid limit:constant limit n:variable n p:package shifted:variable shifted sum:variable sum typed:constant typed"
	if got := strings.Join(defs, " "); got != wantDefs {
		t.Errorf("Defs:\n%s\nwant:\n%s", got, wantDefs)
	}
	wantUses := "Celsius:type Celsius any:type any boiling:variable boiling float64:type float64 int64:type int64 int8:type int8 int:type int limit:constant limit limit:constant limit n:variable n typed:constant typed uint:type uint"
	if got := strings.Join(uses, " "); got != wantUses {
		t.Errorf("Uses:\n%s\nwant:\n%s", got, wantUses)
	}

	// The type and the value of expressions, by their text.
	types := map[string]string{}
	for e, tv := range info.Types {
		s := ExprString(e) + " = " + tv.Type.String()
		switch {
		case tv.IsType():
			s += " (type)"
		case tv.IsConst():
			s += " (constant " + tv.Value.String() + ")"
		case tv.Addressable():
			s += " (variable)"
		case tv.IsValue():
			s += " (value)"
		}
		types[ExprString(e)+"@"+lineOf(t, src, e)] = s
	}
	wantTypes := []string{
		"10@5 = untyped int (constant 10)",
		"limit + 1@6 = int8 (constant 11)",
		// The operands of a constant expression are not in the program:
		// they keep the types they have as constants.
		"limit@6 = untyped int (constant 10)",
		"1@6 = untyped int (constant 1)",
		"100@8 = p.Celsius (constant 100)",
		"limit@9 = untyped int (constant 10)",
		"[limit]int@9 = [10]int (type)",
		"3@10 = uint (constant 3)",
		"1 << n@11 = int64 (value)",
		"1@11 = int64 (constant 1)",
		"n@11 = uint (variable)",
		"boiling > 99.5@12 = bool (value)",
		"boiling@12 = p.Celsius (variable)",
		"99.5@12 = p.Celsius (constant 99.5)",
		"typed + 2@13 = int8 (constant 13)",
		"typed@13 = int8 (constant 11)",
		"2@13 = int8 (constant 2)",
		"'x'@14 = rune (constant 120)",
		"Celsius@8 = p.Celsius (type)",
		"int8@6 = int8 (type)",
	}
	for _, want := range wantTypes {
		key, rest, _ := strings.Cut(want, " = ")
		expr, _, _ := strings.Cut(key, "@")
		if got := types[key]; got != expr+" = "+rest {
			t.Errorf("Types[%s] is %q, want %q", key, got, expr+" = "+rest)
		}
	}

	if info.TypeOf(nil) != nil {
		t.Error("TypeOf(nil) is not nil")
	}
	for id, obj := range info.Defs {
		if obj != nil && info.ObjectOf(id) != obj {
			t.Errorf("ObjectOf(%s) is not its definition", id.Name)
		}
		if obj != nil && info.TypeOf(id) != obj.Type() {
			t.Errorf("TypeOf(%s) is not the type of its object", id.Name)
		}
	}
	if len(info.Scopes) != 1 {
		t.Errorf("%d scopes, want the scope of the file", len(info.Scopes))
	}
	for node, scope := range info.Scopes {
		if _, ok := node.(*ast.File); !ok || scope.Parent() != res.Pkg.Scope() {
			t.Errorf("the scope of %T is inside %v", node, scope.Parent())
		}
	}
}

// lineOf returns the line of the expression e of the one file whose text
// is src, as a decimal number. The file is the first of its set, so a
// position is an offset plus one.
func lineOf(t *testing.T, src string, e ast.Node) string {
	t.Helper()
	offset := int(e.Pos()) - 1
	if offset < 0 || offset > len(src) {
		t.Fatalf("position %d is outside the source", e.Pos())
	}
	return strconv.Itoa(1 + strings.Count(src[:offset], "\n"))
}

// TestIsResult asks that a result of a function, named or not, is a
// parameter that is marked as a result, and that a parameter and a
// receiver are not.
func TestIsResult(t *testing.T) {
	res := mustCheck(t, `package p

type T map[int]int

func (recv T) method(param int, rest ...int) (named, other T) {
	func(inner int) (within T) { return within }(param)
	return
}

func unnamed(only int) (int, bool) { return only, true }
`)
	want := map[string]bool{
		"recv": false, "param": false, "rest": false, "named": true, "other": true,
		"inner": false, "within": true, "only": false,
	}
	seen := 0
	for _, obj := range res.Info.Defs {
		v, ok := obj.(*Var)
		if !ok || v.IsField() {
			continue
		}
		result, ok := want[v.Name()]
		if !ok {
			continue
		}
		seen++
		if !v.IsParam() || v.IsResult() != result {
			t.Errorf("%s: IsParam %t and IsResult %t, want true and %t", v.Name(), v.IsParam(), v.IsResult(), result)
		}
	}
	if seen != len(want) {
		t.Errorf("%d of %d variables found", seen, len(want))
	}
	sig := lookup(t, res, "unnamed").(*Func).Signature()
	for i := range sig.Results().Len() {
		if !sig.Results().At(i).IsResult() {
			t.Errorf("result %d of unnamed is not marked as a result", i)
		}
	}
	if sig.Params().At(0).IsResult() {
		t.Error("the parameter of unnamed is marked as a result")
	}
}
