package types

import (
	"go/constant"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// An operandMode says what kind of thing an expression is.
type operandMode byte

const (
	invalid   operandMode = iota // the expression has a mistake
	novalue                      // a call of a function without a result
	builtin                      // a predeclared function
	typexpr                      // a type
	constant_                    // a constant: the operand has a value
	variable                     // something with an address
	value                        // a computed value
	nilvalue                     // nil
)

var operandModeString = [...]string{
	invalid:   "invalid operand",
	novalue:   "no value",
	builtin:   "built-in",
	typexpr:   "type",
	constant_: "constant",
	variable:  "variable",
	value:     "value",
	nilvalue:  "nil",
}

// An operand is the result of checking an expression: what it is, its
// type, and its value when it is a constant.
type operand struct {
	mode operandMode
	expr ast.Expr
	typ  Type
	val  constant.Value
	id   builtinID
	vec  *VectorFunc // with builtinVector: which function or method of simd
}

// Pos returns the position of the expression of x, or NoPos.
func (x *operand) Pos() source.Pos {
	if x.expr == nil {
		return source.NoPos
	}
	return x.expr.Pos()
}

// isNil reports whether x is the value nil.
func (x *operand) isNil() bool { return x.mode == nilvalue }

// operandString describes x for a message:
//
//	x (variable of type int)
//	300 (untyped int constant)
//	c (constant 5 of type T)
//	f() (value of type T)
//	T (type)
//	nil
func (check *Checker) operandString(x *operand) string {
	return operandString(x, check.qualifier)
}

// String describes x with the names of packages before every named type.
func (x *operand) String() string { return operandString(x, nil) }

func operandString(x *operand, qf Qualifier) string {
	if x.mode == nilvalue {
		return "nil"
	}

	var expr string
	if x.expr != nil {
		expr = ExprString(x.expr)
	} else {
		switch x.mode {
		case builtin:
			expr = builtins[x.id].name
		case typexpr:
			expr = TypeString(x.typ, qf)
		case constant_:
			expr = x.val.String()
		}
	}

	var b strings.Builder
	if expr != "" {
		b.WriteString(expr)
		b.WriteString(" (")
	}

	hasType := false
	switch x.mode {
	case invalid, novalue, builtin, typexpr:
		// no type to show
	default:
		if x.typ != nil {
			if isUntyped(x.typ) {
				b.WriteString(x.typ.(*Basic).name)
				b.WriteByte(' ')
				break
			}
			hasType = true
		}
	}

	b.WriteString(operandModeString[x.mode])

	if x.mode == constant_ {
		if s := x.val.String(); s != expr {
			b.WriteByte(' ')
			b.WriteString(s)
		}
	}

	if hasType {
		if isValid(x.typ) {
			b.WriteString(" of type ")
			b.WriteString(TypeString(x.typ, qf))
		} else {
			b.WriteString(" with invalid type")
		}
	}

	if expr != "" {
		b.WriteByte(')')
	}
	return b.String()
}
