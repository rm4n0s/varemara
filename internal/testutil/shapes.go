package testutil

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// A Shape is a block of SHAPES-native.md or of SHAPES-c.md (SPEC §22.4): a
// function in the format of LOWERED.md, and what the checked mode writes for it.
type Shape struct {
	Line     int // of the document
	Function string
	Code     string // "" for a function that has nothing beside it
}

// ReadShapes returns the blocks of the document at path, whose code is in blocks
// of the language given, and the block "around" with the types and the names that
// they use.
func ReadShapes(t testing.TB, path, language string) (around string, shapes []Shape) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	kind, text, start := "", "", 0
	for i, line := range strings.Split(string(data), "\n") {
		switch {
		case kind == "" && strings.HasPrefix(line, "```"):
			kind, text, start = line[3:], "", i+1
		case line != "```":
			text += line + "\n"
		case kind == "around":
			around, kind = text, ""
		case kind == "lowered":
			shapes, kind = append(shapes, Shape{Line: start, Function: text}), ""
		case kind == language:
			if len(shapes) == 0 || shapes[len(shapes)-1].Code != "" {
				t.Fatalf("%s:%d: a block of %s without a function", path, start, language)
			}
			shapes[len(shapes)-1].Code, kind = text, ""
		default:
			kind = ""
		}
	}
	if len(shapes) < 50 {
		t.Fatalf("%s has %d shapes", path, len(shapes))
	}
	return around, shapes
}

// Program returns the program with the function of the shape, its last one, and
// with what is around it.
func (s Shape) Program(t testing.TB, around string) *lower.Program {
	t.Helper()
	var types bytes.Buffer
	if err := lower.WriteFile(&types, &lower.Program{Types: lower.BuiltinStructs()}, source.NewSet()); err != nil {
		t.Fatal(err)
	}
	head := types.String()[:strings.LastIndex(types.String(), "end ")]
	text := head + around + s.Function
	var counts []string
	for _, word := range []string{"type ", "data ", "global ", "func "} {
		counts = append(counts, fmt.Sprint(strings.Count("\n"+text, "\n"+word)))
	}
	prog, _, err := lower.ReadFile("shape", strings.NewReader(text+"end "+strings.Join(counts, " ")+"\n"))
	if appErr, ok := errors.FromError(err); ok {
		t.Fatalf("line %d of the document: %v: %v", s.Line, err, appErr.Metadata)
	}
	return prog
}

// CheckShapesAreAll checks that every kind of statement, place and value that
// declarations, the file ir.go of the package lower, declares is in the function
// of a shape, and every operation.
func CheckShapesAreAll(t testing.TB, declarations, around string, shapes []Shape) {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), declarations, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, d := range parsed.Decls {
		// The method that makes a type a statement, a place or a value.
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv == nil || !slices.Contains([]string{"stmt", "place", "expr"}, f.Name.Name) {
			continue
		}
		if star, ok := f.Recv.List[0].Type.(*ast.StarExpr); ok {
			want = append(want, "*lower."+star.X.(*ast.Ident).Name)
		}
	}
	if len(want) < 20 {
		t.Fatalf("%s declares only %q", declarations, want)
	}
	for op := lower.Op(1); op.String() != lower.Op(0).String(); op++ {
		if op != lower.AddSat && op != lower.SubSat { // of vectors alone, which the checked mode has not
			want = append(want, operation(op))
		}
	}
	for op := lower.AtomicOp(1); op.String() != lower.AtomicOp(0).String(); op++ {
		want = append(want, "atomic "+op.String())
	}
	got := map[string]bool{}
	for _, s := range shapes {
		prog := s.Program(t, around)
		collect(reflect.ValueOf(prog.Funcs[len(prog.Funcs)-1].Body), got)
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("no block of the document has the %s", name)
		}
	}
}

// operation names an operation. Two of them are written alike.
func operation(op lower.Op) string { return fmt.Sprintf("operation %d (%v)", op, op) }

// collect notes what the statements and values in v are.
func collect(v reflect.Value, got map[string]bool) {
	switch v.Kind() {
	case reflect.Interface:
		collect(v.Elem(), got)
	case reflect.Slice:
		for i := range v.Len() {
			collect(v.Index(i), got)
		}
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		switch x := v.Interface().(type) {
		case lower.Stmt, lower.Place, lower.Expr:
			got[v.Type().String()] = true
			switch x := x.(type) {
			case *lower.Unary:
				got[operation(x.Op)] = true
			case *lower.Binary:
				got[operation(x.Op)] = true
			case *lower.Atomic:
				got["atomic "+x.Op.String()] = true
			}
			for i := range v.Elem().NumField() {
				collect(v.Elem().Field(i), got)
			}
		}
	}
}
