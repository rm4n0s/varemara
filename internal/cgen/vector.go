package cgen

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
)

// Vectors (SPEC §5.4) are the vector types that gcc and clang have: the
// operators of C work on them element by element, and become the
// instructions that the function may use.

// preludeSimd is the part of the prelude for vectors. It is in the files of
// the programs that have some.
//
//go:embed prelude_simd.h
var preludeSimd string

// psabi is for the programs with vectors, in either form: gcc and clang say
// something where a vector of 256 bits, or a struct with its alignment, goes
// to a function, since older compilers passed it in another way. No function
// outside the program gets one (SPEC P23), and within it wide sees to it. And
// a packed struct may have a vector at any address (SPEC §5): the program
// reads and writes it there, and cannot take its address. And clang says that
// "+", "-" or "*" of two vectors with a sign that it knows both of has
// overflowed, where the integers of a program wrap around (SPEC §7.1), as
// -fwrapv makes those of C do.
const psabi = `
#if defined(__clang__)
#pragma clang diagnostic ignored "-Wpsabi"
#pragma clang diagnostic ignored "-Winteger-overflow"
#elif defined(__GNUC__)
#pragma GCC diagnostic ignored "-Wpsabi"
#pragma GCC diagnostic ignored "-Wpacked-not-aligned"
#endif
`

// vecName returns the C name of the vector type t: vr_F32x4.
func vecName(t *lower.Vec) string {
	return "vr_" + lower.VecElemName(t.Elem) + "x" + strconv.Itoa(t.N)
}

// wide reports whether t is a vector of 256 bits, or a struct or an array
// with nothing but one in it. C passes such a value in a register or not,
// depending on the instructions that the function may use.
func wide(t lower.Type) bool {
	switch t := t.(type) {
	case *lower.Vec:
		return lower.Layout64.SizeOf(t) == 32
	case *lower.Array:
		return t.Len == 1 && wide(t.Elem)
	case *lower.Struct:
		found := false
		for _, f := range t.Fields {
			switch {
			case wide(f.Type):
				found = true
			case !lower.Empty(f.Type):
				return false
			}
		}
		return found && lower.Layout64.SizeOf(t) == 32
	}
	return false
}

// passedType returns the C type that a parameter or a result of the type t
// has.
func (g *generator) passedType(t lower.Type) string {
	if wide(t) {
		return "vr_pass"
	}
	return g.typeName(t)
}

// passed writes the value of e as an argument or as what a function returns.
func (g *generator) passed(e lower.Expr) string {
	if t := e.Type(); wide(t) {
		return "VR_PASS(" + g.typeName(t) + ", " + arg(g.value(e)) + ")"
	}
	return g.value(e)
}

// arg writes the expression s as an argument of a macro. The commas of a
// literal, "(vr_F32x4){1, 2, 3, 4}", would be the ones of the macro outside
// parentheses.
func arg(s string) string {
	if strings.Contains(s, "{") {
		return "(" + s + ")"
	}
	return s
}

// vecStore writes the statement that stores a vector.
func (g *generator) vecStore(s *lower.VecStore) {
	t := g.typeName(s.X.Type())
	if s.Len != nil {
		g.linef("VR_STORE_PART(%s, %s, %s, %s);", t, arg(g.value(s.Ptr)), arg(g.value(s.X)), g.value(s.Len))
		return
	}
	g.linef("VR_STORE(%s, %s, %s);", t, arg(g.value(s.Ptr)), arg(g.value(s.X)))
}

// vector writes an operation on vectors as a C expression that can be the
// operand of any operator.
func (g *generator) vector(e lower.VecExpr) string {
	t := g.typeName(e.Type())
	switch e := e.(type) {
	case *lower.VecBinary:
		if e.Op == lower.AddSat || e.Op == lower.SubSat {
			name := "VR_ADDSAT_"
			if e.Op == lower.SubSat {
				name = "VR_SUBSAT_"
			}
			return name + t[len("vr_"):] + g.newer(e.Type(), cpu.AVX2, "_AVX2") + "(" + arg(g.value(e.X)) + ", " + arg(g.value(e.Y)) + ")"
		}
		x, y := g.expr(e.X), g.expr(e.Y)
		if e.Op == lower.AndNot {
			return "(" + x + " & ~" + y + ")"
		}
		op := "(" + x + " " + cOps[e.Op] + " " + y + ")"
		if e.Op.IsComparison() {
			return "(" + t + ")" + op // C gives integers with a sign
		}
		return op

	case *lower.VecUnary:
		if e.Op == lower.Compl {
			return "(~" + g.expr(e.X) + ")"
		}
		if e.Op == lower.Sqrt {
			return "VR_SQRT_" + t[len("vr_"):] + g.newer(e.Type(), cpu.AVX, "_AVX") + "(" + arg(g.value(e.X)) + ")"
		}
		return "(-" + g.expr(e.X) + ")"

	case *lower.VecShift:
		return g.vecShift(e, t)

	case *lower.VecSplat:
		x := g.value(e.X)
		return "(" + t + "){" + strings.Repeat(x+", ", e.Typ.N-1) + x + "}"

	case *lower.VecLit:
		elems := make([]string, len(e.Elems))
		for i, x := range e.Elems {
			elems[i] = g.value(x)
		}
		return "(" + t + "){" + strings.Join(elems, ", ") + "}"

	case *lower.VecSelect:
		return "VR_SELECT(" + t + ", " + g.typeName(e.Mask.Type()) + ", " + arg(g.value(e.Mask)) + ", " + arg(g.value(e.X)) + ", " + arg(g.value(e.Y)) + ")"

	case *lower.VecBits:
		m := e.X.Type().(*lower.Vec)
		return "(" + t + ")VR_BITS_" + vecName(m)[len("vr_U"):] + g.newer(m, cpu.AVX2, "_AVX2") + "(" + arg(g.value(e.X)) + ")"

	case *lower.VecCast:
		return "(" + t + ")" + g.expr(e.X)

	case *lower.VecPermute:
		x := arg(g.value(e.X))
		return "VR_SHUFFLE(" + vecName(indexType(e.Type().(*lower.Vec))) + ", " + x + ", " + x + ", " + numbers(e.Index) + ")"

	case *lower.VecLookup:
		newer := g.newer(e.Type(), cpu.AVX2, "_AVX2")
		if newer == "" && g.may.Has(cpu.SSSE3) {
			newer = "_SSSE3"
		}
		return "VR_LOOKUP_" + t[len("vr_U"):] + newer + "(" + arg(g.value(e.X)) + ", " + arg(g.value(e.Index)) + ")"

	case *lower.VecInstr:
		args := make([]string, len(e.Args))
		for i, x := range e.Args {
			args[i] = arg(g.value(x))
		}
		if e.Name == "CLMul" || e.Name == "SHA1Rounds4" {
			args = append(args, strconv.Itoa(e.Choice))
		}
		return "VR_" + e.Name + "(" + strings.Join(args, ", ") + ")"

	case *lower.VecHalf:
		return "VR_HALF(" + t + ", " + g.typeName(e.X.Type()) + ", " + half(e.High) + ", " + arg(g.value(e.X)) + ")"

	case *lower.VecJoin:
		return "VR_JOIN(" + t + ", " + g.typeName(e.X.Type()) + ", " + arg(g.value(e.X)) + ", " + arg(g.value(e.Y)) + ")"

	case *lower.VecConvert:
		if e.Saturate {
			return "VR_PACK_" + t[len("vr_"):] + "(" + arg(g.value(e.X)) + ")"
		}
		if t == "vr_F64x4" && vecName(e.X.Type().(*lower.Vec)) == "vr_F32x4" && !g.may.Has(cpu.AVX) {
			// gcc 16 fails on this one without AVX (prelude_simd.h).
			return "VR_TO_F64x4(" + arg(g.value(e.X)) + ")"
		}
		if from := e.X.Type().(*lower.Vec); t == "vr_F32x4" && lower.Layout64.SizeOf(from.Elem) == 8 {
			if _, float := from.Elem.(*lower.Float); !float {
				// clang rounds twice for arm64 (prelude_simd.h).
				return "VR_TO_F32x4(" + vecName(from) + ", " + arg(g.value(e.X)) + ")"
			}
		}
		return "__builtin_convertvector((" + g.value(e.X) + "), " + t + ")"

	case *lower.VecWiden:
		from := e.X.Type().(*lower.Vec)
		return "VR_WIDEN(" + t + ", " + vecName(from) + ", " + g.typeName(from.Elem) + ", " + half(e.High) + ", " + arg(g.value(e.X)) + ")"

	case *lower.VecLoad:
		if e.Len != nil {
			return "VR_LOAD_PART(" + t + ", " + arg(g.value(e.Ptr)) + ", " + g.value(e.Len) + ")"
		}
		return "VR_LOAD(" + t + ", " + arg(g.value(e.Ptr)) + ")"
	}
	return "/* ? */"
}

// newer returns the end of the name of the macro for a vector of the type t
// that is written with the instructions of the features need, when t has 256
// bits and the function being written may use them, and "" otherwise.
func (g *generator) newer(t lower.Type, need cpu.Features, name string) string {
	if lower.Layout64.SizeOf(t) == 32 && g.may.Has(need) {
		return name
	}
	return ""
}

// target returns the attribute of a function that may use the instructions
// of f, for the processors that have such a feature. Strict C has none: with
// every vector a loop, no function uses one.
func (g *generator) target(f cpu.Features) string {
	if g.strict {
		return ""
	}
	s := ""
	if x86 := f.On("amd64"); x86 != 0 {
		s = "VR_X86(__attribute__((target(\"" + strings.Join(x86.Names(), ",") + "\")))) "
	}
	if arm := f.On("arm64"); arm != 0 {
		s += "VR_ARM64(__attribute__((target(\"" + strings.Join(armNames(arm), ",") + "\")))) "
	}
	return s
}

// armNames returns how the C compilers name the features of arm64: the
// multiplication without carries belongs to aes there.
func armNames(f cpu.Features) []string {
	var names []string
	if f&(cpu.AES|cpu.PMULL) != 0 {
		names = append(names, "+aes")
	}
	if f&cpu.SHA2 != 0 {
		names = append(names, "+sha2")
	}
	return names
}

// indexType returns the type of the vector of indexes that the older gcc wants
// for a permutation of a vector of the type t.
func indexType(t *lower.Vec) *lower.Vec {
	return &lower.Vec{Elem: &lower.Int{Bits: int(lower.Layout64.SizeOf(t.Elem)) * 8}, N: t.N}
}

// half returns the index of a half.
func half(high bool) string {
	if high {
		return "1"
	}
	return "0"
}

// numbers writes a list of numbers with commas between them.
func numbers(list []int) string {
	s := make([]string, len(list))
	for i, n := range list {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

// vecShift writes a shift of every element. C shifts a vector by a number,
// which it takes as a number of the type of an element, so a count of the
// width or more is looked at before it is cut to that type.
func (g *generator) vecShift(e *lower.VecShift, t string) string {
	vec := e.X.Type().(*lower.Vec)
	elem := vec.Elem.(*lower.Int)
	count := g.value(e.Count)
	x := g.expr(e.X)
	num := g.typeName(elem)
	shr := e.Op == lower.Shr
	if !shr && elem.Signed {
		// To the left without a sign, where no bit can be lost wrongly.
		u := &lower.Int{Bits: elem.Bits}
		num = g.typeName(u)
		x = "(" + vecName(&lower.Vec{Elem: u, N: vec.N}) + ")" + x
	}
	width := strconv.Itoa(elem.Bits)
	op := " " + cOps[e.Op] + " "
	if !e.Wide {
		return "(" + t + ")(" + x + op + "(" + num + ")(" + count + "))"
	}
	if shr && elem.Signed {
		// The sign fills the element: the same as one less than the width.
		last := strconv.Itoa(elem.Bits - 1)
		return "(" + x + op + "(" + num + ")((" + count + ") < " + width + " ? (" + count + ") : " + last + "))"
	}
	return "((" + count + ") < " + width + " ? (" + t + ")(" + x + op + "(" + num + ")(" + count + ")) : (" + t + "){0})"
}
