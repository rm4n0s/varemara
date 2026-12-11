package types

import (
	"go/constant"
	"unicode"

	"github.com/rm4n0s/varemara/internal/ast"
)

// call checks a call expression: a conversion "T(x)", a call of a builtin
// or a call of a function.
func (check *Checker) call(x *operand, e *ast.CallExpr) {
	check.exprOrType(x, e.Fun)
	switch x.mode {
	case invalid:
		// The arguments are still looked at, for their own mistakes.
		check.useArgs(e.Args)
		x.expr = e
		return

	case typexpr:
		// A conversion.
		T := x.typ
		x.mode = invalid
		switch n := len(e.Args); {
		case n == 0:
			check.errorf(e.Rparen, "missing argument in conversion to %s", T)
		case n > 1:
			check.useArgs(e.Args)
			check.errorf(e.Args[n-1].Pos(), "too many arguments in conversion to %s", T)
		case e.Ellipsis.IsValid():
			check.useArgs(e.Args)
			check.errorf(e.Ellipsis, "invalid use of ... in conversion to %s", T)
		default:
			check.expr(x, e.Args[0])
			if x.mode != invalid {
				check.conversion(x, T)
			}
		}
		x.expr = e
		return

	case builtin:
		id := x.id
		check.useArgs(e.Args)
		check.notYet(e.Pos(), "the builtin "+builtins[id].name, builtins[id].step)
		x.mode = invalid
		x.expr = e
		return
	}

	check.useArgs(e.Args)
	check.notYet(e.Pos(), "a call of a function", "2.3")
	x.mode = invalid
	x.expr = e
}

// useArgs checks expressions whose values are not needed, so that their
// own mistakes are reported and their names are recorded as used.
func (check *Checker) useArgs(args []ast.Expr) {
	for _, arg := range args {
		var x operand
		check.rawExpr(&x, arg)
	}
}

// conversion checks the conversion of x to the type T.
func (check *Checker) conversion(x *operand, T Type) {
	constArg := x.mode == constant_

	ok := false
	cause := ""
	switch {
	case x.isNil():
		ok = hasNil(T)
		if ok {
			x.mode = value
		}

	case constArg && isConstType(T):
		// A constant conversion.
		t := T.Underlying().(*Basic)
		switch {
		case representableConst(x.val, check, t, &x.val):
			ok = true
		case isInteger(x.typ) && isString(t):
			// string(65) is "A", for constants only (SPEC §5).
			codepoint := unicode.ReplacementChar
			if i, isUint := constant.Uint64Val(x.val); isUint && i <= unicode.MaxRune {
				codepoint = rune(i)
			}
			x.val = constant.MakeString(string(codepoint))
			ok = true
		}
		// An integer constant that an integer type cannot hold.
		if !ok && isInteger(x.typ) && isInteger(t) {
			check.errorf(x.Pos(), "constant %s overflows %s", x.val, T)
			x.mode = invalid
			return
		}

	default:
		ok, cause = check.convertibleTo(x, T)
		if ok {
			x.mode = value
		}
	}

	if !ok {
		if cause != "" {
			check.errorf(x.Pos(), "cannot convert %s to type %s: %s", x, T, cause)
		} else {
			check.errorf(x.Pos(), "cannot convert %s to type %s", x, T)
		}
		x.mode = invalid
		return
	}

	// The argument has its final type: the conversion gives an untyped
	// value its type.
	if isUntyped(x.typ) {
		final := T
		switch {
		case isInterface(T) || constArg && !isConstType(T) || x.isNil():
			final = Default(x.typ)
		case x.mode == constant_ && isInteger(x.typ) && isString(T):
			final = x.typ
		}
		check.updateExprType(x.expr, final, true)
	}
	x.typ = T
}

// convertibleTo reports whether the value x, which is not a constant that
// the type T can hold, can be converted to T, and may say why not.
func (check *Checker) convertibleTo(x *operand, T Type) (bool, string) {
	if ok, _ := check.assignableTo(x, T); ok {
		return true, ""
	}

	V := x.typ
	Vu := V.Underlying()
	Tu := T.Underlying()

	// The same underlying type.
	if Identical(Vu, Tu) {
		return true, ""
	}

	// Pointers to types with the same underlying type.
	if V, ok := V.(*Pointer); ok {
		if T, ok := T.(*Pointer); ok {
			if Identical(V.base.Underlying(), T.base.Underlying()) {
				return true, ""
			}
		}
	}

	// Numbers.
	if isNumeric(Vu) && isNumeric(Tu) {
		return true, ""
	}

	// SPEC §5: no conversion allocates.
	if isString(Tu) && isInteger(Vu) {
		return false, "a number is converted to a string by the package strconv, a rune by strings.FromRune"
	}
	if isString(Vu) || isString(Tu) {
		if isByteOrRuneSlice(Vu) || isByteOrRuneSlice(Tu) {
			return false, "use the package strings"
		}
	}
	return false, ""
}

// isByteOrRuneSlice reports whether t is []byte or []rune.
func isByteOrRuneSlice(t Type) bool {
	s, ok := t.(*Slice)
	if !ok {
		return false
	}
	b, ok := s.elem.Underlying().(*Basic)
	return ok && (b.kind == Byte || b.kind == Rune)
}
