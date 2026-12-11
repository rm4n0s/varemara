package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestErrorCalls checks which calls of functions that can fail have
// their error as their last value, and what type each such call and each
// try has (SPEC §9.1).
func TestErrorCalls(t *testing.T) {
	const src = `package a

func none() cant              {}
func one() int cant           { return 1 }
func two() (int, string) cant { return 1, "a" }
func plain() int              { return 1 }

var top, topErr = one()

func use() cant {
	v, err := one()
	a, b, err2 := two()
	err3 := none()
	_ = none()
	_, _ = one()
	c, err4 := 5, none()
	var d, err5 = one()
	var err6 error = none()
	v, err = one()
	try none()
	w := try one()
	x, y := try two()
	z := plain() + try one()
	f := one
	g, err7 := f()
	h := try f()
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, err, a, b, err2, err3, c, err4, d, err5, err6, w, x, y, z, g, err7
	_ = h
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	qf := func(*Package) string { return "" }
	// The file is the first of its set: a position is an offset from 1.
	lineOf := func(pos source.Pos) int { return 1 + strings.Count(src[:int(pos)-1], "\n") }
	var withError, tried []string
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				sig, _ := res.Info.TypeOf(n.Fun).(*Signature)
				if sig == nil || !sig.Cant() {
					return true
				}
				if res.Info.ErrorCalls[n] {
					withError = append(withError, lineText(lineOf(n.Pos()), ExprString(n)+" "+TypeString(res.Info.TypeOf(n), qf)))
				}
			case *ast.TryExpr:
				typ := "nothing"
				if tv, ok := res.Info.Types[n]; ok && tv.Type != nil {
					typ = TypeString(tv.Type, qf)
				}
				tried = append(tried, lineText(lineOf(n.Pos()), ExprString(n)+" "+typ))
			}
			return true
		})
	}
	sort.Strings(withError)
	sort.Strings(tried)
	wantError := []string{
		"08 one() (int, error)",
		"11 one() (int, error)",
		"12 two() (int, string, error)",
		"13 none() error",
		"14 none() error",
		"15 one() (int, error)",
		"16 none() error",
		"17 one() (int, error)",
		"18 none() error",
		"19 one() (int, error)",
		"25 f() (int, error)",
	}
	wantTried := []string{
		"20 try none() ()",
		"21 try one() int",
		"22 try two() (int, string)",
		"23 try one() int",
		"26 try f() int",
	}
	if strings.Join(withError, "\n") != strings.Join(wantError, "\n") {
		t.Errorf("calls with their error:\n%s\nwant:\n%s", strings.Join(withError, "\n"), strings.Join(wantError, "\n"))
	}
	if strings.Join(tried, "\n") != strings.Join(wantTried, "\n") {
		t.Errorf("tries:\n%s\nwant:\n%s", strings.Join(tried, "\n"), strings.Join(wantTried, "\n"))
	}
}

// lineText puts a line number of two digits in front of text, so that a
// sorted list is in the order of the source.
func lineText(line int, text string) string {
	return string(rune('0'+line/10)) + string(rune('0'+line%10)) + " " + text
}
