package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// constInt64 returns the value of the integer constant x, or -1.
func constInt64(x *operand) int64 {
	if x.mode != constant_ {
		return -1
	}
	if v, ok := constant.Int64Val(constant.ToInt(x.val)); ok {
		return v
	}
	return -1
}

// addressOf checks "&x". x holds the operand already.
func (check *Checker) addressOf(x *operand, e *ast.UnaryExpr) {
	// Something with an address, or a composite literal: SPEC §11.3 lets
	// no operator allocate, so the literal is a hidden variable of the
	// function that writes it, as the value in an interface is (P29).
	if isContextField(e.X) {
		// A function that assigns to the context has a copy of its own.
		check.errorf(x.Pos(), invalidOp+"cannot take address of %s: a field of the context is read and assigned to, nothing else", x.expr)
		x.mode = invalid
		return
	}
	if check.isElemOfVector(e.X) {
		check.errorf(x.Pos(), invalidOp+"cannot take address of %s: an element of a vector has none", x.expr)
		x.mode = invalid
		return
	}
	if _, isLit := unparenExpr(e.X).(*ast.CompositeLit); !isLit && x.mode != variable {
		check.errorf(x.Pos(), invalidOp+"cannot take address of %s", x)
		x.mode = invalid
		return
	}
	if check.packedAddress(e.X, x.typ, "take the address of") {
		x.mode = invalid
		return
	}
	x.mode = value
	x.typ = &Pointer{base: x.typ}
}

// indirect checks "*x" for a value x.
func (check *Checker) indirect(x *operand, e *ast.StarExpr) {
	if x.isNil() {
		check.errorf(x.Pos(), invalidOp+"cannot indirect nil")
		x.mode = invalid
		return
	}
	p, ok := x.typ.Underlying().(*Pointer)
	if !ok {
		check.errorf(x.Pos(), invalidOp+"cannot indirect %s", x)
		x.mode = invalid
		return
	}
	_ = e
	x.mode = variable
	x.typ = p.base
}

// rangeStmt checks "for key, value := range x" over an array, a pointer
// to an array or a slice.
func (check *Checker) rangeStmt(inner stmtContext, s *ast.RangeStmt) {
	check.openScope(s, "range")
	defer check.closeScope()

	var x operand
	check.expr(&x, s.X)

	// The types of the key and of the value.
	var key, val Type
	if x.mode != invalid {
		switch u := x.typ.Underlying().(type) {
		case *Array:
			key, val = Typ[Int], u.elem
		case *Slice:
			key, val = Typ[Int], u.elem
		case *Pointer:
			if arr, _ := u.base.Underlying().(*Array); arr != nil {
				key, val = Typ[Int], arr.elem
			}
		case *Basic:
			key, val = check.rangeBasic(&x, s)
		case *Dynamic:
			key, val = Typ[Int], u.elem
		case *Map:
			key, val = u.key, u.elem
		}
		if x.mode != invalid && key == nil {
			check.errorf(x.Pos(), "cannot range over %s", &x)
			x.mode = invalid
		}
	}
	if x.mode == invalid {
		key, val = Typ[Invalid], Typ[Invalid]
	}

	lhs := [2]ast.Expr{s.Key, s.Value}
	rhs := [2]Type{key, val}

	if s.Tok == token.Define {
		// New variables, visible in the body.
		var vars []*Var
		nonName := false
		for i, e := range lhs {
			if e == nil {
				continue
			}
			var obj *Var
			if ident, _ := e.(*ast.Ident); ident != nil {
				obj = NewVar(ident.Pos(), check.pkg, ident.Name, rhs[i])
				obj.lent = lentRange
				check.recordDef(ident, obj)
				if ident.Name != "_" {
					vars = append(vars, obj)
				}
			} else {
				check.errorf(e.Pos(), "non-name %s on left side of :=", e)
				check.skip(e) // what it names is not unused
				nonName = true
			}
		}
		if len(vars) > 0 {
			for _, obj := range vars {
				check.declare(check.scope, nil, obj, s.Body.Pos())
			}
		} else if s.Key != nil && !nonName {
			check.errorf(s.TokPos, "no new variables on left side of :=")
		}
	} else {
		// Assignments to what exists.
		for i, e := range lhs {
			if e == nil {
				continue
			}
			if !isValid(rhs[i]) {
				check.useLHS(e)
				continue
			}
			if ident, _ := unparenExpr(e).(*ast.Ident); HoldsError(rhs[i]) && (ident == nil || ident.Name != "_") {
				// The element that the loop looks at holds the error:
				// the side would be a second holder (SPEC §9.6).
				check.errorf(e.Pos(), "cannot assign to %s in a range clause: the element still holds the error (use := and store a Clone)", ExprString(e))
				check.useLHS(e)
				continue
			}
			y := operand{mode: value, expr: e, typ: rhs[i]}
			check.assignVar(e, nil, &y, "range clause")
		}
	}

	check.openScope(s.Body, "block")
	check.stmtList(inner|breakOk|continueOk, s.Body.List)
	check.closeScope()
}
