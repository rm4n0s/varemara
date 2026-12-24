package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// TestRules lowers operations with constants with the table of the rewrite rules
// and with one that is off: then every check of the source is there, and every
// operation.
// covers: VR-3159
func TestRules(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		with, off []string // what stands in the dump of the one, and of the other
	}{
		{"an index of an array", "func f(a *[5]int) int { return a[2] }",
			[]string{"return (*a)[2]"}, []string{"if (convert(uint64, 2) >= convert(uint64, 5)) {", "panic IndexOutOfRange(2, 5)"}},
		{"the first element", "func f(a []int) int { return a[0] }",
			[]string{"return *convert(*int64, a.data)"}, []string{"+ptr 0)"}},
		{"a division", "func f(x int) int { return x / 3 }",
			[]string{"return (x / 3)"}, []string{"if (3 == 0) {", "(x / 3)"}},
		{"a shift", "func f(x int32) int32 { return x << 3 }",
			[]string{"return (x << 3:uint64)"}, []string{"(x <<? 3:uint64)"}},
		{"a shift by an int", "const n int = 3\n\nfunc f(x int32) int32 { return x << n }",
			[]string{"return (x << 3:uint64)"}, []string{"if (3 < 0) {", "panic NegativeShift", "(x <<? convert(uint64, 3))"}},
		{"a part of a string", "func f(s string) string { return s[0:4] }",
			[]string{"if (4:uint64 > "}, []string{"(convert(uint64, 0) > convert(uint64, 4))", "+ptr 0)", "(4 - 0)"}},
		{"a part of an array", "func f(a *[5]int) []int { return a[1:3] }",
			[]string{"= 2"}, []string{"(convert(uint64, 1) > convert(uint64, 3))", "(3 - 1)", "(5 - 1)"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package main\n\n" + tt.src + "\n"
			with := lowerSource(t, src, lower.Options{})
			off := lowerSource(t, src, lower.Options{Rules: rewrite.Table{Off: true}})
			for _, want := range tt.with {
				if !strings.Contains(with, want) {
					t.Errorf("with the rules there is no %q:\n%s", want, with)
				}
			}
			for _, want := range tt.off {
				if !strings.Contains(off, want) {
					t.Errorf("without the rules there is no %q:\n%s", want, off)
				}
				if strings.Contains(with, want) && want != "(x / 3)" {
					t.Errorf("with the rules there is %q too:\n%s", want, with)
				}
			}
		})
	}
}

// TestRuleTypes checks the types that values have in the rules.
func TestRuleTypes(t *testing.T) {
	tests := []struct {
		t    lower.Type
		want rewrite.Type
	}{
		{lower.IntType, rewrite.Type{Kind: rewrite.Signed, Bits: 64}},
		{lower.Uint8Type, rewrite.Type{Kind: rewrite.Unsigned, Bits: 8}},
		{lower.BoolType, rewrite.Type{Kind: rewrite.Truth, Bits: 1}},
		{lower.Float32Type, rewrite.Type{Kind: rewrite.Float, Bits: 32}},
		{lower.RawPtr, rewrite.Address},
		{&lower.FuncPtr{}, rewrite.Address},
		{&lower.Array{Elem: lower.IntType, Len: 2}, rewrite.Type{}},
	}
	for _, tt := range tests {
		if got := lower.RuleType(tt.t); got != tt.want {
			t.Errorf("RuleType(%v) = %v, want %v", tt.t, got, tt.want)
		}
	}
	for op, want := range map[lower.Op]rewrite.Op{lower.Eq: rewrite.Eq, lower.Ne: rewrite.Ne, lower.Lt: rewrite.Lt, lower.Le: rewrite.Le, lower.Gt: rewrite.Gt, lower.Ge: rewrite.Ge, lower.Add: 0} {
		if got := op.Rule(); got != want {
			t.Errorf("%v is %d in the rules, want %d", op, got, want)
		}
	}
}
