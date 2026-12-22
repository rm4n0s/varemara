package cgen_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const shapesDocument = "../../docs/qualification/SHAPES-c.md"

// checkedC returns the C that the checked mode writes for a program, without the
// text that every file starts with.
func checkedC(t *testing.T, prog *lower.Program) string {
	t.Helper()
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true, Checked: true}); err != nil {
		t.Fatal(err)
	}
	rest, ok := strings.CutPrefix(out.String(), cgen.CheckedHead())
	if !ok {
		t.Fatal("the file does not start with the text of CheckedHead")
	}
	return rest
}

// definition returns the definition of the function name in a file of C.
func definition(t *testing.T, text, name string) string {
	t.Helper()
	for _, part := range strings.Split(text, "\n\n") {
		head, _, _ := strings.Cut(part, "\n")
		if strings.Contains(head, name+"(") && strings.HasSuffix(head, "{") {
			return strings.TrimSuffix(part, "\n") + "\n"
		}
	}
	t.Fatalf("the file has no definition of %s", name)
	return ""
}

// texts returns the tokens of C as text.
func texts(t *testing.T, name, code string) string {
	t.Helper()
	tokens, err := testutil.TokenizeC(name, []byte(code))
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, tok := range tokens {
		list = append(list, tok.Text)
	}
	return strings.Join(list, " ")
}

// TestShapes compiles the function of every block of SHAPES-c.md in the checked
// mode and compares its C, token for token, with the C beside it.
func TestShapes(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "c")
	for _, s := range shapes {
		prog := s.Program(t, around)
		name := prog.Funcs[len(prog.Funcs)-1].Symbol
		t.Run(name, func(t *testing.T) {
			got := definition(t, checkedC(t, prog), name)
			if s.Code == "" {
				t.Fatalf("line %d of the document: the function has no C beside it:\n%s", s.Line, got)
			}
			if texts(t, "got", got) != texts(t, "want", s.Code) {
				t.Errorf("line %d of the document: the checked mode writes something else:\n%s", s.Line, got)
			}
		})
	}
}

// TestShapesAreAll checks that every kind of statement, place and value that
// ir.go declares, and every operation, is in a block of the document.
func TestShapesAreAll(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "c")
	testutil.CheckShapesAreAll(t, "../lower/ir.go", around, shapes)
}

// TestCheckedHead checks that the last block of the document is the text that
// every file starts with.
func TestCheckedHead(t *testing.T) {
	data, err := os.ReadFile(shapesDocument)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\n```c-head\n" + cgen.CheckedHead() + "```\n"; !strings.HasSuffix(string(data), want) {
		t.Errorf("%s does not end with the text that every file starts with:\n%s", shapesDocument, want)
	}
}

// TestShapeMissing checks the error for what has no shape.
func TestShapeMissing(t *testing.T) {
	prog := &lower.Program{Funcs: []*lower.Func{{Symbol: "f", Name: "main.f", HasBody: true,
		Body: []lower.Stmt{&lower.Assign{
			Dst: &lower.Deref{Ptr: &lower.Const{Typ: &lower.Ptr{Elem: lower.IntType}}},
			Src: &lower.Binary{Op: lower.AddSat, X: &lower.Const{Typ: lower.IntType}, Y: &lower.Const{Typ: lower.IntType}}}}}}}
	err := cgen.Generate(&bytes.Buffer{}, prog, cgen.Options{StrictC: true, Checked: true})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("Generate.NoShape") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if what := appErr.Metadata["construct"]; what != "the operation +sat on the type int64" {
		t.Errorf("the construct is %q", what)
	}
}
