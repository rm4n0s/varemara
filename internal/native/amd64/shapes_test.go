package amd64_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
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

// TestShapesAreAll checks that every kind of statement, place and value that
// ir.go declares, and every operation, is in a block of the document.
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
