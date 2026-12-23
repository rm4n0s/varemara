package cgen_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestVectorText: the C of each operation on vectors, and which macro it takes for
// the instructions that its function may use.
// covers: VR-1580
func TestVectorText(t *testing.T) {
	vec := func(elem lower.Type, n int) *lower.Vec { return &lower.Vec{Elem: elem, N: n} }
	u8, i8, u16, i16, i32, u32, f32, f64 := lower.Type(lower.Uint8Type), lower.Int8Type, &lower.Int{Bits: 16}, &lower.Int{Bits: 16, Signed: true}, lower.Int32Type, &lower.Int{Bits: 32}, &lower.Float{Bits: 32}, &lower.Float{Bits: 64}
	x := func(typ lower.Type) lower.Expr { return contents(&lower.Local{Name: "x", Type: typ}) }
	mask := contents(&lower.Local{Name: "mask", Type: vec(u32, 4)})
	n := contents(&lower.Local{Name: "n", Type: lower.UintType})
	p := contents(&lower.Local{Name: "p", Type: &lower.Ptr{Elem: u8}})
	bin := func(op lower.Op, typ *lower.Vec) lower.Expr { return &lower.VecBinary{Op: op, X: x(typ), Y: x(typ)} }
	shift := func(op lower.Op, typ *lower.Vec, wide bool) lower.Expr {
		return &lower.VecShift{Op: op, X: x(typ), Count: n, Wide: wide}
	}
	instr := func(name string, choice int) lower.Expr {
		return &lower.VecInstr{Name: name, Typ: vec(u32, 4), Args: []lower.Expr{x(vec(u32, 4)), x(vec(u32, 4))}, Choice: choice}
	}
	two := &lower.VecLit{Typ: vec(f64, 2), Elems: []lower.Expr{&lower.Const{Typ: f64, Float: 1}, &lower.Const{Typ: f64, Float: 2}}}
	for _, tt := range []struct {
		e    lower.Expr
		cpu  string
		want string
	}{
		{bin(lower.Add, vec(f32, 4)), "", "(x + x)"},
		{bin(lower.AndNot, vec(u8, 16)), "", "(x & ~x)"},
		{bin(lower.Lt, vec(f32, 4)), "", "(vr_U32x4)(x < x)"},
		{bin(lower.AddSat, vec(i8, 16)), "avx2", "VR_ADDSAT_I8x16(x, x)"},
		{bin(lower.SubSat, vec(u16, 16)), "", "VR_SUBSAT_U16x16(x, x)"},
		{bin(lower.SubSat, vec(u16, 16)), "avx", "VR_SUBSAT_U16x16(x, x)"},
		{bin(lower.AddSat, vec(u8, 32)), "avx2", "VR_ADDSAT_U8x32_AVX2(x, x)"},
		{&lower.VecUnary{Op: lower.Neg, X: x(vec(i32, 4))}, "", "(-x)"},
		{&lower.VecUnary{Op: lower.Compl, X: x(vec(i32, 4))}, "", "(~x)"},
		{&lower.VecUnary{Op: lower.Sqrt, X: x(vec(f64, 4))}, "", "VR_SQRT_F64x4(x)"},
		{&lower.VecUnary{Op: lower.Sqrt, X: x(vec(f64, 4))}, "avx", "VR_SQRT_F64x4_AVX(x)"},
		{&lower.VecUnary{Op: lower.Sqrt, X: two}, "avx", "VR_SQRT_F64x2(((vr_F64x2){0x1p+00, 0x1p+01}))"},
		{shift(lower.Shl, vec(u16, 8), false), "", "(vr_U16x8)(x << (uint16_t)(n))"},
		{shift(lower.Shl, vec(i16, 8), false), "", "(vr_I16x8)((vr_U16x8)x << (uint16_t)(n))"},
		{shift(lower.Shr, vec(i16, 8), false), "", "(vr_I16x8)(x >> (int16_t)(n))"},
		{shift(lower.Shr, vec(i32, 4), true), "", "(x >> (int32_t)((n) < 32 ? (n) : 31))"},
		{shift(lower.Shr, vec(u32, 8), true), "", "((n) < 32 ? (vr_U32x8)(x >> (uint32_t)(n)) : (vr_U32x8){0})"},
		{shift(lower.Shl, vec(i32, 8), true), "", "((n) < 32 ? (vr_I32x8)((vr_U32x8)x << (uint32_t)(n)) : (vr_I32x8){0})"},
		{&lower.VecSplat{Typ: vec(u8, 16), X: x(u8)}, "", "(vr_U8x16){" + strings.Repeat("x, ", 15) + "x}"},
		{&lower.VecSelect{Mask: mask, X: x(vec(f32, 4)), Y: x(vec(f32, 4))}, "", "VR_SELECT(vr_F32x4, vr_U32x4, mask, x, x)"},
		{&lower.VecBits{X: x(vec(u8, 32))}, "", "(uint32_t)VR_BITS_8x32(x)"},
		{&lower.VecBits{X: x(vec(u8, 32))}, "avx2", "(uint32_t)VR_BITS_8x32_AVX2(x)"},
		{&lower.VecBits{X: x(vec(u32, 4))}, "avx2", "(uint8_t)VR_BITS_32x4(x)"},
		{&lower.VecCast{To: vec(u8, 16), X: x(vec(f32, 4))}, "", "(vr_U8x16)x"},
		{&lower.VecPermute{X: x(vec(f64, 4)), Index: []int{3, 2, 1, 0}}, "", "VR_SHUFFLE(vr_U64x4, x, x, 3, 2, 1, 0)"},
		{&lower.VecLookup{X: x(vec(u8, 16)), Index: x(vec(u8, 16))}, "", "VR_LOOKUP_8x16(x, x)"},
		{&lower.VecLookup{X: x(vec(u8, 16)), Index: x(vec(u8, 16))}, "ssse3", "VR_LOOKUP_8x16_SSSE3(x, x)"},
		{&lower.VecLookup{X: x(vec(u8, 32)), Index: x(vec(u8, 32))}, "ssse3", "VR_LOOKUP_8x32_SSSE3(x, x)"},
		{&lower.VecLookup{X: x(vec(u8, 32)), Index: x(vec(u8, 32))}, "avx2", "VR_LOOKUP_8x32_AVX2(x, x)"},
		{instr("AESEnc", 3), "aes", "VR_AESEnc(x, x)"},
		{instr("CLMul", 3), "pclmul", "VR_CLMul(x, x, 3)"},
		{instr("SHA1Rounds4", 2), "sha", "VR_SHA1Rounds4(x, x, 2)"},
		{&lower.VecHalf{X: x(vec(i32, 8))}, "", "VR_HALF(vr_I32x4, vr_I32x8, 0, x)"},
		{&lower.VecHalf{X: x(vec(i32, 8)), High: true}, "", "VR_HALF(vr_I32x4, vr_I32x8, 1, x)"},
		{&lower.VecJoin{X: x(vec(f64, 2)), Y: two}, "", "VR_JOIN(vr_F64x4, vr_F64x2, x, ((vr_F64x2){0x1p+00, 0x1p+01}))"},
		{&lower.VecConvert{To: vec(i8, 16), X: x(vec(i16, 16)), Saturate: true}, "", "VR_PACK_I8x16(x)"},
		{&lower.VecConvert{To: vec(i8, 16), X: x(vec(i16, 16))}, "", "__builtin_convertvector((x), vr_I8x16)"},
		{&lower.VecConvert{To: vec(f64, 4), X: x(vec(f32, 4))}, "", "VR_TO_F64x4(x)"},
		{&lower.VecConvert{To: vec(f64, 4), X: x(vec(f32, 4))}, "avx", "__builtin_convertvector((x), vr_F64x4)"},
		{&lower.VecConvert{To: vec(f64, 4), X: x(vec(i32, 4))}, "", "__builtin_convertvector((x), vr_F64x4)"},
		{&lower.VecConvert{To: vec(f32, 4), X: x(vec(f64, 4))}, "", "__builtin_convertvector((x), vr_F32x4)"},
		{&lower.VecWiden{To: vec(i16, 8), X: x(vec(i8, 16))}, "", "VR_WIDEN(vr_I16x8, vr_I8x16, int8_t, 0, x)"},
		{&lower.VecWiden{To: vec(i16, 8), X: x(vec(i8, 16)), High: true}, "", "VR_WIDEN(vr_I16x8, vr_I8x16, int8_t, 1, x)"},
		{&lower.VecLoad{Typ: vec(u8, 16), Ptr: p}, "", "VR_LOAD(vr_U8x16, p)"},
		{&lower.VecLoad{Typ: vec(u8, 16), Ptr: p, Len: n}, "", "VR_LOAD_PART(vr_U8x16, p, n)"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			var f *lower.Func
			may := cpu.Features(0)
			if tt.cpu != "" {
				may, _ = cpu.Parse(tt.cpu)
				may = may.All()
			}
			// The variables of the expression are the parameters, by their names.
			result := &lower.Local{Name: "result", Type: &lower.Ptr{Elem: tt.e.Type()}}
			f = &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, CPU: may, Params: append([]*lower.Local{context(), result}, variablesOf(tt.e)...),
				Body: []lower.Stmt{&lower.Assign{Dst: &lower.Deref{Ptr: contents(result)}, Src: tt.e}}}
			var out bytes.Buffer
			if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{f}}, cgen.Options{}); err != nil {
				t.Fatal(err)
			}
			code := out.String()
			_, got, _ := strings.Cut(code[strings.LastIndex(code, "main_f("):], "    *result = ")
			got, _, _ = strings.Cut(got, ";\n")
			if want := strings.TrimSuffix(strings.TrimPrefix(tt.want, "("), ")"); got != tt.want && got != want {
				t.Errorf("the C is\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// variablesOf returns the variables in an operation on vectors, one for each name.
func variablesOf(e lower.Expr) []*lower.Local {
	var list []*lower.Local
	var walk func(e lower.Expr)
	walk = func(e lower.Expr) {
		switch e := e.(type) {
		case *lower.Load:
			l := e.X.(*lower.LocalRef).Local
			for i, other := range list {
				if other.Name == l.Name {
					// One variable for all of them, so that each has its name.
					if lower.Same(other.Type, l.Type) {
						e.X = &lower.LocalRef{Local: list[i]}
						return
					}
				}
			}
			list = append(list, l)
		case lower.VecExpr:
			for _, x := range e.Operands() {
				walk(x)
			}
		}
	}
	walk(e)
	return list
}

// TestVectorPassed: a vector of 256 bits, and what has nothing else in it, goes to a
// function and comes back as four numbers, and a function that uses instructions of
// some processors has them in its attribute.
// covers: VR-1580
func TestVectorPassed(t *testing.T) {
	wide, narrow := &lower.Vec{Elem: lower.Int32Type, N: 8}, &lower.Vec{Elem: lower.Int32Type, N: 4}
	empty := &lower.Struct{Name: "main_Empty"}
	list := func(n int64, elem lower.Type) lower.Type { return &lower.Array{Len: n, Elem: elem} }
	n := 0
	structOf := func(types ...lower.Type) *lower.Struct {
		n++
		st := &lower.Struct{Name: "main_S" + string(rune('0'+n))}
		for i, typ := range types {
			st.Fields = append(st.Fields, lower.Field{Name: string(rune('a' + i)), Type: typ})
		}
		return st
	}
	for _, tt := range []struct {
		name string
		typ  lower.Type
		pass bool
	}{
		{"256 bits", wide, true},
		{"128 bits", narrow, false},
		{"a number", lower.Int64Type, false},
		{"an array of one", list(1, wide), true},
		{"an array of two", list(2, wide), false},
		{"an array of one with 128 bits", list(1, narrow), false},
		{"a struct with one", structOf(wide), true},
		{"a struct with one and nothing", structOf(empty, wide, list(0, wide)), true},
		{"a struct with one and more", structOf(wide, lower.Int8Type), false},
		{"a struct with more and one", structOf(lower.Int8Type, wide), false},
		{"a struct with two", structOf(wide, wide), false},
		{"a struct with 256 bits of others", structOf(narrow, narrow), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := &lower.Local{Name: "p", Type: tt.typ}
			f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Result: tt.typ, Params: []*lower.Local{context(), p}, Body: []lower.Stmt{&lower.Return{Value: contents(p)}}}
			prog := &lower.Program{Types: append(lower.BuiltinStructs(), empty), Funcs: []*lower.Func{f}}
			if st, ok := tt.typ.(*lower.Struct); ok {
				prog.Types = append(prog.Types, st)
			}
			var out bytes.Buffer
			if err := cgen.Generate(&out, prog, cgen.Options{}); err != nil {
				t.Fatal(err)
			}
			code := out.String()[strings.Index(out.String(), "/* Functions. */"):]
			if strings.Contains(code, "\nvr_pass main_f(vr_ctx *ctx, vr_pass vr_p1") != tt.pass || strings.Contains(code, "return VR_PASS(") != tt.pass || strings.Contains(code, "VR_TAKE(") != tt.pass {
				t.Errorf("passed as four numbers: want %t in\n%s", tt.pass, code)
			}
		})
	}

	for list, want := range map[string]string{
		"":                 "\nvoid main_f(vr_ctx *ctx);",
		"avx2":             "\nVR_X86(__attribute__((target(\"avx2\")))) void main_f(vr_ctx *ctx);",
		"ssse3, aes":       "\nVR_X86(__attribute__((target(\"ssse3,aes\")))) VR_ARM64(__attribute__((target(\"+aes\")))) void main_f(vr_ctx *ctx);",
		"pmull":            "\nVR_ARM64(__attribute__((target(\"+aes\")))) void main_f(vr_ctx *ctx);",
		"sha2":             "\nVR_ARM64(__attribute__((target(\"+sha2\")))) void main_f(vr_ctx *ctx);",
		"pmull, sha2, sha": "\nVR_X86(__attribute__((target(\"sha\")))) VR_ARM64(__attribute__((target(\"+aes,+sha2\")))) void main_f(vr_ctx *ctx);",
	} {
		f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Params: []*lower.Local{context()}}
		if list != "" {
			f.CPU, _ = cpu.Parse(list)
		}
		var out bytes.Buffer
		if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{f}}, cgen.Options{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q: the C does not have %s:\n%s", list, want, out.String()[strings.Index(out.String(), "/* Functions. */"):])
		}
	}
	// Strict C has every vector as a loop, so it says nothing of processors.
	fast := &lower.Func{Symbol: "main_fast", Name: "main.fast", HasBody: true, Params: []*lower.Local{context()}}
	fast.CPU, _ = cpu.Parse("avx2, pmull")
	f := &lower.Func{Symbol: "main_f", Name: "main.f", Export: "for_c", HasBody: true, Body: []lower.Stmt{
		&lower.CallStmt{Fn: &lower.FuncAddr{Fn: fast}, Args: []lower.Expr{&lower.Zero{Typ: lower.ContextPtr}}}}}
	var out bytes.Buffer
	if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{fast, f}}, cgen.Options{StrictC: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\nstatic void main_fast(vr_ctx *ctx) {") || strings.Contains(out.String(), "target(") {
		t.Errorf("a function of strict C has the attribute of a processor:\n%s", out.String()[strings.Index(out.String(), "/* Functions. */"):])
	}
}
