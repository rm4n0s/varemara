package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestStringExpressions checks the types of what a string gives (SPEC
// §5): its length (a constant for a constant), a byte, a part, and what
// the package unsafe makes of it; and which of them are constants or
// have an address.
func TestStringExpressions(t *testing.T) {
	const src = `package p

import "unsafe"

type Name string

const word = "hello"

var s string
var name Name
var buf [4]byte

var (
	e01 = len(s)
	e02 = len(word)
	e03 = len(name)
	e04 = s[0]
	e05 = word[1]
	e06 = name[2]
	e07 = s[1:3]
	e08 = word[1:]
	e09 = name[:2]
	e10 = "literal"[2:4]
	e11 = unsafe.String(&buf[0], 4)
	e12 = unsafe.StringData(s)
	e13 = len(word[1:])
	e14 = len("ab" + "cd")
	e15 = string('x')
)
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	want := map[string]string{
		"e01": "int",
		"e02": "int = 5",
		"e03": "int",
		"e04": "byte",
		"e05": "byte",
		"e06": "byte",
		"e07": "string",
		"e08": "string",
		"e09": "p.Name",
		"e10": "string",
		"e11": "string",
		"e12": "*byte",
		"e13": "int",
		"e14": "int = 4",
		"e15": `string = "x"`,
	}
	seen := 0
	for _, file := range res.Files() {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range d.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Values) != 1 {
					continue
				}
				name := vs.Names[0].Name
				wanted, listed := want[name]
				if !listed {
					continue
				}
				seen++
				tv := res.Info.Types[vs.Values[0]]
				got := tv.Type.String()
				if tv.Value != nil {
					got += " = " + tv.Value.ExactString()
				}
				if tv.Addressable() {
					got += " (has an address)"
				}
				if got != wanted {
					t.Errorf("%s = %s: %s, want %s", name, ExprString(vs.Values[0]), got, wanted)
				}
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d of the %d expressions were found", seen, len(want))
	}
}

// TestRangeVariables checks the types of the variables of range over a
// string and over an integer.
func TestRangeVariables(t *testing.T) {
	const src = `package p

type Count uint16

func f(s string, n int, small uint8, c Count) {
	for i1, r1 := range s {
		_, _ = i1, r1
	}
	for i2, r2 := range "literal" {
		_, _ = i2, r2
	}
	for i3 := range n {
		_ = i3
	}
	for i4 := range small {
		_ = i4
	}
	for i5 := range c {
		_ = i5
	}
	for i6 := range 10 {
		_ = i6
	}
	const typed int8 = 3
	for i7 := range typed {
		_ = i7
	}
	for i8 := range 'a' {
		_ = i8
	}
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	want := map[string]string{
		"i1": "int", "r1": "rune",
		"i2": "int", "r2": "rune",
		"i3": "int",
		"i4": "uint8",
		"i5": "p.Count",
		"i6": "int",
		"i7": "int8",
		"i8": "rune",
	}
	seen := map[string]bool{}
	for id, obj := range res.Info.Defs {
		wanted, listed := want[id.Name]
		if !listed || obj == nil {
			continue
		}
		seen[id.Name] = true
		if got := obj.Type().String(); got != wanted {
			t.Errorf("%s has the type %s, want %s", id.Name, got, wanted)
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("the variable %s is not declared", name)
		}
	}

	// A constant takes the type of a variable that exists.
	const assigned = `package p

func f() int8 {
	var k int8
	for k = range 100 {
	}
	return k
}
`
	res, diags = checkSource(t, assigned)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	found := false
	for e, tv := range res.Info.Types {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Value == "100" {
			found = true
			if tv.Type.String() != "int8" {
				t.Errorf("the constant 100 has the type %s, want int8", tv.Type)
			}
		}
	}
	if !found {
		t.Error("no type recorded for the constant 100")
	}
}
