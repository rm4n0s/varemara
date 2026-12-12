package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestVecTypes checks that every vector type has the size and the alignment
// that the checker gives it, with vectors and without (SPEC §21), and that a
// program without vectors has none of them in its types.
func TestVecTypes(t *testing.T) {
	kinds := map[string]lower.Type{
		"int8": lower.Int8Type, "int16": lower.Int16Type, "int32": lower.Int32Type, "int64": lower.Int64Type,
		"uint8": lower.Uint8Type, "uint16": lower.Uint16Type, "uint32": lower.Uint32Type, "uint64": lower.Uint64Type,
		"float32": lower.Float32Type, "float64": lower.Float64Type,
	}
	for _, v := range types.Vectors() {
		vec := &lower.Vec{Elem: kinds[v.Elem().Name()], N: v.Len()}
		st := &lower.Struct{Name: "v", Vec: vec, Fields: []lower.Field{{Name: "v", Type: &lower.Array{Len: int64(vec.N), Elem: vec.Elem}}}}
		for _, typ := range []lower.Type{vec, st} {
			if size, align := lower.Sizeof(typ), lower.Alignof(typ); size != types.Sizeof(v) || align != types.Alignof(v) {
				t.Errorf("%s: %T has the size %d and the alignment %d, want %d", v, typ, size, align, types.Sizeof(v))
			}
		}
		if !lower.Same(vec, &lower.Vec{Elem: vec.Elem, N: vec.N}) || lower.Same(vec, st) {
			t.Errorf("%s: Same does not compare the parts of a Vec", v)
		}
	}

	prog, _ := loadProgramWith(t, "../../testdata/lower/vectors", lower.Options{NoSIMD: true})
	found := 0
	for _, st := range prog.Types {
		if st.Vec != nil {
			found++
			if !strings.HasPrefix(st.Name, "simd_") || lower.Alignof(st) != lower.Sizeof(st.Vec) {
				t.Errorf("the struct of %s is %s with the alignment %d", st.Vec, st.Name, lower.Alignof(st))
			}
		}
		for _, f := range st.Fields {
			if _, isVec := f.Type.(*lower.Vec); isVec {
				t.Errorf("%s.%s is a vector in a program without them", st.Name, f.Name)
			}
		}
	}
	if found != 12 { // F32x4, F64x2, I8x16, I16x8, I32x4, U8x16, U16x8, U32x4, U64x2, I16x16, U8x32 and F64x4
		t.Errorf("%d structs stand for vectors, want 12", found)
	}
}

// TestCPU checks the package cpu: what the compiler writes for its function
// that asks the processor, that Has of what -cpu names is a constant, and the
// errors for a library that does not fit the compiler.
func TestCPU(t *testing.T) {
	dump := func(opts lower.Options) string {
		t.Helper()
		prog, _ := loadProgramWith(t, "../../testdata/lower/vectors", opts)
		var out strings.Builder
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	const ask = "func cpu_load(ctx *Context) uint32 {\n\treturn "
	for _, tt := range []struct {
		name string
		opts lower.Options
		load string
		has  int // how often main asks
	}{
		{"", lower.Options{}, "cpufeatures\n", 2},
		{"a backend that cannot ask", lower.Options{NoCPU: true}, "0:uint32\n", 2},
		{"-cpu sse4.2", lower.Options{CPU: cpu.SSE42.All()}, "cpufeatures\n", 1},
		{"-cpu avx2", lower.Options{CPU: cpu.AVX2.All()}, "cpufeatures\n", 0},
	} {
		text := dump(tt.opts)
		if !strings.Contains(text, ask+tt.load) {
			t.Errorf("%s: the function load is not %q", tt.name, tt.load)
		}
		if got := strings.Count(text, "= call cpu_Has("); got != tt.has {
			t.Errorf("%s: %d calls of cpu.Has, want %d", tt.name, got, tt.has)
		}
	}

	var diags source.Diagnostics
	set := source.NewSet()
	res := checkPackage(t, set, "cpu.vare", "package cpu\n\nfunc load() int { return 0 }\n")
	_, err := lower.Lower([]lower.Package{{Path: lower.CPUPath, Result: res}}, set, &diags, lower.Options{})
	if e, ok := errors.FromError(err); !ok || !e.HasRoute("lowerer.writeCPULoad.InstructionMismatch") {
		t.Errorf("a function load with another result: %v", err)
	}

	parse := func(name, text string) []*ast.File {
		return []*ast.File{parser.ParseFile(set.Add(&source.File{Name: name, Content: []byte(text)}), &diags)}
	}
	simd := (&types.Config{Path: types.SimdPath, Std: true}).Check(parse("simd.vare", "package simd\n"), set, &diags)
	const src = "package p\n\nimport \"simd\"\n\n//vare:cpu aes\nfunc f(x simd.U8x16) simd.U8x16 { return simd.AESEnc(x, x) }\n"
	res = (&types.Config{Imports: map[string]*types.Package{types.SimdPath: simd.Pkg}}).Check(parse("p.vare", src), set, &diags)
	pkgs := []lower.Package{{Path: types.SimdPath, Result: simd}, {Path: "p", Result: res}}
	if _, err := lower.Lower(pkgs, set, &diags, lower.Options{}); err != nil || diags.Len() != 0 {
		t.Errorf("with the instruction: %v and %d diagnostics", err, diags.Len())
	}
	_, err = lower.Lower(pkgs, set, &diags, lower.Options{NoSIMD: true})
	if e, ok := errors.FromError(err); !ok || !e.HasRoute("lowerer.vecCrypto.InstructionMismatch") {
		t.Errorf("without the function for it: %v", err)
	}
}
