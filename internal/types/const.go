package types

import (
	"go/constant"
	gotoken "go/token"
	"math"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// goToken returns the token of Go that the package go/constant knows for
// an operator or a kind of literal.
func goToken(k token.Kind) gotoken.Token {
	switch k {
	case token.Int:
		return gotoken.INT
	case token.Float:
		return gotoken.FLOAT
	case token.Imag:
		return gotoken.IMAG
	case token.Rune:
		return gotoken.CHAR
	case token.String:
		return gotoken.STRING
	case token.Add:
		return gotoken.ADD
	case token.Sub:
		return gotoken.SUB
	case token.Mul:
		return gotoken.MUL
	case token.Quo:
		return gotoken.QUO
	case token.Rem:
		return gotoken.REM
	case token.And:
		return gotoken.AND
	case token.Or:
		return gotoken.OR
	case token.Xor:
		return gotoken.XOR
	case token.Shl:
		return gotoken.SHL
	case token.Shr:
		return gotoken.SHR
	case token.AndNot:
		return gotoken.AND_NOT
	case token.LAnd:
		return gotoken.LAND
	case token.LOr:
		return gotoken.LOR
	case token.Eql:
		return gotoken.EQL
	case token.Neq:
		return gotoken.NEQ
	case token.Lss:
		return gotoken.LSS
	case token.Leq:
		return gotoken.LEQ
	case token.Gtr:
		return gotoken.GTR
	case token.Geq:
		return gotoken.GEQ
	case token.Not:
		return gotoken.NOT
	}
	return gotoken.ILLEGAL
}

// A convError says why a constant cannot have a type.
type convError int

const (
	convOK        convError = iota
	convTruncated           // a float with a fraction for an integer type
	convOverflow            // a number too large for the type
	convInvalid             // a value of another kind
)

// overflow checks the constant x after an operation: a typed constant must
// fit its type, and an untyped integer must not grow without end. opPos is
// the position of the operator.
func (check *Checker) overflow(x *operand, opPos source.Pos) {
	if x.val.Kind() == constant.Unknown {
		check.errorf(opPos, "constant result is not representable")
		return
	}
	if isTyped(x.typ) {
		v, code := check.representation(x, x.typ.Underlying().(*Basic))
		if code != convOK {
			check.errorf(x.Pos(), "constant %s overflows %s", x.val, x.typ)
			x.mode = invalid
			return
		}
		x.val = v
		return
	}
	// Untyped integers have 512 bits, as in Go.
	const prec = 512
	if x.val.Kind() == constant.Int && constant.BitLen(x.val) > prec {
		op := opName(x.expr)
		if op != "" {
			op += " "
		}
		check.errorf(opPos, "constant %soverflow", op)
		x.val = constant.MakeUnknown()
	}
}

// opName names the operation of e for the overflow message.
func opName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.BinaryExpr:
		switch e.Op {
		case token.Add:
			return "addition"
		case token.Sub:
			return "subtraction"
		case token.Xor:
			return "bitwise XOR"
		case token.Mul:
			return "multiplication"
		case token.Shl:
			return "shift"
		}
	case *ast.UnaryExpr:
		switch e.Op {
		case token.Sub:
			return "negation"
		case token.Xor:
			return "bitwise complement"
		}
	}
	return ""
}

// representable checks that the constant x can have the type typ and
// rounds its value to it. Otherwise it reports why not and makes x
// invalid.
func (check *Checker) representable(x *operand, typ *Basic) {
	v, code := check.representation(x, typ)
	if code != convOK {
		check.invalidConversion(code, x, typ)
		x.mode = invalid
		return
	}
	x.val = v
}

// representation returns the value of the constant x as a value of the
// type typ, or why it has none.
func (check *Checker) representation(x *operand, typ *Basic) (constant.Value, convError) {
	v := x.val
	if !representableConst(x.val, check, typ, &v) {
		if isNumeric(x.typ) && isNumeric(typ) {
			// integer -> integer: overflows
			// float   -> integer: truncated
			// float   -> float:   overflows
			// complex -> real:    truncated, when the imaginary part is not 0
			if !isInteger(x.typ) && isInteger(typ) {
				return nil, convTruncated
			}
			if isComplex(x.typ) && !isComplex(typ) && constant.Sign(constant.Imag(x.val)) != 0 {
				return nil, convTruncated
			}
			return nil, convOverflow
		}
		return nil, convInvalid
	}
	return v, convOK
}

func (check *Checker) invalidConversion(code convError, x *operand, target Type) {
	msg := "cannot convert %s to type %s"
	switch code {
	case convTruncated:
		msg = "%s truncated to %s"
	case convOverflow:
		msg = "%s overflows %s"
	}
	check.errorf(x.Pos(), msg, x, target)
}

// representableConst reports whether the constant x can have the type
// typ. When rounded is not nil, it gets the value as that type holds it
// (a float rounded to float32, an integer written as 1.0 as 1).
func representableConst(x constant.Value, check *Checker, typ *Basic, rounded *constant.Value) bool {
	if x.Kind() == constant.Unknown {
		return true // a mistake that was reported
	}

	switch {
	case typ.info&IsInteger != 0:
		x := constant.ToInt(x)
		if x.Kind() != constant.Int {
			return false
		}
		if rounded != nil {
			*rounded = x
		}
		if typ.kind == UntypedInt || typ.kind == UntypedRune {
			return true
		}
		bits := check.bitsOf(typ)
		if typ.info&IsUnsigned != 0 {
			return constant.Sign(x) >= 0 && constant.BitLen(x) <= int(bits)
		}
		if v, ok := constant.Int64Val(x); ok {
			if bits == 64 {
				return true
			}
			return int64(-1)<<(bits-1) <= v && v <= int64(1)<<(bits-1)-1
		}
		return false

	case typ.info&IsFloat != 0:
		x := constant.ToFloat(x)
		if x.Kind() != constant.Float {
			return false
		}
		switch typ.kind {
		case Float32:
			f32, _ := constant.Float32Val(x)
			f := float64(f32)
			if math.IsInf(f, 0) {
				return false
			}
			if rounded != nil {
				*rounded = constant.MakeFloat64(f)
			}
			return true
		case Float64:
			f, _ := constant.Float64Val(x)
			if math.IsInf(f, 0) {
				return false
			}
			if rounded != nil {
				*rounded = constant.MakeFloat64(f)
			}
			return true
		case UntypedFloat:
			return true
		}

	case typ.info&IsComplex != 0:
		x := constant.ToComplex(x)
		if x.Kind() != constant.Complex {
			return false
		}
		var round func(constant.Value) (constant.Value, bool)
		switch typ.kind {
		case Complex64:
			round = func(v constant.Value) (constant.Value, bool) {
				f, _ := constant.Float32Val(v)
				return constant.MakeFloat64(float64(f)), !math.IsInf(float64(f), 0)
			}
		case Complex128:
			round = func(v constant.Value) (constant.Value, bool) {
				f, _ := constant.Float64Val(v)
				return constant.MakeFloat64(f), !math.IsInf(f, 0)
			}
		case UntypedComplex:
			return true
		default:
			return false
		}
		re, ok := round(constant.Real(x))
		if !ok {
			return false
		}
		im, ok := round(constant.Imag(x))
		if !ok {
			return false
		}
		if rounded != nil {
			*rounded = constant.BinaryOp(re, gotoken.ADD, constant.MakeImag(im))
		}
		return true

	case typ.info&IsString != 0:
		return x.Kind() == constant.String

	case typ.info&IsBoolean != 0:
		return x.Kind() == constant.Bool
	}
	return false
}
