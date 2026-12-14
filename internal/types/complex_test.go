package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// complexPrelude declares the variables that the expressions of the tests
// of complex numbers use.
const complexPrelude = `package p

type Cx complex128
type Cx64 complex64
type F float64
type Flag bool

const N = 10
const C complex128 = 1 + 2i
const C64 complex64 = 3 - 1i
const K int8 = 100

var (
	z, w  complex128
	z64   complex64
	cx    Cx
	f     float64
	f32   float32
	ff    F
	i     int
	u     uint
	p     *complex128
	b     bool
	fl    Flag
)
`

// TestComplexExpressions checks the type of expressions with complex
// numbers, and the value of those that are constants (SPEC §24.5).
func TestComplexExpressions(t *testing.T) {
	tests := []struct {
		expr string
		typ  string
		val  string // the value of a constant, or ""
	}{
		// Literals: an integer or a floating-point literal and an i. A
		// leading zero without a prefix makes the digits decimal.
		{"1i", "untyped complex", "(0 + 1i)"},
		{"0i", "untyped complex", "(0 + 0i)"},
		{"2.5i", "untyped complex", "(0 + 2.5i)"},
		{".5i", "untyped complex", "(0 + 0.5i)"},
		{"1e3i", "untyped complex", "(0 + 1000i)"},
		{"1E-2i", "untyped complex", "(0 + 0.01i)"},
		{"0x1p-2i", "untyped complex", "(0 + 0.25i)"},
		{"0X1.8p1i", "untyped complex", "(0 + 3i)"},
		{"0b101i", "untyped complex", "(0 + 5i)"},
		{"0B11i", "untyped complex", "(0 + 3i)"},
		{"0o17i", "untyped complex", "(0 + 15i)"},
		{"0x1Fi", "untyped complex", "(0 + 31i)"},
		{"0123i", "untyped complex", "(0 + 123i)"},
		{"089i", "untyped complex", "(0 + 89i)"},
		{"0089.5i", "untyped complex", "(0 + 89.5i)"},
		{"1_000i", "untyped complex", "(0 + 1000i)"},
		{"0x_1i", "untyped complex", "(0 + 1i)"},
		{"(2i)", "untyped complex", "(0 + 2i)"},

		// Arithmetic on constants is exact.
		{"1 + 2i", "untyped complex", "(1 + 2i)"},
		{"1 - 2i", "untyped complex", "(1 + -2i)"},
		{"-2i", "untyped complex", "(0 + -2i)"},
		{"+2i", "untyped complex", "(0 + 2i)"},
		{"1i * 1i", "untyped complex", "(-1 + 0i)"},
		{"(1 + 2i) * (3 - 1i)", "untyped complex", "(5 + 5i)"},
		{"(1 + 2i) / (3 - 1i)", "untyped complex", "(0.1 + 0.7i)"},
		{"(1 + 2i) / 2", "untyped complex", "(0.5 + 1i)"},
		{"1 / 1i", "untyped complex", "(0 + -1i)"},
		{"2 * 1i", "untyped complex", "(0 + 2i)"},
		{"2.5 + 'a'", "untyped float", "99.5"},
		{"'a' + 1i", "untyped complex", "(97 + 1i)"},
		{"1.5 + 0i", "untyped complex", "(1.5 + 0i)"},
		{"N + 1i", "untyped complex", "(10 + 1i)"},
		{"C + 1", "complex128", "(2 + 2i)"},
		{"C * C", "complex128", "(-3 + 4i)"},
		{"C / C", "complex128", "(1 + 0i)"},
		{"C - C", "complex128", "(0 + 0i)"},
		{"-C", "complex128", "(-1 + -2i)"},
		{"C64 * 2", "complex64", "(6 + -2i)"},
		{"C64 + 1i", "complex64", "(3 + 0i)"},
		{"complex64(1i) * complex64(1i)", "complex64", "(-1 + 0i)"},
		{"1i == 1i", "untyped bool", "true"},
		{"1i == 2i", "untyped bool", "false"},
		{"1 + 2i != 1 + 2i", "untyped bool", "false"},
		{"1 + 0i == 1", "untyped bool", "true"},
		{"C == 1 + 2i", "untyped bool", "true"},

		// The builtins on constants.
		{"complex(1, 2)", "untyped complex", "(1 + 2i)"},
		{"complex(1.5, -2)", "untyped complex", "(1.5 + -2i)"},
		{"complex('a', 0)", "untyped complex", "(97 + 0i)"},
		{"complex(0i, 1)", "untyped complex", "(0 + 1i)"},
		{"complex(0, 0i)", "untyped complex", "(0 + 0i)"},
		{"complex(float32(1), 2)", "complex64", "(1 + 2i)"},
		{"complex(1, float64(2.5))", "complex128", "(1 + 2.5i)"},
		{"real(1 + 2i)", "untyped float", "1"},
		{"imag(1 + 2i)", "untyped float", "2"},
		{"real(3)", "untyped float", "3"},
		{"imag(3)", "untyped float", "0"},
		{"real(2.5)", "untyped float", "2.5"},
		{"imag('a')", "untyped float", "0"},
		{"real('a')", "untyped float", "97"},
		{"real(C)", "float64", "1"},
		{"imag(C)", "float64", "2"},
		{"real(C64)", "float32", "3"},
		{"imag(C64)", "float32", "-1"},
		{"real(complex(1, 2))", "untyped float", "1"},
		{"imag(complex(1, 2) * 1i)", "untyped float", "1"},
		{"real(1.2 + 3i)", "untyped float", "1.2"},
		{"imag(0i)", "untyped float", "0"},

		// A constant complex number is rounded to the type that it gets.
		{"complex128(1 + 2i)", "complex128", "(1 + 2i)"},
		{"complex64(0.1 + 0.2i)", "complex64", "(0.1 + 0.2i)"},
		{"float64(real(complex64(0.1))) == 0.1", "untyped bool", "false"},
		{"real(complex64(0.1)) == float32(0.1)", "untyped bool", "true"},
		{"float64(real(complex128(0.1))) == 0.1", "untyped bool", "true"},
		{"Cx(1 + 2i)", "p.Cx", "(1 + 2i)"},
		{"Cx(C64)", "p.Cx", "(3 + -1i)"},
		{"complex128(C64) * 2", "complex128", "(6 + -2i)"},
		{"complex64(1e38) * 1", "complex64", "(1e+38 + 0i)"},

		// A complex constant fits a real type when its imaginary part is
		// zero (Go's rule), and then it is that number.
		{"float64(1 + 0i)", "float64", "1"},
		{"float32(2.5 + 0i)", "float32", "2.5"},
		{"int(3 + 0i)", "int", "3"},
		{"int8(1i * 1i * -100)", "int8", "100"},
		{"float64(complex(1, 0))", "float64", "1"},
		{"float64(C - 2i)", "float64", "1"},
		{"F(1 + 0i)", "p.F", "1"},
		{"f + (1 + 0i)", "float64", ""},
		{"i + 0i", "int", ""},

		// Mixed with variables: the other operand decides the type.
		{"z + w", "complex128", ""},
		{"z - w", "complex128", ""},
		{"z * w", "complex128", ""},
		{"z / w", "complex128", ""},
		{"z * 2", "complex128", ""},
		{"2 * z", "complex128", ""},
		{"z * 2i", "complex128", ""},
		{"z / 2.5", "complex128", ""},
		{"z + 'a'", "complex128", ""},
		{"z + C", "complex128", ""},
		{"z - 1i", "complex128", ""},
		{"-z", "complex128", ""},
		{"+z", "complex128", ""},
		{"z64 * 2i", "complex64", ""},
		{"z64 + C64", "complex64", ""},
		{"cx * 2", "p.Cx", ""},
		{"cx + cx", "p.Cx", ""},
		{"cx * (1 + 2i)", "p.Cx", ""},
		{"z / 0", "complex128", ""},
		{"z / 0i", "complex128", ""},
		{"z / (0 + 0i)", "complex128", ""},

		// Comparisons.
		{"z == w", "bool", ""},
		{"z != w", "bool", ""},
		{"z == 1", "bool", ""},
		{"z != 1i", "bool", ""},
		{"z64 == 0", "bool", ""},
		{"cx == cx", "bool", ""},
		{"fl || z == w", "p.Flag", ""},

		// The builtins on variables.
		{"complex(f, f)", "complex128", ""},
		{"complex(f32, f32)", "complex64", ""},
		{"complex(f, 2)", "complex128", ""},
		{"complex(2, f)", "complex128", ""},
		{"complex(1, f32)", "complex64", ""},
		{"complex(f32, 'a')", "complex64", ""},
		{"complex(ff, ff)", "complex128", ""},
		{"complex(real(z), imag(z))", "complex128", ""},
		{"complex(real(z64), imag(z64))", "complex64", ""},
		{"real(z)", "float64", ""},
		{"imag(z)", "float64", ""},
		{"real(z64)", "float32", ""},
		{"imag(z64)", "float32", ""},
		{"real(cx)", "float64", ""},
		{"imag(cx)", "float64", ""},
		{"real(Cx64(z64))", "float32", ""},
		{"real(z) * 2", "float64", ""},
		{"complex(real(z) * 2, imag(w) + 1) * z", "complex128", ""},
		{"real(*p)", "float64", ""},

		// Conversions between the two complex types, and between a type
		// and one that is made of it.
		{"complex64(z)", "complex64", ""},
		{"complex128(z64)", "complex128", ""},
		{"complex128(z)", "complex128", ""},
		{"Cx(z)", "p.Cx", ""},
		{"complex128(cx)", "complex128", ""},
		{"Cx64(z64)", "p.Cx64", ""},
		{"Cx64(z)", "p.Cx64", ""},
		{"complex64(cx)", "complex64", ""},
		{"complex128(2)", "complex128", "(2 + 0i)"},
		{"complex64(2.5)", "complex64", "(2.5 + 0i)"},
		{"complex128('a')", "complex128", "(97 + 0i)"},
		{"complex128(K)", "complex128", "(100 + 0i)"},
		{"any(1i)", "any", ""},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res := mustCheck(t, complexPrelude+"var result = "+tt.expr+"\n")
			v := lookup(t, res, "result").(*Var)
			// A variable takes the default type of a constant without one.
			want := tt.typ
			if strings.HasPrefix(want, "untyped ") {
				want = Default(Typ[untypedKinds[want]]).String()
			}
			if got := v.Type().String(); got != want {
				t.Errorf("type = %s, want %s", got, want)
			}
			init := res.Info.InitOrder[len(res.Info.InitOrder)-1]
			if len(init.Lhs) != 1 || init.Lhs[0] != v {
				t.Fatalf("the last initializer is not the one of result")
			}
			tv, ok := res.Info.Types[init.Rhs]
			if !ok {
				t.Fatalf("no type recorded for %s", ExprString(init.Rhs))
			}
			if got := tv.Type.String(); got != want {
				t.Errorf("recorded type = %s, want %s", got, want)
			}
			val := ""
			if tv.IsConst() {
				val = tv.Value.String()
			}
			if val != tt.val {
				t.Errorf("value = %q, want %q", val, tt.val)
			}
		})
	}
}

// untypedKinds maps the name of an untyped type to its kind.
var untypedKinds = map[string]BasicKind{
	"untyped bool":    UntypedBool,
	"untyped int":     UntypedInt,
	"untyped float":   UntypedFloat,
	"untyped complex": UntypedComplex,
}

// TestComplexUntypedExpressions checks the type that an untyped constant
// has in the end, and the one that the expression has before it has a
// place (a constant declaration keeps it).
func TestComplexUntypedExpressions(t *testing.T) {
	tests := []struct {
		decl string // what follows "const c"
		typ  string
		val  string
	}{
		{"= 1i", "untyped complex", "(0 + 1i)"},
		{"= 2.5i + 1", "untyped complex", "(1 + 2.5i)"},
		{"= 'a' * 1i", "untyped complex", "(0 + 97i)"},
		{"= 1i * 1i", "untyped complex", "(-1 + 0i)"},
		{"= -1i", "untyped complex", "(0 + -1i)"},
		{"= real(1 + 2i) + 0.5", "untyped float", "1.5"},
		{"= imag(1 + 2i) * 3", "untyped float", "6"},
		{"= complex(1, 2) * 1i", "untyped complex", "(-2 + 1i)"},
		{"= 1i == 1i", "untyped bool", "true"},
		{"= (1 + 0i) << 3", "untyped int", "8"},
		{"= 2.0 + 0i + 'a'", "untyped complex", "(99 + 0i)"},
		{"complex128 = 1i", "complex128", "(0 + 1i)"},
		{"complex64 = 1 + 2i", "complex64", "(1 + 2i)"},
		{"complex128 = 1", "complex128", "(1 + 0i)"},
		{"complex128 = 2.5", "complex128", "(2.5 + 0i)"},
		{"complex128 = 'a'", "complex128", "(97 + 0i)"},
		{"complex64 = complex(1, 2)", "complex64", "(1 + 2i)"},
		{"complex128 = real(1i) + 3", "complex128", "(3 + 0i)"},
		{"Cx = 1i", "p.Cx", "(0 + 1i)"},
		{"float64 = 1 + 0i", "float64", "1"},
		{"float64 = real(1 + 2i)", "float64", "1"},
		{"float32 = imag(1 + 2.5i)", "float32", "2.5"},
		{"int = 2 + 0i", "int", "2"},
		{"int = complex(3, 0)", "int", "3"},
		{"byte = imag(1 + 200i)", "byte", "200"},
		{"complex128 = imag(1 + 2i)", "complex128", "(2 + 0i)"},
		{"= complex128(1i)", "complex128", "(0 + 1i)"},
		{"= complex128(1i) * 1i", "complex128", "(-1 + 0i)"},
		{"= real(complex128(1.5))", "float64", "1.5"},
		{"= imag(complex64(2.5i))", "float32", "2.5"},
		{"= unsafe.Sizeof(complex64(0))", "uintptr", "8"},
		{"= unsafe.Sizeof(complex128(0))", "uintptr", "16"},
		{"= unsafe.Alignof(complex64(0))", "uintptr", "4"},
		{"= unsafe.Alignof(complex128(0))", "uintptr", "8"},
		{"= unsafe.Sizeof(S{})", "uintptr", "32"},
		{"= unsafe.Offsetof(S{}.z)", "uintptr", "8"},
		{"= unsafe.Sizeof(T{})", "uintptr", "12"},
		{"= unsafe.Offsetof(T{}.z)", "uintptr", "4"},
	}
	for _, tt := range tests {
		t.Run(tt.decl, func(t *testing.T) {
			res := mustCheck(t, `package p

import "unsafe"

type Cx complex128
type S struct {
	a int8
	z complex128
	b int8
}
type T struct {
	a int8
	z complex64
}
var _ = unsafe.Pointer(nil)
const c `+tt.decl+"\n")
			c := lookup(t, res, "c").(*Const)
			if got := c.Type().String(); got != tt.typ {
				t.Errorf("type = %s, want %s", got, tt.typ)
			}
			if got := c.Val().String(); got != tt.val {
				t.Errorf("value = %s, want %s", got, tt.val)
			}
		})
	}
}

// TestComplexDefaults checks the type that a variable gets from an untyped
// complex constant, and the types of the pieces of an expression.
func TestComplexDefaults(t *testing.T) {
	tests := []struct {
		expr string
		want map[string]string // operand, as written -> its type
	}{
		{"1i", map[string]string{"1i": "complex128"}},
		{"2 + 1i", map[string]string{"2": "untyped complex", "1i": "untyped complex", "2 + 1i": "complex128"}},
		{"z * 2", map[string]string{"z": "complex128", "2": "complex128", "z * 2": "complex128"}},
		{"z64 + 2i", map[string]string{"2i": "complex64"}},
		{"z + 'a'", map[string]string{"'a'": "complex128"}},
		{"complex(f32, 1)", map[string]string{"f32": "float32", "1": "float32", "complex(f32, 1)": "complex64"}},
		{"complex(1, f)", map[string]string{"1": "float64", "f": "float64", "complex(1, f)": "complex128"}},
		{"real(z64)", map[string]string{"z64": "complex64", "real(z64)": "float32"}},
		{"real(1 + 2i)", map[string]string{"1 + 2i": "untyped complex", "real(1 + 2i)": "float64"}},
		{"any(1i)", map[string]string{"1i": "complex128", "any(1i)": "any"}},
		{"any(1 + 2i)", map[string]string{"1 + 2i": "complex128"}},
		{"z == 1", map[string]string{"1": "complex128", "z == 1": "bool"}},
		{"1i == 1i", map[string]string{"1i == 1i": "bool"}},
		{"complex64(1.5)", map[string]string{"1.5": "complex64", "complex64(1.5)": "complex64"}},
		{"complex128(z64) * 2", map[string]string{"2": "complex128"}},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res := mustCheck(t, complexPrelude+"var result = "+tt.expr+"\n")
			init := res.Info.InitOrder[len(res.Info.InitOrder)-1]
			got := map[string]string{}
			ast.Inspect(init.Rhs, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					if tv, ok := res.Info.Types[e]; ok {
						got[ExprString(e)] = tv.Type.String()
					}
				}
				return true
			})
			for operand, typ := range tt.want {
				if got[operand] != typ {
					t.Errorf("%s has the type %q, want %q", operand, got[operand], typ)
				}
			}
		})
	}
}

// TestComplexTypeStrings checks how the types and the values of complex
// numbers are written in a message.
func TestComplexTypeStrings(t *testing.T) {
	if got := Typ[Complex64].String(); got != "complex64" {
		t.Errorf("complex64 is written %q", got)
	}
	if got := Typ[Complex128].String(); got != "complex128" {
		t.Errorf("complex128 is written %q", got)
	}
	if got := Typ[UntypedComplex].String(); got != "untyped complex" {
		t.Errorf("an untyped complex number is written %q", got)
	}
	if Default(Typ[UntypedComplex]) != Typ[Complex128] {
		t.Errorf("the default type of an untyped complex number is %s", Default(Typ[UntypedComplex]))
	}
	for kind, want := range map[BasicKind]struct{ size, align int64 }{
		Complex64:      {8, 4},
		Complex128:     {16, 8},
		UntypedComplex: {16, 8},
	} {
		if got := Sizeof(Typ[kind]); got != want.size {
			t.Errorf("Sizeof(%s) = %d, want %d", Typ[kind], got, want.size)
		}
		if got := Alignof(Typ[kind]); got != want.align {
			t.Errorf("Alignof(%s) = %d, want %d", Typ[kind], got, want.align)
		}
	}
	for _, kind := range []BasicKind{Complex64, Complex128, UntypedComplex} {
		info := Typ[kind].Info()
		if info&IsComplex == 0 || info&IsNumeric == 0 || info&IsFloat != 0 || info&IsInteger != 0 || info&IsOrdered != 0 || info&IsConstType == 0 {
			t.Errorf("%s has the properties %b", Typ[kind], info)
		}
	}
	if Typ[UntypedComplex].Info()&IsUntyped == 0 || Typ[Complex64].Info()&IsUntyped != 0 {
		t.Errorf("only the untyped complex type is untyped")
	}
}

// TestComplexUniverse checks that the types and the functions are names of
// the universe, and that a program may use the names for its own things.
func TestComplexUniverse(t *testing.T) {
	for _, name := range []string{"complex64", "complex128"} {
		obj := Universe.Lookup(name)
		if obj == nil {
			t.Errorf("%s is not in the universe", name)
			continue
		}
		if _, ok := obj.(*TypeName); !ok {
			t.Errorf("%s is %T, want a type", name, obj)
		}
	}
	for _, name := range []string{"complex", "real", "imag"} {
		obj := Universe.Lookup(name)
		if _, ok := obj.(*Builtin); !ok {
			t.Errorf("%s is %T, want a built-in function", name, obj)
		}
	}
	// The three names are no keywords: a variable, a field and a function of
	// a program may have them.
	mustCheck(t, `package p

type Point struct{ real, imag float64 }

func complex(a, b int) int { return a + b }

func f() float64 {
	p := Point{real: 1, imag: 2}
	real := p.real
	return real + p.imag
}

var _ = complex(1, 2)
`)
}

// TestComplexMistakes checks the diagnostics of the checker for complex
// numbers.
func TestComplexMistakes(t *testing.T) {
	// Each test is the lines of a file after complexPrelude.
	tests := []struct {
		name string
		src  string
		want string // a part of the diagnostic
	}{
		// Order: complex numbers have none.
		{"order of two variables", "var _ = z < w", "invalid operation: z < w (operator < not defined on complex128: complex numbers have no order"},
		{"order with a constant", "var _ = z >= 1", "operator >= not defined on complex128"},
		{"order of two constants", "const _ = 1i < 2i", "operator < not defined on untyped complex"},
		{"order of a constant and a number", "const _ = 1 + 2i > 3", "operator > not defined on untyped complex"},
		{"order of complex64", "var _ = z64 <= z64", "operator <= not defined on complex64"},
		{"order of a named type", "var _ = cx > cx", "operator > not defined on Cx"},
		{"min", "var _ = min(z, w)", "invalid argument: z (variable of type complex128) cannot be ordered"},
		{"max of constants", "const _ = max(1i, 2i)", "cannot be ordered"},

		// Conversions to a float or an integer, and from one.
		{"complex to float", "var _ = float64(z)", "cannot convert z (variable of type complex128) to type float64: a complex number has no float value; use real(z) or imag(z)"},
		{"complex to float32", "var _ = float32(z64)", "cannot convert z64 (variable of type complex64) to type float32"},
		{"complex to int", "var _ = int(z)", "cannot convert z (variable of type complex128) to type int"},
		{"complex to a named float", "var _ = F(z)", "cannot convert z (variable of type complex128) to type F"},
		{"float to complex", "var _ = complex128(f)", "cannot convert f (variable of type float64) to type complex128: use complex(f, 0)"},
		{"float32 to complex64", "var _ = complex64(f32)", "cannot convert f32 (variable of type float32) to type complex64"},
		{"int to complex", "var _ = complex128(i)", "cannot convert i (variable of type int) to type complex128"},
		{"complex to string", "var _ = string(z)", "cannot convert z (variable of type complex128) to type string"},
		{"string to complex", `var _ = complex128("a")`, `cannot convert "a" (untyped string constant) to type complex128`},
		{"bool to complex", "var _ = complex128(true)", "cannot convert true (untyped bool constant) to type complex128"},
		{"complex constant with an imaginary part to float", "var _ = float64(1 + 2i)", "cannot convert 1 + 2i (untyped complex constant (1 + 2i)) to type float64"},
		{"typed complex constant to float", "var _ = float64(C)", "cannot convert C (constant (1 + 2i) of type complex128) to type float64"},
		{"complex constant to int", "var _ = int(2i)", "cannot convert 2i (untyped complex constant (0 + 2i)) to type int"},
		{"complex constant to uint8", "var _ = uint8(1 + 1i)", "cannot convert 1 + 1i (untyped complex constant (1 + 1i)) to type uint8"},
		{"float constant too large for complex64", "var _ = complex64(1e39)", "cannot convert 1e39 (untyped float constant 1e+39) to type complex64"},
		{"complex constant too large for complex64", "var _ = complex64(1e39i)", "cannot convert 1e39i (untyped complex constant (0 + 1e+39i)) to type complex64"},
		{"complex constant too large for float32", "var _ = float32(1e39 + 0i)", "cannot convert 1e39 + 0i (untyped complex constant (1e+39 + 0i)) to type float32"},
		{"complex to a pointer", "var _ = (*complex128)(z)", "cannot convert z (variable of type complex128) to type *complex128"},
		{"complex to an interface that has a method", "var _ interface{ M() } = z", "cannot use z (variable of type complex128) as interface{M()} value in variable declaration"},

		// Assignments and operands that do not fit.
		{"float variable for a complex", "var _ complex128 = f", "cannot use f (variable of type float64) as complex128 value in variable declaration"},
		{"complex variable for a float", "var _ float64 = z", "cannot use z (variable of type complex128) as float64 value in variable declaration"},
		{"complex128 for complex64", "var _ complex64 = z", "cannot use z (variable of type complex128) as complex64 value in variable declaration"},
		{"imaginary constant for a float", "var _ float64 = 2i", "cannot use 2i (untyped complex constant (0 + 2i)) as float64 value in variable declaration (truncated)"},
		{"complex constant for an int", "var _ int = 1 + 2i", "cannot use 1 + 2i (untyped complex constant (1 + 2i)) as int value in variable declaration (truncated)"},
		{"imaginary constant for a float32 constant", "const _ float32 = 1i", "(truncated)"},
		{"complex constant too large for complex64", "var _ complex64 = 1e39i", "cannot use 1e39i (untyped complex constant (0 + 1e+39i)) as complex64 value in variable declaration (overflows)"},
		{"string for a complex", `var _ complex128 = "a"`, `cannot use "a" (untyped string constant) as complex128 value in variable declaration`},
		{"float next to a complex", "var _ = z + f", "invalid operation: z + f (mismatched types complex128 and float64)"},
		{"complex64 next to complex128", "var _ = z + z64", "invalid operation: z + z64 (mismatched types complex128 and complex64)"},
		{"complex next to an int", "var _ = z * i", "invalid operation: z * i (mismatched types complex128 and int)"},
		{"named complex next to its type", "var _ = cx + z", "invalid operation: cx + z (mismatched types Cx and complex128)"},
		{"imaginary constant next to a float", "var _ = f * 2i", "2i (untyped complex constant (0 + 2i)) truncated to float64"},
		{"imaginary constant next to an int", "var _ = i + 1i", "1i (untyped complex constant (0 + 1i)) truncated to int"},
		{"complex constant too large next to a complex64", "var _ = z64 * 1e39i", "1e39i (untyped complex constant (0 + 1e+39i)) overflows complex64"},
		{"complex constant of another type", "const _ = C + C64", "invalid operation: C + C64 (mismatched types complex128 and complex64)"},

		// Operators that complex numbers do not have.
		{"remainder", "var _ = z % w", "invalid operation: operator % not defined on z (variable of type complex128)"},
		{"remainder of constants", "const _ = 1i % 1i", "operator % not defined on 1i (untyped complex constant (0 + 1i))"},
		{"and", "var _ = z & w", "operator & not defined on z (variable of type complex128)"},
		{"or", "var _ = z | w", "operator | not defined on z (variable of type complex128)"},
		{"xor", "var _ = z ^ w", "operator ^ not defined on z (variable of type complex128)"},
		{"and not", "var _ = z &^ w", "operator &^ not defined on z (variable of type complex128)"},
		{"complement", "var _ = ^z", "operator ^ not defined on z (variable of type complex128)"},
		{"complement of a constant", "const _ = ^1i", "operator ^ not defined on 1i (untyped complex constant (0 + 1i))"},
		{"not", "var _ = !z", "operator ! not defined on z (variable of type complex128)"},
		{"and of complex numbers", "var _ = z && z", "operator && not defined on z (variable of type complex128)"},
		{"shift of a complex", "var _ = z << 1", "invalid operation: shifted operand z (variable of type complex128) must be integer"},
		{"shift of a complex constant", "const _ = 1i << 1", "invalid operation: shifted operand 1i (untyped complex constant (0 + 1i)) must be integer"},
		{"shift of a complex constant by a variable", "var _ = 1i << u", "invalid operation: shifted operand 1i (untyped complex constant (0 + 1i)) must be integer"},
		{"shift by a complex", "var _ = i << z", "invalid operation: shift count z (variable of type complex128) must be integer"},
		{"shift by an imaginary constant", "var _ = i << 1i", "1i (untyped complex constant (0 + 1i)) truncated to uint"},
		{"index with a complex", "var _ = []int{1}[1i]", "1i (untyped complex constant (0 + 1i)) truncated to int"},
		{"index with a complex variable", "var _ = []int{1}[z]", "invalid argument: index z (variable of type complex128) must be integer"},
		{"array length of a complex", "var _ [1i]int", "array length 1i (untyped complex constant (0 + 1i)) must be integer"},
		{"len of a complex", "var _ = len(z)", "invalid argument: z (variable of type complex128) for built-in len"},
		{"incremented string", `var _ = z + "a"`, "mismatched types complex128 and untyped string"},

		// Division by zero of constants only.
		{"division by an imaginary zero", "const _ = 1i / 0i", "invalid operation: division by zero"},
		{"division by zero", "const _ = (1 + 2i) / 0", "invalid operation: division by zero"},
		{"division by a complex zero", "const _ = 1 / (0 + 0i)", "invalid operation: division by zero"},
		{"typed division by zero", "const _ = C / (C - C)", "invalid operation: division by zero"},
		{"division by a number whose square underflows", "const _ = C / complex(1e-400, 1e-400)", "invalid operation: division by zero"},
		{"division of a variable by a constant zero stays", "var _ = z / 0", ""},

		// Overflow of typed constants.
		{"sum overflows", "const _ = complex64(3e38i) + complex64(3e38i)", "constant (0 + 6e+38i) overflows complex64"},
		{"product overflows", "const _ = complex64(1e30) * complex64(1e30)", "constant (1e+60 + 0i) overflows complex64"},
		{"negation never overflows", "const _ = -complex64(3e38)", ""},

		// The builtins.
		{"complex with no argument", "var _ = complex()", "not enough arguments for complex (expected 2, found 0)"},
		{"complex with one argument", "var _ = complex(1)", "not enough arguments for complex (expected 2, found 1)"},
		{"complex with three arguments", "var _ = complex(1, 2, 3)", "too many arguments for complex (expected 2, found 3)"},
		{"complex of a bool", "var _ = complex(true, 0)", "invalid operation: complex(true, 0) (mismatched types untyped bool and untyped float)"},
		{"complex of an int variable", "var _ = complex(i, 0)", "invalid argument: arguments have type int, expected floating-point"},
		{"complex of two ints", "var _ = complex(i, i)", "invalid argument: arguments have type int, expected floating-point"},
		{"complex of a string", `var _ = complex("foo", 0)`, "invalid operation: complex(\"foo\", 0) (mismatched types untyped string and untyped float)"},
		{"complex of a complex", "var _ = complex(z64, 0)", "invalid argument: arguments have type complex64, expected floating-point"},
		{"complex of a second complex", "var _ = complex(0, z64)", "invalid argument: arguments have type complex64, expected floating-point"},
		{"complex of two sizes", "var _ = complex(f32, f)", "invalid operation: complex(f32, f) (mismatched types float32 and float64)"},
		{"complex of a float and a named float", "var _ = complex(f, ff)", "invalid operation: complex(f, ff) (mismatched types float64 and F)"},
		{"complex with a fraction for an int", "const _ int = complex(1.1, 0)", "cannot use complex(1.1, 0) (untyped complex constant (1.1 + 0i)) as int value in constant declaration (truncated)"},
		{"complex for a float32 constant", "const _ float32 = complex(1, 2)", "cannot use complex(1, 2) (untyped complex constant (1 + 2i)) as float32 value in constant declaration (truncated)"},
		{"complex64 for a complex128 variable", "var _ complex128 = complex(f32, f32)", "cannot use complex(f32, f32) (value of type complex64) as complex128 value in variable declaration"},
		{"complex128 for a complex64 variable", "var _ complex64 = complex(f, f)", "cannot use complex(f, f) (value of type complex128) as complex64 value in variable declaration"},
		{"complex with a shift of an untyped constant", "var _ = complex(1<<u, 0)", "invalid operation: shifted operand 1 (type float64) must be integer"},
		{"complex with an ellipsis", "var _ = complex([]float64{1}...)", "invalid use of ... with built-in complex"},
		{"complex that is no statement", "func g() { complex(1, 2) }", "complex(1, 2) (untyped complex constant (1 + 2i)) is not used"},
		{"complex of a call without a value", "var _ = complex(g())\nfunc g() {}", "g() (no value) used as value"},
		{"complex with one call of one value", "var _ = complex(h1())\nfunc h1() float64 { return 1 }", "not enough arguments for complex (expected 2, found 1)"},
		{"complex with one call of three values", "var _ = complex(h3())\nfunc h3() (float64, float64, float64) { return 1, 2, 3 }", "too many arguments for complex (expected 2, found 3)"},
		{"complex of the values of one call", "var _ = complex(h2())\nfunc h2() (float64, float64) { return 1, 2 }", ""},
		{"real of nothing", "var _ = real()", "not enough arguments for real (expected 1, found 0)"},
		{"imag of nothing", "var _ = imag()", "not enough arguments for imag (expected 1, found 0)"},
		{"real of two", "var _ = real(1, 2)", "too many arguments for real (expected 1, found 2)"},
		{"imag of two", "var _ = imag(1, 2)", "too many arguments for imag (expected 1, found 2)"},
		{"real of a float variable", "var _ = real(f)", "invalid argument: argument has type float64, expected complex type"},
		{"imag of an int", "var _ = imag(i)", "invalid argument: argument has type int, expected complex type"},
		{"real of a string", `var _ = real("foo")`, "invalid argument: argument has type untyped string, expected complex type"},
		{"imag of a bool constant", "var _ = imag(true)", "invalid argument: argument has type untyped bool, expected complex type"},
		{"real of a typed float constant", "var _ = real(float64(1))", "invalid argument: argument has type float64, expected complex type"},
		{"real of a shift", "var _ = real(1<<u)", "invalid operation: shifted operand 1 (type complex128) must be integer"},
		{"imag of a shift", "var _ = imag(1<<u)", "invalid operation: shifted operand 1 (type complex128) must be integer"},
		{"real of a slice", "var _ = real([]complex64{1}...)", "invalid use of ... with built-in real"},
		{"real is no statement", "func g() { real(z) }", "real(z) (value of type float64) is not used"},
		{"imag is no statement", "func g() { imag(z64) }", "imag(z64) (value of type float32) is not used"},
		{"imag of a float constant for a float32 result", "var _ complex128 = imag(z)", "cannot use imag(z) (value of type float64) as complex128 value in variable declaration"},
		{"real of complex64 for a float64", "var _ float64 = real(z64)", "cannot use real(z64) (value of type float32) as float64 value in variable declaration"},
		{"real of complex128 for a float32", "var _ float32 = real(z)", "cannot use real(z) (value of type float64) as float32 value in variable declaration"},
		{"imag used as a value", "var _ = imag", "imag (built-in) must be called"},
		{"complex used as a value", "var _ = complex", "complex (built-in) must be called"},
		{"real is no type", "var _ real", "real is not a type"},
		{"complex assigned to", "func g() { real(z) = 1 }", "cannot assign to real(z)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, complexPrelude+tt.src+"\n")
			if tt.want == "" {
				if len(diags) != 0 {
					t.Errorf("diagnostics:\n%s\nwant none", strings.Join(diags, "\n"))
				}
				return
			}
			if len(diags) == 0 {
				t.Fatalf("no diagnostic, want %q", tt.want)
			}
			found := false
			for _, d := range diags {
				if strings.Contains(d, tt.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("diagnostics:\n%s\nwant one with %q", strings.Join(diags, "\n"), tt.want)
			}
			if len(diags) > 1 {
				t.Errorf("one mistake, %d diagnostics:\n%s", len(diags), strings.Join(diags, "\n"))
			}
		})
	}
}

// TestComplexAccepted checks the statements and declarations that Go
// accepts for complex numbers.
func TestComplexAccepted(t *testing.T) {
	mustCheck(t, `package p

import "unsafe"

type Cx complex128

type Point struct {
	X, Y complex64
}

var (
	a complex128 = complex(1, 2)
	b            = 2 + 3i
	c complex64  = 1
	d            = 0x1p-2i
	e            = [2]complex64{1i, 2}
	m            = map[complex128]string{1i: "i", 1: "one"}
	n            = map[Point]int{{1, 2i}: 1}
)

const (
	k1         = 1i * 1i
	k2 float64 = real(k1)
	k3         = imag(2 + 3i)
	k4 int     = 2 + 0i
)

func g(z complex128, w Cx) (complex128, Cx) {
	z++
	z--
	z += 1
	z -= 2i
	z *= z
	z /= 2
	z = -z
	w = w * w / (1 + 1i)
	var f float64 = real(z)
	var h float32 = imag(complex64(z))
	_, _ = f, h
	if z == 0 || z != w2(w) {
		return z, w
	}
	switch z {
	case 1i, 2 + 3i:
	}
	for range 3 {
		z = complex(imag(z), real(z))
	}
	var p *complex128 = &z
	*p = 1
	s := []complex64{1, 2i}
	s[0] += 3
	var i any = z
	_, ok := i.(complex128)
	_ = ok
	println(unsafe.Sizeof(z), unsafe.Alignof(w))
	return z, w
}

func w2(w Cx) complex128 { return complex128(w) }

func generic[T ~complex64 | ~complex128](x, y T) T { return x*y + x/y - x }

var _ = generic(1i, 2)
var _ = generic(complex64(1), 2)
`+"\n")
}

// TestComplexBounds checks the numbers around the limits of the types.
func TestComplexBounds(t *testing.T) {
	maxF32 := "3.40282346638528859811704183484516925440e+38"
	tests := []struct {
		decl string
		ok   bool
	}{
		{"complex64 = " + maxF32 + " + " + maxF32 + "i", true},
		{"complex64 = 3.5e38i", false},
		{"complex64 = 3.5e38", false},
		{"complex128 = 1e308 + 1e308i", true},
		{"complex128 = 1e309i", false},
		{"complex128 = 1e309", false},
		{"complex64 = 1e-50i", true}, // rounds to zero
		{"complex128 = 1e-400", true},
	}
	for _, tt := range tests {
		t.Run(tt.decl, func(t *testing.T) {
			_, diags := checkSource(t, "package p\nconst c "+tt.decl+"\n")
			if tt.ok && len(diags) != 0 {
				t.Errorf("diagnostics:\n%s", strings.Join(diags, "\n"))
			}
			if !tt.ok && len(diags) == 0 {
				t.Errorf("no diagnostic")
			}
		})
	}
}

// TestContainsComplex checks the types that the lowering refuses until it
// knows complex numbers.
func TestContainsComplex(t *testing.T) {
	tests := []struct {
		typ  string
		want bool
	}{
		{"int", false},
		{"float64", false},
		{"complex64", true},
		{"complex128", true},
		{"Cx", true},
		{"*complex128", true},
		{"[]complex64", true},
		{"[3]Cx", true},
		{"[dynamic]complex128", true},
		{"map[complex128]int", true},
		{"map[string]Cx", true},
		{"map[string][]int", false},
		{"struct{ a int; z complex64 }", true},
		{"struct{ a int; b string }", false},
		{"func(complex128) int", true},
		{"func(int) (int, complex64)", true},
		{"func(int) int", false},
		{"Rec", false},
		{"RecZ", true},
		{"any", false},
	}
	for _, tt := range tests {
		t.Run(tt.typ, func(t *testing.T) {
			res := mustCheck(t, `package p

type Cx complex128
type Rec struct{ next *Rec; n int }
type RecZ struct{ next *RecZ; z complex64 }

var v `+tt.typ+"\n")
			if got := ContainsComplex(lookup(t, res, "v").Type()); got != tt.want {
				t.Errorf("ContainsComplex(%s) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}
