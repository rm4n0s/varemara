package lower_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestLoopLimits: which loops have a limit, and which one (SPEC §22.9).
//
// covers: VR-2046 VR-2047 VR-3249
func TestLoopLimits(t *testing.T) {
	const none = -1
	tests := []struct {
		loop string
		want int64
	}{
		{"for range 16 {}", 16},
		{"for i := range count { use(i) }", 5},
		{"for i := range count - 9 { use(i) }", 0},
		{"for i := range n { use(i) }", none},
		{"for i := range uint8(200) { use(int(i)) }", 200},
		{"for i := range array { use(i) }", 7},
		{"for _, x := range array { use(x) }", 7},
		{"for i, x := range &array { use(i + x) }", 7},
		{"for i := range array[:] { use(i) }", none},
		{"for _, r := range \"four\" { use(int(r)) }", none},

		{"for i := 0; i < 10; i++ { use(i) }", 10},
		{"for i := 0; i <= 10; i++ { use(i) }", 11},
		{"for i := 0; i < 10; i += 3 { use(i) }", 4},
		{"for i := 0; i < 9; i += 3 { use(i) }", 3},
		{"for i := 0; i < count; i++ { use(i) }", 5},
		{"for i := 9; i > 0; i-- { use(i) }", 9},
		{"for i := 9; i >= 0; i -= 4 { use(i) }", 3},
		{"for i := 9; i >= 0; i += -4 { use(i) }", 3},
		{"for i := 5; i < 5; i++ { use(i) }", 0},
		{"for i := 5; i > 8; i-- { use(i) }", 0},
		{"for i := 0; i < 10; i++ { if i == n { break }; use(i) }", 10},
		{"for i := 0; i < 10; i++ { func() { use(i) }() }", 10},
		{"for i := uint8(0); i < 255; i++ { use(int(i)) }", 255},
		{"for i := -9223372036854775807; i < 9223372036854775807; i += 9223372036854775807 { use(i) }", 2},

		{"for i := 0; i < n; i++ { use(i) }", none},
		{"for i := n; i < 10; i++ { use(i) }", none},
		{"for i := 0; i < 10; i += n { use(i) }", none},
		{"for i := 0; i < 10; i-- { use(i) }", none},
		{"for i := 10; i > 0; i++ { use(i) }", none},
		{"for i := 0; i != 10; i++ { use(i) }", none},
		{"for i := 0; i < 10; i *= 2 { use(i) }", none},
		{"for i := 0; i < 10; { i++; use(i) }", none},
		{"for i := 0; ; i++ { use(i) }", none},
		{"for i := 0; n < 10; i++ { use(i) }", none},
		{"for i := 0; i < 10; n++ { use(i) }", none},
		{"for n < 10 { n++ }", none},
		// The variable is a small one, and wraps around in front of the limit.
		{"for i := uint8(0); i <= 255; i++ { use(int(i)) }", none},
		{"for i := uint8(0); i < 255; i += 2 { use(int(i)) }", none},
		{"for i := int8(0); i >= -128; i-- { use(int(i)) }", none},
		{"for i := uint(9); i >= 0; i-- { use(int(i)) }", none},
		{"for i := 1; i <= 9223372036854775807; i++ { use(i) }", none},
		// The body changes the variable, or could.
		{"for i := 0; i < 10; i++ { i = 3 }", none},
		{"for i := 0; i < 10; i++ { i-- }", none},
		{"for i := 0; i < 10; i++ { if n > 0 { i += n } }", none},
		{"for i := 0; i < 10; i++ { p := &i; *p = 0 }", none},
		{"for i := 0; i < 10; i++ { for i = range 3 {} }", none},
		{"for i := 0; i < 10; i++ { func() { i = 0 }() }", none},
		{"for i := number(0); i < 10; i++ { i.set() }", none},
	}
	var src strings.Builder
	src.WriteString("package main\n\nconst count = 5\n\nvar array [7]int\n\ntype number int\n\nfunc (n *number) set() { *n = 0 }\n\nfunc use(i int) {}\n\n")
	calls := ""
	for i, tt := range tests {
		fmt.Fprintf(&src, "func loop%d(n int) { %s }\n", i, strings.ReplaceAll(tt.loop, "; use", "\nuse"))
		calls += fmt.Sprintf("\tloop%d(1)\n", i)
	}
	src.WriteString("\nfunc main() {\n" + calls + "}\n")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	prog, _ := loadProgram(t, dir)
	seen := 0
	for _, f := range prog.Funcs {
		var i int
		if n, _ := fmt.Sscanf(f.Name, "main.loop%d", &i); n != 1 || strings.Contains(f.Name, "func") {
			continue
		}
		seen++
		got := int64(none - 1)
		lower.EachStmt(f.Body, func(s lower.Stmt) {
			if l, ok := s.(*lower.Loop); ok && got == none-1 { // the outer one comes first
				got = none
				if l.Limited {
					got = l.Limit
				}
			}
		})
		if got != tests[i].want {
			t.Errorf("%s: the limit is %d, want %d", tests[i].loop, got, tests[i].want)
		}
	}
	if seen != len(tests) {
		t.Errorf("%d of the %d functions were lowered", seen, len(tests))
	}
}
