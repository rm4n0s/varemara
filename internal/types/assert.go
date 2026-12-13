package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Type assertions and type switches (SPEC §5.1): the ways to get the
// value inside an interface back out.

// typeAssertion checks "x.(T)": x is a value of an interface type, and T
// is a type whose values x can hold, or another interface type.
func (check *Checker) typeAssertion(x *operand, e *ast.TypeAssertExpr) {
	check.expr(x, e.X)
	if e.Type == nil {
		// The parser gives "x.(type)" to a type switch only when it is
		// the guard of one.
		if x.mode != invalid {
			check.errorf(e.Lparen, "use of .(type) outside type switch")
		}
		x.mode = invalid
		return
	}
	T := check.varType(e.Type)
	if x.mode == invalid {
		return
	}
	if !isInterface(x.typ) {
		check.errorf(x.Pos(), invalidOp+"%s is not an interface", x)
		x.mode = invalid
		return
	}
	if !isValid(T) {
		x.mode = invalid
		return
	}
	if cause := check.impossibleAssertion(x.typ, T); cause != "" {
		check.errorf(e.Type.Pos(), "impossible type assertion: %s: %s", ast.Expr(e), cause)
		x.mode = invalid
		return
	}
	x.mode = value
	x.typ = T
}

// impossibleAssertion returns why a value of the interface type xt can
// never hold a value of the type T, or "" when it can. A type that is no
// interface must have the methods of xt. An interface type must not ask
// for a method of xt with other parameters or results: no type has both.
// Methods that differ in cant alone are had by a type whose method cannot
// fail (SPEC §6).
func (check *Checker) impossibleAssertion(xt, T Type) string {
	ti, _ := T.Underlying().(*Interface)
	if ti == nil {
		_, cause := check.implements(T, xt)
		return cause
	}
	xi, _ := xt.Underlying().(*Interface)
	if xi == nil {
		return ""
	}
	have := map[string]*Func{}
	for _, m := range xi.methodSet() {
		have[m.id()] = m
	}
	for _, m := range ti.methodSet() {
		if other := have[m.id()]; other != nil && wrongMethod(other, m) != "" && wrongMethod(m, other) != "" {
			return check.sprintf("%s and %s have the method %s with different types", xt, T, m.name)
		}
	}
	return ""
}

// commaOk checks the right side of "v, ok = x.(T)", "p, ok = new(T)" and
// "s, ok = make([]T, n)": with two places on the left, a type assertion
// gives the value and whether x held a T, and new, make, clone and here
// give the memory and whether there was any; none of them ends the
// program then.
// It returns the two values, or nil when rhs is something else.
func (check *Checker) commaOk(places int, rhs []ast.Expr) []*operand {
	if places != 2 || len(rhs) != 1 || !check.isCommaOk(rhs[0]) {
		return nil
	}
	x := new(operand)
	check.expr(x, rhs[0])
	ok := &operand{mode: value, expr: rhs[0], typ: Typ[UntypedBool]}
	if _, isIndex := unparenExpr(rhs[0]).(*ast.IndexExpr); isIndex && x.mode != invalid && !check.isMapIndex(rhs[0]) {
		// An index of something else has one value.
		check.assignError(rhs, 2, 1)
		x.mode, ok.mode = invalid, invalid
	}
	if x.mode != invalid {
		// The expression has two values now, as a call with two results
		// has.
		pair := NewTuple(NewVar(source.NoPos, nil, "", x.typ), NewVar(source.NoPos, nil, "", Typ[Bool]))
		for p := rhs[0]; ; {
			check.recordTypeAndValue(p, value, pair, nil)
			paren, isParen := p.(*ast.ParenExpr)
			if !isParen {
				break
			}
			p = paren.X
		}
	}
	return []*operand{x, ok}
}

// isCommaOk reports whether e is an expression that has a second value
// when two are asked for: a type assertion, a call of new or make, or an
// index expression, which has one when it is the element of a map.
func (check *Checker) isCommaOk(e ast.Expr) bool {
	if a, _ := unparenExpr(e).(*ast.TypeAssertExpr); a != nil && a.Type != nil {
		return true
	}
	if _, isIndex := unparenExpr(e).(*ast.IndexExpr); isIndex {
		return true // "v, ok = m[k]", when m is a map
	}
	return check.allocates(e) != nil
}

// isNilName reports whether e is the predeclared nil.
func (check *Checker) isNilName(e ast.Expr) bool {
	id, _ := unparenExpr(e).(*ast.Ident)
	if id == nil || id.Name != "nil" {
		return false
	}
	_, isNil := check.lookup(id).(*Nil)
	return isNil
}

// A seenType is a case of a type switch: its type, nil for the case nil.
type seenType struct {
	typ Type
	pos source.Pos
}

// typeSwitchStmt checks "switch v := x.(type) { ... }". The variable v,
// when the switch has one, is a new variable in every case: of the type
// of the case when the case names one type, and of the type of x in any
// other.
func (check *Checker) typeSwitchStmt(inner stmtContext, s *ast.TypeSwitchStmt) {
	inner |= breakOk | inTypeSwitch
	check.openScope(s, "switch")
	defer check.closeScope()

	check.simpleStmt(s.Init)

	// The guard: "x.(type)" or "v := x.(type)" (the parser saw to that).
	var lhs *ast.Ident
	var rhs ast.Expr
	switch guard := s.Assign.(type) {
	case *ast.ExprStmt:
		rhs = guard.X
	case *ast.AssignStmt:
		if len(guard.Lhs) == 1 && len(guard.Rhs) == 1 {
			lhs, _ = guard.Lhs[0].(*ast.Ident)
			rhs = guard.Rhs[0]
		}
	}
	assert, _ := unparenExpr(rhs).(*ast.TypeAssertExpr)
	if assert == nil || assert.Type != nil {
		check.errorf(s.Pos(), "invalid type switch: x.(type) expected")
		return
	}
	if lhs != nil {
		if lhs.Name == "_" {
			check.errorf(lhs.Pos(), "no new variable on left side of :=")
			lhs = nil
		} else {
			check.recordDef(lhs, nil) // the variables are those of the cases
		}
	}

	var x operand
	check.expr(&x, assert.X)
	if x.mode != invalid && !isInterface(x.typ) {
		check.errorf(x.Pos(), "%s is not an interface", &x)
		x.mode = invalid
	}

	// At most one default.
	var first *ast.CaseClause
	for _, c := range s.Body.List {
		if clause, ok := c.(*ast.CaseClause); ok && clause.List == nil {
			if first != nil {
				check.errorf(clause.Pos(), "multiple defaults in switch (first at %s)", check.posString(first.Pos()))
			} else {
				first = clause
			}
		}
	}

	var vars []*Var
	var seen []seenType
	for _, c := range s.Body.List {
		clause, ok := c.(*ast.CaseClause)
		if !ok {
			continue
		}
		T := check.caseTypes(&x, clause.List, &seen)
		check.openScope(clause, "case")
		if lhs != nil {
			// One type: the variable has it. Several types, nil or
			// default: the variable is the value of the switch.
			if len(clause.List) != 1 || T == nil {
				T = Typ[Invalid]
				if x.mode != invalid {
					T = x.typ
				}
			}
			obj := NewVar(lhs.Pos(), check.pkg, lhs.Name, T)
			obj.lent = lentTypeSwitch
			check.declare(check.scope, nil, obj, clause.Colon)
			check.info.Implicits[clause] = obj
			vars = append(vars, obj)
		}
		check.stmtList(inner, clause.Body)
		check.closeScope()
	}

	// The variable of the switch must be used in one case at least.
	if lhs != nil {
		used := false
		for _, v := range vars {
			used = used || v.used
			v.used = true // one report for the switch, not one for each case
		}
		if !used {
			check.errorf(lhs.Pos(), "declared and not used: %s", lhs.Name)
		}
	}
}

// caseTypes checks the types of one case of a type switch over the value
// x and returns the last of them: nil for the case nil, and the invalid
// type after a mistake. A type that the switch has twice, and a type that x can never
// hold, are reported.
func (check *Checker) caseTypes(x *operand, list []ast.Expr, seen *[]seenType) Type {
	var T Type
	for _, e := range list {
		T = nil
		what := "nil"
		if check.isNilName(e) {
			var v operand
			check.expr(&v, e)
		} else {
			T = check.varType(e)
			if !isValid(T) {
				continue
			}
			what = check.typeString(T)
		}
		dup := false
		for _, prev := range *seen {
			if T == nil && prev.typ == nil || T != nil && prev.typ != nil && Identical(T, prev.typ) {
				check.errorf(e.Pos(), "duplicate case %s in type switch (previous case at %s)", what, check.posString(prev.pos))
				dup = true
				break
			}
		}
		if !dup {
			*seen = append(*seen, seenType{T, e.Pos()})
		}
		if T != nil && x.mode != invalid {
			if cause := check.impossibleAssertion(x.typ, T); cause != "" {
				check.errorf(e.Pos(), "impossible type switch case: %s: %s", what, cause)
			}
		}
	}
	return T
}
