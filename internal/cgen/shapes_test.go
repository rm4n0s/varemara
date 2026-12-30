package cgen_test

import (
	"bytes"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const shapesDocument = "../../docs/qualification/SHAPES-c.md"

// checkedC returns the C that the checked mode writes for a program, without the
// text that every file starts with.
func checkedC(t *testing.T, prog *lower.Program) string {
	t.Helper()
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true, Checked: true, Rules: rewrite.Table{
		Used: func(r *rewrite.Rule) { t.Errorf("the checked mode uses the rule %s", r.Name) },
	}}); err != nil {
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
// covers: VR-1967
// covers front: VR-1920 VR-1963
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

// constantC returns a constant as the document says that C has it.
func constantC(c testutil.ShapeConstant) string {
	number := strconv.FormatInt(int64(c.Bits), 10)
	switch {
	case c.Type == "bool":
		return strconv.FormatBool(c.Bits != 0)
	case strings.HasPrefix(c.Type, "float"):
		number = strings.TrimPrefix(strconv.FormatFloat(c.Float, 'x', -1, 64), "-")
		if c.Type == "float32" {
			number += "f"
		}
		if c.Float < 0 {
			return "(-" + number + ")"
		}
		return number
	case c.Type == "uint64":
		return "UINT64_C(" + strconv.FormatUint(c.Bits, 10) + ")"
	case c.Type == "int64" && int64(c.Bits) == math.MinInt64:
		return "INT64_MIN"
	case c.Type == "int64" && int64(c.Bits) < 0:
		return "(-INT64_C(" + number[1:] + "))"
	case c.Type == "int64":
		return "INT64_C(" + number + ")"
	}
	return "(" + c.Type + "_t)" + number
}

// TestShapesOfConstants compiles the same functions with a constant in place of
// each parameter that is a number. The C of the document stays as it is but for
// the name of the parameter, for 0, 1 and a power of two as for any other number
// (SPEC §22.6: the backends use no rewrite rule in the checked mode).
// covers front: VR-1963 VR-2002
func TestShapesOfConstants(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: a program for each constant takes a while")
	}
	around, shapes := testutil.ReadShapes(t, shapesDocument, "c")
	operations := map[string]bool{}
	for _, s := range shapes {
		for _, c := range s.Constants(t) {
			prog := c.Shape.Program(t, around)
			name := prog.Funcs[len(prog.Funcs)-1].Symbol
			operations[name] = true
			t.Run(name+"/"+c.Name+"/"+c.Number, func(t *testing.T) {
				head, body, _ := strings.Cut(s.Code, "\n")
				use := regexp.MustCompile(`\b` + c.Name + `\b`)
				// The index of an element without a size is not in the C at all.
				if n := len(use.FindAllString(body, -1)); n != c.Uses && (n > 0 || !strings.Contains(head, "Nothing")) {
					t.Fatalf("line %d of the document: the C has the parameter %s %d times, and the function %d times", s.Line, c.Name, n, c.Uses)
				}
				body = use.ReplaceAllString(body, constantC(c))
				got := definition(t, checkedC(t, prog), name)
				if texts(t, "got", got) != texts(t, "want", head+"\n"+body) {
					t.Errorf("line %d of the document: the checked mode writes something else for the constant:\n%s\nwant\n%s", s.Line, got, body)
				}
			})
		}
	}
	if len(operations) < 60 {
		t.Errorf("only %d functions have a parameter that a constant can replace", len(operations))
	}
}

// TestShapesAreAll checks that every kind of statement, place and value that
// ir.go declares, and every operation, is in a block of the document.
// covers front: VR-1920 VR-1963
func TestShapesAreAll(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "c")
	testutil.CheckShapesAreAll(t, "../lower/ir.go", around, shapes)
}

// TestCheckedHead checks that the last block of the document is the text that
// every file starts with.
// covers: VR-3154
func TestCheckedHead(t *testing.T) {
	data, err := os.ReadFile(shapesDocument)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\n```c-head\n" + cgen.CheckedHead() + "```\n"; !strings.HasSuffix(string(data), want) {
		t.Errorf("%s does not end with the text that every file starts with:\n%s", shapesDocument, want)
	}
}

// TestShapeMissing checks the error for what has no shape: it names the first
// construct of the program that has none.
func TestShapeMissing(t *testing.T) {
	zero := func(typ lower.Type) lower.Expr { return &lower.Const{Typ: typ} }
	store := func(x lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.Deref{Ptr: zero(&lower.Ptr{Elem: x.Type()})}, Src: x}
	}
	binary := func(op lower.Op, typ lower.Type) lower.Expr {
		return &lower.Binary{Op: op, X: zero(typ), Y: zero(typ)}
	}
	ints := &lower.Vec{Elem: lower.Int32Type, N: 4}
	toNothing := &lower.Ptr{}
	for _, tt := range []struct {
		stmts []lower.Stmt
		want  string
	}{
		{[]lower.Stmt{store(binary(lower.AddSat, lower.IntType))}, "the operation +sat on the type int64"},
		{[]lower.Stmt{store(binary(lower.SubSat, lower.IntType)), store(binary(lower.AddSat, lower.IntType))}, "the operation -sat on the type int64"},
		{[]lower.Stmt{store(binary(lower.Rem, lower.Float64Type))}, "the operation % on the type float64"},
		{[]lower.Stmt{store(&lower.Load{X: &lower.VecElem{X: &lower.Deref{Ptr: zero(&lower.Ptr{Elem: ints})}, Index: zero(lower.IntType)}})}, "a place"},
		{[]lower.Stmt{store(&lower.VecBits{X: &lower.VecSplat{Typ: ints, X: zero(lower.Int32Type)}})}, "a value"},
		{[]lower.Stmt{store(&lower.Binary{Op: lower.PtrAdd, X: zero(toNothing), Y: zero(lower.IntType)})}, "a sum with a pointer to no type"},
		{[]lower.Stmt{store(&lower.Convert{To: lower.BoolType, X: zero(lower.IntType)})}, "the conversion of the type int64 to bool"},
		{[]lower.Stmt{store(&lower.Convert{To: lower.RawPtr, X: zero(lower.Float64Type)})}, "the conversion of the type float64 to "},
		{[]lower.Stmt{&lower.VecStore{Ptr: zero(lower.BytePtr), X: zero(lower.IntType)}}, "a statement"},
		{[]lower.Stmt{&lower.Atomic{Op: 99, Addr: zero(&lower.Ptr{Elem: lower.IntType})}}, "the atomic operation "},
	} {
		t.Run(tt.want, func(t *testing.T) {
			prog := &lower.Program{Funcs: []*lower.Func{{Symbol: "f", Name: "main.f", HasBody: true, Params: []*lower.Local{context()}, Body: append(tt.stmts, &lower.Return{})}}}
			project, err := cgen.Plan(prog, nil, nil, cgen.Options{StrictC: true, Checked: true})
			if err != nil {
				t.Fatal(err)
			}
			_, err = project.CheckedSource("support/helpers.c")
			if failure, ok := errors.FromError(err); !ok || !failure.HasRoute("Project.CheckedSource.NoShape") || !strings.HasPrefix(failure.Metadata["construct"].(string), tt.want) {
				t.Fatalf("wrong checked project failure: %v", err)
			}
			err = cgen.Generate(&bytes.Buffer{}, prog, cgen.Options{StrictC: true, Checked: true})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute("Generate.NoShape") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if in := appErr.Metadata["function"]; in != "main.f" {
				t.Errorf("the function is %q", in)
			}
			if what, _ := appErr.Metadata["construct"].(string); !strings.HasPrefix(what, tt.want) {
				t.Errorf("the construct is %q, want %q", what, tt.want)
			}
		})
	}
}

// TestAddressOfNothing: a field without a size is not in the C, so its address is
// the one of the struct and the bytes in front of it.
func TestAddressOfNothing(t *testing.T) {
	empty := &lower.Struct{Name: "main_Empty"}
	pair := &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "text", Type: &lower.Array{Len: 123, Elem: lower.Int8Type}}, {Name: "end", Type: empty}}}
	p := &lower.Local{Name: "p", Type: &lower.Ptr{Elem: pair}}
	f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Result: &lower.Ptr{Elem: empty}, Params: []*lower.Local{context(), p}, Body: []lower.Stmt{
		&lower.Return{Value: &lower.AddrOf{X: &lower.FieldOf{X: &lower.Deref{Ptr: contents(p)}, Index: 1}}}}}
	var out bytes.Buffer
	prog := &lower.Program{Types: append(lower.BuiltinStructs(), empty, pair), Funcs: []*lower.Func{f}}
	if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true, Checked: true}); err != nil {
		t.Fatal(err)
	}
	if want := "(main_Empty *)((uint8_t *)(main_Pair *)(&(*p)) + INT64_C(123))"; !strings.Contains(out.String(), want) {
		t.Errorf("the C has no %s:\n%s", want, definition(t, out.String(), "main_f"))
	}
}

// TestCheckedElse: a Return in the second branch of an If guards what follows, and
// a function without a result has no name for one.
func TestCheckedElse(t *testing.T) {
	ctx, more, result := context(), &lower.Local{Name: "more", Type: lower.BoolType}, &lower.Local{Name: "result", Type: lower.Int32Type}
	f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Params: []*lower.Local{ctx, more}, Locals: []*lower.Local{result}, Body: []lower.Stmt{
		&lower.If{Cond: contents(more), Else: []lower.Stmt{&lower.Return{}}},
		&lower.Assign{Dst: &lower.LocalRef{Local: result}, Src: &lower.Const{Typ: lower.Int32Type, Bits: 1}},
		&lower.Assign{Dst: &lower.LocalRef{Local: more}, Src: &lower.Convert{To: lower.BoolType, X: contents(more)}},
		&lower.Return{},
	}}
	got := definition(t, checkedC(t, &lower.Program{Funcs: []*lower.Func{f}}), "main_f")
	want := `static void main_f(vr_ctx *ctx, bool more) {
    int32_t result = (int32_t)0;
    bool done = false;
    if (more) {
    } else {
        done = true;
    }
    if (!(done)) {
        result = (int32_t)1;
        more = (bool)more;
        done = true;
    }
}
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
