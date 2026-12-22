package amd64_test

import (
	"bytes"
	"encoding/hex"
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

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/source"
)

const shapesDocument = "../../../docs/qualification/SHAPES-native.md"

// A shape is a block of SHAPES-native.md: a function in the format of
// LOWERED.md, and all the instructions that the checked mode writes for it.
type shape struct {
	line     int // of the document
	function string
	code     string
}

// readShapes returns the shapes of the document, and the block "around" with
// the types and the names that they use.
func readShapes(t *testing.T) (around string, shapes []shape) {
	t.Helper()
	data, err := os.ReadFile(shapesDocument)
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
			shapes, kind = append(shapes, shape{line: start, function: text}), ""
		case kind == "asm":
			if len(shapes) == 0 || shapes[len(shapes)-1].code != "" {
				t.Fatalf("line %d: instructions without a function", start)
			}
			shapes[len(shapes)-1].code, kind = text, ""
		default:
			kind = ""
		}
	}
	return around, shapes
}

// program returns the program with the function of a shape and what is around
// it.
func program(t *testing.T, around string, s shape) *lower.Program {
	t.Helper()
	var types bytes.Buffer
	if err := lower.WriteFile(&types, &lower.Program{Types: lower.BuiltinStructs()}, source.NewSet()); err != nil {
		t.Fatal(err)
	}
	head := types.String()[:strings.LastIndex(types.String(), "end ")]
	text := head + around + s.function
	var counts []string
	for _, word := range []string{"type ", "data ", "global ", "func "} {
		counts = append(counts, fmt.Sprint(strings.Count("\n"+text, "\n"+word)))
	}
	prog, _, err := lower.ReadFile("shape", strings.NewReader(text+"end "+strings.Join(counts, " ")+"\n"))
	if appErr, ok := errors.FromError(err); ok {
		t.Fatalf("line %d of the document: %v: %v", s.line, err, appErr.Metadata)
	}
	return prog
}

// A named is a table of symbols by the names that the document has for them.
type named struct{ names []string }

func (n *named) Symbol(x any) int32 {
	name := amd64.FeaturesFunc
	switch x := x.(type) {
	case *lower.Func:
		name = x.Symbol
	case *lower.Global:
		name = x.Symbol
	case *lower.Data:
		name = x.Symbol
	}
	if i := slices.Index(n.names, name); i >= 0 {
		return int32(i)
	}
	n.names = append(n.names, name)
	return int32(len(n.names) - 1)
}

// written returns the code that the checked mode writes for the last function
// of the program, with zeros where an address is filled in, and those places.
func written(t *testing.T, prog *lower.Program) (code []byte, addresses []string) {
	t.Helper()
	syms := &named{}
	g := amd64.NewGen(syms, prog.Check, 0)
	g.Checked = true
	if err := g.Func(prog.Funcs[len(prog.Funcs)-1]); err != nil {
		t.Fatal(err)
	}
	for _, f := range g.Buf.Fixups {
		addresses = append(addresses, fmt.Sprintf("%d: %s%+d", f.Offset, syms.names[f.Sym], f.Addend))
	}
	return g.Buf.Code, addresses
}

// assembled returns the same of the instructions of the document.
func assembled(t *testing.T, s shape) (code []byte, addresses []string) {
	t.Helper()
	var diags source.Diagnostics
	set := source.NewSet()
	object := asm.Assemble(set.Add(&source.File{Name: "shape.s", Content: []byte(".text\nf:\n" + s.code)}), &diags)
	if diags.Len() > 0 {
		var out bytes.Buffer
		if err := diags.Print(&out, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("line %d of the document: the instructions are none:\n%s", s.line, out.String())
	}
	code = object.Sections[0].Data
	for _, r := range object.Relocs {
		addresses = append(addresses, fmt.Sprintf("%d: %s%+d", r.Offset, object.Symbols[r.Symbol].Name, r.Addend))
	}
	return code, addresses
}

// TestShapes compiles the function of every block of SHAPES-native.md in the
// checked mode and compares the bytes with those of the instructions beside it.
func TestShapes(t *testing.T) {
	around, shapes := readShapes(t)
	if len(shapes) < 50 {
		t.Fatalf("the document has %d shapes", len(shapes))
	}
	for _, s := range shapes {
		prog := program(t, around, s)
		name := prog.Funcs[len(prog.Funcs)-1].Symbol
		t.Run(name, func(t *testing.T) {
			got, gotAt := written(t, prog)
			if s.code == "" {
				t.Fatalf("line %d of the document: the function has no instructions beside it: code %s at %q", s.line, hex.EncodeToString(got), gotAt)
			}
			want, wantAt := assembled(t, s)
			if !bytes.Equal(got, want) || !slices.Equal(gotAt, wantAt) {
				t.Errorf("line %d of the document: the checked mode writes something else:\ncode %s at %q\nwant %s at %q", s.line, hex.EncodeToString(got), gotAt, hex.EncodeToString(want), wantAt)
			}
		})
	}
}

// TestShapesAreAll checks that every kind of statement, place and value that
// ir.go declares, and every operation, is in a block of the document.
func TestShapesAreAll(t *testing.T) {
	const declarations = "../../lower/ir.go"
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
	around, shapes := readShapes(t)
	for _, s := range shapes {
		prog := program(t, around, s)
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

// TestWideStart checks that a function with a frame at a multiple of 32 starts
// alike in the checked mode and outside of it: the profiler of the runtime knows
// such a function by these bytes, and what stands in r11 behind them.
func TestWideStart(t *testing.T) {
	around, shapes := readShapes(t)
	for _, s := range shapes {
		prog := program(t, around, s)
		f := prog.Funcs[len(prog.Funcs)-1]
		if f.Symbol != "wide" {
			continue
		}
		checked, _ := written(t, prog)
		g := amd64.NewGen(&named{}, prog.Check, 0)
		if err := g.Func(f); err != nil {
			t.Fatal(err)
		}
		const start = 11 // push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32
		if !bytes.Equal(checked[:start], g.Buf.Code[:start]) {
			t.Errorf("the start is %x, and %x in the checked mode", g.Buf.Code[:start], checked[:start])
		}
		return
	}
	t.Error("the document has no function wide")
}

// TestShapeMissing checks the error for what has no shape.
func TestShapeMissing(t *testing.T) {
	g := amd64.NewGen(&named{}, nil, 0)
	g.Checked = true
	err := g.Func(&lower.Func{Symbol: "f", Name: "main.f", HasBody: true,
		Body: []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "L"}}}})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("Gen.Func->shapes.function.NativeNotYet") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if what := appErr.Metadata["construct"]; what != "a break out of no block" {
		t.Errorf("the construct is %q", what)
	}
}
