package types

import (
	"go/constant"
	gotoken "go/token"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// An exprKind says what an expression is as a statement.
type exprKind int

const (
	conversion exprKind = iota // a conversion: a value nobody uses
	expression                 // another value nobody uses
	statement                  // a call: it can stand as a statement
)

// lookup returns the object that the name id stands for where it is
// written: in a function a name is visible after its declaration only.
func (check *Checker) lookup(id *ast.Ident) Object {
	_, obj := check.lookupScope(id)
	return obj
}

// lookupScope is lookup with the scope that declares the object.
func (check *Checker) lookupScope(id *ast.Ident) (*Scope, Object) {
	pos := check.pos
	if !pos.IsValid() {
		pos = id.Pos()
	}
	return check.scope.LookupParent(id.Name, pos)
}

// expr checks the expression e, which must be a single value, and puts the
// result into x.
func (check *Checker) expr(x *operand, e ast.Expr) {
	check.rawExpr(x, e)
	check.singleValue(x)
	switch x.mode {
	case novalue:
		check.errorf(x.Pos(), "%s used as value", x)
		x.mode = invalid
	case builtin:
		check.errorf(x.Pos(), "%s must be called", x)
		x.mode = invalid
	case typexpr:
		check.errorf(x.Pos(), "%s is not an expression", x)
		x.mode = invalid
	case value:
		check.nonGeneric(x)
	}
}

// nonGeneric reports a generic function that stands where a value is
// expected: it is one only with its type arguments (SPEC §5.3).
func (check *Checker) nonGeneric(x *operand) {
	if g, ok := x.typ.(*Generic); ok {
		check.errorf(x.Pos(), "cannot use the generic function %s without its type arguments: %s[...]", g.fn.name, ExprString(x.expr))
		x.mode = invalid
	}
}

// exprOrType checks e, which may be a value or a type.
func (check *Checker) exprOrType(x *operand, e ast.Expr) {
	check.rawExpr(x, e)
	check.singleValue(x)
	if x.mode == novalue {
		check.errorf(x.Pos(), "%s used as value or type", x)
		x.mode = invalid
	}
}

// singleValue reports a call with several results where one value is
// expected.
func (check *Checker) singleValue(x *operand) {
	if x.mode == value {
		if t, ok := x.typ.(*Tuple); ok && t.Len() != 1 {
			check.errorf(x.Pos(), "multiple-value %s in single-value context", x)
			x.mode = invalid
		}
	}
}

// rawExpr checks e and records what it is. An expression without a type
// yet is remembered until it gets one.
func (check *Checker) rawExpr(x *operand, e ast.Expr) exprKind {
	kind := check.exprInternal(x, e)
	x.expr = e
	check.record(x, e)
	return kind
}

// record notes the type and the value of the expression e, whose operand
// is x.
func (check *Checker) record(x *operand, e ast.Expr) {

	switch x.mode {
	case invalid:
		// nothing is recorded
	case novalue:
		check.recordTypeAndValue(e, novalue, (*Tuple)(nil), nil)
	default:
		// Only a constant has a value: "1 << n" is the value 1 no more.
		if x.mode != constant_ {
			x.val = nil
		}
		if b, ok := x.typ.(*Basic); ok && b.info&IsUntyped != 0 && x.mode != builtin && x.mode != typexpr {
			check.rememberUntyped(e, false, x.mode, b, x.val)
		} else {
			check.recordTypeAndValue(e, x.mode, x.typ, x.val)
		}
	}
}

func (check *Checker) exprInternal(x *operand, e ast.Expr) exprKind {
	x.mode = invalid
	x.typ = Typ[Invalid]
	x.val = nil
	kind := expression

	switch e := e.(type) {
	case *ast.BadExpr:
		// The parser reported it.

	case *ast.Ident:
		check.ident(x, e, false)

	case *ast.BasicLit:
		check.basicLit(x, e)

	case *ast.ParenExpr:
		kind = check.rawExpr(x, e.X)

	case *ast.UnaryExpr:
		check.unary(x, e)

	case *ast.BinaryExpr:
		check.binary(x, e, e.X, e.Y, e.Op, e.OpPos)

	case *ast.CallExpr:
		kind = check.call(x, e)

	case *ast.StarExpr:
		check.exprOrType(x, e.X)
		switch x.mode {
		case invalid:
		case typexpr:
			x.typ = &Pointer{base: x.typ}
		case builtin:
			check.errorf(x.Pos(), "%s must be called", x)
			x.mode = invalid
		default:
			check.indirect(x, e)
		}

	case *ast.KeyValueExpr:
		check.errorf(e.Pos(), "no key: value expected")

	case *ast.Ellipsis:
		check.errorf(e.Pos(), "invalid use of ...")

	case *ast.ArrayType, *ast.SliceType, *ast.DynamicArrayType, *ast.MapType,
		*ast.StructType, *ast.FuncType, *ast.InterfaceType:
		x.mode = typexpr
		x.typ = check.typ(e)

	case *ast.CompositeLit:
		check.compositeLit(x, e, nil)
	case *ast.SelectorExpr:
		check.selector(x, e)
	case *ast.IndexExpr:
		check.indexExpr(x, e)
	case *ast.SliceExpr:
		check.sliceExpr(x, e)
	case *ast.FuncLit:
		check.funcLit(x, e)
	case *ast.TypeAssertExpr:
		check.typeAssertion(x, e)
	case *ast.TryExpr:
		return check.tryExpr(x, e)
	case *ast.ContextExpr:
		check.errorf(e.Pos(), "context is not a value: use one of its fields, %s (SPEC §11.1)", contextFields)
	case *ast.RouteLit:
		check.routeLit(x, e)

	default:
		check.errorf(e.Pos(), "unexpected expression %s", e)
	}
	return kind
}

// ident checks the use of a name. wantType says that a type is expected,
// which matters for the message when the name stands for nothing.
func (check *Checker) ident(x *operand, e *ast.Ident, wantType bool) {
	x.mode = invalid
	x.expr = e

	declared, obj := check.lookupScope(e)
	if obj == nil {
		switch {
		case e.Name == "_" && wantType:
			check.errorf(e.Pos(), "cannot use _ as type")
		case e.Name == "_":
			check.errorf(e.Pos(), "cannot use _ as value")
		default:
			check.errorf(e.Pos(), "undefined: %s", e.Name)
		}
		return
	}
	check.recordUse(e, obj)

	// A package-level object that has no type yet is resolved now.
	if obj.Type() == nil || obj.color() != black {
		check.objDecl(obj)
	}
	typ := obj.Type()
	if typ == nil {
		// The object is being resolved: a cycle that objDecl looked at.
		typ = Typ[Invalid]
	}

	switch obj := obj.(type) {
	case *PkgName:
		obj.used = true
		check.errorf(e.Pos(), "use of package %s without selector", obj.name)
		return

	case *Const:
		check.addDeclDep(obj)
		if !isValid(typ) {
			return
		}
		if obj.parent == Universe && obj.name == "iota" {
			if check.iota == nil {
				check.errorf(e.Pos(), "cannot use iota outside constant declaration")
				return
			}
			x.val = check.iota
		} else {
			x.val = obj.val
		}
		x.mode = constant_

	case *TypeName:
		if !isValid(typ) {
			return
		}
		x.mode = typexpr

	case *Var:
		obj.used = true
		check.addDeclDep(obj)
		check.capture(obj, declared)
		if !isValid(typ) {
			return
		}
		x.mode = variable
		if obj.extern != "" {
			x.mode = value // a constant of C: it is not assigned to
		}

	case *Func:
		check.addDeclDep(obj)
		check.notExported(obj, e.Pos())
		if !isValid(typ) {
			return
		}
		x.mode = value

	case *TagName:
		// A tag of a function around this place, by its name.
		x.mode = value

	case *Builtin:
		x.id = obj.id
		x.vec = obj.vec
		x.mode = builtin

	case *Nil:
		x.mode = nilvalue
	}
	x.typ = typ
}

// basicLit checks a literal: an untyped constant.
func (check *Checker) basicLit(x *operand, e *ast.BasicLit) {
	val := constant.MakeFromLiteral(e.Value, goToken(e.Kind), 0)
	if val.Kind() == constant.Unknown {
		// The lexer reported a literal it could not read; a number that is
		// too large for a constant is reported here.
		switch e.Kind {
		case token.Int, token.Float, token.Imag:
			check.errorf(e.Pos(), "malformed constant: %s", e.Value)
		}
		return
	}
	switch e.Kind {
	case token.Int:
		x.typ = Typ[UntypedInt]
	case token.Float:
		x.typ = Typ[UntypedFloat]
	case token.Imag:
		x.typ = Typ[UntypedComplex]
	case token.Rune:
		x.typ = Typ[UntypedRune]
	case token.String:
		x.typ = Typ[UntypedString]
	default:
		return
	}
	x.mode = constant_
	x.val = val
}

// ----------------------------------------------------------------------------
// Operators

func isShift(op token.Kind) bool { return op == token.Shl || op == token.Shr }

func isComparison(op token.Kind) bool {
	switch op {
	case token.Eql, token.Neq, token.Lss, token.Leq, token.Gtr, token.Geq:
		return true
	}
	return false
}

// opPredicate returns what the operand of the operator op must be, as a
// test and as words, or nil for an operator that does not exist.
func unaryPredicate(op token.Kind) func(Type) bool {
	switch op {
	case token.Add, token.Sub:
		return isNumericOrInvalid
	case token.Xor:
		return isIntegerOrInvalid
	case token.Not:
		return isBooleanOrInvalid
	}
	return nil
}

func binaryPredicate(op token.Kind) func(Type) bool {
	switch op {
	case token.Add:
		return func(t Type) bool { return isNumeric(t) || isString(t) || !isValid(t.Underlying()) }
	case token.Sub, token.Mul, token.Quo:
		return isNumericOrInvalid
	case token.Rem, token.And, token.Or, token.Xor, token.AndNot:
		return isIntegerOrInvalid
	case token.LAnd, token.LOr:
		return isBooleanOrInvalid
	}
	return nil
}

func isNumericOrInvalid(t Type) bool { return isNumeric(t) || !isValid(t.Underlying()) }
func isIntegerOrInvalid(t Type) bool { return isInteger(t) || !isValid(t.Underlying()) }
func isBooleanOrInvalid(t Type) bool { return isBoolean(t) || !isValid(t.Underlying()) }

// opDefined reports whether the operator op is defined on the operand x,
// and says so when it is not.
func (check *Checker) opDefined(pred func(Type) bool, x *operand, op token.Kind) bool {
	if pred == nil {
		check.errorf(x.Pos(), "unknown operator %s", op.String())
		return false
	}
	if !pred(x.typ) {
		check.errorf(x.Pos(), invalidOp+"operator %s not defined on %s", op.String(), x)
		return false
	}
	return true
}

// unary checks "op x".
func (check *Checker) unary(x *operand, e *ast.UnaryExpr) {
	check.expr(x, e.X)
	if x.mode == invalid {
		return
	}

	if e.Op == token.And {
		check.addressOf(x, e)
		return
	}

	if isVectorOrMask(x.typ) {
		check.vectorUnary(x, e.Op)
		return
	}

	if !check.opDefined(unaryPredicate(e.Op), x, e.Op) {
		x.mode = invalid
		return
	}

	if x.mode == constant_ {
		if x.val.Kind() == constant.Unknown {
			return
		}
		var prec uint
		if isUnsigned(x.typ) {
			prec = check.bitsOf(x.typ.Underlying().(*Basic))
		}
		x.val = constant.UnaryOp(goToken(e.Op), x.val, prec)
		x.expr = e
		check.overflow(x, e.OpPos)
		return
	}
	x.mode = value
}

// matchTypes gives the untyped one of two operands the type of the other.
// It reports whether the operands can stand in one operation.
func (check *Checker) matchTypes(x, y *operand) bool {
	mayConvert := func(x, y *operand) bool {
		// Two typed operands need no conversion.
		if isTyped(x.typ) && isTyped(y.typ) {
			return false
		}
		// An untyped operand takes its default type next to an interface.
		if isInterface(x.typ) || isInterface(y.typ) {
			return true
		}
		// A boolean goes with a boolean only, a string with a string only.
		if isBoolean(x.typ) != isBoolean(y.typ) {
			return false
		}
		if isString(x.typ) != isString(y.typ) {
			return false
		}
		// nil goes with a type that has nil.
		if x.isNil() {
			return hasNil(y.typ)
		}
		if y.isNil() {
			return hasNil(x.typ)
		}
		// An untyped constant is no pointer.
		if isPointer(x.typ) || isPointer(y.typ) {
			return false
		}
		return true
	}
	if mayConvert(x, y) {
		xtyp, ytyp := x.typ, y.typ
		if !check.implicitlyConvertible(x, ytyp) || !check.implicitlyConvertible(y, xtyp) {
			return false
		}
		check.convertUntyped(x, ytyp)
		if x.mode == invalid {
			return true // reported
		}
		check.convertUntyped(y, x.typ)
		if y.mode == invalid {
			x.mode = invalid
		}
	}
	return true
}

// implicitlyConvertible reports whether the untyped operand x could get
// the type target. A constant that does not fit is convertible here: that
// is reported as an overflow, not as a mismatch of types.
func (check *Checker) implicitlyConvertible(x *operand, target Type) bool {
	_, _, code := check.implicitTypeAndValue(x, target)
	return code != convInvalid
}

func isInterface(t Type) bool {
	_, ok := t.Underlying().(*Interface)
	return ok
}

func isPointer(t Type) bool {
	_, ok := t.Underlying().(*Pointer)
	return ok
}

// binary checks "lhs op rhs", the expression e.
func (check *Checker) binary(x *operand, e ast.Expr, lhs, rhs ast.Expr, op token.Kind, opPos source.Pos) {
	var y operand
	check.expr(x, lhs)
	check.expr(&y, rhs)
	if x.mode == invalid {
		return
	}
	if y.mode == invalid {
		x.mode = invalid
		x.expr = y.expr
		return
	}

	if isShift(op) {
		check.shift(x, &y, e, op, opPos)
		return
	}

	// e is nil for an assignment operation "lhs op= rhs" and for "lhs++".
	where := func() (source.Pos, string) {
		if e != nil {
			return e.Pos(), ExprString(e)
		}
		return lhs.Pos(), ExprString(lhs) + " " + op.String() + "= " + ExprString(rhs)
	}
	if isVectorOrMask(x.typ) || isVectorOrMask(y.typ) {
		pos, text := where()
		check.vectorBinary(x, &y, op, pos, text)
		return
	}
	mismatch := func() {
		if isValid(x.typ) && isValid(y.typ) {
			pos, text := where()
			check.errorf(pos, invalidOp+"%s (mismatched types %s and %s)", text, check.nilOrType(x), check.nilOrType(&y))
		}
		x.mode = invalid
	}

	if !check.matchTypes(x, &y) {
		mismatch()
		return
	}
	if x.mode == invalid {
		return
	}

	if isComparison(op) {
		check.comparison(x, &y, op)
		return
	}

	if !Identical(x.typ, y.typ) {
		mismatch()
		return
	}

	if !check.opDefined(binaryPredicate(op), x, op) {
		x.mode = invalid
		return
	}

	// SPEC §5: strings are added only when both are constants.
	if op == token.Add && isString(x.typ) && (x.mode != constant_ || y.mode != constant_) {
		check.errorf(opPos, "cannot add strings at run time (use strings.Concat)")
		x.mode = invalid
		return
	}

	if op == token.Quo || op == token.Rem {
		// Division by a constant zero. A float that is not a constant may
		// be divided by zero: the result is an infinity or not a number.
		if (x.mode == constant_ || isInteger(x.typ)) && y.mode == constant_ && constant.Sign(y.val) == 0 {
			check.errorf(y.Pos(), invalidOp+"division by zero")
			x.mode = invalid
			return
		}
		// A divisor of complex constants whose square underflows (Go's
		// issue 20227).
		if x.mode == constant_ && y.mode == constant_ && isComplex(x.typ) && y.val.Kind() != constant.Unknown {
			re, im := constant.Real(y.val), constant.Imag(y.val)
			re2, im2 := constant.BinaryOp(re, gotoken.MUL, re), constant.BinaryOp(im, gotoken.MUL, im)
			if constant.Sign(re2) == 0 && constant.Sign(im2) == 0 {
				check.errorf(y.Pos(), invalidOp+"division by zero")
				x.mode = invalid
				return
			}
		}
	}

	if x.mode == constant_ && y.mode == constant_ {
		if x.val.Kind() == constant.Unknown || y.val.Kind() == constant.Unknown {
			x.val = constant.MakeUnknown()
			return
		}
		gop := goToken(op)
		if op == token.Quo && isInteger(x.typ) {
			gop = gotoken.QUO_ASSIGN // the division of integers, for go/constant
		}
		if gop == gotoken.QUO_ASSIGN && constant.Compare(y.val, gotoken.EQL, constant.MakeInt64(-1)) {
			// go/constant divides two integers that fit 64 bits as a
			// processor does, so the least of them divided by -1 is itself. A
			// constant has no such width: the quotient by -1 is the negation,
			// which is worked out exactly.
			x.val = constant.UnaryOp(gotoken.SUB, x.val, 0)
		} else {
			x.val = constant.BinaryOp(x.val, gop, y.val)
		}
		if e != nil {
			x.expr = e
		}
		check.overflow(x, opPos)
		return
	}
	x.mode = value
}

// nilOrType describes an operand in a "mismatched types" message.
func (check *Checker) nilOrType(x *operand) string {
	if x.isNil() {
		return "untyped nil"
	}
	return check.typeString(x.typ)
}

// comparison checks "x op y" for a comparison operator.
func (check *Checker) comparison(x, y *operand, op token.Kind) {
	if !isValid(x.typ) || !isValid(y.typ) {
		x.mode = invalid
		return
	}
	if ifaceTagOf(x) && ifaceTagOf(y) {
		// Each stands for a list of tags: there is nothing to compare.
		check.errorf(x.Pos(), invalidOp+"%s %s %s: two tags of interface methods are not compared (compare one with the tag of an error)", x.expr, op, y.expr)
		x.mode = invalid
		return
	}

	// One operand must be assignable to the type of the other.
	errOp := x
	cause := ""
	okXY, _ := check.assignableTo(x, y.typ)
	okYX := false
	if !okXY {
		okYX, _ = check.assignableTo(y, x.typ)
	}
	switch {
	case !okXY && !okYX:
		errOp = y
		cause = check.sprintf("mismatched types %s and %s", check.nilOrType(x), check.nilOrType(y))

	case op == token.Eql || op == token.Neq:
		switch {
		case x.isNil() || y.isNil():
			typ := x.typ
			if x.isNil() {
				typ = y.typ
			}
			if !hasNil(typ) {
				// Only "nil == nil" comes here.
				errOp = y
				cause = "operator " + op.String() + " not defined on nil"
			}
		case !Comparable(x.typ):
			errOp = x
			cause = check.incomparableCause(x.typ)
		case !Comparable(y.typ):
			errOp = y
			cause = check.incomparableCause(y.typ)
		}

	default:
		switch {
		case !isBasic(x.typ, IsOrdered):
			errOp = x
			cause = check.notOrdered(op, x.typ)
		case !isBasic(y.typ, IsOrdered):
			errOp = y
			cause = check.notOrdered(op, y.typ)
		}
	}

	if cause != "" {
		check.errorf(errOp.Pos(), invalidOp+"%s %s %s (%s)", x.expr, op.String(), y.expr, cause)
		x.mode = invalid
		return
	}

	if x.mode == constant_ && y.mode == constant_ {
		x.val = constant.MakeBool(constant.Compare(x.val, goToken(op), y.val))
		// The operands are never values of the program: their types need
		// no update.
	} else {
		x.mode = value
		// The operands have their final types now; an untyped one takes
		// its default type.
		check.updateExprType(x.expr, Default(x.typ), true)
		check.updateExprType(y.expr, Default(y.typ), true)
	}
	// A comparison gives an untyped bool.
	x.typ = Typ[UntypedBool]
}

// notOrdered says why the operator op, which orders its operands, is not
// defined on values of type t.
func (check *Checker) notOrdered(op token.Kind, t Type) string {
	cause := check.sprintf("operator %s not defined on %s", op.String(), check.kindString(t))
	if isComplex(t) {
		cause += ": complex numbers have no order; compare their parts with real and imag"
	}
	return cause
}

// incomparableCause says why values of type t cannot be compared.
func (check *Checker) incomparableCause(t Type) string {
	switch u := t.Underlying().(type) {
	case *Slice, *Dynamic, *Signature, *Map:
		return check.kindString(t) + " can only be compared to nil"
	case *Basic:
		if u.kind == Error {
			// SPEC §9.5: what two errors have in common is their tag.
			return "an error can only be compared to nil: compare err.Tag"
		}
	case *Struct:
		if u.union {
			return "union values cannot be compared"
		}
		for _, f := range u.fields {
			if !Comparable(f.typ) {
				return check.sprintf("struct containing %s cannot be compared", f.typ)
			}
		}
	}
	return check.sprintf("%s cannot be compared", t)
}

// kindString names the kind of type t for a message: "slice", "func", or
// the type itself.
func (check *Checker) kindString(t Type) string {
	switch t.Underlying().(type) {
	case *Array:
		return "array"
	case *Slice:
		return "slice"
	case *Dynamic:
		return "dynamic array"
	case *Pointer:
		return "pointer"
	case *Vector:
		return "vector"
	case *Mask:
		return "mask"
	case *Signature:
		return "func"
	case *Interface:
		return "interface"
	case *Map:
		return "map"
	case *Struct:
		return "struct"
	}
	return check.typeString(t)
}

// shift checks "x op y" for << and >>, the expression e.
func (check *Checker) shift(x, y *operand, e ast.Expr, op token.Kind, opPos source.Pos) {
	// The left operand is an integer, or an untyped constant that can be
	// written as one.
	var xval constant.Value
	if x.mode == constant_ {
		xval = constant.ToInt(x.val)
	}
	vec := asVector(x.typ)
	if vec != nil && vec.elem.info&IsInteger == 0 {
		vec = nil
	}
	if isVectorOrMask(y.typ) {
		check.errorf(y.Pos(), invalidOp+"shift count %s must be integer: a vector is shifted by one count for all its elements", y)
		x.mode = invalid
		return
	}
	if vec != nil || isInteger(x.typ) || isUntyped(x.typ) && xval != nil && xval.Kind() == constant.Int {
		// fine
	} else if isVectorOrMask(x.typ) {
		check.errorf(x.Pos(), invalidOp+"shifted operand %s must be a vector of integers", x)
		x.mode = invalid
		return
	} else {
		check.errorf(x.Pos(), invalidOp+"shifted operand %s must be integer", x)
		x.mode = invalid
		return
	}

	// The right operand is an integer, or an untyped constant that a uint
	// can hold.
	var yval constant.Value
	if y.mode == constant_ {
		yval = constant.ToInt(y.val) // -1, 1.0, but not 1.5
		if yval.Kind() == constant.Int && constant.Sign(yval) < 0 {
			check.errorf(y.Pos(), invalidOp+"negative shift count %s", y)
			x.mode = invalid
			return
		}
		if isUntyped(y.typ) {
			check.representable(y, Typ[Uint])
			if y.mode == invalid {
				x.mode = invalid
				return
			}
		}
	} else {
		switch {
		case isInteger(y.typ):
			// any integer type, signed or not
		case isUntyped(y.typ):
			check.convertUntyped(y, Typ[Uint])
			if y.mode == invalid {
				x.mode = invalid
				return
			}
		default:
			check.errorf(y.Pos(), invalidOp+"shift count %s must be integer", y)
			x.mode = invalid
			return
		}
	}
	if y.mode == constant_ && !isInteger(y.typ) && !isUntyped(y.typ) {
		check.errorf(y.Pos(), invalidOp+"shift count %s must be integer", y)
		x.mode = invalid
		return
	}

	// A constant count of a shift that is done when the program runs is a
	// uint there.
	if x.mode != constant_ && y.mode == constant_ && isUntyped(y.typ) {
		check.convertUntyped(y, Typ[Uint])
		if y.mode == invalid {
			x.mode = invalid
			return
		}
	}

	if x.mode == constant_ {
		if y.mode == constant_ {
			if x.val.Kind() == constant.Unknown || y.val.Kind() == constant.Unknown {
				x.val = constant.MakeUnknown()
				if !isInteger(x.typ) {
					x.typ = Typ[UntypedInt]
				}
				return
			}
			// A constant shift is bounded, as in Go.
			const shiftBound = 1023 - 1 + 52
			s, ok := constant.Uint64Val(yval)
			if !ok || s > shiftBound {
				check.errorf(y.Pos(), invalidOp+"invalid shift count %s", y)
				x.mode = invalid
				return
			}
			// "2.0 << 1": the result is an integer.
			if !isInteger(x.typ) {
				x.typ = Typ[UntypedInt]
			}
			x.val = constant.Shift(xval, goToken(op), uint(s))
			if e != nil {
				x.expr = e
			}
			check.overflow(x, opPos)
			return
		}

		// A constant shifted by a count that is not a constant.
		if isUntyped(x.typ) {
			// The constant gets the type that the whole shift would have
			// in its place ("var x int64 = 1 << n" makes 1 an int64): it
			// is marked, and checked when that type is known.
			if info, found := check.untyped[x.expr]; found {
				info.isLhs = true
				check.untyped[x.expr] = info
			}
			x.mode = value
			return
		}
	}

	if vec == nil && !isInteger(x.typ) {
		check.errorf(x.Pos(), invalidOp+"shifted operand %s must be integer", x)
		x.mode = invalid
		return
	}
	x.mode = value
}

// ----------------------------------------------------------------------------
// Untyped expressions

// updateExprType gives the expression x, which has no type yet, the type
// typ, and its operands with it. final says that typ is the type the
// expression has in the program.
func (check *Checker) updateExprType(x ast.Expr, typ Type, final bool) {
	old, found := check.untyped[x]
	if !found {
		return
	}

	switch x := x.(type) {
	case *ast.ParenExpr:
		check.updateExprType(x.X, typ, final)

	case *ast.UnaryExpr:
		// The operands of a constant are constants: nothing of them is in
		// the program.
		if old.val != nil {
			break
		}
		check.updateExprType(x.X, typ, final)

	case *ast.BinaryExpr:
		if old.val != nil {
			break
		}
		switch {
		case isComparison(x.Op):
			// The result does not depend on the types of the operands,
			// which are final.
		case isShift(x.Op):
			// The result has the type of the left operand; the count was
			// given its type by shift.
			check.updateExprType(x.X, typ, final)
		default:
			check.updateExprType(x.X, typ, final)
			check.updateExprType(x.Y, typ, final)
		}
	}

	// A type that is still untyped and not final is only noted.
	if !final && isUntyped(typ) {
		old.typ = typ.Underlying().(*Basic)
		check.untyped[x] = old
		return
	}

	delete(check.untyped, x)

	if old.isLhs {
		// The left side of a shift must be an integer in the end.
		if !isInteger(typ) {
			check.errorf(x.Pos(), invalidOp+"shifted operand %s (type %s) must be integer", x, typ)
			return
		}
	}
	if old.val != nil {
		// A constant must fit the type it gets.
		c := operand{mode: old.mode, expr: x, typ: old.typ, val: old.val}
		check.convertUntyped(&c, typ)
		if c.mode == invalid {
			return
		}
	}
	check.recordTypeAndValue(x, old.mode, typ, old.val)
}

// updateExprVal notes the value that a constant has after it got a type.
func (check *Checker) updateExprVal(x ast.Expr, val constant.Value) {
	if info, ok := check.untyped[x]; ok {
		info.val = val
		check.untyped[x] = info
	}
}

// convertUntyped gives the untyped operand x the type target, or reports
// why it cannot have it.
func (check *Checker) convertUntyped(x *operand, target Type) {
	newType, val, code := check.implicitTypeAndValue(x, target)
	if code != convOK {
		t := target
		if _, ok := t.(*TypeParam); !ok {
			t = t.Underlying()
		}
		check.invalidConversion(code, x, t)
		x.mode = invalid
		return
	}
	if val != nil {
		x.val = val
		check.updateExprVal(x.expr, val)
	}
	if newType != x.typ {
		x.typ = newType
		check.updateExprType(x.expr, newType, false)
	}
}

// implicitTypeAndValue returns the type that the untyped operand x gets
// when it is used as a value of type target, and for a constant its value
// as that type holds it. A typed operand keeps its type.
func (check *Checker) implicitTypeAndValue(x *operand, target Type) (Type, constant.Value, convError) {
	if x.mode == invalid || isTyped(x.typ) || !isValid(target) {
		return x.typ, nil, convOK
	}

	if isUntyped(target) {
		// Two untyped operands: the "larger" kind wins.
		if m := maxType(x.typ, target); m != nil {
			return m, nil, convOK
		}
		return nil, nil, convInvalid
	}

	switch u := target.Underlying().(type) {
	case *Basic:
		if u.kind == Route {
			// A route is written as a route or made of a string with a
			// conversion, which says that nothing checks it (SPEC §8.6):
			// a string constant is no route by itself.
			return nil, nil, convInvalid
		}
		if x.mode == constant_ {
			v, code := check.representation(x, u)
			if code != convOK {
				return nil, nil, code
			}
			return target, v, convOK
		}
		// Values that are no constants and have no type: the result of a
		// comparison, a shift whose type is still open, and nil.
		switch x.typ.(*Basic).kind {
		case UntypedBool:
			if !isBoolean(target) {
				return nil, nil, convInvalid
			}
		case UntypedInt, UntypedRune, UntypedFloat, UntypedComplex:
			if !isNumeric(target) {
				return nil, nil, convInvalid
			}
		case UntypedString:
			if !isString(target) {
				return nil, nil, convInvalid
			}
		case UntypedNil:
			if !hasNil(target) {
				return nil, nil, convInvalid
			}
			return Typ[UntypedNil], nil, convOK
		default:
			return nil, nil, convInvalid
		}

	case *Interface:
		// A value in an interface has a type of its own: nil stays nil,
		// a constant takes its default type.
		if x.isNil() {
			return Typ[UntypedNil], nil, convOK
		}
		if !u.Empty() {
			return nil, nil, convInvalid
		}
		return Default(x.typ), nil, convOK

	case *Pointer, *Signature, *Slice, *Dynamic, *Map:
		if !x.isNil() {
			return nil, nil, convInvalid
		}
		return Typ[UntypedNil], nil, convOK

	default:
		return nil, nil, convInvalid
	}
	return target, nil, convOK
}

// maxType returns the "larger" of two untyped numeric types, or the type
// itself when both are the same, or nil when they do not go together.
func maxType(x, y Type) Type {
	if x == y {
		return x
	}
	if isUntyped(x) && isUntyped(y) && isNumeric(x) && isNumeric(y) {
		// untyped int < untyped rune < untyped float < untyped complex
		if x.(*Basic).kind > y.(*Basic).kind {
			return x
		}
		return y
	}
	return nil
}
