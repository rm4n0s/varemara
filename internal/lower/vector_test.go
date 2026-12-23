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
			if size, align := lower.Sizeof(typ), lower.Alignof(typ); size != types.Sizes64.Sizeof(v) || align != types.Sizes64.Alignof(v) {
				t.Errorf("%s: %T has the size %d and the alignment %d, want %d", v, typ, size, align, types.Sizes64.Sizeof(v))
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

// TestEnabled checks that a call of simd.Enabled is a constant of the program,
// and that of an if with nothing but the call as its condition only one side is
// lowered: the functions that the other side alone calls are not in the program
// (SPEC §5.4).
func TestEnabled(t *testing.T) {
	for _, tt := range []struct {
		name string
		opts lower.Options
		body string // of the function simd.Enabled, which the program takes as a value
	}{
		{
			name: "vectors",
			body: "return true\n",
		},
		{
			name: "-no-simd",
			opts: lower.Options{NoSIMD: true},
			body: "return false\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			prog, _ := loadProgramWith(t, "../../testdata/run/25.2-enabled", tt.opts)
			var out strings.Builder
			if err := lower.Dump(&out, prog); err != nil {
				t.Fatal(err)
			}
			dump := out.String()
			if want := "func simd_Enabled(ctx *Context) bool {\n\t" + tt.body; !strings.Contains(dump, want) {
				t.Errorf("no %q in the program:\n%s", want, dump)
			}
			// What both and chain call, by the side that they have.
			called, not := "main_vectors(", "main_plain("
			if tt.opts.NoSIMD {
				called, not = not, called
			}
			for _, name := range []string{"both", "chain"} {
				body := funcText(dump, "main_"+name)
				if !strings.Contains(body, called) || strings.Contains(body, not) {
					t.Errorf("%s calls %s and not %s:\n%s", name, called, not, body)
				}
			}
			// The statement behind the if of early is no side of it: it is
			// lowered, though it does not run when the condition is true.
			if body := funcText(dump, "main_early"); !strings.Contains(body, called) || tt.opts.NoSIMD && strings.Contains(body, not) {
				t.Errorf("early does not call %s alone:\n%s", called, body)
			}
		})
	}
}

// funcText returns the text of the function name in a dump of a program.
func funcText(dump, name string) string {
	_, after, found := strings.Cut(dump, "\nfunc "+name+"(")
	if !found {
		return ""
	}
	body, _, _ := strings.Cut(after, "\n}\n")
	return body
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

// TestCryptoFeature checks that an instruction for cryptography is written
// only where the function may use it on the architecture: a feature of the
// other kind of processor does nothing (SPEC §5.4), and the call is the plain
// function there.
func TestCryptoFeature(t *testing.T) {
	var diags source.Diagnostics
	set := source.NewSet()
	parse := func(name, text string) []*ast.File {
		return []*ast.File{parser.ParseFile(set.Add(&source.File{Name: name, Content: []byte(text)}), &diags)}
	}
	// The plain function stands in the package of the library.
	const lib = "package simd\n\nfunc plainCLMul(a, b U64x2, which int) U64x2 { return a }\n"
	simd := (&types.Config{Path: types.SimdPath, Std: true}).Check(parse("simd.vare", lib), set, &diags)
	for _, tt := range []struct {
		feature, arch string
		assumed       cpu.Features
		instruction   bool
	}{
		{"pclmul", "amd64", 0, true},
		{"pmull", "amd64", 0, false},
		{"pmull", "amd64", cpu.PCLMUL, true},
		{"pmull", "arm64", 0, true},
		{"pclmul", "arm64", 0, false},
		{"pclmul,pmull", "arm64", 0, true},
	} {
		src := "package p\n\nimport \"simd\"\n\n//vare:cpu " + tt.feature + "\nfunc f(x simd.U64x2) simd.U64x2 { return simd.CLMul(x, x, 0) }\n\nfunc main() { _ = f(simd.U64x2{}) }\n"
		res := (&types.Config{Imports: map[string]*types.Package{types.SimdPath: simd.Pkg}}).Check(parse("p.vare", src), set, &diags)
		prog, err := lower.Lower([]lower.Package{{Path: types.SimdPath, Result: simd}, {Path: "p", Result: res}}, set, &diags, lower.Options{Arch: tt.arch, CPU: tt.assumed})
		if err != nil || diags.Len() != 0 {
			t.Fatalf("//vare:cpu %s: %v and %d diagnostics", tt.feature, err, diags.Len())
		}
		var out strings.Builder
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		plain := strings.Contains(out.String(), "call simd_plainCLMul(")
		if plain == tt.instruction {
			t.Errorf("//vare:cpu %s on %s with %v: the plain function is called is %v, want %v:\n%s", tt.feature, tt.arch, tt.assumed, plain, !tt.instruction, out.String())
		}
	}
}
