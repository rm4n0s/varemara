package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestStatic checks which values of package variables are constant data
// (SPEC §16.5): a literal of an array, a struct or a slice whose parts
// are all constants is written out, and the function that starts the
// package does not fill it. A literal with a part that is worked out is
// built by that function.
func TestStatic(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string // lines of the dump
		init bool     // the package has a function that starts it
	}{
		{
			"an array of structs",
			"type pair struct {\n\thi, lo uint64\n}\n\nvar tab = [...]pair{{1, 2}, {0, 0}, {0xffffffffffffffff, 4}}\n",
			[]string{"global p_tab [3]p_pair = {{1:uint64, 2:uint64}, zero, {18446744073709551615:uint64, 4:uint64}}"},
			false,
		},
		{
			"a slice of strings is a view of a hidden array",
			"var names = []string{\"a\", \"\", \"bc\"}\n",
			[]string{"global p_names Slice = {&p_hidden_1, 3, 3}", "global p_hidden_1 [3]String = {{&str_1_data, 1}, zero, {&str_2_data, 2}}"},
			false,
		},
		{
			"keys, and arrays in arrays",
			"var grid = [3][2]int8{2: {1: -1}, 0: {5}}\n\ntype T struct {\n\ta int\n\tb [2]bool\n\tf float64\n}\n\nvar v = T{f: 1.5, b: [2]bool{true}}\n",
			[]string{"global p_grid [3][2]int8 = {{5:int8, zero}, zero, {zero, -1:int8}}", "global p_v p_T = {zero, {true, zero}, 1.5}"},
			false,
		},
		{
			"a slice of structs with slices in them",
			"type row struct {\n\tname string\n\tin []int\n}\n\nvar rows = []row{{\"x\", []int{1, 2}}, {name: \"y\"}}\n",
			[]string{"global p_rows Slice = {&p_hidden_2, 2, 2}", "global p_hidden_1 [2]int64 = {1, 2}",
				"global p_hidden_2 [2]p_row = {{{&str_1_data, 1}, {&p_hidden_1, 2, 2}}, {{&str_2_data, 1}, zero}}"},
			false,
		},
		{
			"all zero: nothing is written, and nothing runs",
			"var z = [4]int{}\n\ntype T struct{ a, b int }\n\nvar zt = T{0, 0}\n",
			[]string{"global p_z [4]int64\n", "global p_zt p_T\n"},
			false,
		},
		{
			"a call among the parts",
			"func one() int { return 1 }\n\nvar a = [2]int{one(), 2}\n",
			[]string{"global p_a [2]int64\n"},
			true,
		},
		{
			"the address of a variable among the parts",
			"var n int\n\ntype T struct {\n\tp *int\n\tk int\n}\n\nvar a = T{&n, 3}\n",
			[]string{"global p_a p_T\n"},
			true,
		},
		{
			"another variable among the parts",
			"var n = 4\n\nvar a = [2]int{n, 2}\n",
			[]string{"global p_a [2]int64\n", "global p_n int64 = 4"},
			true,
		},
		{
			"a value in an interface",
			"var a = [2]any{1, nil}\n",
			[]string{"global p_a [2]Interface\n"},
			true,
		},
		{
			"an empty slice literal is not nil: it is built",
			"var a = []int{}\n",
			[]string{"global p_a Slice\n"},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dump := lowerSource(t, "package p\n\n"+tt.src, lower.Options{})
			for _, want := range tt.want {
				if !strings.Contains(dump, want) {
					t.Errorf("the dump has no %q:\n%s", want, dump)
				}
			}
			if got := strings.Contains(dump, "func p_init("); got != tt.init {
				t.Errorf("a function that starts the package: %t, want %t\n%s", got, tt.init, dump)
			}
		})
	}
}
