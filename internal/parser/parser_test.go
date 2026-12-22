package parser

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const testdata = "../../testdata/parser"

// parse parses src and returns the tree and the diagnostics as the lines
// that Print writes, in the order they were found.
func parse(t testing.TB, name string, src []byte) (*ast.File, []string) {
	t.Helper()
	set := source.NewSet()
	file := set.Add(&source.File{Name: name, Content: src})
	var diags source.Diagnostics
	tree := ParseFile(file, &diags)
	var out strings.Builder
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	var lines []string
	if out.Len() > 0 {
		lines = strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	}
	return tree, lines
}

// golden compares the dump of every file that matches pattern with its
// .ast file. None of the files may have a diagnostic.
func golden(t *testing.T, pattern string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(testdata, pattern))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no file matches %s", pattern)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			tree, diags := parse(t, name, src)
			if len(diags) != 0 {
				t.Errorf("diagnostics:\n%s", strings.Join(diags, "\n"))
			}
			var buf bytes.Buffer
			if err := ast.Dump(&buf, tree); err != nil {
				t.Fatal(err)
			}
			goldenPath := strings.TrimSuffix(path, ".vare") + ".ast"
			if *update {
				if err := os.WriteFile(goldenPath, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("%v (run the test with -update to write it)", err)
			}
			if buf.String() != string(want) {
				t.Errorf("the tree of %s differs from %s:\n%s", name, goldenPath, buf.String())
			}
		})
	}
}

// malformed is one source text with the diagnostics it must give.
type malformed struct {
	name string
	src  string
	want []string
}

func checkMalformed(t *testing.T, tests []malformed) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, diags := parse(t, "t.vare", []byte(tt.src))
			if tree == nil {
				t.Fatal("no tree")
			}
			if strings.Join(diags, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
			// At most one diagnostic for a line.
			seen := map[string]bool{}
			for _, d := range diags {
				line := strings.Join(strings.SplitN(d, ":", 3)[:2], ":")
				if seen[line] {
					t.Errorf("two diagnostics at %s", line)
				}
				seen[line] = true
			}
			// A tree with errors can still be dumped.
			var buf bytes.Buffer
			if err := ast.Dump(&buf, tree); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGoldenDecls(t *testing.T) { golden(t, "decl-*.vare") }

func TestMalformedDecls(t *testing.T) {
	checkMalformed(t, []malformed{
		{"no package clause", "func f() {}\n", []string{"t.vare:1:1: expected 'package', found 'func'"}},
		{"empty file", "", []string{"t.vare:1:1: expected 'package', found end of file"}},
		{"package without a name", "package\n", []string{"t.vare:2:1: expected 'IDENT', found end of file"}},
		{"package that is a number", "package 5\nfunc f() {}\n", []string{"t.vare:1:9: expected 'IDENT', found 5"}},
		{"package named _", "package _\n", []string{"t.vare:1:9: invalid package name _"}},
		{"not a declaration", "package p\nx := 1\nfunc f() {}\n", []string{"t.vare:2:1: expected declaration, found x"}},
		{"import after a declaration", "package p\nvar x int\nimport \"fmt\"\n", []string{"t.vare:3:1: imports must appear before other declarations"}},
		{"import path that is a number", "package p\nimport 42\n", []string{"t.vare:2:8: import path must be a string"}},
		{"import without a path", "package p\nimport\nvar x int\n", []string{"t.vare:3:1: missing import path; require quoted string"}},
		{"var with nothing", "package p\nvar x\n", []string{"t.vare:2:5: missing variable type or initialization"}},
		{"const without a value", "package p\nconst c\n", []string{"t.vare:2:7: missing constant value"}},
		{"const with a type and no value in a group", "package p\nconst (\n\ta = 1\n\tb int\n)\n", []string{"t.vare:4:2: missing constant value"}},
		{"type without a type", "package p\ntype T\n", []string{"t.vare:2:7: expected type, found newline"}},
		{"embedded pointer to a pointer", "package p\ntype T struct {\n\t**Node\n}\n", []string{"t.vare:3:2: embedded field type cannot be a pointer to a pointer"}},
		{"embedded pointer to a package type and a pointer", "package p\ntype T struct {\n\t*pkg.Other\n\t**pkg.Other\n}\n", []string{"t.vare:4:2: embedded field type cannot be a pointer to a pointer"}},
		{"embedded slice", "package p\ntype T struct {\n\t[]int\n}\n", []string{"t.vare:3:2: embedded field type must be a type name or a pointer to one"}},
		{"embedded map", "package p\ntype T struct {\n\tmap[string]int\n}\n", []string{"t.vare:3:2: embedded field type must be a type name or a pointer to one"}},
		{"embedded function", "package p\ntype T struct {\n\tfunc()\n}\n", []string{"t.vare:3:2: embedded field type must be a type name or a pointer to one"}},
		{"embedded type in parentheses", "package p\ntype T struct {\n\t(Node)\n}\n", []string{"t.vare:3:2: cannot parenthesize embedded type"}},
		{"embedded pointer in parentheses", "package p\ntype T struct {\n\t*(Node)\n}\n", []string{"t.vare:3:2: cannot parenthesize embedded type"}},
		{"several names and no type", "package p\ntype T struct {\n\tA, B\n}\n", []string{"t.vare:3:6: expected type, found newline"}},
		{"struct field that is a number", "package p\ntype T struct {\n\t42\n\tx int\n}\n", []string{"t.vare:3:2: expected field name, found 42"}},
		{"missing closing brace of a struct", "package p\ntype T struct {\n\tx int\n", []string{"t.vare:4:1: expected '}', found end of file"}},
		{"map without a key", "package p\ntype M map[]int\n", []string{"t.vare:2:12: expected type, found ']'"}},
		{"type parameter without a constraint", "package p\ntype S[T,] struct{}\n", []string{"t.vare:2:8: type parameter needs a constraint"}},
		{"empty type parameter list of a function", "package p\nfunc f[]() {}\n", []string{"t.vare:2:8: empty type parameter list"}},
		{"method with type parameters", "package p\nfunc (s S) m[T any]() {}\n", []string{"t.vare:2:13: a method cannot have type parameters of its own"}},
		{"function without a name", "package p\nfunc () {}\n", []string{"t.vare:2:9: expected 'IDENT', found '{'"}},
		{"function without parameters", "package p\nfunc f {}\n", []string{"t.vare:2:8: expected '(', found '{'"}},
		{"missing comma between parameters", "package p\nfunc f(a int b int) {}\n", []string{"t.vare:2:14: missing ',' in parameter list"}},
		{"parameter list ended by a newline", "package p\nfunc f(a int\n) {}\n", []string{"t.vare:2:13: missing ',' before newline in parameter list"}},
		{"mixed named and unnamed parameters", "package p\nfunc f(a int, string) {}\n", []string{"t.vare:2:15: mixed named and unnamed parameters"}},
		{"default value without a name", "package p\nfunc f(int = 1) {}\n", []string{"t.vare:2:14: a parameter with a default value needs a name"}},
		{"grows without a tag", "package p\nfunc f() grows {}\n", []string{"t.vare:2:16: expected tag name after grows, found '{'"}},
		{"grows before cant", "package p\nfunc f() grows A cant B {}\n", []string{"t.vare:2:18: cant must come before grows"}},
		{"cant twice", "package p\nfunc f() cant A cant B {}\n", []string{"t.vare:2:17: cant is written twice"}},
		{"tag list ending in a comma", "package p\nfunc f() cant A, {}\n", []string{"t.vare:2:18: expected tag name, found '{'"}},
		{"directive that is not above a declaration", "package p\n\n//vare:packed\n\ntype T struct{}\n", []string{"t.vare:3:1: directive is not directly above a declaration"}},
		{"directive at the end of the file", "package p\n//vare:nostep\n", []string{"t.vare:2:1: directive is not directly above a declaration"}},
		{"line //vare:build under the package clause", "package p\n\n//vare:build linux\nfunc f()\n\n//vare:build linux\n", []string{"t.vare:3:1: the line //vare:build is not before the package clause", "t.vare:6:1: the line //vare:build is not before the package clause"}},
		{"directive over a line //vare:build", "//vare:hosted\n\n//vare:build linux\n\npackage p\n", []string{"t.vare:1:1: directive is not directly above a declaration"}},
		{"directive on an import", "package p\nimport (\n\t//vare:packed\n\t\"fmt\"\n)\n", []string{"t.vare:3:2: directive is not directly above a declaration"}},
		{"interface element that is a number", "package p\ntype I interface {\n\t42\n}\n", []string{"t.vare:3:2: expected type, found 42"}},
		{"several mistakes, each reported once", "package p\nvar x\nconst c\ntype T\nfunc f(a int b int) {}\n", []string{
			"t.vare:2:5: missing variable type or initialization",
			"t.vare:3:7: missing constant value",
			"t.vare:4:7: expected type, found newline",
			"t.vare:5:14: missing ',' in parameter list",
		}},
	})
}

func TestGoldenExprs(t *testing.T) { golden(t, "expr-*.vare") }

func TestMalformedExprs(t *testing.T) {
	// The tests are lines of a file that starts with "package p".
	tests := []malformed{
		{"no operand", "var x =", []string{"t.vare:3:1: expected operand, found end of file"}},
		{"operator without an operand", "var x = 1 + / 2", []string{"t.vare:2:13: expected operand, found '/'"}},
		{"operator at the end", "var x = a *", []string{"t.vare:3:1: expected operand, found end of file"}},
		{"keyword as an operand", "var x = else", []string{"t.vare:2:9: expected operand, found 'else'"}},
		{"missing closing parenthesis", "var x = (1 + 2", []string{"t.vare:2:15: expected ')', found newline"}},
		{"empty parentheses", "var x = ()", []string{"t.vare:2:10: expected operand, found ')'"}},
		{"empty index", "var x = a[]", []string{"t.vare:2:11: expected operand, found ']'"}},
		{"missing closing bracket", "var x = a[1", []string{"t.vare:2:12: expected ']', found newline"}},
		{"slice without the middle index", "var x = a[1::3]", []string{"t.vare:2:12: middle index required in 3-index slice"}},
		{"slice without the final index", "var x = a[1:2:]", []string{"t.vare:2:14: final index required in 3-index slice"}},
		{"four indexes", "var x = a[1:2:3:4]", []string{"t.vare:2:16: expected ']', found ':'"}},
		{"selector that is not a name", "var x = a.+b", []string{"t.vare:2:11: expected selector or type assertion, found '+'"}},
		{"selector at the end", "var x = a.", []string{"t.vare:3:1: expected selector or type assertion, found end of file"}},
		{"type assertion without a type", "var x = a.()", []string{"t.vare:2:12: expected type, found ')'"}},
		{"missing comma between arguments", "var x = f(a b)", []string{"t.vare:2:13: missing ',' in argument list"}},
		{"argument list ended by a newline", "var x = f(a\n)", []string{"t.vare:2:12: missing ',' before newline in argument list"}},
		{"missing closing parenthesis of a call", "var x = f(a", []string{"t.vare:2:12: missing ',' before newline in argument list"}},
		{"argument after ...", "var x = f(a..., b)", []string{"t.vare:2:12: ... can only follow the last argument of a call"}},
		{"missing comma between elements", "var x = T{1 2}", []string{"t.vare:2:13: missing ',' in composite literal"}},
		{"literal ended by a newline", "var x = T{1\n}", []string{"t.vare:2:12: missing ',' before newline in composite literal"}},
		{"type of a literal in parentheses", "var x = (T){1}", []string{"t.vare:2:10: cannot parenthesize type in composite literal"}},
		{"try without a call", "var x = try y", []string{"t.vare:2:13: the operand of try must be a call, as in try f(x)"}},
		{"try of a negated call", "var x = try -f()", []string{"t.vare:2:13: the operand of try must be a call, as in try f(x)"}},
		{"try of a selector of a call", "var x = try f().n", []string{"t.vare:2:13: the operand of try must be a call, as in try f(x)"}},
		{"try of a call in parentheses", "var x = try (f())", []string{"t.vare:2:13: the operand of try must be a call, as in try f(x)"}},
		{"route without a step after ->", "var x = a->", []string{"t.vare:3:1: expected 'IDENT', found end of file"}},
		{"route with a number as a step", "var x = a->5", []string{"t.vare:2:12: expected 'IDENT', found 5"}},
		{"route that starts with a call", "var x = f()->g", []string{"t.vare:2:9: a step of a route is a name or Type.Name"}},
		{"route that starts with three names", "var x = a.b.c->d", []string{"t.vare:2:9: a step of a route is a name or Type.Name"}},
		{"route with a tag in the middle", "var x = a->b.c.T->d", []string{"t.vare:2:16: only the last step of a route ends with a tag; the others are a name or Type.Name"}},
		{"route that starts with the function literal of a method", "var x = T.m.func1->d", nil},
		{"route with the function literal of a method in the middle", "var x = a->T.m.func1->d.Tag", nil},
		{"route that ends with the function literal of a method and its tag", "var x = a->T.m.func2.Tag", nil},
		{"route with a tag after the function literal of a method in the middle", "var x = a->T.m.func1.Tag->d", []string{"t.vare:2:22: only the last step of a route ends with a tag; the others are a name or Type.Name"}},
		{"route with a name after the tag of a function literal", "var x = a->T.m.func1.Tag.More", []string{"t.vare:2:26: the last step of a route is at most Type.Name.Tag"}},
		{"route whose third name only looks like a function literal", "var x = a->T.m.func0->d", []string{"t.vare:2:16: only the last step of a route ends with a tag; the others are a name or Type.Name"}},
		{"route with too many names at the end", "var x = a->b.c.T.u", []string{"t.vare:2:18: the last step of a route is at most Type.Name.Tag"}},
		{"route with an index", "var x = a->b[0]->c", []string{"t.vare:2:13: expected ';', found '['"}},
		{"function literal without parameters", "var x = func {}", []string{"t.vare:2:14: expected '(', found '{'"}},
		{"default value in the middle of an expression", "var x = f(a = 1)", []string{"t.vare:2:13: missing ',' in argument list"}},
		{"an expression and a mistake on each line", "var x = (1\nvar y = a[]\nvar z = try w", []string{
			"t.vare:2:11: expected ')', found newline",
			"t.vare:3:11: expected operand, found ']'",
			"t.vare:4:13: the operand of try must be a call, as in try f(x)",
		}},
	}
	for i := range tests {
		tests[i].src = "package p\n" + tests[i].src + "\n"
	}
	checkMalformed(t, tests)
}

// TestPrecedence writes the tree of an expression back with parentheses around every operation.
// covers: VR-2292
func TestPrecedence(t *testing.T) {
	tests := []struct{ src, want string }{
		{"a + b * c", "(a + (b * c))"},
		{"a * b + c", "((a * b) + c)"},
		{"a - b - c", "((a - b) - c)"},
		{"a || b && c == d + e * f", "(a || (b && (c == (d + (e * f)))))"},
		{"a * b / c % d << e >> f & g &^ h", "(((((((a * b) / c) % d) << e) >> f) & g) &^ h)"},
		{"a + b - c | d ^ e", "((((a + b) - c) | d) ^ e)"},
		{"a == b != c < d <= e > f >= g", "((((((a == b) != c) < d) <= e) > f) >= g)"},
		{"a && b || c && d", "((a && b) || (c && d))"},
		{"-a + b", "((-a) + b)"},
		{"-a.b", "(-a.b)"},
		{"!a == b", "((!a) == b)"},
		{"*p + 1", "((*p) + 1)"},
		{"&a.b", "(&a.b)"},
		{"^a & b", "((^a) & b)"},
		{"try f() + 1", "((try f()) + 1)"},
		{"1 + try f() * 2", "(1 + ((try f()) * 2))"},
		{"-try f()", "(-(try f()))"},
		{"!try ok()", "(!(try ok()))"},
		{"try f().g()", "(try f().g())"},
		{"-x.y[1]", "(-x.y[1])"},
		{"a + b(c) * d[e]", "(a + (b(c) * d[e]))"},
		{"(a + b) * c", "((a + b) * c)"},
		{"a << b + c", "((a << b) + c)"},
		{"a < b + c", "(a < (b + c))"},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			tree, diags := parse(t, "t.vare", []byte("package p\nvar x = "+tt.src+"\n"))
			if len(diags) != 0 {
				t.Fatalf("diagnostics: %q", diags)
			}
			value := tree.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
			if got := parenthesized(value); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

// parenthesized writes the expressions that TestPrecedence uses.
func parenthesized(x ast.Expr) string {
	switch x := x.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.BasicLit:
		return x.Value
	case *ast.BinaryExpr:
		return "(" + parenthesized(x.X) + " " + x.Op.String() + " " + parenthesized(x.Y) + ")"
	case *ast.UnaryExpr:
		return "(" + x.Op.String() + parenthesized(x.X) + ")"
	case *ast.StarExpr:
		return "(*" + parenthesized(x.X) + ")"
	case *ast.TryExpr:
		return "(try " + parenthesized(x.X) + ")"
	case *ast.ParenExpr:
		return parenthesized(x.X)
	case *ast.SelectorExpr:
		return parenthesized(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		args := make([]string, len(x.Args))
		for i, a := range x.Args {
			args[i] = parenthesized(a)
		}
		return parenthesized(x.Fun) + "(" + strings.Join(args, ", ") + ")"
	case *ast.IndexExpr:
		return parenthesized(x.X) + "[" + parenthesized(x.Indices[0]) + "]"
	}
	return "?"
}

func TestGoldenStmts(t *testing.T) { golden(t, "stmt-*.vare") }

// TestTour parses the examples of SPEC §3.1 to §3.10.
func TestTour(t *testing.T) { golden(t, "tour-*.vare") }

func TestMalformedStmts(t *testing.T) {
	// The tests are the lines of the body of a function: the first one is
	// line 3 of the file.
	tests := []malformed{
		{"not a statement", "else", []string{"t.vare:3:1: expected statement, found 'else'"}},
		{"closing parenthesis", ")", []string{"t.vare:3:1: expected statement, found ')'"}},
		{"two expressions", "a, b", []string{"t.vare:3:1: expected 1 expression"}},
		{"two statements on a line", "x := 1 y := 2", []string{"t.vare:3:8: expected ';', found y"}},
		{"assignment without a right side", "x =\ny = 2", []string{"t.vare:4:3: expected ';', found '='"}},
		{"label on an expression", "a.b: f()", []string{"t.vare:3:4: illegal label declaration"}},
		{"if without a condition", "if {\n}", []string{"t.vare:3:4: missing condition in if statement"}},
		{"if with a statement only", "if x := 1; {\n}", []string{"t.vare:3:10: missing condition in if statement"}},
		{"if with an assignment", "if x = 1 {\n}", []string{"t.vare:3:4: expected boolean expression, found assignment (missing parentheses around composite literal?)"}},
		{"if with var", "if var x = 1; x {\n}", []string{"t.vare:3:4: var declaration not allowed in if initializer"}},
		{"if with the brace on the next line", "if x\n{\n}", []string{"t.vare:3:5: unexpected newline, expecting { after if clause"}},
		{"if with a composite literal", "if p == Point{1, 2} {\n}", []string{"t.vare:3:15: expected 1 expression"}},
		{"else without a block", "if x {\n} else f()", []string{"t.vare:4:8: expected if statement or block, found f"}},
		{"else on its own line", "if x {\n}\nelse {\n}", []string{"t.vare:5:1: expected statement, found 'else'"}},
		{"for without a body", "for i := 0; i < n; i++\nf()", []string{"t.vare:3:23: expected '{', found newline"}},
		{"for with one semicolon", "for i := 0; i < n {\n\tf()\n}\ng()", []string{"t.vare:3:19: expected ';', found '{'"}},
		{"for with three range variables", "for a, b, c := range s {\n}", []string{"t.vare:3:11: expected at most 2 expressions"}},
		{"for with a declaration as its condition", "for x := 1 {\n}", []string{"t.vare:3:5: expected boolean or range expression, found assignment (missing parentheses around composite literal?)"}},
		{"range in an assignment", "x := range s", []string{"t.vare:3:6: expected operand, found 'range'"}},
		{"switch with a statement before the first case", "switch x {\n\tf()\ncase 1:\n\tg()\n}", []string{"t.vare:4:2: expected case or default, found f"}},
		{"switch with an assignment", "switch x = 1 {\n}", []string{"t.vare:3:8: expected switch expression, found assignment (missing parentheses around composite literal?)"}},
		{"case without a colon", "switch x {\ncase 1\n\tf()\n}", []string{"t.vare:4:7: expected ':', found newline"}},
		{"case outside a switch", "case 1:", []string{"t.vare:3:1: expected statement, found 'case'"}},
		{"default outside a switch", "f()\ndefault:\ng()", []string{"t.vare:4:1: expected statement, found 'default'"}},
		{"type switch with =", "switch v = x.(type) {\n}", []string{"t.vare:3:10: expected ':=', found '='"}},
		{"x.(type) in an expression", "v := x.(type)", []string{"t.vare:3:8: x.(type) can only be the header of a type switch"}},
		{"x.(type) in a condition", "if x.(type) {\n}\nswitch y.(type) {\n}\nf(z.(type))", []string{
			"t.vare:3:6: x.(type) can only be the header of a type switch",
			"t.vare:7:5: x.(type) can only be the header of a type switch",
		}},
		{"defer without a call", "defer x", []string{"t.vare:3:7: expression in defer must be a function call"}},
		{"defer with parentheses", "defer (f())", []string{"t.vare:3:7: expression in defer must not be parenthesized"}},
		{"defer with try", "defer try f()", []string{"t.vare:3:7: expression in defer must be a function call"}},
		{"break with a number", "for {\n\tbreak 1\n}", []string{"t.vare:4:8: expected ';', found 1"}},
		{"fallthrough with a label", "fallthrough next", []string{"t.vare:3:13: expected ';', found next"}},
		{"fail without anything", "fail\n", []string{"t.vare:5:1: expected operand, found '}'"}},
		{"fail with a pair before the message", "fail NotFound(path: p, \"no such file\")", []string{"t.vare:3:15: the message of an error comes first: fail Tag(\"message\", key: value)"}},
		{"fail with two values before the pair", "fail NotFound(text, p, path: p)", []string{"t.vare:3:21: expected key: value"}},
		{"fail with a value that has no key", "fail NotFound(\"no such file\", p)", []string{"t.vare:3:31: expected key: value"}},
		{"fail with a key that is not a name", "fail NotFound(\"no such file\", a.b: p)", []string{"t.vare:3:31: the key of a pair is a name"}},
		{"fail with a string as a key", "fail NotFound(\"no such file\", \"path\": p)", []string{"t.vare:3:31: the key of a pair is a name"}},
		{"fail with ...", "fail NotFound(\"no such file\", path: p...)", []string{"t.vare:3:38: unexpected ... in fail"}},
		{"fail with something after the tag", "fail NotFound(\"no such file\").x", []string{"t.vare:3:30: expected ';', found '.'"}},
		{"fail with a missing comma", "fail NotFound(\"no such file\" path: p)", []string{"t.vare:3:30: missing ',' in argument list"}},
		{"grow without a tag", "grow (a: 1)", []string{"t.vare:3:6: expected tag name after grow, found '('"}},
		{"grow without parentheses", "grow Damaged", []string{"t.vare:3:13: expected '(', found newline"}},
		{"grow with a message", "grow Damaged(\"hurt\", hp: 1)", []string{"t.vare:3:14: an outcome has no message: grow Tag(key: value)"}},
		{"grow with a value that has no key", "grow Damaged(o.hp)", []string{"t.vare:3:14: expected key: value"}},
		{"grow of a selector", "grow o.Damaged(hp: 1)", []string{"t.vare:3:7: expected '(', found '.'"}},
		{"resume without a place", "resume {\n}", []string{"t.vare:3:8: missing place in resume statement"}},
		{"resume without a block", "resume p\nf()", []string{"t.vare:3:9: expected '{', found newline"}},
		{"missing closing brace of a block", "if x {\n\tf()\n", []string{"t.vare:7:1: expected '}', found end of file"}},
		{"a mistake does not hide the next statements", "x := )\ny := 2 3\nfail\n", []string{
			"t.vare:3:6: expected operand, found ')'",
			"t.vare:4:8: expected ';', found 3",
			"t.vare:7:1: expected operand, found '}'",
		}},
	}
	for i := range tests {
		tests[i].src = "package p\nfunc f() {\n" + tests[i].src + "\n}\n"
	}
	checkMalformed(t, tests)
}

// TestRecovery checks that the statements after a mistake are still in the
// tree (the parser goes on at the next statement of the same block).
func TestRecovery(t *testing.T) {
	src := `package p

func f() {
	a()
	x := (1 + ] 2
	b()
	if y {
		c()
		z := := 3
		d()
	}
	e()
}

func g() {
	h()
}
`
	tree, diags := parse(t, "t.vare", []byte(src))
	want := []string{
		"t.vare:5:12: expected operand, found ']'",
		"t.vare:9:8: expected operand, found ':='",
	}
	if strings.Join(diags, "\n") != strings.Join(want, "\n") {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(want, "\n"))
	}
	var calls []string
	ast.Inspect(tree, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok {
				calls = append(calls, id.Name)
			}
		}
		return true
	})
	if got := strings.Join(calls, " "); got != "a b c d e h" {
		t.Errorf("calls in the tree: %s, want a b c d e h", got)
	}
	if len(tree.Decls) != 2 {
		t.Errorf("%d declarations, want 2", len(tree.Decls))
	}
}

func TestFileFields(t *testing.T) {
	src := "// Package doc.\npackage p\n\nimport \"a\"\nimport (\n\t\"b\"\n\tc \"c\"\n)\n\n// trailing\n"
	tree, diags := parse(t, "t.vare", []byte(src))
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %q", diags)
	}
	if tree.Name.Name != "p" || tree.Doc == nil || tree.Doc.List[0].Text != "// Package doc." {
		t.Errorf("name = %q, doc = %v", tree.Name.Name, tree.Doc)
	}
	var paths []string
	for _, imp := range tree.Imports {
		paths = append(paths, imp.Path.Value)
	}
	if got := strings.Join(paths, " "); got != `"a" "b" "c"` {
		t.Errorf("imports = %s", got)
	}
	if len(tree.Comments) != 2 {
		t.Errorf("%d comment groups, want 2", len(tree.Comments))
	}
	if !tree.FileStart.IsValid() || tree.FileEnd != tree.FileStart+source.Pos(len(src)) {
		t.Errorf("file range = [%d, %d)", tree.FileStart, tree.FileEnd)
	}
}

// TestBrokenFiles parses every prefix of every test file, and every test
// file with one byte taken out: the parser must end, without a panic, and
// must return a tree that can be walked.
func TestBrokenFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(testdata, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			check := func(kind string, at int, broken []byte) {
				tree, _ := parse(t, name, broken)
				if tree == nil {
					t.Fatalf("%s at %d: no tree", kind, at)
				}
				ast.Inspect(tree, func(ast.Node) bool { return true })
			}
			for i := range src {
				check("prefix", i, src[:i])
				without := append(append([]byte{}, src[:i]...), src[i+1:]...)
				check("deletion", i, without)
			}
		})
	}
}

// TestNesting checks that a file nested more deeply than the parser accepts
// gives one diagnostic and a tree, and that one just below the limit is
// parsed.
func TestNesting(t *testing.T) {
	tests := []struct {
		name string
		src  func(n int) string
		// levels is how many levels of nesting one repetition costs.
		levels int
	}{
		{"parentheses", func(n int) string { return "var x = " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n) }, 3},
		{"unary operators", func(n int) string { return "var x = " + strings.Repeat("!", n) + "x" }, 1},
		{"binary operators", func(n int) string { return "var x = 1" + strings.Repeat(" + 1", n) }, 1},
		{"pointers", func(n int) string { return "var x " + strings.Repeat("*", n) + "T" }, 1},
		{"slices", func(n int) string { return "var x " + strings.Repeat("[]", n) + "T" }, 1},
		{"literals", func(n int) string { return "var x = T" + strings.Repeat("{", n) + strings.Repeat("}", n) }, 1},
		{"selectors", func(n int) string { return "var x = a" + strings.Repeat(".b", n) }, 1},
		{"the types of an interface", func(n int) string { return "type T interface{ int" + strings.Repeat(" | int", n) + " }" }, 1},
		{"the types of a constraint", func(n int) string { return "func f[T ~int" + strings.Repeat(" | ~int", n) + "]() {}" }, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			under := maxNestLev/tt.levels - 10
			tree, diags := parse(t, "t.vare", []byte("package p\n"+tt.src(under)+"\n"))
			if len(diags) != 0 {
				t.Errorf("%d repetitions: diagnostics %q", under, diags)
			}
			if len(tree.Decls) != 1 {
				t.Errorf("%d repetitions: %d declarations", under, len(tree.Decls))
			}

			over := maxNestLev + 10
			tree, diags = parse(t, "t.vare", []byte("package p\nvar before int\n"+tt.src(over)+"\n"))
			if len(diags) != 1 || !strings.HasSuffix(diags[0], ": exceeded max nesting depth") {
				t.Errorf("%d repetitions: diagnostics %q", over, diags)
			}
			if tree == nil || tree.Name.Name != "p" || len(tree.Decls) != 1 {
				t.Errorf("%d repetitions: the tree does not hold what was parsed before", over)
			}
		})
	}
}

// TestNestingOfStars: the stars of an embedded field are a mistake each time and
// count as levels all the same, so that many of them do not take the stack.
func TestNestingOfStars(t *testing.T) {
	src := "package p\nvar before int\ntype T struct {\n\t" + strings.Repeat("*", maxNestLev+10) + "U\n}\n"
	tree, diags := parse(t, "t.vare", []byte(src))
	if len(diags) != 2 || !strings.HasSuffix(diags[0], ": embedded field type cannot be a pointer to a pointer") || !strings.HasSuffix(diags[1], ": exceeded max nesting depth") {
		t.Errorf("diagnostics %q", diags)
	}
	if len(tree.Decls) != 1 {
		t.Errorf("%d declarations, want the one before", len(tree.Decls))
	}
}

// TestPositions parses every test file and checks, for each node of its
// tree, that it starts before it ends and that it lies inside its parent.
func TestPositions(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(testdata, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 20 {
		t.Fatalf("%d test files, want at least 20", len(files))
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			set := source.NewSet()
			file := set.Add(&source.File{Name: name, Content: src})
			var diags source.Diagnostics
			tree := ParseFile(file, &diags)
			if diags.Len() != 0 {
				t.Fatalf("%d diagnostics", diags.Len())
			}

			var stack []ast.Node
			count := 0
			ast.Inspect(tree, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				count++
				where := func() string { return fmt.Sprintf("%T at %s", n, set.Position(n.Pos())) }
				if !n.Pos().IsValid() || !n.End().IsValid() {
					t.Errorf("%s: no position (Pos %d, End %d)", where(), n.Pos(), n.End())
				}
				if n.Pos() < tree.FileStart || n.End() > tree.FileEnd {
					t.Errorf("%s: [%d,%d) is outside the file [%d,%d)", where(), n.Pos(), n.End(), tree.FileStart, tree.FileEnd)
				}
				// The one node without text is the empty statement that a
				// label just before "}" is put on.
				if e, ok := n.(*ast.EmptyStmt); (!ok || !e.Implicit) && n.Pos() >= n.End() {
					t.Errorf("%s: Pos %d is not before End %d", where(), n.Pos(), n.End())
				}
				if len(stack) > 0 {
					parent := stack[len(stack)-1]
					switch n.(type) {
					case *ast.CommentGroup, *ast.Directive:
						// A doc comment and a directive stand above their
						// declaration.
					default:
						if n.Pos() < parent.Pos() || n.End() > parent.End() {
							t.Errorf("%s: [%d,%d) is outside its parent %T [%d,%d)", where(), n.Pos(), n.End(), parent, parent.Pos(), parent.End())
						}
					}
				}
				stack = append(stack, n)
				return true
			})
			if len(stack) != 0 {
				t.Errorf("Inspect left %d nodes open", len(stack))
			}
			if count < 10 {
				t.Errorf("only %d nodes", count)
			}
		})
	}
}

// TestParseImports reads the head of a file: every import before the first
// other declaration, whatever stands after it, and no mistake is reported.
func TestParseImports(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"none", "package p\n\nfunc f() {}\n", nil},
		{"one", "package p\n\nimport \"fmt\"\n\nfunc f() {}\n", []string{"fmt"}},
		{"a group, with names and comments", "// Package p.\npackage p\n\nimport (\n\t\"b\" // b\n\n\tx \"a/c\"\n\t_ \"d\"\n)\n", []string{"b", "a/c", "d"}},
		{"several declarations", "package p\n\nimport \"a\"\nimport (\n\t\"b\"\n)\nvar x int\n", []string{"a", "b"}},
		{"not one that stands too late", "package p\n\nimport \"a\"\n\nvar x int\n\nimport \"b\"\n", []string{"a"}},
		{"a mistake behind the imports", "package p\n\nimport \"a\"\n\nfunc ( {\n", []string{"a"}},
		{"a mistake in the imports", "package p\n\nimport (\n\tfmt\n\t\"b\"\n)\n", []string{"b"}},
		{"no package clause", "import \"a\"\n", []string{"a"}},
		{"an empty file", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := source.NewSet().Add(&source.File{Name: "t.vare", Content: []byte(tt.src)})
			if got := ParseImports(file); !slices.Equal(got, tt.want) {
				t.Errorf("imports %q, want %q", got, tt.want)
			}
		})
	}
}
