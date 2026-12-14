package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestMinMaxClear checks how the three built-in functions of SPEC §4.4 are
// lowered: min and max of integers are a variable and a comparison for
// each further argument, without a call, and the arguments are read from
// left to right (SPEC §7.1); clear of a map is a call of the runtime, and
// clear of a slice or of a dynamic array zeroes the bytes of its elements.
func TestMinMaxClear(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string // lines of the dump, in this order
		not  []string // text that the function does not have
	}{
		{
			"min of integers",
			"return min(a, b, 3)",
			[]string{"min = a", "if (b < min)", "min = b", "if (3 < min)", "min = 3"},
			[]string{"call"},
		},
		{
			"max of strings",
			"_ = max(s, \"x\")\n\treturn 0",
			[]string{"max = s"},
			[]string{"call main_"},
		},
		{
			"the arguments are read before a call",
			"return min(a, bump())",
			[]string{"t = a", "t_1 = call main_bump(ctx)", "min = t"},
			nil,
		},
		{
			"clear of a map",
			"clear(m)\n\treturn 0",
			[]string{"runtime_mapClear"},
			[]string{"runtime_memZero"},
		},
		{
			"clear of a slice",
			"clear(v)\n\treturn 0",
			[]string{"runtime_memZero"},
			[]string{"runtime_mapClear"},
		},
		{
			"clear of a dynamic array",
			"clear(d)\n\treturn 0",
			[]string{"runtime_memZero"},
			[]string{"runtime_mapClear"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package main\n\nfunc bump() int { return 1 }\n\n" +
				"func f(a, b int, s string, m map[int]int, v []int, d [dynamic]int) int {\n\t" + tt.body + "\n}\n"
			dump := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
			body := dump[strings.Index(dump, "func main_f("):]
			if end := strings.Index(body, "\n}\n"); end >= 0 {
				body = body[:end]
			}
			at := 0
			for _, line := range tt.want {
				i := strings.Index(body[at:], line)
				if i < 0 {
					t.Fatalf("no %q after the ones before it:\n%s", line, body)
				}
				at += i + len(line)
			}
			for _, text := range tt.not {
				if strings.Contains(body, text) {
					t.Errorf("the function has %q:\n%s", text, body)
				}
			}
		})
	}
}
