package lower

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Complex numbers (SPEC §24.5, §21). In the lowered form a complex number
// is a struct of two floats, the real part first: no backend has a new kind
// of value, and a complex number is stored, passed, returned, compared as a
// part of a struct and put into an interface like any other struct. An
// operation on complex numbers is written out here, as operations on the
// floats, in the way that Go's compiler works them out
// (cmd/compile/internal/ssagen/ssa.go for + - * and == and the conversions,
// cmd/compile/internal/walk/expr.go for the division), so that the bits of
// every result are Go's:
//
//   - + and - work on the parts, in the size of the type;
//   - * of a complex64 is worked out in float64 and the parts of the result
//     are narrowed: the 8 bytes of a complex64 are for storage only;
//   - / of two complex numbers is the function complex128div of the runtime
//     (Go's, std/runtime/complex.vare) for both types: a complex64 divides
//     by making both numbers complex128 and narrowing the result;
//   - == is the equality of the two real parts and of the two imaginary
//     parts, with the equality of floats (a NaN is not equal to itself, the
//     two zeros are equal).
//
// The C that the C backend writes has no fused multiply-add (-ffp-contract=off,
// SPEC §16.5), so the parts of a product are the products that the lowered
// form says.

// Complex64Type and Complex128Type are the lowered types of complex64 and
// complex128: two floats, re and im. They are not built-in structs of the
// runtime (BuiltinStructs): a program has the one that it uses among its
// Types (lowerer.complexStruct).
var (
	Complex64Type  = &Struct{Name: "Complex64", Fields: []Field{{"re", Float32Type}, {"im", Float32Type}}}
	Complex128Type = &Struct{Name: "Complex128", Fields: []Field{{"re", Float64Type}, {"im", Float64Type}}}
)

// The fields of a complex number.
const (
	complexRe = iota
	complexIm
)

// isComplex reports whether t is the lowered type of a complex number.
func isComplex(t Type) bool {
	return t == Type(Complex64Type) || t == Type(Complex128Type)
}

// complexPart returns the type of the real and of the imaginary part of the
// complex type t.
func complexPart(t Type) Type {
	return t.(*Struct).Fields[complexRe].Type
}

// complexStruct returns the lowered type of a complex type, the first time
// with its place in the Types of the program.
func (l *lowerer) complexStruct(t *Struct) Type {
	i := 0
	if t == Complex128Type {
		i = 1
	}
	if !l.complexIn[i] {
		l.complexIn[i] = true
		l.prog.Types = append(l.prog.Types, t)
	}
	return t
}

// complexParts returns the places of the two parts of the value x, a
// complex number: x itself when it is a variable, and a temporary that
// holds it otherwise, so that an expression of the parts that stands twice
// in the statements works out x once.
func (l *lowerer) complexParts(x Expr) (re, im Expr) {
	var p Place
	if load, ok := x.(*Load); ok && isVariable(load.X) {
		p = load.X
	} else {
		p = l.asPlace(l.reuse(x))
	}
	return &Load{X: &FieldOf{X: p, Index: complexRe}}, &Load{X: &FieldOf{X: p, Index: complexIm}}
}

// makeComplex returns the complex number of the type t whose parts are re
// and im, which are expressions of the part type: it is built in a
// temporary of its own.
func (l *lowerer) makeComplex(t Type, re, im Expr) Expr {
	l.complexStruct(t.(*Struct))
	local := l.newLocal("z", t)
	p := &LocalRef{Local: local}
	l.assign(&FieldOf{X: p, Index: complexRe}, re)
	l.assign(&FieldOf{X: p, Index: complexIm}, im)
	local.Temp = true // not assigned again
	return &Load{X: p}
}

// floatConst returns the constant float of the type t, a Float, with the
// value v rounded to the size of t.
func floatConst(t Type, v float64) *Const {
	if t.(*Float).Bits == 32 {
		v = float64(float32(v))
	}
	return &Const{Typ: t, Float: v}
}

// complexConst returns the complex constant val as a value of the lowered
// type t. The parts of the constant are rounded to the size of the parts of
// t, once (Go's rule: the parts are what is rounded).
func (l *lowerer) complexConst(t Type, val constant.Value) Expr {
	re, im := complexValue(t, val)
	if re.Float == 0 && im.Float == 0 {
		return zero(l.complexStruct(t.(*Struct)))
	}
	return l.makeComplex(t, re, im)
}

// complexValue returns the parts of the complex constant val as constants
// of the part type of t.
func complexValue(t Type, val constant.Value) (re, im *Const) {
	part := complexPart(t)
	r, _ := constant.Float64Val(constant.ToFloat(constant.Real(val)))
	i, _ := constant.Float64Val(constant.ToFloat(constant.Imag(val)))
	if part.(*Float).Bits == 32 {
		r32, _ := constant.Float32Val(constant.ToFloat(constant.Real(val)))
		i32, _ := constant.Float32Val(constant.ToFloat(constant.Imag(val)))
		r, i = float64(r32), float64(i32)
	}
	return &Const{Typ: part, Float: r}, &Const{Typ: part, Float: i}
}

// complexStatic returns the complex constant val as the start value of a
// variable of the lowered type t: nil for zero.
func (l *lowerer) complexStatic(t Type, val constant.Value) Static {
	re, im := complexValue(t, val)
	l.complexStruct(t.(*Struct))
	if re.Float == 0 && im.Float == 0 {
		return nil
	}
	return &StaticList{Typ: t, Elems: []Static{re, im}}
}

// widen returns the part x as a float64, when the parts are float32.
func widen(x Expr) Expr {
	if x.Type() == Float32Type {
		return &Convert{To: Float64Type, X: x}
	}
	return x
}

// narrow is the opposite of widen, for the parts of a complex number of the
// type t.
func narrow(t Type, x Expr) Expr {
	if complexPart(t) == Float32Type {
		return &Convert{To: Float32Type, X: x}
	}
	return x
}

// complexNeg returns -x of a complex number: both parts are negated.
func (l *lowerer) complexNeg(x Expr) Expr {
	re, im := l.complexParts(x)
	return l.makeComplex(x.Type(), &Unary{Op: Neg, X: re}, &Unary{Op: Neg, X: im})
}

// complexArith returns "x op y" for two complex numbers of one type, for
// + - * and /.
func (l *lowerer) complexArith(op Op, x, y Expr) Expr {
	t := x.Type()
	switch op {
	case Add, Sub:
		xr, xi := l.complexParts(x)
		yr, yi := l.complexParts(y)
		return l.makeComplex(t, &Binary{Op: op, X: xr, Y: yr}, &Binary{Op: op, X: xi, Y: yi})

	case Mul:
		// In float64, whatever the size of the type.
		xr, xi := l.complexParts(x)
		yr, yi := l.complexParts(y)
		a, b, c, d := widen(xr), widen(xi), widen(yr), widen(yi)
		re := &Binary{Op: Sub, X: &Binary{Op: Mul, X: a, Y: c}, Y: &Binary{Op: Mul, X: b, Y: d}}
		im := &Binary{Op: Add, X: &Binary{Op: Mul, X: a, Y: d}, Y: &Binary{Op: Mul, X: b, Y: c}}
		return l.makeComplex(t, narrow(t, re), narrow(t, im))

	case Div:
		// The runtime divides complex128 numbers. A complex64 is made
		// one, and the result is made one again.
		div := l.runtimeFunc("complex128div", Complex128Type, Complex128Type, Complex128Type)
		q := l.callRuntime(div, l.complexTo(Complex128Type, x), l.complexTo(Complex128Type, y))
		return l.complexTo(t, q)
	}
	l.bug(l.pos, nil)
	return zero(t)
}

// complexTo returns the complex number x as a value of the complex type to:
// each part is rounded to the size of the parts of to.
func (l *lowerer) complexTo(to Type, x Expr) Expr {
	if x.Type() == to {
		return x
	}
	re, im := l.complexParts(x)
	part := complexPart(to)
	return l.makeComplex(to, &Convert{To: part, X: re}, &Convert{To: part, X: im})
}

// complexCompare returns "x == y" or "x != y" for two complex numbers: the
// two real parts are equal and the two imaginary parts are.
func (l *lowerer) complexCompare(op Op, x, y Expr) Expr {
	xr, xi := l.complexParts(x)
	yr, yi := l.complexParts(y)
	eq := Expr(&Binary{Op: And, X: &Binary{Op: Eq, X: xr, Y: yr}, Y: &Binary{Op: Eq, X: xi, Y: yi}})
	if op == Ne {
		return &Unary{Op: Not, X: eq}
	}
	return eq
}

// complexOne returns the complex number 1 of the type t, which x++ adds.
func (l *lowerer) complexOne(t Type) Expr {
	part := complexPart(t)
	return l.makeComplex(t, &Const{Typ: part, Float: 1}, &Const{Typ: part})
}

// complexBuiltin lowers a call of complex, real or imag.
func (l *lowerer) complexBuiltin(e *ast.CallExpr, name string) Expr {
	if name == "complex" {
		t := l.typ(l.typeOf(e))
		part := complexPart(t)
		var ops []Expr
		if _, several := l.typeOf(e.Args[0]).(*types.Tuple); several {
			// "complex(f())": the two results of one call.
			ops = l.callResults(e.Args[0])
		} else {
			ops = l.operands(e.Args, nil)
		}
		for i, x := range ops {
			if x.Type() == part {
				continue
			}
			// A constant that the checker typed with the other float
			// type of its operand: a constant has no conversion.
			if c, ok := x.(*Const); ok {
				ops[i] = floatConst(part, c.Float)
			} else {
				ops[i] = &Convert{To: part, X: x}
			}
		}
		return l.makeComplex(t, ops[0], ops[1])
	}
	re, im := l.complexParts(l.expr(e.Args[0]))
	if name == "real" {
		return re
	}
	return im
}

// printComplex writes the complex number x of the type t as print and
// println do (SPEC §4.4), in Go's form: "(", the real part, the imaginary
// part with its sign, "i)". Each part is written as a float of its size by
// the package internal/strconv; the runtime adds the "+" that a part
// without a sign lacks.
func (l *lowerer) printComplex(x Expr, t Type) {
	bits := int64(complexPart(t).(*Float).Bits)
	p := l.asPlace(x)
	part := func(i int) Expr {
		var v Expr = &Load{X: &FieldOf{X: p, Index: i}}
		if bits != 64 {
			v = &Convert{To: Float64Type, X: v}
		}
		return v
	}
	text := func(s string) {
		l.callRuntime(l.runtimeFunc("printString", nil, l.StringType), &Load{X: &GlobalRef{Global: l.stringGlobal(s)}})
	}
	text("(")
	l.callRuntime(l.floatPrinter(), part(complexRe), l.intConst(bits))
	l.callRuntime(l.runtimeFunc("printComplexSign", nil, Float64Type), part(complexIm))
	l.callRuntime(l.floatPrinter(), part(complexIm), l.intConst(bits))
	text("i)")
}
