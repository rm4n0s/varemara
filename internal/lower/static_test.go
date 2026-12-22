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
			"the address of a variable of the package among the parts",
			"var n int\n\ntype T struct {\n\tp *int\n\tk int\n}\n\nvar a = T{&n, 3}\n",
			[]string{"global p_a p_T = {&p_n, 3}"},
			false,
		},
		{
			"the address of a variable as the whole value, of a table that comes later too",
			"type table struct {\n\tlo, hi uint16\n}\n\nvar Upper = &_upper\n\nvar _upper = table{65, 90}\n\nvar both = []*table{&_upper, nil, &_lower}\n\nvar _lower = table{97, 122}\n",
			[]string{"global p_Upper *p_table = &p__upper", "global p__upper p_table = {65:uint16, 90:uint16}",
				"global p_both Slice = {&p_hidden_1, 3, 3}", "global p_hidden_1 [3]*p_table = {&p__upper, zero, &p__lower}"},
			false,
		},
		{
			"a name with its table, in an array that is searched",
			"type table struct {\n\tn int\n}\n\ntype named struct {\n\tname string\n\ttab *table\n}\n\nvar a = table{1}\n\nvar list = [...]named{{\"a\", &a}, {\"none\", nil}}\n",
			[]string{"global p_list [2]p_named = {{{&str_1_data, 1}, &p_a}, {{&str_2_data, 4}, zero}}"},
			false,
		},
		{
			"the address of a literal, of an element and of a field is worked out",
			"type T struct {\n\ta int\n}\n\nvar arr [2]int\n\nvar t T\n\nvar p = &T{1}\n\nvar q = &arr[1]\n\nvar r = &t.a\n",
			[]string{"global p_p *p_T\n", "global p_q *int64\n", "global p_r *int64\n"},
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
			"an empty slice literal is not nil: a view of a hidden array without elements",
			"var a = []int{}\n\ntype T struct {\n\tlow []uint16\n\thigh []uint32\n}\n\nvar t = T{low: []uint16{}, high: []uint32{7}}\n",
			[]string{"global p_a Slice = {&p_hidden_1, zero, zero}", "global p_hidden_1 [0]int64\n",
				"global p_t p_T = {{&p_hidden_2, zero, zero}, {&p_hidden_3, 1, 1}}", "global p_hidden_2 [0]uint16\n", "global p_hidden_3 [1]uint32 = {7:uint32}"},
			false,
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

// TestStaticOfAnotherPackage: the address of a variable of another package,
// "&pkg.table", is a start value too, and the address of a field of one is not.
// covers: VR-2768
func TestStaticOfAnotherPackage(t *testing.T) {
	prog, _ := loadProgram(t, "../../testdata/run/21.7-table-address")
	data := map[string]bool{"main_p": true, "main_list": true, "main_alone": true, "main_field": false}
	found := 0
	for _, g := range prog.Globals {
		if want, ok := data[g.Symbol]; ok {
			found++
			if got := g.Init != nil; got != want {
				t.Errorf("%s has a start value: %t, want %t", g.Symbol, got, want)
			}
		}
	}
	if found != len(data) {
		t.Errorf("%d of %d variables are in the program", found, len(data))
	}
}

// TestOneCurve is TestLinker of Go's crypto/ecdh: a program that uses one of
// the curves has no code and no data of the others.
func TestOneCurve(t *testing.T) {
	prog, _ := loadProgram(t, "../../testdata/run/21.7-one-curve")
	consistent := false
	check := func(symbol string) {
		s := strings.ToLower(symbol)
		consistent = consistent || strings.Contains(s, "p256")
		for _, other := range []string{"p224", "p384", "p521", "x25519"} {
			if strings.Contains(s, other) {
				t.Errorf("a program that uses P-256 only has %s", symbol)
			}
		}
	}
	for _, f := range prog.Funcs {
		check(f.Symbol)
	}
	for _, g := range prog.Globals {
		check(g.Symbol)
	}
	if !consistent {
		t.Error("the program has nothing of P-256: the test is broken")
	}
}
