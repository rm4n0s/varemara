package cgen

import (
	"math"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

func TestCString(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", `""`},
		{"hello", `"hello"`},
		{`say "hi"`, `"say \"hi\""`},
		{`a\b`, `"a\\b"`},
		{"a??=b", `"a\?\?=b"`},
		{"tab\there", `"tab\011here"`},
		{"line\n", `"line\012"`},
		{"zero\x00one", `"zero\000one"`},
		{"\x1f \x7e", `"\037 ~"`}, // the first and the last one that stand as they are
		{"\x01\x7f\xff", `"\001\177\377"`},
		{"é", `"\303\251"`},
		{"\x0012", `"\00012"`}, // an octal escape ends after three digits
		{"~ {}[]%", `"~ {}[]%"`},
	}
	for _, tt := range tests {
		if got := cString([]byte(tt.in)); got != tt.want {
			t.Errorf("cString(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestConstant(t *testing.T) {
	g := &generator{}
	ptr := &lower.Ptr{Elem: lower.Int64Type}
	tests := []struct {
		c    *lower.Const
		want string
	}{
		{&lower.Const{Typ: lower.BoolType, Bits: 1}, "true"},
		{&lower.Const{Typ: lower.BoolType}, "false"},
		{&lower.Const{Typ: lower.Int64Type}, "0"},
		{&lower.Const{Typ: lower.Int64Type, Bits: 42}, "42"},
		{&lower.Const{Typ: lower.Int64Type, Bits: math.MaxInt32}, "2147483647"},
		{&lower.Const{Typ: lower.Int64Type, Bits: math.MaxInt32 + 1}, "INT64_C(2147483648)"},
		{&lower.Const{Typ: lower.Int64Type, Bits: math.MaxInt64}, "INT64_C(9223372036854775807)"},
		{&lower.Const{Typ: lower.Int64Type, Bits: neg(1)}, "(-1)"},
		{&lower.Const{Typ: lower.Int64Type, Bits: neg(2147483648)}, "(-2147483648)"},
		{&lower.Const{Typ: lower.Int64Type, Bits: neg(2147483649)}, "(-INT64_C(2147483649))"},
		{&lower.Const{Typ: lower.Int64Type, Bits: 1 << 63}, "INT64_MIN"},
		{&lower.Const{Typ: lower.Int8Type, Bits: 0x80}, "(int8_t)-128"},
		{&lower.Const{Typ: lower.Int8Type, Bits: 0x7f}, "(int8_t)127"},
		{&lower.Const{Typ: lower.Int16Type, Bits: 0xffff}, "(int16_t)-1"},
		{&lower.Const{Typ: lower.Int32Type, Bits: 0x80000000}, "(int32_t)-2147483648"},
		{&lower.Const{Typ: lower.Uint8Type, Bits: 255}, "(uint8_t)255"},
		{&lower.Const{Typ: lower.Uint32Type, Bits: math.MaxUint32}, "(uint32_t)4294967295"},
		{&lower.Const{Typ: lower.Uint64Type}, "UINT64_C(0)"},
		{&lower.Const{Typ: lower.Uint64Type, Bits: math.MaxUint64}, "UINT64_C(18446744073709551615)"},
		{&lower.Const{Typ: lower.Float64Type, Float: 1.5}, "0x1.8p+00"},
		{&lower.Const{Typ: lower.Float64Type, Float: -2}, "(-0x1p+01)"},
		{&lower.Const{Typ: lower.Float64Type}, "0x0p+00"},
		{&lower.Const{Typ: lower.Float64Type, Float: math.Copysign(0, -1)}, "(-0x0p+00)"},
		{&lower.Const{Typ: lower.Float64Type, Float: math.MaxFloat64}, "0x1.fffffffffffffp+1023"},
		{&lower.Const{Typ: lower.Float64Type, Float: math.SmallestNonzeroFloat64}, "0x1p-1074"},
		{&lower.Const{Typ: lower.Float32Type, Float: float64(float32(0.1))}, "0x1.99999ap-04f"},
		{&lower.Const{Typ: ptr}, "NULL"},
		{&lower.Const{Typ: lower.BytePtr, Bits: 0xb8000}, "(uint8_t *)UINT64_C(753664)"}, // the address of a device
		{&lower.Const{Typ: &lower.FuncPtr{}}, "NULL"},
	}
	for _, tt := range tests {
		if got := g.constant(tt.c); got != tt.want {
			t.Errorf("constant(%v %#x %v) = %s, want %s", tt.c.Typ, tt.c.Bits, tt.c.Float, got, tt.want)
		}
	}
}

func neg(n uint64) uint64 { return -n }

func TestNames(t *testing.T) {
	scope := newNames()
	tests := []struct {
		in, want string
	}{
		{"x", "x"},
		{"x", "x_"},
		{"x_", "x__"},
		{"int", "int_"},
		{"goto", "goto_"},
		{"while", "while_"},
		{"NULL", "NULL_"},
		{"bool", "bool_"},
		{"int8_t", "int8_t_"},
		{"main", "main_"},
		{"vr_ctx", "n_vr_ctx"},
		{"vr_ctx", "n_vr_ctx_"}, // the same name again
		{"n_vr_ctx", "n_vr_ctx__"},
		{"VR_HELPER", "n_VR_HELPER"},
		{"INT8_MIN", "n_INT8_MIN"},
		{"UINT64_C", "n_UINT64_C"},
		{"__attribute__", "n___attribute__"},
		{"int_", "int__"}, // taken by the int above
		{"integer", "integer"},
		{"Int", "Int"},
		{"main_main", "main_main"},
		{"λ", "λ"},
	}
	for _, tt := range tests {
		if got := scope.add(tt.in); got != tt.want {
			t.Errorf("add(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestUnwrap(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"x", "x"},
		{"(x)", "x"},
		{"(a + b)", "a + b"},
		{"(a) + (b)", "(a) + (b)"},
		{"((a) + (b))", "(a) + (b)"},
		{"(int8_t)x", "(int8_t)x"},
		{"f(x)", "f(x)"},
		{"()", ""},
		{"(", "("},
		{"(a", "(a"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := unwrap(tt.in); got != tt.want {
			t.Errorf("unwrap(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
