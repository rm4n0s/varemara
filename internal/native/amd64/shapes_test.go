package amd64_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"slices"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const shapesDocument = "../../../docs/qualification/SHAPES-native.md"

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
	g.Rules.Used = func(r *rewrite.Rule) { t.Errorf("the checked mode uses the rule %s", r.Name) }
	if err := g.Func(prog.Funcs[len(prog.Funcs)-1]); err != nil {
		t.Fatal(err)
	}
	for _, f := range g.Buf.Fixups {
		addresses = append(addresses, fmt.Sprintf("%d: %s%+d", f.Offset, syms.names[f.Sym], f.Addend))
	}
	return g.Buf.Code, addresses
}

// assembled returns the same of the instructions of the document.
func assembled(t *testing.T, s testutil.Shape) (code []byte, addresses []string) {
	t.Helper()
	var diags source.Diagnostics
	set := source.NewSet()
	object := asm.Assemble(set.Add(&source.File{Name: "shape.s", Content: []byte(".text\nf:\n" + s.Code)}), &diags)
	if diags.Len() > 0 {
		var out bytes.Buffer
		if err := diags.Print(&out, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("line %d of the document: the instructions are none:\n%s", s.Line, out.String())
	}
	code = object.Sections[0].Data
	for _, r := range object.Relocs {
		addresses = append(addresses, fmt.Sprintf("%d: %s%+d", r.Offset, object.Symbols[r.Symbol].Name, r.Addend))
	}
	return code, addresses
}

// TestShapes compiles the function of every block of SHAPES-native.md in the
// checked mode and compares the bytes with those of the instructions beside it.
// covers: VR-3163
// covers front: VR-1920 VR-1963
func TestShapes(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "asm")
	for _, s := range shapes {
		prog := s.Program(t, around)
		name := prog.Funcs[len(prog.Funcs)-1].Symbol
		t.Run(name, func(t *testing.T) {
			got, gotAt := written(t, prog)
			if s.Code == "" {
				t.Fatalf("line %d of the document: the function has no instructions beside it: code %s at %q", s.Line, hex.EncodeToString(got), gotAt)
			}
			want, wantAt := assembled(t, s)
			if !bytes.Equal(got, want) || !slices.Equal(gotAt, wantAt) {
				t.Errorf("line %d of the document: the checked mode writes something else:\ncode %s at %q\nwant %s at %q", s.Line, hex.EncodeToString(got), gotAt, hex.EncodeToString(want), wantAt)
			}
		})
	}
}

// TestShapesOfConstants compiles the same functions with a constant in place of
// each parameter that is a number. What the document has for the operation stays
// as it is: the load of the parameter alone becomes the one of the constant, for
// 0, 1 and a power of two as for any other number (SPEC §22.6: the backends use no
// rewrite rule in the checked mode).
// covers front: VR-1963 VR-2002
func TestShapesOfConstants(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "asm")
	operations := map[string]bool{}
	for _, s := range shapes {
		for _, c := range s.Constants(t) {
			prog := c.Shape.Program(t, around)
			name := prog.Funcs[len(prog.Funcs)-1].Symbol
			operations[name] = true
			t.Run(name+"/"+c.Name+"/"+c.Number, func(t *testing.T) {
				// "lea rax, [rbp - 16]" and the load from there.
				load := regexp.MustCompile(fmt.Sprintf(`\tlea rax, \[rbp - %d\]\n\tmov\w* [er]ax, \w+ \[rax\]\n`, 8*(c.Param+1)))
				if n := len(load.FindAllString(s.Code, -1)); n != c.Uses {
					t.Fatalf("line %d of the document: the instructions load the parameter %s %d times, and the function has it %d times", s.Line, c.Name, n, c.Uses)
				}
				number := fmt.Sprintf("\tmov rax, %d\n", int64(c.Bits))
				if c.Bits <= math.MaxUint32 {
					number = fmt.Sprintf("\tmov eax, %d\n", c.Bits)
				}
				shape := testutil.Shape{Line: s.Line, Code: load.ReplaceAllString(s.Code, number)}
				got, gotAt := written(t, prog)
				want, wantAt := assembled(t, shape)
				if !bytes.Equal(got, want) || !slices.Equal(gotAt, wantAt) {
					t.Errorf("line %d of the document: the checked mode writes something else for the constant:\ncode %s at %q\nwant %s at %q", s.Line, hex.EncodeToString(got), gotAt, hex.EncodeToString(want), wantAt)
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
	around, shapes := testutil.ReadShapes(t, shapesDocument, "asm")
	testutil.CheckShapesAreAll(t, "../../lower/ir.go", around, shapes)
}

// TestWideStart checks that a function with a frame at a multiple of 32 starts
// alike in the checked mode and outside of it: the profiler of the runtime knows
// such a function by these bytes, and what stands in r11 behind them.
func TestWideStart(t *testing.T) {
	around, shapes := testutil.ReadShapes(t, shapesDocument, "asm")
	for _, s := range shapes {
		prog := s.Program(t, around)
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

// TestShapeMissing checks the error for what has no shape: it names the first of
// the function.
func TestShapeMissing(t *testing.T) {
	zero := func(typ lower.Type) lower.Expr { return &lower.Const{Typ: typ} }
	store := func(x lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.Deref{Ptr: zero(&lower.Ptr{Elem: x.Type()})}, Src: x}
	}
	ints := &lower.Vec{Elem: lower.Int32Type, N: 4}
	label := &lower.Label{Name: "L"}
	for _, tt := range []struct {
		stmts []lower.Stmt
		want  string
	}{
		{[]lower.Stmt{&lower.Break{Label: label}, &lower.VecStore{}}, "a break out of no block"},
		{[]lower.Stmt{&lower.Block{Label: label}, &lower.Break{Label: label}}, "a break out of no block"},
		{[]lower.Stmt{&lower.VecStore{}}, "a statement"},
		{[]lower.Stmt{store(&lower.Load{X: &lower.VecElem{X: &lower.Deref{Ptr: zero(&lower.Ptr{Elem: ints})}, Index: zero(lower.IntType)}})}, "a place"},
		{[]lower.Stmt{store(&lower.VecBits{X: &lower.VecSplat{Typ: ints, X: zero(lower.Int32Type)}})}, "a value"},
		{[]lower.Stmt{store(&lower.Unary{Op: lower.Sqrt, X: zero(lower.IntType)})}, "the operation sqrt "},
		{[]lower.Stmt{store(&lower.Binary{Op: lower.AddSat, X: zero(lower.IntType), Y: zero(lower.IntType)})}, "the operation +sat"},
		{[]lower.Stmt{store(&lower.Binary{Op: lower.Rem, X: zero(lower.Float64Type), Y: zero(lower.Float64Type)})}, "the operation %"},
		{[]lower.Stmt{store(&lower.Convert{To: lower.BoolType, X: zero(lower.Float64Type)})}, "the conversion of a float"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			g := amd64.NewGen(&named{}, nil, 0)
			g.Checked = true
			err := g.Func(&lower.Func{Symbol: "f", Name: "main.f", HasBody: true, Body: tt.stmts})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute("Gen.Func->shapes.function.NativeNotYet") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if what := appErr.Metadata["construct"]; what != tt.want {
				t.Errorf("the construct is %q, want %q", what, tt.want)
			}
		})
	}
}
