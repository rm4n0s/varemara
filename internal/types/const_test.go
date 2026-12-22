package types

import (
	"strings"
	"testing"
)

func TestConstants(t *testing.T) {
	tests := []struct {
		decl string // what follows "const c"
		typ  string
		val  string
	}{
		// Literals.
		{"= 42", "untyped int", "42"},
		{"= 0x7f", "untyped int", "127"},
		{"= 0b1010", "untyped int", "10"},
		{"= 0o17", "untyped int", "15"},
		{"= 1_000_000", "untyped int", "1000000"},
		{"= 2.5", "untyped float", "2.5"},
		{"= 1e3", "untyped float", "1000"},
		{"= 'a'", "untyped rune", "97"},
		{"= '\\n'", "untyped rune", "10"},
		{`= "text"`, "untyped string", `"text"`},
		{"= `raw\\n`", "untyped string", `"raw\\n"`},
		{"= true", "untyped bool", "true"},

		// Arithmetic on untyped constants, with arbitrary precision.
		{"= 1 + 2*3", "untyped int", "7"},
		{"= (1 + 2) * 3", "untyped int", "9"},
		{"= 7 / 2", "untyped int", "3"},
		{"= -7 / 2", "untyped int", "-3"},
		{"= 7 % 3", "untyped int", "1"},
		{"= -7 % 3", "untyped int", "-1"},
		{"= 7 / 2.0", "untyped float", "3.5"},
		{"= 1 << 10", "untyped int", "1024"},
		{"= 1 << 100", "untyped int", "1267650600228229401496703205376"},
		{"= 1<<100 >> 98", "untyped int", "4"},
		{"= 1 << 3.0", "untyped int", "8"},
		{"= 2.0 << 1", "untyped int", "4"},
		{"= 6 & 3", "untyped int", "2"},
		{"= 6 | 3", "untyped int", "7"},
		{"= 6 ^ 3", "untyped int", "5"},
		{"= 6 &^ 3", "untyped int", "4"},
		{"= -5", "untyped int", "-5"},
		{"= +5", "untyped int", "5"},
		{"= ^5", "untyped int", "-6"},
		{"= - -5", "untyped int", "5"},
		{"= 1.5 + 1", "untyped float", "2.5"},
		{"= 'a' + 1", "untyped rune", "98"},
		{"= 'a' + 1.0", "untyped float", "98"},
		{"= 1 / 3.0 * 3", "untyped float", "1"},
		{`= "a" + "b"`, "untyped string", `"ab"`},
		{"= !true", "untyped bool", "false"},
		{"= true && false || true", "untyped bool", "true"},

		// Comparisons give untyped booleans.
		{"= 1 < 2", "untyped bool", "true"},
		{"= 1.5 >= 2", "untyped bool", "false"},
		{`= "a" < "b"`, "untyped bool", "true"},
		{`= "a" == "a"`, "untyped bool", "true"},
		{"= 'a' != 97", "untyped bool", "false"},
		{"= true == false", "untyped bool", "false"},
		{"= N == 10", "untyped bool", "true"},

		// Typed constants.
		{"int = 42", "int", "42"},
		{"int8 = -128", "int8", "-128"},
		{"uint8 = 255", "uint8", "255"},
		{"byte = 'a'", "byte", "97"},
		{"rune = 'a'", "rune", "97"},
		{"int64 = 1 << 62", "int64", "4611686018427387904"},
		{"uint64 = 1<<64 - 1", "uint64", "18446744073709551615"},
		{"int = -1 << 63", "int", "-9223372036854775808"},
		{"uintptr = 0xffff_ffff_ffff_ffff", "uintptr", "18446744073709551615"},
		{"float64 = 1", "float64", "1"},
		{"float32 = 0.1", "float32", "0.1"},
		{"float64 = 1 << 70", "float64", "1.18059e+21"},
		{"int = 2.0", "int", "2"},
		{"int = 1e3", "int", "1000"},
		{"int = 'a'", "int", "97"},
		{`string = "s"`, "string", `"s"`},
		{"bool = 1 < 2", "bool", "true"},
		{"Celsius = 36.6", "p.Celsius", "36.6"},
		{"Small = 100 + 27", "p.Small", "127"},
		{"Flag = true", "p.Flag", "true"},
		{`Name = "n"`, "p.Name", `"n"`},

		// Conversions.
		{"= int(42)", "int", "42"},
		{"= int8(-1)", "int8", "-1"},
		{"= uint8(200) + 55", "uint8", "255"},
		{"= float64(1) / 2", "float64", "0.5"},
		{"= int(2.0)", "int", "2"},
		{"= float32(1 << 24)", "float32", "1.67772e+07"},
		{"= Celsius(100) / 3", "p.Celsius", "33.3333"},
		{"= int(N) + 1", "int", "11"},
		{"= int64(I8)", "int64", "100"},
		{"= float64(I8) / 8", "float64", "12.5"},
		{"= string('a')", "string", `"a"`},
		{"= string(0x4e16)", "string", `"世"`},
		{"= string(-1)", "string", `"�"`},
		{`= string("s")`, "string", `"s"`},
		{`= Name("s") + "t"`, "p.Name", `"st"`},
		{"= bool(true)", "bool", "true"},
		{"= Small(I8) - 100", "p.Small", "0"},

		// Typed arithmetic: the result has the type of the operands.
		{"= I8 + 27", "int8", "127"},
		{"= I8 / 3", "int8", "33"},
		{"= I8 * 1.0", "int8", "100"},
		{"= I8 << 0", "int8", "100"},
		{"= I8 >> 1", "int8", "50"},
		{"= 1 << U", "untyped int", "8"},
		{"= I8 > 5", "untyped bool", "true"},
		{"= ^uint8(1)", "uint8", "254"},
		{"= -I8", "int8", "-100"},
		{"= F * 2", "float64", "5"},
		{"= F / 2", "float64", "1.25"},
		{"= N", "untyped int", "10"},
		{"= N * F", "float64", "25"},
		{"= (N)", "untyped int", "10"},
		{"= ((N + 1))", "untyped int", "11"},
	}
	for _, tt := range tests {
		t.Run(tt.decl, func(t *testing.T) {
			res := mustCheck(t, `package p
type Celsius float64
type Small int8
type Flag bool
type Name string
const N = 10
const I8 int8 = 100
const U uint = 3
const F float64 = 2.5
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

func TestConstantMistakes(t *testing.T) {
	// Each test is the lines of a file after "package p" and some
	// declarations: the first one is line 10.
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"overflow of int8", "const c int8 = 128", []string{"a.vare:10:16: cannot use 128 (untyped int constant) as int8 value in constant declaration (overflows)"}},
		{"overflow of uint8 by a sum", "const c uint8 = 255 + 1", []string{"a.vare:10:17: cannot use 255 + 1 (untyped int constant 256) as uint8 value in constant declaration (overflows)"}},
		{"negative value for an unsigned type", "const c uint = -1", []string{"a.vare:10:16: cannot use -1 (untyped int constant) as uint value in constant declaration (overflows)"}},
		{"overflow of int", "const c int = 1 << 63", []string{"a.vare:10:15: cannot use 1 << 63 (untyped int constant 9223372036854775808) as int value in constant declaration (overflows)"}},
		{"overflow of uint64", "const c uint64 = 1 << 64", []string{"a.vare:10:18: cannot use 1 << 64 (untyped int constant 18446744073709551616) as uint64 value in constant declaration (overflows)"}},
		{"overflow of float32", "const c float32 = 1e39", []string{"a.vare:10:19: cannot use 1e39 (untyped float constant 1e+39) as float32 value in constant declaration (overflows)"}},
		{"overflow of float64", "const c float64 = 1e309", []string{"a.vare:10:19: cannot use 1e309 (untyped float constant 1e+309) as float64 value in constant declaration (overflows)"}},
		{"fraction for an integer", "const c int = 1.5", []string{"a.vare:10:15: cannot use 1.5 (untyped float constant) as int value in constant declaration (truncated)"}},
		{"string for an integer", `const c int = "a"`, []string{`a.vare:10:15: cannot use "a" (untyped string constant) as int value in constant declaration`}},
		{"integer for a string", "const c string = 65", []string{"a.vare:10:18: cannot use 65 (untyped int constant) as string value in constant declaration"}},
		{"integer for a bool", "const c bool = 1", []string{"a.vare:10:16: cannot use 1 (untyped int constant) as bool value in constant declaration"}},
		{"typed constant of another type", "const c int16 = I8", []string{"a.vare:10:17: cannot use I8 (constant 100 of type int8) as int16 value in constant declaration"}},
		{"named type from its underlying type", "const c Small = I8", []string{"a.vare:10:17: cannot use I8 (constant 100 of type int8) as Small value in constant declaration"}},
		{"typed overflow in a sum", "const c = I8 + 100", []string{"a.vare:10:11: constant 200 overflows int8"}},
		{"typed overflow in a product", "const c = I8 * I8", []string{"a.vare:10:11: constant 10000 overflows int8"}},
		{"typed overflow in a negation", "const c = -M", []string{"a.vare:10:11: constant 128 overflows int8"}},
		{"typed overflow in a shift", "const c = I8 << 1", []string{"a.vare:10:11: constant 200 overflows int8"}},
		{"constant that does not fit the other operand", "const c = I8 + 1000", []string{"a.vare:10:16: 1000 (untyped int constant) overflows int8"}},
		{"fraction next to an integer", "const c = I8 + 1.5", []string{"a.vare:10:16: 1.5 (untyped float constant) truncated to int8"}},
		{"conversion that overflows", "const c = int8(128)", []string{"a.vare:10:16: constant 128 overflows int8"}},
		{"conversion of a negative number to unsigned", "const c = uint(-1)", []string{"a.vare:10:16: constant -1 overflows uint"}},
		{"conversion of a fraction to an integer", "const c = int(1.5)", []string{"a.vare:10:15: cannot convert 1.5 (untyped float constant) to type int"}},
		{"conversion of a string to an integer", `const c = int("1")`, []string{`a.vare:10:15: cannot convert "1" (untyped string constant) to type int`}},
		{"conversion without an argument", "const c = int()", []string{"a.vare:10:15: missing argument in conversion to int"}},
		{"conversion with two arguments", "const c = int(1, 2)", []string{"a.vare:10:18: too many arguments in conversion to int"}},
		{"untyped integer without end", "const c = 1 << 600", []string{"a.vare:10:13: constant shift overflow"}},
		{"shift count too large", "const c = 1 << 2000", []string{"a.vare:10:16: invalid operation: invalid shift count 2000 (untyped int constant)"}},
		{"negative shift count", "const c = 1 << -1", []string{"a.vare:10:16: invalid operation: negative shift count -1 (untyped int constant)"}},
		{"shift count with a fraction", "const c = 1 << 1.5", []string{"a.vare:10:16: 1.5 (untyped float constant) truncated to uint"}},
		{"shift of a fraction", "const c = 1.5 << 1", []string{"a.vare:10:11: invalid operation: shifted operand 1.5 (untyped float constant) must be integer"}},
		{"shift of a string", `const c = "a" << 1`, []string{`a.vare:10:11: invalid operation: shifted operand "a" (untyped string constant) must be integer`}},
		{"shift by a string", `const c = 1 << "a"`, []string{`a.vare:10:16: cannot convert "a" (untyped string constant) to type uint`}},
		{"division by zero", "const c = 1 / 0", []string{"a.vare:10:15: invalid operation: division by zero"}},
		{"division by a float zero", "const c = 1 / 0.0", []string{"a.vare:10:15: invalid operation: division by zero"}},
		{"remainder by zero", "const c = N % 0", []string{"a.vare:10:15: invalid operation: division by zero"}},
		{"division of a typed constant by zero", "const c = I8 / 0", []string{"a.vare:10:16: invalid operation: division by zero"}},
		{"remainder of floats", "const c = 1.5 % 2", []string{"a.vare:10:11: invalid operation: operator % not defined on 1.5 (untyped float constant)"}},
		{"and of floats", "const c = F & 1", []string{"a.vare:10:11: invalid operation: operator & not defined on F (constant 2.5 of type float64)"}},
		{"complement of a float", "const c = ^1.5", []string{"a.vare:10:12: invalid operation: operator ^ not defined on 1.5 (untyped float constant)"}},
		{"negation of a string", `const c = -"a"`, []string{`a.vare:10:12: invalid operation: operator - not defined on "a" (untyped string constant)`}},
		{"not of a number", "const c = !1", []string{"a.vare:10:12: invalid operation: operator ! not defined on 1 (untyped int constant)"}},
		{"sum of booleans", "const c = true + false", []string{"a.vare:10:11: invalid operation: operator + not defined on true (untyped bool constant)"}},
		{"and of numbers", "const c = 1 && 2", []string{"a.vare:10:11: invalid operation: operator && not defined on 1 (untyped int constant)"}},
		{"number and string", `const c = 1 + "a"`, []string{`a.vare:10:11: invalid operation: 1 + "a" (mismatched types untyped int and untyped string)`}},
		{"number and bool", "const c = 1 + true", []string{"a.vare:10:11: invalid operation: 1 + true (mismatched types untyped int and untyped bool)"}},
		{"two typed constants of different types", "const c = I8 + U", []string{"a.vare:10:11: invalid operation: I8 + U (mismatched types int8 and uint)"}},
		{"typed constant and a named type", "const c = I8 + S", []string{"a.vare:10:11: invalid operation: I8 + S (mismatched types int8 and Small)"}},
		{"comparison of a number and a string", `const c = 1 == "a"`, []string{`a.vare:10:16: invalid operation: 1 == "a" (mismatched types untyped int and untyped string)`}},
		{"comparison of different types", "const c = I8 == U", []string{"a.vare:10:17: invalid operation: I8 == U (mismatched types int8 and uint)"}},
		{"order of booleans", "const c = true < false", []string{"a.vare:10:11: invalid operation: true < false (operator < not defined on untyped bool)"}},
		{"not a constant", "var v int\nconst c = v", []string{"a.vare:11:11: v (variable of type int) is not constant"}},
		{"not a constant in an expression", "var v int\nconst c = v + 1", []string{"a.vare:11:11: v + 1 (value of type int) is not constant"}},
		{"type that is not a constant type", "const c []int = 1", []string{"a.vare:10:9: invalid constant type []int"}},
		{"struct type for a constant", "type T struct{}\nconst c T = 1", []string{"a.vare:11:9: invalid constant type T"}},
		{"nil is not a constant", "const c = nil", []string{"a.vare:10:11: nil is not constant"}},
		{"a type is not a value", "const c = int", []string{"a.vare:10:11: int (type) is not an expression"}},
		{"a builtin is not a value", "const c = len", []string{"a.vare:10:11: len (built-in) must be called"}},
		{"undefined name", "const c = d", []string{"a.vare:10:11: undefined: d"}},
		{"undefined type", "const c T = 1", []string{"a.vare:10:9: undefined: T"}},
		{"a constant is not a type", "const c N = 1", []string{"a.vare:10:9: N is not a type"}},
		{"blank as a value", "const c = _", []string{"a.vare:10:11: cannot use _ as value"}},
		{"iota outside a constant declaration", "var v = iota", []string{"a.vare:10:9: cannot use iota outside constant declaration"}},
		{"too many values", "const c = 1, 2", []string{"a.vare:10:14: extra init expr 2"}},
		{"too few values", "const c, d = 1", []string{"a.vare:10:10: missing init expr for d"}},
		{"too few values repeated", "const (\n\tc, d = 1, 2\n\te, f, g\n)", []string{"a.vare:12:8: missing init expr for g"}},
		{"too many values repeated", "const (\n\tc, d = 1, 2\n\te\n)", []string{"a.vare:12:2: extra init expr at a.vare:11:12"}},
		{"redeclared", "const c = 1\nconst c = 2", []string{"a.vare:11:7: c redeclared in this block (the other declaration is at a.vare:10:7)"}},
		{"a mistake in a repeated expression is reported at the constant", "const (\n\tc int8 = 100 * (iota + 1)\n\td\n\te\n)", []string{
			"a.vare:12:2: cannot use 100 * (iota + 1) (untyped int constant 200) as int8 value in constant declaration (overflows)",
			"a.vare:13:2: cannot use 100 * (iota + 1) (untyped int constant 300) as int8 value in constant declaration (overflows)",
		}},
		{"one mistake, one diagnostic", "const c = d + 1\nconst e = c * 2\nconst f int8 = e", []string{"a.vare:10:11: undefined: d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, `package p

type Small int8

const N = 10
const I8 int8 = 100
const M int8 = -128
const U uint = 3
const F, S = float64(2.5), Small(1)
`+tt.src+"\n")
			if !sameLines(diags, tt.want) {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

// covers: VR-0034
func TestIota(t *testing.T) {
	res := mustCheck(t, `package p

const (
	A = iota
	B
	C
)

const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
	GB
)

const (
	a, b = iota, iota * 10
	c, d
	_, _
	e, f
)

const (
	x  = "x"
	y  = iota
	z  int8 = iota + 1
	w
	v  = "v"
	u  = iota
)

type Day int

const (
	Sunday Day = iota
	Monday
	Tuesday
)

const single = iota
const other = iota + 5

const (
	p0 = iota * iota
	p1
	p2
	p3 float64 = iota
	p4
)
`)
	tests := []struct{ name, typ, val string }{
		{"A", "untyped int", "0"}, {"B", "untyped int", "1"}, {"C", "untyped int", "2"},
		{"KB", "untyped int", "1024"}, {"MB", "untyped int", "1048576"}, {"GB", "untyped int", "1073741824"},
		{"a", "untyped int", "0"}, {"b", "untyped int", "0"},
		{"c", "untyped int", "1"}, {"d", "untyped int", "10"},
		{"e", "untyped int", "3"}, {"f", "untyped int", "30"},
		{"x", "untyped string", `"x"`}, {"y", "untyped int", "1"},
		{"z", "int8", "3"}, {"w", "int8", "4"},
		{"v", "untyped string", `"v"`}, {"u", "untyped int", "5"},
		{"Sunday", "p.Day", "0"}, {"Monday", "p.Day", "1"}, {"Tuesday", "p.Day", "2"},
		{"single", "untyped int", "0"}, {"other", "untyped int", "5"},
		{"p0", "untyped int", "0"}, {"p1", "untyped int", "1"}, {"p2", "untyped int", "4"},
		{"p3", "float64", "3"}, {"p4", "float64", "4"},
	}
	for _, tt := range tests {
		c := lookup(t, res, tt.name).(*Const)
		if got := c.Type().String(); got != tt.typ {
			t.Errorf("%s: type %s, want %s", tt.name, got, tt.typ)
		}
		if got := c.Val().String(); got != tt.val {
			t.Errorf("%s: value %s, want %s", tt.name, got, tt.val)
		}
	}
}
