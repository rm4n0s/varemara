package types

import (
	"go/constant"
	gotoken "go/token"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Complex numbers (SPEC §24.5). The types and the constants are in types.go
// and const.go; the three predeclared functions complex, real and imag are
// here. The checks follow the cases of "complex" and "real, imag" of
// builtin in src/go/types/builtins.go of Go 1.27.3. A generic function is
// checked once for every set of type arguments (SPEC §5.3), so the
// argument of one of these functions never has a type that is a type
// parameter, and nothing of Go's applyTypeFunc is needed.

// complexArgs checks the arguments of a call of complex, real or imag, which
// must be want values, and returns them. It returns nil after a diagnostic
// for any of them, or for their number.
func (check *Checker) complexArgs(e *ast.CallExpr, name string, want int) []*operand {
	if e.Ellipsis.IsValid() {
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in %s", name)
		return nil
	}
	// As for a function, one call with several results gives all the
	// values: "complex(f())".
	args := check.exprList(e.Args)
	for _, a := range args {
		if a.mode == invalid {
			return nil
		}
	}
	if len(args) == want {
		return args
	}
	qualifier := "not enough"
	pos := e.Rparen
	if len(args) > want {
		qualifier = "too many"
		pos = e.Args[0].Pos()
		if len(e.Args) > want {
			pos = e.Args[want].Pos()
		}
	}
	check.errorf(pos, "%s arguments for %s (expected %d, found %d)", qualifier, name, want, len(args))
	return nil
}

// builtinComplex checks "complex(r, i)": a complex number made of two
// floats of one type. complex64 is made of float32, complex128 of float64,
// and an untyped complex constant of untyped floats.
func (check *Checker) builtinComplex(x *operand, e *ast.CallExpr) {
	args := check.complexArgs(e, "complex", 2)
	if args == nil {
		return
	}
	*x = *args[0]
	y := args[1]

	// An untyped argument takes the type of the other one.
	d := 0
	if isUntyped(x.typ) {
		d |= 1
	}
	if isUntyped(y.typ) {
		d |= 2
	}
	switch d {
	case 1:
		check.convertUntyped(x, y.typ)
	case 2:
		check.convertUntyped(y, x.typ)
	case 3:
		// Both are untyped. Constants become untyped floats where they can
		// be. When one of them is no constant (it has a shift of a constant
		// in it that has no type yet), both become float64, which the shift
		// does not allow: that is the diagnostic.
		if x.mode == constant_ && y.mode == constant_ {
			toFloat := func(x *operand) {
				if isNumeric(x.typ) && constant.Sign(constant.Imag(x.val)) == 0 {
					x.typ = Typ[UntypedFloat]
				}
			}
			toFloat(x)
			toFloat(y)
		} else {
			check.convertUntyped(x, Typ[Float64])
			check.convertUntyped(y, Typ[Float64])
		}
	}
	if x.mode == invalid || y.mode == invalid {
		x.mode = invalid
		return
	}

	if !Identical(x.typ, y.typ) {
		check.errorf(x.Pos(), invalidOp+"%s (mismatched types %s and %s)", ExprString(e), x.typ, y.typ)
		x.mode = invalid
		return
	}

	var res Type
	if t, ok := x.typ.Underlying().(*Basic); ok {
		switch t.kind {
		case Float32:
			res = Typ[Complex64]
		case Float64:
			res = Typ[Complex128]
		case UntypedFloat:
			res = Typ[UntypedComplex]
		}
	}
	if res == nil {
		check.errorf(x.Pos(), invalidArg+"arguments have type %s, expected floating-point", x.typ)
		x.mode = invalid
		return
	}

	if x.mode == constant_ && y.mode == constant_ {
		x.val = constant.BinaryOp(constant.ToFloat(x.val), gotoken.ADD, constant.MakeImag(constant.ToFloat(y.val)))
	} else {
		x.mode = value
		check.hasCall = true
	}
	x.typ = res
	x.expr = e
}

// builtinRealImag checks "real(z)" and "imag(z)": the real or the
// imaginary part of a complex number, a float of half its size. The part
// of an untyped constant is an untyped float.
func (check *Checker) builtinRealImag(x *operand, e *ast.CallExpr, id builtinID) {
	args := check.complexArgs(e, builtins[id].name, 1)
	if args == nil {
		return
	}
	*x = *args[0]

	if isUntyped(x.typ) {
		if x.mode == constant_ {
			// A constant number is always a complex constant.
			if isNumeric(x.typ) {
				x.typ = Typ[UntypedComplex]
			}
		} else {
			// An untyped value that is no constant has a shift of a constant
			// in it: it becomes a complex128, which the shift does not allow.
			check.convertUntyped(x, Typ[Complex128])
			if x.mode == invalid {
				return
			}
		}
	}

	var res Type
	if t, ok := x.typ.Underlying().(*Basic); ok {
		switch t.kind {
		case Complex64:
			res = Typ[Float32]
		case Complex128:
			res = Typ[Float64]
		case UntypedComplex:
			res = Typ[UntypedFloat]
		}
	}
	if res == nil {
		check.errorf(x.Pos(), invalidArg+"argument has type %s, expected complex type", x.typ)
		x.mode = invalid
		return
	}

	switch {
	case x.mode != constant_:
		x.mode = value
		check.hasCall = true
	case id == builtinReal:
		x.val = constant.Real(x.val)
	default:
		x.val = constant.Imag(x.val)
	}
	x.typ = res
	x.expr = e
}

// ContainsComplex reports whether t is a complex type or is made of one: a
// pointer, a slice, an array, a map, a struct, a function or a named type
// with a complex type in it. The lowering uses it until it knows complex
// numbers (step 39.2).
func ContainsComplex(t Type) bool {
	if b, ok := t.(*Basic); ok {
		return b.info&IsComplex != 0 // the usual case needs no memory
	}
	return containsComplex(t, map[Type]bool{})
}

func containsComplex(t Type, seen map[Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	if _, basic := t.(*Basic); !basic {
		seen[t] = true
	}
	switch u := t.Underlying().(type) {
	case *Basic:
		return u.info&IsComplex != 0
	case *Pointer:
		return containsComplex(u.base, seen)
	case *Slice:
		return containsComplex(u.elem, seen)
	case *Dynamic:
		return containsComplex(u.elem, seen)
	case *Array:
		return containsComplex(u.elem, seen)
	case *Map:
		return containsComplex(u.key, seen) || containsComplex(u.elem, seen)
	case *Struct:
		for _, f := range u.fields {
			if containsComplex(f.typ, seen) {
				return true
			}
		}
	case *Signature:
		for _, tuple := range []*Tuple{u.params, u.results} {
			if tuple == nil {
				continue
			}
			for _, v := range tuple.vars {
				if containsComplex(v.typ, seen) {
					return true
				}
			}
		}
	case *Tuple:
		for _, v := range u.vars {
			if containsComplex(v.typ, seen) {
				return true
			}
		}
	}
	return false
}
