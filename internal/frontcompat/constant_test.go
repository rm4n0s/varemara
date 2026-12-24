package frontcompat

import (
	"flag"
	"fmt"
	"go/constant"
	"go/token"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// constantGolden is the file that the tests of vare/types/internal/constant read: what
// go/constant of the Go that built this program computes for the cases below. The
// tests of Varemara compute them again with the port and compare line by line.
const constantGolden = repoRoot + "/std/vare/types/internal/constant/testdata/ops.txt"

var updateConstant = flag.Bool("update-constant", false, "write the golden file of go/constant for vare/types/internal/constant")

// The operands of the cases: a letter for the kind of literal, a colon and the literal.
// I an integer, F a float, M an imaginary number, R a character, S a string, B a bool and
// U the unknown value.
var constantOperands = []string{
	"I:0", "I:1", "I:7", "I:255", "I:4294967296", "I:9223372036854775807", "I:9223372036854775808",
	"I:18446744073709551616", "I:0xdeadbeefcafebabe1234", "R:'a'", "R:'\\u00e9'",
	"F:0.5", "F:1.5", "F:2.5e10", "F:1e100", "F:1e-100", "F:3.14159", "F:0x1p-2", "F:0x.8p3",
	"F:1e400", "F:1e-400", "F:123456789.123456789", "F:.1", "F:1_0.5e1_0", "F:1e9999", "F:1e-9999", "F:0e9999999999",
	"M:2i", "M:1.5i", "M:0i", "M:1e100i",
	"S:\"\"", "S:\"abc\"", "S:\"日本\"", "S:`raw\\n`",
	"B:true", "B:false", "U:?",
}

// constantOf makes the value of an operand.
func constantOf(s string) constant.Value {
	kind, lit, _ := strings.Cut(s, ":")
	switch kind {
	case "I":
		return constant.MakeFromLiteral(lit, token.INT, 0)
	case "F":
		return constant.MakeFromLiteral(lit, token.FLOAT, 0)
	case "M":
		return constant.MakeFromLiteral(lit, token.IMAG, 0)
	case "R":
		return constant.MakeFromLiteral(lit, token.CHAR, 0)
	case "S":
		return constant.MakeFromLiteral(lit, token.STRING, 0)
	case "B":
		return constant.MakeBool(lit == "true")
	}
	return constant.MakeUnknown()
}

// describe writes a value: its kind, its short and its exact string.
func describe(v constant.Value) string {
	return fmt.Sprintf("%d %s %s", int(v.Kind()), v.String(), v.ExactString())
}

// number writes what the accessors of a numeric value give.
func accessors(v constant.Value) string {
	var b strings.Builder
	if numeric(v) || v.Kind() == constant.Unknown {
		fmt.Fprintf(&b, "sign %d", constant.Sign(v))
	}
	switch v.Kind() {
	case constant.Int, constant.Float, constant.Unknown:
		if v.Kind() != constant.Float {
			i, ok := constant.Int64Val(v)
			u, uok := constant.Uint64Val(v)
			fmt.Fprintf(&b, " i64 %d %v u64 %d %v bitlen %d", i, ok, u, uok, constant.BitLen(v))
		}
		f, ok := constant.Float64Val(v)
		ok = ok && !roundedUp(v, f)
		fmt.Fprintf(&b, " f64 %s %v", strconv.FormatFloat(f, 'g', -1, 64), ok)
		g, ok := constant.Float32Val(v)
		ok = ok && !roundedUp(v, float64(g))
		fmt.Fprintf(&b, " f32 %s %v", strconv.FormatFloat(float64(g), 'g', -1, 32), ok)
		fmt.Fprintf(&b, " num %s denom %s", describe(constant.Num(v)), describe(constant.Denom(v)))
	}
	if v.Kind() == constant.String || v.Kind() == constant.Unknown {
		fmt.Fprintf(&b, " strlen %d str %q", constant.StringLen(v), constant.StringVal(v))
	}
	if v.Kind() == constant.Bool || v.Kind() == constant.Unknown {
		fmt.Fprintf(&b, " bool %v", constant.BoolVal(v))
	}
	if v.Kind() != constant.Bool && v.Kind() != constant.String {
		fmt.Fprintf(&b, " real %s imag %s", describe(constant.Real(v)), describe(constant.Imag(v)))
		fmt.Fprintf(&b, " toint %s tofloat %s tocomplex %s", describe(constant.ToInt(v)), describe(constant.ToFloat(v)), describe(constant.ToComplex(v)))
	}
	return b.String()
}

// roundedUp reports whether f is 2**63 and v an int64, which is smaller: f is
// not the exact value of v. The package go/constant compares int64(f) with v, and what that
// conversion gives is up to the processor: the smallest int64 on x86-64, so that
// f is not exact, and the largest on arm64, so that it is.
func roundedUp(v constant.Value, f float64) bool {
	_, ok := constant.Int64Val(constant.ToInt(v))
	return v.Kind() == constant.Int && ok && f == 1<<63
}

func numeric(v constant.Value) bool {
	k := v.Kind()
	return k == constant.Int || k == constant.Float || k == constant.Complex
}

// goConstant is the golden file, made with go/constant.
func goConstant() string {
	var out strings.Builder
	ops := []struct {
		name string
		tok  token.Token
	}{
		{"Add", token.ADD}, {"Sub", token.SUB}, {"Mul", token.MUL}, {"Quo", token.QUO}, {"QuoAssign", token.QUO_ASSIGN},
		{"Rem", token.REM}, {"And", token.AND}, {"Or", token.OR}, {"Xor", token.XOR}, {"AndNot", token.AND_NOT},
		{"LAnd", token.LAND}, {"LOr", token.LOR},
	}
	cmps := []struct {
		name string
		tok  token.Token
	}{
		{"Eql", token.EQL}, {"Neq", token.NEQ}, {"Lss", token.LSS}, {"Leq", token.LEQ}, {"Gtr", token.GTR}, {"Geq", token.GEQ},
	}
	for _, x := range constantOperands {
		fmt.Fprintf(&out, "V\t%s\t%s\t%s\n", x, describe(constantOf(x)), accessors(constantOf(x)))
	}
	for _, f := range []float64{0, 1, -1, 0.1, 1e100, -2.5e-300, 5e-324, math.MaxFloat64, math.MaxFloat32, 1.5e-45, 3.4e38, 1e39, 123456789.87654321e-23} {
		fmt.Fprintf(&out, "F64\t%s\t%s\t%s\n", strconv.FormatFloat(f, 'g', -1, 64), describe(constant.MakeFloat64(f)), accessors(constant.MakeFloat64(f)))
	}
	for _, x := range constantOperands {
		a := constantOf(x)
		for _, y := range constantOperands {
			b := constantOf(y)
			for _, op := range ops {
				if !valid(a, op.tok, b) {
					continue
				}
				fmt.Fprintf(&out, "B\t%s\t%s\t%s\t%s\n", op.name, x, y, describe(constant.BinaryOp(a, op.tok, b)))
			}
			for _, op := range cmps {
				if !comparable(a, op.tok, b) {
					continue
				}
				fmt.Fprintf(&out, "C\t%s\t%s\t%s\t%v\n", op.name, x, y, constant.Compare(a, op.tok, b))
			}
		}
		for _, op := range []struct {
			name string
			tok  token.Token
		}{{"Add", token.ADD}, {"Sub", token.SUB}, {"Xor", token.XOR}, {"Not", token.NOT}} {
			for _, prec := range []uint{0, 8, 64} {
				if !validUnary(a, op.tok) || prec > 0 && op.tok != token.XOR {
					continue
				}
				fmt.Fprintf(&out, "U\t%s\t%d\t%s\t%s\n", op.name, prec, x, describe(constant.UnaryOp(op.tok, a, prec)))
			}
		}
		if a.Kind() == constant.Int || a.Kind() == constant.Unknown {
			for _, op := range []struct {
				name string
				tok  token.Token
			}{{"Shl", token.SHL}, {"Shr", token.SHR}} {
				for _, s := range []uint{0, 1, 7, 63, 64, 100, 200} {
					fmt.Fprintf(&out, "S\t%s\t%d\t%s\t%s\n", op.name, s, x, describe(constant.Shift(a, op.tok, s)))
				}
			}
		}
	}
	return out.String()
}

// valid says that BinaryOp does not panic for these operands.
func valid(a constant.Value, op token.Token, b constant.Value) bool {
	if a.Kind() == constant.Unknown || b.Kind() == constant.Unknown {
		return true
	}
	switch op {
	case token.LAND, token.LOR:
		return a.Kind() == constant.Bool && b.Kind() == constant.Bool
	case token.ADD:
		if a.Kind() == constant.String && b.Kind() == constant.String {
			return true
		}
		return numeric(a) && numeric(b)
	case token.SUB, token.MUL:
		return numeric(a) && numeric(b)
	case token.QUO:
		return numeric(a) && numeric(b) && constant.Sign(b) != 0
	case token.QUO_ASSIGN, token.REM:
		return a.Kind() == constant.Int && b.Kind() == constant.Int && constant.Sign(b) != 0
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		return a.Kind() == constant.Int && b.Kind() == constant.Int
	}
	return false
}

func comparable(a constant.Value, op token.Token, b constant.Value) bool {
	if a.Kind() == constant.Unknown || b.Kind() == constant.Unknown {
		return true
	}
	switch {
	case a.Kind() == constant.Bool && b.Kind() == constant.Bool:
		return op == token.EQL || op == token.NEQ
	case a.Kind() == constant.String && b.Kind() == constant.String:
		return true
	case numeric(a) && numeric(b):
		if a.Kind() == constant.Complex || b.Kind() == constant.Complex {
			return op == token.EQL || op == token.NEQ
		}
		return true
	}
	return false
}

func validUnary(a constant.Value, op token.Token) bool {
	if a.Kind() == constant.Unknown {
		return true
	}
	switch op {
	case token.ADD, token.SUB:
		return numeric(a)
	case token.XOR:
		return a.Kind() == constant.Int
	case token.NOT:
		return a.Kind() == constant.Bool
	}
	return false
}

// TestConstantGolden: the golden file of the tests of vare/types/internal/constant
// is what go/constant computes now. With -update-constant it is written again.
func TestConstantGolden(t *testing.T) {
	want := goConstant()
	if *updateConstant {
		if err := os.WriteFile(constantGolden, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(constantGolden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is not what go/constant computes: %s (run the test with -update-constant, then the tests of vare/types/internal/constant)", constantGolden, firstDifference([]byte(want), got))
	}
}
